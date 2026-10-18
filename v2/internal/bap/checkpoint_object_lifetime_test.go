package bap

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func pair19AcknowledgedObject(t *testing.T) ([]byte, StorySenseRecord) {
	t.Helper()
	data, err := os.ReadFile("testdata/checkpoint-object-lifetime-pair19.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Source string `json:"source_centered_prefix_sha256"`
		Body   string `json:"body_hex"`
		SHA    string `json:"body_sha256"`
		Frame  int    `json:"frame_order"`
		Header uint32 `json:"unknown_header"`
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	body, err := hex.DecodeString(fixture.Body)
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(body)) != fixture.SHA || fixture.Source != "6668588eaa5a266b6ac6be26ae8f214feb7f266de300ba3807b9ae7eccf44507" || fixture.Frame != 5416 || fixture.Header != 2 {
		t.Fatal("candidate19 object provenance changed", err)
	}
	update, err := DecodeStorySense(body)
	if err != nil || len(update.Records) != 1 || update.Records[0].Sensor != (StorySensorKey{0x41d61614, 4, 46}) || update.Records[0].State != 1 || !update.Records[0].Enabled || !update.Records[0].Values[0].Bool {
		t.Fatal("actual candidate19 acknowledgement", update, err)
	}
	return body, update.Records[0]
}

// The native constructor compares the last acknowledged signed generation
// strictly below desired authority (00215b2c). The captured Ghost was already
// used before this real paired reset; publishing its old generation again
// cannot request a new object lifetime, even if the scene body has Reset set.
func TestCheckpointFixedObjectResetAdvancesAcknowledgedLifetime(t *testing.T) {
	_, acknowledged := pair19AcknowledgedObject(t)
	trials := nativeEnvelopeCheckpointPair(t)
	for _, trial := range trials {
		trial.session.mu.Lock()
		object, present := trial.session.selectedCore.MissionAuthority[acknowledged.Sensor].(ObjectInitialState)
		trial.session.mu.Unlock()
		if !present || object.Generation <= acknowledged.State {
			t.Fatalf("new owned lifetime cannot reconstruct acknowledged object: slot%d desired=%+v acknowledged=%d", trial.session.selectedCore.MissionGroupSlot, object, acknowledged.State)
		}
	}
	runPairResetEnvelopes(t, trials, pairResetEnvelopes(t))
	assertPairResetNativeBoundary(t, trials)
	assertObjectResetPublications(t, trials, acknowledged.Sensor, 2)
}

func assertObjectResetPublications(t *testing.T, trials []darknessParticipantTrial, key StorySensorKey, expected int32) {
	t.Helper()
	for _, trial := range trials {
		trial.session.mu.Lock()
		core := trial.session.selectedCore
		retained, present := core.MissionAuthority[key].(ObjectInitialState)
		trial.session.mu.Unlock()
		if !present || retained.Generation != expected {
			t.Fatal("retained reset differs from allocated lifetime", retained, expected)
		}
		trial.conn.mu.Lock()
		rows := slices.Clone(trial.conn.responses)
		trial.conn.mu.Unlock()
		count := 0
		for _, row := range rows {
			if row.RowKind != SASensorAuthUpdate || len(row.Body) < 2 || row.Body[1]&0x80 != 0 {
				continue
			}
			parsed, err := parseSensorInitializationRecords(row.Body)
			if err != nil {
				t.Fatal(err)
			}
			if parsed.Header.Epoch != 1 {
				continue
			}
			for _, record := range parsed.Records {
				if record.Key != key {
					continue
				}
				generation, present, err := checkpointObjectRecordGeneration(record.initialSensorRecord)
				if err != nil || !present || generation != expected {
					t.Fatal("constructor/Current/retry publication reused an obsolete lifetime", generation, expected, err)
				}
				count++
			}
		}
		if count < 2 {
			t.Fatal("missing first constructor and later full-scene/retry publications", count)
		}
	}
}

