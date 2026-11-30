package bap

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func aKellRisingRecordedWalkerRequest(t *testing.T, primary *Session) SelectedAccountRequest {
	t.Helper()
	raw, err := os.ReadFile("testdata/a-kell-rising-walker-terminal.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Rows []struct {
			Kind SelectedAccountKind
			Hex  string `json:"inner_hex"`
			SHA  string `json:"inner_sha256"`
		}
	}
	if err := json.Unmarshal(raw, &fixture); err != nil || len(fixture.Rows) != 1 {
		t.Fatal("actual complete Walker fixture", err)
	}
	row := fixture.Rows[0]
	body, err := hex.DecodeString(row.Hex)
	if err != nil || len(body) != 207 || fmt.Sprintf("%x", sha256.Sum256(body)) != row.SHA ||
		row.SHA != "6d6b0177e167b5a1fd0c403d485c810dc523406fae8f31029b3b438fd3f697d4" || row.Kind != SAIncident {
		t.Fatal("actual native body or framing changed", err)
	}
	if primary == nil {
		return SelectedAccountRequest{Kind: row.Kind, Body: body}
	}
	// Rebase only the two captured selected-player keys to the fixture lease.
	// Publication numbers, serial, source actor identity and tail remain exact.
	body = aKellRisingReplaceCapturedBits(t, body, fmt.Sprintf("%064b", uint64(0x2000000011f35ec8)),
		fmt.Sprintf("%064b", primary.selectedCore.Join.Identity.CharacterKey), 2)
	return NewSelectedAccountRequest(primary.serviceToken, row.Kind, body, 0)
}

func aKellRisingReplaceCapturedBits(t *testing.T, body []byte, before, after string, count int) []byte {
	t.Helper()
	bits := ""
	for _, value := range body {
		bits += fmt.Sprintf("%08b", value)
	}
	if len(before) != len(after) || strings.Count(bits, before) != count {
		t.Fatal("fixture mutation is not the declared exact field", count)
	}
	bits = strings.ReplaceAll(bits, before, after)
	result := make([]byte, len(body))
	for i := range result {
		value, err := strconv.ParseUint(bits[8*i:8*i+8], 2, 8)
		if err != nil {
			t.Fatal(err)
		}
		result[i] = byte(value)
	}
	return result
}

func TestAKellRisingWalkerActualClassRemainsMissionSpecific(t *testing.T) {
	request := aKellRisingRecordedWalkerRequest(t, nil)
	incident, err := DecodeStoryIncident(request.Body)
	if err != nil {
		t.Fatal(err)
	}
	report, err := DecodeCombatIncident(incident)
	if err != nil || !aKellRisingWalkerDestructionReport(incident, report) || authoredStrikeFixedActorDestructionReport(incident, report) {
		t.Fatal("actual211 class or unchanged shared predicate", err, report)
	}
	if kind, _, _ := classifyMissionCombat(incident); kind == "kill" {
		t.Fatal("vehicle destruction acquired an ordinary personal kill alias")
	}
	for _, scenario := range []string{"different class", "missing class", "extra class", "zero serial", "wrong attacker", "player victim", "wrong combatant", "wrong member", "ambiguous tail", "different tail"} {
		t.Run(scenario, func(t *testing.T) {
			in, victim := incident, report
			in.Events = append([]uint16(nil), incident.Events...)
			switch scenario {
			case "different class":
				in.Events[2] = 950
			case "missing class":
				in.Events = in.Events[:2]
			case "extra class":
				in.Events = append(in.Events, 950)
			case "zero serial":
				victim.Context.Header.Serial = 0
			case "wrong attacker":
				victim.Attacker.CharacterKey = resourcePointer(uint64(1))
			case "player victim":
				victim.Victim.CharacterKey = resourcePointer(uint64(1))
			case "wrong combatant":
				victim.Victim.Identity.CombatantNameHash = resourcePointer(uint32(1))
			case "wrong member":
				victim.Victim.Unknown10 = resourcePointer(uint32(1))
			case "ambiguous tail":
				victim.CompatibleTails = append(victim.CompatibleTails, CombatIncidentTail{Schema: 0x80803023})
			case "different tail":
				victim.CompatibleTails = []CombatIncidentTail{{Schema: 0x80803023}}
			}
			if aKellRisingWalkerDestructionReport(in, victim) {
				t.Fatal("unqualified class accepted")
			}
		})
	}
}

