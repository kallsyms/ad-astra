package accountservice

import (
	"context"
	"strings"
	"testing"
)

// Each Ad Astra account holds one Bungie identity. Linking a second one is
// refused with an explanation and leaves the original link usable.
func TestSecondBungieLinkIsRefusedClearly(t *testing.T) {
	ctx := context.Background()
	auth, _ := testService(t)
	addUser(t, auth, "alice")
	if err := auth.Store.link(ctx, "alice", "bungie", "bungie.net", "99", "Alice", ""); err != nil {
		t.Fatal(err)
	}
	err := auth.Store.link(ctx, "alice", "bungie", "bungie.net", "100", "Alice Alt", "")
	if err == nil || !strings.Contains(err.Error(), "already linked to a different Bungie account") {
		t.Fatal("second Bungie identity was not refused clearly:", err)
	}
	if err := auth.Store.link(ctx, "alice", "bungie", "bungie.net", "99", "Alice Renamed", ""); err != nil {
		t.Fatal("refreshing the existing link failed:", err)
	}
}