func objectLifetimePolicyFixture(t *testing.T, selection DirectorSelection, activity activityDefinition, scene string) (*activityInstance, *Session, *checkpointArmPreparation, []byte) {
	t.Helper()
	encounter := activity.Checkpoints.Scenes[scene]
	definition, err := checkpointDefinitionFor(activity, scene, encounter.Phases[0])
	if err != nil {
		t.Fatal(err)
	}
	core := &selectedAccountCore{Catalog: activity.Catalog, Selection: selection, Role: SelectedAccountPrimaryStream,
		Published: true, Story: &storyMissionState{Kind: activity.Kind}, MissionAuthority: map[StorySensorKey]missionSensorState{}}
	if err := definition.Reset(core, scene); err != nil {
		t.Fatal(err)
	}
	a := &activityInstance{kind: activity.Kind}
	s := &Session{selectedCore: core, selectedCoreOwned: true, restorationSocket: 1}
	body, err := activity.Checkpoints.Generate(scene)
	if err != nil {
		t.Fatal(err)
	}
	p := &checkpointArmPreparation{definition: definition, core: core, next: sceneCheckpoint{epoch: 1},
		generate: func(name string, _ byte) ([]byte, error) { return activity.Checkpoints.Generate(name) }}
	return a, s, p, body
}

// Cover the definition-specific constructor overrides as well as the shared
// allocator. In particular Lair installs its final door directly after normal
// initialization, while Crota and authored/legacy missions initialize through
// different policy closures. Their written and retained objects must agree.
func TestCheckpointObjectLifetimeRegisteredConstructorsAgreeWithReset(t *testing.T) {
	seen := map[string]bool{}
	selections := make([]DirectorSelection, 0, len(activityDefinitions))
	for selection := range activityDefinitions {
		selections = append(selections, selection)
	}
	slices.SortFunc(selections, func(a, b DirectorSelection) int { return strings.Compare(fmt.Sprint(a), fmt.Sprint(b)) })
	for _, selection := range selections {
		activity := activityDefinitions[selection]
		if activity.Checkpoints == nil {
			continue
		}
		for scene := range activity.Checkpoints.Scenes {
			identity := activity.Kind + "/" + scene
			if seen[identity] {
				continue
			}
			seen[identity] = true
			t.Run(identity, func(t *testing.T) {
				a, s, p, original := objectLifetimePolicyFixture(t, selection, activity, scene)
				core := s.selectedCore
				for key, state := range core.MissionAuthority {
					if object, ok := state.(ObjectInitialState); ok {
						object.Generation = 4
						core.MissionAuthority[key] = object
						// A future/raw record must not inflate a delivered ceiling.
						if core.Senses == nil {
							core.Senses = map[StorySensorKey]StorySenseRecord{}
						}
						core.Senses[key] = StorySenseRecord{Sensor: key, State: 99, Sequence: 100}
					}
				}
				var err error
				p.objects, err = prepareCheckpointObjectLifetime(a, s, core, original)
				if err != nil {
					t.Fatal(err)
				}
				p.bindObjectLifetime(scene)
				written, err := p.generate(scene, 1)
				if err != nil {
					t.Fatal(err)
				}
				if len(core.checkpointObjectGenerations) != 0 {
					t.Fatal("preparation changed live allocator")
				}
				if err := p.definition.Reset(core, scene); err != nil {
					t.Fatal(err)
				}
				before, err := parseSensorInitializationRecords(original)
				if err != nil {
					t.Fatal(err)
				}
				after, err := parseSensorInitializationRecords(written)
				if err != nil {
					t.Fatal(err)
				}
				for index, record := range after.Records {
					if record.Key.Variant != 4 {
						continue
					}
					generation, present, err := checkpointObjectRecordGeneration(record.initialSensorRecord)
					if err != nil {
						t.Fatal(err)
					}
					if !present {
						continue
					}
					retained, ok := core.MissionAuthority[record.Key].(ObjectInitialState)
					if !ok {
						annotation := core.SensorAuthority[record.Key]
						if annotation.Object == nil {
							t.Fatal("written object lacks retained authority", record.Key)
						}
						retained = *annotation.Object
					}
					if generation != retained.Generation || generation != p.objects.generations[record.Key] {
						t.Fatal("written and retained object generations diverged", record.Key, generation, retained.Generation)
					}
					if p.objects.generations[record.Key] > 5 {
						t.Fatal("unqualified future sense raised floor")
					}
					// Every argument/source/sensed bit is preserved. Generation is
					// the only changed scalar in this complete typed F4 record.
					var oldTail, newTail SchemaBitWriter
					copySchemaBits(&oldTail, before.Records[index].Data, 34, before.Records[index].Bits)
					copySchemaBits(&newTail, record.Data, 34, record.Bits)
					if oldTail.BitLen() != newTail.BitLen() || !bytes.Equal(oldTail.Bytes(), newTail.Bytes()) {
						t.Fatal("object reconstruction changed opaque arguments/sensed tail")
					}
				}
			})
		}
	}
}

