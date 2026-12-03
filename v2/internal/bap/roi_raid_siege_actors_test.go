package bap

import (
	"errors"
	"fmt"
	"io"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestROIRaidSiegeRepairCaptainsUseInstalledCandidatesAndSeparateRoutes(t *testing.T) {
	var source roiRaidAksisSource
	loadROIRaidAksisArtifact(t, "roi-raid-encounter-source.json.gz", &source)
	commands, handled, err := roiRaidSiegeCommands(game.Command{Type: "encounter.activate", Objective: "siege-repair"},
		map[string]any{"phase": "horizon", "siege": map[string]any{"stage": "repair"}})
	if err != nil || !handled || len(commands) != 3 {
		t.Fatal("repair did not publish exactly two native cohorts and their fixed Captain", err, commands)
	}
	for _, expected := range []struct {
		index, selector, attachment int
		member, combatant           uint32
	}{
		{54, 5, 3, 0xeb8cd32d, 0x387b8c7d},
		{67, 2, 0, roiRaidSiegeMeksisMember, roiRaidSiegeMeksisCombatant},
	} {
		matched := false
		for _, row := range source.Controllers {
			if row.Key != "89ee93a7" || row.Variant != 1 || row.Index != expected.index || row.Class != "808007bc" {
				continue
			}
			if len(row.Candidates) != 1 || row.Candidates[0].Member != fmt.Sprintf("%08x", expected.member) {
				t.Fatal("repair Captain member differs from the installed cohort", expected.index)
			}
			for _, tier := range row.Candidates[0].Tiers {
				if len(tier) != 1 {
					t.Fatal("Captain candidate tier is ambiguous")
				}
				initializer := 0
				for _, argument := range tier[0].Placement.Arguments {
					if argument.Schema == "80801333" && argument.Component == 32 && len(argument.Identity) == 5 &&
						argument.Identity[1] == fmt.Sprintf("%08x", expected.combatant) {
						initializer++
					}
				}
				if initializer != 1 {
					t.Fatal("Captain lacks its unique typed combatant override", expected.index)
				}
			}
			for _, command := range commands {
				if command.Name != row.Name || command.Family != 1 {
					continue
				}
				state := command.State.(SquadSensorState)
				if !command.Restart || state.AIObjective == nil || state.AIObjective.Index != 41 ||
					state.Unknown68 == nil || *state.Unknown68 != int32(expected.selector) ||
					state.ObjectiveAttachment == nil || *state.ObjectiveAttachment != int32(expected.attachment) ||
					state.DesiredMemberCounts == nil || len(*state.DesiredMemberCounts) != 1 {
					t.Fatal("Captain changed source objective or confused selector with policy row", command)
				}
				count := int16(1)
				if expected.index == 67 {
					count = 0 // The independent fixed actor owns this allocation.
				}
				if (*state.DesiredMemberCounts)[0] != count {
					t.Fatal("fixed and dynamic Captain demand overlap")
				}
				matched = true
			}
		}
		if !matched {
			t.Fatal("repair Captain has no independent installed source join", expected.index)
		}
		route := false
		for _, row := range source.Controllers {
			if row.Key == "89ee93a7" && row.Variant == 3 && row.Index == 41 {
				for _, policy := range row.AI.Policies {
					if policy.Row == expected.attachment && policy.Selector == expected.selector {
						route = len(policy.Areas) == 1
					}
				}
			}
		}
		if !route {
			t.Fatal("Captain route is not an installed policy", expected.index)
		}
	}
	actor, valid := commands[2].State.(ActorSensorState)
	if !valid || !actor.Enabled || commands[2].Name != "sq_p2_drop_squad_war_rig_cpt__captain" || commands[2].Family != 2 {
		t.Fatal("repair lacks its separate source fixed Captain")
	}
	retired, err := roiRaidSiegeRepairPopulation(true)
	if err != nil || len(retired) != 3 || retired[2].State.(ActorSensorState).Enabled {
		t.Fatal("wipe cannot retire the same fixed Captain", err)
	}
	for _, command := range retired[:2] {
		if (*command.State.(SquadSensorState).DesiredMemberCounts)[0] != 0 || !command.Restart {
			t.Fatal("wipe retains or replenishes a repair cohort")
		}
	}
}

func TestROIRaidSiegeRepairActorWaitsForWholePublicationAndFrozenRetry(t *testing.T) {
	activity, session := roiRaidSiegeMeksisFixture(t)
	delete(session.selectedCore.MissionAuthority, roiRaidSiegeMeksisKey)
	command := game.Command{ID: "siege-repair-native-publication", Type: "encounter.activate", Objective: "siege-repair"}
	if err := activity.projectROIRaid(t.Context(), command, activity.game.Snapshot().State); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("fixture did not reach its intentional failed whole write", err)
	}
	planned := session.selectedCore.MissionAuthority[roiRaidSiegeMeksisKey].(ActorSensorState)
	if planned.Generation == nil || *planned.Generation == 0 || !planned.Enabled {
		t.Fatal("repair did not retain a frozen source actor request")
	}
	input := func(sequence uint32) {
		t.Helper()
		record := StorySenseRecord{Sensor: roiRaidSiegeMeksisKey, Sequence: sequence,
			NativeFields: map[int]uint64{0: uint64(*planned.Generation), 6: 0, 8: 14, 9: 0, 10: 0, 11: 0}}
		batch := aKellRisingNativeActorBatch(t, record)
		writeMSBUintBits(batch, 0, 10, 6)
		request := NewSelectedAccountRequest(session.serviceToken, SAKind06, batch, 0)
		commitActorInputForTest(t, session.selectedCore, request)
		if err := activity.roiRaidInput(t.Context(), session, request); err != nil {
			t.Fatal(err)
		}
	}
	input(10)
	if len(activity.game.Snapshot().State["actors"].(map[string]any)) != 0 {
		t.Fatal("an unwritten actor request authorized a native lifetime")
	}
	session.conn.(*storyPartialWriteConn).fail = false
	if err := activity.projectROIRaid(t.Context(), command, activity.game.Snapshot().State); err != nil {
		t.Fatal("ordinary retry did not publish the original source cohort", err)
	}
	published := session.selectedCore.MissionAuthority[roiRaidSiegeMeksisKey].(ActorSensorState)
	if published.Generation == nil || *published.Generation != *planned.Generation {
		t.Fatal("retry manufactured another fixed actor lifetime")
	}
	input(11)
	state := activity.game.Snapshot().State
	if len(state["actors"].(map[string]any)) != 1 || state["siege"].(map[string]any)["meksisDead"] == true {
		t.Fatal("fresh published positive report failed or manufactured a terminal", state["actors"])
	}
}

