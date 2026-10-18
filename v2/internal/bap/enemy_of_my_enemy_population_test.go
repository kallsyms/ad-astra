package bap

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"os"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestEnemyOfMyEnemyEchoSupportUsesOrdinarySourceCategories(t *testing.T) {
	var fixture struct {
		Definitions []struct {
			Tag    string
			SHA256 string
			RawHex string `json:"raw_hex"`
		} `json:"squad_definitions"`
	}
	blob, err := os.ReadFile("testdata/enemy-of-my-enemy-echo-support-source.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(blob, &fixture); err != nil {
		t.Fatal(err)
	}
	if len(fixture.Definitions) != 2 {
		t.Fatal("incomplete independent support definitions")
	}
	for _, definition := range fixture.Definitions {
		raw, err := hex.DecodeString(definition.RawHex)
		if err != nil {
			t.Fatal(err)
		}
		digest := sha256.Sum256(raw)
		if hex.EncodeToString(digest[:]) != definition.SHA256 || len(raw) != 1088 ||
			binary.BigEndian.Uint32(raw[0x1c:]) != 1 || binary.BigEndian.Uint32(raw[0x44:]) != 0x808014d6 ||
			binary.BigEndian.Uint32(raw[0x50:]) != 0x8fc74ada || binary.BigEndian.Uint32(raw[0x54:]) != 1 ||
			binary.BigEndian.Uint32(raw[0x90:]) != 0x8127fe9d {
			t.Fatal("raw support category or normal placement changed", definition.Tag)
		}
	}
	scenes, err := enemyOfMyEnemySpec().resolve()
	if err != nil {
		t.Fatal(err)
	}
	for _, index := range []int{64, 65} {
		binding := scenes[152].bindings[StorySensorKey{0x14d44d70, 1, index}]
		if binding.ID == "" || binding.ID[:9] != "optional:" {
			t.Fatal("source support lacks an optional adapter binding", index)
		}
	}
	for _, index := range []int{58, 59, 60, 66, 67, 68, 69, 70} {
		if binding := scenes[152].bindings[StorySensorKey{0x14d44d70, 1, index}]; binding.ID != "" {
			t.Fatal("ordinary Acolyte, tier-two or anti-camping source was silently included", index)
		}
	}
}

func TestEnemyOfMyEnemyEchoSupportRejectsUnearnedProjection(t *testing.T) {
	for _, state := range []map[string]any{
		{"scene": "mausoleum", "phase": "contain"},
		{"scene": "mausoleum", "phase": "echo"},
		{"scene": "hold", "phase": "echo", "containmentCleared": true},
		{"scene": "mausoleum", "phase": "echo", "containmentCleared": true, "completed": true},
	} {
		if _, err := enemyOfMyEnemyEffects(game.Command{Type: "encounter.activate", Objective: "echo-adds"}, state); err == nil {
			t.Fatal("support admitted outside earned Echo phase", state)
		}
	}
}

func TestEnemyOfMyEnemyEchoSupportActualAdapterColdSnapshotAndCleanup(t *testing.T) {
	definition := enemyOfMyEnemyDefinition()
	scene, err := destinationPackageScene(definition.Catalog, 152)
	if err != nil {
		t.Fatal(err)
	}
	core := &selectedAccountCore{Catalog: definition.Catalog, Selection: enemyOfMyEnemySelection,
		Definition: definition.Global, Role: SelectedAccountPrimaryStream}
	if err := definition.Mission.InitializeScene(core, scene); err != nil {
		t.Fatal(err)
	}
	keys := []StorySensorKey{{0x14d44d70, 1, 64}, {0x14d44d70, 1, 65}}
	for _, key := range keys {
		if state, ok := core.MissionAuthority[key].(SquadSensorState); ok && enemyOfMyEnemyHasDemand(state) {
			t.Fatal("cold admission allocated future support", key)
		}
	}
	activity := &activityInstance{kind: definition.Kind}
	session := &Session{selectedCore: core, selectedCoreOwned: true, activity: activity,
		restorationSocket: 1, outbound: make(chan outboundBatch, 1), conn: &storyPartialWriteConn{},
		cryptoReady: true, crypto: newSessionCryptoFromPlaintext(sessionPlaintext())}
	activity.sockets[0] = session
	for _, step := range []struct {
		id, effect string
		cleared    bool
		finished   bool
		want       []bool
	}{
		{"earned", "echo-adds", false, false, []bool{true, true}},
		{"restored-clear", "echo-adds", true, false, []bool{false, true}},
		{"echo-death", "echo-finished", true, true, []bool{false, false}},
	} {
		state := map[string]any{"scene": "mausoleum", "phase": "echo", "containmentCleared": true,
			"clearedOptional": map[string]any{"optional:_sq_hive_boss_fodder_taken_thrall_1": step.cleared}}
		if step.finished {
			state["completed"], state["echoDead"], state["phase"] = true, true, "mission_complete"
		}
		ctx, cancel := context.WithTimeout(t.Context(), time.Second)
		done := make(chan error, 1)
		go func() {
			done <- definition.Mission.Project(ctx, activity, game.Command{ID: step.id,
				Type: "encounter.activate", Objective: step.effect}, state)
		}()
		batch := nextStoryBatch(t, ctx, session)
		if err := finishStoryBatch(session, batch); err != nil {
			cancel()
			t.Fatal(err)
		}
		if err := <-done; err != nil {
			cancel()
			t.Fatal(err)
		}
		cancel()
		for index, key := range keys {
			squad, ok := core.MissionAuthority[key].(SquadSensorState)
			if !ok || enemyOfMyEnemyHasDemand(squad) != step.want[index] || squad.MemberSelection == nil || squad.MemberSelection.CandidateSet != 0 {
				t.Fatal("serving support lost finite normal demand", step.id, key, squad)
			}
		}
		body, err := core.destinationSensorSnapshot(152, true)
		if err != nil {
			t.Fatal("actual cold/restored population snapshot", err)
		}
		if _, err := parseSensorInitializationRecords(body); err != nil {
			t.Fatal(err)
		}
	}
}