func TestCheckpointObjectLifetimeDisabledAndLaterEnable(t *testing.T) {
	key := StorySensorKey{0x85639451, 4, 48}
	for _, constructor := range []string{"disabled", "authority-absent"} {
		t.Run(constructor, func(t *testing.T) {
			initial := ObjectInitialState{Generation: 0, Enabled: false}
			record, err := initial.record(true)
			if err != nil {
				t.Fatal(err)
			}
			if constructor == "authority-absent" {
				auth, sense := "808007d9", "80800387"
				record.Data, record.Bits, err = encodeSensorInitial(SensorInitialDefinition{AuthSchema: &auth, SenseSchema: &sense}, SensorInitialState{})
				if err != nil {
					t.Fatal(err)
				}
			}
			body, err := marshalOrderedSensorRecords([]orderedInitialSensorRecord{{Key: key, initialSensorRecord: record}}, true)
			if err != nil {
				t.Fatal(err)
			}
			core := &selectedAccountCore{Published: true, MissionAuthority: map[StorySensorKey]missionSensorState{key: ObjectInitialState{Generation: 7, Enabled: false}}}
			a, s := &activityInstance{}, &Session{selectedCore: core, selectedCoreOwned: true}
			lifetime, err := prepareCheckpointObjectLifetime(a, s, core, body)
			if err != nil {
				t.Fatal(err)
			}
			p := checkpointArmPreparation{core: core, next: sceneCheckpoint{epoch: 1}, objects: lifetime, generate: func(string, byte) ([]byte, error) { return body, nil }, definition: checkpointDefinition{Reset: func(c *selectedAccountCore, _ string) error {
				delete(c.MissionAuthority, key)
				if constructor == "authority-absent" {
					return nil
				}
				_, _, err := c.applyMissionSensorCommand(key, initial, false, 0)
				return err
			}}}
			p.bindObjectLifetime("scene")
			before := core.MissionAuthority[key]
			if _, err := p.generate("scene", 1); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(before, core.MissionAuthority[key]) || core.checkpointObjectGenerations != nil {
				t.Fatal("planning mutated old lifetime")
			}
			foreign := *core
			if err := p.definition.Reset(&foreign, "scene"); err == nil {
				t.Fatal("frozen allocation seeded a replacement core")
			}
			if err := p.definition.Reset(core, "other"); err == nil {
				t.Fatal("frozen allocation seeded another scene")
			}
			if _, err := p.generate("scene", 2); err == nil {
				t.Fatal("frozen allocation reused in another epoch")
			}
			if err := p.definition.Reset(core, "scene"); err != nil {
				t.Fatal(err)
			}
			want := int32(8)
			if constructor == "disabled" {
				if core.MissionAuthority[key].(ObjectInitialState).Generation != 8 {
					t.Fatal("disabled constructor failed to retire old lifetime")
				}
				want = 9 // Ordinary disabled -> enabled creates its next lifetime.
			}
			prepared := core.prepareMissionCommands()
			prepared.core.checkpointObjectGenerations[key] = 123
			if core.checkpointObjectGenerations[key] != 8 {
				t.Fatal("detached allocator aliases live floor")
			}
			for iteration := 0; iteration < 2; iteration++ {
				_, application, err := core.applyMissionSensorCommand(key, ObjectInitialState{Enabled: true}, false, 0)
				if err != nil || application.Retained.(ObjectInitialState).Generation != want {
					t.Fatal("later enable/refresh changed frozen lifetime", application, err)
				}
			}
		})
	}
}

