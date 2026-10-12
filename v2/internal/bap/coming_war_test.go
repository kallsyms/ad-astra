package bap

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/game"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

type comingWarSourceFixture struct {
	CatalogSHA    string `json:"catalog_sha256"`
	CandidatesSHA string `json:"candidates_sha256"`
	RawSpans      []struct {
		Tag    string `json:"tag"`
		Offset int    `json:"offset"`
		Raw    string `json:"raw_hex"`
	} `json:"raw_spans"`
}

func comingWarFixture(t *testing.T) comingWarSourceFixture {
	t.Helper()
	raw, err := os.ReadFile("testdata/coming-war-source-contract.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture comingWarSourceFixture
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	return fixture
}

func (fixture comingWarSourceFixture) span(t *testing.T, tag string, offset int) []byte {
	t.Helper()
	for _, span := range fixture.RawSpans {
		if span.Tag == tag && span.Offset == offset {
			raw, err := hex.DecodeString(span.Raw)
			if err != nil {
				t.Fatal(err)
			}
			return raw
		}
	}
	t.Fatalf("missing independent span %s+%x", tag, offset)
	return nil
}

func TestComingWarDefinitionMatchesIndependentInstalledIdentity(t *testing.T) {
	fixture := comingWarFixture(t)
	for _, source := range []struct{ path, hash string }{
		{"content/coming-war_sensor_catalog.json", fixture.CatalogSHA},
		{"content/coming-war_mission_candidates.json", fixture.CandidatesSHA},
	} {
		raw, err := os.ReadFile(source.path)
		if err != nil {
			t.Fatal(err)
		}
		hash := sha256.Sum256(raw)
		if got := hex.EncodeToString(hash[:]); got != source.hash {
			t.Fatalf("runtime content differs from frozen extraction: %s", source.path)
		}
	}
	definition := comingWarDefinition()
	header := fixture.span(t, "812a6004", 0)
	if definition.Global.PrimaryChecksum != binary.BigEndian.Uint32(header[8:12]) ||
		definition.Global.WorldChecksum != binary.BigEndian.Uint32(header[12:16]) {
		t.Fatal("activity checksums differ from the installed scenario")
	}
	if definition.Global.ActivityIndex != 232 || comingWarSelection.ActivityHash != 0x8c78c021 ||
		comingWarSelection.ActivityType != directorActivityTypeStory || definition.Global.ActivityIdentifier != "mission_darksnow" {
		t.Fatal("Coming War ordinary Director identity was substituted")
	}
	variables := definition.Global.InitialVariables
	if len(variables) != 4 {
		t.Fatalf("initial variables=%d, want objective pair plus ordered installed base/overlay", len(variables))
	}
	for index, row := range []struct {
		tag    string
		schema uint32
	}{
		{"80a5ea2d", 0x80800347}, {"80a5ea2b", 0x808008cc},
	} {
		raw := fixture.span(t, row.tag, 0)
		if binary.BigEndian.Uint32(raw[36:40]) != row.schema || variables[index+2].Key != binary.BigEndian.Uint32(raw[40:44]) {
			t.Fatal("initial variable declaration or merge order differs from installed source")
		}
	}
	if variables[2].Value.Schema != activityVariableInteger || variables[2].Value.Integer != 0 ||
		variables[3].Value.Schema != activityVariableReal || variables[3].Value.Real != -4 {
		t.Fatal("installed initializer conversion was replaced by strike defaults")
	}
	actor := fixture.span(t, "812a6b11", 2660)
	scenes, err := comingWarSpec().resolve()
	if err != nil {
		t.Fatal(err)
	}
	key := StorySensorKey{binary.BigEndian.Uint32(actor[36:40]), 2, int(binary.BigEndian.Uint32(actor[40:44]) & 0xffffff)}
	binding, ok := scenes[8].bindings[key]
	if !ok || binding.ID != "syrok" || binding.MemberNameHash != binary.BigEndian.Uint32(actor[52:56]) || !binding.RequireDeathWitness {
		t.Fatal("Syrok binding lacks the independently retained fixed member and death fence")
	}
	if binary.BigEndian.Uint32(actor[68:72]) != comingWarBase || binary.BigEndian.Uint32(actor[72:76]) != 0x01000005 {
		t.Fatal("fixture fixed actor does not bind the authored knight squad")
	}
	for _, offset := range []int{276, 548, 820} {
		initializer := fixture.span(t, "812a6b3f", offset)
		if binding.CombatantHash != binary.BigEndian.Uint32(initializer[12:16]) {
			t.Fatal("Syrok combatant differs from a candidate tier's resolved AI identity")
		}
	}
}

func TestComingWarPoliciesResolveAndKeepFixedBossDemandSeparate(t *testing.T) {
	definition := comingWarDefinition()
	for _, index := range []int32{0, 1, 8, 16, 24, 25} {
		scene, err := destinationPackageScene("coming-war", index)
		if err != nil {
			t.Fatal(err)
		}
		annotations, commands, err := comingWarInitial(scene)
		if err != nil {
			t.Fatal(err)
		}
		core := &selectedAccountCore{Catalog: "coming-war", Role: SelectedAccountPrimaryStream}
		if err := core.initializeMissionScene(scene, annotations, commands); err != nil {
			t.Fatalf("initial scene%d: %v", index, err)
		}
	}
	for _, effect := range []string{"approach", "survive", "escape", "airfield", "arena-finished"} {
		commands, err := comingWarPopulation(effect)
		if err != nil {
			t.Fatal(effect, err)
		}
		for _, command := range commands {
			if _, err := command.sensorKey("coming-war"); err != nil {
				t.Fatal(effect, err)
			}
			if _, err := command.State.record(false); err != nil {
				t.Fatal(effect, err)
			}
			if effect == "survive" && command.Family == 1 && command.Name == "taken_knight_squad" {
				state := command.State.(SquadSensorState)
				if state.DesiredMemberCounts == nil || len(*state.DesiredMemberCounts) != 1 || (*state.DesiredMemberCounts)[0] != 0 ||
					state.Unknown68 == nil || *state.Unknown68 != 4 || state.ObjectiveAttachment == nil || *state.ObjectiveAttachment != 2 {
					t.Fatal("fixed boss acquired duplicate squad demand or lost independent selector/attachment")
				}
			}
		}
	}
	for _, id := range []string{"infiltrate", "investigate", "survive", "escape", "ship"} {
		commands, err := comingWarObjective(id)
		if err != nil {
			t.Fatal(err)
		}
		for _, command := range commands {
			if _, err := command.sensorKey("coming-war"); err != nil {
				t.Fatal(err)
			}
		}
	}
	core := &selectedAccountCore{Catalog: "coming-war", Definition: definition.Global}
	startup, err := newConfiguredDestinationStartup(core, *definition.Mission.Startup)
	if err != nil || startup.Complete || startup.InitialLoadComplete || startup.Cinematic.Phase != CinematicIdle ||
		startup.CinematicKey == nil || *startup.CinematicKey != (StorySensorKey{comingWarMission, 6, 0}) || startup.Playable.Index != 24 {
		t.Fatal("authored intro metadata bypassed normal pending startup", err)
	}
	if _, err := startup.records(true); err != nil {
		t.Fatal(err)
	}
	if len(definition.Mission.Cinematics) != 1 || definition.Mission.Cinematics[0].Scene.Index != 1 ||
		definition.Mission.Cinematics[0].PhaseHash != 0x5e747dd9 || definition.Mission.Cinematics[0].Return != nil {
		t.Fatal("outro metadata silently substituted another scene or return spawn")
	}
}

// This is a server policy/persistence fixture, not a native movie or transport
// replay. Normal selection must bind the exact new activity before its earned
// policy commands can commit history and the separately owned quest.
func TestComingWarNormalSelectionCommitsCompletionAndOwnedQuestWithoutInventedLoot(t *testing.T) {
	ctx := t.Context()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "coming-war.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	account, character, err := store.SelectedAccount(ctx)
	if err != nil {
		t.Fatal(err)
	}
	itemDefinition, ok := investment.APIItemByRawKind(38913)
	if !ok || itemDefinition.Hash != 0x78110d8d {
		t.Fatal("installed owned quest item differs")
	}
	item, err := store.GrantItem(ctx, db.GrantItemInput{
		OwnerAccountID: account.ID, CharacterID: character.ID, PublicHash: int64(itemDefinition.Hash),
		RawBAPKind: 38913, Name: itemDefinition.Name, Bucket: "quest", Container: "inventory", StackCount: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := store.ApplyQuestProgress(ctx, db.QuestProgressMutation{
		CharacterID: character.ID, RuntimeKeyHex: item.RuntimeKeyHex, EventID: "explicit-incomplete-starting-step", Mode: "set",
		Objectives: []db.QuestObjectiveChange{{Hash: 0xcbe20716, Value: 0}},
	}); err != nil {
		t.Fatal(err)
	}
	main := &Session{id: "main", server: &Server{Store: store, Registry: NewRegistry()}}
	publishInitialMissionLevelForTest(t, main, account, character)
	if err := main.selectMissionInstance(ctx, true, 1, comingWarSelection); err != nil {
		t.Fatal(err)
	}
	activity := main.missionInstance()
	if activity == nil || activity.game == nil || activity.game.Snapshot().ActivityHash != comingWarSelection.ActivityHash {
		t.Fatal("normal selection created an unbound new-kind instance")
	}
	sequence := 0
	send := func(kind string, fields map[string]any) {
		t.Helper()
		state := activity.game.Snapshot().State
		sequence++
		data := map[string]any{
			"scene": state["scene"], "epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"], "sequence": sequence,
		}
		for key, value := range fields {
			data[key] = value
		}
		if err := activity.game.Dispatch(ctx, game.Event{ID: "policy-fixture/" + fmt.Sprint(sequence), Type: kind, Data: data}); err != nil {
			t.Fatal(err)
		}
	}
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "impactsite"})
	send("strike.trigger", map[string]any{"name": "enter-base"})
	send("strike.scene.ready", map[string]any{"id": "base"})
	send("strike.trigger", map[string]any{"name": "investigate"})
	send("strike.trigger", map[string]any{"name": "reveal"})
	send("strike.actor", map[string]any{"name": "syrok", "generation": 7, "authorityGeneration": 7, "bodyVitality": 8, "retired": false})
	send("strike.actor.killed", map[string]any{"name": "syrok", "authorityGeneration": 7, "killed": true, "requiresDeathWitness": true})
	send("strike.actor", map[string]any{"name": "syrok", "generation": 7, "authorityGeneration": 7, "bodyVitality": 0, "retired": false})
	for _, name := range []string{"arena-psions-left", "arena-psions-right"} {
		send("strike.squad", map[string]any{"name": name, "generation": 4, "authorityGeneration": 4, "quota": []int{3}, "consumedByTemplate": []int{3}})
	}
	send("strike.scene.ready", map[string]any{"id": "airfield"})
	send("strike.trigger", map[string]any{"name": "airfield"})
	send("strike.trigger", map[string]any{"name": "exfil"})
	send("coming-war.outro.retired", nil)
	var completion, credit game.Command
	for _, command := range activity.game.Snapshot().Pending {
		if command.Type == "activity.complete" {
			completion = command
		} else if command.Type == "strike.quest.credit" {
			credit = command
		}
	}
	policy, ok := activity.completionPolicy()
	if !ok || policy.history != 910 || completion.ID == "" || credit.ID == "" {
		t.Fatal("normal bound policy lacks its earned completion commands")
	}
	award := db.ActivityAward{
		InstanceID: activity.id, EventID: "mission-complete", AccountID: account.ID, CharacterID: character.ID,
		ActivityHash: comingWarSelection.ActivityHash, CompletedHistory: []int{policy.history},
		CompletionCommandID: completion.ID, CompletedAtUnixMilli: completion.IssuedAtUnixMilli,
	}
	receipt, applied, err := store.ApplyActivityAward(ctx, award)
	if err != nil || !applied || receipt.ActivityHash != comingWarSelection.ActivityHash ||
		len(receipt.Progressions) != 0 || len(receipt.Items) != 0 || len(receipt.Stacks) != 0 {
		t.Fatalf("bound story completion invented or rejected an award: %+v %v", receipt, err)
	}
	if _, applied, err := store.ApplyActivityAward(ctx, award); err != nil || applied {
		t.Fatal("completion retry was not idempotent", err)
	}
	questReceipt, applied, err := store.ApplyStrikeQuestCredit(ctx, account.ID, character.ID, activity.id, credit)
	if err != nil || !applied || len(questReceipt.RuntimeKeys) != 1 || questReceipt.RuntimeKeys[0] != item.RuntimeKeyHex {
		t.Fatal("earned completion did not credit the exact owned step", err)
	}
	if _, applied, err := store.ApplyStrikeQuestCredit(ctx, account.ID, character.ID, activity.id, credit); err != nil || applied {
		t.Fatal("quest delivery retry was not idempotent", err)
	}
	states, err := store.ListQuestProgress(ctx, character.ID)
	if err != nil || len(states) != 1 || states[0].Values != [8]int32{1} || states[0].Revision != 2 || !states[0].ObjectivesComplete {
		t.Fatalf("owned objective did not advance exactly once: %+v %v", states, err)
	}
}
