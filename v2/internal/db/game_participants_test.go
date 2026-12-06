package db

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

type participantTestCharacter struct {
	store     *Store
	account   Account
	character Character
}

func newParticipantTestCharacters(t *testing.T) (*Store, []participantTestCharacter) {
	t.Helper()
	return newParticipantTestCharactersAtPath(t, filepath.Join(t.TempDir(), "participants.sqlite"))
}

func newParticipantTestCharactersAtPath(t *testing.T, path string) (*Store, []participantTestCharacter) {
	t.Helper()
	root, err := openBackendStore(t, t.Context(), path, "none")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { root.Close() })
	var players []participantTestCharacter
	for _, name := range []string{"host", "guest", "stranger"} {
		account, err := root.ResolveShadNetAccount(t.Context(), "participant-test", name, name)
		if err != nil {
			t.Fatal(err)
		}
		store, err := root.WithAccount(t.Context(), account.ID)
		if err != nil {
			t.Fatal(err)
		}
		created, err := store.CreateCharacter(t.Context(), CreateCharacterInput{Class: "titan"})
		if err != nil {
			t.Fatal(err)
		}
		players = append(players, participantTestCharacter{store, account, created.Character})
	}
	return root, players
}

func (p participantTestCharacter) owner() string { return p.account.ID + "/" + p.character.ID }

func TestGameParticipantNativeCombatCommitCreditsOnlyItsCharacter(t *testing.T) {
	root, players := newParticipantTestCharacters(t)
	host, guest, stranger := players[0], players[1], players[2]
	runtime, err := game.Open(t.Context(), t.Name(), host.owner(), "dark-within", game.DarkWithinScript, host.store)
	if err != nil {
		t.Fatal(err)
	}
	if err := runtime.Dispatch(t.Context(), game.Event{ID: "created", Type: "activity.created"}); err != nil {
		t.Fatal(err)
	}
	if err := guest.store.AdmitGameParticipant(t.Context(), t.Name(), guest.account.ID, guest.character.ID); err != nil {
		t.Fatal(err)
	}
	// This combatant is the existing installed Cosmodrome Hive acquisition
	// fixture. The real runtime commit, rather than a direct quest helper, must
	// select the admitted source character while retaining the host's store.
	evidence := QuestCombatEvidence{Destination: "cosmodrome", CombatantHash: 0x7f0881b5,
		PayloadSHA256: fmt.Sprintf("%x", sha256.Sum256([]byte("native participant incident fixture")))}
	event := game.Event{ID: "guest-admission/kill/00000001", Type: "combat.report", Data: map[string]any{
		"participant": guest.owner(), "kind": "kill", "quest_combat_fact": evidence}}
	if err := runtime.Dispatch(t.Context(), event); err != nil {
		t.Fatal(err)
	}
	committed := runtime.Snapshot()
	if err := runtime.Dispatch(t.Context(), event); err != nil || runtime.Snapshot().Revision != committed.Revision {
		t.Fatal("duplicate combat changed the persisted decision", err)
	}
	for _, player := range []participantTestCharacter{host, guest, stranger} {
		var count int
		if err := root.db.QueryRowContext(t.Context(), `SELECT count(*) FROM quest_fact_receipts WHERE character_id=? AND event_id LIKE 'native-combat/%'`, player.character.ID).Scan(&count); err != nil {
			t.Fatal(err)
		}
		want := 0
		if player.character.ID == guest.character.ID {
			want = 1
		}
		if count != want {
			t.Fatalf("%s private combat receipts=%d want %d", player.account.DisplayName, count, want)
		}
	}
	items, err := guest.store.ItemsForCharacter(t.Context(), guest.character.ID)
	if err != nil {
		t.Fatal(err)
	}
	acquired := false
	for _, item := range items {
		acquired = acquired || item.RawBAPKind == 39104
	}
	if !acquired {
		t.Fatal("guest's original native combat decision did not acquire its own quest")
	}
	foreign := event
	foreign.ID = "unadmitted-character/kill/00000001"
	foreign.Data = map[string]any{"participant": stranger.owner(), "kind": "kill", "quest_combat_fact": evidence}
	if err := runtime.Dispatch(t.Context(), foreign); err == nil || runtime.Snapshot().Revision != committed.Revision {
		t.Fatal("unadmitted character acquired combat authority", err)
	}
	request := QuestCombatFactRequest{AccountID: guest.account.ID, CharacterID: guest.character.ID, InstanceID: t.Name(),
		EventID: event.ID, Destination: evidence.Destination, CombatantHash: evidence.CombatantHash, PayloadSHA256: evidence.PayloadSHA256}
	if _, _, err := host.store.ApplyQuestCombatFact(t.Context(), request); err == nil {
		t.Fatal("private host API borrowed shared runtime cross-account authority")
	}
	request.AccountID, request.CharacterID = host.account.ID, host.character.ID
	if _, _, err := host.store.ApplyQuestCombatFact(t.Context(), request); err == nil {
		t.Fatal("host reinterpreted its guest's original native event as personal evidence")
	}
	state, err := root.LoadGameState(t.Context(), t.Name())
	if err != nil {
		t.Fatal(err)
	}
	var persisted game.Snapshot
	if err := json.Unmarshal(state, &persisted); err != nil || persisted.Revision != committed.Revision {
		t.Fatal("failed guest source changed persistent state", err)
	}
}

