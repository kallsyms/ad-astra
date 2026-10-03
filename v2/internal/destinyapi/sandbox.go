package destinyapi

import (
	"context"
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
	if !debugapi.IsSandboxOperation(route) {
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
	handler := debugapi.Server{
		Store:      scoped,
		Dispatcher: accountDispatcher{s.Registry, a.ID},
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
}