func TestCheckpointObjectLifetimeRejectsSignedExhaustionWithoutMutation(t *testing.T) {
	activity := activityDefinitions[darkWithinActivity]
	for _, generation := range []int32{-1, math.MaxInt32} {
		t.Run(fmt.Sprint(generation), func(t *testing.T) {
			a, s, _, body := objectLifetimePolicyFixture(t, darkWithinActivity, activity, "lunar")
			key := StorySensorKey{0x41d61614, 4, 46}
			old := s.selectedCore.MissionAuthority[key].(ObjectInitialState)
			old.Generation = generation
			s.selectedCore.MissionAuthority[key] = old
			if _, err := prepareCheckpointObjectLifetime(a, s, s.selectedCore, body); err == nil {
				t.Fatal("signed invalid/exhausted object generation accepted")
			}
			if !reflect.DeepEqual(s.selectedCore.MissionAuthority[key], old) || s.selectedCore.checkpointObjectGenerations != nil {
				t.Fatal("rejected allocation cleared prior authority or changed allocator")
			}
		})
	}
}

// Earn the already-used console through the ordinary outer input path. The
// C06 is the exact candidate19 body; C12 contains captured content/serials with
// only the two authenticated test-participant identities rebound.
func acknowledgedObjectCheckpointPair(t *testing.T) []darknessParticipantTrial {
	t.Helper()
	trials := liveAsymmetricCheckpointPair(t, 0xf6b24ff4)
	host, guest := trials[0], trials[1]
	owner := host.session.selectedCore.Join.Identity.CharacterKey
	arrival := triggerIncidentBody(t, owner, StorySensorKey{0xff4a0c1a, 29, 13})
	if err := host.session.handleGeneratedStory(t.Context(), NewSelectedAccountRequest(host.session.currentServiceToken(), SAIncident, arrival, 2)); err != nil {
		t.Fatal(err)
	}
	fixture := darkWithinPairedGhostBodies(t)
	shortBody, _ := hex.DecodeString(fixture.Rows[0].Body)
	shortIncident, err := DecodeStoryIncident(shortBody)
	if err != nil {
		t.Fatal(err)
	}
	short, err := DecodeGhostInteractionReport(shortIncident)
	if err != nil {
		t.Fatal(err)
	}
	interactionBody, _ := hex.DecodeString(fixture.Rows[1].Body)
	incident, err := DecodeStoryIncident(interactionBody)
	if err != nil {
		t.Fatal(err)
	}
	interaction, err := DecodeInteractionIncident(incident)
	if err != nil {
		t.Fatal(err)
	}
	interaction.Header.Subject.Key, interaction.Player.CharacterKey = owner, guest.session.selectedCore.Join.Identity.CharacterKey
	for _, body := range [][]byte{ghostShortReportBody(t, short.Header.Serial, owner), darkWithinGhostInteractionBody(t, interaction)} {
		if err := host.session.handleGeneratedStory(t.Context(), NewSelectedAccountRequest(host.session.currentServiceToken(), SAIncident, body, 2)); err != nil {
			t.Fatal(err)
		}
	}
	body, record := pair19AcknowledgedObject(t)
	if err := host.session.handleGeneratedStory(t.Context(), NewSelectedAccountRequest(host.session.currentServiceToken(), SAKind06, body, 2)); err != nil {
		t.Fatal(err)
	}
	if state := host.activity.game.Snapshot().State; state["phase"] != "enter_hive" {
		t.Fatal("actual acknowledged console did not earn the door", state)
	}
	if observed := host.session.selectedCore.Senses[record.Sensor]; observed.State != 1 || observed.Sequence != record.Sequence {
		t.Fatal("captured F4 was not committed", observed)
	}
	return trials
}

