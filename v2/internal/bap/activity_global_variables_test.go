package bap

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
	"github.com/kallsyms/ad-astra/v2/internal/testfixture/dbfixture"
)

func historyActivityBools(t *testing.T, variables []ActivityVariable) [4]bool {
	t.Helper()
	keys := [4]uint32{0x42cf25b4, 0x039c3505, 0x8d2661a5, 0x3f6557c9}
	var result [4]bool
	for i, key := range keys {
		found := false
		for _, variable := range variables {
			if variable.Key != key {
				continue
			}
			if found || variable.Value == nil || variable.Value.Schema != activityVariableBoolean {
				t.Fatalf("invalid history global %08x", key)
			}
			found = true
			result[i] = variable.Value.Boolean
		}
		if !found {
			t.Fatalf("missing history global %08x", key)
		}
	}
	return result
}

func TestActivityGlobalsUseInvestmentHistoryTruthAndOverlayPrecedence(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store, err := dbfixture.Open(ctx, filepath.Join(t.TempDir(), "globals.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	history := make([]uint8, investment.HistoryEntryCount)
	copy(history[617:621], []uint8{0, 1, 2, 3})
	if _, err := store.UpdateCharacterProgression(ctx, "titan-light8", map[string]any{
		"native_history":           history,
		"unlock_flags":             map[string]uint8{},
		"activity_global_13bde3ae": true,
		"activity_global_42cf25b4": true,
		"activity_global_039c3505": "obsolete input is ignored",
		"activity_global_3f6557c9": false,
	}); err != nil {
		t.Fatal(err)
	}
	globals, err := CharacterActivityGlobalInputs(ctx, store, "titan-light8")
	if err != nil {
		t.Fatal(err)
	}
	if got := historyActivityBools(t, globals.Variables()); got != [4]bool{false, false, false, true} {
		t.Fatal("non-true enum or obsolete input changed globals", got)
	}
	if globals.Unknown13BDE3AE == nil || !*globals.Unknown13BDE3AE || globals.Unknown13BDE3AF != nil {
		t.Fatal("non-character source input policy changed")
	}
	if _, err := store.UpdateCharacterProgression(ctx, "titan-light8", map[string]any{
		"unlock_flags": map[string]uint8{"617": 7, "618": 5, "620": 3},
	}); err != nil {
		t.Fatal(err)
	}
	globals, err = CharacterActivityGlobalInputs(ctx, store, "titan-light8")
	if err != nil {
		t.Fatal(err)
	}
	if got := historyActivityBools(t, globals.Variables()); got != [4]bool{true, false, false, false} {
		t.Fatal("legacy overlay was not shared with investment", got)
	}
	state, err := loadCharacterInvestmentState(ctx, store, "titan-light8")
	if err != nil {
		t.Fatal(err)
	}
	if got := [4]uint8(state.History[617:621]); got != [4]uint8{3, 2, 2, 1} {
		t.Fatal("investment projection drifted from globals", got)
	}
	if _, err := CharacterActivityGlobalInputs(ctx, store, "missing-character"); err == nil {
		t.Fatal("missing character silently became all-false globals")
	}
}

func TestHistoryGlobalsRetainAdmissionStateAcrossReplacement(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	main := newPeerPublicationSession(t, NewRegistry(), nil, "history-globals")
	_, character, err := main.accountProjectionState(ctx)
	if err != nil {
		t.Fatal(err)
	}
	store := main.server.Store
	patch := func(value uint8) {
		t.Helper()
		if _, err := store.UpdateCharacterProgression(ctx, character.ID, map[string]any{"unlock_flags": map[string]uint8{"617": value, "618": 3, "619": 3, "620": 3}}); err != nil {
			t.Fatal(err)
		}
	}
	patch(3)
	_, _ = main.resourceActivity.selectActivity(warmindActivity)
	mission := &activityInstance{kind: "warmind", id: "history-first"}
	main.activity = mission
	primary, req := admitGeneratedMissionForTest(t, main, "history-primary", warmindActivity)
	if err := primary.attachGeneratedMission("warmind"); err != nil {
		t.Fatal(err)
	}
	if got := historyActivityBools(t, primary.selectedCore.Globals.Variables); got != [4]bool{} {
		t.Fatal("incorrect initial history", got)
	}
	patch(7)
	if _, err := primary.admitSelectedAccountCore(ctx, req, warmindActivity); err != nil {
		t.Fatal(err)
	}
	if got := historyActivityBools(t, primary.selectedCore.Globals.Variables); got != [4]bool{} {
		t.Fatal("retransmitted join resampled live history", got)
	}
	primary.closed.Store(true)
	replacement, _ := admitGeneratedMissionForTest(t, main, "history-replacement", warmindActivity)
	if got := historyActivityBools(t, replacement.selectedCore.Globals.Variables); got != [4]bool{} {
		t.Fatal("socket recovery changed activity-lifetime globals", got)
	}
	// A new activity lifetime sees the completed reward, including replaying the
	// same mission after returning to orbit. This differs from socket recovery.
	_, _ = main.resourceActivity.selectActivity(towerActivity)
	mission.retired = true
	_, _ = main.resourceActivity.selectActivity(warmindActivity)
	main.activity = &activityInstance{kind: "warmind", id: "history-second"}
	fresh, _ := admitGeneratedMissionForTest(t, main, "history-fresh", warmindActivity)
	if got := historyActivityBools(t, fresh.selectedCore.Globals.Variables); got != [4]bool{true, false, false, false} {
		t.Fatal("new activity did not project current character history", got)
	}
	aux, _ := admitGeneratedMissionForTest(t, main, "history-auxiliary", warmindActivity)
	if len(aux.selectedCore.Globals.Variables) != 0 {
		t.Fatal("auxiliary world adopted primary character globals")
	}
}

func TestActivityGlobalsFollowAdmittedCharacterInsteadOfCurrentSelection(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store, err := dbfixture.Open(ctx, filepath.Join(t.TempDir(), "identity.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	_, first, err := store.SelectedAccount(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.UpdateCharacterProgression(ctx, first.ID, map[string]any{"unlock_flags": map[string]uint8{"617": 7, "618": 3, "619": 3, "620": 3}}); err != nil {
		t.Fatal(err)
	}
	second, err := store.CreateCharacter(ctx, db.CreateCharacterInput{Class: "hunter"})
	if err != nil {
		t.Fatal(err)
	}
	if err := store.SelectCharacter(ctx, second.Character.ID); err != nil {
		t.Fatal(err)
	}
	key, err := parseHexUint64(first.RuntimeKeyHex)
	if err != nil {
		t.Fatal(err)
	}
	join := SelectedAccountJoin{ServiceToken: 9, Identity: SelectedAccountJoinIdentity{CharacterKey: key}}
	body, err := join.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	session := &Session{role: "activity", server: &Server{Store: store}}
	req := NewSelectedAccountRequest([8]byte{7: 9}, SAJoinRequest, body, 0)
	if _, err := session.admitSelectedAccountCore(ctx, req, towerActivity); err != nil {
		t.Fatal(err)
	}
	if got := historyActivityBools(t, session.selectedCore.Globals.Variables); got != [4]bool{true, false, false, false} {
		t.Fatal("activity borrowed newly selected character's history", got)
	}
	if _, err := session.ownedActivityGlobalVariables(ctx, key+1); err == nil {
		t.Fatal("unowned character received another character's globals")
	}
}
