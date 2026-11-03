package bap

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"reflect"
	"strconv"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

type regicideSourceFixture struct {
	Source []struct {
		Tag, SHA256 string
		RawHex      string `json:"raw_hex"`
		Size        int
	} `json:"source"`
	Squads []struct {
		Map                 int32
		Registry, Name, Tag string
		Index               int
		Members             []struct {
			Offset   int
			NameHash string `json:"name_hash"`
			Tiers    [3][]struct {
				Template string
				Offset   int
			}
		}
	}
	Routing []struct {
		Registry, Name, Tag string
		Root                int
		Selectors           []string
		Policies            []struct{ Selector, Row int }
	}
	ActorProofs []struct {
		Actor, Tag string
		MemberHash string `json:"member_hash"`
		CombatHash string `json:"combat_hash"`
		Fields     []struct {
			Offset       int
			CombatOffset int `json:"combat_offset"`
		}
	} `json:"actor_proofs"`
}

func regicideFixture(t *testing.T) (regicideSourceFixture, map[string][]byte) {
	t.Helper()
	data, err := os.ReadFile("testdata/regicide-source-contract.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture regicideSourceFixture
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	if len(fixture.Source) != 81 || len(fixture.Squads) != 59 {
		t.Fatal("finite source fixture changed scope")
	}
	raw := make(map[string][]byte)
	for _, source := range fixture.Source {
		blob, err := hex.DecodeString(source.RawHex)
		if err != nil || len(blob) != source.Size || fmt.Sprintf("%x", sha256.Sum256(blob)) != source.SHA256 {
			t.Fatal("source hash mismatch", source.Tag, err)
		}
		raw[source.Tag] = blob
	}
	return fixture, raw
}

func regicideSourceWord(t *testing.T, raw map[string][]byte, tag string, offset int) uint32 {
	t.Helper()
	data := raw[tag]
	if offset < 0 || offset+4 > len(data) {
		t.Fatal("source field outside qualified bytes", tag, offset)
	}
	return binary.BigEndian.Uint32(data[offset:])
}

func TestRegicideServingTemplatesRoutingAndThreeUniqueActorsMatchRaw(t *testing.T) {
	fixture, raw := regicideFixture(t)
	d := regicideDefinition()
	if d.Global.ActivityIndex != 270 || d.Global.ActivityIdentifier != "mission_topknot" || d.MissionLevel != 34 ||
		d.Global.PrimaryChecksum != regicideSourceWord(t, raw, "8127003a", 8) ||
		d.Global.WorldChecksum != regicideSourceWord(t, raw, "8127003a", 12) ||
		d.Global.BubbleCount != int32(regicideSourceWord(t, raw, "8127003a", 0x34)) {
		t.Fatal("normal identity or checksum header lane mismatch")
	}
	for _, squad := range fixture.Squads {
		scene, err := destinationPackageScene("regicide", squad.Map*8)
		if err != nil {
			t.Fatal(err)
		}
		registry, err := strconv.ParseUint(squad.Registry, 16, 32)
		if err != nil {
			t.Fatal(err)
		}
		loaded, err := missionSquadMembers("regicide", scene, uint32(registry), squad.Name)
		if err != nil || len(loaded) != len(squad.Members) {
			t.Fatal("actual loaded candidate categories differ", squad.Name, err)
		}
		for memberIndex, member := range squad.Members {
			if loaded[memberIndex].NameHash != member.NameHash ||
				fmt.Sprintf("%08x", regicideSourceWord(t, raw, squad.Tag, member.Offset)) != member.NameHash {
				t.Fatal("member hash differs from raw category", squad.Name)
			}
			for tier, templates := range member.Tiers {
				if len(loaded[memberIndex].Alternatives[tier]) != len(templates) {
					t.Fatal("serving dropped a tier alternative", squad.Name, tier)
				}
				for i, template := range templates {
					if regicideSourceWord(t, raw, squad.Tag, template.Offset-4) != 0x80800406 ||
						regicideSourceWord(t, raw, squad.Tag, template.Offset+8) != 0x80800906 ||
						fmt.Sprintf("%08x", regicideSourceWord(t, raw, squad.Tag, template.Offset)) != template.Template ||
						loaded[memberIndex].Alternatives[tier][i] != template.Template {
						t.Fatal("normalized serving entity is not the typed placement's template", squad.Name, tier, i)
					}
				}
			}
		}
	}
	for _, encounter := range regicideEncounters {
		for _, group := range encounter.Groups {
			matched := false
			for _, routing := range fixture.Routing {
				if routing.Registry != fmt.Sprintf("%08x", encounter.Registry) || routing.Name != encounter.Objective {
					continue
				}
				if group.Attachment < 0 || int(group.Attachment) >= len(routing.Policies) ||
					routing.Policies[group.Attachment].Selector != int(group.Selector) {
					t.Fatal("selector was confused with attachment row", group.Name)
				}
				field := routing.Root + 0x4c
				count := regicideSourceWord(t, raw, routing.Tag, field)
				pointer := field + 4
				header := pointer + int(int32(regicideSourceWord(t, raw, routing.Tag, pointer)))
				if count != uint32(len(routing.Policies)) ||
					regicideSourceWord(t, raw, routing.Tag, header-4) != 0x80800184 ||
					regicideSourceWord(t, raw, routing.Tag, header+4) != 0x8080050b ||
					regicideSourceWord(t, raw, routing.Tag, header+16+int(group.Attachment)*28+12) != uint32(group.Selector) {
					t.Fatal("AI routing is not the independent typed raw row", group.Name)
				}
				matched = true
			}
			if !matched {
				t.Fatal("missing independently qualified AI objective", group.Name)
			}
		}
	}
	resolved, err := regicideSpec().resolve()
	if err != nil {
		t.Fatal(err)
	}
	for _, actor := range regicideActors {
		proofFound := false
		for _, proof := range fixture.ActorProofs {
			if proof.Actor != actor.ID {
				continue
			}
			proofFound = true
			if proof.MemberHash != fmt.Sprintf("%08x", actor.Member) || proof.CombatHash != fmt.Sprintf("%08x", actor.Combatant) || len(proof.Fields) != 3 {
				t.Fatal("fixed actor is not one unique member across all three tiers", actor.ID)
			}
			for _, field := range proof.Fields {
				if regicideSourceWord(t, raw, proof.Tag, field.Offset-4) != 0x80801333 ||
					regicideSourceWord(t, raw, proof.Tag, field.CombatOffset) != actor.Combatant {
					t.Fatal("combat identity is not the typed raw AI initializer", actor.ID)
				}
			}
		}
		if !proofFound {
			t.Fatal("fixed actor lacks its independent raw proof", actor.ID)
		}
		found := false
		for _, binding := range resolved[actor.Current].bindings {
			if binding.ID == actor.ID {
				found = true
				if binding.MemberNameHash != actor.Member || binding.CombatantHash != actor.Combatant || !binding.RequireDeathWitness {
					t.Fatal("unique boss source join differs", actor.ID, binding)
				}
			}
		}
		if !found {
			t.Fatal("missing fixed boss binding", actor.ID)
		}
	}
}

func TestRegicidePopulationRequiresCurrentPhaseAndNeverDuplicatesFixedBosses(t *testing.T) {
	for _, row := range []struct {
		scene, phase string
		bosses       int
		quota        int
		released     bool
	}{{"mausoleum", "wall-portal", 0, 5, false}, {"asylum", "tower-approach", 0, 0, false},
		{"asylum", "asylum", 0, 11, false}, {"asylum", "henchmen", 1, 2, false},
		{"asylum", "henchmen", 2, 2, true}, {"altar", "oryx", 1, 6, false}} {
		t.Run(row.phase, func(t *testing.T) {
			commands, err := regicidePopulation(map[string]any{"scene": row.scene, "phase": row.phase, "baxxReleased": row.released}, false)
			if err != nil {
				t.Fatal(err)
			}
			bosses, quota := 0, 0
			for _, command := range commands {
				if actor, ok := command.State.(ActorSensorState); ok && actor.Enabled {
					bosses++
				}
				if squad, ok := command.State.(SquadSensorState); ok && squad.DesiredMemberCounts != nil {
					for _, count := range *squad.DesiredMemberCounts {
						quota += int(count)
						for _, actor := range regicideActors {
							if command.Name == actor.Squad && count != 0 {
								t.Fatal("fixed boss also has dynamic population demand", actor.ID)
							}
						}
					}
				}
			}
			if bosses != row.bosses || quota != row.quota {
				t.Fatal("finite phase demand differs", bosses, quota, row)
			}
		})
	}
	commands, err := regicidePopulation(map[string]any{"scene": "asylum", "phase": "henchmen",
		"henchmenDead": map[string]any{"taaun": true}}, false)
	if err != nil {
		t.Fatal(err)
	}
	for _, command := range commands {
		if command.Name == "gladiator_squad__gladiator" && command.State.(ActorSensorState).Enabled {
			t.Fatal("an already earned Ta'aun death was respawned while waiting for Baxx")
		}
	}
}

func TestRegicidePortalAndBossKeepOwnDeclaredWarpEndpoints(t *testing.T) {
	for _, row := range []struct {
		scene, phase string
		current      int32
		objects      int
	}{{"asylum", "tower-portal", 136, 5}, {"altar", "oryx", 104, 6}} {
		t.Run(row.phase, func(t *testing.T) {
			scene, err := destinationPackageScene("regicide", row.current)
			if err != nil {
				t.Fatal(err)
			}
			commands, err := regicidePopulation(map[string]any{"scene": row.scene, "phase": row.phase}, false)
			if err != nil {
				t.Fatal(err)
			}
			objects := 0
			for _, command := range commands {
				state, ok := command.State.(ObjectInitialState)
				if !ok || !state.Enabled {
					continue
				}
				if _, err := scene.sensorNamed(fmt.Sprintf("%08x", command.Registry), command.Name, 4); err != nil {
					t.Fatal("warp object is not an owned source binding", err)
				}
				if len(command.DeviceTargets) != 0 {
					t.Fatal("wrapper activation invented a motion channel")
				}
				objects++
			}
			if objects != row.objects {
				t.Fatal("portal/boss omitted a declared endpoint wrapper", objects)
			}
		})
	}
}

func TestRegicideAllTwentyColdConstructorsOwnMapAndDisarmFutureInputs(t *testing.T) {
	for _, sceneDefinition := range regicideSpec().Scenes {
		t.Run(sceneDefinition.ID, func(t *testing.T) {
			d := regicideDefinition()
			scene, err := destinationPackageScene(d.Catalog, sceneDefinition.Index)
			if err != nil {
				t.Fatal(err)
			}
			core := &selectedAccountCore{Catalog: d.Catalog, Selection: regicideSelection, Definition: d.Global, Role: SelectedAccountPrimaryStream}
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
					if err != nil || decoded.Phase != ActivityLifetimeInitial || decoded.MapBubble != scene.MapBubble {
						t.Fatal("cold whole lifetime borrowed startup map", decoded, err)
					}
				}
				if actor, ok := value.(ActorSensorState); ok && actor.Enabled {
					t.Fatal("boss allocated before fresh Started", key)
				}
				if trigger, ok := value.(TriggerInitialState); ok && trigger.Enabled {
					t.Fatal("future approach armed cold", key)
				}
				if squad, ok := value.(SquadSensorState); ok && squad.DesiredMemberCounts != nil {
					for _, count := range *squad.DesiredMemberCounts {
						if count != 0 {
							t.Fatal("cold population demand is positive", key)
						}
					}
				}
			}
			if !lifeFound {
				t.Fatal("cold scene omitted its own lifetime")
			}
			if err := d.Mission.InitializeScene(core, scene); err != nil || !reflect.DeepEqual(before, core.MissionAuthority) {
				t.Fatal("duplicate constructor mutated cold authority", err)
			}
		})
	}
}

