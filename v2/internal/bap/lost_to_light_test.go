package bap

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"strconv"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

type lostLightSourceFixture struct {
	Source []struct {
		Tag, SHA256 string
		Size        int
		RawHex      string `json:"raw_hex"`
	}
	Squads []struct {
		Name, Registry, Definition string
		MapBubble                  int32 `json:"map_bubble"`
		Members                    []struct {
			NameHash  string `json:"name_hash"`
			Offset    int
			Templates [3][]struct {
				Offset int
				Tag    string
			}
		}
	}
}

func lostLightFixture(t *testing.T) lostLightSourceFixture {
	t.Helper()
	blob, err := os.ReadFile("testdata/lost-to-light-source-contract.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture lostLightSourceFixture
	if err := json.Unmarshal(blob, &fixture); err != nil {
		t.Fatal(err)
	}
	return fixture
}

func (fixture lostLightSourceFixture) raw(t *testing.T, tag string) []byte {
	t.Helper()
	for _, source := range fixture.Source {
		if source.Tag != tag {
			continue
		}
		blob, err := hex.DecodeString(source.RawHex)
		if err != nil || len(blob) != source.Size {
			t.Fatal("invalid retained source", tag, err)
		}
		hash := sha256.Sum256(blob)
		if hex.EncodeToString(hash[:]) != source.SHA256 {
			t.Fatal("source hash mismatch", tag)
		}
		return blob
	}
	t.Fatal("missing retained source", tag)
	return nil
}

func (fixture lostLightSourceFixture) word(t *testing.T, tag string, offset int) uint32 {
	t.Helper()
	blob := fixture.raw(t, tag)
	if offset < 0 || offset+4 > len(blob) {
		t.Fatal("source word outside retained extent", tag, offset)
	}
	return binary.BigEndian.Uint32(blob[offset : offset+4])
}

func TestLostToLightCrystalWireExplicitlyClearsExternalRequirement(t *testing.T) {
	fixture := lostLightFixture(t)
	// Exact8080298a source root564: the intrinsic predicate list is empty and
	// this interaction is mode0. Native005755e0 treats filter enum0 as leave
	// unchanged,1 as require and2 as do not require an external filter. The
	// old enum0 kept the constructor's required=true with a null reference.
	const definition = 564
	if fixture.word(t, "80d55a7e", definition-4) != 0x8080298a ||
		fixture.word(t, "80d55a7e", definition+8) != 0x808028db ||
		fixture.word(t, "80d55a7e", definition+0xc0) != 0 ||
		fixture.word(t, "80d55a7e", definition+0x1cc) != 0 {
		t.Fatal("crystal source interaction contract changed")
	}
	for _, enabled := range []bool{false, true} {
		t.Run(fmt.Sprint(enabled), func(t *testing.T) {
			command := lostToLightCrystal(enabled)
			if command.Registry != lostLightChamber || command.Name != "crystal_object" || command.Family != 4 {
				t.Fatal("crystal command left its source binding")
			}
			state := command.State.(ObjectInitialState)
			state.Generation = 1
			record, err := state.record(false)
			if err != nil {
				t.Fatal(err)
			}
			reader := NewSchemaBitReader(record.Data)
			read := func(width int) uint64 {
				t.Helper()
				value, err := reader.ReadUint(width)
				if err != nil {
					t.Fatal(err)
				}
				return value
			}
			reference := func() {
				t.Helper()
				if read(32) != EmptyDefinitionHash || read(7) != 0 || read(16) != 0x7fff {
					t.Fatal("intrinsic-only crystal acquired a guessed external reference")
				}
			}
			if read(1) != 0 || read(1) != 1 || read(32) != 0x80000001 || (read(1) == 1) != enabled {
				t.Fatal("crystal wire changed reset, generation or phase enablement")
			}
			reference()
			if read(2) != 2 || read(1) != 1 || read(32) != 0x80802140 || int(read(2))-1 != 2 {
				t.Fatal("crystal wire retained the no-assignment external requirement")
			}
			reference()
			if read(32) != 0x80000001 || read(1) != 0 {
				t.Fatal("crystal revision must be1 and inactive until a real acknowledgement")
			}
			if read(1) != 1 || read(32) != 0x8080279a {
				t.Fatal("crystal physical argument missing")
			}
			for channel := 0; channel < 3; channel++ {
				target := uint64(0)
				if channel == 0 {
					target = 0x3f800000
				}
				revision, immediateRevision, encodedTarget := read(32), read(32), read(32)
				if revision != 0x80000000 || immediateRevision != 0x80000000 || encodedTarget != target {
					t.Fatal("crystal physical channel changed", channel)
				}
			}
			if read(1) != 0 || reader.BitOffset() != record.Bits {
				t.Fatal("crystal complete authority supplied senses or left an unread tail")
			}
			if padding := len(record.Data)*8 - record.Bits; read(padding) != 0 {
				t.Fatal("crystal authority has nonzero byte padding")
			}
		})
	}
}

func TestLostToLightIdentityPublishedHeaderLanesAndNativeQuestSelector(t *testing.T) {
	fixture := lostLightFixture(t)
	d := activityDefinitions[lostToLightSelection]
	if d.Kind != "lost-to-light" || d.Global.ActivityIndex != 235 || d.Global.ActivityIdentifier != "mission_deja" ||
		d.MissionLevel != 31 || d.Global.InitialInsertion != 40 || d.Global.InitialSpawnHash != lostLightSpawn ||
		d.Global.BubbleCount != int32(fixture.word(t, "80d4c1f5", 0x34)) || len(d.RewardItems) != 0 {
		t.Fatal("ordinary235 identity or reconstructed Circle startup changed")
	}
	for index := range lostToLightPhases {
		if lostToLightLifetime(int32(index)).PhaseHash != fixture.word(t, "80d4c1f5", 1344+index*8) {
			t.Fatal("phase order differs from the installed array", index)
		}
	}
	if fixture.word(t, "80d74c5a", 992+32) != lostLightSpawn {
		t.Fatal("Circle named spawn differs from own resident source")
	}
	for _, test := range []struct {
		role   SelectedAccountStreamRole
		offset int
	}{{SelectedAccountPrimaryStream, 8}, {SelectedAccountCurrentWorldStream, 12}} {
		state, err := d.Global.State(ActivityGlobalInputs{Role: test.role, InstanceTime: time.Unix(1791850000, 0)})
		if err != nil {
			t.Fatal(err)
		}
		body, err := state.Marshal()
		if err != nil {
			t.Fatal(err)
		}
		published, err := ParseGlobalActivityState(body)
		if err != nil || published.ResourceChecksum != fixture.word(t, "80d4c1f5", test.offset) {
			t.Fatal("published checksum is not its independent native header lane", err)
		}
	}
	item := fixture.raw(t, "80a62ef1")
	component := 0x28 + int(binary.BigEndian.Uint32(item[0x28:0x2c]))
	array := component + 4 + int(binary.BigEndian.Uint32(item[component+4:component+8]))
	quest, ok := investment.QuestByRawKind(38921)
	if !ok || quest.PublicHash != 0x84691dda || fixture.word(t, "80a62ef1", 0x30) != quest.PublicHash ||
		len(quest.Objectives) != 1 || quest.Objectives[0].Hash != 0x22fcffea || quest.Objectives[0].Target != 1 ||
		quest.Objectives[0].Selector != 677 || binary.BigEndian.Uint32(item[component-4:component]) != 0x80801a06 ||
		binary.BigEndian.Uint32(item[array+4:array+8]) != 0x808019c3 ||
		int16(binary.BigEndian.Uint16(item[array+16:array+18])) != quest.Objectives[0].Selector {
		t.Fatal("raw/public/native quest objective namespaces were conflated")
	}
}

func TestLostToLightServingTemplatesAndFixedBaxxMatchRawSource(t *testing.T) {
	fixture := lostLightFixture(t)
	for _, squad := range fixture.Squads {
		registry, err := strconv.ParseUint(squad.Registry, 16, 32)
		if err != nil {
			t.Fatal(err)
		}
		scene, err := destinationPackageScene("lost-to-light", squad.MapBubble*8)
		if err != nil {
			t.Fatal(err)
		}
		members, err := missionSquadMembers("lost-to-light", scene, uint32(registry), squad.Name)
		if err != nil || len(members) != len(squad.Members) {
			t.Fatal("serving candidate categories differ from source", squad.Name, err)
		}
		for index, member := range squad.Members {
			name, _ := strconv.ParseUint(members[index].NameHash, 16, 32)
			if fixture.word(t, squad.Definition, member.Offset) != uint32(name) {
				t.Fatal("source member differs from loaded serving member", squad.Name, index)
			}
			for tier, templates := range member.Templates {
				if len(members[index].Alternatives[tier]) != len(templates) {
					t.Fatal("raw placement objects decoded as empty serving alternatives", squad.Name, tier)
				}
				for candidate, template := range templates {
					tag, _ := strconv.ParseUint(members[index].Alternatives[tier][candidate], 16, 32)
					if fixture.word(t, squad.Definition, template.Offset-4) != 0x80800406 ||
						fixture.word(t, squad.Definition, template.Offset+8) != 0x80800906 ||
						fixture.word(t, squad.Definition, template.Offset) != uint32(tag) {
						t.Fatal("serving template differs from raw tier placement", squad.Name, tier, candidate)
					}
				}
			}
		}
	}
	scenes, err := lostToLightSpec().resolve()
	if err != nil || len(scenes) != 13 {
		t.Fatal("finite scene resolution", err)
	}
	baxx := scenes[80].bindings[StorySensorKey{lostLightChamber, 2, 8}]
	if baxx.ID != "baxx" || baxx.MemberNameHash != 0x5cfe4c22 || baxx.CombatantHash != 0x0f4da0cf ||
		!baxx.RequireDeathWitness || fixture.word(t, "80d55a06", 2660+0x34) != baxx.MemberNameHash ||
		fixture.word(t, "80d55a06", 2660+0x44) != lostLightChamber || fixture.word(t, "80d55a06", 2660+0x48) != 0x01000007 {
		t.Fatal("fixed Baxx lost its independent parent/member/current-life proof")
	}
}

func TestLostToLightAllThirteenColdConstructorsNameOwnMapAndDisarmFutureInputs(t *testing.T) {
	for _, mapBubble := range []int32{1, 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14} {
		t.Run(fmt.Sprint(mapBubble*8), func(t *testing.T) {
			d := lostToLightDefinition()
			scene, err := destinationPackageScene(d.Catalog, mapBubble*8)
			if err != nil {
				t.Fatal(err)
			}
			core := &selectedAccountCore{Catalog: d.Catalog, Selection: lostToLightSelection, Definition: d.Global, Role: SelectedAccountPrimaryStream}
			if err := d.Mission.InitializeScene(core, scene); err != nil {
				t.Fatal(err)
			}
			before := make(map[StorySensorKey]missionSensorState)
			lifeFound := false
			for key, value := range core.MissionAuthority {
				before[key] = value
				if life, ok := value.(ActivityLifetimeState); ok {
					lifeFound = true
					wire, err := life.record(true)
					if err != nil {
						t.Fatal(err)
					}
					decoded, err := readActivityLifetimeRecord(wire)
					if err != nil || decoded.Phase != ActivityLifetimeInitial || decoded.MapBubble != mapBubble {
						t.Fatal("cold wire lifetime borrowed the startup map", decoded, err)
					}
				}
				if actor, ok := value.(ActorSensorState); ok && actor.Enabled {
					t.Fatal("cold actor was allocated", key)
				}
				if trigger, ok := value.(TriggerInitialState); ok && trigger.Enabled {
					t.Fatal("cold future trigger armed", key)
				}
				if squad, ok := value.(SquadSensorState); ok && squad.DesiredMemberCounts != nil {
					for _, count := range *squad.DesiredMemberCounts {
						if count != 0 {
							t.Fatal("population appeared before Started", key)
						}
					}
				}
			}
			if !lifeFound {
				t.Fatal("cold scene omitted its own lifetime")
			}
			if err := d.Mission.InitializeScene(core, scene); err != nil || !reflect.DeepEqual(before, core.MissionAuthority) {
				t.Fatal("duplicate cold constructor mutated authority", err)
			}
		})
	}
}

func TestLostToLightFreshAuthenticatedCurrentReadyOnlyThenStarted(t *testing.T) {
	main := newPeerPublicationSession(t, NewRegistry(), nil, t.Name())
	main.outbound = make(chan outboundBatch, 8)
	startTriggerAdmissionWriter(t, main)
	if _, err := main.resourceActivity.selectActivity(lostToLightSelection); err != nil {
		t.Fatal(err)
	}
	if err := main.selectMissionInstance(t.Context(), true, 1, lostToLightSelection); err != nil {
		t.Fatal(err)
	}
	activity := main.missionInstance()
	primary, join := admitTriggerReporter(t, main, "lost-light-primary", 235)
	runTriggerAdmissionRequest(t, primary, NewSelectedAccountRequest(primary.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
	core := primary.selectedCore
	assertCold := func() {
		t.Helper()
		if core.Story.Started || activity.game.Snapshot().State["ready"] == true {
			t.Fatal("startup became ready without a fresh Started report")
		}
	}
	assertCold()
	var current SchemaBitWriter
	current.WriteBit(true)
	writeWorldDelta(&current, worldAuthority{Current: &worldReference{bubbleReference: bubbleReference{
		Ordinal: 40, Index: 40, Hash: lostLightSpawn, Kind: 1, Mode: 0}}})
	runTriggerAdmissionRequest(t, primary, NewSelectedAccountRequest(primary.serviceToken, SAClientAuthoritativeDataUpdate, current.Bytes(), 0))
	assertCold()
	player := core.primaryPlayerSensorKey()
	runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, player, 5, 1, true, false))
	assertCold()
	runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, player, 5, 2, true, true))
	snapshot := activity.game.Snapshot()
	if !core.Published || !core.ClientSceneInitialized || !core.Story.Started || !core.Startup.Complete ||
		snapshot.State["ready"] != true || snapshot.State["scene"] != "circle" || snapshot.State["phase"] != "travel" || len(snapshot.Pending) != 0 {
		t.Fatalf("normal constructor/current/readiness ordering failed: %+v", snapshot)
	}
	runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, player, 5, 3, true, true))
	if !reflect.DeepEqual(snapshot.State, activity.game.Snapshot().State) {
		t.Fatal("duplicate Started changed progress")
	}
}

