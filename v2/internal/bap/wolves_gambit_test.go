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
	"sync"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/game"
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
			wantOracles = 1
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
		} else {
			want = "phase_raid_bridge.kill_captain_generic_objective._player_objective"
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
			life, ok := core.MissionAuthority[StorySensorKey{storyCommonRegistry, 16, 3}].(ActivityLifetimeState)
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

// Read native8080071e field widths independently of the initializer. The full
// S05 framing is validated by parseSensorInitializationRecords before this read.
func wolvesGambitSquadWireIdentity(t *testing.T, record initialSensorRecord) (generation, seed *uint32, counts []int16) {
	t.Helper()
	r := newBubbleReader(record.Data)
	r.bit() // reset
	if !r.bit() {
		return nil, nil, nil
	}
	for range 2 { // objective references
		if r.bit() {
			r.u(55)
		}
	}
	if r.bit() {
		for n := r.u(3); n > 0; n-- {
			r.u(32)
		}
	}
	if r.bit() {
		counts = make([]int16, int(r.u(4)))
		for i := range counts {
			counts[i] = int16(uint16(r.u(16)) ^ 0x8000)
		}
	}
	if r.bit() {
		r.u(9) // 808015e1 candidate selection, 2/2/2/3 bits
	}
	if r.bit() {
		generation = resourcePointer(uint32(r.u(31)))
	}
	if r.bit() {
		seed = resourcePointer(uint32(r.u(32)))
	}
	if r.bit() {
		r.u(32)
	}
	for range 2 {
		if r.bit() {
			r.u(55)
		}
	}
	for range 2 {
		if r.bit() {
			r.u(31)
		}
	}
	for _, width := range []int{6, 5, 31} {
		if r.bit() {
			r.u(width)
		}
	}
	r.u(5) // mandatory native enums
	if r.bit() {
		r.u(32)
	}
	if r.bit() || r.err != nil || r.Position != record.Bits || !r.padding() {
		t.Fatal("squad authority extent or sensed suffix changed", record.Bits, r.Position, r.err)
	}
	return generation, seed, counts
}

func wolvesGambitControlledSquadKeys() []StorySensorKey {
	// Literal retained map16 descriptor indexes. Intro fixedF2:6 and unused
	// authored squads2..4/10/13/16 are deliberately outside this policy.
	indexes := []int{5, 7, 8, 11, 14, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 34, 35, 36, 37, 38, 39, 41, 42}
	keys := make([]StorySensorKey, len(indexes))
	for i, index := range indexes {
		keys[i] = StorySensorKey{wolvesVault, 1, index}
	}
	return keys
}

func TestWolvesGambitColdCohortsAreSeededWithoutSpawningOrBorrowingIntro(t *testing.T) {
	d := wolvesGambitDefinition()
	scene, err := destinationPackageScene(d.Catalog, 128)
	if err != nil {
		t.Fatal(err)
	}
	core := &selectedAccountCore{Catalog: d.Catalog, Selection: wolvesGambitSelection, Definition: d.Global, Role: SelectedAccountPrimaryStream}
	if err := d.Mission.InitializeScene(core, scene); err != nil {
		t.Fatal(err)
	}
	body, err := core.buildDestinationSensorSnapshot(128, true, true)
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := parseSensorInitializationRecords(body)
	if err != nil {
		t.Fatal(err)
	}
	records := map[StorySensorKey]initialSensorRecord{}
	for _, record := range parsed.Records {
		records[record.Key] = record.initialSensorRecord
	}
	for _, key := range wolvesGambitControlledSquadKeys() {
		generation, seed, counts := wolvesGambitSquadWireIdentity(t, records[key])
		if generation == nil || *generation != 1 || seed == nil || len(counts) == 0 {
			t.Fatal("cold full authority omitted cohort identity or zero quota", key, generation, seed, counts)
		}
		for _, count := range counts {
			if count != 0 {
				t.Fatal("cold identity spawned a future cohort", key, counts)
			}
		}
	}
	for _, index := range []int{9, 12, 15} {
		r := newBubbleReader(records[StorySensorKey{wolvesVault, 2, index}].Data)
		reset := r.bit()
		present := r.bit()
		hasGeneration := r.bit()
		if !reset || !present || !hasGeneration || r.u(31) != 1 {
			t.Fatal("disabled final actor lacks a full cold generation", index)
		}
		r.u(5)
		if r.bit() || r.err != nil {
			t.Fatal("cold final actor is enabled", index)
		}
	}
	intro := core.MissionAuthority[StorySensorKey{wolvesVault, 2, 6}].(ActorSensorState)
	if intro.Enabled || intro.Generation != nil {
		t.Fatal("intro fixed actor was bound alongside its dynamic quota", intro)
	}
	prior := maps.Clone(core.MissionAuthority)
	if err := d.Mission.InitializeScene(core, scene); err != nil || !reflect.DeepEqual(prior, core.MissionAuthority) {
		t.Fatal("refresh regenerated cold identities", err)
	}
	other, err := destinationPackageScene(d.Catalog, 24)
	if err != nil {
		t.Fatal(err)
	}
	if err := initializeWolvesGambitColdCohorts(core, other); err != nil || !reflect.DeepEqual(prior, core.MissionAuthority) {
		t.Fatal("other scene allocated Vault cohorts", err)
	}
}

func TestWolvesGambitColdSeedingRejectsUnseededLiveDemandAtomically(t *testing.T) {
	scene, err := destinationPackageScene("wolves-gambit", 128)
	if err != nil {
		t.Fatal(err)
	}
	for _, sample := range []struct {
		name  string
		key   StorySensorKey
		state missionSensorState
	}{
		{"positive squad demand", StorySensorKey{wolvesVault, 1, 42}, SquadSensorState{DesiredMemberCounts: resourcePointer([]int16{1})}},
		{"enabled fixed actor", StorySensorKey{wolvesVault, 2, 15}, ActorSensorState{Enabled: true}},
	} {
		t.Run(sample.name, func(t *testing.T) {
			core := &selectedAccountCore{Catalog: "wolves-gambit", Role: SelectedAccountPrimaryStream,
				MissionAuthority: map[StorySensorKey]missionSensorState{sample.key: sample.state}}
			prior := maps.Clone(core.MissionAuthority)
			for range 2 {
				if err := initializeWolvesGambitColdCohorts(core, scene); err == nil || !reflect.DeepEqual(prior, core.MissionAuthority) {
					t.Fatal("refused seeding backfilled a live cohort or leaked earlier seeds", err)
				}
			}
		})
	}
}

// Use normal C03/service ownership and normal complete writer commits. Retain
// only S05 rows after writeMessages succeeds, never planned authority alone.
func wolvesGambitRecordingPrimary(t *testing.T) (*activityInstance, *Session, SelectedAccountRequest, func() []SelectedAccountResponse) {
	t.Helper()
	main := newPeerPublicationSession(t, NewRegistry(), nil, t.Name())
	main.outbound = make(chan outboundBatch, 8)
	startTriggerAdmissionWriter(t, main)
	if _, err := main.resourceActivity.selectActivity(wolvesGambitSelection); err != nil {
		t.Fatal(err)
	}
	if err := main.selectMissionInstance(t.Context(), true, 1, wolvesGambitSelection); err != nil {
		t.Fatal(err)
	}
	account, character, err := main.accountProjectionState(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	accountKey, err := parseHexUint64(account.ParentKeyHex)
	if err != nil {
		t.Fatal(err)
	}
	characterKey, err := parseHexUint64(character.RuntimeKeyHex)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	primary := &Session{id: "wolves-generation-primary", role: "activity", server: main.server,
		authenticatedAccountID: main.authenticatedAccountID, lifetime: ctx, outbound: make(chan outboundBatch, 8),
		conn: &storyPartialWriteConn{}, cryptoReady: true, crypto: newSessionCryptoFromPlaintext(sessionPlaintext())}
	var mu sync.Mutex
	var rows []SelectedAccountResponse
	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			select {
			case <-ctx.Done():
				return
			case batch := <-primary.outbound:
				err := primary.writeMessages(batch.messages)
				if err == nil {
					for _, message := range batch.messages {
						if message.msgID != MsgSelectedAccountResp {
							continue
						}
						row, parseErr := ParseSelectedAccountResponse(message.payload)
						if parseErr != nil {
							err = parseErr
							break
						}
						if row.RowKind == SASensorAuthUpdate {
							mu.Lock()
							rows = append(rows, row)
							mu.Unlock()
						}
					}
				}
				if batch.done != nil {
					batch.done <- err
				}
			}
		}
	}()
	t.Cleanup(func() { cancel(); <-done; primary.retireSelectedAccountCore() })
	main.server.Registry.register(primary)
	if err := primary.issueActivityServiceLease(nil); err != nil {
		t.Fatal(err)
	}
	token := primary.currentServiceToken()
	join := SelectedAccountJoin{ServiceToken: binary.BigEndian.Uint64(token[:]), Identity: SelectedAccountJoinIdentity{
		AccountKey: accountKey, CharacterKey: characterKey, HardwareID: [8]byte{1, 2, 3, 4, 5, 6, 7, 8}, ConnectionIdentity: 2201}}
	body, err := join.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	request := NewSelectedAccountRequest(token, SAJoinRequest, body, 0)
	if err := primary.observeResourceJoin(t.Context(), request.Marshal()); err != nil {
		t.Fatal(err)
	}
	runTriggerAdmissionRequest(t, primary, request)
	return main.missionInstance(), primary, request, func() []SelectedAccountResponse {
		mu.Lock()
		defer mu.Unlock()
		return append([]SelectedAccountResponse(nil), rows...)
	}
}