func TestRegicideFreshAuthenticatedCurrentReadyOnlyThenStarted(t *testing.T) {
	main := newPeerPublicationSession(t, NewRegistry(), nil, t.Name())
	main.outbound = make(chan outboundBatch, 8)
	startTriggerAdmissionWriter(t, main)
	if _, err := main.resourceActivity.selectActivity(regicideSelection); err != nil {
		t.Fatal(err)
	}
	if err := main.selectMissionInstance(t.Context(), true, 1, regicideSelection); err != nil {
		t.Fatal(err)
	}
	activity := main.missionInstance()
	primary, join := admitTriggerReporter(t, main, "regicide-primary", 270)
	runTriggerAdmissionRequest(t, primary, NewSelectedAccountRequest(primary.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
	core := primary.selectedCore
	assertCold := func() {
		t.Helper()
		if core.Story.Started || activity.game.Snapshot().State["ready"] == true {
			t.Fatal("startup became ready before fresh Started")
		}
	}
	assertCold()
	var current SchemaBitWriter
	current.WriteBit(true)
	writeWorldDelta(&current, worldAuthority{Current: &worldReference{bubbleReference: bubbleReference{
		Ordinal: 8, Index: 8, Hash: EmptyDefinitionHash, Kind: 1, Mode: 0}}})
	runTriggerAdmissionRequest(t, primary, NewSelectedAccountRequest(primary.serviceToken, SAClientAuthoritativeDataUpdate, current.Bytes(), 0))
	assertCold()
	player := core.primaryPlayerSensorKey()
	runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, player, 1, 1, true, false))
	assertCold()
	runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, player, 1, 2, true, true))
	snapshot := activity.game.Snapshot()
	if !core.Published || !core.ClientSceneInitialized || !core.Story.Started || !core.Startup.Complete ||
		snapshot.State["ready"] != true || snapshot.State["scene"] != "hull" || snapshot.State["phase"] != "wall-approach" || len(snapshot.Pending) != 0 {
		t.Fatal("actual leased constructor/current/readiness order failed", snapshot)
	}
	for _, value := range core.MissionAuthority {
		if life, ok := value.(ActivityLifetimeState); ok && life.MapBubble != 1 {
			t.Fatal("playing initial lifetime borrowed the distant objective's map", life)
		}
	}
	runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, player, 1, 3, true, true))
	if !reflect.DeepEqual(snapshot.State, activity.game.Snapshot().State) {
		t.Fatal("duplicate Started changed progress")
	}
}

