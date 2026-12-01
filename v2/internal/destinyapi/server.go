// Package destinyapi projects database state through the Destiny 1 Platform API.
package destinyapi

import (
	"bytes"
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
	"sync"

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
	// AllowScriptReload exposes /Sandbox/reload_scripts. The reload is global
	// across every account's live instances, so it is development-only.
	AllowScriptReload bool

	muxOnce sync.Once
	mux     *http.ServeMux
}

type apiResponse struct {
	Response        any               `json:"Response"`
	ErrorCode       int               `json:"ErrorCode"`
	ThrottleSeconds int               `json:"ThrottleSeconds"`
	ErrorStatus     string            `json:"ErrorStatus"`
	Message         string            `json:"Message"`
	MessageData     map[string]string `json:"MessageData"`
}

type apiError struct {
	ErrorCode       int               `json:"ErrorCode"`
	ThrottleSeconds int               `json:"ThrottleSeconds"`
	ErrorStatus     string            `json:"ErrorStatus"`
	Message         string            `json:"Message"`
	MessageData     map[string]string `json:"MessageData"`
}

type dataEnvelope struct {
	Data any `json:"data"`
}

type equipResultDTO struct {
	ItemInstanceID string `json:"itemInstanceId"`
	EquipStatus    int    `json:"equipStatus"`
}

type equipItemsResponseDTO struct {
	EquipResults []equipResultDTO `json:"equipResults"`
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
	_ = json.NewEncoder(w).Encode(apiResponse{
		Response:        v,
		ErrorCode:       1,
		ThrottleSeconds: 0,
		ErrorStatus:     "Success",
		Message:         "Ok",
		MessageData:     map[string]string{},
	})
}

func data(w http.ResponseWriter, v any) { reply(w, dataEnvelope{Data: v}) }

func fail(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(apiError{
		ErrorCode:       status,
		ThrottleSeconds: 0,
		ErrorStatus:     http.StatusText(status),
		Message:         message,
		MessageData:     map[string]string{},
	})
}

func decode(r *http.Request, v any) error {
	return decodeReader(r.Body, v)
}

func decodeBytes(raw []byte, v any) error {
	return decodeReader(bytes.NewReader(raw), v)
}

func decodeReader(r io.Reader, v any) error {
	d := json.NewDecoder(r)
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
		fail(w, http.StatusServiceUnavailable, "Ad Astra identity service is not configured")
		return identity.Principal{}, false
	}
	token := identity.Bearer(r)
	if token == "" {
		w.Header().Set("WWW-Authenticate", "Bearer")
		fail(w, http.StatusUnauthorized, "Ad Astra bearer token required")
		return identity.Principal{}, false
	}
	p, e := s.Auth.Authenticate(r.Context(), token)
	if e != nil || !p.Active {
		fail(w, http.StatusUnauthorized, "Valid Ad Astra token required")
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
	k, err := strconv.ParseUint(membership, 10, 64)
	if err != nil {
		return db.Account{}, errors.New("invalid membership ID")
	}
	return s.Store.AccountByParentKey(ctx, k)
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

// methodOnly enforces a single HTTP method and returns the Destiny JSON 405
// envelope instead of net/http's plain-text 405 response.
func methodOnly(method string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != method {
			fail(w, http.StatusMethodNotAllowed, method+" required")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func methodDispatch(handlers map[string]http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h, ok := handlers[r.Method]
		if !ok {
			fail(w, http.StatusMethodNotAllowed, "Method not allowed")
			return
		}
		h.ServeHTTP(w, r)
	})
}

func (s *Server) requireAuth(next func(http.ResponseWriter, *http.Request, identity.Principal)) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p, ok := s.authenticate(w, r)
		if !ok {
			return
		}
		next(w, r, p)
	})
}

func (s *Server) requireOwnedAccount(errStatus int, next func(http.ResponseWriter, *http.Request, identity.Principal, *db.Store, db.Account)) http.Handler {
	return s.requireAuth(func(w http.ResponseWriter, r *http.Request, p identity.Principal) {
		a, err := s.chooseAccount(r.Context(), p, r.URL.Query().Get("membershipId"))
		if err != nil {
			fail(w, errStatus, err.Error())
			return
		}
		scoped, err := s.Store.WithAccount(r.Context(), a.ID)
		if err != nil {
			fail(w, http.StatusInternalServerError, "Account unavailable")
			return
		}
		next(w, r, p, scoped, a)
	})
}