func TestCheckpointObjectLifetimeCohortMaximumAndFrozenWrite(t *testing.T) {
	for _, continuation := range []string{"retry", "cancel", "replacement"} {
		t.Run(continuation, func(t *testing.T) {
			trials := acknowledgedObjectCheckpointPair(t)
			key := StorySensorKey{0x41d61614, 4, 46}
			// Distinct already-delivered histories are an explicit fixture here;
			// only the maximum scalar may cross views, never their typed state.
			for slot, trial := range trials {
				trial.session.mu.Lock()
				object := trial.session.selectedCore.MissionAuthority[key].(ObjectInitialState)
				object.Generation = []int32{4, 7}[slot]
				trial.session.selectedCore.MissionAuthority[key] = object
				trial.session.mu.Unlock()
			}
			driveCapturedPairDeaths(t, trials)
			for _, trial := range trials {
				localTargetStopCountdown(t, trial)
			}
			host := trials[0]
			writer := host.conn
			writer.mu.Lock()
			writer.failObjectEpoch = resourcePointer(byte(1))
			writer.mu.Unlock()
			host.activity.mu.Lock()
			c := &host.activity.checkpoint
			err := c.beginNow(t.Context(), host.activity, host.session)
			if err == nil || c.pending == nil || !c.pending.resetScene || c.pending.batch.receipt.written.Load() {
				host.activity.mu.Unlock()
				t.Fatal("actual new-object constructor write did not fail", err)
			}
			pending, oldCore := c.pending, host.session.selectedCore
			frozen := make([][]byte, len(pending.rows))
			for i, row := range pending.rows {
				frozen[i] = bytes.Clone(row.Body)
			}
			if oldCore.checkpointObjectGenerations != nil || oldCore.MissionAuthority[key].(ObjectInitialState).Generation != 4 {
				host.activity.mu.Unlock()
				t.Fatal("partial write committed new object allocation")
			}
			if continuation != "retry" {
				if continuation == "replacement" {
					host.session.mu.Lock()
					replacement := *oldCore
					host.session.selectedCore = &replacement
					host.session.resourceJoinGeneration++
					host.session.mu.Unlock()
				}
				c.cancel()
				writer.mu.Lock()
				writer.failObjectEpoch = nil
				writer.mu.Unlock()
				if err := host.session.sendFrozenStoryBatch(t.Context(), pending.batch); err == nil || pending.batch.receipt.written.Load() {
					host.activity.mu.Unlock()
					t.Fatal("retired reset committed to canceled/replacement admission")
				}
				if oldCore.checkpointObjectGenerations != nil || host.session.selectedCore.checkpointObjectGenerations != nil {
					host.activity.mu.Unlock()
					t.Fatal("retired reset transferred allocation")
				}
				host.activity.mu.Unlock()
				return
			}
			writer.mu.Lock()
			writer.failObjectEpoch = nil
			writer.mu.Unlock()
			if err := c.flush(t.Context(), host.activity, host.session); err != nil {
				host.activity.mu.Unlock()
				t.Fatal(err)
			}
			for i, row := range pending.rows {
				if !bytes.Equal(frozen[i], row.Body) {
					host.activity.mu.Unlock()
					t.Fatal("write retry recalculated object allocation")
				}
			}
			host.activity.mu.Unlock()
			guest := trials[1]
			guest.activity.mu.Lock()
			err = guest.activity.checkpoint.beginNow(t.Context(), guest.activity, guest.session)
			guest.activity.mu.Unlock()
			if err != nil {
				t.Fatal(err)
			}
			runPairResetEnvelopes(t, trials, pairResetEnvelopes(t))
			assertPairResetNativeBoundary(t, trials)
			assertObjectResetPublications(t, trials, key, 8)
		})
	}
}

func TestCheckpointObjectLifetimeExhaustionPreflightsEntireCohort(t *testing.T) {
	trials := acknowledgedObjectCheckpointPair(t)
	key := StorySensorKey{0x41d61614, 4, 46}
	guest := trials[1]
	guest.session.mu.Lock()
	object := guest.session.selectedCore.MissionAuthority[key].(ObjectInitialState)
	object.Generation = math.MaxInt32
	guest.session.selectedCore.MissionAuthority[key] = object
	guest.session.mu.Unlock()
	if err := capturedPairDeathError(t, trials, -1); err == nil || !strings.Contains(err.Error(), "generation exhausted") {
		t.Fatal("cohort signed exhaustion did not fail preflight", err)
	}
	for _, trial := range trials {
		if trial.activity.checkpoint.state != nil || trial.wipe(t).Timer.Running || trial.session.selectedCore.checkpointObjectGenerations != nil {
			t.Fatal("later recipient exhaustion left a partial reset/countdown")
		}
	}
}