func TestRegicideDoorServingWaitsWholeWriteAndRetriesIdenticalAuthority(t *testing.T) {
	for _, door := range regicideDevices {
		t.Run(door.Name, func(t *testing.T) {
			d := regicideDefinition()
			scene, err := destinationPackageScene(d.Catalog, door.Current)
			if err != nil {
				t.Fatal(err)
			}
			core := &selectedAccountCore{Catalog: d.Catalog, Selection: regicideSelection, Definition: d.Global, Role: SelectedAccountPrimaryStream}
			if err := d.Mission.InitializeScene(core, scene); err != nil {
				t.Fatal(err)
			}
			controller, err := scene.sensorNamed(fmt.Sprintf("%08x", door.Registry), door.Name, 22)
			if err != nil {
				t.Fatal(err)
			}
			key, _ := controller.sensorKey()
			prior := core.MissionAuthority[key].(DeviceControllerState)
			prior.Channels[1] = DeviceControllerChannel{Target: .25, Revision: 7}
			prior.Channels[2] = DeviceControllerChannel{Target: .75, Revision: 9}
			core.MissionAuthority[key] = prior
			activity := &activityInstance{kind: d.Kind}
			connection := &storyPartialWriteConn{fail: true}
			session := &Session{selectedCore: core, selectedCoreOwned: true, activity: activity,
				restorationSocket: 1, outbound: make(chan outboundBatch, 1), conn: connection,
				cryptoReady: true, crypto: newSessionCryptoFromPlaintext(sessionPlaintext())}
			activity.sockets[0] = session
			ctx, cancel := context.WithTimeout(t.Context(), time.Second)
			defer cancel()
			done := make(chan error, 1)
			command := regicideDevice(door, true)
			go func() { done <- activity.projectStoryCommands(ctx, "door", []storySensorCommand{command}) }()
			failed := nextStoryBatch(t, ctx, session)
			receipt := failed.messages[0].missionPublication
			if receipt == nil || receipt.written.Load() || activity.storyApplied["door"] {
				t.Fatal("staged intent counted as delivered")
			}
			if err := finishStoryBatch(session, failed); err == nil {
				t.Fatal("partial write accepted")
			}
			if err := <-done; err == nil || receipt.written.Load() || activity.storyApplied["door"] {
				t.Fatal("failed write committed door", err)
			}
			connection.fail = false
			go func() { done <- activity.projectStoryCommands(ctx, "door", []storySensorCommand{command}) }()
			retry := nextStoryBatch(t, ctx, session)
			if !reflect.DeepEqual(failed.messages[0].payload, retry.messages[0].payload) {
				t.Fatal("retry changed frozen bytes")
			}
			if err := finishStoryBatch(session, retry); err != nil {
				t.Fatal(err)
			}
			if err := <-done; err != nil || !receipt.written.Load() || !activity.storyApplied["door"] {
				t.Fatal("whole write was not acknowledged", err)
			}
			after := core.MissionAuthority[key].(DeviceControllerState)
			if after.Channels[0].Target != 1 || after.Channels[0].Revision != prior.Channels[0].Revision+1 ||
				after.Channels[1] != prior.Channels[1] || after.Channels[2] != prior.Channels[2] {
				t.Fatal("motion erased unrelated channels", after)
			}
			if err := activity.projectStoryCommands(ctx, "door", []storySensorCommand{command}); err != nil || len(session.outbound) != 0 ||
				!reflect.DeepEqual(after, core.MissionAuthority[key]) {
				t.Fatal("duplicate delivered motion advanced revision", err)
			}
		})
	}
}