func aKellRisingWalkerPrimary(t *testing.T) (*activityInstance, *Session) {
	t.Helper()
	activity, primary, join := aKellRisingPrimary(t)
	// Actual native admission255 is Current8/Ordinal8/kind0/mode0,
	// independently retained in native-admission/admission-summary.json.
	// This world ordinal is distinct from the player's F12 content ordinal1.
	var current SchemaBitWriter
	current.WriteBit(true)
	writeWorldDelta(&current, worldAuthority{
		Current:   &worldReference{bubbleReference: bubbleReference{Ordinal: 8, Index: 8, Hash: aKellRisingInitialSpawn, Kind: 0, Mode: 0}},
		Requested: &worldReference{bubbleReference: bubbleReference{Ordinal: -1, Index: -1, Hash: EmptyDefinitionHash, Kind: 0, Mode: 0}},
		State:     resourcePointer(int8(0)),
	})
	runTriggerAdmissionRequest(t, primary, NewSelectedAccountRequest(join.ServiceToken, SAClientAuthoritativeDataUpdate, current.Bytes(), 0))
	if got := primary.restorationWire().current; got == nil || got.Ordinal != 8 || got.Index != 8 || got.Kind != 0 || got.Mode != 0 || got.Hash != aKellRisingInitialSpawn {
		t.Fatal("actual native211 world tuple was not admitted", got)
	}
	core := primary.selectedCore
	runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, core.primaryPlayerSensorKey(), 1, 1, true, false))
	runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, core.primaryPlayerSensorKey(), 1, 2, true, true))
	// Earlier Pikes/Pool progress is trusted policy scaffolding. All socket,
	// current, publication, player and actor reports use the normal handlers.
	for _, name := range []string{"pikes", "pool"} {
		state := activity.game.Snapshot().State
		if err := activity.game.Dispatch(t.Context(), game.Event{ID: "earned/" + name, Type: "strike.trigger", Data: map[string]any{
			"name": name, "scene": state["scene"], "epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"],
		}}); err != nil {
			t.Fatal(err)
		}
	}
	if err := activity.drain(t.Context()); err != nil {
		t.Fatal(err)
	}
	if activity.game.Snapshot().State["phase"] != "walker" {
		t.Fatal("trusted earlier progress did not reach Walker")
	}
	return activity, primary
}

func aKellRisingWalkerHandlerInput(t *testing.T, primary *Session, request SelectedAccountRequest) {
	t.Helper()
	err := primary.handleGeneratedStory(primary.lifetime, request)
	if err != nil && err.Error() != "destination observation outside current authored resource scope" {
		t.Fatal(err)
	}
}

// The carry fixture encoder serves F4. This duplicate-control encoder retains
// the independently recovered native F2 fields and its own record framing.
func aKellRisingNativeActorBatch(t *testing.T, records ...StorySenseRecord) []byte {
	t.Helper()
	var writer SchemaBitWriter
	writer.WriteUint(0, 10)
	for _, record := range records {
		writer.WriteBit(true)
		writer.WriteUint(uint64(record.Sensor.Key), 32)
		writer.WriteUint(uint64(record.Sensor.Variant+1), 7)
		writer.WriteUint(uint64(record.Sensor.Index+32768), 16)
		writer.WriteBit(true)
		for index, field := range selectedSchemas[0x808005d9].Fields {
			value, present := record.NativeFields[index]
			if field.Presence {
				writer.WriteBit(present)
				if !present {
					continue
				}
			}
			if field.Nested != 0 || field.Dynamic {
				t.Fatal("native F2 fixture field became nested", index)
			}
			writer.WriteUint(value, field.Width)
		}
		writer.WriteUint(uint64(record.Sequence), 32)
	}
	writer.WriteBit(false)
	body := writer.Bytes()
	batch, err := DecodeStorySense(body)
	if err != nil || len(batch.Records) != len(records) {
		t.Fatal("native duplicate-control framing", err)
	}
	return body
}

