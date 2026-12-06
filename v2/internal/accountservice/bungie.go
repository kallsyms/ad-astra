package accountservice

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/identity"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
	"github.com/kallsyms/ad-astra/v2/internal/securetoken"
	"golang.org/x/oauth2"
)

const (
	importTimestampHeader = "X-Ad-Astra-Import-Timestamp"
	importSignatureHeader = "X-Ad-Astra-Import-Signature"
)

func (s *Server) bungieEnabled(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if s.Config.BungieAPIKey == "" {
			http.Error(w, "Bungie import is not configured", http.StatusServiceUnavailable)
			return
		}
		next(w, r)
	}
}

func (s *Server) startBungie(w http.ResponseWriter, r *http.Request) {
	uid := s.require(w, r)
	if uid == "" {
		return
	}
	state := securetoken.New()
	_, e := s.Store.exec(r.Context(), `INSERT INTO aa_bungie_states(token,user_id,session_hash,expiry) VALUES(?,?,?,?)`, digest(state), uid, digest(s.Sessions.Token(r.Context())), time.Now().Add(10*time.Minute).Unix())
	if e != nil {
		http.Error(w, "could not begin linking", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, s.Bungie.AuthCodeURL(state), http.StatusSeeOther)
}

func (s *Server) finishBungie(w http.ResponseWriter, r *http.Request) {
	uid := s.require(w, r)
	if uid == "" {
		return
	}
	var found string
	e := s.Store.row(r.Context(), `DELETE FROM aa_bungie_states WHERE token=? AND user_id=? AND session_hash=? AND expiry>? RETURNING user_id`, digest(r.URL.Query().Get("state")), uid, digest(s.Sessions.Token(r.Context())), time.Now().Unix()).Scan(&found)
	if e != nil {
		http.Error(w, "invalid or expired linking state", http.StatusBadRequest)
		return
	}
	if r.URL.Query().Get("error") != "" {
		s.notice(w, r, "Bungie linking was cancelled.")
		return
	}
	ctx := context.WithValue(r.Context(), oauth2.HTTPClient, s.HTTP)
	token, e := s.Bungie.Exchange(ctx, r.URL.Query().Get("code"))
	if e != nil {
		http.Error(w, "Bungie code exchange failed; please retry linking", http.StatusBadGateway)
		return
	}
	// Membership ownership comes from the authenticated current-user endpoint,
	// never a membership ID submitted by the user or from a public profile.
	var profile struct {
		User struct {
			ID   string `json:"membershipId"`
			Name string `json:"displayName"`
		} `json:"bungieNetUser"`
	}
	if e = s.bungieGet(r.Context(), token.AccessToken, "/Platform/User/GetMembershipsForCurrentUser/", &profile); e != nil || profile.User.ID == "" {
		http.Error(w, "could not verify Bungie account ownership", http.StatusBadGateway)
		return
	}
	raw, _ := json.Marshal(token)
	if e = s.Store.linkBungie(r.Context(), uid, profile.User.ID, profile.User.Name, s.Store.encrypt(raw)); e != nil {
		if errors.Is(e, errBungieLinkConflict) {
			http.Error(w, e.Error(), http.StatusConflict)
		} else {
			http.Error(w, "Could not save Bungie authorization", http.StatusInternalServerError)
		}
		return
	}
	s.notice(w, r, "Bungie account linked. Choose a character and environment below.")
}

func (s *Server) bungieGet(ctx context.Context, token, path string, out any) error {
	r, e := http.NewRequestWithContext(ctx, "GET", strings.TrimRight(s.Config.BungieBaseURL, "/")+path, nil)
	if e != nil {
		return e
	}
	r.Header.Set("X-API-Key", s.Config.BungieAPIKey)
	r.Header.Set("Authorization", "Bearer "+token)
	resp, e := s.HTTP.Do(r)
	if e != nil {
		return e
	}
	var envelope struct {
		Response  json.RawMessage `json:"Response"`
		ErrorCode int             `json:"ErrorCode"`
	}
	if e = decodeResponse(resp, &envelope); e != nil {
		return e
	}
	if envelope.ErrorCode != 1 {
		return fmt.Errorf("bungie error %d", envelope.ErrorCode)
	}
	return json.Unmarshal(envelope.Response, out)
}

func (s *Server) bungieToken(ctx context.Context, uid string) (*oauth2.Token, error) {
	var raw string
	e := s.Store.row(ctx, `SELECT credential FROM aa_bungie_links WHERE user_id=?`, uid).Scan(&raw)
	if e != nil {
		return nil, errors.New("link a Bungie account first")
	}
	b, e := s.Store.decrypt(raw)
	if e != nil {
		return nil, e
	}
	var t oauth2.Token
	if e = json.Unmarshal(b, &t); e != nil {
		return nil, e
	}
	if !t.Valid() {
		return nil, errors.New("bungie authorization expired; link again (public clients have no refresh token)")
	}
	return &t, nil
}

type membership struct {
	ID   string `json:"membershipId"`
	Type int    `json:"membershipType"`
	Name string `json:"displayName"`
}

func (s *Server) memberships(ctx context.Context, token string) ([]membership, error) {
	var p struct {
		Memberships []membership `json:"destinyMemberships"`
	}
	e := s.bungieGet(ctx, token, "/Platform/User/GetMembershipsForCurrentUser/", &p)
	return p.Memberships, e
}

type importRequest struct {
	Token          string `json:"token"`
	MembershipType int    `json:"membershipType"`
	MembershipID   string `json:"membershipId"`
	CharacterID    string `json:"characterId"`
	ShadNetIssuer  string `json:"shadnetIssuer"`
	ShadNetUserID  string `json:"shadnetUserId"`
}

type importPushRequest struct {
	MembershipType int                `json:"membershipType"`
	MembershipID   string             `json:"membershipId"`
	CharacterID    string             `json:"characterId"`
	ShadNetIssuer  string             `json:"shadnetIssuer"`
	ShadNetUserID  string             `json:"shadnetUserId"`
	Snapshot       *identity.Snapshot `json:"snapshot,omitempty"`
}

func (s *Server) fetchSnapshot(ctx context.Context, uid string, in importRequest) (identity.Snapshot, error) {
	var out identity.Snapshot
	if !investment.IsBungieImportMembershipType(in.MembershipType) {
		return out, errors.New("select a PlayStation 4 or Xbox One Destiny membership")
	}
	t, e := s.bungieToken(ctx, uid)
	if e != nil {
		return out, e
	}
	members, e := s.memberships(ctx, t.AccessToken)
	if e != nil {
		return out, e
	}
	owned := false
	for _, m := range members {
		if m.ID == in.MembershipID && m.Type == in.MembershipType {
			owned = true
		}
	}
	if !owned {
		return out, errors.New("membership does not belong to the linked Bungie account")
	}
	base := fmt.Sprintf("/D1/Platform/Destiny/%d/Account/%s/", in.MembershipType, url.PathEscape(in.MembershipID))
	var account struct {
		Data json.RawMessage `json:"data"`
	}
	if e = s.bungieGet(ctx, t.AccessToken, base, &account); e != nil {
		return out, e
	}
	var accountData struct {
		Characters []identity.Character `json:"characters"`
		Inventory  identity.Inventory   `json:"inventory"`
	}
	if e = json.Unmarshal(account.Data, &accountData); e != nil {
		return out, e
	}
	found := false
	for _, c := range accountData.Characters {
		if c.Base.CharacterID == in.CharacterID {
			out.Character = c
			found = true
			break
		}
	}
	if !found {
		return out, errors.New("character does not belong to that membership")
	}
	out.Account = &identity.AccountSnapshot{Inventory: accountData.Inventory}
	// Vault is private: a failure must not be recorded as a successfully imported
	// empty account. Ownership was checked above for this membership type.
	var vault struct {
		Data struct {
			Buckets    []identity.Bucket   `json:"buckets"`
			Currencies []identity.Currency `json:"currencies"`
		} `json:"data"`
	}
	if e = s.bungieGet(ctx, t.AccessToken, fmt.Sprintf("/D1/Platform/Destiny/%d/MyAccount/Vault/", in.MembershipType), &vault); e != nil {
		return out, fmt.Errorf("fetch private vault: %w", e)
	}
	if vault.Data.Buckets == nil {
		return out, fmt.Errorf("private vault response did not include buckets")
	}
	out.Account.Vault = vault.Data.Buckets
	if len(vault.Data.Currencies) > 0 {
		out.Account.Inventory.Currencies = append(out.Account.Inventory.Currencies, vault.Data.Currencies...)
	}
	// Keep account metadata as provenance, without provider credentials.
	out.Account.Raw = account.Data
	optional := func(path string, target *json.RawMessage) {
		var response struct {
			Data json.RawMessage `json:"data"`
		}
		if err := s.bungieGet(ctx, t.AccessToken, path, &response); err != nil {
			out.Warnings = append(out.Warnings, fmt.Sprintf("Optional Bungie endpoint %s unavailable: %v", path, err))
			return
		}
		*target = response.Data
	}
	optional(base+"Advisors/", &out.Account.Advisors)
	optional(base+"Triumphs/", &out.Account.Triumphs)
	base += "Character/" + url.PathEscape(in.CharacterID) + "/"
	var inventory struct {
		Data identity.Inventory `json:"data"`
	}
	if e = s.bungieGet(ctx, t.AccessToken, base+"Inventory/", &inventory); e != nil {
		return out, e
	}
	var progression struct {
		Data json.RawMessage `json:"data"`
	}
	if e = s.bungieGet(ctx, t.AccessToken, base+"Progression/", &progression); e != nil {
		return out, e
	}
	out.MembershipID = in.MembershipID
	out.MembershipType = in.MembershipType
	if inventory.Data.Buckets == nil {
		return out, errors.New("character inventory did not include buckets")
	}
	out.Inventory = inventory.Data
	out.Progression = progression.Data
	optional(base+"Complete/", &out.Complete)
	optional(base+"Activities/", &out.Activities)
	optional(base+"Advisors/V2/", &out.Advisors)
	return out, nil
}

func (s *Server) snapshot(w http.ResponseWriter, r *http.Request) {
	c, ok := s.service(w, r)
	if !ok {
		return
	}
	var in importRequest
	if json.NewDecoder(r.Body).Decode(&in) != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}
	p, e := s.principal(r.Context(), in.Token, c.ID)
	if e != nil {
		http.Error(w, "invalid access token", http.StatusUnauthorized)
		return
	}
	out, e := s.fetchSnapshot(r.Context(), p.Subject, in)
	if e != nil {
		http.Error(w, e.Error(), http.StatusBadRequest)
		return
	}
	send(w, 200, out)
}

