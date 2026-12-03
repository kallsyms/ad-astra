package bap

import (
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

type roiRaidAksisSource struct {
	Controllers []struct {
		Key, Name  string
		Variant    int
		Index      int
		Class      string `json:"component_class"`
		Candidates []struct {
			Member string `json:"name_hash"`
			Tiers  [][]struct {
				ChoiceName string `json:"name_hash"`
				Placement  struct {
					Arguments []struct {
						Schema    string   `json:"schema"`
						Component int      `json:"component_index"`
						Identity  []string `json:"identity_hashes"`
					} `json:"arguments"`
				} `json:"placement"`
			} `json:"tiers"`
		} `json:"candidate_placements"`
		AI struct {
			Policies []struct {
				Row, Selector int
				Areas         []string `json:"firing_area_sets"`
			} `json:"policies"`
		} `json:"ai"`
		Placements []struct{ Template string } `json:"placements"`
	} `json:"controllers"`
	Schemas map[string]roiRaidNativeSchema `json:"native_gate_schemas"`
}

func TestROIRaidAksisFixedActorIdentitiesMatchEveryNativeCandidateTier(t *testing.T) {
	source := loadROIRaidAksisSource(t)
	for _, actor := range roiRaidAksisActors() {
		matched := false
		for _, row := range source.Controllers {
			if row.Key != "3b251237" || row.Variant != 1 || row.Index+1 != actor.Key.Index || row.Class != "808007bc" {
				continue
			}
			if len(row.Candidates) != 1 || row.Candidates[0].Member != fmt.Sprintf("%08x", actor.Member) || len(row.Candidates[0].Tiers) != 3 {
				t.Fatal("fixed actor has no unique native member", actor)
			}
			for _, tier := range row.Candidates[0].Tiers {
				if len(tier) != 1 {
					t.Fatal("fixed actor candidate tier is ambiguous", actor)
				}
				// The C12 producer selects initializer native+28 before the
				// interface+8 fallback. Candidate choice names are independent.
				matches := 0
				for _, argument := range tier[0].Placement.Arguments {
					if argument.Schema != "80801333" {
						continue
					}
					component := 32
					if actor.Kind == "servitor" {
						component = 28
					}
					if argument.Component != component || len(argument.Identity) != 5 ||
						argument.Identity[1] == "811c9dc5" || argument.Identity[1] != fmt.Sprintf("%08x", actor.Combatant) {
						t.Fatal("fixed actor does not use its explicit typed combatant override", actor)
					}
					matches++
				}
				if matches != 1 {
					t.Fatal("fixed actor has no unique explicit AI initializer", actor)
				}
			}
			matched = true
		}
		if !matched {
			t.Fatal("fixed actor input has no source squad/candidate join", actor)
		}
	}
}

func loadROIRaidAksisSource(t *testing.T) roiRaidAksisSource {
	t.Helper()
	var source roiRaidAksisSource
	loadROIRaidAksisArtifact(t, "roi-raid-aksis-source.json.gz", &source)
	return source
}

func loadROIRaidAksisArtifact(t *testing.T, name string, target any) {
	t.Helper()
	file, err := os.Open("../../../progress_logs/ps4-port/" + name)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader, err := gzip.NewReader(file)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	if err := json.NewDecoder(reader).Decode(target); err != nil {
		t.Fatal(err)
	}
}

func TestROIRaidAksisChestObserverMatchesInstalledDamageable(t *testing.T) {
	source := loadROIRaidAksisSource(t)
	var input struct {
		Entities   map[string][]string `json:"entities"`
		Components map[string]struct {
			Schema       string  `json:"schema"`
			BaseVitality float64 `json:"base_vitality"`
		} `json:"components"`
	}
	loadROIRaidAksisArtifact(t, "roi-raid-aksis-input.json.gz", &input)
	matched := false
	for _, controller := range source.Controllers {
		if controller.Key == "c51f1499" && controller.Variant == 4 && controller.Index == 1 &&
			controller.Name == "o_boss_raycast" && len(controller.Placements) == 1 &&
			controller.Placements[0].Template == "8179e3e9" {
			matched = true
		}
	}
	damage := input.Components["8179e448"]
	if !matched || !slices.Contains(input.Entities["8179e3e9"], "8179e448") ||
		damage.Schema != "80aac4e7" || damage.BaseVitality != 1000 {
		t.Fatal("chest observer lacks an independently installed damageable")
	}
	command := roiRaidAksisChestCommand(true)
	if command.Registry != roiRaidGuardRegistry || command.Name != "o_boss_raycast" || command.Family != 4 || !command.Restart {
		t.Fatal("chest observer targets another source object")
	}
	state := command.State.(ObjectInitialState)
	if !state.Enabled || len(state.Arguments) != 1 || !state.Arguments[0].ReportBoundEntity {
		t.Fatal("chest lifetime must explicitly request its bound-entity getter")
	}
}

func TestROIRaidAksisPopulationUsesNativeRoutesAndElementAlternatives(t *testing.T) {
	source := loadROIRaidAksisSource(t)
	scene, err := destinationPackageScene(roiRaidCatalog, 72)
	if err != nil {
		t.Fatal(err)
	}
	for _, phase := range []string{"guard", "guard-boss"} {
		for round := range 3 {
			commands, err := roiRaidAksisPopulation(phase, round, false, true)
			if err != nil {
				t.Fatal(err)
			}
			enabledActors := 0
			for _, command := range commands {
				definition, err := scene.sensorNamed(fmt.Sprintf("%08x", command.Registry), command.Name, command.Family)
				if err != nil || !sensorResourceScopeAllows(definition, SelectedAccountPrimaryStream) {
					t.Fatal("missing native population binding", command.Name, err)
				}
				if _, err := command.State.record(false); err != nil {
					t.Fatal("native population cannot serialize", command.Name, err)
				}
				switch state := command.State.(type) {
				case ActorSensorState:
					if state.Enabled {
						enabledActors++
					}
				case SquadSensorState:
					if state.AIObjective == nil || state.Unknown68 == nil || state.ObjectiveAttachment == nil {
						t.Fatal("unrouted Aksis cohort", command.Name)
					}
					matched := false
					for _, controller := range source.Controllers {
						if controller.Key != fmt.Sprintf("%08x", state.AIObjective.Registry) || controller.Variant != 3 ||
							controller.Index != int(state.AIObjective.Index) || controller.Class != "80800560" {
							continue
						}
						for _, policy := range controller.AI.Policies {
							matched = matched || int32(policy.Row) == *state.ObjectiveAttachment && int32(policy.Selector) == *state.Unknown68
						}
					}
					if !matched {
						t.Fatal("population invented an AI selector/policy pairing", command.Name)
					}
				}
			}
			if enabledActors != 6 {
				t.Fatalf("%s round%d has %d elemental actors, want three captains and three servitors", phase, round, enabledActors)
			}
		}
		commands, err := roiRaidAksisPopulation(phase, 0, true, true)
		if err != nil {
			t.Fatal(err)
		}
		for _, command := range commands {
			switch state := command.State.(type) {
			case ActorSensorState:
				if state.Enabled || !command.Restart {
					t.Fatal("wipe kept or merely disabled an old elemental actor", command.Name)
				}
			case SquadSensorState:
				for _, count := range *state.DesiredMemberCounts {
					if count != 0 || !command.Restart {
						t.Fatal("wipe retained its old dynamic population", command.Name)
					}
				}
			}
		}
	}
}

// Walk the independent native descriptors, including the tagged predicate
// pointer. A Holder's absent target collection must select no entity; it must
// not silently become an all-player collection during a gate withdrawal.
func readROIRaidAksisGate(t *testing.T, reader *bubbleReader, schemas map[string]roiRaidNativeSchema, tag uint32, count int) {
	t.Helper()
	schema, exists := schemas[fmt.Sprintf("%08x", tag)]
	if !exists {
		t.Fatalf("missing native gate schema %08x", tag)
	}
	repetitions := 1
	if schema.Capacity > 0 {
		repetitions = schema.Capacity
		if count >= 0 && count <= schema.Capacity {
			repetitions = count
		} else if count >= 0 {
			t.Fatal("native gate array count exceeds capacity")
		}
	}
	for range repetitions {
		previous := -1
		for _, field := range schema.Fields {
			if field.Kind&0x100 != 0 && !reader.bit() {
				continue
			}
			switch kind := field.Kind & 255; kind {
			case 1:
				nestedCount := -1
				if field.Parameter == 1 {
					nestedCount = previous
				}
				readROIRaidAksisGate(t, reader, schemas, field.Child, nestedCount)
			case 34:
				if reader.bit() {
					readROIRaidAksisGate(t, reader, schemas, uint32(reader.u(32)), -1)
				}
			default:
				width := field.Width
				if kind == 2 {
					width = 1
				}
				if width < 1 || width > 64 {
					t.Fatal("unsupported native gate scalar", kind, width)
				}
				previous = int(reader.u(width))
			}
		}
	}
}

func TestROIRaidAksisGatesMatchNativeDescriptorsWithoutReplacingBoss(t *testing.T) {
	source := loadROIRaidAksisSource(t)
	scene, err := destinationPackageScene(roiRaidCatalog, 72)
	if err != nil {
		t.Fatal(err)
	}
	for _, enabled := range []bool{false, true} {
		seen := make(map[StorySensorKey]bool)
		for _, command := range roiRaidAksisBossGates(enabled, enabled, enabled) {
			key, err := command.sensorKey(roiRaidCatalog)
			if err != nil || seen[key] || command.Restart || command.Family != 24 && command.Family != 33 {
				t.Fatal("gate replaced an actor or duplicated a sparse key", command.Name, err)
			}
			seen[key] = true
			definition, err := scene.sensorNamed("3b251237", command.Name, command.Family)
			if err != nil || definition.AuthSchema == nil {
				t.Fatal("gate has no native authority", command.Name, err)
			}
			tag := uint32(0x80800750)
			if command.Family == 24 {
				tag = 0x8080065c
				holder := command.State.(HolderSensorState)
				if holder.Targets != nil || holder.Filter.Registry == roiRaidAksisRegistry != enabled {
					t.Fatal("holder withdrawal retained a target collection", command.Name)
				}
			}
			record, err := command.State.record(false)
			if err != nil {
				t.Fatal(err)
			}
			reader := newBubbleReader(record.Data)
			if reader.bit() || !reader.bit() {
				t.Fatal("gate wrapper changed")
			}
			readROIRaidAksisGate(t, reader, source.Schemas, tag, -1)
			if command.Family == 24 && reader.bit() {
				t.Fatal("server fabricated holder feedback")
			}
			if reader.err != nil || reader.Position != record.Bits {
				t.Fatalf("%s native descriptor consumed %d/%d bits: %v", command.Name, reader.Position, record.Bits, reader.err)
			}
		}
	}
}

func TestROIRaidAksisInterruptRoutesUseSourceAreasAndKeepBossLifetime(t *testing.T) {
	source := loadROIRaidAksisSource(t)
	for position, area := range []string{"3b251237:42:311", "3b251237:42:312", "3b251237:42:313", "3b251237:42:314"} {
		// Latest state can advance before this durable historical command is
		// projected. Its declared name retains the original route parameter.
		state := map[string]any{"phase": "guard-boss", "aksis": map[string]any{"stage": "damage", "position": float64((position + 1) % 4)}}
		commands, handled, err := roiRaidAksisCommands(game.Command{Type: "encounter.activate", Objective: fmt.Sprintf("aksis-teleport-%d", position)}, state)
		if !handled || err != nil || len(commands) == 0 {
			t.Fatal("interrupt did not resolve", err)
		}
		route := commands[0].State.(SquadSensorState)
		matched := false
		for _, controller := range source.Controllers {
			if controller.Key != "3b251237" || controller.Name != "obj_boss" {
				continue
			}
			for _, policy := range controller.AI.Policies {
				if int32(policy.Row) == *route.ObjectiveAttachment && int32(policy.Selector) == *route.Unknown68 {
					matched = reflect.DeepEqual(policy.Areas, []string{area})
				}
			}
		}
		if !matched || commands[0].Restart {
			t.Fatal("interrupt invented a boss route or replaced its lifetime", position)
		}
	}
	for _, effect := range []string{"aksis-teleport", "aksis-teleport-4", "aksis-rearm-3", "aksis-containment-round-0"} {
		_, handled, _ := roiRaidAksisCommands(game.Command{Type: "encounter.activate", Objective: effect}, map[string]any{"phase": "guard-boss"})
		if handled {
			t.Fatal("projector accepted an undeclared historical parameter", effect)
		}
	}
}

func TestROIRaidAksisRoundAndPlatformEffectsRetainHistoricalParameters(t *testing.T) {
	state := map[string]any{"phase": "guard-boss", "aksis": map[string]any{"cycle": float64(15), "usedPillars": []any{float64(0), float64(1)}}}
	for round := range 3 {
		commands, handled, err := roiRaidAksisCommands(game.Command{Type: "encounter.activate", Objective: fmt.Sprintf("aksis-rearm-%d", round)}, state)
		if !handled || err != nil {
			t.Fatal("historical cycle failed", round, err)
		}
		for _, command := range commands {
			if command.Family == 4 || command.Registry == roiRaidAksisRegistry && command.Name == "boss.sq_boss__boss" {
				t.Fatal("cycle recreated the boss or a previously consumed platform", command.Name)
			}
		}
	}
	for pillar := range 4 {
		commands, handled, err := roiRaidAksisCommands(game.Command{Type: "encounter.activate", Objective: fmt.Sprintf("aksis-pillar-used-%d", pillar)}, state)
		if !handled || err != nil || len(commands) != 1 || !commands[0].Restart ||
			commands[0].Name != fmt.Sprintf("boss.safe_zone[%d].o_safe_zone", pillar) || commands[0].State.(ObjectInitialState).Enabled {
			t.Fatal("platform consumption was not scoped to the earned distinct pillar", pillar, commands, err)
		}
	}
	commands, handled, err := roiRaidAksisCommands(game.Command{Type: "encounter.activate", Objective: "aksis-opening"}, state)
	if !handled || err != nil {
		t.Fatal("clean recovery did not create an opening", err)
	}
	platforms := 0
	for _, command := range commands {
		if command.Family == 4 && command.State.(ObjectInitialState).Enabled {
			platforms++
		}
	}
	if platforms != 4 {
		t.Fatal("clean opening retained a prior attempt's consumed pillars", platforms)
	}
	commands, handled, err = roiRaidAksisCommands(game.Command{Type: "encounter.activate", Objective: "raid-wipe"}, state)
	if !handled || err != nil {
		t.Fatal("Aksis wipe projection failed", err)
	}
	for _, command := range commands {
		if object, ok := command.State.(ObjectInitialState); ok && (object.Enabled || !command.Restart) {
			t.Fatal("wipe merely disabled a still-live managed object", command.Name)
		}
	}
}

func TestROIRaidAksisThirdContainmentRefillRetainsCannonsAndHasSevenTotalSources(t *testing.T) {
	for _, count := range []int{3, 1} {
		commands, handled, err := roiRaidAksisCommands(game.Command{Type: "encounter.activate",
			Objective: fmt.Sprintf("aksis-containment-refill-%d", count)}, map[string]any{"phase": "guard"})
		if !handled || err != nil {
			t.Fatal("third containment round cannot replenish its real charge sources", err)
		}
		enabled := 0
		for _, command := range commands {
			if command.Registry != roiRaidAksisRegistry || command.Family != 1 && command.Family != 2 ||
				!command.Restart || len(command.Name) < len("promise_servitor[") || command.Name[:len("promise_servitor[")] != "promise_servitor[" {
				t.Fatal("Servitor refill replaced a cannon, boss, pickup or other population", command.Name)
			}
			if actor, ok := command.State.(ActorSensorState); ok && actor.Enabled {
				enabled++
			}
		}
		if enabled != count {
			t.Fatal("third containment refill has an incorrect number of real charge sources", enabled, count)
		}
	}
}

func TestROIRaidAksisOpeningActualPublicationFreezesFailedWholeWrite(t *testing.T) {
	activity, session, connection, written := resumeAllocationFixture(t)
	definition := roiRaidCandidateDefinition()
	activity.kind, activity.policy, activity.selection = definition.Kind, &definition, roiRaidNormalSelection
	session.selectedCore.Catalog = roiRaidCatalog
	session.selectedCore.Admission = &ActivityAdmissionLayout{Registry: roiRaidCommonRegistry, FirstPlayer: 4, PlayerSlots: 16}
	command := game.Command{ID: "aksis-earned-entry", Type: "encounter.activate", Objective: "aksis-opening"}
	state := map[string]any{"phase": "guard-boss", "sceneEpoch": float64(1), "aksis": map[string]any{"cycle": float64(0), "stage": "charges", "usedPillars": []any{}}}
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	connection.fail = true
	if err := activity.projectROIRaid(ctx, command, state); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("Aksis opening did not reach actual failing transport", err)
	}
	failed := <-written
	// New native state may arrive while the transport is broken. Retry must
	// use the original plan, including its allocations and authority revisions.
	state["aksis"].(map[string]any)["stage"] = "final-stand"
	state["aksis"].(map[string]any)["cycle"] = float64(2)
	connection.fail = false
	if err := activity.projectROIRaid(ctx, command, state); err != nil {
		t.Fatal(err)
	}
	if retry := <-written; !reflect.DeepEqual(failed, retry) {
		t.Fatal("failed whole-write changed Aksis allocation or gate revisions")
	}
	key := StorySensorKey{roiRaidAksisRegistry, 2, 93}
	boss, ok := session.selectedCore.MissionAuthority[key].(ActorSensorState)
	if !ok || !boss.Enabled || boss.Generation == nil || *boss.Generation == 0 {
		t.Fatal("native opening lost its boss lifetime", boss)
	}
	if err := activity.projectROIRaid(ctx, command, state); err != nil || len(written) != 0 {
		t.Fatal("duplicate opening replaced the boss or republished gates", err)
	}
	state["aksis"].(map[string]any)["stage"] = "damage"
	if err := activity.projectROIRaid(ctx, game.Command{ID: "earned-stun", Type: "encounter.activate", Objective: "aksis-stun"}, state); err != nil {
		t.Fatal(err)
	}
	<-written
	if retained := session.selectedCore.MissionAuthority[key].(ActorSensorState); !reflect.DeepEqual(retained, boss) {
		t.Fatal("opening the damage gate replaced or edited boss authority")
	}
}
