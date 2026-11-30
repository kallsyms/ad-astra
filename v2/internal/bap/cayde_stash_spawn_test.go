package bap

import (
	"context"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestCaydeStashRecoveryUsesIndependentEarnedSpawnGroups(t *testing.T) {
	t.Parallel()
	blob, err := os.ReadFile("testdata/cayde-stash-spawn-groups.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		ResidentCurrent int32 `json:"resident_current"`
		SpawnGroups     []struct {
			Name string `json:"name"`
			Row  int    `json:"row"`
			Raw  string `json:"raw_hex"`
		} `json:"spawn_groups"`
	}
	if err := json.Unmarshal(blob, &fixture); err != nil {
		t.Fatal(err)
	}
	groups := map[string]uint32{}
	heights := map[string]float32{}
	for _, row := range fixture.SpawnGroups {
		raw, err := hex.DecodeString(row.Raw)
		if err != nil || len(raw) != 48 || row.Row < 32 || (row.Row-32)%48 != 0 {
			t.Fatal("invalid independent native player-spawn row", row.Name, err)
		}
		groups[row.Name] = binary.BigEndian.Uint32(raw[32:36])
		heights[row.Name] = math.Float32frombits(binary.BigEndian.Uint32(raw[24:28]))
	}
	if fixture.ResidentCurrent != 8 || len(groups) != 4 || heights["entry"] >= 30 ||
		heights["gantry"] <= 300 || heights["climb_checkpoint"] <= 350 || heights["boss"] <= 500 {
		t.Fatal("fixture lost the same-slice height discriminator", heights)
	}
	for _, tc := range []struct {
		objective  string
		checkpoint bool
		group      string
	}{
		{"spire", false, "entry"}, {"elevator", false, "entry"},
		{"bridge", false, "gantry"}, {"scan", false, "gantry"},
		{"climb", false, "gantry"}, {"climb", true, "climb_checkpoint"},
		{"boss", false, "boss"}, {"cache", false, "boss"},
	} {
		commands, err := caydeStashEffects(game.Command{Type: "objective.activate", Objective: tc.objective},
			map[string]any{"scene": "spire", "climbCheckpoint": tc.checkpoint})
		if err != nil {
			t.Fatal(err)
		}
		count := 0
		for _, command := range commands {
			if command.Family != 16 {
				continue
			}
			count++
			life := command.State.(ActivityLifetimeState)
			wire, err := life.record(false)
			if err != nil {
				t.Fatal(err)
			}
			decoded, err := readActivityLifetimeRecord(wire)
			if err != nil || decoded.SpawnOverrideSlice != fixture.ResidentCurrent ||
				decoded.SpawnGroupName != groups[tc.group] || decoded.MapBubble != 1 || decoded.Phase != ActivityLifetimePlaying {
				t.Fatalf("%s checkpoint=%v recovered at a future group: %+v %v", tc.objective, tc.checkpoint, decoded, err)
			}
		}
		if count != 1 {
			t.Fatal("recovery lacks one normal lifetime publication", tc.objective, count)
		}
	}
	commands, err := caydeStashEffects(game.Command{Type: "objective.activate", Objective: "approach"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, command := range commands {
		if command.Family == 16 {
			life := command.State.(ActivityLifetimeState)
			if life.SpawnOverrideSlice != -1 || life.SpawnGroupName != EmptyDefinitionHash || life.MapBubble != 2 {
				t.Fatal("working Blast startup acquired a Spire spawn")
			}
		}
	}
}

func TestCaydeStashSpawnOverrideWaitsForActualSpireAdmission(t *testing.T) {
	t.Parallel()
	definition := caydeStashDefinition()
	adapter := *definition.Adapter
	definition.Adapter = &adapter
	runtime, err := game.OpenDefinition(t.Context(), t.Name(), "owner", adapter.Definition(), nil)
	if err != nil {
		t.Fatal(err)
	}
	sequence := 0
	send := func(kind string, fields map[string]any) {
		t.Helper()
		sequence++
		state := runtime.Snapshot().State
		data := map[string]any{"scene": state["scene"], "epoch": state["sceneEpoch"],
			"observationEpoch": state["observationEpoch"], "sequence": sequence}
		for key, value := range fields {
			data[key] = value
		}
		if err := runtime.Dispatch(t.Context(), game.Event{ID: fmt.Sprint(sequence), Type: kind, Data: data}); err != nil {
			t.Fatal(err)
		}
	}
	send("activity.created", nil)
	send("activity.ready", nil)
	core := &selectedAccountCore{Catalog: definition.Catalog, Selection: caydeStashSelection,
		Definition: definition.Global, Role: SelectedAccountPrimaryStream,
		ClientSceneInitialized: true, Story: &storyMissionState{Started: true}}
	session := &Session{selectedCore: core, selectedCoreOwned: true, restorationSocket: 1}
	activity := &activityInstance{kind: definition.Kind, selection: caydeStashSelection,
		policy: &definition, game: runtime, sockets: [4]*Session{session}}
	session.activity = activity
	var projected []storySensorCommand
	adapter.Project = func(ctx context.Context, activity *activityInstance, command game.Command, state map[string]any) error {
		commands, err := caydeStashEffects(command, state)
		projected = append(projected, commands...)
		return err
	}
	if err := activity.drain(t.Context()); err != nil {
		t.Fatal(err)
	}
	admit := func(index int32) {
		t.Helper()
		player := initialPlayerSensorState(0)
		player.Core = PlayerCore{ContentOrdinal: index >> 3, Unknown08: true, Unknown09: true}
		key := core.primaryPlayerSensorKey()
		core.Senses = map[StorySensorKey]StorySenseRecord{key: {Sensor: key, Sequence: 1, PlayerState: &player}}
		session.towerBubble.current = &bubbleReference{Index: index, Ordinal: index, Hash: EmptyDefinitionHash}
		if err := adapter.ReconcileScene(t.Context(), activity, session); err != nil {
			t.Fatal(err)
		}
	}
	lastLifetime := func() ActivityLifetimeState {
		t.Helper()
		for index := len(projected) - 1; index >= 0; index-- {
			if projected[index].Family == 16 {
				wire, err := projected[index].State.(ActivityLifetimeState).record(false)
				if err != nil {
					t.Fatal(err)
				}
				decoded, err := readActivityLifetimeRecord(wire)
				if err != nil {
					t.Fatal(err)
				}
				return decoded
			}
		}
		t.Fatal("objective lacks its normal lifetime")
		return ActivityLifetimeState{}
	}
	admit(16)
	send("strike.trigger", map[string]any{"name": "goto-ship"})
	if err := activity.drain(t.Context()); err != nil {
		t.Fatal(err)
	}
	state := runtime.Snapshot().State
	life := lastLifetime()
	if state["phase"] != "spire" || state["scene"] != "blast" ||
		life.PhaseIndex != 1 || life.PhaseHash != 0x80aefcb4 || life.MapBubble != 1 ||
		life.SpawnOverrideSlice != -1 || life.SpawnGroupName != EmptyDefinitionHash {
		t.Fatal("ordinary Blast goto-ship applied a foreign Spire spawn", state, life)
	}
	count := len(projected)
	admit(168) // The authored connection passes through Devil's Lair first.
	if runtime.Snapshot().State["scene"] != "lair" || runtime.Snapshot().State["phase"] != "spire" {
		t.Fatal("intermediate Lair admission changed the earned route phase")
	}
	for _, command := range projected[count:] {
		if command.Registry == caydeStashBall || command.Registry == caydeStashMission || command.Family == 16 {
			t.Fatal("intermediate Lair admission applied destination Spire effects", command)
		}
	}
	admit(8)
	life = lastLifetime()
	if runtime.Snapshot().State["scene"] != "spire" || life.SpawnOverrideSlice != 8 ||
		life.SpawnGroupName != 0xbc803900 || life.PhaseIndex != 1 || life.MapBubble != 1 {
		t.Fatal("actual Spire admission lost its earned lower-entry spawn", life)
	}
	count = len(projected)
	admit(8)
	if len(projected) != count {
		t.Fatal("repeated actual admission duplicated recovery effects")
	}
}