func TestAKellRisingWalkerTerminalThroughActualHandler(t *testing.T) {
	for _, scenario := range []string{"actual ordered", "no live", "full default", "retirement alone", "terminal alone", "retirement first", "same sequence", "nonretired zero", "wrong subject", "wrong victim", "Ready only replay", "publication pending replay", "foreign current", "foreign role", "foreign catalog", "wrong runtime owner", "disabled authority replay", "wrong generation", "replacement", "new join", "Resume", "scene reset", "duplicate actor", "quantized bound zero", "authority replaced", "failed ordinary drain retry", "failed event dispatch retry"} {
		t.Run(scenario, func(t *testing.T) {
			activity, primary := aKellRisingWalkerPrimary(t)
			core := primary.selectedCore
			demand := core.MissionAuthority[aKellRisingWalkerKey].(ActorSensorState)
			generation := *demand.Generation
			terminal := aKellRisingRecordedWalkerRequest(t, primary)
			sense := func(sequence uint32, vitality uint64, retired bool) SelectedAccountRequest {
				return NewSelectedAccountRequest(primary.serviceToken, SAKind06,
					aKellRisingActorSense(t, aKellRisingWalkerKey, generation, sequence, vitality, retired), 0)
			}
			if scenario != "no live" {
				vitality := uint64(14)
				if scenario == "full default" {
					vitality = 15
				}
				aKellRisingWalkerHandlerInput(t, primary, sense(1, vitality, false))
			}
			if scenario == "quantized bound zero" {
				aKellRisingWalkerHandlerInput(t, primary, sense(2, 0, false))
			}
			switch scenario {
			case "retirement first":
				aKellRisingWalkerHandlerInput(t, primary, sense(2, 0, true))
			case "Ready only replay":
				core.Story.Started = false // Controlled negative, never fixture admission.
			case "publication pending replay":
				core.MissionPublishing = true
			case "foreign current":
				primary.restorationWire().current.Index = 48
			case "foreign role":
				core.Role = SelectedAccountCurrentWorldStream
			case "foreign catalog":
				core.Catalog = "worlds-grave"
			case "wrong runtime owner":
				activity.owner = "foreign-owner"
			case "disabled authority replay":
				demand.Enabled = false
				core.MissionAuthority[aKellRisingWalkerKey] = demand
			case "wrong generation":
				demand.Generation = resourcePointer(generation + 1)
				core.MissionAuthority[aKellRisingWalkerKey] = demand
			case "wrong subject":
				terminal = aKellRisingRecordedWalkerRequest(t, nil)
				terminal = NewSelectedAccountRequest(primary.serviceToken, terminal.Kind, terminal.Body, 0)
			case "wrong victim":
				terminal.Body = aKellRisingReplaceCapturedBits(t, terminal.Body, fmt.Sprintf("%032b", uint32(0xd7b4adea)), fmt.Sprintf("%032b", uint32(0xd7b4adeb)), 1)
			}
			if scenario == "failed event dispatch retry" {
				cancelled, cancel := context.WithCancel(t.Context())
				cancel()
				before := activity.game.Snapshot().Revision
				if err := activity.policy.Adapter.Input(cancelled, activity, primary, terminal); !errors.Is(err, context.Canceled) ||
					activity.game.Snapshot().Revision != before || getActivityExtension[aKellRisingWalkerTerminalProof](&core.extensions) != nil {
					t.Fatal("failed event dispatch consumed serial or retained proof", err)
				}
			}
			if scenario == "failed ordinary drain retry" {
				failure := errors.New("ordinary pending write failed")
				input := aKellRisingWalkerTerminalInput(func(context.Context, *activityInstance, *Session, SelectedAccountRequest) error { return failure })
				if err := input(t.Context(), activity, primary, terminal); !errors.Is(err, failure) || getActivityExtension[aKellRisingWalkerTerminalProof](&core.extensions) == nil {
					t.Fatal("committed terminal proof was lost on ordinary failure", err)
				}
			}
			if scenario != "retirement alone" {
				aKellRisingWalkerHandlerInput(t, primary, terminal)
			}
			if activity.game.Snapshot().State["walkerDestroyed"] == true {
				t.Fatal("terminal alone advanced Walker")
			}
			switch scenario {
			case "Ready only replay":
				core.Story.Started = true
				aKellRisingWalkerHandlerInput(t, primary, terminal)
			case "publication pending replay":
				core.MissionPublishing = false
				aKellRisingWalkerHandlerInput(t, primary, terminal)
			case "disabled authority replay":
				demand.Enabled = true
				core.MissionAuthority[aKellRisingWalkerKey] = demand
				aKellRisingWalkerHandlerInput(t, primary, terminal)
			case "authority replaced":
				demand.Generation = resourcePointer(generation + 1)
				core.MissionAuthority[aKellRisingWalkerKey] = demand
			case "replacement":
				copy := *core
				primary.selectedCore = &copy
			case "new join":
				primary.resourceJoinGeneration++
			case "Resume":
				if err := activity.policy.Adapter.Resume(t.Context(), activity, "terminal-before-Resume"); err != nil {
					t.Fatal(err)
				}
			case "scene reset":
				state := activity.game.Snapshot().State
				if err := activity.game.Dispatch(t.Context(), game.Event{ID: "controlled-observation-reset", Type: "strike.observation.restarted", Data: map[string]any{"scene": state["scene"], "epoch": state["sceneEpoch"]}}); err != nil {
					t.Fatal(err)
				}
			}
			if scenario != "terminal alone" {
				retirement := sense(2, 0, true)
				if scenario == "quantized bound zero" {
					retirement = sense(3, 0, true)
				}
				if scenario == "same sequence" {
					retirement = sense(1, 0, true)
				} else if scenario == "nonretired zero" {
					retirement = sense(2, 0, false)
				} else if scenario == "duplicate actor" {
					batch, err := DecodeStorySense(retirement.Body)
					if err != nil {
						t.Fatal(err)
					}
					retirement.Body = aKellRisingNativeActorBatch(t, batch.Records[0], batch.Records[0])
				}
				aKellRisingWalkerHandlerInput(t, primary, retirement)
			}
			want := scenario == "actual ordered" || scenario == "failed ordinary drain retry" || scenario == "failed event dispatch retry" || scenario == "quantized bound zero"
			state := activity.game.Snapshot().State
			if (state["walkerDestroyed"] == true) != want || state["completed"] == true {
				t.Fatal("wrong scoped Walker outcome", scenario, state)
			}
			stats := state["stats"].(map[string]any)
			if stats["kills"] != float64(0) || stats["precision"] != float64(0) || stats["primary"] != float64(0) {
				t.Fatal("encounter destruction acquired personal kill credit", stats)
			}
			if want {
				if state["phase"] != "deck" {
					t.Fatal("actual ordered pair did not activate Deck")
				}
				revision := activity.game.Snapshot().Revision
				aKellRisingWalkerHandlerInput(t, primary, terminal)
				aKellRisingWalkerHandlerInput(t, primary, sense(2, 0, true))
				if activity.game.Snapshot().Revision != revision {
					t.Fatal("duplicate terminal or retirement emitted another transition")
				}
			}
		})
	}
}