func TestGameParticipantAwardsRequirePendingPersonalOrCompletionCommand(t *testing.T) {
	root, players := newParticipantTestCharacters(t)
	host, guest, stranger := players[0], players[1], players[2]
	runtime, err := game.Open(t.Context(), t.Name(), host.owner(), "dark-within", game.DarkWithinScript, host.store)
	if err != nil {
		t.Fatal(err)
	}
	if err := runtime.Dispatch(t.Context(), game.Event{ID: "created", Type: "activity.created"}); err != nil {
		t.Fatal(err)
	}
	if err := host.store.AdmitGameParticipant(t.Context(), t.Name(), guest.account.ID, guest.character.ID); err == nil {
		t.Fatal("host's private account view admitted another account")
	}
	if err := guest.store.AdmitGameParticipant(t.Context(), t.Name(), guest.account.ID, guest.character.ID); err != nil {
		t.Fatal(err)
	}
	if err := runtime.Dispatch(t.Context(), game.Event{ID: "guest-native-kill", Type: "combat.report", Data: map[string]any{
		"participant": guest.owner(), "kind": "kill", "xp": 20}}); err != nil {
		t.Fatal(err)
	}
	var command game.Command
	for _, pending := range runtime.Snapshot().Pending {
		if pending.Type == "activity.xp" {
			command = pending
		}
	}
	award := ActivityAward{InstanceID: t.Name(), EventID: command.ID, AccountID: guest.account.ID, CharacterID: guest.character.ID}
	for _, progression := range investment.CharacterXPProgressions() {
		award.Progressions = append(award.Progressions, ActivityProgressionAward{Slot: progression.Slot, Amount: command.Amount})
	}
	for _, mutation := range []func(*ActivityAward){
		func(candidate *ActivityAward) { candidate.EventID = "unrelated-award" },
		func(candidate *ActivityAward) {
			candidate.Progressions = []ActivityProgressionAward{{Slot: 3, Amount: 999}}
		},
		func(candidate *ActivityAward) {
			candidate.AccountID, candidate.CharacterID = stranger.account.ID, stranger.character.ID
		},
	} {
		candidate := award
		mutation(&candidate)
		if _, _, err := root.ApplyActivityAward(t.Context(), candidate); err == nil {
			t.Fatal("membership accepted an unrelated or unowned award", candidate)
		}
	}
	receipt, applied, err := guest.store.ApplyActivityAward(t.Context(), award)
	if err != nil || !applied {
		t.Fatal("guest's original personal command was rejected", applied, err)
	}
	if err := guest.store.DepartGameParticipant(t.Context(), t.Name(), guest.account.ID, guest.character.ID); err != nil {
		t.Fatal(err)
	}
	retry, applied, err := guest.store.ApplyActivityAward(t.Context(), award)
	if err != nil || applied || !reflect.DeepEqual(receipt, retry) {
		t.Fatal("departure lost or replayed the committed personal receipt", applied, err)
	}
	if err := runtime.Dispatch(t.Context(), game.Event{ID: "late-guest-native-kill", Type: "combat.report", Data: map[string]any{
		"participant": guest.owner(), "kind": "kill", "xp": 20}}); err != nil {
		t.Fatal(err)
	}
	for _, pending := range runtime.Snapshot().Pending {
		if pending.Type == "activity.xp" && pending.ID != command.ID {
			award.EventID = pending.ID
		}
	}
	if _, _, err := guest.store.ApplyActivityAward(t.Context(), award); err == nil {
		t.Fatal("departed participant earned a new award")
	}
}