// Independent2665 supplies native envelope fields; only test owner, serial and
// the exact Wolves source controller are re-encoded. This is not captured220.
func wolvesGambitGenerationTrigger(t *testing.T, primary *Session, index int16, serial uint32) SelectedAccountRequest {
	t.Helper()
	_, body, _ := loadAuthoredTriggerReportFixture(t)
	incident, err := DecodeStoryIncident(body)
	if err != nil {
		t.Fatal(err)
	}
	trigger, err := DecodeTriggerIncident(incident)
	if err != nil {
		t.Fatal(err)
	}
	owner := primary.selectedCore.Join.Identity.CharacterKey
	trigger.Header.Serial, trigger.Header.Subject.Key, trigger.Player.CharacterKey = serial, owner, owner
	trigger.Sensor = SensorReference{wolvesMission, 29, index}
	var w SchemaBitWriter
	for _, write := range []func(*SchemaBitWriter) error{trigger.Header.write, trigger.Player.write, trigger.Sensor.write} {
		if err := write(&w); err != nil {
			t.Fatal(err)
		}
	}
	w.WriteUint(uint64(trigger.Unknown48), 32)
	incident.Payload = w.Bytes()
	body, err = incident.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	return NewSelectedAccountRequest(primary.serviceToken, SAIncident, body, 0)
}