func TestRegicideNamedLoadsMatchIndependentDestinationNames(t *testing.T) {
	data, err := os.ReadFile("testdata/regicide-map-roles.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Source []struct {
			Tag, SHA256 string
			Size        int
			RawHex      string `json:"raw_hex"`
		}
		Roles []struct {
			Scene, Label        string
			Current, Map, State int32
			MapTag              string `json:"map_tag"`
			MapTagOffset        int    `json:"map_tag_offset"`
			NameHash            string `json:"name_hash"`
			NameHashOffset      int    `json:"name_hash_offset"`
			MapIndexOffset      int    `json:"map_index_offset"`
			LabelParts          []struct {
				Hex   string
				Shift uint16
			} `json:"label_parts"`
		}
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	raw := make(map[string][]byte)
	for _, source := range fixture.Source {
		blob, err := hex.DecodeString(source.RawHex)
		if err != nil || len(blob) != source.Size || fmt.Sprintf("%x", sha256.Sum256(blob)) != source.SHA256 {
			t.Fatal("independent destination source mismatch", source.Tag, err)
		}
		raw[source.Tag] = blob
	}
	resolved, err := regicideSpec().resolve()
	if err != nil {
		t.Fatal(err)
	}
	if len(fixture.Roles) != 6 || resolved[0].ID != "founts" || resolved[144].ID != "transept" {
		t.Fatal("Founts and Transept scene identities were confused")
	}
	for _, role := range fixture.Roles {
		t.Run(role.Scene, func(t *testing.T) {
			if role.Current != role.Map*8+role.State || resolved[role.Current].ID != role.Scene ||
				regicideCurrent(map[string]any{"scene": role.Scene}) != role.Current ||
				regicideSourceWord(t, raw, "8128e009", role.MapIndexOffset) != uint32(role.Map) ||
				fmt.Sprintf("%08x", regicideSourceWord(t, raw, "8128e009", role.NameHashOffset)) != role.NameHash ||
				fmt.Sprintf("%08x", regicideSourceWord(t, raw, "8128e008", role.MapTagOffset)) != role.MapTag {
				t.Fatal("named scene does not match retained destination/name rows", role)
			}
			commands, err := regicideObjective("tower", map[string]any{"scene": role.Scene})
			if err != nil {
				t.Fatal(err)
			}
			var lifetimes int
			for _, command := range commands {
				life, ok := command.State.(ActivityLifetimeState)
				if !ok {
					continue
				}
				lifetimes++
				body, err := life.record(false)
				if err != nil {
					t.Fatal(err)
				}
				decoded, err := readActivityLifetimeRecord(body)
				if err != nil || decoded.MapBubble != role.Map || decoded.Phase != ActivityLifetimePlaying ||
					decoded.PhaseIndex != 2 || decoded.PhaseHash != regicidePhases[2] {
					t.Fatal("restored whole lifetime disagrees with independent named map", role, decoded, err)
				}
			}
			if lifetimes != 1 {
				t.Fatal("named restore omitted its one complete current-map lifetime")
			}
			var label []byte
			for _, part := range role.LabelParts {
				encoded, err := hex.DecodeString(part.Hex)
				if err != nil {
					t.Fatal(err)
				}
				// These six bank labels are ASCII. The retained native string
				// codec shifts the final byte of each encoded character.
				for _, value := range encoded {
					label = append(label, byte(uint16(value)+part.Shift))
				}
			}
			label = bytes.TrimRight(label, "\x00")
			if string(label) != role.Label {
				t.Fatal("localized raw label differs", string(label), role.Label)
			}
		})
	}
	// The Founts' independently declared player roster remains an initializer
	// source, not a claimed native floor or captured portal insertion.
	if regicideSourceWord(t, raw, "8128e01d", 32) != 0x80aad893 ||
		regicideSourceWord(t, raw, "8128e01d", 160) != 0x808003de ||
		regicideSourceWord(t, raw, "8128e01d", 172) != 0x8128e03b ||
		regicideSourceWord(t, raw, "8128e03b", 64) != 0xdcb8a988 {
		t.Fatal("Founts player-source placement is not the qualified typed roster")
	}
	definition := regicideDefinition()
	if len(definition.Mission.Cinematics) != 1 || definition.Mission.Cinematics[0].Scene.Index != 105 ||
		resolved[105].ID != "outro" || resolved[104].ID != "altar" {
		t.Fatal("outro borrowed another map instead of Altar state1")
	}
}

