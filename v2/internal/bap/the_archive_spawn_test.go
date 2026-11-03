package bap

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func archiveIndependentVaultSpawn(t *testing.T) uint32 {
	t.Helper()
	blob, err := os.ReadFile("testdata/the-archive-vault-spawn.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Current      int32  `json:"current"`
		Group        string `json:"group"`
		SourceHex    string `json:"source_hex"`
		SourceSHA256 string `json:"source_sha256"`
		RowOffset    int    `json:"row_offset"`
		RawRowHex    string `json:"raw_row_hex"`
	}
	if err := json.Unmarshal(blob, &fixture); err != nil {
		t.Fatal(err)
	}
	raw, err := hex.DecodeString(fixture.SourceHex)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(raw)
	row, err := hex.DecodeString(fixture.RawRowHex)
	if err != nil || fixture.Current != 208 || fixture.RowOffset != 32 || len(row) != 48 ||
		hex.EncodeToString(sum[:]) != fixture.SourceSHA256 || !reflect.DeepEqual(row, raw[32:80]) {
		t.Fatal("changed independent resident208 player-spawn fixture", err)
	}
	group := binary.BigEndian.Uint32(row[32:36])
	if fmt.Sprintf("%08x", group) != fixture.Group {
		t.Fatal("spawn group does not match raw installed row")
	}
	return group
}

func archiveProjectedLifetime(t *testing.T, id string, state map[string]any) ActivityLifetimeState {
	t.Helper()
	commands, err := theArchiveEffects(game.Command{Type: "objective.activate", Objective: id}, state)
	if err != nil {
		t.Fatal(err)
	}
	for _, command := range commands {
		if command.Family != 16 {
			continue
		}
		wire, err := command.State.(ActivityLifetimeState).record(false)
		if err != nil {
			t.Fatal(err)
		}
		life, err := readActivityLifetimeRecord(wire)
		if err != nil {
			t.Fatal(err)
		}
		return life
	}
	t.Fatal("missing normal lifetime publication")
	return ActivityLifetimeState{}
}

func TestTheArchiveVaultCheckpointUsesIndependentResidentSpawn(t *testing.T) {
	group := archiveIndependentVaultSpawn(t)
	activity := theArchiveDefinition()
	definition, err := checkpointDefinitionFor(activity, "vault", "defend")
	if err != nil {
		t.Fatal(err)
	}
	body, err := activity.Checkpoints.Generate("vault")
	if err != nil {
		t.Fatal(err)
	}
	for _, resume := range []bool{false, true} {
		t.Run(fmt.Sprintf("resume=%v", resume), func(t *testing.T) {
			wire, err := definition.lifecycle(body, resume)
			if err != nil {
				t.Fatal(err)
			}
			records, err := readInitialSensorRecords(wire)
			if err != nil {
				t.Fatal(err)
			}
			key := StorySensorKey{definition.Admission.Registry, 16, definition.Admission.Lifetime}
			life, err := readActivityLifetimeRecord(records[key])
			phase := ActivityLifetimeInitial
			if resume {
				phase = ActivityLifetimePlaying
			}
			if err != nil || life.Phase != phase || life.PhaseIndex != 3 || life.MapBubble != 26 ||
				life.SpawnOverrideSlice != 208 || life.SpawnGroupName != group {
				t.Fatalf("Vault checkpoint retained the old unnamed recovery: %+v %v", life, err)
			}
		})
	}
}

func TestTheArchiveVaultSpawnRequiresCurrentEarnedDefense(t *testing.T) {
	group := archiveIndependentVaultSpawn(t)
	for _, tc := range []struct {
		name, scene, objective string
		deployed, want         bool
	}{
		{"current defense", "vault", "defend", true, true},
		{"first repair", "vault", "repair-1", true, true},
		{"second repair", "vault", "repair-2", true, true},
		{"final combat", "vault", "clear-final", true, true},
		{"extraction", "vault", "extract", true, true},
		{"before actual Deploy", "vault", "defend", false, false},
		{"unadmitted", "", "defend", true, false},
		{"Hall retry", "hall", "defend", true, false},
		{"travel", "route-15", "defend", true, false},
		{"Vault waypoint from Hall", "hall", "vault", true, false},
		{"actual Vault initial approach", "vault", "core", false, false},
		{"Hall access", "hall", "access", true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			life := archiveProjectedLifetime(t, tc.objective, map[string]any{"scene": tc.scene, "ghostDeployed": tc.deployed})
			if tc.want {
				if life.SpawnOverrideSlice != 208 || life.SpawnGroupName != group {
					t.Fatal("earned Vault lost resident recovery", life)
				}
			} else if life.SpawnOverrideSlice != -1 || life.SpawnGroupName != EmptyDefinitionHash {
				t.Fatal("Hall/travel/unearned publication acquired a foreign Vault recovery", life)
			}
		})
	}
}

