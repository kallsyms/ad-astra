package bap

import (
	"encoding/json"
	"maps"
	"os"
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

type coldActorPacket struct {
	Frame     int                 `json:"frame_index"`
	Kind      SelectedAccountKind `json:"kind"`
	Hex       string              `json:"inner_hex"`
	Bytes     int                 `json:"inner_bytes"`
	SHA256    string              `json:"inner_sha256"`
	Time      float64             `json:"time"`
	Direction string              `json:"direction"`
}

func (packet coldActorPacket) request(t *testing.T) SelectedAccountRequest {
	t.Helper()
	return actorLifecycleRequest(t, actorLifecycleFrame{
		Frame: packet.Frame, Kind: packet.Kind, Hex: packet.Hex, Bytes: packet.Bytes, SHA256: packet.SHA256,
	})
}

func coldActorPackets(t *testing.T) map[int]coldActorPacket {
	t.Helper()
	return coldActorPacketsFrom(t, "spear-cold-generation-actual-fixture.json", 21,
		"0827bc8a8dc02c258b10a0413f86fc866c35341b38a4efb5c3d707f7ff3ecc6e")
}

func coldActorPacketsFrom(t *testing.T, name string, count int, parentSHA256 string) map[int]coldActorPacket {
	t.Helper()
	path, err := resolveRepoRelativePath("testdata/research/rpcs3/analysis/20261014-wolves-gambit-one-shot-spear/independent/" + name)
	if err != nil {
		t.Fatal(err)
	}
	blob, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		ParentSHA256 string            `json:"parent_sha256"`
		Packets      []coldActorPacket `json:"packets"`
	}
	if err := json.Unmarshal(blob, &fixture); err != nil {
		t.Fatal(err)
	}
	if len(fixture.Packets) != count || fixture.ParentSHA256 != parentSHA256 {
		t.Fatal("independent original-packet scope changed")
	}
	packets := map[int]coldActorPacket{}
	for _, packet := range fixture.Packets {
		packet.request(t) // Verify every complete native body before selecting it.
		packets[packet.Frame] = packet
	}
	return packets
}

func coldActorRecord(t *testing.T, packet coldActorPacket, key StorySensorKey) StorySenseRecord {
	t.Helper()
	update, err := DecodeStorySense(packet.request(t).Body)
	if err != nil {
		t.Fatal(err)
	}
	for _, record := range update.Records {
		if record.Sensor == key {
			return record
		}
	}
	t.Fatal("native packet lacks actor", packet.Frame, key)
	return StorySenseRecord{}
}

// Decode the independently captured authority prefix, rather than obtaining
// generation or Enabled from the production command merger under test.
func coldActorAuthority(t *testing.T, packet coldActorPacket, key StorySensorKey) ActorSensorState {
	t.Helper()
	stream, err := parseSensorInitializationRecords(packet.request(t).Body)
	if err != nil {
		t.Fatal(err)
	}
	for _, record := range stream.Records {
		if record.Key != key {
			continue
		}
		r := newBubbleReader(record.Data)
		r.bit() // Reset is separate from allocation generation.
		if !r.bit() {
			t.Fatal("native actor authority omitted")
		}
		var actor ActorSensorState
		if r.bit() {
			actor.Generation = resourcePointer(uint32(r.u(31)))
		}
		actor.Unknown04, actor.Unknown05 = int8(r.u(2))-1, int8(r.u(3))-1
		actor.Enabled = r.bit()
		if r.err != nil {
			t.Fatal(r.err)
		}
		return actor
	}
	t.Fatal("native authority lacks actor", packet.Frame)
	return ActorSensorState{}
}

// Adapter-only fixtures model the already validated resource commit. The
// end-to-end cold-seed regression below uses destinationCoreSensorFeedback.
func commitActorInputForTest(t *testing.T, core *selectedAccountCore, request SelectedAccountRequest) {
	t.Helper()
	if request.Kind != SAKind06 {
		return
	}
	update, err := DecodeStorySense(request.Body)
	if err != nil {
		t.Fatal(err)
	}
	commitActorRecordsForTest(core, update.Records...)
}

func commitActorRecordsForTest(core *selectedAccountCore, records ...StorySenseRecord) {
	core.freshActorSenseGenerations = nil
	if core.Senses == nil {
		core.Senses = map[StorySensorKey]StorySenseRecord{}
	}
	for index, record := range records {
		if !core.admitSenseSequence(record) {
			continue
		}
		core.Senses[record.Sensor] = record
		core.noteCommittedActorSense(record, index)
	}
}