func TestLostToLightEveryRelicRequiresCurrentNativeParent(t *testing.T) {
	spec := lostToLightSpec()
	resolved, err := spec.resolve()
	if err != nil {
		t.Fatal(err)
	}
	for _, relic := range lostToLightRelics {
		t.Run(relic.ID, func(t *testing.T) {
			scene, err := destinationPackageScene("lost-to-light", relic.Map*8)
			if err != nil {
				t.Fatal(err)
			}
			core := &selectedAccountCore{Catalog: "lost-to-light", ClientSceneInitialized: true}
			if err := lostToLightDefinition().Mission.InitializeScene(core, scene); err != nil {
				t.Fatal(err)
			}
			player, err := scene.sensorNamed(fmt.Sprintf("%08x", storyCommonRegistry), "players[0]", 12)
			if err != nil {
				t.Fatal(err)
			}
			playerKey, _ := player.sensorKey()
			core.Admission = &ActivityAdmissionLayout{Registry: storyCommonRegistry, FirstPlayer: player.Index, PlayerSlots: 20}
			core.MissionAuthority[playerKey] = missionPlayerState{initialPlayerSensorState(0x2000000011f35ec8)}
			var pickup StorySensorKey
			for key, binding := range resolved[relic.Map*8].bindings {
				if binding.ID == relic.ID {
					pickup = key
				}
			}
			core.MissionAuthority[pickup] = ObjectInitialState{Enabled: true, Generation: 7, Arguments: []ObjectInitialArgument{{ReportBoundEntity: true}}}
			witness := map[string]any{"hasLiveEntity": true, "hasParent": true, "generation": float64(7), "authorityGeneration": float64(7),
				"parentCharacterKey": "2000000011f35ec8", "parentPlayerSensor": map[string]any{
					"registry": float64(storyCommonRegistry), "family": float64(12), "index": float64(player.Index)}}
			id := resolved[relic.Map*8].ID
			state := map[string]any{"scene": id, "phase": fmt.Sprintf("door-%d", relic.Door), "delivered": map[string]any{},
				"carryRevisions": map[string]any{relic.ID: float64(2)}, "objects": map[string]any{relic.ID: witness}}
			activity := &activityInstance{sockets: [4]*Session{{selectedCore: core}}}
			commands, err := activity.authoredStrikeCarryCommands(state, spec.Carries, resolved, nil)
			if err != nil || len(commands) != 2 || !commands[1].State.(ObjectInitialState).Enabled {
				t.Fatal("current parent failed exact holder authorization", commands, err)
			}
			predicate := commands[0].State.(ObjectFilterState).Predicates
			if len(predicate) != 1 || predicate[0] != (PlayerSensorReferenceFilterPredicate{Player: SensorReference{storyCommonRegistry, 12, int16(player.Index)}}) {
				t.Fatal("deposit filter used a token or guessed player")
			}
			for _, negative := range []struct {
				field string
				value any
			}{
				{"hasParent", false}, {"generation", float64(6)}, {"parentCharacterKey", "20000000ffffffff"},
			} {
				old := witness[negative.field]
				witness[negative.field] = negative.value
				commands, err := activity.authoredStrikeCarryCommands(state, spec.Carries, resolved, nil)
				if err != nil {
					t.Fatal(err)
				}
				for _, command := range commands {
					if object, ok := command.State.(ObjectInitialState); ok && object.Enabled {
						t.Fatal("stale/dropped/foreign carry enabled deposit", negative.field)
					}
				}
				witness[negative.field] = old
			}
		})
	}
}