func TestAKellRisingWalkerRetirementWholeWriteRetry(t *testing.T) {
	activity, primary := aKellRisingWalkerPrimary(t)
	demand := primary.selectedCore.MissionAuthority[aKellRisingWalkerKey].(ActorSensorState)
	live := NewSelectedAccountRequest(primary.serviceToken, SAKind06,
		aKellRisingActorSense(t, aKellRisingWalkerKey, *demand.Generation, 1, 14, false), 0)
	aKellRisingWalkerHandlerInput(t, primary, live)
	terminal := aKellRisingRecordedWalkerRequest(t, primary)
	aKellRisingWalkerHandlerInput(t, primary, terminal)
	retired := NewSelectedAccountRequest(primary.serviceToken, SAKind06,
		aKellRisingActorSense(t, aKellRisingWalkerKey, *demand.Generation, 2, 0, true), 0)
	connection := &storyPartialWriteConn{fail: true}
	primary.conn = connection
	if err := primary.handleGeneratedStory(primary.lifetime, retired); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("actual whole-write failure was lost", err)
	}
	failed := activity.game.Snapshot()
	if failed.State["walkerDestroyed"] != true || failed.State["phase"] != "deck" || len(failed.Pending) == 0 {
		t.Fatal("earned ordered pair or its pending Deck effects were lost")
	}
	connection.fail = false
	if err := activity.drain(t.Context()); err != nil {
		t.Fatal(err)
	}
	if activity.game.Snapshot().State["walkerDestroyed"] != true || len(activity.game.Snapshot().Pending) != 0 {
		t.Fatal("ordinary retry failed to deliver the earned Deck effects")
	}
	revision := activity.game.Snapshot().Revision
	aKellRisingWalkerHandlerInput(t, primary, terminal)
	aKellRisingWalkerHandlerInput(t, primary, retired)
	if activity.game.Snapshot().Revision != revision {
		t.Fatal("retry or duplicate pair emitted a second Deck transition")
	}
}