func TestCheckpointObjectLifetimeUsesDeliveredAuthorityBeforePreparedEffects(t *testing.T) {
	for _, written := range []bool{false, true} {
		t.Run(fmt.Sprint(written), func(t *testing.T) {
			a, s, _, body := objectLifetimePolicyFixture(t, darkWithinActivity, activityDefinitions[darkWithinActivity], "lunar")
			core := s.selectedCore
			key := StorySensorKey{0x41d61614, 4, 46}
			old := core.MissionAuthority[key].(ObjectInitialState)
			prepared := old
			prepared.Generation = 9
			core.MissionAuthority[key] = prepared
			core.Senses = map[StorySensorKey]StorySenseRecord{key: {Sensor: key, Sequence: 1, State: 99}}
			receipt := &missionPublicationReceipt{}
			receipt.written.Store(written)
			a.storyPending = map[string]*storyDeliveryPlan{"frozen-object": {
				owners:  map[int]*storyDeliveryOwner{1: {target: s, core: core, generation: s.resourceJoinGeneration, baseline: map[StorySensorKey]missionSensorState{key: old}}},
				batches: []*storyDeliveryBatch{{role: 1, after: map[StorySensorKey]missionSensorState{key: prepared}, receipt: receipt}},
			}}
			lifetime, err := prepareCheckpointObjectLifetime(a, s, core, body)
			if err != nil {
				t.Fatal(err)
			}
			want := old.Generation + 1
			if written {
				want = 10
			}
			if lifetime.generations[key] != want {
				t.Fatal("allocation borrowed an unwritten request or unqualified future sense", lifetime.generations[key], want)
			}
		})
	}
}

func TestCheckpointObjectLifetimeIncludesCommittedAnnotation(t *testing.T) {
	a, s, p, body := objectLifetimePolicyFixture(t, darkWithinActivity, activityDefinitions[darkWithinActivity], "lunar")
	core := s.selectedCore
	key := StorySensorKey{0x41d61614, 4, 46}
	object := core.MissionAuthority[key].(ObjectInitialState)
	object.Generation = 7
	delete(core.MissionAuthority, key)
	if core.SensorAuthority == nil {
		core.SensorAuthority = map[StorySensorKey]SensorInitialState{}
	}
	core.SensorAuthority[key] = SensorInitialState{Object: &object}
	if generation := a.publishedObjectGeneration(s, key); generation != 7 {
		t.Fatal("committed annotation was absent from serving authority", generation)
	}
	var err error
	p.objects, err = prepareCheckpointObjectLifetime(a, s, core, body)
	if err != nil {
		t.Fatal(err)
	}
	p.bindObjectLifetime("lunar")
	written, err := p.generate("lunar", 1)
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := parseSensorInitializationRecords(written)
	if err != nil {
		t.Fatal(err)
	}
	for _, record := range parsed.Records {
		if record.Key == key {
			generation, present, err := checkpointObjectRecordGeneration(record.initialSensorRecord)
			if err != nil || !present || generation != 8 {
				t.Fatal("annotation floor did not advance wire generation", generation, err)
			}
		}
	}
	if err := p.definition.Reset(core, "lunar"); err != nil {
		t.Fatal(err)
	}
	if state := core.MissionAuthority[key].(ObjectInitialState); state.Generation != 8 || a.publishedObjectGeneration(s, key) != 8 {
		t.Fatal("annotation reset did not retain the written lifetime", state)
	}
}