func TestRegicideEarnedWallLoadZeroWaitsWholeWriteAndNativeArrival(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	main := newPeerPublicationSession(t, NewRegistry(), nil, t.Name())
	if _, err := main.resourceActivity.selectActivity(regicideSelection); err != nil {
		t.Fatal(err)
	}
	activity := &activityInstance{kind: "regicide", id: t.Name(), storyApplied: map[string]bool{
		"encounter.activate/restore/earned-wall": true,
	}}
	main.activity = activity
	primary, request := admitGeneratedMissionForTest(t, main, "primary", regicideSelection)
	if err := primary.attachGeneratedMission(activity.kind); err != nil {
		t.Fatal(err)
	}
	if _, err := primary.publishSelectedAccountCore(request); err != nil {
		t.Fatal(err)
	}
	primary.towerBubble.current = &bubbleReference{Index: 152, Hash: EmptyDefinitionHash}
	primary.conn, primary.cryptoReady, primary.crypto = &storyPartialWriteConn{fail: true}, true, newSessionCryptoFromPlaintext(sessionPlaintext())
	primary.outbound = make(chan outboundBatch, 1)
	definition := regicideDefinition()
	command := game.Command{ID: "earned-wall", Type: "encounter.activate", Objective: "restore"}
	state := map[string]any{"scene": "mausoleum", "phase": "tower-approach", "wallPortalEntered": true}
	done := make(chan error, 1)
	go func() { done <- definition.Mission.Project(ctx, activity, command, state) }()
	failed := nextStoryBatch(t, ctx, primary)
	first := feedbackBatchRows(t, failed)
	if len(first) != 2 || first[0].RowKind != SAGlobalActivityState || first[1].RowKind != SAReplicateMembership {
		t.Fatal("earned portal omitted the whole global/membership load pair")
	}
	membership, ok := decodeTowerMembership(first[1].Body)
	if !ok {
		t.Fatal("invalid membership load publication")
	}
	load, err := ParseMembershipLoadState(membership.Load)
	if err != nil || load.GoalPhase != 2 || load.Goal.Index != 0 || load.Goal.Hash != EmptyDefinitionHash ||
		primary.selectedCore.Globals.ReferenceIndex != 0 {
		t.Fatal("Founts zero index was omitted or replaced by Transept", load, err)
	}
	if err := finishStoryBatch(primary, failed); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	if err := waitStartupDelivery(t, ctx, done); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	if primary.towerBubble.current.Index != 152 || activity.storyApplied["mission-load/earned-wall"] || len(activity.storyPending) != 1 {
		t.Fatal("failed write fabricated Founts arrival or lost the frozen retry")
	}
	primary.conn = &storyPartialWriteConn{}
	go func() { done <- definition.Mission.Project(ctx, activity, command, state) }()
	retried := nextStoryBatch(t, ctx, primary)
	rows := feedbackBatchRows(t, retried)
	if len(rows) != len(first) {
		t.Fatal("retry changed the transaction width")
	}
	for index := range first {
		if !bytes.Equal(first[index].Body, rows[index].Body) || first[index].Context != rows[index].Context {
			t.Fatal("retry regenerated the zero-index load pair")
		}
	}
	if err := finishStoryBatch(primary, retried); err != nil {
		t.Fatal(err)
	}
	if err := waitStartupDelivery(t, ctx, done); err != nil {
		t.Fatal(err)
	}
	if primary.towerBubble.current.Index != 152 || !activity.storyApplied["mission-load/earned-wall"] {
		t.Fatal("delivery was mistaken for native arrival")
	}
	if err := definition.Mission.Project(ctx, activity, command, state); err != nil || len(primary.outbound) != 0 || len(activity.storyPending) != 0 {
		t.Fatal("delivered portal load was repeated", err)
	}
}

func TestRegicidePopulationCurrentUsesEveryCanonicalScene(t *testing.T) {
	for _, scene := range regicideSpec().Scenes {
		if got := regicideCurrent(map[string]any{"scene": scene.ID}); got != scene.Index {
			t.Fatal("population alias differs from canonical admission scene", scene.ID, got, scene.Index)
		}
	}
	for _, invalid := range []any{"", "founts144", "unknown", float64(0), nil} {
		if got := regicideCurrent(map[string]any{"scene": invalid}); got != -1 {
			t.Fatal("unknown scene acquired a population map", invalid, got)
		}
	}
}