// Declared sensed80800357 with labelled test seed/quota. Nil generation is a
// sparse report; a present value is received evidence, not borrowed authority.
func wolvesGambitGenerationSense(t *testing.T, primary *Session, generation *uint32, sequence uint32, consumed int32) SelectedAccountRequest {
	t.Helper()
	schemas, err := loadSensedSchemas()
	if err != nil || schemas[1] != 0x80800357 {
		t.Fatal("retained family1 sensed declaration changed", schemas[1], err)
	}
	fields := bapwire.SchemaFields{3: {Scalar: 1}, 10: {Fields: bapwire.SchemaFields{
		0: {Scalar: 1}, 1: {Array: &bapwire.SchemaArray{Count: 1, Entries: map[int]bapwire.SchemaFields{
			0: {0: {Scalar: uint64(uint32(consumed) ^ 0x80000000)}},
		}}},
	}}}
	if generation != nil {
		fields[0] = bapwire.SchemaValue{Scalar: uint64(*generation)}
	}
	var w SchemaBitWriter
	w.WriteUint(0, 10)
	w.WriteBit(true)
	w.WriteUint(uint64(wolvesVault), 32)
	w.WriteUint(2, 7)      // family1 +1
	w.WriteUint(32773, 16) // source intro squad5 +32768
	w.WriteBit(true)
	if err := (bapwire.SchemaRecord{Schema: bapwire.SchemaID(schemas[1]), Fields: fields}).WriteTo(&w); err != nil {
		t.Fatal(err)
	}
	w.WriteUint(uint64(sequence), 32)
	w.WriteBit(false)
	if _, err := DecodeStorySense(w.Bytes()); err != nil {
		t.Fatal(err)
	}
	return NewSelectedAccountRequest(primary.serviceToken, SAKind06, w.Bytes(), 0)
}

