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
	"maps"
	"os"
	"reflect"
	"strconv"
	"testing"
	"time"
)

type wolvesSourceFixture struct {
	Source []struct {
		Tag, SHA256 string
		RawHex      string `json:"raw_hex"`
		Size        int
	}
	Squads []struct {
		Map                 int32
		Registry, Name, Tag string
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
		Policies            []struct{ Selector, Row int }
	}
	ActorProofs []struct {
		Name, Tag          string
		ConfigTag          string `json:"config_tag"`
		Descriptor, Parent int
		MemberHash         string `json:"member_hash"`
		CombatHash         string `json:"combat_hash"`
		Fields             []struct {
			Offset                       int
			CombatOffset                 int `json:"combat_offset"`
			Entity, Component, Interface string
			ComponentField               int `json:"component_field"`
			InterfaceField               int `json:"interface_field"`
		}
	} `json:"actor_proofs"`
	Oracles []struct {
		Name, Tag, Template, Token string
		Index, Root                int
		TemplateOffset             int `json:"template_offset"`
	}
}

func wolvesFixture(t *testing.T) (wolvesSourceFixture, map[string][]byte) {
	t.Helper()
	data, err := os.ReadFile("testdata/wolves-gambit-source-contract.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture wolvesSourceFixture
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	if len(fixture.Source) != 146 || len(fixture.Squads) != 35 || len(fixture.ActorProofs) != 4 || len(fixture.Oracles) != 6 {
		t.Fatal("finite independently registered source scope changed")
	}
	raw := map[string][]byte{}
	for _, row := range fixture.Source {
		blob, err := hex.DecodeString(row.RawHex)
		if err != nil || len(blob) != row.Size || fmt.Sprintf("%x", sha256.Sum256(blob)) != row.SHA256 {
			t.Fatal("raw source pin", row.Tag, err)
		}
		raw[row.Tag] = blob
	}
	return fixture, raw
}

func wolvesWord(t *testing.T, raw map[string][]byte, tag string, offset int) uint32 {
	t.Helper()
	blob := raw[tag]
	if offset < 0 || offset+4 > len(blob) {
		t.Fatal("field outside qualified source", tag, offset)
	}
	return binary.BigEndian.Uint32(blob[offset:])
}

func TestWolvesGambitInstalledHeadersTemplatesAndBaseAIJoin(t *testing.T) {
	fixture, raw := wolvesFixture(t)
	d := wolvesGambitDefinition()
	if d.Global.ActivityIndex != 220 || d.Global.ActivityIdentifier != "quest_safari" || d.MissionLevel != 22 ||
		wolvesGambitSelection.ActivityHash != 0xd5230014 || wolvesGambitSelection.ActivityType != directorActivityTypeStory ||
		d.Global.PrimaryChecksum != wolvesWord(t, raw, "80fe00cd", 8) || d.Global.WorldChecksum != wolvesWord(t, raw, "80fe00cd", 12) ||
		d.Global.BubbleCount != int32(wolvesWord(t, raw, "80fe00cd", 0x34)) {
		t.Fatal("ordinary identity or native checksum lane")
	}
	for i, phase := range wolvesGambitPhases {
		if phase != wolvesWord(t, raw, "80fe00cd", 0xa40+i*8) {
			t.Fatal("source phase ordering", i)
		}
	}
	for _, squad := range fixture.Squads {
		scene, err := destinationPackageScene(d.Catalog, squad.Map*8)
		if err != nil {
			t.Fatal(err)
		}
		registry, err := strconv.ParseUint(squad.Registry, 16, 32)
		if err != nil {
			t.Fatal(err)
		}
		loaded, err := missionSquadMembers(d.Catalog, scene, uint32(registry), squad.Name)
		if err != nil || len(loaded) != len(squad.Members) {
			t.Fatal("loaded categories", squad.Name, err)
		}
		for i, member := range squad.Members {
			if loaded[i].NameHash != fmt.Sprintf("%08x", wolvesWord(t, raw, squad.Tag, member.Offset)) {
				t.Fatal("category hash", squad.Name)
			}
			for tier, templates := range member.Tiers {
				if len(loaded[i].Alternatives[tier]) != len(templates) {
					t.Fatal("dropped source alternative", squad.Name, tier)
				}
				for j, template := range templates {
					if wolvesWord(t, raw, squad.Tag, template.Offset-4) != 0x80800406 || wolvesWord(t, raw, squad.Tag, template.Offset+8) != 0x80800906 ||
						loaded[i].Alternatives[tier][j] != fmt.Sprintf("%08x", wolvesWord(t, raw, squad.Tag, template.Offset)) || loaded[i].Alternatives[tier][j] != template.Template {
						t.Fatal("serving entity is not typed source placement", squad.Name, tier, j)
					}
				}
			}
		}
	}
	resolved, err := wolvesGambitSpec().resolve()
	if err != nil {
		t.Fatal(err)
	}
	for _, actor := range wolvesGambitActors {
		found := false
		for _, proof := range fixture.ActorProofs {
			if proof.Name != actor.Name {
				continue
			}
			found = true
			if proof.CombatHash != fmt.Sprintf("%08x", actor.Combatant) || proof.MemberHash != fmt.Sprintf("%08x", actor.Member) || len(proof.Fields) != 3 {
				t.Fatal("fixed actor source identity", actor.ID)
			}
			if wolvesWord(t, raw, proof.ConfigTag, proof.Descriptor+52) != actor.Member ||
				wolvesWord(t, raw, proof.ConfigTag, proof.Descriptor+68) != wolvesVault ||
				wolvesWord(t, raw, proof.ConfigTag, proof.Descriptor+72) != uint32(1<<24|actor.SquadIndex) {
				t.Fatal("fixed controller parent/member source", actor.ID)
			}
			for _, field := range proof.Fields {
				if wolvesWord(t, raw, proof.Tag, field.Offset-4) != 0x80801333 || wolvesWord(t, raw, proof.Tag, field.CombatOffset) != EmptyDefinitionHash ||
					fmt.Sprintf("%08x", wolvesWord(t, raw, field.Entity, field.ComponentField)) != field.Component ||
					fmt.Sprintf("%08x", wolvesWord(t, raw, field.Component, field.InterfaceField)) != field.Interface ||
					wolvesWord(t, raw, field.Interface, 4) != actor.Combatant {
					t.Fatal("base-AI fallback was confused with empty or quest identity", actor.ID)
				}
			}
		}
		if !found {
			t.Fatal("missing fixed source proof", actor.ID)
		}
		binding := resolved[128].bindings[StorySensorKey{wolvesVault, 2, actor.SquadIndex + 1}]
		if binding.CombatantHash != actor.Combatant || binding.MemberNameHash != actor.Member || !binding.RequireDeathWitness {
			t.Fatal("fixed source binding", actor.ID)
		}
	}
	if len(resolved[128].actorCohorts) != 1 || len(resolved[128].actorCohorts[0].Actors) != 2 {
		t.Fatal("repeated pair not finite")
	}
	for _, oracle := range fixture.Oracles {
		if oracle.Token != "811c9dc5" || wolvesWord(t, raw, oracle.Tag, oracle.TemplateOffset) != 0x80fe659f ||
			wolvesWord(t, raw, oracle.Tag, oracle.TemplateOffset+8) != 0x80800906 {
			t.Fatal("Oracle source wrapper/token", oracle.Name)
		}
	}
}

func TestWolvesGambitFiniteRoutesCountsAndNoDynamicFixedDuplication(t *testing.T) {
	fixture, raw := wolvesFixture(t)
	for _, encounter := range wolvesGambitEncounters {
		for _, group := range encounter.Groups {
			categoryFound, routeFound := false, false
			for _, squad := range fixture.Squads {
				if squad.Name != group.Name {
					continue
				}
				categoryFound = true
				if len(squad.Members) != len(group.Counts) {
					t.Fatal("source category width", group.Name)
				}
				for _, count := range group.Counts {
					if count != 1 {
						t.Fatal("finite reconstruction changed", group.Name)
					}
				}
			}
			for _, route := range fixture.Routing {
				if route.Name != encounter.Objective {
					continue
				}
				row := int(group.Attachment)
				if row < 0 || row >= len(route.Policies) || int(group.Selector) != route.Policies[row].Selector {
					t.Fatal("AI selector/attachment distinction", group.Name)
				}
				pointer := route.Root + 0x50
				header := pointer + int(int32(wolvesWord(t, raw, route.Tag, pointer)))
				if wolvesWord(t, raw, route.Tag, header+4) != 0x8080050b || wolvesWord(t, raw, route.Tag, header+16+row*28+12) != uint32(group.Selector) {
					t.Fatal("AI route not source row", group.Name)
				}
				routeFound = true
			}
			if !categoryFound || !routeFound {
				t.Fatal("missing independent category or route", group.Name)
			}
		}
	}
	for _, phase := range []string{"opening", "oracle-approach", "oracles", "finale", "mission_complete"} {
		commands, err := wolvesGambitPopulation(map[string]any{"scene": "vault", "phase": phase}, false)
		if err != nil {
			t.Fatal(phase, err)
		}
		actors, oracles := 0, 0
		for _, command := range commands {
			if actor, ok := command.State.(ActorSensorState); ok && actor.Enabled {
				actors++
			}
			if object, ok := command.State.(ObjectInitialState); ok && object.Enabled {
				oracles++
				if len(object.Arguments) != 1 || !object.Arguments[0].ReportBoundEntity {
					t.Fatal("unrequested Oracle getter")
				}
			}
			if squad, ok := command.State.(SquadSensorState); ok && squad.DesiredMemberCounts != nil {
				for _, actor := range wolvesGambitActors {
					if command.Name == actor.Squad {
						for _, count := range *squad.DesiredMemberCounts {
							if count != 0 {
								t.Fatal("fixed actor duplicated", actor.ID)
							}
						}
					}
				}
			}
		}
		wantActors, wantOracles := 0, 0
		if phase == "finale" {
			wantActors = 3
		}
		if phase == "oracles" {
			wantOracles = 6
		}
		if actors != wantActors || oracles != wantOracles {
			t.Fatal("future or missing authority", phase, actors, oracles)
		}
	}
}

func TestWolvesGambitLowerRetryAndOracleCombatNeverRepublishUpperObjective(t *testing.T) {
	for _, phase := range []string{"oracle-approach", "oracles"} {
		commands, err := wolvesGambitObjective(map[string]any{"scene": "vault", "phase": phase})
		if err != nil {
			t.Fatal(err)
		}
		active := ""
		for _, command := range commands {
			if objective, ok := command.State.(PlayerObjectiveState); ok && objective.Phase == 3 {
				if active != "" {
					t.Fatal("multiple active narrative targets")
				}
				active = command.Name
			}
		}
		want := ""
		if phase == "oracle-approach" {
			want = "phase_raid_bridge.trough_trigger_volume_objective._player_objective"
		}
		if active != want {
			t.Fatal("Oracle phase pointed upstairs or published a future objective", phase, active)
		}
	}
}

func TestWolvesGambitEveryColdScenePublishesItsOwnMapWithoutFutureActors(t *testing.T) {
	d := wolvesGambitDefinition()
	for _, declared := range wolvesGambitSpec().Scenes {
		t.Run(declared.ID, func(t *testing.T) {
			scene, err := destinationPackageScene(d.Catalog, declared.Index)
			if err != nil {
				t.Fatal(err)
			}
			core := &selectedAccountCore{Catalog: d.Catalog, Selection: wolvesGambitSelection, Definition: d.Global, Role: SelectedAccountPrimaryStream}
			if err := d.Mission.InitializeScene(core, scene); err != nil {
				t.Fatal(err)
			}
			life, ok := core.MissionAuthority[StorySensorKey{wolvesCommon, 16, 3}].(ActivityLifetimeState)
			if !ok || life.Phase != ActivityLifetimeInitial || life.MapBubble != scene.MapBubble {
				t.Fatal("cold declared map/lifetime", life)
			}
			for key, state := range core.MissionAuthority {
				if actor, ok := state.(ActorSensorState); ok && actor.Enabled {
					t.Fatal("future actor", key)
				}
				if trigger, ok := state.(TriggerInitialState); ok && trigger.Enabled {
					t.Fatal("early trigger", key)
				}
				if object, ok := state.(ObjectInitialState); ok && key.Key == wolvesVault && object.Enabled {
					t.Fatal("early Oracle", key)
				}
			}
			prior := maps.Clone(core.MissionAuthority)
			if err := d.Mission.InitializeScene(core, scene); err != nil || !reflect.DeepEqual(prior, core.MissionAuthority) {
				t.Fatal("cold idempotence", err)
			}
		})
	}
}

func TestWolvesGambitRequestedBoundDeadGetterRejectsMissingRemovedAndReplacement(t *testing.T) {
	for _, sample := range []struct {
		name   string
		live   bool
		values []StoryValue
		dead   bool
	}{
		{"first bound dead", false, []StoryValue{{Schema: 0x80800478, BoundEntity: &ObjectBoundEntitySenseState{}}}, true},
		{"live", true, []StoryValue{{Schema: 0x80800478, BoundEntity: &ObjectBoundEntitySenseState{}}}, false},
		{"missing or removed", false, nil, false},
		{"schema without value", false, []StoryValue{{Schema: 0x80800478}}, false},
	} {
		t.Run(sample.name, func(t *testing.T) {
			demand := wolvesGambitOracle("vex_security_ti._destruct", true, false).State.(ObjectInitialState)
			demand.Generation = 1
			record := StorySenseRecord{Sensor: StorySensorKey{wolvesVault, 4, 44}, State: 1, Enabled: sample.live, Sequence: 1, Values: sample.values}
			_, data, ok := authoredStrikeSenseData(record, demand)
			if !ok || (data["boundDead"] == true) != sample.dead {
				t.Fatal("native bound proof", data, ok)
			}
			demand.Generation = 2
			if _, _, ok := authoredStrikeSenseData(record, demand); ok {
				t.Fatal("old generation after reset")
			}
			demand.Generation = 1
			demand.Enabled = false
			if _, _, ok := authoredStrikeSenseData(record, demand); ok {
				t.Fatal("disabled future object")
			}
		})
	}
}

func TestWolvesGambitOracleResetWholeWriteFailedRetryIsIdentical(t *testing.T) {
	d := wolvesGambitDefinition()
	scene, err := destinationPackageScene(d.Catalog, 128)
	if err != nil {
		t.Fatal(err)
	}
	core := &selectedAccountCore{Catalog: d.Catalog, Selection: wolvesGambitSelection, Definition: d.Global, Role: SelectedAccountPrimaryStream}
	if err := d.Mission.InitializeScene(core, scene); err != nil {
		t.Fatal(err)
	}
	activity := &activityInstance{kind: d.Kind}
	connection := &storyPartialWriteConn{fail: true}
	session := &Session{selectedCore: core, selectedCoreOwned: true, activity: activity, restorationSocket: 1,
		outbound: make(chan outboundBatch, 1), conn: connection, cryptoReady: true, crypto: newSessionCryptoFromPlaintext(sessionPlaintext())}
	activity.sockets[0] = session
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	key := StorySensorKey{wolvesVault, 4, 44}
	prior := core.MissionAuthority[key]
	command := wolvesGambitOracle("vex_security_ti._destruct", true, true)
	done := make(chan error, 1)
	go func() { done <- activity.projectStoryCommands(ctx, "oracle-round-1", []storySensorCommand{command}) }()
	failed := nextStoryBatch(t, ctx, session)
	receipt := failed.messages[0].missionPublication
	plan := activity.storyPending["oracle-round-1"]
	if receipt == nil || receipt.written.Load() || plan == nil || !reflect.DeepEqual(prior, plan.owners[1].baseline[key]) {
		t.Fatal("missing prior publication baseline")
	}
	if err := finishStoryBatch(session, failed); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	if err := <-done; !errors.Is(err, io.ErrClosedPipe) || activity.storyApplied["oracle-round-1"] {
		t.Fatal("failed write committed", err)
	}
	staged := core.MissionAuthority[key].(ObjectInitialState)
	connection.fail = false
	go func() { done <- activity.projectStoryCommands(ctx, "oracle-round-1", []storySensorCommand{command}) }()
	retry := nextStoryBatch(t, ctx, session)
	for i, message := range failed.messages {
		if !bytes.Equal(message.payload, retry.messages[i].payload) {
			t.Fatal("retry changed authority bytes")
		}
	}
	if err := finishStoryBatch(session, retry); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err != nil || !receipt.written.Load() || !reflect.DeepEqual(staged, core.MissionAuthority[key]) {
		t.Fatal("retry regenerated authority", err)
	}
	if err := activity.projectStoryCommands(ctx, "oracle-round-1", []storySensorCommand{command}); err != nil || len(session.outbound) != 0 {
		t.Fatal("duplicate reset resent", err)
	}
	if !staged.Enabled || staged.Generation != 1 || len(staged.Arguments) != 1 || !staged.Arguments[0].ReportBoundEntity {
		t.Fatal("actual requested Oracle authority", staged)
	}
}

func TestWolvesGambitAuthenticatedHeadlandsCurrentReadyStarted(t *testing.T) {
	main := newPeerPublicationSession(t, NewRegistry(), nil, t.Name())
	main.outbound = make(chan outboundBatch, 8)
	startTriggerAdmissionWriter(t, main)
	if _, err := main.resourceActivity.selectActivity(wolvesGambitSelection); err != nil {
		t.Fatal(err)
	}
	if err := main.selectMissionInstance(t.Context(), true, 1, wolvesGambitSelection); err != nil {
		t.Fatal(err)
	}
	activity := main.missionInstance()
	primary, join := admitTriggerReporter(t, main, "wolves-primary", 1234)
	runTriggerAdmissionRequest(t, primary, NewSelectedAccountRequest(primary.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
	core := primary.selectedCore
	var current SchemaBitWriter
	current.WriteBit(true)
	writeWorldDelta(&current, worldAuthority{Current: &worldReference{bubbleReference: bubbleReference{Ordinal: 24, Index: 24, Hash: 0x2ea8fb98, Kind: 1, Mode: 0}}})
	runTriggerAdmissionRequest(t, primary, NewSelectedAccountRequest(primary.serviceToken, SAClientAuthoritativeDataUpdate, current.Bytes(), 0))
	player := core.primaryPlayerSensorKey()
	runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, player, 3, 1, true, false))
	if core.Story.Started || activity.game.Snapshot().State["ready"] == true {
		t.Fatal("Ready-only bypassed Started")
	}
	runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, player, 3, 2, true, true))
	state := activity.game.Snapshot().State
	if !core.Published || !core.Startup.Complete || !core.Story.Started || state["scene"] != "headlands" || state["phase"] != "ruins-approach" {
		t.Fatal("normal authenticated source entry failed", state)
	}
}
