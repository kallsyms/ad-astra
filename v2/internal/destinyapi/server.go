// Package destinyapi projects database state through the Destiny 1 Platform API.
package destinyapi

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/kallsyms/ad-astra/v2/internal/bap"
	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/identity"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
	"github.com/kallsyms/ad-astra/v2/internal/observability"
)

type Authenticator interface {
	Authenticate(context.Context, string) (identity.Principal, error)
}
type Server struct {
	Metrics   *observability.Metrics
	APIOrigin string
	Store     *db.Store
	Auth      Authenticator
	Identity  identity.Client
	Sandbox   bool
	Registry  *bap.Registry
}

func id(hex string) string {
	n, e := strconv.ParseUint(strings.TrimPrefix(hex, "0x"), 16, 64)
	if e != nil {
		return "0"
	}
	return strconv.FormatUint(n, 10)
}
func key(decimal string) (string, error) {
	n, e := strconv.ParseUint(decimal, 10, 64)
	if e != nil || n == 0 {
		return "", errors.New("invalid Destiny ID")
	}
	return fmt.Sprintf("%016x", n), nil
}
func reply(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{"Response": v, "ErrorCode": 1, "ThrottleSeconds": 0, "ErrorStatus": "Success", "Message": "Ok", "MessageData": map[string]string{}})
}
func data(w http.ResponseWriter, v any) { reply(w, map[string]any{"data": v}) }
func fail(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]any{"ErrorCode": status, "ThrottleSeconds": 0, "ErrorStatus": http.StatusText(status), "Message": message, "MessageData": map[string]string{}})
}
func decode(r *http.Request, v any) error {
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	if e := d.Decode(v); e != nil {
		return e
	}
	if d.Decode(new(any)) != io.EOF {
		return errors.New("trailing JSON")
	}
	return nil
}
func (s *Server) authenticate(w http.ResponseWriter, r *http.Request) (identity.Principal, bool) {
	result := "rejected"
	defer func() { s.Metrics.Auth("api_bearer", result) }()
	if s.Auth == nil {
		result = "unavailable"
		fail(w, 503, "Ad Astra identity service is not configured")
		return identity.Principal{}, false
	}
	token := identity.Bearer(r)
	if token == "" {
		w.Header().Set("WWW-Authenticate", "Bearer")
		fail(w, 401, "Ad Astra bearer token required")
		return identity.Principal{}, false
	}
	p, e := s.Auth.Authenticate(r.Context(), token)
	if e != nil || !p.Active {
		fail(w, 401, "Valid Ad Astra token required")
		return p, false
	}
	result = "success"
	return p, true
}
func (s *Server) owned(ctx context.Context, p identity.Principal, accountID string) bool {
	for _, l := range p.RPCN {
		a, e := s.Store.FindRPCNAccount(ctx, l.Issuer, l.UserID)
		if e == nil && a.ID == accountID {
			return true
		}
	}
	return false
}
func (s *Server) account(ctx context.Context, membership string) (db.Account, error) {
	key, err := strconv.ParseUint(membership, 10, 64)
	if err != nil {
		return db.Account{}, errors.New("invalid membership ID")
	}
	return s.Store.AccountByParentKey(ctx, key)
}
func character(ctx context.Context, store *db.Store, publicID string) (db.Character, error) {
	k, err := key(publicID)
	if err != nil {
		return db.Character{}, errors.New("character not found")
	}
	c, err := store.CharacterByRuntimeKey(ctx, k)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return db.Character{}, errors.New("character not found")
		}
		return db.Character{}, err
	}
	return c, nil
}
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 2<<20)
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	path := r.URL.Path
	if strings.TrimPrefix(path, "/D1") == "/Platform/User/GetMembershipsForCurrentUser/" {
		if r.Method != http.MethodGet {
			fail(w, 405, "GET required")
			return
		}
		s.currentMemberships(w, r)
		return
	}
	if strings.HasPrefix(path, "/Sandbox/") {
		s.sandbox(w, r)
		return
	}
	if path == "/AdAstra/Authorize/" || path == "/AdAstra/Callback/" {
		s.browserAuthorization(w, r)
		return
	}
	if path == "/AdAstra/Import/" {
		if r.Method == http.MethodGet {
			s.importStatus(w, r)
			return
		}
		s.importCharacter(w, r)
		return
	}
	path = strings.TrimPrefix(path, "/D1")
	if !strings.HasPrefix(path, "/Platform/Destiny/") {
		fail(w, 404, "Unknown endpoint")
		return
	}
	parts := strings.Split(strings.Trim(strings.TrimPrefix(path, "/Platform/Destiny/"), "/"), "/")
	if r.Method == "POST" && len(parts) == 1 {
		s.mutate(w, r, parts[0])
		return
	}
	if r.Method != "GET" {
		fail(w, 405, "Method not allowed")
		return
	}
	if len(parts) == 3 && parts[0] == "SearchDestinyPlayer" {
		if parts[1] != "2" {
			reply(w, []any{})
			return
		}
		accounts, e := s.Store.AccountsByDisplayName(r.Context(), parts[2])
		if e != nil {
			fail(w, 500, "Database unavailable")
			return
		}
		out := make([]any, 0, len(accounts))
		for _, a := range accounts {
			out = append(out, map[string]any{"membershipType": investment.MembershipPlayStation, "membershipId": id(a.ParentKeyHex), "displayName": a.DisplayName, "iconPath": ""})
		}
		reply(w, out)
		return
	}
	if len(parts) >= 3 && parts[0] == "2" && parts[1] == "Account" {
		a, e := s.account(r.Context(), parts[2])
		if e != nil {
			fail(w, 404, "Account not found")
			return
		}
		scoped, e := s.Store.WithAccount(r.Context(), a.ID)
		if e != nil {
			fail(w, 500, "Account unavailable")
			return
		}
		if len(parts) == 3 || (len(parts) == 4 && parts[3] == "Summary") {
			s.accountView(w, r, scoped, a)
			return
		}
		if len(parts) == 4 && parts[3] == "Items" {
			items, e := scoped.ListItems(r.Context())
			if e != nil {
				fail(w, 500, "Inventory unavailable")
				return
			}
			out := []any{}
			for _, i := range items {
				if i.Container == "vault" {
					continue
				}
				out = append(out, itemView(r.Context(), scoped, i))
			}
			chars, e := scoped.ListCharacters(r.Context())
			if e != nil {
				fail(w, 500, "Roster unavailable")
				return
			}
			views := []any{}
			for _, c := range chars {
				view, err := storedCharView(r.Context(), scoped, a, c)
				if err != nil {
					fail(w, 500, "Character unavailable")
					return
				}
				views = append(views, view)
			}
			data(w, map[string]any{"items": out, "characters": views})
			return
		}
		if len(parts) >= 5 && parts[3] == "Character" {
			c, e := character(r.Context(), scoped, parts[4])
			if e != nil {
				fail(w, 404, "Character not found")
				return
			}
			if len(parts) == 5 {
				view, err := storedCharView(r.Context(), scoped, a, c)
				if err != nil {
					fail(w, 500, "Character unavailable")
					return
				}
				data(w, view)
				return
			}
			switch parts[5] {
			case "Inventory":
				if len(parts) == 6 || (len(parts) == 7 && parts[6] == "Summary") {
					s.inventory(w, r, scoped, c, false, len(parts) == 7)
					return
				}
				if len(parts) == 7 {
					k, e := key(parts[6])
					if e != nil {
						fail(w, 400, e.Error())
						return
					}
					i, e := scoped.ItemByRuntimeKey(r.Context(), k)
					if e != nil || i.CharacterID != c.ID || i.Container == "vault" {
						fail(w, 404, "Item not found")
						return
					}
					data(w, map[string]any{"item": itemView(r.Context(), scoped, i)})
					return
				}
			case "Activities":
				if len(parts) == 6 {
					activities, err := scoped.ImportedActivityAccess(r.Context(), c.ID)
					if err != nil {
						fail(w, 500, "Activities unavailable")
						return
					}
					data(w, map[string]any{"available": activities})
					return
				}
			case "Progression":
				if len(parts) == 6 {
					s.progression(w, r, scoped, c)
					return
				}
			}
		}
	}
	if (len(parts) == 3 || (len(parts) == 4 && parts[3] == "Summary")) && parts[0] == "2" && parts[1] == "MyAccount" && parts[2] == "Vault" {
		p, ok := s.authenticate(w, r)
		if !ok {
			return
		}
		a, e := s.chooseAccount(r.Context(), p, r.URL.Query().Get("membershipId"))
		if e != nil {
			fail(w, 400, e.Error())
			return
		}
		scoped, e := s.Store.WithAccount(r.Context(), a.ID)
		if e != nil {
			fail(w, 500, "Account unavailable")
			return
		}
		s.inventory(w, r, scoped, db.Character{}, true, len(parts) == 4)
		return
	}
	fail(w, 404, "This Destiny endpoint is not implemented")
}
func (s *Server) chooseAccount(ctx context.Context, p identity.Principal, membership string) (db.Account, error) {
	if membership != "" {
		a, e := s.account(ctx, membership)
		if e != nil || !s.owned(ctx, p, a.ID) {
			return db.Account{}, errors.New("account not owned")
		}
		return a, nil
	}
	if len(p.RPCN) != 1 {
		return db.Account{}, errors.New("membershipId required when multiple RPCN accounts are linked")
	}
	l := p.RPCN[0]
	account, err := s.Store.FindRPCNAccount(ctx, l.Issuer, l.UserID)
	if errors.Is(err, sql.ErrNoRows) {
		return db.Account{}, errors.New("linked RPCN account has no game account; sign in to the game or import a character first")
	}
	return account, err
}
func (s *Server) mutate(w http.ResponseWriter, r *http.Request, action string) {
	switch action {
	case "EquipItem", "EquipItems", "TransferItem", "SetLockState", "SetQuestTrackedState":
	default:
		fail(w, 404, "Unknown mutation")
		return
	}
	p, ok := s.authenticate(w, r)
	if !ok {
		return
	}
	var in struct {
		MembershipType    int      `json:"membershipType"`
		CharacterID       string   `json:"characterId"`
		ItemID            string   `json:"itemId"`
		ItemIDs           []string `json:"itemIds"`
		ItemReferenceHash uint32   `json:"itemReferenceHash"`
		StackSize         int      `json:"stackSize"`
		TransferToVault   bool     `json:"transferToVault"`
		State             bool     `json:"state"`
	}
	if e := decode(r, &in); e != nil {
		fail(w, 400, e.Error())
		return
	}
	if in.MembershipType != investment.MembershipPlayStation {
		fail(w, 400, "RPCN membershipType is 2")
		return
	}
	c, e := character(r.Context(), s.Store, in.CharacterID)
	if e != nil || !s.owned(r.Context(), p, c.AccountID) {
		fail(w, 403, "Character is not owned by the authenticated account")
		return
	}
	scoped, e := s.Store.WithAccount(r.Context(), c.AccountID)
	if e != nil {
		fail(w, 500, "Account unavailable")
		return
	}
	input := db.APIMutation{Action: action, CharacterID: c.ID, ItemHash: in.ItemReferenceHash, Amount: in.StackSize, ToVault: in.TransferToVault, State: in.State}
	if action == "EquipItems" {
		if len(in.ItemIDs) == 0 {
			fail(w, 400, "itemIds required")
			return
		}
		for _, i := range in.ItemIDs {
			k, err := key(i)
			if err != nil {
				fail(w, 400, err.Error())
				return
			}
			input.ItemKeys = append(input.ItemKeys, k)
		}
	} else {
		input.ItemKey, e = key(in.ItemID)
		if e != nil {
			fail(w, 400, e.Error())
			return
		}
	}
	if e = scoped.APIMutate(r.Context(), input); e != nil {
		fail(w, 400, e.Error())
		return
	}
	if e := s.sync(r.Context(), c.AccountID); e != nil {
		w.Header().Set("X-Ad-Astra-Delivery", "deferred")
		slog.Warn("API mutation persisted; live delivery deferred", "account_id", c.AccountID, "error", e)
	}
	if action == "EquipItems" {
		out := []any{}
		for _, i := range in.ItemIDs {
			out = append(out, map[string]any{"itemInstanceId": i, "equipStatus": 1})
		}
		reply(w, map[string]any{"equipResults": out})
	} else {
		reply(w, 0)
	}
}
func (s *Server) sync(ctx context.Context, account string) error {
	if s.Registry == nil {
		return nil
	}
	_, e := s.Registry.DispatchAccountEvent(ctx, account, bap.DebugEvent{Type: "api_inventory_sync"})
	return e
}
func (s *Server) importCharacter(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		fail(w, 405, "POST required")
		return
	}
	p, ok := s.authenticate(w, r)
	if !ok {
		return
	}
	var in struct {
		Token          string `json:"token,omitempty"`
		MembershipType int    `json:"membershipType"`
		MembershipID   string `json:"membershipId"`
		CharacterID    string `json:"characterId"`
		RPCNIssuer     string `json:"rpcnIssuer"`
		RPCNUserID     string `json:"rpcnUserId"`
	}
	if e := decode(r, &in); e != nil {
		fail(w, 400, e.Error())
		return
	}
	var link *identity.RPCNLink
	for i := range p.RPCN {
		if p.RPCN[i].Issuer == in.RPCNIssuer && p.RPCN[i].UserID == in.RPCNUserID {
			link = &p.RPCN[i]
			break
		}
	}
	if link == nil {
		fail(w, 403, "RPCN account is not linked to this user")
		return
	}
	in.Token = identity.Bearer(r)
	var snapshot identity.Snapshot
	if e := s.Identity.Call(r.Context(), "/internal/import", in, &snapshot); e != nil {
		slog.Warn("import snapshot fetch failed", "error", e)
		if strings.HasPrefix(e.Error(), "identity service rejected request (") {
			fail(w, 400, e.Error())
			return
		}
		fail(w, 502, "Identity service unavailable")
		return
	}
	if snapshot.Character.Base.CharacterID != in.CharacterID || snapshot.MembershipID != in.MembershipID || snapshot.MembershipType != in.MembershipType {
		fail(w, 502, "Upstream snapshot identity mismatch")
		return
	}
	a, e := s.Store.ResolveRPCNAccount(r.Context(), link.Issuer, link.UserID, link.OnlineID)
	if e != nil {
		fail(w, 500, "Account unavailable")
		return
	}
	scoped, e := s.Store.WithAccount(r.Context(), a.ID)
	if e != nil {
		fail(w, 500, "Account unavailable")
		return
	}
	result, e := scoped.ImportBungieCharacter(r.Context(), snapshot)
	if e != nil {
		fail(w, 409, e.Error())
		return
	}
	reply(w, result)
}
