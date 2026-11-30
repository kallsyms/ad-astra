package bap

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/game"
)

type guardianQuotaCapture struct {
	frame   int
	request SelectedAccountRequest
}

// Preserve each complete original input containing the watched squad. A scalar
// NativeFields-only inventory misses the nested quota vector in SchemaFields10.
func guardianQuotaOriginalInputs(t *testing.T, key StorySensorKey, from, through int) []guardianQuotaCapture {
	t.Helper()
	path, err := resolveRepoRelativePath(guardianSource)
	if err != nil {
		t.Fatal(err)
	}
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 4096), 4<<20)
	var inputs []guardianQuotaCapture
	for scanner.Scan() {
		frame, err := parseFixtureFrame(scanner.Bytes())
		if err != nil {
			t.Fatal(err)
		}
		if frame.ConnIndex != 1 || frame.ID != int(MsgSelectedAccountReq) || frame.FrameOrder < from || frame.FrameOrder > through {
			continue
		}
		request, err := ParseSelectedAccountRequest(frame.Payload)
		if err != nil {
			t.Fatal(err)
		}
		if request.Kind != SAKind06 {
			continue
		}
		update, err := DecodeStorySense(request.Body)
		if err != nil {
			t.Fatal(err)
		}
		for _, record := range update.Records {
			if record.Sensor == key {
				inputs = append(inputs, guardianQuotaCapture{frame.FrameOrder, request})
				break
			}
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
	if len(inputs) < 2 {
		t.Fatal("missing original seed/terminal", key, len(inputs))
	}
	return inputs
}

func guardianQuotaOriginalAuthority(t *testing.T, frameOrder int, key StorySensorKey) initialSensorRecord {
	t.Helper()
	path, err := resolveRepoRelativePath(guardianSource)
	if err != nil {
		t.Fatal(err)
	}
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 4096), 4<<20)
	for scanner.Scan() {
		frame, err := parseFixtureFrame(scanner.Bytes())
		if err != nil {
			t.Fatal(err)
		}
		if frame.ConnIndex != 1 || frame.ID != int(MsgSelectedAccountResp) || frame.FrameOrder != frameOrder {
			continue
		}
		response, err := ParseSelectedAccountResponse(frame.Payload)
		if err != nil || response.RowKind != SASensorAuthUpdate {
			continue
		}
		stream, err := parseSensorInitializationRecords(response.Body)
		if err != nil {
			t.Fatal(err)
		}
		for _, record := range stream.Records {
			if record.Key == key {
				return record.initialSensorRecord
			}
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
	t.Fatal("independent original authority missing", frameOrder, key)
	return initialSensorRecord{}
}

func guardianQuotaTrial(t *testing.T, scene int32) *retailPresentationTrial {
	t.Helper()
	trial := newRetailPresentationTrial(t, retailPresentationOptions{Kind: "guardian-intro", Selection: guardianActivity, Scenes: map[int]int32{1: scene}})
	session := trial.sessions[1]
	session.restorationSent = map[string]bool{"guardian-gameplay-current": true, "guardian-wall-current": scene == 24}
	player := startupPlayerSensorRequest(t, SelectedAccountRequest{ServiceToken: session.serviceToken}, session.selectedCore.primaryPlayerSensorKey(), scene>>3, 10000, true, true)
	if err := session.handleGuardianSelectedAccount(trial.ctx, Plaintext{}, player, 0); err != nil {
		t.Fatal(err)
	}
	request := NewSelectedAccountRequest(session.serviceToken, SAKind06, nil, 0)
	if scene == 24 {
		for _, effect := range []string{"corridor-entry", "corridor-first-enemies"} {
			if err := session.sendGuardianEffect(trial.ctx, request, effect); err != nil {
				t.Fatal(err)
			}
		}
	}
	return trial
}

func guardianQuotaFeed(t *testing.T, trial *retailPresentationTrial, request SelectedAccountRequest) error {
	t.Helper()
	request.ServiceToken = trial.sessions[1].serviceToken
	return trial.sessions[1].handleGuardianSelectedAccount(trial.ctx, Plaintext{}, request, 0)
}

func guardianQuotaDemand(t *testing.T, trial *retailPresentationTrial, key StorySensorKey) guardianSniperPublication {
	t.Helper()
	before := len(trial.PopulationObservations())
	trial.Refresh(t, 1)
	var states []guardianSniperPublication
	for _, observation := range trial.PopulationObservations()[before:] {
		if observation.Key == key {
			states = append(states, guardianSniperRecord(t, observation.Record))
		}
	}
	if len(states) != 1 {
		t.Fatal("nonvacuous actual writer omitted quota authority", key, states)
	}
	return states[0]
}

func TestGuardianQuotaOriginalInputsEarnMissingContent(t *testing.T) {
	t.Parallel()
	for _, item := range []struct {
		name           string
		scene          int32
		key            StorySensorKey
		from, terminal int
	}{
		{"first-vandal", 24, StorySensorKey{0xfc0e45a3, 1, 21}, 1304, 1623},
		{"dock-initial", 104, StorySensorKey{0x062dd95d, 1, 5}, 2910, 2962},
	} {
		t.Run(item.name, func(t *testing.T) {
			trial := guardianQuotaTrial(t, item.scene)
			inputs := guardianQuotaOriginalInputs(t, item.key, item.from, item.terminal)
			for _, input := range inputs {
				if input.frame == item.terminal {
					continue
				}
				if err := guardianQuotaFeed(t, trial, input.request); err != nil {
					t.Fatal(input.frame, err)
				}
			}
			if item.scene == 24 {
				mark := trial.Mark()
				trial.Refresh(t, 1)
				guardianVolumePublication(t, trial, mark, 21, false)
			} else if state := guardianQuotaDemand(t, trial, StorySensorKey{0x062dd95d, 1, 7}); len(state.Counts) != 0 {
				t.Fatal("partial initial quota prematurely requested gating", state)
			}
			mark := trial.Mark()
			for _, input := range inputs {
				if input.frame == item.terminal {
					if err := guardianQuotaFeed(t, trial, input.request); err != nil {
						t.Fatal(input.frame, err)
					}
				}
			}
			if item.scene == 24 {
				voice := guardianVolumePublication(t, trial, mark, 21, true)
				for _, output := range trial.Observations()[mark:] {
					if output.Key == (StorySensorKey{0x3c2f5ed5, 5, 21}) && int64(output.State.StartTick)+1 != int64(output.Header) {
						t.Fatal("voice activation age differs from the captured publication-relative convention", output)
					}
				}
				expected, err := decodeRetailPresentationSequence(guardianQuotaOriginalAuthority(t, 1631, StorySensorKey{0x3c2f5ed5, 5, 21}))
				if err != nil {
					t.Fatal(err)
				}
				if voice.Marker != expected.Marker || voice.Source != expected.Source || !reflect.DeepEqual(voice.Arguments, expected.Arguments) {
					t.Fatal("original voice identity differs", voice, expected)
				}
				var prior, music *retailPresentationObservation
				for _, observation := range trial.Observations() {
					if observation.Key == (StorySensorKey{0x3c2f5ed5, 5, 0}) {
						copy := observation
						if len(copy.State.Arguments) == 1 && copy.State.Arguments[0] == 15 {
							prior = &copy
						}
						if len(copy.State.Arguments) == 1 && copy.State.Arguments[0] == 31 {
							music = &copy
						}
					}
				}
				if prior == nil || music == nil || prior.State.StartTick != music.State.StartTick {
					t.Fatal("music choice change restarted/lost earned age", prior, music)
				}
				original, err := decodeRetailPresentationSequence(guardianQuotaOriginalAuthority(t, 1627, StorySensorKey{0x3c2f5ed5, 5, 0}))
				if err != nil {
					t.Fatal(err)
				}
				if !reflect.DeepEqual(music.State.Arguments, original.Arguments) {
					t.Fatal("original music choice differs", music.State, original)
				}
				if resumed := guardianVolumeReplacementState(t, trial, 21); !equalRetailPresentationState(resumed, voice, true) {
					t.Fatal("replacement replayed or omitted finite voice", voice, resumed)
				}
				t.Logf("GUARDIAN_QUOTA_WRITER voice21=%+v music31=%+v", voice, music.State)
			} else {
				key := StorySensorKey{0x062dd95d, 1, 7}
				actual := guardianQuotaDemand(t, trial, key)
				expected := guardianSniperRecord(t, guardianQuotaOriginalAuthority(t, 2966, key))
				if !reflect.DeepEqual(actual.Counts, expected.Counts) || actual.Routing != expected.Routing || actual.Attachment != expected.Attachment || actual.Generation == 0 {
					t.Fatal("original gating demand/routing differs", actual, expected)
				}
				before := actual
				for _, input := range inputs {
					if err := guardianQuotaFeed(t, trial, input.request); err != nil {
						t.Fatal(err)
					}
				}
				if actual = guardianQuotaDemand(t, trial, key); !reflect.DeepEqual(actual, before) {
					t.Fatal("duplicate reallocated gating", before, actual)
				}
				if _, err := trial.sessions[1].selectedCore.buildDestinationSensorSnapshot(104, true, true); err != nil {
					t.Fatal(err)
				}
				if retained := guardianQuotaDemand(t, trial, key); !reflect.DeepEqual(retained, before) {
					t.Fatal("retained constructor regenerated gating cohort", before, retained)
				}
				t.Logf("GUARDIAN_QUOTA_WRITER gating7=%+v", actual)
			}
			state := trial.activity.game.Snapshot().State
			if state["stats"] != nil || state["phase"] != "loading" {
				t.Fatal("quota invented personal statistics or completed gameplay", state)
			}
			var emissions []map[string]any
			for _, output := range trial.Observations() {
				emissions = append(emissions, map[string]any{
					"controller_key": fmt.Sprintf("%08x:%d:%d", output.Key.Key, output.Key.Variant, output.Key.Index),
					"marker":         output.State.Marker, "arguments": output.State.Arguments,
					"start_tick": output.State.StartTick, "header_sequence": output.Header,
					"source": output.State.Source, "refresh": output.Refresh,
				})
			}
			encoded, err := json.Marshal(map[string]any{"runtime_kind": "original_input_replay",
				"case": item.name, "presentation_emissions": emissions,
				"population_emissions": trial.PopulationObservations(), "final_state": state})
			if err != nil {
				t.Fatal(err)
			}
			t.Logf("GUARDIAN_QUOTA_RUNTIME %s", encoded)
		})
	}
}

func TestGuardianQuotaRequiresOwnedPublishedSourceScene(t *testing.T) {
	t.Parallel()
	for _, scene := range []int32{24, 104} {
		t.Run(fmt.Sprint(scene), func(t *testing.T) {
			trial := guardianQuotaTrial(t, scene)
			session, core := trial.sessions[1], trial.sessions[1].selectedCore
			key, counts, effect := StorySensorKey{0xfc0e45a3, 1, 21}, []int32{1}, "corridor-quota-finished"
			if scene == 104 {
				key, counts, effect = StorySensorKey{0x062dd95d, 1, 5}, []int32{1, 1}, "dock-initial-quota-finished"
			}
			demand := core.MissionAuthority[key].(SquadSensorState)
			generation := *demand.Generation
			serial := uint32(10)
			quiet := func(label string) {
				t.Helper()
				if session.restorationSent["guardian-effect/"+effect] {
					t.Fatal(label, "earned content from unavailable source")
				}
				mark := trial.Mark()
				trial.Refresh(t, 1)
				if scene == 24 {
					guardianVolumePublication(t, trial, mark, 21, false)
				} else if actual := guardianQuotaDemand(t, trial, StorySensorKey{0x062dd95d, 1, 7}); len(actual.Counts) != 0 {
					t.Fatal(label, actual)
				}
			}
			attempt := func() {
				t.Helper()
				serial++
				if err := guardianQuotaFeed(t, trial, guardianQuotaRequest(t, trial, key, &generation, serial, counts)); err != nil {
					t.Fatal(err)
				}
			}
			core.ClientSceneInitialized = false
			attempt()
			core.ClientSceneInitialized = true
			quiet("uninitialized source")
			owned := session.selectedCoreOwned
			session.selectedCoreOwned = false
			attempt()
			session.selectedCoreOwned = owned
			quiet("unowned source")
			wire := session.restorationWire()
			current := wire.current
			wire.current = &bubbleReference{Index: 96, Ordinal: 96, Kind: 1}
			serial++
			if err := guardianQuotaFeed(t, trial, guardianQuotaRequest(t, trial, key, &generation, serial, counts)); err == nil || err.Error() != "destination observation outside current authored resource scope" {
				t.Fatal("foreign scene did not retain native admission rejection", err)
			}
			wire.current = current
			quiet("foreign source scene")
			player := core.Senses[core.primaryPlayerSensorKey()]
			core.Senses[core.primaryPlayerSensorKey()] = StorySenseRecord{}
			attempt()
			core.Senses[core.primaryPlayerSensorKey()] = player
			quiet("unadmitted player")
			attempt()
			if !session.restorationSent["guardian-effect/"+effect] {
				t.Fatal("fresh owned source did not earn content")
			}
		})
	}
}

// Native-shaped adversarial records keep the immutable original inputs intact.
func guardianQuotaRequest(t *testing.T, trial *retailPresentationTrial, key StorySensorKey, generation *uint32, sequence uint32, consumed []int32) SelectedAccountRequest {
	t.Helper()
	session := trial.sessions[1]
	schemas, err := loadSensedSchemas()
	if err != nil {
		t.Fatal(err)
	}
	var writer SchemaBitWriter
	writer.WriteUint(uint64(session.restorationWire().sensorEpoch)<<1, 10)
	writer.WriteBit(true)
	writer.WriteUint(uint64(key.Key), 32)
	writer.WriteUint(2, 7)
	writer.WriteUint(uint64(key.Index+32768), 16)
	writer.WriteBit(true)
	fields := bapwire.SchemaFields{3: {Scalar: 0}, 6: {}, 7: {Scalar: 1}, 8: {Scalar: 1}, 9: {Scalar: 1}}
	if generation != nil {
		fields[0] = bapwire.SchemaValue{Scalar: uint64(*generation)}
	}
	if consumed != nil {
		entries := map[int]bapwire.SchemaFields{}
		for i, value := range consumed {
			entries[i] = bapwire.SchemaFields{0: {Scalar: uint64(uint32(value) ^ 0x80000000)}}
		}
		fields[10] = bapwire.SchemaValue{Fields: bapwire.SchemaFields{0: {Scalar: uint64(len(consumed))}, 1: {Array: &bapwire.SchemaArray{Count: len(consumed), Entries: entries}}}}
	}
	if err := (bapwire.SchemaRecord{Schema: bapwire.SchemaID(schemas[1]), Fields: fields}).WriteTo(&writer); err != nil {
		t.Fatal(err)
	}
	writer.WriteUint(uint64(sequence), 32)
	writer.WriteBit(false)
	return NewSelectedAccountRequest(session.serviceToken, SAKind06, writer.Bytes(), 0)
}

func TestGuardianQuotaGuardsAndFailedWriter(t *testing.T) {
	t.Parallel()
	for _, scene := range []int32{24, 104} {
		t.Run(fmt.Sprint(scene), func(t *testing.T) {
			trial := guardianQuotaTrial(t, scene)
			key, quota := StorySensorKey{0xfc0e45a3, 1, 21}, []int32{1}
			effect := "corridor-quota-finished"
			if scene == 104 {
				key, quota = StorySensorKey{0x062dd95d, 1, 5}, []int32{1, 1}
				effect = "dock-initial-quota-finished"
			}
			session := trial.sessions[1]
			demand := session.selectedCore.MissionAuthority[key].(SquadSensorState)
			if demand.Generation == nil {
				t.Fatal("fixture has no real published allocation")
			}
			generation := *demand.Generation
			feed := func(g *uint32, seq uint32, counts []int32) {
				t.Helper()
				if err := guardianQuotaFeed(t, trial, guardianQuotaRequest(t, trial, key, g, seq, counts)); err != nil {
					t.Fatal(err)
				}
			}
			quiet := func(label string) {
				t.Helper()
				if session.restorationSent["guardian-effect/"+effect] {
					t.Fatal(label, "earned content")
				}
				if scene == 24 {
					mark := trial.Mark()
					trial.Refresh(t, 1)
					guardianVolumePublication(t, trial, mark, 21, false)
				} else if state := guardianQuotaDemand(t, trial, StorySensorKey{0x062dd95d, 1, 7}); len(state.Counts) != 0 {
					t.Fatal(label, state)
				}
			}
			feed(nil, 90, quota)
			quiet("unseeded sparse quota")
			wrong := generation + 1
			feed(&wrong, 91, quota)
			quiet("foreign generation")
			partial := make([]int32, len(quota))
			if len(partial) > 1 {
				partial[0] = 1
			}
			feed(&generation, 1, partial)
			quiet("partial quota")
			feed(nil, 2, nil)
			quiet("alert/reference-only zero")
			feed(nil, 2, quota)
			quiet("duplicate sequence")
			if scene == 104 {
				other := StorySensorKey{0x062dd95d, 1, 6}
				otherDemand := session.selectedCore.MissionAuthority[other].(SquadSensorState)
				if err := guardianQuotaFeed(t, trial, guardianQuotaRequest(t, trial, other, otherDemand.Generation, 1, []int32{1})); err != nil {
					t.Fatal(err)
				}
				quiet("independent initial_b exhaustion")
			}
			trial.Dispatch(t, game.Event{ID: "quota/death", Type: "combat.report", Data: map[string]any{"kind": "death"}})
			feed(nil, 3, quota)
			quiet("death cleanup quota")
			trial.Dispatch(t, game.Event{ID: "quota/respawn", Type: "player.respawned"})
			trial.connections[1].fail.Store(true)
			request := guardianQuotaRequest(t, trial, key, nil, 4, quota)
			if err := guardianQuotaFeed(t, trial, request); err == nil {
				t.Fatal("failed writer unexpectedly succeeded")
			}
			if session.restorationSent["guardian-effect/"+effect] {
				t.Fatal("failed writer acknowledged effect")
			}
			trial.connections[1].fail.Store(false)
			if err := guardianQuotaFeed(t, trial, request); err != nil {
				t.Fatal("frozen retry", err)
			}
			if !session.restorationSent["guardian-effect/"+effect] {
				t.Fatal("retry omitted earned content")
			}
			if scene == 24 {
				mark := trial.Mark()
				trial.Refresh(t, 1)
				guardianVolumePublication(t, trial, mark, 21, true)
			} else if state := guardianQuotaDemand(t, trial, StorySensorKey{0x062dd95d, 1, 7}); !reflect.DeepEqual(state.Counts, []int16{1, 1, 1}) {
				t.Fatal(state)
			}
			encoded, err := json.Marshal(trial.activity.game.Snapshot().State)
			if err != nil {
				t.Fatal(err)
			}
			t.Logf("GUARDIAN_QUOTA_RETRY %s", encoded)
		})
	}
}
