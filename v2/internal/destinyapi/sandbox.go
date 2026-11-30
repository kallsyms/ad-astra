package destinyapi

import (
	"context"
	"net/http"
	"strings"

	"github.com/kallsyms/ad-astra/v2/internal/bap"
	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/debugapi"
	"github.com/kallsyms/ad-astra/v2/internal/identity"
)

type accountDispatcher struct {
	registry *bap.Registry
	account  string
}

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
		fail(w, http.StatusNotFound, "Sandbox is disabled")
		return
	}
	route := strings.TrimPrefix(r.URL.Path, "/Sandbox/")
	if !debugapi.IsSandboxOperation(route) {
		fail(w, http.StatusNotFound, "Unknown sandbox operation")
		return
	}
	if route == debugapi.ReloadScriptsOperation && !s.AllowScriptReload {
		fail(w, http.StatusNotFound, "Script hot-reload is disabled")
		return
	}
	s.requireOwnedAccount(http.StatusForbidden, func(w http.ResponseWriter, r *http.Request, _ identity.Principal, scoped *db.Store, a db.Account) {
		var reloader debugapi.ScriptReloader
		if s.Registry != nil && s.AllowScriptReload {
			reloader = s.Registry
		}
		handler := debugapi.Server{
			Store:      scoped,
			Dispatcher: accountDispatcher{s.Registry, a.ID},
			Reloader:   reloader,
			AccountAccess: &debugapi.AccountAccess{
				AccountID: a.ID,
				ItemOwner: func(ctx context.Context, key string) (string, error) {
					item, err := s.Store.ItemByRuntimeKey(ctx, key)
					return item.OwnerAccountID, err
				},
				WriteError: fail,
			},
		}
		handler.ServeOperation(w, r, route)
	}).ServeHTTP(w, r)
}