func TestLostToLightDoorMotionUsesWholeWriteReceiptAndIdempotentRetry(t *testing.T) {
	for _, relic := range []lostLightRelic{lostToLightRelics[0], lostToLightRelics[3]} {
		t.Run(relic.ID, func(t *testing.T) {
			d := lostToLightDefinition()
			scene, err := destinationPackageScene(d.Catalog, relic.Map*8)
			if err != nil {
				t.Fatal(err)
			}
			core := &selectedAccountCore{Catalog: d.Catalog, Selection: lostToLightSelection, Definition: d.Global, Role: SelectedAccountPrimaryStream}
			if err := d.Mission.InitializeScene(core, scene); err != nil {
				t.Fatal(err)
			}
			controller, err := scene.sensorNamed(fmt.Sprintf("%08x", relic.Registry), relic.Prefix+".lock_device", 22)
			if err != nil {
				t.Fatal(err)
			}
			key, _ := controller.sensorKey()
			prior := core.MissionAuthority[key].(DeviceControllerState)
			prior.Channels[1], prior.Channels[2] = DeviceControllerChannel{Target: .25, Revision: 7}, DeviceControllerChannel{Target: .75, Revision: 9}
			core.MissionAuthority[key] = prior
			activity := &activityInstance{kind: d.Kind}
			connection := &storyPartialWriteConn{fail: true}
			session := &Session{selectedCore: core, selectedCoreOwned: true, activity: activity,
				restorationSocket: 1, outbound: make(chan outboundBatch, 1), conn: connection,
				cryptoReady: true, crypto: newSessionCryptoFromPlaintext(sessionPlaintext())}
			activity.sockets[0] = session
			ctx, cancel := context.WithTimeout(t.Context(), time.Second)
			defer cancel()
			command := lostToLightDevice(relic.Registry, controller.Name, true)
			done := make(chan error, 1)
			go func() { done <- activity.projectStoryCommands(ctx, "door", []storySensorCommand{command}) }()
			failed := nextStoryBatch(t, ctx, session)
			receipt := failed.messages[0].missionPublication
			if receipt == nil || receipt.written.Load() || activity.storyApplied["door"] {
				t.Fatal("staged intent counted as a delivered door")
			}
			if err := finishStoryBatch(session, failed); err == nil {
				t.Fatal("partial whole write was accepted")
			}
			if err := <-done; err == nil || receipt.written.Load() || activity.storyApplied["door"] {
				t.Fatal("failed write committed the door", err)
			}
			connection.fail = false
			go func() { done <- activity.projectStoryCommands(ctx, "door", []storySensorCommand{command}) }()
			retry := nextStoryBatch(t, ctx, session)
			if !reflect.DeepEqual(failed.messages[0].payload, retry.messages[0].payload) {
				t.Fatal("retry changed frozen authority bytes")
			}
			if err := finishStoryBatch(session, retry); err != nil {
				t.Fatal(err)
			}
			if err := <-done; err != nil || !receipt.written.Load() || !activity.storyApplied["door"] {
				t.Fatal("successful whole write was not acknowledged", err)
			}
			after := core.MissionAuthority[key].(DeviceControllerState)
			if after.Channels[0].Target != 1 || after.Channels[0].Revision != prior.Channels[0].Revision+1 ||
				after.Channels[1] != prior.Channels[1] || after.Channels[2] != prior.Channels[2] {
				t.Fatal("door motion erased unrelated source channels", after)
			}
			if err := activity.projectStoryCommands(ctx, "door", []storySensorCommand{command}); err != nil || len(session.outbound) != 0 ||
				!reflect.DeepEqual(after, core.MissionAuthority[key]) {
				t.Fatal("duplicate delivered door advanced a revision", err)
			}
		})
	}
}