func (s *Server) requireAccount(next func(http.ResponseWriter, *http.Request, *db.Store, db.Account)) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		a, err := s.account(r.Context(), r.PathValue("membershipId"))
		if err != nil {
			fail(w, http.StatusNotFound, "Account not found")
			return
		}
		scoped, err := s.Store.WithAccount(r.Context(), a.ID)
		if err != nil {
			fail(w, http.StatusInternalServerError, "Account unavailable")
			return
		}
		next(w, r, scoped, a)
	})
}

func (s *Server) requireCharacter(next func(http.ResponseWriter, *http.Request, *db.Store, db.Account, db.Character)) http.Handler {
	return s.requireAccount(func(w http.ResponseWriter, r *http.Request, scoped *db.Store, a db.Account) {
		c, err := character(r.Context(), scoped, r.PathValue("characterId"))
		if err != nil {
			fail(w, http.StatusNotFound, "Character not found")
			return
		}
		next(w, r, scoped, a, c)
	})
}

func registerExactD1(mux *http.ServeMux, pattern string, h http.Handler) {
	mux.Handle(pattern, h)
	mux.Handle("/D1"+pattern, h)
}

// registerDestiny registers a Destiny Platform route with and without the /D1
// prefix and with and without a trailing slash, avoiding 301 redirects.
func registerDestiny(mux *http.ServeMux, pattern string, h http.Handler) {
	trimmed := strings.TrimRight(pattern, "/")
	for _, prefix := range []string{"", "/D1"} {
		mux.Handle(prefix+trimmed, h)
		mux.Handle(prefix+trimmed+"/{$}", h)
	}
}

func (s *Server) router() *http.ServeMux {
	s.muxOnce.Do(func() {
		s.mux = s.buildMux()
	})
	return s.mux
}

