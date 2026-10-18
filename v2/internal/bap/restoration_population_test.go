package bap

import (
	"bufio"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

type restorationHardwarePacket struct {
	actorLifecycleFrame
	Direction string  `json:"direction"`
	Time      float64 `json:"time"`
}

func restorationHardwarePackets(t *testing.T) []restorationHardwarePacket {
	t.Helper()
	raw, err := os.ReadFile("testdata/restoration-reinforcement-hardware.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		CaptureSHA256 string                      `json:"capture_sha256"`
		Packets       []restorationHardwarePacket `json:"packets"`
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	if fixture.CaptureSHA256 != "f2c98a8cb8e38ae4b87e1236e587d40cf514a71d3223fce2994ede1d78e52099" ||
		len(fixture.Packets) != 32 || fmt.Sprintf("%x", sha256.Sum256(raw)) != "f8e306090bca51770bfe48bea984016e602a8baa2b192ef2a61ef0d85f86d5f9" {
		t.Fatal("missing independent hardware source pin")
	}
	for _, packet := range fixture.Packets {
		actorLifecycleRequest(t, packet.actorLifecycleFrame)
	}
	return fixture.Packets
}

func TestRestorationHardwareThresholdEvidence(t *testing.T) {
	key := StorySensorKey{0xb41e2f1d, 2, 3}
	seeded := false
	thresholdTimes, refillTimes := map[int]float64{}, map[int]float64{}
	clears := map[int]float64{}
	for _, packet := range restorationHardwarePackets(t) {
		body := actorLifecycleRequest(t, packet.actorLifecycleFrame).Body
		if packet.Direction == "client_to_server" {
			update, err := DecodeStorySense(body)
			if err != nil {
				t.Fatal(packet.Frame, err)
			}
			for _, record := range update.Records {
				if record.Sensor == key {
					if generation, present := record.NativeFields[0]; present {
						seeded = packet.Frame == 4107 && generation == 1
					}
					if want, threshold := map[int]uint64{4514: 10, 4884: 6}[packet.Frame]; threshold && record.NativeFields[8] == want {
						if !seeded || record.NativeFields[10] != 0 {
							t.Fatal("threshold is not a nonretired getter after the real received gen1 seed")
						}
						thresholdTimes[packet.Frame] = packet.Time
					}
				}
				if record.Sensor.Key == key.Key && record.Sensor.Variant == 1 && record.NativeFields[7] == 2 &&
					(record.Sensor.Index == 4 || record.Sensor.Index == 6 || record.Sensor.Index == 8) {
					clears[record.Sensor.Index] = packet.Time
				}
			}
		} else {
			stream, err := parseSensorInitializationRecords(body)
			if err != nil {
				t.Fatal(packet.Frame, err)
			}
			for _, record := range stream.Records {
				if (packet.Frame != 4518 && packet.Frame != 4898) || record.Key != (StorySensorKey{key.Key, 1, 2}) {
					continue
				}
				reader := newBubbleReader(record.Data)
				reader.u(2)
				fields, err := scanSelectedSchemaState(reader, 0x8080071e, -1, 0, true)
				if err != nil || record.Bits != 35 || !fields[12].Present || !fields[13].Present {
					t.Fatal("native refill routing command changed", packet.Frame, err)
				}
				for _, support := range []int{4, 6, 8} {
					if clears[support] <= 0 || clears[support] >= packet.Time {
						t.Fatal("free-cohort reconstruction lost its source clear-before-refill constraint", packet.Frame, support)
					}
				}
				refillTimes[packet.Frame] = packet.Time
			}
		}
	}
	for sense, refill := range map[int]int{4514: 4518, 4884: 4898} {
		elapsed := refillTimes[refill] - thresholdTimes[sense]
		if thresholdTimes[sense] <= 0 || elapsed <= 0 || elapsed >= 1 {
			t.Fatal("independent BODY10/6→refill ordering changed", sense, refill, elapsed)
		}
	}
}

func TestRestorationRefillProjectionOnlyRestartsExistingFixedSupports(t *testing.T) {
	core := &selectedAccountCore{Catalog: "restoration", MissionSeed: 123}
	if _, err := core.destinationSensorSnapshot(104, true); err != nil {
		t.Fatal("actual cold Dock13 construction", err)
	}
	for _, effect := range []string{"restoration_archon", "restoration_archon_wave"} {
		commands, err := storyEffectCommands("encounter.activate/" + effect)
		if err != nil {
			t.Fatal(err)
		}
		for _, command := range commands {
			if command.Family != 1 && command.Family != 2 {
				continue
			}
			key, err := command.sensorKey("restoration")
			if err != nil {
				t.Fatal(err)
			}
			if _, _, err := core.applyMissionSensorCommand(key, command.State, command.Restart, 1); err != nil {
				t.Fatal(err)
			}
		}
	}
	bossKey := StorySensorKey{0xb41e2f1d, 2, 3}
	boss := core.MissionAuthority[bossKey]
	for round, name := range []string{"restoration_archon_reinforcements_1", "restoration_archon_reinforcements_2"} {
		commands, err := storyEffectCommands("encounter.activate/" + name)
		if err != nil || len(commands) != 6 {
			t.Fatal("refill must contain three fixed actors and their three parents", name, err)
		}
		seen := map[StorySensorKey]bool{}
		for _, command := range commands {
			key, err := command.sensorKey("restoration")
			if err != nil || key.Key != 0xb41e2f1d || key.Index < 4 || key.Index > 9 ||
				key.Variant != 1+(key.Index%2) || !command.Restart || seen[key] {
				t.Fatal("refill selected a boss, duplicate or unused variant controller", key, err)
			}
			seen[key] = true
			if _, _, err := core.applyMissionSensorCommand(key, command.State, command.Restart, uint32(round+2)); err != nil {
				t.Fatal(err)
			}
			switch state := core.MissionAuthority[key].(type) {
			case SquadSensorState:
				if state.Generation == nil || *state.Generation != uint32(round+1) {
					t.Fatal("fixed support lacked a new parent lifetime", state)
				}
				if state.DesiredMemberCounts != nil {
					for _, count := range *state.DesiredMemberCounts {
						if count != 0 {
							t.Fatal("fixed support acquired a dynamic duplicate", state)
						}
					}
				}
			case ActorSensorState:
				if !state.Enabled || state.Generation == nil || *state.Generation != uint32(round+2) {
					t.Fatal("fixed support did not restart its own native lifetime", state)
				}
			}
		}
		if !reflect.DeepEqual(core.MissionAuthority[bossKey], boss) {
			t.Fatal("support refill restarted or retargeted Riksis")
		}
		for _, reset := range []bool{false, true} {
			body, err := core.destinationSensorSnapshot(104, reset)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := parseSensorInitializationRecords(body); err != nil {
				t.Fatal("replacement snapshot lost native framing", err)
			}
			if *core.MissionAuthority[StorySensorKey{0xb41e2f1d, 2, 5}].(ActorSensorState).Generation != uint32(round+2) {
				t.Fatal("ordinary snapshot restarted an earned optional lifetime")
			}
		}
		if round == 0 {
			retirement := restorationArchonRetireSupport("archon_4")
			key, err := retirement[0].sensorKey("restoration")
			if err != nil {
				t.Fatal(err)
			}
			if _, _, err := core.applyMissionSensorCommand(key, retirement[0].State, retirement[0].Restart, 10); err != nil {
				t.Fatal(err)
			}
			body, err := core.destinationSensorSnapshot(104, true)
			if err != nil {
				t.Fatal(err)
			}
			stream, err := parseSensorInitializationRecords(body)
			if err != nil {
				t.Fatal(err)
			}
			found := false
			for _, record := range stream.Records {
				if record.Key != key {
					continue
				}
				reader := newBubbleReader(record.Data)
				reader.bit() // Snapshot reset does not create another allocation.
				hasAuthority, hasGeneration := reader.bit(), reader.bit()
				if !hasAuthority || !hasGeneration || reader.u(31) != 2 {
					t.Fatal("earned actor lifetime missing from replacement authority")
				}
				reader.u(2)
				reader.u(3)
				if reader.bit() || reader.err != nil {
					t.Fatal("cold replacement would respawn a cleared optional fixed actor")
				}
				found = true
			}
			if !found {
				t.Fatal("replacement omitted the cleared actor's disabled authority")
			}
		}
	}
	commands, err := restorationArchonRetireReinforcements()
	if err != nil || len(commands) != 3 {
		t.Fatal(err, commands)
	}
	for _, command := range commands {
		actor, ok := command.State.(ActorSensorState)
		if !ok || actor.Enabled || command.Restart {
			t.Fatal("terminal cleanup recreated fixed actors", command)
		}
	}
}

func restorationArchonAdapterTrial(t *testing.T) (*activityInstance, *Session, map[string]StorySensorKey) {
	return restorationArchonAdapterTrialAtInitialWave(t, true)
}

func restorationArchonAdapterTrialAtInitialWave(t *testing.T, supportsCleared bool) (*activityInstance, *Session, map[string]StorySensorKey) {
	t.Helper()
	runtime, err := game.OpenDefinition(t.Context(), t.Name(), "owner", game.RestorationDefinition(), nil)
	if err != nil {
		t.Fatal(err)
	}
	serial := 0
	send := func(kind string, data map[string]any) {
		serial++
		if err := runtime.Dispatch(t.Context(), game.Event{ID: fmt.Sprint(serial), Type: kind, Data: data}); err != nil {
			t.Fatal(err)
		}
	}
	send("activity.ready", nil)
	ghost := func() {
		for _, data := range []map[string]any{{"incident": 2934}, {"incident": 2805}, {"sensor": true}} {
			send("interaction.evidence", data)
		}
	}
	ghost()
	send("restoration.scan.elapsed", map[string]any{"stage": "return", "atUnixMilli": 28000})
	send("restoration.scan.elapsed", map[string]any{"stage": "network", "atUnixMilli": 30000})
	ghost()
	send("sensor.signal", map[string]any{"sensor": "dock_entry"})
	groups := []string{"dock_5", "dock_6"}
	if supportsCleared {
		groups = append(groups, "archon_4", "archon_6", "archon_8")
	}
	for _, name := range groups {
		send("encounter.state", map[string]any{"group": name, "state": 4, "sequence": 1, "initialConstructor": true})
		send("encounter.state", map[string]any{"group": name, "state": 2, "sequence": 2, "initialConstructor": true})
	}
	bindings, err := restorationBindings()
	if err != nil {
		t.Fatal(err)
	}
	scene, err := destinationPackageScene("restoration", 104)
	if err != nil {
		t.Fatal(err)
	}
	layout, err := destinationAdmissionLayout(scene)
	if err != nil {
		t.Fatal(err)
	}
	core := &selectedAccountCore{Catalog: "restoration", Selection: restorationActivity, Role: SelectedAccountPrimaryStream,
		Published: true, ClientSceneInitialized: true, Story: &storyMissionState{Kind: "restoration", Started: true}, Admission: &layout,
		Definition: activityDefinitions[restorationActivity].Global, MissionAuthority: map[StorySensorKey]missionSensorState{}}
	if err := core.initializeStoryScene(scene); err != nil {
		t.Fatal("actual Restoration Dock InitializeScene", err)
	}
	if _, err := core.destinationSensorSnapshot(104, true); err != nil {
		t.Fatal("actual cold Dock snapshot", err)
	}
	for _, effect := range []string{"restoration_archon", "restoration_archon_wave"} {
		commands, err := storyEffectCommands("encounter.activate/" + effect)
		if err != nil {
			t.Fatal(err)
		}
		for _, command := range commands {
			if command.Family != 1 && command.Family != 2 {
				continue
			}
			key, err := command.sensorKey("restoration")
			if err != nil {
				t.Fatal(err)
			}
			if _, _, err := core.applyMissionSensorCommand(key, command.State, command.Restart, 1); err != nil {
				t.Fatal(err)
			}
		}
	}
	ready := startupPlayerSensorRequest(t, SelectedAccountRequest{}, core.primaryPlayerSensorKey(), 13, 1, true, true)
	player, err := DecodeStorySense(ready.Body)
	if err != nil {
		t.Fatal(err)
	}
	core.Senses = map[StorySensorKey]StorySenseRecord{core.primaryPlayerSensorKey(): player.Records[0]}
	session := &Session{id: t.Name() + "/primary", selectedCoreOwned: true, selectedCore: core, restorationSocket: 1, resourceJoinGeneration: 1}
	session.restorationWire().current = &bubbleReference{Index: 104, Ordinal: 13}
	session.restorationWire().active = true
	activity := &activityInstance{id: t.Name(), owner: "owner", kind: "restoration", game: runtime, sockets: [4]*Session{session}}
	session.activity = activity
	return activity, session, bindings
}

// Model only the already validated whole-resource commit. Record indices stay
// intact, including mixed packets whose first controller is a different family.
func restorationCommitArchonRecords(core *selectedAccountCore, update StorySenseUpdate) {
	core.freshActorSenseGenerations, core.freshSquadSenseGenerations = nil, nil
	for index, record := range update.Records {
		if core.MissionAuthority[record.Sensor] == nil || !core.admitSenseSequence(record) {
			continue
		}
		core.Senses[record.Sensor] = record
		core.noteCommittedActorSense(record, index)
		core.noteCommittedSquadSense(record, index)
	}
}

func restorationDispatchArchon(t *testing.T, activity *activityInstance, session *Session, bindings map[string]StorySensorKey, update StorySenseUpdate) []game.Event {
	t.Helper()
	restorationCommitArchonRecords(session.selectedCore, update)
	events, err := activity.restorationArchonSenseEvents(t.Context(), session, update, bindings)
	if err != nil {
		t.Fatal(err)
	}
	for _, event := range events {
		if err := activity.game.Dispatch(t.Context(), event); err != nil {
			t.Fatal(err)
		}
	}
	return events
}

func TestRestorationActualMixedHardwareActorInputUsesReceivedCurrentGeneration(t *testing.T) {
	activity, session, bindings := restorationArchonAdapterTrial(t)
	for _, packet := range restorationHardwarePackets(t) {
		if packet.Direction != "client_to_server" || (packet.Frame != 4107 && packet.Frame != 4132 && packet.Frame != 4514 && packet.Frame != 4884) {
			continue
		}
		update, err := DecodeStorySense(actorLifecycleRequest(t, packet.actorLifecycleFrame).Body)
		if err != nil {
			t.Fatal(err)
		}
		restorationDispatchArchon(t, activity, session, bindings, update)
		before := activity.game.Snapshot()
		restorationDispatchArchon(t, activity, session, bindings, update)
		if !reflect.DeepEqual(before, activity.game.Snapshot()) {
			t.Fatal("duplicate actual native packet changed population history", packet.Frame)
		}
	}
	population := activity.game.Snapshot().State["archonSupports"].(map[string]any)
	observation := population["observation"].(map[string]any)
	actor := observation["actors"].(map[string]any)["riksis"].(map[string]any)
	if population["earned"] != float64(2) || population["released"] != float64(1) ||
		actor["generation"] != float64(1) || actor["bodyVitality"] != float64(6) || actor["boundWitness"] != true {
		t.Fatal("actual coldgen/sparse BODY did not reach Restoration's common observer", population)
	}
	if _, synthesized := session.selectedCore.Senses[bindings["riksis"]].NativeFields[0]; synthesized {
		t.Fatal("projection mutated sparse native input to invent a seed")
	}
}

func TestRestorationArchonAdapterRejectsWrongAdmissionAndStaleGeneration(t *testing.T) {
	for _, test := range []struct {
		name   string
		change func(*activityInstance, *Session, map[string]StorySensorKey)
	}{
		{"foreign socket", func(a *activityInstance, _ *Session, _ map[string]StorySensorKey) { a.sockets[0] = &Session{} }},
		{"world role", func(_ *activityInstance, s *Session, _ map[string]StorySensorKey) { s.restorationSocket = 2 }},
		{"unpublished", func(_ *activityInstance, s *Session, _ map[string]StorySensorKey) { s.selectedCore.Published = false }},
		{"player not started", func(_ *activityInstance, s *Session, _ map[string]StorySensorKey) {
			key := s.selectedCore.primaryPlayerSensorKey()
			request := startupPlayerSensorRequest(t, SelectedAccountRequest{}, key, 13, 2, true, false)
			update, err := DecodeStorySense(request.Body)
			if err != nil {
				t.Fatal(err)
			}
			s.selectedCore.Senses[key] = update.Records[0]
		}},
		{"wrong scene", func(_ *activityInstance, s *Session, _ map[string]StorySensorKey) {
			s.restorationWire().current.Index = 8
		}},
		{"pending scene", func(_ *activityInstance, s *Session, _ map[string]StorySensorKey) {
			s.restorationWire().pendingScene = []byte{1}
		}},
		{"unsettled purge", func(_ *activityInstance, s *Session, _ map[string]StorySensorKey) { s.restorationWire().handoff = true }},
		{"disabled actor", func(_ *activityInstance, s *Session, b map[string]StorySensorKey) {
			s.selectedCore.MissionAuthority[b["riksis"]] = ActorSensorState{Enabled: false, Generation: resourcePointer(uint32(1))}
		}},
		{"new actor generation", func(_ *activityInstance, s *Session, b map[string]StorySensorKey) {
			s.selectedCore.MissionAuthority[b["riksis"]] = ActorSensorState{Enabled: true, Generation: resourcePointer(uint32(2))}
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			activity, session, bindings := restorationArchonAdapterTrial(t)
			for _, packet := range restorationHardwarePackets(t) {
				if packet.Frame == 4107 && packet.Direction == "client_to_server" {
					update, _ := DecodeStorySense(actorLifecycleRequest(t, packet.actorLifecycleFrame).Body)
					restorationDispatchArchon(t, activity, session, bindings, update)
				}
			}
			test.change(activity, session, bindings)
			for _, packet := range restorationHardwarePackets(t) {
				if packet.Frame != 4514 {
					continue
				}
				update, _ := DecodeStorySense(actorLifecycleRequest(t, packet.actorLifecycleFrame).Body)
				restorationDispatchArchon(t, activity, session, bindings, update)
			}
			if activity.game.Snapshot().State["archonSupports"].(map[string]any)["earned"] != float64(0) {
				t.Fatal("invalid admission or lifetime released a threshold")
			}
		})
	}
}

func TestRestorationBossClearInNativeBatchWinsOverOptionalHealthRelease(t *testing.T) {
	activity, session, bindings := restorationArchonAdapterTrial(t)
	var threshold StorySenseRecord
	for _, packet := range restorationHardwarePackets(t) {
		if packet.Direction != "client_to_server" || (packet.Frame != 4107 && packet.Frame != 4514) {
			continue
		}
		update, _ := DecodeStorySense(actorLifecycleRequest(t, packet.actorLifecycleFrame).Body)
		if packet.Frame == 4107 {
			restorationDispatchArchon(t, activity, session, bindings, update)
		} else {
			threshold = update.Records[0]
		}
	}
	update := StorySenseUpdate{Records: []StorySenseRecord{
		{Sensor: bindings["archon_2"], Sequence: 100, NativeFields: map[int]uint64{0: 1, 7: 4}},
		threshold,
		{Sensor: bindings["archon_2"], Sequence: 101, NativeFields: map[int]uint64{7: 2}},
	}}
	restorationDispatchArchon(t, activity, session, bindings, update)
	if activity.game.Snapshot().State["phase"] != "fallen_cleared" {
		t.Fatal("qualified native boss clear lost the existing completion gate")
	}
	for _, command := range activity.game.Snapshot().Pending {
		if command.Objective == "restoration_archon_reinforcements_1" {
			t.Fatal("same-batch boss death released a new optional cohort")
		}
	}
}

func TestRestorationRefillAdapterRequiresReceivedReplacementSquadSeed(t *testing.T) {
	activity, session, bindings := restorationArchonAdapterTrial(t)
	for _, packet := range restorationHardwarePackets(t) {
		if packet.Direction != "client_to_server" || (packet.Frame != 4107 && packet.Frame != 4514) {
			continue
		}
		update, err := DecodeStorySense(actorLifecycleRequest(t, packet.actorLifecycleFrame).Body)
		if err != nil {
			t.Fatal(err)
		}
		restorationDispatchArchon(t, activity, session, bindings, update)
	}
	commands, err := restorationArchonReinforcements()
	if err != nil {
		t.Fatal(err)
	}
	for _, command := range commands {
		key, err := command.sensorKey("restoration")
		if err != nil {
			t.Fatal(err)
		}
		if _, _, err := session.selectedCore.applyMissionSensorCommand(key, command.State, command.Restart, 1); err != nil {
			t.Fatal(err)
		}
	}
	key := bindings["archon_4"]
	for _, fields := range []map[int]uint64{{0: 0, 7: 4}, {7: 4}, {0: 2, 7: 4}} {
		update := StorySenseUpdate{Records: []StorySenseRecord{{Sensor: key, Sequence: 999, NativeFields: fields}}}
		if events := restorationDispatchArchon(t, activity, session, bindings, update); len(events) != 0 {
			t.Fatal("stale, future or unseeded native feedback borrowed planned replacement authority", fields, events)
		}
	}
	seed := StorySenseUpdate{Records: []StorySenseRecord{{Sensor: key, Sequence: 1, NativeFields: map[int]uint64{0: 1, 7: 4}}}}
	if events := restorationDispatchArchon(t, activity, session, bindings, seed); len(events) != 1 {
		t.Fatal("received current seed could not establish its cold sequence domain", events)
	}
	stale := StorySenseUpdate{Records: []StorySenseRecord{{Sensor: key, Sequence: 1000, NativeFields: map[int]uint64{0: 0, 7: 2}}}}
	if events := restorationDispatchArchon(t, activity, session, bindings, stale); len(events) != 0 {
		t.Fatal("old clear reached the replacement support round", events)
	}
	clear := StorySenseUpdate{Records: []StorySenseRecord{{Sensor: key, Sequence: 2, NativeFields: map[int]uint64{7: 2}}}}
	if events := restorationDispatchArchon(t, activity, session, bindings, clear); len(events) != 1 {
		t.Fatal("sparse current clear lost its actually received replacement identity", events)
	}
	population := activity.game.Snapshot().State["archonSupports"].(map[string]any)
	group := population["current"].(map[string]any)["archon_4"].(map[string]any)
	if group["cleared"] != true || group["retirementRequested"] != true || population["released"] != float64(1) {
		t.Fatal("one genuine support clear was lost or recreated the rest of the cohort", population)
	}
}

func TestRestorationColdInitialSupportsAcceptActualOmittedGenerationHardware(t *testing.T) {
	activity, session, bindings := restorationArchonAdapterTrialAtInitialWave(t, false)
	core := session.selectedCore
	for _, name := range []string{"archon_4", "archon_6", "archon_8"} {
		state := core.MissionAuthority[bindings[name]].(SquadSensorState)
		if state.Generation != nil || state.DesiredMemberCounts != nil || state.SpawnSeed != nil {
			t.Fatal("real initial constructor/effect must retain the original omitted lifetime and demand", name, state)
		}
	}
	for _, key := range []StorySensorKey{{0x7556a7bb, 1, 5}, {0x7556a7bb, 1, 6}} {
		state := core.MissionAuthority[key].(SquadSensorState)
		if state.Generation == nil || *state.Generation != 1 {
			t.Fatal("existing positive-demand ambient constructor changed its single generation1 start", key, state)
		}
	}
	path, err := resolveRepoRelativePath(restorationFixtureSource)
	if err != nil {
		t.Fatal(err)
	}
	source, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer source.Close()
	scanner := bufio.NewScanner(source)
	scanner.Buffer(make([]byte, 4096), 4<<20)
	connection := -1
	initialRecords := map[string]int{}
	for scanner.Scan() {
		frame, err := parseFixtureFrame(scanner.Bytes())
		if err != nil {
			t.Fatal(err)
		}
		if frame.Kind == "bap_connection" {
			connection++
			continue
		}
		frameConnection := connection
		if frame.HasConnIndex {
			frameConnection = frame.ConnIndex
		}
		if frameConnection != 2 || frame.ID != 8 || frame.FrameOrder < 3664 || frame.FrameOrder > 4391 {
			continue
		}
		request, err := ParseSelectedAccountRequest(frame.Payload)
		if err != nil || request.Kind != SAKind06 {
			continue
		}
		update, err := DecodeStorySense(request.Body)
		if err != nil {
			t.Fatal("complete original initial C06 sequence", frame.FrameOrder, err)
		}
		events := restorationDispatchArchon(t, activity, session, bindings, update)
		for _, event := range events {
			if event.Data["initialConstructor"] != true {
				continue
			}
			name := event.Data["group"].(string)
			initialRecords[name]++
			if _, synthesized := event.Data["generation"]; synthesized {
				t.Fatal("initial-constructor metadata fabricated a received generation")
			}
			if _, synthesized := event.Data["authorityGeneration"]; synthesized {
				t.Fatal("nil native constructor became explicit authority generation")
			}
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
	groups := activity.game.Snapshot().State["groups"].(map[string]any)
	for _, name := range []string{"archon_4", "archon_6", "archon_8"} {
		group, present := groups[name].(map[string]any)
		if initialRecords[name] == 0 || !present || group["active"] != true || group["cleared"] != true {
			t.Fatal("actual omitted-field initial sequence cannot clear the original support", name, group)
		}
		if _, invented := core.squadGenerationProofs[bindings[name]]; invented {
			t.Fatal("initial cohort classification was mistaken for a received seed", name)
		}
	}
	population := activity.game.Snapshot().State["archonSupports"].(map[string]any)
	if population["earned"] != float64(0) || population["released"] != float64(0) {
		t.Fatal("original initial support clear bypassed the health prerequisite", population)
	}
}

func TestRestorationReplacementSessionWithRetainedGenerationResetsInitialObservation(t *testing.T) {
	activity, first, bindings := restorationArchonAdapterTrial(t)
	unfinished := []string{"archon_2", "archon_6", "archon_8"}
	var active []StorySenseRecord
	for _, name := range unfinished {
		fields := map[int]uint64{7: 4}
		if name == "archon_2" {
			fields[0] = 1
		}
		active = append(active, StorySenseRecord{Sensor: bindings[name], Sequence: 200, NativeFields: fields})
	}
	restorationDispatchArchon(t, activity, first, bindings, StorySenseUpdate{Records: active})
	for _, packet := range restorationHardwarePackets(t) {
		if packet.Direction == "client_to_server" && (packet.Frame == 4107 || packet.Frame == 4514) {
			update, err := DecodeStorySense(actorLifecycleRequest(t, packet.actorLifecycleFrame).Body)
			if err != nil {
				t.Fatal(err)
			}
			restorationDispatchArchon(t, activity, first, bindings, update)
		}
	}
	population := activity.game.Snapshot().State["archonSupports"].(map[string]any)
	oldObservation := population["observation"].(map[string]any)
	oldEpoch, oldScope := oldObservation["observationEpoch"], oldObservation["scope"]
	if population["earned"] != float64(1) || population["released"] != float64(0) {
		t.Fatal("replacement regression did not establish an earned, blocked initial refill")
	}
	core := *first.selectedCore
	playerKey := core.primaryPlayerSensorKey()
	core.Senses = map[StorySensorKey]StorySenseRecord{playerKey: first.selectedCore.Senses[playerKey]}
	core.squadGenerationProofs, core.actorGenerationProofs = nil, nil
	core.freshSquadSenseGenerations, core.freshActorSenseGenerations = nil, nil
	replacement := &Session{id: t.Name() + "/replacement", selectedCoreOwned: true, selectedCore: &core,
		restorationSocket: 1, resourceJoinGeneration: first.resourceJoinGeneration, activity: activity}
	current := *first.restorationWire().current
	replacement.restorationWire().current, replacement.restorationWire().active = &current, true
	first.closed.Store(true)
	activity.sockets[0] = replacement
	var cleanup []StorySenseRecord
	for _, name := range unfinished {
		fields := map[int]uint64{7: 2}
		if name == "archon_2" {
			fields[0] = 1
		}
		cleanup = append(cleanup, StorySenseRecord{Sensor: bindings[name], Sequence: 1, NativeFields: fields})
	}
	restorationDispatchArchon(t, activity, replacement, bindings, StorySenseUpdate{Records: cleanup})
	population = activity.game.Snapshot().State["archonSupports"].(map[string]any)
	observation := population["observation"].(map[string]any)
	if observation["scope"] == oldScope || observation["observationEpoch"] == oldEpoch ||
		activity.game.Snapshot().State["phase"] != "archon_combat" || population["released"] != float64(0) {
		t.Fatal("replacement reused activity-generation scope or inherited old active witnesses", population)
	}
	var fresh []StorySenseRecord
	for _, name := range unfinished {
		fresh = append(fresh,
			StorySenseRecord{Sensor: bindings[name], Sequence: 2, NativeFields: map[int]uint64{7: 4}},
			StorySenseRecord{Sensor: bindings[name], Sequence: 3, NativeFields: map[int]uint64{7: 2}})
	}
	restorationDispatchArchon(t, activity, replacement, bindings, StorySenseUpdate{Records: fresh})
	if activity.game.Snapshot().State["phase"] != "fallen_cleared" {
		t.Fatal("fresh low sequences could not finish unfinished initial groups while preserving archon_4")
	}
	for _, command := range activity.game.Snapshot().Pending {
		if command.Objective == "restoration_archon_reinforcements_1" {
			t.Fatal("replacement cleanup released an optional cohort")
		}
	}
}
