package bap

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"reflect"
	"strconv"
	"testing"
)

type dreadPatrolSourceFixture struct {
	Source []struct {
		Tag, SHA256 string
		Size        int
		RawHex      string `json:"raw_hex"`
	}
	Controllers []struct {
		Key, Name        string
		Variant, Index   int
		ConfigTag        string `json:"config_tag"`
		DescriptorOffset int    `json:"descriptor_offset"`
		MapBubble        int32  `json:"map_bubble"`
	}
	Squads []struct {
		Registry, Name, Tag string
		Index               int
		Members             []struct {
			Offset   int
			NameHash string `json:"name_hash"`
			Tiers    [3][]struct {
				Offset, TemplateOffset int
				Template               string
				Initializers           []struct {
					Offset         int
					IdentityHashes []string `json:"identity_hashes"`
				}
			}
		}
	}
}

func dreadPatrolFixture(t *testing.T) (dreadPatrolSourceFixture, map[string][]byte) {
	t.Helper()
	blob, err := os.ReadFile("testdata/dread-patrol-source-contract.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture dreadPatrolSourceFixture
	if err := json.Unmarshal(blob, &fixture); err != nil {
		t.Fatal(err)
	}
	if len(fixture.Source) != 109 || len(fixture.Controllers) != 88 || len(fixture.Squads) != 17 {
		t.Fatal("bounded installed source scope changed")
	}
	raw := make(map[string][]byte)
	for _, pin := range fixture.Source {
		data, err := hex.DecodeString(pin.RawHex)
		if err != nil || len(data) != pin.Size || fmt.Sprintf("%x", sha256.Sum256(data)) != pin.SHA256 {
			t.Fatal("source hash/size mismatch", pin.Tag, err)
		}
		raw[pin.Tag] = data
	}
	return fixture, raw
}

func dreadPatrolWord(t *testing.T, raw map[string][]byte, tag string, offset int) uint32 {
	t.Helper()
	data := raw[tag]
	if offset < 0 || offset+4 > len(data) {
		t.Fatal("source field outside pinned tag", tag, offset)
	}
	return binary.BigEndian.Uint32(data[offset:])
}

func TestDreadPatrolInstalledSceneBindingsAndNativeBossIdentity(t *testing.T) {
	fixture, raw := dreadPatrolFixture(t)
	definition := dreadPatrolDefinition()
	if definition.Global.PrimaryChecksum != dreadPatrolWord(t, raw, "812700e8", 8) ||
		definition.Global.WorldChecksum != dreadPatrolWord(t, raw, "812700e8", 12) ||
		definition.Global.BubbleCount != int32(dreadPatrolWord(t, raw, "812700e8", 0x34)) {
		t.Fatal("installed scenario identity changed")
	}
	for index, phase := range dreadPatrolPhases {
		if phase != dreadPatrolWord(t, raw, "812700e8", 0x760+index*8) {
			t.Fatal("installed phase order changed", index)
		}
	}
	scenes, err := dreadPatrolSpec().resolve()
	if err != nil || len(scenes) != 19 {
		t.Fatal("complete private map admission", err)
	}
	for _, controller := range fixture.Controllers {
		registry := dreadPatrolWord(t, raw, controller.ConfigTag, controller.DescriptorOffset+36)
		packed := dreadPatrolWord(t, raw, controller.ConfigTag, controller.DescriptorOffset+40)
		if fmt.Sprintf("%08x", registry) != controller.Key || packed != uint32(controller.Variant)<<24|uint32(controller.Index) {
			t.Fatal("native descriptor identity", controller.Name)
		}
		scene, err := destinationPackageScene("dread-patrol", controller.MapBubble*8)
		if err != nil {
			t.Fatal(err)
		}
		loaded, err := scene.sensorNamed(controller.Key, controller.Name, controller.Variant)
		if err != nil || loaded.Index != controller.Index {
			t.Fatal("runtime roster differs from independently pinned descriptor", controller.Name, err)
		}
	}
	for _, squad := range fixture.Squads {
		scene, err := destinationPackageScene("dread-patrol", 128)
		if err != nil {
			t.Fatal(err)
		}
		loaded, err := missionSquadMembers("dread-patrol", scene, dreadPatrolHunt, squad.Name)
		if err != nil || len(loaded) != len(squad.Members) {
			t.Fatal("source member categories", squad.Name, err)
		}
		for index, member := range squad.Members {
			if loaded[index].NameHash != fmt.Sprintf("%08x", dreadPatrolWord(t, raw, squad.Tag, member.Offset)) {
				t.Fatal("source member name", squad.Name)
			}
			for tier, candidates := range member.Tiers {
				if len(loaded[index].Alternatives[tier]) != len(candidates) {
					t.Fatal("source alternatives dropped", squad.Name)
				}
				for ordinal, candidate := range candidates {
					if dreadPatrolWord(t, raw, squad.Tag, candidate.Offset-4) != 0x80800406 ||
						dreadPatrolWord(t, raw, squad.Tag, candidate.Offset+8) != 0x80800906 ||
						loaded[index].Alternatives[tier][ordinal] != fmt.Sprintf("%08x", dreadPatrolWord(t, raw, squad.Tag, candidate.Offset)) {
						t.Fatal("native typed placement", squad.Name)
					}
					if squad.Index == 28 {
						if len(candidate.Initializers) != 1 || dreadPatrolWord(t, raw, squad.Tag, candidate.Initializers[0].Offset-4) != 0x80801333 ||
							dreadPatrolWord(t, raw, squad.Tag, candidate.Initializers[0].Offset+16) != dreadPatrolBoss {
							t.Fatal("ultra report identity is not native initializer+10")
						}
					}
				}
			}
		}
	}
	bossKey := StorySensorKey{dreadPatrolHunt, 1, 28}
	authority := map[StorySensorKey]missionSensorState{bossKey: SquadSensorState{
		Generation: resourcePointer(uint32(4)), DesiredMemberCounts: resourcePointer([]int16{1}),
	}}
	binding, generation, admitted := authoredStrikeQuestCombatant(scenes[128], authority, nil, dreadPatrolBoss)
	if !admitted || binding.key != bossKey || generation != 4 {
		t.Fatal("unique active boss terminal admission")
	}
	for _, wrong := range []uint32{0x96fffadd, 0x10c1f1a7, EmptyDefinitionHash} {
		if _, _, admitted := authoredStrikeQuestCombatant(scenes[128], authority, nil, wrong); admitted {
			t.Fatal("foreign identity acquired boss proof", wrong)
		}
	}
}

func TestDreadPatrolSelectionRetainsInstalledQuestCategory(t *testing.T) {
	blob, err := os.ReadFile("../../../testdata/research/ps3/analysis/20261010-story-rollout-inventory/inventory.json")
	if err != nil {
		t.Fatal(err)
	}
	var inventory struct {
		Rows []struct {
			Node       int    `json:"node_index"`
			Hash       string `json:"activity_hash"`
			Type       string `json:"activity_type_hash"`
			Identifier string `json:"authored_identifier"`
		}
	}
	if err := json.Unmarshal(blob, &inventory); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, row := range inventory.Rows {
		if row.Node != 234 {
			continue
		}
		found = true
		hash, _ := strconv.ParseUint(row.Hash, 16, 32)
		category, _ := strconv.ParseUint(row.Type, 16, 32)
		definition := dreadPatrolDefinition()
		if dreadPatrolSelection != (DirectorSelection{ActivityHash: uint32(hash), ActivityType: uint32(category)}) ||
			definition.Global.ActivityIndex != 234 || definition.Global.ActivityIdentifier != row.Identifier ||
			!definition.Completes || definition.Mission == nil || !definition.StoryProtocol {
			t.Fatal("normal installed quest activity registration")
		}
		registered, ok := activityDefinitions[dreadPatrolSelection]
		if !ok || registered.Kind != "dread-patrol" {
			t.Fatal("ordinary selection is not registered")
		}
		global, err := activityGlobalDefinition(dreadPatrolSelection)
		if err != nil || !global.HasGameplayStatistics || !global.GameplayClockInitiallyPaused {
			t.Fatal("Quest category lost the authored gameplay startup clock boundary", err)
		}
		if _, ok := activityCompletionPolicy(dreadPatrolSelection, registered); !ok {
			t.Fatal("ordinary activity completion has no installed history binding")
		}
	}
	if !found {
		t.Fatal("missing installed activity234")
	}
}

func TestDreadPatrolBeaconIntrinsicFilterAndEarnedPopulationRetirement(t *testing.T) {
	_, raw := dreadPatrolFixture(t)
	// Definition root0x234 is separate from runtime root0x50. Native's
	// definition+1cc mode and+1d0 label are at file400/404.
	if dreadPatrolWord(t, raw, "8127cce0", 0x400) != 0 ||
		dreadPatrolWord(t, raw, "8127cce0", 0x404) != EmptyDefinitionHash {
		t.Fatal("beacon interaction source mode/label changed")
	}
	commands, err := dreadPatrolPopulation(map[string]any{"phase": "plant0", "scene": "hull"}, false)
	if err != nil {
		t.Fatal(err)
	}
	for _, command := range commands {
		if command.Family == 4 && command.Name == dreadPatrolBeacons[0].Name {
			state := command.State.(ObjectInitialState)
			filter := state.Arguments[0].Filter
			if !state.Enabled || filter == nil || filter.Reference != nil || filter.Field0 != ObjectFilterIntrinsicOnly || filter.Field2 != 1 || filter.Field3 {
				t.Fatal("intrinsic beacon arming changed")
			}
		}
	}
	bossName := dreadPatrolHuntPrefix(2, 0) + "._sq_taken[0]"
	state := map[string]any{"phase": "hunt", "scene": "trench", "huntGroup": float64(2),
		"squads": map[string]any{}, "destroyedBlights": map[string]any{}, "scoutRevision": float64(2)}
	commands, err = dreadPatrolPopulation(state, false)
	if err != nil {
		t.Fatal(err)
	}
	active, blights := 0, 0
	for _, command := range commands {
		switch value := command.State.(type) {
		case SquadSensorState:
			if value.DesiredMemberCounts != nil && reflect.DeepEqual(*value.DesiredMemberCounts, []int16{1}) {
				active++
				if value.AIObjective == nil || value.Unknown68 == nil || *value.Unknown68 != 1 ||
					value.ObjectiveAttachment == nil || *value.ObjectiveAttachment != 0 {
					t.Fatal("authored selector/attachment routing changed")
				}
			}
		case ObjectInitialState:
			if value.Enabled {
				blights++
				if len(value.Arguments) != 1 || !value.Arguments[0].ReportBoundEntity {
					t.Fatal("blight destruction lacks bound-entity request")
				}
			}
		}
	}
	if active != 5 || blights != 3 {
		t.Fatal("finite ultra release changed", active, blights)
	}
	state["squads"] = map[string]any{bossName: map[string]any{"cleared": true}}
	commands, err = dreadPatrolPopulation(state, false)
	if err != nil {
		t.Fatal(err)
	}
	for _, command := range commands {
		if command.Name == bossName && !reflect.DeepEqual(*command.State.(SquadSensorState).DesiredMemberCounts, []int16{0}) {
			t.Fatal("earned boss demand recreated")
		}
	}
}

func TestDreadPatrolNavigationUsesAuthoredBeaconAndScoutGeometry(t *testing.T) {
	_, raw := dreadPatrolFixture(t)
	for index, tag := range []string{"8127cb35", "8127cc73", "8127cb59"} {
		// This is a one-element80800406 array: count3b0/schema3b4,
		// two reserved words, then its placement at3c0. The pointer-target
		// candidate layout used above has a different preceding header.
		if dreadPatrolWord(t, raw, tag, 0x3b0) != 1 || dreadPatrolWord(t, raw, tag, 0x3b4) != 0x80800406 ||
			dreadPatrolWord(t, raw, tag, 0x3c8) != 0x80800906 {
			t.Fatal("beacon transform is not a typed source placement")
		}
		for axis, coordinate := range dreadPatrolBeacons[index].Position {
			source := math.Float32frombits(dreadPatrolWord(t, raw, tag, 0x3e0+axis*4))
			if coordinate != source {
				t.Fatal("beacon HUD target differs from source transform", index, axis)
			}
		}
	}
	// The independently decoded volume row is at0xae0. Its runtime resource
	// reference and identity transform are separate from its world-space bounds.
	if dreadPatrolWord(t, raw, "8127ccbc", 0xae8) != dreadPatrolMission ||
		dreadPatrolWord(t, raw, "8127ccbc", 0xaec) != 58<<24|76 {
		t.Fatal("scout volume no longer resolves exact F58:76")
	}
	for axis, coordinate := range dreadPatrolScoutWaypoint {
		minimum := math.Float32frombits(dreadPatrolWord(t, raw, "8127ccbc", 0xb80+axis*4))
		maximum := math.Float32frombits(dreadPatrolWord(t, raw, "8127ccbc", 0xb90+axis*4))
		if math.Abs(float64(coordinate)-(float64(minimum)+float64(maximum))/2) > 0.00002 {
			t.Fatal("scout HUD target differs from source volume center", axis)
		}
	}
}