func (s *Server) importCharacter(w http.ResponseWriter, r *http.Request) {
	uid := s.require(w, r)
	if uid == "" {
		return
	}
	s.Sessions.Remove(r.Context(), "import_warnings")
	c, ok := s.consumer(r.FormValue("environment"))
	if !ok {
		http.Error(w, "unknown environment", http.StatusBadRequest)
		return
	}
	var in importRequest
	if json.Unmarshal([]byte(r.FormValue("character")), &in) != nil {
		http.Error(w, "select a character", http.StatusBadRequest)
		return
	}
	var link identity.ShadNetLink
	if json.Unmarshal([]byte(r.FormValue("shadnet")), &link) != nil {
		http.Error(w, "select a shadNet account", http.StatusBadRequest)
		return
	}
	in.ShadNetIssuer = link.Issuer
	in.ShadNetUserID = link.UserID

	// Fetch and verify the Bungie snapshot in-process before calling the game
	// server so the browser import flow never re-enters /internal/import.
	snapshot, e := s.fetchSnapshot(r.Context(), uid, in)
	if e != nil {
		s.notice(w, r, "Import failed: "+e.Error())
		return
	}

	token, e := s.issueForUI(r.Context(), uid, c)
	if e != nil {
		http.Error(w, "could not authorize import", http.StatusInternalServerError)
		return
	}
	defer func() {
		cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), 5*time.Second)
		defer cancel()
		if err := s.Manager.RemoveAccessToken(cleanupCtx, token); err != nil {
			slog.Warn("failed to remove temporary import access token", "err", err)
		}
	}()

	payload := importPushRequest{
		MembershipType: in.MembershipType,
		MembershipID:   in.MembershipID,
		CharacterID:    in.CharacterID,
		ShadNetIssuer:  in.ShadNetIssuer,
		ShadNetUserID:  in.ShadNetUserID,
		Snapshot:       &snapshot,
	}
	b, e := json.Marshal(payload)
	if e != nil {
		http.Error(w, "could not encode import snapshot", http.StatusInternalServerError)
		return
	}
	req, e := http.NewRequestWithContext(r.Context(), http.MethodPost, strings.TrimRight(c.APIURL, "/")+"/AdAstra/Import/", bytes.NewReader(b))
	if e != nil {
		http.Error(w, "invalid environment configuration", http.StatusInternalServerError)
		return
	}
	ts := strconv.FormatInt(time.Now().Unix(), 10)
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set(importTimestampHeader, ts)
	req.Header.Set(importSignatureHeader, hex.EncodeToString(identity.ImportSignature(c.Secret, c.ID, uid, ts, b)))

	resp, e := s.HTTP.Do(req)
	if e != nil {
		http.Error(w, "environment unavailable", http.StatusBadGateway)
		return
	}
	var result struct {
		ErrorCode int    `json:"ErrorCode"`
		Message   string `json:"Message"`
		Response  struct {
			AlreadyImported bool     `json:"alreadyImported"`
			Warnings        []string `json:"warnings"`
		} `json:"Response"`
	}
	defer resp.Body.Close()
	if e = json.NewDecoder(io.LimitReader(resp.Body, 16<<20)).Decode(&result); e != nil {
		http.Error(w, "Invalid import response from environment", http.StatusBadGateway)
		return
	}
	if resp.StatusCode != http.StatusOK || result.ErrorCode != 1 {
		message := "Import could not be completed."
		if result.Message != "" {
			message = "Import failed: " + result.Message
		}
		s.notice(w, r, message)
		return
	}
	warnings, _ := json.Marshal(result.Response.Warnings)
	s.Sessions.Put(r.Context(), "import_warnings", string(warnings))
	message := "Character imported."
	if result.Response.AlreadyImported {
		message = "This character has already been imported."
	}
	s.notice(w, r, message)
}

func (s *Server) importStatus(w http.ResponseWriter, r *http.Request) {
	if s.require(w, r) == "" {
		return
	}
	s.inventoryProxy(w, r, r.URL.Query().Get("environment"), http.MethodGet, "/AdAstra/Import/", nil)
}

func decodeResponse(resp *http.Response, out any) error {
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("upstream HTTP %d", resp.StatusCode)
	}
	return json.NewDecoder(io.LimitReader(resp.Body, 16<<20)).Decode(out)
}