func roiRaidSiegeMeksisFixture(t *testing.T) (*activityInstance, *Session) {
	t.Helper()
	activity, session := roiRaidInputFixture(t, "horizon")
	// The still-unrecovered weakpoints and wall ride are an explicit earned
	// prefix. No Captain terminal, pickup, ramp motion or installation is supplied.
	for index, event := range []struct {
		kind string
		data map[string]any
	}{
		{"roi.siege.turret", map[string]any{"turret": 0, "nativeTerminal": true}},
		{"roi.siege.turret", map[string]any{"turret": 1, "nativeTerminal": true}},
		{"roi.siege.breach", map[string]any{"nativeBreach": true}},
		{"roi.siege.repair", map[string]any{"nativeWallCrossing": true, "deadline": time.Now().Add(time.Minute).UnixMilli()}},
	} {
		event.data["epoch"], event.data["source"], event.data["generation"] = 1, event.kind, 1
		event.data["sequence"], event.data["atUnixMilli"] = index+1, time.Now().UnixMilli()
		if err := activity.game.Dispatch(t.Context(), game.Event{ID: fmt.Sprint(index), Type: event.kind, Data: event.data}); err != nil {
			t.Fatal(err)
		}
	}
	if err := activity.game.Drain(t.Context(), func(game.Command) error { return nil }); err != nil {
		t.Fatal(err)
	}
	session.selectedCore.MissionAuthority[roiRaidSiegeMeksisKey] = ActorSensorState{Enabled: true, Generation: resourcePointer(uint32(1))}
	session.selectedCore.combatAdmissionIdentity = missionCombatAdmissionIdentity(session.selectedCore.Join)
	session.resourceJoinGeneration = 1
	return activity, session
}