func TestWolvesGambitActualColdWriteThenSparseDemandRequiresReceivedGeneration(t *testing.T) {
	a, primary, join, written := wolvesGambitRecordingPrimary(t)
	advance := func(request SelectedAccountRequest) {
		t.Helper()
		runTriggerAdmissionRequest(t, primary, request)
		if err := primary.flushSelectedAccountPublication(t.Context(), primary.selectedCore); err != nil {
			t.Fatal(err)
		}
	}
	advance(NewSelectedAccountRequest(primary.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
	core := primary.selectedCore
	advance(movieCurrentRequest(join, 24, 0x2ea8fb98))
	advance(startupPlayerSensorRequest(t, join, core.primaryPlayerSensorKey(), 3, 1, true, false))
	advance(startupPlayerSensorRequest(t, join, core.primaryPlayerSensorKey(), 3, 2, true, true))
	advance(movieCurrentRequest(join, 16, EmptyDefinitionHash))
	advance(startupPlayerSensorRequest(t, join, core.primaryPlayerSensorKey(), 2, 3, true, true))
	advance(wolvesGambitGenerationTrigger(t, primary, 32, 101))
	if a.game.Snapshot().State["ruinsReached"] != true {
		t.Fatal("normal owned ruins callback did not advance route")
	}
	advance(movieCurrentRequest(join, 128, EmptyDefinitionHash))
	advance(startupPlayerSensorRequest(t, join, core.primaryPlayerSensorKey(), 16, 4, true, true))
	advance(wolvesGambitGenerationTrigger(t, primary, 30, 102))
	advance(wolvesGambitGenerationTrigger(t, primary, 29, 103))
	if a.game.Snapshot().State["phase"] != "opening" {
		t.Fatal("actual outer route did not reach opening", a.game.Snapshot().State)
	}
	key := StorySensorKey{wolvesVault, 1, 5}
	var coldAt, demandAt int = -1, -1
	var deliveredGeneration uint32
	for i, row := range written() {
		parsed, err := parseSensorInitializationRecords(row.Body)
		if err != nil {
			t.Fatal(err)
		}
		for _, record := range parsed.Records {
			if record.Key != key {
				continue
			}
			generation, seed, counts := wolvesGambitSquadWireIdentity(t, record.initialSensorRecord)
			if generation != nil && *generation > 0 && seed != nil && reflect.DeepEqual(counts, []int16{0}) && coldAt < 0 {
				coldAt, deliveredGeneration = i, *generation
			}
			if reflect.DeepEqual(counts, []int16{1}) {
				if generation != nil || seed != nil {
					t.Fatal("ordinary positive demand restarted or republished its cold cohort")
				}
				if demandAt < 0 {
					demandAt = i
				}
			}
		}
	}
	if coldAt < 0 || demandAt <= coldAt || deliveredGeneration == 0 {
		t.Fatal("positive sparse demand lacked an earlier successful full cold identity", coldAt, demandAt, deliveredGeneration)
	}
	before := maps.Clone(core.MissionAuthority)
	demand := before[key].(SquadSensorState)
	if demand.Generation == nil || *demand.Generation != deliveredGeneration {
		t.Fatal("positive retained demand changed delivered cold generation")
	}
	// This is the original unqualified native report, with its exact body/hash.
	// It cannot earn quota before this NEW client's explicit generation seed.
	fixture, err := os.ReadFile("testdata/wolves-gambit-unseeded-opening-native.json")
	if err != nil {
		t.Fatal(err)
	}
	var old struct{ BodyHex, SHA256 string }
	if err := json.Unmarshal(fixture, &old); err != nil {
		t.Fatal(err)
	}
	body, err := hex.DecodeString(old.BodyHex)
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(body)) != old.SHA256 {
		t.Fatal("captured unseeded2911 body changed", err)
	}
	update, err := DecodeStorySense(body)
	if err != nil || len(update.Records) != 1 || update.Records[0].Sensor != key || update.Records[0].Sequence != 83 {
		t.Fatal("captured unseeded2911 framing", err)
	}
	if observed, ok := update.Records[0].SquadState(); !ok || observed.Generation != nil || !reflect.DeepEqual(observed.ConsumedByTemplate, []int32{1}) {
		t.Fatal("captured2911 no longer discriminates sparse consumed quota", observed)
	}
	advance(NewSelectedAccountRequest(primary.serviceToken, SAKind06, body, 0))
	if len(core.squadGenerationProofs) != 0 || len(a.game.Snapshot().State["squads"].(map[string]any)) != 0 {
		t.Fatal("captured old quota borrowed new authority generation")
	}
	advance(wolvesGambitGenerationSense(t, primary, resourcePointer(deliveredGeneration+1), 1, 1))
	if len(core.squadGenerationProofs) != 0 {
		t.Fatal("foreign generation established a current native cohort")
	}
	advance(wolvesGambitGenerationSense(t, primary, &deliveredGeneration, 1, 0))
	advance(wolvesGambitGenerationSense(t, primary, nil, 2, 1))
	squads := a.game.Snapshot().State["squads"].(map[string]any)
	cleared, ok := squads["sq_intro_cap"].(map[string]any)
	if !ok || cleared["cleared"] != true || len(squads) != 1 || a.game.Snapshot().State["openingCleared"] == true {
		t.Fatal("new seeded sparse quota failed to earn only its current cohort", squads)
	}
	for _, other := range wolvesGambitControlledSquadKeys() {
		prior := before[other].(SquadSensorState)
		now := core.MissionAuthority[other].(SquadSensorState)
		if !reflect.DeepEqual(prior.Generation, now.Generation) || !reflect.DeepEqual(prior.SpawnSeed, now.SpawnSeed) ||
			other != key && !reflect.DeepEqual(prior, now) {
			t.Fatal("clearing one cohort restarted an unrelated cohort", other)
		}
	}
	revision := a.game.Snapshot().Revision
	advance(wolvesGambitGenerationSense(t, primary, nil, 2, 1))
	if a.game.Snapshot().Revision != revision {
		t.Fatal("duplicate sparse quota earned another occurrence")
	}
}

func TestWolvesGambitFinalActorsActivateInTheirColdGeneration(t *testing.T) {
	d := wolvesGambitDefinition()
	scene, err := destinationPackageScene(d.Catalog, 128)
	if err != nil {
		t.Fatal(err)
	}
	core := &selectedAccountCore{Catalog: d.Catalog, Role: SelectedAccountPrimaryStream}
	if err := d.Mission.InitializeScene(core, scene); err != nil {
		t.Fatal(err)
	}
	for _, actor := range wolvesGambitActors {
		key := StorySensorKey{wolvesVault, 2, actor.SquadIndex + 1}
		cold := core.MissionAuthority[key].(ActorSensorState)
		commands, err := wolvesGambitFixedActor(actor, true)
		if err != nil {
			t.Fatal(err)
		}
		for _, command := range commands {
			resolved, err := command.sensorKey(d.Catalog)
			if err != nil {
				t.Fatal(err)
			}
			_, result, err := core.applyMissionSensorCommand(resolved, command.State, command.Restart, core.MissionClock)
			if err != nil {
				t.Fatal(err)
			}
			if resolved == key {
				active := result.Retained.(ActorSensorState)
				delta := result.Publication.(ActorSensorState)
				if cold.Generation == nil || *cold.Generation == 0 || !active.Enabled ||
					!reflect.DeepEqual(cold.Generation, active.Generation) || delta.Generation != nil || command.Restart {
					t.Fatal("fixed final actor activation did not retain its delivered cold generation", actor.ID, cold, result)
				}
			}
		}
	}
}

func wolvesCheckpointFixture(t *testing.T) map[string][]byte {
	t.Helper()
	data, err := os.ReadFile("testdata/wolves-gambit-checkpoint-generation-native.json")
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(data)) != "2b9b757a8b20929e0c500b2614b4dc8985745935119bf8830ade46aa27e04118" {
		t.Fatal("captured checkpoint fixture changed", err)
	}
	var fixture struct {
		Rows []struct {
			Stage       string
			Kind        uint32
			InnerHex    string `json:"inner_hex"`
			InnerSHA256 string `json:"inner_sha256"`
		}
		Events []struct {
			Revision int
			Event    struct {
				Type string
				Data struct {
					Scene string
					Epoch int
					Kind  string
				}
			}
		} `json:"checkpoint_events"`
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	death, retry := false, false
	for _, event := range fixture.Events {
		death = death || event.Revision == 416 && event.Event.Type == "combat.report" && event.Event.Data.Kind == "death"
		retry = retry || event.Revision == 418 && event.Event.Type == "strike.checkpoint.retry" && event.Event.Data.Scene == "vault" && event.Event.Data.Epoch == 19
	}
	if !death || !retry {
		t.Fatal("actual death416 to checkpoint418/epoch19 discriminator is absent")
	}
	rows := map[string][]byte{}
	for _, row := range fixture.Rows {
		body, err := hex.DecodeString(row.InnerHex)
		if err != nil || fmt.Sprintf("%x", sha256.Sum256(body)) != row.InnerSHA256 {
			t.Fatal("captured complete inner changed", row.Stage, err)
		}
		if _, exists := rows[row.Stage]; exists {
			t.Fatal("duplicate captured stage", row.Stage)
		}
		rows[row.Stage] = body
	}
	return rows
}

func wolvesCheckpointColdWire(t *testing.T, body []byte) uint32 {
	t.Helper()
	parsed, err := parseSensorInitializationRecords(body)
	if err != nil {
		t.Fatal(err)
	}
	records := map[StorySensorKey]initialSensorRecord{}
	for _, record := range parsed.Records {
		records[record.Key] = record.initialSensorRecord
	}
	var introGeneration uint32
	for _, key := range wolvesGambitControlledSquadKeys() {
		record, exists := records[key]
		if !exists {
			t.Fatal("cold checkpoint omitted a controlled squad", key)
		}
		generation, seed, counts := wolvesGambitSquadWireIdentity(t, record)
		if generation == nil || *generation == 0 || seed == nil || len(counts) == 0 {
			t.Fatal("cold checkpoint omitted generation/seed/zero quota", key, generation, seed, counts)
		}
		for _, count := range counts {
			if count != 0 {
				t.Fatal("cold checkpoint spawned an encounter", key, counts)
			}
		}
		if key.Index == 5 {
			introGeneration = *generation
		}
	}
	for _, index := range []int{9, 12, 15} {
		record, exists := records[StorySensorKey{wolvesVault, 2, index}]
		if !exists {
			t.Fatal("checkpoint omitted a disabled final actor", index)
		}
		r := newBubbleReader(record.Data)
		reset, present, hasGeneration := r.bit(), r.bit(), r.bit()
		if !reset || !present || !hasGeneration || r.u(31) == 0 {
			t.Fatal("checkpoint final actor has no positive cold generation", index)
		}
		r.u(5)
		if r.bit() || r.err != nil {
			t.Fatal("checkpoint enabled a future final actor", index)
		}
	}
	introRecord, exists := records[StorySensorKey{wolvesVault, 2, 6}]
	if !exists {
		t.Fatal("checkpoint omitted the intro fixed actor's unbound baseline")
	}
	intro := newBubbleReader(introRecord.Data)
	intro.bit() // reset
	if intro.bit() {
		if intro.bit() {
			t.Fatal("checkpoint bound the indistinguishable intro fixed actor")
		}
		intro.u(5)
		if intro.bit() || intro.err != nil {
			t.Fatal("checkpoint enabled the intro fixed actor")
		}
	}
	return introGeneration
}

// A snapshot builder can invoke ordinary scene initialization itself. Check
// Reset's retained result first, so that lazy repair cannot hide its bypass.
func wolvesCheckpointRetainedCold(t *testing.T, core *selectedAccountCore) {
	t.Helper()
	for _, key := range wolvesGambitControlledSquadKeys() {
		squad, exists := core.MissionAuthority[key].(SquadSensorState)
		if !exists || squad.Generation == nil || *squad.Generation == 0 || squad.SpawnSeed == nil ||
			squad.DesiredMemberCounts == nil || len(*squad.DesiredMemberCounts) == 0 {
			t.Fatal("checkpoint reset omitted cold identity before snapshot preparation", key)
		}
		for _, count := range *squad.DesiredMemberCounts {
			if count != 0 {
				t.Fatal("checkpoint reset prematurely spawned a cohort", key)
			}
		}
	}
	for _, index := range []int{9, 12, 15} {
		actor, exists := core.MissionAuthority[StorySensorKey{wolvesVault, 2, index}].(ActorSensorState)
		if !exists || actor.Enabled || actor.Generation == nil || *actor.Generation == 0 {
			t.Fatal("checkpoint reset omitted a disabled final actor identity", index)
		}
	}
	intro, exists := core.MissionAuthority[StorySensorKey{wolvesVault, 2, 6}].(ActorSensorState)
	if !exists || intro.Enabled || intro.Generation != nil {
		t.Fatal("checkpoint reset bound the intro fixed actor")
	}
}

func TestWolvesGambitCheckpointGenerateAndResetPublishColdIdentity(t *testing.T) {
	fixture := wolvesCheckpointFixture(t)
	key := StorySensorKey{wolvesVault, 1, 5}
	for _, sample := range []struct {
		stage      string
		cold       bool
		absentOnly bool
	}{{"initial-cold", true, false}, {"checkpoint-empty", false, true}, {"checkpoint-positive-sparse", false, false}} {
		parsed, err := parseSensorInitializationRecords(fixture[sample.stage])
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, record := range parsed.Records {
			if record.Key != key {
				continue
			}
			found = true
			generation, seed, counts := wolvesGambitSquadWireIdentity(t, record.initialSensorRecord)
			if sample.cold {
				if generation == nil || *generation != 1 || seed == nil || !reflect.DeepEqual(counts, []int16{0}) {
					t.Fatal("actual initial cold identity changed")
				}
			} else if generation != nil || seed != nil || sample.absentOnly && counts != nil ||
				!sample.absentOnly && !reflect.DeepEqual(counts, []int16{1}) {
				t.Fatal("actual checkpoint bypass discriminator changed", sample.stage)
			}
		}
		if !found {
			t.Fatal("captured stage omitted intro", sample.stage)
		}
	}
	d := wolvesGambitDefinition()
	body, err := d.Checkpoints.Generate("vault")
	if err != nil {
		t.Fatal(err)
	}
	wolvesCheckpointColdWire(t, body)
	scene, err := destinationPackageScene(d.Catalog, 128)
	if err != nil {
		t.Fatal(err)
	}
	core := &selectedAccountCore{Catalog: d.Catalog, Selection: wolvesGambitSelection, Definition: d.Global, Role: SelectedAccountPrimaryStream}
	if err := d.Mission.InitializeScene(core, scene); err != nil {
		t.Fatal(err)
	}
	foreign := StorySensorKey{0x12345678, 1, 100}
	core.MissionAuthority[foreign] = SquadSensorState{Generation: resourcePointer(uint32(9))}
	boardKey := core.scoreboardSensorKey()
	board, boardPresent := core.MissionAuthority[boardKey]
	if err := d.Checkpoints.Reset(core, "vault"); err != nil {
		t.Fatal(err)
	}
	wolvesCheckpointRetainedCold(t, core)
	body, err = core.buildDestinationSensorSnapshot(128, true, true)
	if err != nil {
		t.Fatal(err)
	}
	wolvesCheckpointColdWire(t, body)
	if !reflect.DeepEqual(core.MissionAuthority[foreign], SquadSensorState{Generation: resourcePointer(uint32(9))}) ||
		boardPresent && !reflect.DeepEqual(core.MissionAuthority[boardKey], board) {
		t.Fatal("checkpoint seeding changed foreign authority or the retained scoreboard")
	}
	prior := maps.Clone(core.MissionAuthority)
	if err := d.Mission.InitializeScene(core, scene); err != nil || !reflect.DeepEqual(core.MissionAuthority, prior) {
		t.Fatal("same-attempt refresh reseeded a checkpoint cohort", err)
	}
}

func TestAuthoredStrikeCanonicalInitializerPreservesDefaultAndErrors(t *testing.T) {
	scene, err := destinationPackageScene("wolves-gambit", 128)
	if err != nil {
		t.Fatal(err)
	}
	newCore := func() *selectedAccountCore {
		return &selectedAccountCore{Catalog: "wolves-gambit", Selection: wolvesGambitSelection, Role: SelectedAccountPrimaryStream}
	}
	empty := newCore()
	if err := (authoredStrikeSpec{}).initializeScene(empty, scene); err != nil || empty.MissionAuthority != nil || empty.SensorAuthority != nil {
		t.Fatal("default nil initializer created authority", err)
	}
	spec := wolvesGambitSpec()
	spec.InitializeCore = nil
	annotations, commands, err := spec.Initialize(scene)
	if err != nil {
		t.Fatal(err)
	}
	want, got := newCore(), newCore()
	if err := want.initializeMissionScene(scene, annotations, commands); err != nil {
		t.Fatal(err)
	}
	if err := spec.adapter().InitializeScene(got, scene); err != nil || !reflect.DeepEqual(want.MissionAuthority, got.MissionAuthority) || !reflect.DeepEqual(want.SensorAuthority, got.SensorAuthority) {
		t.Fatal("nil owned initializer changed ordinary initialization", err)
	}
	failure := errors.New("owned initializer refused")
	calls := 0
	spec.InitializeCore = func(core *selectedAccountCore, _ packageSceneDefinition) error {
		calls++
		actor, exists := core.MissionAuthority[StorySensorKey{wolvesVault, 2, 9}].(ActorSensorState)
		if !exists || actor.Enabled || actor.Generation != nil {
			t.Fatal("owned initializer ran before the ordinary disabled actor baseline")
		}
		return failure
	}
	policy := spec.checkpointPolicy(wolvesGambitSelection, map[string]checkpointEncounter{"vault": {
		Scene: checkpointScenePolicy{Index: 128, Registry: storyCommonRegistry}, Phases: []string{"opening"},
	}}, time.Second, wolvesGambitLifetime)
	if err := spec.adapter().InitializeScene(newCore(), scene); !errors.Is(err, failure) {
		t.Fatal("cold initialization discarded owned error", err)
	}
	if _, err := policy.Generate("vault"); !errors.Is(err, failure) {
		t.Fatal("checkpoint generation discarded owned error", err)
	}
	if err := policy.Reset(newCore(), "vault"); !errors.Is(err, failure) || calls != 3 {
		t.Fatal("checkpoint reset skipped the same owned initializer", err, calls)
	}
	spec.Initialize = func(packageSceneDefinition) ([]namedSensorInitialState, []storySensorCommand, error) {
		return nil, nil, failure
	}
	if err := spec.initializeScene(newCore(), scene); !errors.Is(err, failure) || calls != 3 {
		t.Fatal("ordinary initialization failure still ran the owned hook", err, calls)
	}
}

func TestWolvesGambitCheckpointWholeWriteThenReceivedSeedAndFreshSparseTerminal(t *testing.T) {
	fixture := wolvesCheckpointFixture(t)
	a, primary, join, written := wolvesGambitRecordingPrimary(t)
	advance := func(request SelectedAccountRequest) {
		t.Helper()
		runTriggerAdmissionRequest(t, primary, request)
		if err := primary.flushSelectedAccountPublication(t.Context(), primary.selectedCore); err != nil {
			t.Fatal(err)
		}
	}
	advance(NewSelectedAccountRequest(primary.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
	core := primary.selectedCore
	advance(movieCurrentRequest(join, 24, 0x2ea8fb98))
	advance(startupPlayerSensorRequest(t, join, core.primaryPlayerSensorKey(), 3, 1, true, false))
	advance(startupPlayerSensorRequest(t, join, core.primaryPlayerSensorKey(), 3, 2, true, true))
	advance(movieCurrentRequest(join, 16, EmptyDefinitionHash))
	advance(startupPlayerSensorRequest(t, join, core.primaryPlayerSensorKey(), 2, 3, true, true))
	advance(wolvesGambitGenerationTrigger(t, primary, 32, 201))
	advance(movieCurrentRequest(join, 128, EmptyDefinitionHash))
	advance(startupPlayerSensorRequest(t, join, core.primaryPlayerSensorKey(), 16, 4, true, true))
	advance(wolvesGambitGenerationTrigger(t, primary, 30, 202))
	advance(wolvesGambitGenerationTrigger(t, primary, 29, 203))
	if a.game.Snapshot().State["phase"] != "opening" {
		t.Fatal("normal route failed before the checkpoint boundary")
	}
	// Exercise the actual policy reset and whole writer boundary. The captured
	// death/retry metadata above qualifies this boundary; these offline calls
	// do not claim another native death or retroactively credit its terminal.
	d := wolvesGambitDefinition()
	primary.mu.Lock()
	err := d.Checkpoints.Reset(core, "vault")
	primary.mu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	wolvesCheckpointRetainedCold(t, core)
	body, err := core.buildDestinationSensorSnapshot(128, true, true)
	if err != nil {
		t.Fatal(err)
	}
	generation := wolvesCheckpointColdWire(t, body)
	beforeWrite := len(written())
	if err := primary.sendSelectedAccountResponsesAndWait(t.Context(), []SelectedAccountResponse{NewSelectedAccountResponse(primary.serviceToken, SASensorAuthUpdate, body)}); err != nil {
		t.Fatal(err)
	}
	committed := false
	for _, row := range written()[beforeWrite:] {
		committed = committed || bytes.Equal(row.Body, body)
	}
	if !committed {
		t.Fatal("checkpoint cold baseline was not committed as a whole write")
	}
	if err := a.game.Dispatch(t.Context(), game.Event{ID: "offline-owned-checkpoint-death", Type: "combat.report", Data: map[string]any{"kind": "death", "solo": true, "xp": 0}}); err != nil {
		t.Fatal(err)
	}
	epoch := a.game.Snapshot().State["sceneEpoch"].(float64) + 1
	if err := a.game.Dispatch(t.Context(), game.Event{ID: "offline-owned-checkpoint-retry", Type: "strike.checkpoint.retry", Data: map[string]any{"scene": "vault", "epoch": epoch}}); err != nil {
		t.Fatal(err)
	}
	if err := a.drain(t.Context()); err != nil {
		t.Fatal(err)
	}
	advance(startupPlayerSensorRequest(t, join, core.primaryPlayerSensorKey(), 16, 1, true, false))
	advance(startupPlayerSensorRequest(t, join, core.primaryPlayerSensorKey(), 16, 2, true, true))
	key := StorySensorKey{wolvesVault, 1, 5}
	demand := core.MissionAuthority[key].(SquadSensorState)
	if demand.Generation == nil || *demand.Generation != generation || !reflect.DeepEqual(*demand.DesiredMemberCounts, []int16{1}) {
		t.Fatal("post-checkpoint Started demand lost its delivered cold identity", demand)
	}
	before := maps.Clone(core.MissionAuthority)
	capturedTerminal := fixture["current-terminal-sparse"]
	capturedUpdate, err := DecodeStorySense(capturedTerminal)
	if err != nil {
		t.Fatal(err)
	}
	// This independent capture belongs to membership-load epoch8. Translate
	// only that envelope byte to this trial's actually delivered epoch; the
	// squad generation, quota, sequences and every native record stay intact.
	loadEpoch := primary.restorationWire().sensorEpoch
	if byte(capturedUpdate.Prefix>>1) == loadEpoch {
		t.Fatal("captured terminal no longer supplies a stale load-epoch control")
	}
	var currentWriter SchemaBitWriter
	currentWriter.WriteBit(bitAt(capturedTerminal, 0) != 0)
	currentWriter.WriteUint(uint64(loadEpoch), 8)
	for bit := 9; bit < len(capturedTerminal)*8; bit++ {
		currentWriter.WriteBit(bitAt(capturedTerminal, bit) != 0)
	}
	currentTerminal := currentWriter.Bytes()
	currentUpdate, err := DecodeStorySense(currentTerminal)
	if err != nil || len(currentUpdate.Records) != len(capturedUpdate.Records) || byte(currentUpdate.Prefix>>1) != loadEpoch {
		t.Fatal("current terminal load-epoch translation changed framing", err)
	}
	for i, original := range capturedUpdate.Records {
		translated := currentUpdate.Records[i]
		translated.LoadEpoch = original.LoadEpoch
		if !reflect.DeepEqual(translated, original) {
			t.Fatal("load-epoch translation changed a native terminal record", i)
		}
	}
	terminal := NewSelectedAccountRequest(primary.serviceToken, SAKind06, currentTerminal, 0)
	advance(terminal)
	if len(core.squadGenerationProofs) != 0 || len(a.game.Snapshot().State["squads"].(map[string]any)) != 0 {
		t.Fatal("checkpoint terminal borrowed its generation before the received native seed")
	}
	advance(wolvesGambitGenerationSense(t, primary, &generation, 1, 0))
	seededRevision := a.game.Snapshot().Revision
	seededSense := core.Senses[key]
	advance(NewSelectedAccountRequest(primary.serviceToken, SAKind06, capturedTerminal, 0))
	if a.game.Snapshot().Revision != seededRevision || !reflect.DeepEqual(core.Senses[key], seededSense) {
		t.Fatal("stale captured load epoch changed the freshly seeded cohort")
	}
	advance(terminal)
	squads := a.game.Snapshot().State["squads"].(map[string]any)
	intro, ok := squads["sq_intro_cap"].(map[string]any)
	if !ok || intro["cleared"] != true || len(squads) != 1 || a.game.Snapshot().State["openingCleared"] == true {
		t.Fatal("fresh seeded post-checkpoint terminal did not clear only intro", squads)
	}
	for _, other := range wolvesGambitControlledSquadKeys() {
		prior := before[other].(SquadSensorState)
		now := core.MissionAuthority[other].(SquadSensorState)
		if !reflect.DeepEqual(prior.Generation, now.Generation) || !reflect.DeepEqual(prior.SpawnSeed, now.SpawnSeed) || other != key && !reflect.DeepEqual(prior, now) {
			t.Fatal("post-checkpoint clear changed a remaining cohort", other)
		}
	}
	revision := a.game.Snapshot().Revision
	advance(terminal)
	if a.game.Snapshot().Revision != revision {
		t.Fatal("duplicate post-checkpoint terminal earned a second occurrence")
	}
}

// Scenario80fe00cd's retained scene slices assign Ruins to map2 and Vault to
// map16. Check the complete generated F16 record rather than only retained
// authority: the phase lifetime factory defaults to the opening Headlands map3.
func TestWolvesGambitCheckpointGeneratedLifetimeUsesAuthoredMap(t *testing.T) {
	_, raw := wolvesFixture(t)
	definition := wolvesGambitDefinition()
	for _, tc := range []struct {
		name, entryTag, stateHash string
		index, mapBubble, phase   int32
	}{{"ruins", "80fe00d4", "44b80c4f", 16, 2, 1}, {"vault", "80fe00f8", "64f2a0c1", 128, 16, 2}} {
		t.Run(tc.name, func(t *testing.T) {
			scene, err := destinationPackageScene(definition.Catalog, tc.index)
			if err != nil || scene.MapBubble != tc.mapBubble || scene.StateIndex != 0 || scene.EntryTag != tc.entryTag || scene.StateHash != tc.stateHash {
				t.Fatal("retained authored scene/map join changed", scene, err)
			}
			body, err := definition.Checkpoints.Generate(tc.name)
			if err != nil {
				t.Fatal(err)
			}
			records, err := readInitialSensorRecords(body)
			if err != nil {
				t.Fatal(err)
			}
			life, err := readActivityLifetimeRecord(records[StorySensorKey{storyCommonRegistry, 16, 3}])
			phaseHash := wolvesWord(t, raw, "80fe00cd", 0xa40+int(tc.phase)*8)
			if err != nil || life.MapBubble != tc.mapBubble || life.Phase != ActivityLifetimeInitial ||
				life.PhaseIndex != tc.phase || life.PhaseHash != phaseHash ||
				life.SpawnOverrideSlice != -1 || life.SpawnGroupName != EmptyDefinitionHash {
				t.Fatal("generated checkpoint lifetime has wrong authored map or phase/spawn", life, err)
			}
		})
	}
}

func TestAuthoredCheckpointGeneratedLifetimePreservesRulingHouseMap(t *testing.T) {
	// Independent source roster, unchanged Ruling House scene and entry phase.
	fixture := rulingHouseSource(t)
	found := false
	for _, scene := range fixture.Scenes {
		if scene.MapBubble == 4 && scene.StateIndex == 0 {
			found = true
			if scene.EntryTag != "80cb8092" || scene.StateHash != "b70d5af2" {
				t.Fatal("retained Kings Watch map changed", scene)
			}
		}
	}
	if !found {
		t.Fatal("retained Kings Watch scene is absent")
	}
	body, err := rulingHouseDefinition().Checkpoints.Generate("kings-watch")
	if err != nil {
		t.Fatal(err)
	}
	records, err := readInitialSensorRecords(body)
	if err != nil {
		t.Fatal(err)
	}
	life, err := readActivityLifetimeRecord(records[StorySensorKey{storyCommonRegistry, 16, 3}])
	if err != nil || life.MapBubble != 4 || life.Phase != ActivityLifetimeInitial || life.PhaseIndex != 3 ||
		life.PhaseHash != 0x43eacce8 || life.SpawnOverrideSlice != -1 || life.SpawnGroupName != EmptyDefinitionHash {
		t.Fatal("generated Ruling House lifetime changed map or phase/spawn", life, err)
	}
}
