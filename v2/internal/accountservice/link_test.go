package accountservice

import (
	"context"
	"errors"
	"testing"
)

// Each Ad Astra account holds one Bungie identity. Linking a second one is
// refused with an explanation and leaves the original link usable.
func TestSecondBungieLinkIsRefusedClearly(t *testing.T) {
	ctx := context.Background()
	auth, _ := testService(t)
	addUser(t, auth, "alice")
	addUser(t, auth, "bob")
	if err := auth.Store.linkBungie(ctx, "alice", "99", "Alice", ""); err != nil {
		t.Fatal(err)
	}
	err := auth.Store.linkBungie(ctx, "alice", "100", "Alice Alt", "")
	if !errors.Is(err, errBungieLinkConflict) {
		t.Fatal("second Bungie identity was not refused clearly:", err)
	}
	if err := auth.Store.linkBungie(ctx, "alice", "99", "Alice Renamed", "renewed"); err != nil {
		t.Fatal("refreshing the existing link failed:", err)
	}
	if err := auth.Store.linkBungie(ctx, "bob", "99", "Bob", "foreign"); !errors.Is(err, errBungieLinkConflict) {
		t.Fatalf("second user could claim a linked Bungie identity: %v", err)
	}
	var owner, credential string
	if err := auth.Store.row(ctx, `SELECT user_id,credential FROM aa_bungie_links WHERE external_id='99'`).Scan(&owner, &credential); err != nil || owner != "alice" || credential != "renewed" {
		t.Fatalf("link changed owner or grant: %q %q %v", owner, credential, err)
	}
}