func (s *Server) buildMux() *http.ServeMux {
	mux := http.NewServeMux()

	// --- Public browser OAuth endpoints ---
	mux.Handle("/AdAstra/Authorize/{$}", methodOnly(http.MethodGet, http.HandlerFunc(s.authorizeStart)))
	mux.Handle("/AdAstra/Callback/{$}", methodOnly(http.MethodGet, http.HandlerFunc(s.authorizeCallback)))

	// --- Public Destiny read endpoints ---
	registerDestiny(mux, "/Platform/Destiny/SearchDestinyPlayer/{membershipType}/{displayName}",
		methodOnly(http.MethodGet, http.HandlerFunc(s.handleSearchDestinyPlayer)))
	registerDestiny(mux, "/Platform/Destiny/2/Account/{membershipId}",
		methodOnly(http.MethodGet, s.requireAccount(s.accountView)))
	registerDestiny(mux, "/Platform/Destiny/2/Account/{membershipId}/Summary",
		methodOnly(http.MethodGet, s.requireAccount(s.accountView)))
	registerDestiny(mux, "/Platform/Destiny/2/Account/{membershipId}/Items",
		methodOnly(http.MethodGet, s.requireAccount(s.handleAccountItems)))
	registerDestiny(mux, "/Platform/Destiny/2/Account/{membershipId}/Character/{characterId}",
		methodOnly(http.MethodGet, s.requireCharacter(s.handleCharacter)))
	registerDestiny(mux, "/Platform/Destiny/2/Account/{membershipId}/Character/{characterId}/Inventory",
		methodOnly(http.MethodGet, s.requireCharacter(func(w http.ResponseWriter, r *http.Request, scoped *db.Store, _ db.Account, c db.Character) {
			s.inventory(w, r, scoped, c, false, false)
		})))
	registerDestiny(mux, "/Platform/Destiny/2/Account/{membershipId}/Character/{characterId}/Inventory/Summary",
		methodOnly(http.MethodGet, s.requireCharacter(func(w http.ResponseWriter, r *http.Request, scoped *db.Store, _ db.Account, c db.Character) {
			s.inventory(w, r, scoped, c, false, true)
		})))
	registerDestiny(mux, "/Platform/Destiny/2/Account/{membershipId}/Character/{characterId}/Inventory/{itemId}",
		methodOnly(http.MethodGet, s.requireCharacter(s.handleCharacterItem)))
	registerDestiny(mux, "/Platform/Destiny/2/Account/{membershipId}/Character/{characterId}/Activities",
		methodOnly(http.MethodGet, s.requireCharacter(s.handleCharacterActivities)))
	registerDestiny(mux, "/Platform/Destiny/2/Account/{membershipId}/Character/{characterId}/Progression",
		methodOnly(http.MethodGet, s.requireCharacter(func(w http.ResponseWriter, r *http.Request, scoped *db.Store, _ db.Account, c db.Character) {
			s.progression(w, r, scoped, c)
		})))

	// --- Authenticated endpoints ---
	registerExactD1(mux, "/Platform/User/GetMembershipsForCurrentUser/{$}",
		methodOnly(http.MethodGet, s.requireAuth(s.currentMemberships)))

	registerDestiny(mux, "/Platform/Destiny/2/MyAccount/Vault",
		methodOnly(http.MethodGet, s.requireOwnedAccount(http.StatusBadRequest, func(w http.ResponseWriter, r *http.Request, _ identity.Principal, scoped *db.Store, _ db.Account) {
			s.inventory(w, r, scoped, db.Character{}, true, false)
		})))
	registerDestiny(mux, "/Platform/Destiny/2/MyAccount/Vault/Summary",
		methodOnly(http.MethodGet, s.requireOwnedAccount(http.StatusBadRequest, func(w http.ResponseWriter, r *http.Request, _ identity.Principal, scoped *db.Store, _ db.Account) {
			s.inventory(w, r, scoped, db.Character{}, true, true)
		})))

	for _, action := range []string{"EquipItem", "EquipItems", "TransferItem", "PullFromPostmaster", "SetLockState", "SetQuestTrackedState"} {
		act := action
		registerDestiny(mux, "/Platform/Destiny/"+act,
			methodOnly(http.MethodPost, s.requireAuth(func(w http.ResponseWriter, r *http.Request, p identity.Principal) {
				s.mutate(w, r, p, act)
			})))
	}

	mux.Handle("/AdAstra/Import/{$}", methodDispatch(map[string]http.Handler{
		http.MethodGet:  s.requireAuth(s.importStatus),
		http.MethodPost: s.requireAuth(s.importCharacter),
	}))

	// Sandbox endpoints gate on s.Sandbox and operation allowlist before auth.
	mux.HandleFunc("/Sandbox/", s.sandbox)
	mux.HandleFunc("/Sandbox", s.handleNotFound)

	// Catch-all returns the Destiny JSON 404 envelope.
	mux.HandleFunc("/", s.handleNotFound)
	return mux
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	maxBody := int64(2 << 20)
	if r.URL.Path == "/AdAstra/Import/" {
		maxBody = 16 << 20
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxBody)
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	s.router().ServeHTTP(w, r)
}

func (s *Server) handleNotFound(w http.ResponseWriter, r *http.Request) {
	trimmed := strings.TrimPrefix(r.URL.Path, "/D1")
	if strings.HasPrefix(trimmed, "/Platform/Destiny/") {
		fail(w, http.StatusNotFound, "This Destiny endpoint is not implemented")
		return
	}
	fail(w, http.StatusNotFound, "Unknown endpoint")
}

func (s *Server) handleSearchDestinyPlayer(w http.ResponseWriter, r *http.Request) {
	if r.PathValue("membershipType") != "2" {
		reply(w, []membershipDTO{})
		return
	}
	accounts, err := s.Store.AccountsByDisplayName(r.Context(), r.PathValue("displayName"))
	if err != nil {
		fail(w, http.StatusInternalServerError, "Database unavailable")
		return
	}
	out := make([]membershipDTO, 0, len(accounts))
	for _, a := range accounts {
		out = append(out, membershipDTO{
			MembershipType: investment.MembershipPlayStation,
			MembershipID:   id(a.ParentKeyHex),
			DisplayName:    a.DisplayName,
			IconPath:       "",
		})
	}
	reply(w, out)
}

