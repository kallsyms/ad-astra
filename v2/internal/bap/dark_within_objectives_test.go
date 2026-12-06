package bap

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
	"github.com/kallsyms/ad-astra/v2/internal/testfixture/dbfixture"
)

func darkWithinGhostState(t *testing.T, a *activityInstance) map[string]any {
	t.Helper()
	ghost, _ := a.game.Snapshot().State["ghost"].(map[string]any)
	return ghost
}

// The Ghost deployment needs the owner's own 2934/2805 reports during
// deploy_ghost. A teammate's report must not count, and an earlier owned
// report must not consume the identity of the one that arrives in phase.
func TestDarkWithinGhostReportsRequireOwnerAndCurrentPhase(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	store, err := dbfixture.Open(ctx, filepath.Join(t.TempDir(), "dark-within.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	characters, err := store.ListCharacters(ctx)
	if err != nil || len(characters) == 0 {
		t.Fatal(err)
	}
	character := characters[0]
	owner, err := parseHexUint64(character.RuntimeKeyHex)
	if err != nil {
		t.Fatal(err)
	}
	definition, _ := game.BuiltinDefinition("dark-within")
	runtime, err := game.OpenDefinition(ctx, t.Name(), character.AccountID+"/"+character.ID, definition, nil)
	if err != nil {
		t.Fatal(err)
	}
	a := &activityInstance{kind: "dark-within", owner: character.AccountID + "/" + character.ID, game: runtime}
	s := &Session{server: &Server{Store: store}, restorationSocket: 1}
	input := func(body []byte) {
		t.Helper()
		// No stream is attached, so objective publication stays pending; the
		// script state that this test inspects is committed before the drain.
		if err := a.darkWithinObjectiveInput(ctx, s, SelectedAccountRequest{Kind: SAIncident, Body: body}); err != nil && !errors.Is(err, errStoryStreamPending) {
			t.Fatal(err)
		}
	}
	if err := runtime.Dispatch(ctx, game.Event{ID: "ready", Type: "activity.ready"}); err != nil {
		t.Fatal(err)
	}
	input(ghostShortReportBody(t, 1, owner)) // before deploy_ghost
	input(triggerIncidentBody(t, owner, StorySensorKey{0xff4a0c1a, 29, 13}))
	if phase := runtime.Snapshot().State["phase"]; phase != "deploy_ghost" {
		t.Fatal("owned Skywatch trigger did not reach deploy_ghost", phase)
	}
	input(ghostShortReportBody(t, 2, owner^1))
	if darkWithinGhostState(t, a)["2934"] == true {
		t.Fatal("another character's Ghost report advanced the owner's deployment")
	}
	input(ghostShortReportBody(t, 3, owner))
	if darkWithinGhostState(t, a)["2934"] != true {
		t.Fatal("owned in-phase Ghost report was dropped as a duplicate of an earlier report")
	}
}
