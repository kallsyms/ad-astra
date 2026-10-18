package bap

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// Combat projection fixtures begin inside an already admitted scene. Supply
// that omitted player/bootstrap boundary explicitly using the same complete
// native-shaped F12 as the startup tests. Do not use this in cold-admission or
// readiness-negative tests, and do not alter their actor/door/scanner reports.
func admitStrikePresentationSceneForTest(t *testing.T, session *Session) {
	t.Helper()
	core, wire := session.selectedCore, session.restorationWire()
	if core == nil || core.Role != SelectedAccountPrimaryStream || !core.Published ||
		!core.ClientSceneInitialized || wire.current == nil || wire.current.Index < 0 ||
		core.PendingMissionSceneLoad != nil || core.Publication.loadPending() || core.Join.ServiceToken == 0 {
		t.Fatal("presentation fixture lacks an admitted primary scene")
	}
	if core.Story == nil {
		core.Story = &storyMissionState{Kind: core.Catalog}
	}
	core.Story.Ready, core.Story.Started = true, true
	wire.active = true
	core.observeMissionSceneCurrent(session)
	key := core.primaryPlayerSensorKey()
	request := startupPlayerSensorRequest(t, SelectedAccountRequest{ServiceToken: session.serviceToken},
		key, wire.current.Index>>3, core.Senses[key].Sequence+1, true, true)
	decoded, err := DecodeStorySense(request.Body)
	if err != nil || len(decoded.Records) != 1 {
		t.Fatal("admitted player fixture failed to decode", err)
	}
	player := decoded.Records[0]
	player.LoadEpoch = wire.sensorEpoch
	if core.Senses == nil {
		core.Senses = make(map[StorySensorKey]StorySenseRecord)
	}
	core.Senses[key] = player
	if clock, _ := core.publicationGameplayClock(); !clock.started {
		worldID := core.Join.ServiceToken
		board := core.admissionScoreboard(core.scoreboardSensorKey()).(ActivityScoreboard)
		board.ClockReference = &ActivityClockReference{WorldID: resourcePointer(worldID)}
		core.MissionAuthority[core.scoreboardSensorKey()] = board
		clock, err := newGameplayClock(worldID, 100)
		if err != nil {
			t.Fatal(err)
		}
		core.commitGameplayClock(clock)
	}
	wire.restoreSensorClock(sensorClockState{Sequence: 500, Frame: 500, At: time.Now()})
}