func TestGameParticipantCompletionQuestUsesItsOwnDurableReceipt(t *testing.T) {
	root, players := newParticipantTestCharacters(t)
	host, guest, stranger := players[0], players[1], players[2]
	const instanceID = "shared-restoration-completion"
	policy, ok := investment.MissionRewardByKind("restoration")
	if !ok {
		t.Fatal("missing registered Restoration completion policy")
	}
	snapshot := game.Snapshot{ID: instanceID, Owner: host.owner(), Activity: "restoration", ActivityHash: policy.ActivityHash, State: map[string]any{}}
	state, _ := json.Marshal(snapshot)
	if err := host.store.CommitGameState(t.Context(), instanceID, 0, state, []byte(`{}`)); err != nil {
		t.Fatal(err)
	}
	if err := guest.store.AdmitGameParticipant(t.Context(), instanceID, guest.account.ID, guest.character.ID); err != nil {
		t.Fatal(err)
	}
	definition, ok := investment.APIItemByRawKind(0x98b5)
	if !ok {
		t.Fatal("missing installed Restoration quest step")
	}
	for index, player := range []participantTestCharacter{host, guest, stranger} {
		_, err := player.store.GrantItem(t.Context(), GrantItemInput{OwnerAccountID: player.account.ID, CharacterID: player.character.ID,
			RuntimeKeyHex: fmt.Sprintf("60000019fb00000%d", index), RawBAPKind: int(definition.RawKind), PublicHash: int64(definition.Hash), Bucket: "quest", Container: "inventory"})
		if err != nil {
			t.Fatal(err)
		}
	}
	snapshot.State["completed"] = true
	snapshot.Pending = []game.Command{{ID: "native-terminal/complete", Type: "activity.complete", IssuedAtUnixMilli: time.Now().UnixMilli()}}
	state, _ = json.Marshal(snapshot)
	if err := host.store.CommitGameState(t.Context(), instanceID, 1, state, []byte(`{}`)); err != nil {
		t.Fatal(err)
	}
	if _, _, err := guest.store.ApplyMissionQuestProgress(t.Context(), guest.account.ID, guest.character.ID, instanceID); err == nil {
		t.Fatal("roster membership substituted for a completion receipt")
	}
	award := ActivityAward{InstanceID: instanceID, EventID: "mission-complete", AccountID: guest.account.ID,
		CharacterID: guest.character.ID, CompletionCommandID: snapshot.Pending[0].ID}
	if _, applied, err := guest.store.ApplyActivityAward(t.Context(), award); err != nil || !applied {
		t.Fatal("guest completion award", applied, err)
	}
	if err := guest.store.DepartGameParticipant(t.Context(), instanceID, guest.account.ID, guest.character.ID); err != nil {
		t.Fatal(err)
	}
	result, applied, err := guest.store.ApplyMissionQuestProgress(t.Context(), guest.account.ID, guest.character.ID, instanceID)
	if err != nil || !applied || result.Outcome != "step-advanced" || result.Claim == nil {
		t.Fatal("guest's committed completion did not advance its own quest", result, applied, err)
	}
	for _, player := range []participantTestCharacter{host, stranger} {
		claims, err := player.store.ListQuestRewardClaims(t.Context(), player.character.ID)
		if err != nil || len(claims) != 0 {
			t.Fatal("guest completion credited another character's quest", player.account.DisplayName, claims, err)
		}
	}
	retry, applied, err := guest.store.ApplyMissionQuestProgress(t.Context(), guest.account.ID, guest.character.ID, instanceID)
	if err != nil || applied || !reflect.DeepEqual(result, retry) {
		t.Fatal("quest retry replayed the character's original decision", applied, err)
	}
	if _, _, err := root.ApplyMissionQuestProgress(t.Context(), stranger.account.ID, stranger.character.ID, instanceID); err == nil {
		t.Fatal("unadmitted stranger used a peer's completion")
	}
	if err := stranger.store.AdmitGameParticipant(t.Context(), instanceID, stranger.account.ID, stranger.character.ID); err == nil {
		t.Fatal("a completed world accepted a new participant")
	}
}