func pair19ActualExtraZero(t *testing.T, trials []darknessParticipantTrial) {
	t.Helper()
	raw, err := os.ReadFile("testdata/checkpoint-object-lifetime-pair19.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Packets []struct {
			Frame  int    `json:"frame_order"`
			Slot   int    `json:"logical_slot"`
			Header uint32 `json:"unknown_header"`
			Body   string `json:"body_hex"`
			SHA    string `json:"body_sha256"`
		} `json:"post_retry_native_extra_zero"`
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	if len(fixture.Packets) != 2 {
		t.Fatal("missing actual candidate19 Extra0 acknowledgements")
	}
	for _, packet := range fixture.Packets {
		body, err := hex.DecodeString(packet.Body)
		if err != nil || fmt.Sprintf("%x", sha256.Sum256(body)) != packet.SHA {
			t.Fatal("actual Extra0 body changed", err)
		}
		authority, ok := decodeWorldAuthority(body)
		if !ok || len(authority.ResetState) == 0 {
			t.Fatal("actual Extra0 failed typed decode")
		}
		reset, err := ParseWorldResetState(authority.ResetState)
		if err != nil || reset.Phase != 0 || packet.Header != uint32(2-packet.Slot) {
			t.Fatal("actual Extra0 changed phase/recipient", reset, err)
		}
		trial := trials[packet.Slot]
		// These two native phase0 deltas follow the independent14c operation
		// above. Rebind only its sampled reset clock/control byte; phase0 and
		// every optional-field omission remain the actual19 native response.
		c := &trial.activity.checkpoint
		reset.StartTick = int32(c.state.resetStartTickWire ^ 0x80000000)
		reset.Unknown01 = c.state.resetUnknown01
		authority.ResetState = reset.Marshal()
		var writer SchemaBitWriter
		writer.WriteBit(true)
		writeWorldDelta(&writer, authority)
		body = writer.Bytes()
		if err := trial.session.handleGeneratedStory(t.Context(), NewSelectedAccountRequest(trial.session.currentServiceToken(), SAClientAuthoritativeDataUpdate, body, packet.Header)); err != nil {
			t.Fatal(err)
		}
		waitCheckpointMembershipPublisher(t, trial.activity.group)
	}
	for _, trial := range trials {
		// The ordinary restriction reconciler runs after the completed control
		// operation; it must reuse the already received fresh player proof.
		trial.reconcile(t)
		if trial.activity.checkpoint.state == nil || trial.activity.checkpoint.state.step != 7 || !trial.activity.effectiveRespawnRestriction(trial.session) {
			t.Fatalf("actual Extra0 did not finish/rearm own reset: slot%d state%+v effective%v wipe%+v phase%v", trial.session.selectedCore.MissionGroupSlot, trial.activity.checkpoint.state, trial.activity.effectiveRespawnRestriction(trial.session), trial.wipe(t), trial.activity.game.Snapshot().State["phase"])
		}
	}
}

func newLifetimeGhostSense(t *testing.T, body []byte, epoch byte, generation int32, sequence uint32) []byte {
	t.Helper()
	// This is an offline reply to the newly emitted authority, not a recorded
	// native success. The original body is one F4 with two fixed-layout dynamic
	// values (80802021,80802a74). Preserve every argument; rebind only load,
	// signed allocation and sequence, then independently decode those spans.
	body = bytes.Clone(body)
	writeMSBUintBits(body, 0, 10, uint64(epoch)<<1)
	writeMSBUintBits(body, 10+1+55+1, 32, uint64(uint32(generation)^0x80000000))
	sequenceStart := 10 + 1 + 55 + 1 + 32 + 1 + 32 + 64 + 2 + (1 + 32 + 1 + 32) + (1 + 32 + 3*96)
	writeMSBUintBits(body, sequenceStart, 32, uint64(sequence))
	update, err := DecodeStorySense(body)
	if err != nil || len(update.Records) != 1 || update.Records[0].State != generation || update.Records[0].Sequence != sequence || update.Records[0].LoadEpoch != epoch {
		t.Fatal("offline object reply changed an unrelated span", update, err)
	}
	return body
}