func TestROIRaidSiegeMeksisNeedsOwnedOrdinaryKillBetweenCurrentLiveAndRetiredActor(t *testing.T) {
	source := roiRaidOrdinaryKillFixture(t)
	for _, trial := range []struct {
		name                                   string
		report, foreign, retireFirst, allocate bool
		member, combatant, generation          uint32
		mapBubble                              int32
		allow                                  bool
	}{
		{"earned", true, false, false, true, roiRaidSiegeMeksisMember, roiRaidSiegeMeksisCombatant, 1, 23, true},
		{"no-kill", false, false, false, true, roiRaidSiegeMeksisMember, roiRaidSiegeMeksisCombatant, 1, 23, false},
		{"foreign-owner", true, true, false, true, roiRaidSiegeMeksisMember, roiRaidSiegeMeksisCombatant, 1, 23, false},
		{"retired-before-kill", true, false, true, true, roiRaidSiegeMeksisMember, roiRaidSiegeMeksisCombatant, 1, 23, false},
		{"unallocated-zero", true, false, false, false, roiRaidSiegeMeksisMember, roiRaidSiegeMeksisCombatant, 1, 23, false},
		{"wrong-member", true, false, false, true, 0xeb8cd32d, roiRaidSiegeMeksisCombatant, 1, 23, false},
		{"parts-captain", true, false, false, true, roiRaidSiegeMeksisMember, 0x387b8c7d, 1, 23, false},
		{"candidate-label", true, false, false, true, roiRaidSiegeMeksisMember, 0xc1273f93, 1, 23, false},
		{"old-life", true, false, false, true, roiRaidSiegeMeksisMember, roiRaidSiegeMeksisCombatant, 2, 23, false},
		{"replaced-admission", true, false, false, true, roiRaidSiegeMeksisMember, roiRaidSiegeMeksisCombatant, 1, 23, false},
		{"wrong-map", true, false, false, true, roiRaidSiegeMeksisMember, roiRaidSiegeMeksisCombatant, 1, 9, false},
	} {
		t.Run(trial.name, func(t *testing.T) {
			activity, session := roiRaidSiegeMeksisFixture(t)
			request := firewallAVNativeTerminal(t, source, trial.combatant, trial.member, 77)
			request = risingTideEncodeTerminalContext(t, request.Body, trial.mapBubble, 77)
			incident, _ := DecodeStoryIncident(request.Body)
			report, err := DecodeCombatIncident(incident)
			if err != nil {
				t.Fatal(err)
			}
			session.selectedCore.Join.Identity.CharacterKey = report.Context.Header.Subject.Key
			if trial.foreign {
				session.selectedCore.Join.Identity.CharacterKey++
			}
			request.ServiceToken = session.serviceToken
			input := func(sequence uint32, body uint64, retired *uint64, generation uint32) {
				t.Helper()
				fields := map[int]uint64{0: uint64(generation), 6: 0, 8: body, 11: 0}
				if retired != nil {
					fields[10] = *retired
				}
				record := StorySenseRecord{Sensor: roiRaidSiegeMeksisKey, Sequence: sequence, NativeFields: fields}
				batch := aKellRisingNativeActorBatch(t, record)
				writeMSBUintBits(batch, 0, 10, 6)
				update := NewSelectedAccountRequest(session.serviceToken, SAKind06, batch, 0)
				commitActorInputForTest(t, session.selectedCore, update)
				if err := activity.roiRaidInput(t.Context(), session, update); err != nil {
					t.Fatal(err)
				}
			}
			if trial.allocate {
				input(9, 15, resourcePointer(uint64(0)), 1)
				input(10, 14, nil, 1)
			}
			if trial.retireFirst {
				input(11, 0, resourcePointer(uint64(1)), 1)
			}
			if trial.report {
				if err := activity.roiRaidInput(t.Context(), session, request); err != nil {
					t.Fatal(err)
				}
			}
			if trial.name == "replaced-admission" {
				session.resourceJoinGeneration++
			}
			input(12, 0, resourcePointer(uint64(1)), trial.generation)
			input(13, 0, resourcePointer(uint64(1)), trial.generation)
			state := activity.game.Snapshot().State
			siege := state["siege"].(map[string]any)
			if earned := siege["meksisDead"] == true; earned != trial.allow {
				t.Fatal("Meksis terminal admission differs", trial.allow, siege, state["actors"])
			}
			if len(state["pickups"].(map[string]any)) != 0 || siege["stage"] != "repair" || state["phaseCleared"] == true {
				t.Fatal("fixed Captain terminal manufactured parts, movement or departure")
			}
			if trial.allow {
				pending := activity.game.Snapshot().Pending
				if len(pending) != 1 || pending[0].Objective != "siege-ramp" {
					t.Fatal("actual Meksis outcome did not retain its unresolved physical ramp command", pending)
				}
			}
		})
	}
}