type coldActorTrial struct {
	activity *activityInstance
	session  *Session
	scenes   map[int32]resolvedStrikeScene
	packets  map[int]coldActorPacket
	key      StorySensorKey
	terminal coldActorPacket
}

func newColdActorTrial(t *testing.T) coldActorTrial {
	t.Helper()
	packets := coldActorPackets(t)
	key := StorySensorKey{0xf300fb1f, 2, 15}
	cold := coldActorAuthority(t, packets[178], key)
	enabled := coldActorAuthority(t, packets[259], key)
	if cold.Enabled || cold.Generation == nil || *cold.Generation != 1 || !enabled.Enabled || enabled.Generation != nil {
		t.Fatal("captured disabled gen1 followed by generation-omitting enable changed", cold, enabled)
	}
	scenes, err := wolvesGambitSpec().resolve()
	if err != nil {
		t.Fatal(err)
	}
	scene := scenes[128]
	binding, found := scene.bindings[key]
	if !found || binding.ID != "captain-spear" || !binding.RequireDeathWitness {
		t.Fatal("missing production fixed Spear identity", binding)
	}
	var terminal coldActorPacket
	var subject uint64
	for _, packet := range packets {
		if packet.Kind != SAIncident {
			continue
		}
		incident, err := DecodeStoryIncident(packet.request(t).Body)
		if err != nil {
			t.Fatal("complete native C12 did not decode", packet.Frame, err)
		}
		report, err := DecodeCombatIncident(incident)
		if err != nil || report.Context.Header.Serial != 0x258fb1c4 {
			continue
		}
		if terminal.Frame != 0 || !authoredStrikeOrdinaryActorKillReport(incident, report) ||
			!report.Attacker.ownedBy(report.Context.Header.Subject) ||
			report.Victim.Identity.CombatantNameHash == nil || *report.Victim.Identity.CombatantNameHash != binding.CombatantHash ||
			report.Victim.Unknown10 == nil || *report.Victim.Unknown10 != binding.MemberNameHash {
			t.Fatal("captured ordinary owned terminal identity changed", report)
		}
		terminal, subject = packet, report.Context.Header.Subject.Key
	}
	if terminal.Frame == 0 || packets[1522].Time >= terminal.Time || terminal.Time >= packets[1544].Time {
		t.Fatal("native terminal does not follow live getter and precede newer retirement")
	}
	definition := game.Definition{Activity: "cold-actor-native-test", Source: game.AuthoredStrikeScript(`(function(ctx) {
        function check() {
            ctx.state.dead = AuthoredStrikeCommon.actorDead(ctx.state, "captain-spear");
        }
        ctx.on("activity.created", function() {
            AuthoredStrikeCommon.initialize(ctx.state);
            AuthoredStrikeCommon.enterScene(ctx.state, "vault");
            ctx.state.dead = false;
        });
        ctx.on("strike.actor", function(event) { AuthoredStrikeCommon.observeActor(ctx.state, event); check(); });
        ctx.on("strike.actor.killed", function(event) { AuthoredStrikeCommon.observeKill(ctx.state, event); check(); });
        ctx.on("test.restart", function() { AuthoredStrikeCommon.restartObservations(ctx.state); check(); });
    })`)}
	runtime, err := game.OpenDefinition(t.Context(), t.Name(), "owner", definition, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := runtime.Dispatch(t.Context(), game.Event{ID: "created", Type: "activity.created"}); err != nil {
		t.Fatal(err)
	}
	policy := wolvesGambitDefinition()
	packageScene, err := destinationPackageScene(policy.Catalog, scene.Index)
	if err != nil {
		t.Fatal(err)
	}
	layout, err := destinationAdmissionLayout(packageScene)
	if err != nil {
		t.Fatal(err)
	}
	core := &selectedAccountCore{Catalog: policy.Catalog, Role: SelectedAccountPrimaryStream, Published: true,
		ClientSceneInitialized: true, Story: &storyMissionState{Started: true}, Definition: policy.Global, Admission: &layout,
		Join:             SelectedAccountJoin{Identity: SelectedAccountJoinIdentity{CharacterKey: subject}},
		MissionAuthority: map[StorySensorKey]missionSensorState{key: cold}}
	ready := startupPlayerSensorRequest(t, SelectedAccountRequest{}, core.primaryPlayerSensorKey(), 16, 1, true, true)
	player, err := DecodeStorySense(ready.Body)
	if err != nil || len(player.Records) != 1 {
		t.Fatal(err)
	}
	core.Senses = map[StorySensorKey]StorySenseRecord{core.primaryPlayerSensorKey(): player.Records[0]}
	session := &Session{selectedCoreOwned: true, selectedCore: core, restorationSocket: 1, resourceJoinGeneration: 1}
	session.restorationWire().current = &bubbleReference{Index: 128, Ordinal: 16}
	session.restorationWire().active = true
	activity := &activityInstance{id: t.Name(), owner: "owner", kind: definition.Activity, game: runtime, sockets: [4]*Session{session}}
	session.activity = activity
	return coldActorTrial{activity, session, scenes, packets, key, terminal}
}

func (trial coldActorTrial) send(t *testing.T, packet coldActorPacket) {
	t.Helper()
	request := packet.request(t)
	if request.Kind == SAKind06 {
		if _, err := trial.session.destinationCoreSensorFeedback(request); err != nil {
			t.Fatal("actual native whole-packet ownership/commit", packet.Frame, err)
		}
	}
	if err := trial.activity.authoredStrikeInput(t.Context(), trial.session, request, trial.scenes); err != nil {
		t.Fatal(err)
	}
}

func (trial coldActorTrial) enable() {
	core := trial.session.selectedCore
	demand := core.MissionAuthority[trial.key].(ActorSensorState)
	demand.Enabled = true
	core.retainMissionSensorState(trial.key, demand)
}

func (trial coldActorTrial) actor() map[string]any {
	actors, _ := trial.activity.game.Snapshot().State["actors"].(map[string]any)
	actor, _ := actors["captain-spear"].(map[string]any)
	return actor
}

func TestAuthoredStrikeActorColdGenerationNativeLifecycle(t *testing.T) {
	t.Parallel()
	trial := newColdActorTrial(t)
	trial.send(t, trial.packets[230])
	if len(trial.actor()) != 0 {
		t.Fatal("disabled cold identity became a gameplay vitality witness", trial.actor())
	}
	trial.enable()
	trial.send(t, trial.packets[1386])
	actor := trial.actor()
	if actor["generation"] != float64(1) || actor["bodyVitality"] != float64(1) || actor["boundWitness"] != true || actor["sequence"] != float64(299) {
		t.Fatal("genuine sparse BODY1 lost its received cold identity", actor)
	}
	for _, frame := range []int{1521, 1522} {
		trial.send(t, trial.packets[frame])
	}
	trial.send(t, trial.terminal)
	if trial.activity.game.Snapshot().State["dead"] == true || trial.actor()["killReported"] != true {
		t.Fatal("typed kill must await its newer native retiredzero", trial.actor())
	}
	trial.send(t, trial.packets[1544])
	if trial.activity.game.Snapshot().State["dead"] != true || trial.actor()["sequence"] != float64(355) {
		t.Fatal("actual coldseed/sparse/ownedkill/retirement lifecycle did not clear", trial.actor())
	}
	raw := trial.session.selectedCore.Senses[trial.key]
	if _, present := raw.NativeFields[0]; present {
		t.Fatal("identity projection mutated the actual received sparse record")
	}
}

func TestAuthoredStrikeActorColdGenerationOmissionAndEpochControls(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"omit-cold-seed", "disabled", "authority-restart", "replacement-core", "duplicate-after-observation-restart"} {
		t.Run(name, func(t *testing.T) {
			trial := newColdActorTrial(t)
			if name != "omit-cold-seed" {
				trial.send(t, trial.packets[230])
			}
			if name != "disabled" {
				trial.enable()
			}
			trial.send(t, trial.packets[1386])
			core := trial.session.selectedCore
			switch name {
			case "authority-restart":
				prepared := core.prepareMissionCommands()
				if _, err := prepared.apply(trial.key, ActorSensorState{Enabled: true}, true, 1); err != nil {
					t.Fatal(err)
				}
				prepared.commit(core)
			case "replacement-core":
				replacement := newColdActorTrial(t).session.selectedCore
				replacement.MissionAuthority = maps.Clone(core.MissionAuthority)
				replacement.Senses = maps.Clone(core.Senses)
				trial.session.selectedCore = replacement // Even carried raw senses cannot establish received identity in a new core.
			case "duplicate-after-observation-restart":
				if err := trial.activity.game.Dispatch(t.Context(), game.Event{ID: "restart", Type: "test.restart"}); err != nil {
					t.Fatal(err)
				}
				trial.send(t, trial.packets[1386]) // Rejected native duplicate cannot rebuild new-epoch witness.
			}
			if name != "duplicate-after-observation-restart" {
				trial.send(t, trial.packets[1521])
				trial.send(t, trial.packets[1522])
			}
			trial.send(t, trial.terminal)
			trial.send(t, trial.packets[1544])
			if trial.activity.game.Snapshot().State["dead"] == true {
				t.Fatal("unqualified native lifecycle acquired death credit", name, trial.actor())
			}
		})
	}
}

