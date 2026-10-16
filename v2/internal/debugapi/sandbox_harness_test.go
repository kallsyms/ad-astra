package debugapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/db"
)

// sandboxServer scopes a server to the store's current account exactly as
// destinyapi's /Sandbox/ adapter does for an authenticated caller.
func sandboxServer(t *testing.T, root *db.Store, dispatcher Dispatcher) *Server {
	t.Helper()
	account, err := root.CurrentAccount(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return sandboxServerFor(t, root, account.ID, dispatcher)
}

// sandboxServerFor scopes a server to an explicit account of a multi-account store.
func sandboxServerFor(t *testing.T, root *db.Store, accountID string, dispatcher Dispatcher) *Server {
	t.Helper()
	account, err := root.Account(context.Background(), accountID)
	if err != nil {
		t.Fatal(err)
	}
	scoped, err := root.WithAccount(context.Background(), account.ID)
	if err != nil {
		t.Fatal(err)
	}
	return &Server{
		Store:      scoped,
		Dispatcher: dispatcher,
		AccountAccess: &AccountAccess{
			AccountID: account.ID,
			ItemOwner: func(ctx context.Context, key string) (string, error) {
				item, err := root.ItemByRuntimeKey(ctx, key)
				return item.OwnerAccountID, err
			},
			WriteError: func(w http.ResponseWriter, status int, message string) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(status)
				_ = json.NewEncoder(w).Encode(map[string]any{"error": message})
			},
		},
	}
}

// serveSandbox sends one request to /Sandbox/<operation> through the
// production operation dispatcher.
func serveSandbox(server *Server, rec *httptest.ResponseRecorder, r *http.Request) {
	server.ServeOperation(rec, r, strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/Sandbox/"), "/"))
}