func TestROIRaidSiegePartsCaptainNeedsExactOrdinaryKillAndCurrentOneMemberSeed(t *testing.T) {
	source := roiRaidOrdinaryKillFixture(t)
	for _, trial := range []struct {
		name                     string
		seed, generation         uint32
		member, combatant        uint32
		bubble                   int32
		quota                    int16
		kill, foreign, wantParts bool
	}{
		{"owned", 1, 1, roiRaidSiegePartsCaptainMember, roiRaidSiegePartsCaptainCombatant, 23, 1, true, false, true},
		{"no-kill", 1, 1, roiRaidSiegePartsCaptainMember, roiRaidSiegePartsCaptainCombatant, 23, 1, false, false, false},
		{"foreign", 1, 1, roiRaidSiegePartsCaptainMember, roiRaidSiegePartsCaptainCombatant, 23, 1, true, true, false},
		{"unacknowledged", 0, 1, roiRaidSiegePartsCaptainMember, roiRaidSiegePartsCaptainCombatant, 23, 1, true, false, false},
		{"old-generation", 1, 2, roiRaidSiegePartsCaptainMember, roiRaidSiegePartsCaptainCombatant, 23, 1, true, false, false},
		{"withdrawn", 1, 1, roiRaidSiegePartsCaptainMember, roiRaidSiegePartsCaptainCombatant, 23, 0, true, false, false},
		{"wrong-member", 1, 1, roiRaidSiegeMeksisMember, roiRaidSiegePartsCaptainCombatant, 23, 1, true, false, false},
		{"wrong-combatant", 1, 1, roiRaidSiegePartsCaptainMember, roiRaidSiegeMeksisCombatant, 23, 1, true, false, false},
		{"wrong-map", 1, 1, roiRaidSiegePartsCaptainMember, roiRaidSiegePartsCaptainCombatant, 9, 1, true, false, false},
	} {
		t.Run(trial.name, func(t *testing.T) {
			activity, session := roiRaidSiegeMeksisFixture(t)
			core := session.selectedCore
			core.MissionAuthority[roiRaidSiegePartsCaptainKey] = SquadSensorState{
				Generation: &trial.generation, DesiredMemberCounts: &[]int16{trial.quota},
			}
			if trial.seed != 0 {
				commitSquadSenseForGenerationTest(core, StorySenseRecord{Sensor: roiRaidSiegePartsCaptainKey,
					Sequence: 7, LoadEpoch: core.Load.Epoch, NativeFields: map[int]uint64{0: uint64(trial.seed)}})
			}
			request := firewallAVNativeTerminal(t, source, trial.combatant, trial.member, 77)
			request = risingTideEncodeTerminalContext(t, request.Body, trial.bubble, 77)
			incident, err := DecodeStoryIncident(request.Body)
			if err != nil {
				t.Fatal(err)
			}
			report, err := DecodeCombatIncident(incident)
			if err != nil {
				t.Fatal(err)
			}
			core.Join.Identity.CharacterKey = report.Context.Header.Subject.Key
			if trial.foreign {
				core.Join.Identity.CharacterKey++
			}
			request.ServiceToken = session.serviceToken
			if trial.kill {
				for range 2 {
					if err := activity.roiRaidInput(t.Context(), session, request); err != nil {
						t.Fatal(err)
					}
				}
			}
			snapshot := activity.game.Snapshot()
			identity, generation, qualified := roiRaidSiegePartsCaptain(snapshot.State)
			if qualified != trial.wantParts || (qualified && (identity != "89ee93a7:1:54" || generation != 1)) {
				t.Fatal("unexpected qualification for exact Captain", identity, generation, qualified)
			}
			if !qualified {
				if len(snapshot.Pending) != 0 {
					t.Fatal("unqualified evidence enabled parts", snapshot.Pending)
				}
				return
			}
			if len(snapshot.Pending) != 1 || snapshot.Pending[0].Objective != "siege-parts" {
				t.Fatal("Captain terminal did not publish exactly one parts command", snapshot.Pending)
			}
			parts, handled, err := roiRaidSiegeCommands(snapshot.Pending[0], snapshot.State)
			if err != nil || !handled || len(parts) != 3 {
				t.Fatal("earned terminal did not authorize the exact three part allocations", parts, handled, err)
			}
		})
	}
}
