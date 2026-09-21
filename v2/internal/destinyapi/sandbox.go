package destinyapi

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/kallsyms/ad-astra/v2/internal/bap"
	"github.com/kallsyms/ad-astra/v2/internal/debugapi"
)

type accountDispatcher struct {
	registry *bap.Registry
	account  string
}

func (d accountDispatcher) Sessions() []bap.SessionInfo { return nil }
func (d accountDispatcher) DispatchDebugEvent(ctx context.Context, e bap.DebugEvent) (map[string]any, error) {
	if d.registry == nil {
		return map[string]any{"sessions": 0}, nil
	}
	switch e.Type {
	case "grant_item", "equip_item", "move_item":
		e.Type = "api_inventory_sync"
	}
	return d.registry.DispatchAccountEvent(ctx, d.account, e)
}
func (s *Server) sandbox(w http.ResponseWriter, r *http.Request) {
	if !s.Sandbox {
		fail(w, 404, "Sandbox is disabled")
		return
	}
	route := strings.TrimPrefix(r.URL.Path, "/Sandbox/")
	allowed := map[string]bool{"characters": true, "items": true, "quests": true, "quests/progress": true, "bounties": true, "bounties/progress": true, "character_unlock_flags": true, "unlock_flags": true, "item_received": true, "quest_progression": true, "last_destination": true, "events": true}
	if !allowed[route] {
		fail(w, 404, "Unknown sandbox operation")
		return
	}
	p, ok := s.authenticate(w, r)
	if !ok {
		return
	}
	a, e := s.chooseAccount(r.Context(), p, r.URL.Query().Get("membershipId"))
	if e != nil {
		fail(w, 403, e.Error())
		return
	}
	scoped, e := s.Store.WithAccount(r.Context(), a.ID)
	if e != nil {
		fail(w, 500, "Account unavailable")
		return
	}
	// The old handlers accept explicit database IDs nested in item/reference
	// payloads. Validate them before handing over an account-scoped Store.
	validate := func(k, v string) error {
		if v == "" {
			return nil
		}
		switch strings.ToLower(k) {
		case "owner_account_id", "account_id":
			if v != a.ID {
				return fmt.Errorf("account not owned")
			}
		case "character_id":
			if _, e := scoped.Character(r.Context(), v); e != nil {
				return fmt.Errorf("character not owned")
			}
		case "session_id":
			return fmt.Errorf("sandbox dispatch targets the authenticated account automatically")
		case "runtime_key_hex", "engram_runtime_key_hex", "decrypted_runtime_key_hex":
			i, e := s.Store.ItemByRuntimeKey(r.Context(), strings.TrimPrefix(strings.ToLower(v), "0x"))
			if e == nil && i.OwnerAccountID != a.ID {
				return fmt.Errorf("runtime item not owned")
			}
		}
		return nil
	}
	for k, vs := range r.URL.Query() {
		for _, v := range vs {
			if e = validate(k, v); e != nil {
				fail(w, 403, e.Error())
				return
			}
		}
	}
	var raw []byte
	if r.Method == "POST" {
		raw, e = io.ReadAll(r.Body)
		if e != nil {
			fail(w, 400, "Invalid body")
			return
		}
		var doc any
		dec := json.NewDecoder(bytes.NewReader(raw))
		dec.UseNumber()
		if e = dec.Decode(&doc); e != nil {
			fail(w, 400, "Invalid JSON")
			return
		}
		if dec.Decode(new(any)) != io.EOF {
			fail(w, 400, "Trailing JSON")
			return
		}
		var walk func(any) error
		walk = func(v any) error {
			switch x := v.(type) {
			case map[string]any:
				for k, v := range x {
					if text, ok := v.(string); ok {
						if e := validate(k, text); e != nil {
							return e
						}
					}
					if e := walk(v); e != nil {
						return e
					}
				}
			case []any:
				for _, v := range x {
					if e := walk(v); e != nil {
						return e
					}
				}
			}
			return nil
		}
		if e = walk(doc); e != nil {
			fail(w, 403, e.Error())
			return
		}
		if route == "events" {
			m, ok := doc.(map[string]any)
			if !ok {
				fail(w, 400, "Expected object")
				return
			}
			kind, _ := m["type"].(string)
			if kind != "grant_item" && kind != "equip_item" && kind != "move_item" && kind != "quest_objective_probe" {
				fail(w, 400, "Raw packet/event injection is not an account API")
				return
			}
		}
	}
	// Re-encode parsed JSON so duplicate/case-variant fields cannot bypass the
	// ownership pass while being merged differently by a downstream decoder.
	if len(raw) > 0 {
		var doc any
		dec := json.NewDecoder(bytes.NewReader(raw))
		dec.UseNumber()
		_ = dec.Decode(&doc)
		raw, _ = json.Marshal(doc)
	}
	rr := r.Clone(r.Context())
	rr.URL.Path = "/debug/" + route
	rr.Body = io.NopCloser(bytes.NewReader(raw))
	handler := debugapi.Server{Store: scoped, Dispatcher: accountDispatcher{s.Registry, a.ID}}
	handler.ServeHTTP(w, rr)
}