// Prima's ordinary sequence encounters the relic barriers on the return from
// the crystal. The initial path must remain traversable. This tests actual
// serving publication; endpoint1 being physically open is still native pending.
func TestLostToLightRelicDoorsOpenInboundAndRequireEscapeDeposits(t *testing.T) {
	for _, room := range []struct {
		scene          string
		index          int32
		registry       uint32
		names          []string
		partial        map[string]any
		partialTargets []float32
	}{
		{"grave", 88, lostLightGrave, []string{"first_door_device", "second_door_device"},
			map[string]any{"husk-1-0": true}, []float32{1, 0}},
		{"temple", 24, lostLightTemple, []string{"third_door_device", "fourth_door_device"},
			map[string]any{"husk-1-0": true, "husk-2-0": true, "husk-2-1": true, "husk-3-0": true}, []float32{0, 0}},
	} {
		t.Run(room.scene, func(t *testing.T) {
			definition := lostToLightDefinition()
			scene, err := destinationPackageScene(definition.Catalog, room.index)
			if err != nil {
				t.Fatal(err)
			}
			core := &selectedAccountCore{Catalog: definition.Catalog, Selection: lostToLightSelection,
				Definition: definition.Global, Role: SelectedAccountPrimaryStream}
			if err := definition.Mission.InitializeScene(core, scene); err != nil {
				t.Fatal(err)
			}
			activity := &activityInstance{kind: definition.Kind}
			connection := &storyPartialWriteConn{}
			session := &Session{selectedCore: core, selectedCoreOwned: true, activity: activity,
				restorationSocket: 1, outbound: make(chan outboundBatch, 1), conn: connection,
				cryptoReady: true, crypto: newSessionCryptoFromPlaintext(sessionPlaintext())}
			activity.sockets[0] = session
			allDeposited := map[string]any{}
			for _, relic := range lostToLightRelics {
				allDeposited[relic.ID] = true
			}
			for _, step := range []struct {
				id        string
				crystal   bool
				delivered map[string]any
				targets   []float32
			}{
				{"inbound", false, map[string]any{}, []float32{1, 1}},
				{"escape-undelivered", true, map[string]any{}, []float32{0, 0}},
				{"escape-partial", true, room.partial, room.partialTargets},
				{"escape-complete", true, allDeposited, []float32{1, 1}},
			} {
				state := map[string]any{"scene": room.scene, "phase": "travel",
					"crystalCollected": step.crystal, "delivered": step.delivered}
				commands, err := lostToLightPopulation(state, false)
				if err != nil {
					t.Fatal(err)
				}
				ctx, cancel := context.WithTimeout(t.Context(), time.Second)
				done := make(chan error, 1)
				go func() { done <- activity.projectStoryCommands(ctx, step.id, commands) }()
				batch := nextStoryBatch(t, ctx, session)
				if err := finishStoryBatch(session, batch); err != nil {
					cancel()
					t.Fatal(err)
				}
				if err := <-done; err != nil {
					cancel()
					t.Fatal(err)
				}
				if receipt := batch.messages[0].missionPublication; receipt == nil || !receipt.written.Load() || !activity.storyApplied[step.id] {
					cancel()
					t.Fatal("door targets were not acknowledged through the serving write", step.id)
				}
				for i, name := range room.names {
					sensor, err := scene.sensorNamed(fmt.Sprintf("%08x", room.registry), name, 22)
					if err != nil {
						cancel()
						t.Fatal(err)
					}
					key, err := sensor.sensorKey()
					if err != nil {
						cancel()
						t.Fatal(err)
					}
					authority, ok := core.MissionAuthority[key].(DeviceControllerState)
					if !ok || authority.Channels[0].Target != step.targets[i] {
						cancel()
						t.Fatal("inbound/return/deposit door publication", step.id, name, authority)
					}
				}
				cancel()
			}
		})
	}
}