func TestCheckpointObjectLifetimeFreshGhostWorksThroughActualAdapter(t *testing.T) {
	trials := acknowledgedObjectCheckpointPair(t)
	driveCapturedPairDeaths(t, trials)
	for _, trial := range trials {
		localTargetStopCountdown(t, trial)
		trial.activity.mu.Lock()
		err := trial.activity.checkpoint.beginNow(t.Context(), trial.activity, trial.session)
		trial.activity.mu.Unlock()
		if err != nil {
			t.Fatal(err)
		}
	}
	runPairResetEnvelopes(t, trials, pairResetEnvelopes(t))
	assertPairResetNativeBoundary(t, trials)
	pair19ActualExtraZero(t, trials)
	simulator := -1
	for slot, trial := range trials {
		trial.session.mu.Lock()
		if trial.session.restorationWire().sensorOwners[8].enabled {
			simulator = slot
		}
		trial.session.mu.Unlock()
	}
	if simulator < 0 {
		t.Fatal("reconstructed room lacks actual projected simulator")
	}
	reporter, peer := trials[simulator], trials[1-simulator]
	fixture := darkWithinPairedGhostBodies(t)
	shortRaw, _ := hex.DecodeString(fixture.Rows[0].Body)
	shortIncident, err := DecodeStoryIncident(shortRaw)
	if err != nil {
		t.Fatal(err)
	}
	short, err := DecodeGhostInteractionReport(shortIncident)
	if err != nil {
		t.Fatal(err)
	}
	interactionRaw, _ := hex.DecodeString(fixture.Rows[1].Body)
	incident, err := DecodeStoryIncident(interactionRaw)
	if err != nil {
		t.Fatal(err)
	}
	interaction, err := DecodeInteractionIncident(incident)
	if err != nil {
		t.Fatal(err)
	}
	owner := reporter.session.selectedCore.Join.Identity.CharacterKey
	interaction.Header.Subject.Key, interaction.Player.CharacterKey = owner, peer.session.selectedCore.Join.Identity.CharacterKey
	for _, body := range [][]byte{ghostShortReportBody(t, short.Header.Serial, owner), darkWithinGhostInteractionBody(t, interaction)} {
		if err := reporter.session.handleGeneratedStory(t.Context(), NewSelectedAccountRequest(reporter.session.currentServiceToken(), SAIncident, body, uint32(2-simulator))); err != nil {
			t.Fatal(err)
		}
	}
	body, keyRecord := pair19AcknowledgedObject(t)
	key := keyRecord.Sensor
	for index, generation := range []int32{1, 3, 2} {
		request := NewSelectedAccountRequest(reporter.session.currentServiceToken(), SAKind06, newLifetimeGhostSense(t, body, 1, generation, uint32(index+1)), uint32(2-simulator))
		if err := reporter.session.handleGeneratedStory(t.Context(), request); err != nil {
			t.Fatal(err)
		}
		want := "deploy_ghost"
		if generation == 2 {
			want = "enter_hive"
		}
		if phase := reporter.activity.game.Snapshot().State["phase"]; phase != want {
			t.Fatal("old/future object borrowed a new lifetime or current lifetime was rejected", generation, phase, want)
		}
	}
	before := reporter.activity.game.Snapshot()
	duplicate := NewSelectedAccountRequest(reporter.session.currentServiceToken(), SAKind06, newLifetimeGhostSense(t, body, 1, 2, 3), uint32(2-simulator))
	if err := reporter.session.handleGeneratedStory(t.Context(), duplicate); err != nil {
		t.Fatal(err)
	}
	if after := reporter.activity.game.Snapshot(); after.Revision != before.Revision {
		t.Fatal("new lifetime duplicate reopened earned Ghost")
	}
	for _, trial := range trials {
		object := trial.session.selectedCore.MissionAuthority[key].(ObjectInitialState)
		if object.Generation != 2 || object.Arguments[1].Fields.Channel2Revision != 2 || object.Arguments[1].Fields.Channel2Target != 1 {
			t.Fatal("earned door effect bumped or lost reconstructed object", object)
		}
	}
}

func TestCheckpointObjectLifetimeLegacyConsumerGenerations(t *testing.T) {
	_, ghost := pair19AcknowledgedObject(t)
	for _, generation := range []int32{0, 1, 4, 5} {
		record := ghost
		record.State = generation
		if ghostObjectInteractionSense(record, 4) != (generation == 4) || devilsBarrierInteractionSenseForGeneration(record, 4) != (generation == 4) {
			t.Fatal("legacy Ghost predicate did not bind exact owned generation", generation)
		}
		array := StorySenseRecord{Sensor: StorySensorKey{0x85639451, 4, 48}, State: generation, Sequence: 2, Words: [2]uint32{1, 0}}
		if _, accepted := warmindDefenseEventForGeneration(array, 4); accepted != (generation == 4) {
			t.Fatal("Warmind array accepted an old/future object", generation)
		}
	}
	ghost.State = 4
	ghost.Enabled = false
	if ghostObjectInteractionSense(ghost, 4) || devilsBarrierInteractionSenseForGeneration(ghost, 4) {
		t.Fatal("generation match bypassed Ghost interaction shape")
	}
}
