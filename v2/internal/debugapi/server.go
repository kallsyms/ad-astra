package debugapi

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/kallsyms/ad-astra/v2/internal/bap"
	"github.com/kallsyms/ad-astra/v2/internal/db"
)

type Dispatcher interface {
	DispatchDebugEvent(context.Context, bap.DebugEvent) (map[string]any, error)
}

// ScriptReloader reloads live JavaScript mission scripts across active
// activity instances.
type ScriptReloader interface {
	ReloadMissionScripts(context.Context) (bap.ScriptReloadReport, error)
}

type Server struct {
	Store         *db.Store
	Dispatcher    Dispatcher
	Reloader      ScriptReloader
	AccountAccess *AccountAccess
}

type debugUint16Param struct {
	Value uint16
	Set   bool
}

type debugUint32Param struct {
	Value uint32
	Set   bool
}

func (p *debugUint16Param) UnmarshalJSON(raw []byte) error {
	parsed, set, err := parseDebugUintParam(raw, 16)
	if err != nil || !set {
		return err
	}
	p.Value = uint16(parsed)
	p.Set = true
	return nil
}

func (p *debugUint32Param) UnmarshalJSON(raw []byte) error {
	parsed, set, err := parseDebugUintParam(raw, 32)
	if err != nil || !set {
		return err
	}
	p.Value = uint32(parsed)
	p.Set = true
	return nil
}

func parseDebugUintParam(raw []byte, bitSize int) (uint64, bool, error) {
	text := strings.TrimSpace(string(raw))
	if text == "" || text == "null" {
		return 0, false, nil
	}
	var parsed uint64
	var err error
	if strings.HasPrefix(text, `"`) {
		var value string
		if err := json.Unmarshal(raw, &value); err != nil {
			return 0, false, err
		}
		if strings.TrimSpace(value) == "" {
			return 0, false, nil
		}
		parsed, err = parseFlexibleUint(value, bitSize)
	} else {
		parsed, err = strconv.ParseUint(text, 10, bitSize)
	}
	if err != nil {
		return 0, false, err
	}
	return parsed, true, nil
}

// Handler returns an http.Handler with all debug/sandbox routes registered
// declaratively on an http.ServeMux. Account-scoped operations require
// AccountAccess to be configured.
func (s *Server) Handler() http.Handler {
	return s.newMux(true)
}

// ServeHTTP dispatches HTTP requests through Handler().
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.Handler().ServeHTTP(w, r)
}

// ServeOperation serves one account-scoped Sandbox operation. The unscoped
// /debug/ surface is retired; every request is validated against the
// authenticated account in AccountAccess.
func (s *Server) ServeOperation(w http.ResponseWriter, r *http.Request, operation string) {
	if s.AccountAccess == nil || !IsSandboxOperation(operation) {
		http.NotFound(w, r)
		return
	}
	if err := s.validateQuery(r); err != nil {
		s.writeError(w, http.StatusForbidden, err)
		return
	}
	reqCopy := r.Clone(r.Context())
	reqCopy.URL.Path = "/" + operation
	s.newMux(false).ServeHTTP(w, reqCopy)
}

func (s *Server) newMux(enforceAccess bool) *http.ServeMux {
	mux := http.NewServeMux()
	register := func(pattern string, handler http.HandlerFunc, methods ...string) {
		wrapped := s.requireMethods(handler, methods...)
		if enforceAccess {
			wrapped = s.withAccountAccess(wrapped)
		}
		mux.HandleFunc(pattern, wrapped)
	}

	register("/characters", s.handleCharacters, http.MethodGet)
	register("/items", s.handleItems, http.MethodGet)
	register("/bounties", s.handleBounties, http.MethodGet, http.MethodPost)
	register("/quests/progress", func(w http.ResponseWriter, r *http.Request) {
		s.handleQuestProgress(w, r, false)
	}, http.MethodGet, http.MethodPost)
	register("/bounties/progress", func(w http.ResponseWriter, r *http.Request) {
		s.handleQuestProgress(w, r, true)
	}, http.MethodGet, http.MethodPost)
	register("/quests", s.handleQuests, http.MethodGet, http.MethodPost)
	register("/quests/vendor_actions", s.handleQuestVendorActions, http.MethodGet)
	register("/unlock_flags", s.handleUnlockFlags, http.MethodGet)
	register("/character_unlock_flags", s.handleCharacterUnlockFlags, http.MethodGet, http.MethodPost)
	register("/events", s.handleEvent, http.MethodPost)
	register("/item_received", s.handleItemReceived, http.MethodPost)
	register("/last_destination", s.handleLastDestination, http.MethodPost)
	register("/quest_progression", s.handleQuestProgression, http.MethodPost)

	reloadHandler := s.requireMethods(s.handleReloadScripts, http.MethodPost)
	if enforceAccess {
		reloadHandler = s.withOptionalQueryValidation(reloadHandler)
	}
	mux.HandleFunc("/reload_scripts", reloadHandler)
	return mux
}

