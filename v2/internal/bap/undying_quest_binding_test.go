package bap

import (
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"os"
	"strconv"
	"testing"
)

func TestHungerPangsTerminalBindingMatchesIndependentPlacement(t *testing.T) {
	t.Parallel()
	blob, err := os.ReadFile("../../../testdata/research/ps3/analysis/20261008-strike-inventory/undying-morgath-quest-binding.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Controller struct {
			Registry     string
			Family       int
			Index        int
			Name         string
			Initializers []struct {
				Bytes string
			} `json:"initializer_bytes"`
		}
	}
	if err := json.Unmarshal(blob, &fixture); err != nil {
		t.Fatal(err)
	}
	registry, err := strconv.ParseUint(fixture.Controller.Registry, 16, 32)
	if err != nil || len(fixture.Controller.Initializers) != 3 {
		t.Fatalf("invalid independent controller fixture: %v", err)
	}
	var combatant uint32
	for _, initializer := range fixture.Controller.Initializers {
		words, err := hex.DecodeString(initializer.Bytes)
		if err != nil || len(words) != 36 || binary.BigEndian.Uint32(words[:4]) != 0x80801333 ||
			binary.BigEndian.Uint32(words[8:12]) != 33 {
			t.Fatalf("invalid placed AI initializer: %x %v", words, err)
		}
		// The bytes include the preceding schema word. Native 0021f284
		// resolves initializer +0x10, and the report producer carries that
		// value to C12 actor +0x04; +0x14 belongs to a separate AI field.
		name := binary.BigEndian.Uint32(words[20:24])
		if combatant != 0 && combatant != name {
			t.Fatal("authored tiers disagree on named combatant")
		}
		combatant = name
	}
	key := StorySensorKey{uint32(registry), fixture.Controller.Family, fixture.Controller.Index}
	for _, quest := range []bool{false, true} {
		scenes, err := takenUndyingMindPolicy(quest).spec().resolve()
		if err != nil {
			t.Fatal(err)
		}
		scene := scenes[88]
		binding, found := scene.bindings[key]
		if !found || binding.ID != fixture.Controller.Name || (binding.QuestCombatantHash == combatant) != quest {
			t.Fatalf("quest=%v wrong authored terminal binding: %+v", quest, binding)
		}
		generation := uint32(4)
		demand := []int16{1}
		authority := map[StorySensorKey]missionSensorState{key: SquadSensorState{Generation: &generation, DesiredMemberCounts: &demand}}
		got, current, admitted := authoredStrikeQuestCombatant(scene, authority, nil, combatant)
		if admitted != quest || quest && (got.ID != binding.ID || current != generation) {
			t.Fatalf("quest=%v terminal ownership admission: %+v generation=%d admitted=%v", quest, got, current, admitted)
		}
		if _, _, admitted := authoredStrikeQuestCombatant(scene, authority, nil, 0x3699bd3d); admitted {
			t.Fatal("secondary AI identity admitted Morgath credit")
		}
		demand[0] = 0
		if _, _, admitted := authoredStrikeQuestCombatant(scene, authority, nil, combatant); admitted {
			t.Fatal("retired named-knight demand still admitted terminal credit")
		}
	}
}