func (s *Server) handleAccountItems(w http.ResponseWriter, r *http.Request, scoped *db.Store, a db.Account) {
	items, err := scoped.ListItems(r.Context())
	if err != nil {
		fail(w, http.StatusInternalServerError, "Inventory unavailable")
		return
	}
	quests := newQuestProgressCache()
	out := make([]itemViewDTO, 0, len(items))
	for _, i := range items {
		if i.Container == "vault" {
			continue
		}
		out = append(out, itemViewWithQuests(r.Context(), scoped, i, quests))
	}
	chars, err := scoped.ListCharacters(r.Context())
	if err != nil {
		fail(w, http.StatusInternalServerError, "Roster unavailable")
		return
	}
	views := make([]characterViewDTO, 0, len(chars))
	for _, c := range chars {
		view, err := storedCharView(r.Context(), scoped, a, c)
		if err != nil {
			fail(w, http.StatusInternalServerError, "Character unavailable")
			return
		}
		views = append(views, view)
	}
	data(w, accountItemsDTO{Items: out, Characters: views})
}

func (s *Server) handleCharacter(w http.ResponseWriter, r *http.Request, scoped *db.Store, a db.Account, c db.Character) {
	view, err := storedCharView(r.Context(), scoped, a, c)
	if err != nil {
		fail(w, http.StatusInternalServerError, "Character unavailable")
		return
	}
	data(w, view)
}

func (s *Server) handleCharacterItem(w http.ResponseWriter, r *http.Request, scoped *db.Store, _ db.Account, c db.Character) {
	k, err := key(r.PathValue("itemId"))
	if err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	i, err := scoped.ItemByRuntimeKey(r.Context(), k)
	if err != nil || i.CharacterID != c.ID || i.Container == "vault" {
		fail(w, http.StatusNotFound, "Item not found")
		return
	}
	data(w, singleItemResponseDTO{Item: itemView(r.Context(), scoped, i)})
}

func (s *Server) handleCharacterActivities(w http.ResponseWriter, r *http.Request, scoped *db.Store, _ db.Account, c db.Character) {
	activities, err := scoped.ImportedActivityAccess(r.Context(), c.ID)
	if err != nil {
		fail(w, http.StatusInternalServerError, "Activities unavailable")
		return
	}
	data(w, activitiesResponseDTO{Available: activities})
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

func (s *Server) mutate(w http.ResponseWriter, r *http.Request, p identity.Principal, action string) {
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
		fail(w, http.StatusBadRequest, e.Error())
		return
	}
	if in.MembershipType != investment.MembershipPlayStation {
		fail(w, http.StatusBadRequest, "RPCN membershipType is 2")
		return
	}
	c, e := character(r.Context(), s.Store, in.CharacterID)
	if e != nil || !s.owned(r.Context(), p, c.AccountID) {
		fail(w, http.StatusForbidden, "Character is not owned by the authenticated account")
		return
	}
	scoped, e := s.Store.WithAccount(r.Context(), c.AccountID)
	if e != nil {
		fail(w, http.StatusInternalServerError, "Account unavailable")
		return
	}
	input := db.APIMutation{
		Action:      action,
		CharacterID: c.ID,
		ItemHash:    in.ItemReferenceHash,
		Amount:      in.StackSize,
		ToVault:     in.TransferToVault,
		State:       in.State,
	}
	if action == "EquipItems" {
		if len(in.ItemIDs) == 0 {
			fail(w, http.StatusBadRequest, "itemIds required")
			return
		}
		for _, i := range in.ItemIDs {
			k, err := key(i)
			if err != nil {
				fail(w, http.StatusBadRequest, err.Error())
				return
			}
			input.ItemKeys = append(input.ItemKeys, k)
		}
	} else {
		input.ItemKey, e = key(in.ItemID)
		if e != nil {
			fail(w, http.StatusBadRequest, e.Error())
			return
		}
	}
	if e = scoped.APIMutate(r.Context(), input); e != nil {
		fail(w, http.StatusBadRequest, e.Error())
		return
	}
	if e := s.sync(r.Context(), c.AccountID); e != nil {
		w.Header().Set("X-Ad-Astra-Delivery", "deferred")
		slog.Warn("API mutation persisted; live delivery deferred", "account_id", c.AccountID, "error", e)
	}
	if action == "EquipItems" {
		out := make([]equipResultDTO, 0, len(in.ItemIDs))
		for _, i := range in.ItemIDs {
			out = append(out, equipResultDTO{ItemInstanceID: i, EquipStatus: 1})
		}
		reply(w, equipItemsResponseDTO{EquipResults: out})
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