func (s *Server) requireMethods(next http.HandlerFunc, allowed ...string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !slices.Contains(allowed, r.Method) {
			http.NotFound(w, r)
			return
		}
		next(w, r)
	}
}

func (s *Server) withAccountAccess(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if s.AccountAccess == nil {
			http.NotFound(w, r)
			return
		}
		if err := s.validateQuery(r); err != nil {
			s.writeError(w, http.StatusForbidden, err)
			return
		}
		next(w, r)
	}
}

func (s *Server) withOptionalQueryValidation(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if s.AccountAccess != nil {
			if err := s.validateQuery(r); err != nil {
				s.writeError(w, http.StatusForbidden, err)
				return
			}
		}
		next(w, r)
	}
}

func (s *Server) handleCharacters(w http.ResponseWriter, r *http.Request) {
	characters, err := s.Store.ListCharacters(r.Context())
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, err)
		return
	}
	s.writeJSON(w, http.StatusOK, characters)
}

func (s *Server) debugCharacterAccount(ctx context.Context, characterID string) (db.Account, db.Character, error) {
	var character db.Character
	var err error
	if strings.TrimSpace(characterID) == "" {
		_, character, err = s.Store.SelectedAccount(ctx)
	} else {
		character, err = s.Store.Character(ctx, strings.TrimSpace(characterID))
	}
	if err != nil {
		return db.Account{}, db.Character{}, err
	}
	account, err := s.Store.Account(ctx, character.AccountID)
	if err != nil {
		return db.Account{}, db.Character{}, fmt.Errorf("character account: %w", err)
	}
	if strings.TrimSpace(account.ParentKeyHex) == "" {
		return db.Account{}, db.Character{}, fmt.Errorf("character account %q has no parent key", account.ID)
	}
	return account, character, nil
}

func normalizeRuntimeKeyHex(value string) (string, error) {
	text := strings.TrimSpace(strings.ToLower(value))
	if text == "" {
		return "", nil
	}
	text = strings.TrimPrefix(text, "0x")
	parsed, err := strconv.ParseUint(text, 16, 64)
	if err != nil {
		return "", fmt.Errorf("runtime_key_hex: %w", err)
	}
	return fmt.Sprintf("%016x", parsed), nil
}

func parseFlexibleUint(value string, bitSize int) (uint64, error) {
	text := strings.TrimSpace(strings.ToLower(value))
	if text == "" {
		return 0, fmt.Errorf("empty integer")
	}
	if strings.HasPrefix(text, "0x") {
		return strconv.ParseUint(text, 0, bitSize)
	}
	base := 10
	if strings.ContainsAny(text, "abcdef") {
		base = 16
	}
	return strconv.ParseUint(text, base, bitSize)
}

func queryBool(r *http.Request, name string) (bool, error) {
	text := strings.TrimSpace(r.URL.Query().Get(name))
	if text == "" {
		return false, nil
	}
	value, err := strconv.ParseBool(text)
	if err != nil {
		return false, fmt.Errorf("%s: %w", name, err)
	}
	return value, nil
}

func (s *Server) decodeJSON(r *http.Request, value any, strict bool) error {
	return s.decodeRequest(r, value, strict)
}

func (s *Server) writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func isDatabaseDriverError(err error) bool {
	if err == nil {
		return false
	}
	var sqlState interface{ SQLState() string }
	if errors.As(err, &sqlState) {
		return true
	}
	msg := err.Error()
	return strings.Contains(msg, "SQL logic error") ||
		strings.Contains(msg, "sqlite") ||
		strings.Contains(msg, "SQLITE_") ||
		strings.Contains(msg, "database is closed") ||
		strings.Contains(msg, "database is locked")
}

func (s *Server) writeError(w http.ResponseWriter, status int, err error) {
	if boundary, ok := err.(*requestError); ok {
		if s.AccountAccess != nil && s.AccountAccess.WriteError != nil {
			s.AccountAccess.WriteError(w, boundary.status, boundary.message)
			return
		}
		s.writeJSON(w, boundary.status, map[string]any{"error": boundary.message})
		return
	}
	if status >= http.StatusInternalServerError {
		slog.Error("sandbox internal error", "status", status, "err", err)
		s.writeJSON(w, status, map[string]any{"error": http.StatusText(status)})
		return
	}
	if errors.Is(err, sql.ErrNoRows) {
		s.writeJSON(w, status, map[string]any{"error": "resource not found"})
		return
	}
	if isDatabaseDriverError(err) {
		slog.Error("sandbox database error", "status", status, "err", err)
		s.writeJSON(w, http.StatusInternalServerError, map[string]any{"error": http.StatusText(http.StatusInternalServerError)})
		return
	}
	s.writeJSON(w, status, map[string]any{"error": err.Error()})
}