func TestOrdinaryStrikePresentationSourceAndColdRegistration(t *testing.T) {
	data, err := os.ReadFile("testdata/strike-presentation-source.json")
	if err != nil {
		t.Fatal(err)
	}
	var source struct {
		Bindings []struct {
			Catalog, Cue, Registry, Name string
			AuthoritySchema              string `json:"authority_schema"`
			SequenceResource             string `json:"sequence_resource"`
			Family, Index                int
			Events                       []json.RawMessage
		}
	}
	if err := json.Unmarshal(data, &source); err != nil {
		t.Fatal(err)
	}
	// These are ordinary Director nodes, independently retained in the installed
	// strike matrix. Playlist Taken revisions and quest nodes are separate.
	nodes := map[string]int16{"blighted-chalice": 335, "cerberus-vae-iii": 302, "devils-lair": 299,
		"dust-palace": 301, "echo-chamber": 294, "fallen-saber": 285, "nexus": 306,
		"shadow-thief": 305, "shield-brothers": 291, "summoning-pits": 304,
		"sunless-cell": 288, "undying-mind": 303, "will-of-crota": 300, "winters-run": 307}
	projections := map[string]func(game.Command, map[string]any) ([]storySensorCommand, error){
		"blighted-chalice": blightedChaliceEffects, "cerberus-vae-iii": cerberusEffects,
		"devils-lair": func(command game.Command, _ map[string]any) ([]storySensorCommand, error) {
			return devilsLairEffectCommands(command.Type + "/" + command.Objective)
		},
		"dust-palace": ordinaryDustPalacePolicy().effects, "echo-chamber": echoChamberEffects,
		"fallen-saber": fallenSaberEffects, "nexus": nexusEffects, "shadow-thief": shadowThiefEffects,
		"shield-brothers": shieldBrothersEffects, "summoning-pits": summoningPitsEffects,
		"sunless-cell": sunlessCellEffects, "undying-mind": ordinaryUndyingMindPolicy().effects,
		"will-of-crota": willOfCrotaEffects, "winters-run": wintersRunEffects,
	}
	seen := make(map[string]int)
	for catalog, node := range nodes {
		t.Run(catalog, func(t *testing.T) {
			definition := activityDefinitions[installedStrikeActivities[node].Selection]
			index := definition.Global.InitialInsertion
			scene, err := destinationPackageScene(catalog, index)
			if err != nil {
				t.Fatal(err)
			}
			layout, err := destinationAdmissionLayout(scene)
			if err != nil {
				t.Fatal(err)
			}
			core := &selectedAccountCore{Catalog: catalog, Selection: installedStrikeActivities[node].Selection,
				Role: SelectedAccountPrimaryStream, Definition: definition.Global, Admission: &layout}
			if _, err := core.buildDestinationSensorSnapshot(index, true, true); err != nil {
				t.Fatal("cold constructor", err)
			}
			for _, binding := range source.Bindings {
				if binding.Catalog != catalog {
					continue
				}
				seen[catalog]++
				registry, err := strconv.ParseUint(binding.Registry, 16, 32)
				if err != nil || binding.Family != 5 || binding.AuthoritySchema != "808029a1" ||
					binding.SequenceResource == "ffffffff" || len(binding.Events) == 0 {
					t.Fatal("invalid independent sequence/media join", binding)
				}
				commands, err := projections[catalog](game.Command{Type: "encounter.activate", Objective: "presentation/" + binding.Cue}, nil)
				if err != nil || len(commands) != 1 {
					t.Fatal("missing owned cue", binding.Cue, err)
				}
				command := commands[0]
				key, err := command.sensorKey(catalog)
				want := StorySensorKey{uint32(registry), 5, binding.Index}
				if err != nil || key != want || command.Name != binding.Name || command.Role != 1 || command.Restart {
					t.Fatal("cue changed its independently extracted source", binding.Cue, key, err)
				}
				initial, present := core.MissionAuthority[key].(SequenceSensorState)
				if !present || initial.Marker != SequenceStoppedMarker || initial.StartTick != -1 {
					t.Fatalf("fresh %s cue lacks a stopped constructor: %+v", binding.Cue, initial)
				}
				start := command.State.(SequenceSensorState)
				if start.Marker != 0 || start.Source != nullSensorReference() || len(start.Arguments) != 0 {
					t.Fatal("unexpected sequence invocation policy", binding.Cue, start)
				}
			}
			if seen[catalog] != len(ordinaryStrikePresentation[catalog]) {
				t.Fatalf("source closure has %d cues; production has %d", seen[catalog], len(ordinaryStrikePresentation[catalog]))
			}
		})
	}
	if len(seen) != 14 || len(source.Bindings) != 53 {
		t.Fatal("ordinary strike source cohort changed", len(seen), len(source.Bindings))
	}
	for _, variant := range []string{"dust-palace-taken", "cerberus-vae-iii-taken", "undying-mind-taken", "winters-run-taken"} {
		if commands, handled, err := ordinaryStrikePresentationCommands(variant, "encounter.activate/presentation/arrival"); !handled || err == nil || len(commands) != 0 {
			t.Fatal("ordinary controller leaked into another authored scenario", variant)
		}
	}
	if _, handled, err := ordinaryStrikePresentationCommands("nexus", "encounter.activate/nexus_boss"); handled || err != nil {
		t.Fatal("presentation intercepted ordinary encounter policy", fmt.Sprint(handled, err))
	}
}