func TestTheArchiveCapturedRetryHallAndVaultReentryPreservesEarnedState(t *testing.T) {
	runtime, err := game.OpenDefinition(t.Context(), t.Name(), "guardian", game.TheArchiveDefinition(), nil)
	if err != nil {
		t.Fatal(err)
	}
	serial := 0
	send := func(kind string, fields map[string]any) {
		t.Helper()
		serial++
		state := runtime.Snapshot().State
		data := map[string]any{"scene": state["scene"], "epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"]}
		for key, value := range fields {
			data[key] = value
		}
		if err := runtime.Dispatch(t.Context(), game.Event{ID: fmt.Sprint(serial), Type: kind, Data: data}); err != nil {
			t.Fatal(err)
		}
	}
	send("activity.created", nil)
	send("activity.ready", nil)
	for _, scene := range []string{"route-3", "route-20", "route-8", "route-15", "hall"} {
		send("strike.scene.ready", map[string]any{"id": scene})
	}
	for _, group := range theArchiveCohorts["hall"].Groups {
		send("strike.squad", map[string]any{"name": group.Name, "sequence": 1, "generation": 1,
			"authorityGeneration": 1, "quota": group.Counts, "consumedByTemplate": group.Counts})
	}
	send("strike.actor", map[string]any{"name": "hall-captain", "sequence": 1, "generation": 1, "authorityGeneration": 1, "bodyVitality": 14, "retired": false})
	send("strike.actor.killed", map[string]any{"name": "hall-captain", "authorityGeneration": 1, "killed": true, "requiresDeathWitness": true, "allowsRetiredDeathWitness": true})
	send("strike.actor", map[string]any{"name": "hall-captain", "sequence": 2, "generation": 1, "authorityGeneration": 1, "bodyVitality": 0, "retired": true})
	for range 10 {
		send("combat.report", map[string]any{"kind": "kill", "primary": true})
	}
	send("strike.interaction", map[string]any{"name": "access"})
	send("strike.scene.ready", map[string]any{"id": "vault"})
	send("combat.report", map[string]any{"kind": "death", "solo": true}) // Actual first core-stage misadventure.
	send("strike.interaction", map[string]any{"name": "core"})
	if runtime.Snapshot().State["sceneEpoch"] != float64(6) {
		t.Fatal("captured pre-retry epoch differs")
	}
	send("combat.report", map[string]any{"kind": "death", "solo": true})
	send("strike.checkpoint.retry", map[string]any{"scene": "vault", "epoch": float64(7)})
	send("strike.scene.ready", map[string]any{"id": "hall"})
	state := runtime.Snapshot().State
	if state["sceneEpoch"] != float64(8) || archiveProjectedLifetime(t, "vault", state).SpawnOverrideSlice != -1 {
		t.Fatal("captured intervening Hall admission acquired a Vault override", state)
	}
	send("strike.scene.ready", map[string]any{"id": "vault"})
	state = runtime.Snapshot().State
	if state["sceneEpoch"] != float64(9) || state["phase"] != "defend" || state["hallCleared"] != true || state["accessOpened"] != true || state["ghostDeployed"] != true {
		t.Fatal("captured 6→7→Hall8→Vault9 reentry lost earned progress", state)
	}
	stats := state["stats"].(map[string]any)
	if stats["kills"] != float64(10) || stats["deaths"] != float64(2) {
		t.Fatal("retry changed earned statistics", stats)
	}
	if life := archiveProjectedLifetime(t, "defend", state); life.SpawnOverrideSlice != 208 || life.SpawnGroupName != archiveIndependentVaultSpawn(t) {
		t.Fatal("fresh admitted Vault did not restore the earned recovery", life)
	}
	// The actual trace emitted all six generation2 demand[1] controllers.
	// Preserve that valid restoration; this test makes no sensing-success claim.
	core := &selectedAccountCore{Catalog: "the-archive", Role: SelectedAccountPrimaryStream, MissionAuthority: map[StorySensorKey]missionSensorState{}}
	for attempt := range 2 {
		commands, err := theArchiveEffects(game.Command{Type: "encounter.activate", Objective: "defense-1"}, state)
		if err != nil {
			t.Fatal(err)
		}
		count := 0
		for _, command := range commands {
			if command.Family != 1 {
				continue
			}
			key, err := command.sensorKey("the-archive")
			if err != nil {
				t.Fatal(err)
			}
			if _, _, err := core.applyMissionSensorCommand(key, command.State, command.Restart, uint32(attempt+1)); err != nil {
				t.Fatal(err)
			}
			current := core.MissionAuthority[key].(SquadSensorState)
			if *current.Generation != uint32(attempt+1) || !reflect.DeepEqual(*current.DesiredMemberCounts, []int16{1}) {
				t.Fatal("reentry changed the valid six-controller demand", current)
			}
			count++
		}
		if count != 6 {
			t.Fatal("reentry omitted a defense controller", count)
		}
	}
	if err := runtime.Drain(t.Context(), func(game.Command) error { return nil }); err != nil {
		t.Fatal(err)
	}
}