func TestAuthoredStrikeActorGenerationFreshnessAndOmissions(t *testing.T) {
	t.Parallel()
	packets := coldActorPackets(t)
	key := StorySensorKey{0xf300fb1f, 2, 15}
	seed, sparse := coldActorRecord(t, packets[230], key), coldActorRecord(t, packets[1386], key)
	demand := coldActorAuthority(t, packets[178], key)
	newCore := func() *selectedAccountCore {
		return &selectedAccountCore{Published: true, MissionAuthority: map[StorySensorKey]missionSensorState{key: demand}}
	}
	for _, name := range []string{"wrong-generation", "foreign-sensor", "unpublished", "authority-replaced-and-restored"} {
		t.Run(name, func(t *testing.T) {
			core := newCore()
			initial := seed
			initial.NativeFields = maps.Clone(seed.NativeFields)
			switch name {
			case "wrong-generation":
				initial.NativeFields[0] = 2
			case "foreign-sensor":
				initial.Sensor.Index++
			case "unpublished":
				core.Published = false
			}
			commitActorRecordsForTest(core, initial)
			if name == "authority-replaced-and-restored" {
				replacement := demand
				replacement.Generation = resourcePointer(uint32(2))
				core.retainMissionSensorState(key, replacement)
				core.retainMissionSensorState(key, demand)
			}
			core.Published = true
			commitActorRecordsForTest(core, sparse)
			if projected := core.committedStrikeActorSenses(StorySenseUpdate{Records: []StorySenseRecord{sparse}}, core.MissionAuthority); len(projected) != 0 {
				t.Fatal("missing received identity was borrowed from authority", projected)
			}
		})
	}
	core := newCore()
	commitActorRecordsForTest(core, seed)
	// Omission control: a fresh retirement-only delta must not copy retained
	// BODY/shield from the cold seed or any earlier live observation.
	omitted := sparse
	omitted.NativeFields = maps.Clone(sparse.NativeFields)
	delete(omitted.NativeFields, 8)
	delete(omitted.NativeFields, 9)
	original := maps.Clone(omitted.NativeFields)
	commitActorRecordsForTest(core, omitted)
	update := StorySenseUpdate{Records: []StorySenseRecord{omitted}}
	projected := core.committedStrikeActorSenses(update, core.MissionAuthority)[committedActorSenseKey{key, omitted.Sequence, 0}]
	if projected.NativeFields[0] != 1 || !reflect.DeepEqual(omitted.NativeFields, original) {
		t.Fatal("fresh scalar identity projection changed raw native input", projected)
	}
	for _, field := range []int{8, 9} {
		if _, present := projected.NativeFields[field]; present {
			t.Fatal("identity projection replayed an omitted vitality pool", projected)
		}
	}
	commitActorRecordsForTest(core, omitted)
	if projected := core.committedStrikeActorSenses(update, core.MissionAuthority); len(projected) != 0 {
		t.Fatal("duplicate native sequence was projected twice")
	}
	// Rejected row0 and accepted seed row1 deliberately share a sequence;
	// only the latter may consume fresh identity in this exact batch.
	core = newCore()
	preseed := seed
	preseed.NativeFields = maps.Clone(sparse.NativeFields)
	commitActorRecordsForTest(core, preseed, seed)
	projectedBatch := core.committedStrikeActorSenses(StorySenseUpdate{Records: []StorySenseRecord{preseed, seed}}, core.MissionAuthority)
	if len(projectedBatch) != 1 || projectedBatch[committedActorSenseKey{key, seed.Sequence, 1}].NativeFields[0] != 1 {
		t.Fatal("same-sequence preseed row consumed the seed's fresh identity", projectedBatch)
	}
	// Preparation is private: an abandoned generation change cannot mutate
	// the live identity or its exact fresh-record annotations.
	prepared := core.prepareMissionCommands()
	replacement := demand
	replacement.Generation = resourcePointer(uint32(2))
	prepared.core.retainMissionSensorState(key, replacement)
	commitActorRecordsForTest(core, sparse)
	if got := core.committedStrikeActorSenses(StorySenseUpdate{Records: []StorySenseRecord{sparse}}, core.MissionAuthority); len(got) != 1 {
		t.Fatal("abandoned preparation invalidated live received identity")
	}
}
