package bap

import (
	"errors"
	"fmt"
	"io"
	"reflect"
	"slices"
	"strconv"
	"testing"
)

// This independent ordinary Crota terminal supplies its complete native layout.
// Only source-qualified victim combatant/member and serial change. This is an
// encoded counterfactual Chamber input, not a retail Chamber terminal packet.
func chamberNightAVTerminal(t *testing.T, trial *chamberNightAVTrial, combatant, member, serial uint32) SelectedAccountRequest {
	t.Helper()
	frame := loadFixtureBAPFrameForTest(t, "captures/rpcs3/analysis/20261007-crota-review/crota-terminal-kill-feedback.jsonl", MsgSelectedAccountReq, 2698)
	request, err := ParseSelectedAccountRequest(frame.Payload)
	if err != nil {
		t.Fatal(err)
	}
	incident, err := DecodeStoryIncident(request.Body)
	if err != nil {
		t.Fatal(err)
	}
	incident.Payload = slices.Clone(incident.Payload)
	for _, word := range [][2]uint32{{0x91f04fce, combatant}, {0x5cfe4c22, member}} {
		matches, offset := 0, 0
		for bit := 0; bit+32 <= len(incident.Payload)*8; bit++ {
			if readMSBUintBits(incident.Payload, bit, 32) == uint64(word[0]) {
				matches++
				offset = bit
			}
		}
		if matches != 1 {
			t.Fatal("independent native identity word not unique", fmt.Sprintf("%08x", word[0]), matches)
		}
		writeMSBUintBits(incident.Payload, offset, 32, uint64(word[1]))
	}
	writeMSBUintBits(incident.Payload, 0, 32, uint64(serial))
	report, err := DecodeCombatIncident(incident)
	if err != nil || report.Context.Header.Subject.Key != trial.sessions[1].selectedCore.Join.Identity.CharacterKey || report.Victim.Identity.CombatantNameHash == nil || *report.Victim.Identity.CombatantNameHash != combatant || report.Victim.Unknown10 == nil || *report.Victim.Unknown10 != member {
		t.Fatal("rebound native identities changed", err)
	}
	request.Body, err = incident.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	request.ServiceToken = trial.sessions[1].serviceToken
	return request
}

// Native80800357 desired-consumption getter, with labelled source key,
// generation and counters. The quota remains the separately published writer
// authority; counts are not inferred from this sensed state or source placements.
func chamberNightAVQuota(t *testing.T, trial *chamberNightAVTrial, key StorySensorKey, generation, sequence uint32, consumed []int32) {
	t.Helper()
	session := trial.sessions[1]
	var w SchemaBitWriter
	w.WriteUint(0, 10)
	w.WriteBit(true)
	w.WriteUint(uint64(key.Key), 32)
	w.WriteUint(uint64(key.Variant+1), 7)
	w.WriteUint(uint64(key.Index+32768), 16)
	w.WriteBit(true)
	for field := 0; field < 6; field++ {
		w.WriteBit(field == 0)
		if field == 0 {
			w.WriteUint(uint64(generation), 31)
		}
	}
	w.WriteUint(0, 2)
	w.WriteUint(0, 3)
	w.WriteBit(false)
	w.WriteBit(false)
	w.WriteBit(true)
	w.WriteUint(uint64(len(consumed)), 4)
	for _, count := range consumed {
		w.WriteUint(uint64(uint32(count)^0x80000000), 32)
	}
	w.WriteBit(false)
	w.WriteUint(uint64(sequence), 32)
	w.WriteBit(false)
	decoded, err := DecodeStorySense(w.Bytes())
	if err != nil || len(decoded.Records) != 1 || decoded.Records[0].Sensor != key {
		t.Fatal("native quota framing", err)
	}
	trial.native(t, NewSelectedAccountRequest(session.serviceToken, SAKind06, w.Bytes(), 0))
}

func TestChamberNightAVNativeWitchesRequirePublishedLiveTerminalAndRetirement(t *testing.T) {
	trial := chamberNightAVGrave(t, 0x2000000011f35ec8)
	primary := trial.sessions[1]
	sense := func(key StorySensorKey, generation, sequence uint32, vitality uint64, retired bool) {
		t.Helper()
		trial.native(t, NewSelectedAccountRequest(primary.serviceToken, SAKind06, aKellRisingActorSense(t, key, generation, sequence, vitality, retired), 0))
	}
	// A future terminal/getter pair cannot borrow a later enabled allocation.
	key := StorySensorKey{chamberNightRitual, 2, 33}
	rejected := chamberNightAVTerminal(t, trial, 0x5c8cc608, 0x9ef3847c, 1001)
	trial.native(t, rejected)
	sense(key, 1, 1, 0, true)
	if trial.activity.game.Snapshot().State["witchesCleared"] == true {
		t.Fatal("future disabled actor earned a terminal")
	}
	owner := primary.selectedCore.Join.Identity.CharacterKey
	chamberNightAVTrigger(t, trial, 1, StorySensorKey{chamberNightMission, 29, 31}, 1002, owner)
	if trial.activity.game.Snapshot().State["phase"] != "kill-witches" {
		t.Fatal("native ritual volume did not admit only Witches")
	}
	for i, witch := range chamberNightWitches {
		key := StorySensorKey{chamberNightRitual, 2, 33 + i}
		allocation := primary.selectedCore.MissionAuthority[key].(ActorSensorState)
		if !allocation.Enabled || allocation.Generation == nil {
			t.Fatal("native admitted Witch has no published generation", key)
		}
		generation := *allocation.Generation
		terminal := chamberNightAVTerminal(t, trial, 0x5c8cc608, witch.Member, uint32(1100+i))
		trial.native(t, terminal) // No bound live getter yet: this serial stays rejected.
		sense(key, generation, 10, 14, false)
		trial.native(t, terminal)
		sense(key, generation, 11, 0, true)
		if trial.activity.game.Snapshot().State["clearedActors"].(map[string]any)[witch.ID] == true {
			t.Fatal("previously rejected terminal upgraded after a getter", witch.ID)
		}
		// A new live receipt, fresh independent terminal and newer retired-zero are
		// all needed. Wrong generation cannot satisfy the final lifetime boundary.
		sense(key, generation, 12, 14, false)
		terminal = chamberNightAVTerminal(t, trial, 0x5c8cc608, witch.Member, uint32(1200+i))
		trial.native(t, terminal)
		sense(key, generation+1, 13, 0, true)
		if trial.activity.game.Snapshot().State["clearedActors"].(map[string]any)[witch.ID] == true {
			t.Fatal("foreign generation earned a Witch death", witch.ID)
		}
		sense(key, generation, 14, 0, true)
		if trial.activity.game.Snapshot().State["clearedActors"].(map[string]any)[witch.ID] != true {
			t.Fatal("qualified native terminal did not clear source Witch", witch.ID)
		}
	}
	if trial.activity.game.Snapshot().State["wave"] != float64(1) {
		t.Fatal("three distinct current native Witches did not earn first wave")
	}
	trial.sequence(t, 1, 0, 2, nil)
}

func TestChamberNightAVNativeQuotaCannotSkipTelthorTerminal(t *testing.T) {
	trial := chamberNightAVGrave(t, 0x2000000011f35ec8)
	trial.send(t, "strike.trigger", map[string]any{"name": "ritual-approach"})
	for _, name := range []string{"witch-a", "witch-b", "witch-c"} {
		trial.destroy(t, name)
	}
	primary := trial.sessions[1]
	for _, id := range []string{"wave-1", "wave-2", "wave-3"} {
		for _, group := range chamberNightEncounters[id].Groups {
			key, err := (storySensorCommand{Registry: chamberNightRitual, Name: group.Name, Family: 1}).sensorKey("chamber-night")
			if err != nil {
				t.Fatal(err)
			}
			allocation := primary.selectedCore.MissionAuthority[key].(SquadSensorState)
			if allocation.Generation == nil {
				t.Fatal("no actual current quota authority", key)
			}
			consumed := make([]int32, len(group.Counts))
			for i, count := range group.Counts {
				consumed[i] = int32(count)
			}
			chamberNightAVQuota(t, trial, key, *allocation.Generation+1, 1, consumed)
			if trial.activity.game.Snapshot().State["phase"] == "investigate-shard" {
				t.Fatal("wrong generation skipped finale")
			}
			chamberNightAVQuota(t, trial, key, *allocation.Generation, 2, consumed)
		}
	}
	if trial.activity.game.Snapshot().State["phase"] != "destroy-hive" || trial.activity.game.Snapshot().State["telthorDefeated"] == true {
		t.Fatal("quota alone became named Telthor terminal")
	}
	// Complete native ordinary kill layout has exact source combatant and member.
	// Current allocation and already-received same-generation quota form the pair.
	members := []uint32{}
	scene, _ := destinationPackageScene("chamber-night", 88)
	sourceMembers, err := missionSquadMembers("chamber-night", scene, chamberNightRitual, "sq_minibosses")
	if err != nil {
		t.Fatal(err)
	}
	for _, member := range sourceMembers {
		value, err := strconv.ParseUint(member.NameHash, 16, 32)
		if err != nil {
			t.Fatal(err)
		}
		members = append(members, uint32(value))
	}
	if len(members) != 1 {
		t.Fatal("normal Telthor category became ambiguous", members)
	}
	trial.native(t, chamberNightAVTerminal(t, trial, 0x1ba8ebe4, members[0], 2001))
	if trial.activity.game.Snapshot().State["phase"] != "investigate-shard" {
		t.Fatal("native named terminal+quota did not earn final Ghost", trial.activity.game.Snapshot().State)
	}
}

func chamberNightAVTelthorMember(t *testing.T) uint32 {
	t.Helper()
	scene, _ := destinationPackageScene("chamber-night", 88)
	members, err := missionSquadMembers("chamber-night", scene, chamberNightRitual, "sq_minibosses")
	if err != nil || len(members) != 1 {
		t.Fatal("source normal Telthor member changed", err)
	}
	value, err := strconv.ParseUint(members[0].NameHash, 16, 32)
	if err != nil {
		t.Fatal(err)
	}
	return uint32(value)
}

func chamberNightAVBoss(t *testing.T) *chamberNightAVTrial {
	t.Helper()
	trial := chamberNightAVGrave(t, 0x2000000011f35ec8)
	trial.send(t, "strike.trigger", map[string]any{"name": "ritual-approach"})
	for _, name := range []string{"witch-a", "witch-b", "witch-c"} {
		trial.destroy(t, name)
	}
	for _, id := range []string{"wave-1", "wave-2"} {
		for _, group := range chamberNightEncounters[id].Groups {
			counts := make([]int, len(group.Counts))
			for i, n := range group.Counts {
				counts[i] = int(n)
			}
			trial.clear(t, group.Name, counts)
		}
	}
	return trial
}

func TestChamberNightAVNativeTerminalFirstStillNeedsEveryCurrentQuota(t *testing.T) {
	trial := chamberNightAVBoss(t)
	trial.native(t, chamberNightAVTerminal(t, trial, 0x1ba8ebe4, chamberNightAVTelthorMember(t), 2101))
	if trial.activity.game.Snapshot().State["phase"] != "destroy-hive" {
		t.Fatal("terminal skipped current quota")
	}
	for _, group := range chamberNightEncounters["wave-3"].Groups {
		key, err := (storySensorCommand{Registry: chamberNightRitual, Name: group.Name, Family: 1}).sensorKey("chamber-night")
		if err != nil {
			t.Fatal(err)
		}
		consumed := make([]int32, len(group.Counts))
		for i, n := range group.Counts {
			consumed[i] = int32(n)
		}
		chamberNightAVQuota(t, trial, key, 1, 1, consumed)
	}
	if trial.activity.game.Snapshot().State["phase"] != "investigate-shard" {
		t.Fatal("native terminal-first pair did not earn final Ghost")
	}
	identities := trial.populations(t)
	trial.native(t, chamberNightAVTerminal(t, trial, 0x1ba8ebe4, chamberNightAVTelthorMember(t), 2101))
	if !reflect.DeepEqual(identities, trial.populations(t)) {
		t.Fatal("duplicate native terminal replaced allocation")
	}
}

func TestChamberNightAVNativeQuestUsesPublishedAuthorityDuringFailedWrites(t *testing.T) {
	for _, mode := range []string{"retirement", "new-generation", "unrelated", "prepared-only"} {
		t.Run(mode, func(t *testing.T) {
			trial := chamberNightAVBoss(t)
			key := StorySensorKey{chamberNightRitual, 1, 29}
			if mode != "retirement" {
				chamberNightAVQuota(t, trial, key, 1, 1, []int32{1})
			}
			if mode == "prepared-only" {
				chamberNightAVRewrite(t, trial, func(state map[string]any) {
					state["squads"].(map[string]any)["telthor"] = map[string]any{"cleared": true, "authorityGeneration": float64(2), "generation": float64(2), "completedGeneration": float64(2), "sequence": float64(3)}
				})
			}
			command := primarySensorCommand(chamberNightRitual, "sq_minibosses", 1, SquadSensorState{DesiredMemberCounts: resourcePointer([]int16{0})})
			if mode == "new-generation" || mode == "prepared-only" {
				command.State = SquadSensorState{DesiredMemberCounts: resourcePointer([]int16{1})}
				command.Restart = true
			}
			if mode == "unrelated" {
				command.Name = "sq_troopers_c"
			}
			project := func() error {
				trial.activity.mu.Lock()
				defer trial.activity.mu.Unlock()
				return trial.activity.projectStoryCommands(trial.ctx, "chamber-failed-"+mode, []storySensorCommand{command})
			}
			trial.connections[1].fail.Store(true)
			if err := project(); !errors.Is(err, io.ErrClosedPipe) {
				t.Fatal("control failed to prepare unwritten authority", err)
			}
			request := chamberNightAVTerminal(t, trial, 0x1ba8ebe4, chamberNightAVTelthorMember(t), 2201)
			trial.activity.mu.Lock()
			// Target the registered collector because the outer combat stats writer
			// correctly stops normal ingress first while this writer is failed.
			err := trial.activity.policy.Adapter.Input(trial.ctx, trial.activity, trial.sessions[1], request)
			trial.activity.mu.Unlock()
			if err != nil && !errors.Is(err, io.ErrClosedPipe) && !errors.Is(err, errStoryStreamPending) {
				t.Fatal(err)
			}
			terminal, _ := trial.activity.game.Snapshot().State["telthorTerminal"].(map[string]any)
			if mode == "prepared-only" {
				if terminal != nil {
					t.Fatal("unwritten generation earned a named terminal", terminal)
				}
			} else if terminal["authorityGeneration"] != float64(1) {
				t.Fatal("pending authority replaced the actual published generation", mode, terminal)
			}
			trial.connections[1].fail.Store(false)
			if err := project(); err != nil {
				t.Fatal("immutable pending retry", err)
			}
		})
	}
}

func TestChamberNightAVUnpairedQuotaReconnectReplacesOnlyUnearnedBoss(t *testing.T) {
	trial := chamberNightAVBoss(t)
	key := StorySensorKey{chamberNightRitual, 1, 29}
	before := trial.populations(t)
	// Ordinary partial/positive restoration retains the actual boss lifetime.
	chamberNightAVResume(t, trial, "grave", 88)
	if !reflect.DeepEqual(before[key], trial.populations(t)[key]) {
		t.Fatal("ordinary positive boss Resume replaced generation")
	}
	chamberNightAVQuota(t, trial, key, 1, 1, []int32{1})
	if trial.activity.game.Snapshot().State["telthorDefeated"] == true {
		t.Fatal("quota invented named death")
	}
	prior := trial.populations(t)
	chamberNightAVResume(t, trial, "grave", 88)
	after := trial.populations(t)
	if after[key].Generation != prior[key].Generation+1 || !slices.Equal(after[key].Counts, []int16{1}) {
		t.Fatal("unpaired retired boss cannot recover", prior[key], after[key])
	}
	for _, index := range []int{31, 36} {
		k := StorySensorKey{chamberNightRitual, 1, index}
		if !reflect.DeepEqual(prior[k], after[k]) {
			t.Fatal("boss recovery replaced surviving support", k, prior[k], after[k])
		}
	}
	chamberNightAVResume(t, trial, "grave", 88)
	if !reflect.DeepEqual(after[key], trial.populations(t)[key]) {
		t.Fatal("duplicate recovery replayed replacement intent")
	}
	chamberNightAVQuota(t, trial, key, 1, 2, []int32{1})
	if trial.activity.game.Snapshot().State["clearedGroups"].(map[string]any)["telthor"] == true {
		t.Fatal("old-generation quota paired with replacement")
	}
	// The old reporting socket cannot donate a late terminal while another
	// current socket owns role1. This is a labelled stale-transport control.
	primary := trial.sessions[1]
	trial.activity.sockets[0] = &Session{}
	request := chamberNightAVTerminal(t, trial, 0x1ba8ebe4, chamberNightAVTelthorMember(t), 2301)
	trial.activity.mu.Lock()
	err := trial.activity.input(trial.ctx, primary, request)
	trial.activity.mu.Unlock()
	trial.activity.sockets[0] = primary
	if err != nil && !errors.Is(err, errStoryStreamPending) {
		t.Fatal(err)
	}
	if trial.activity.game.Snapshot().State["telthorTerminal"] != nil {
		t.Fatal("prior reporting transport donated terminal")
	}
	chamberNightAVQuota(t, trial, key, after[key].Generation, 3, []int32{1})
	trial.native(t, chamberNightAVTerminal(t, trial, 0x1ba8ebe4, chamberNightAVTelthorMember(t), 2302))
	if trial.activity.game.Snapshot().State["telthorDefeated"] != true {
		t.Fatal("new published generation+fresh native quota/kill could not progress")
	}
}

func TestChamberNightAVUnpublishedQuestAuthorityCannotEarnTerminal(t *testing.T) {
	for _, mode := range []string{"unpublished", "withdrawn"} {
		t.Run(mode, func(t *testing.T) {
			trial := chamberNightAVBoss(t)
			chamberNightAVQuota(t, trial, StorySensorKey{chamberNightRitual, 1, 29}, 1, 1, []int32{1})
			core := trial.sessions[1].selectedCore
			published, withdrawn := core.Published, core.PeerWithdrawn
			if mode == "unpublished" {
				core.Published = false
			} else {
				core.PeerWithdrawn = true
			}
			input := func(serial uint32) {
				t.Helper()
				request := chamberNightAVTerminal(t, trial, 0x1ba8ebe4, chamberNightAVTelthorMember(t), serial)
				trial.activity.mu.Lock()
				err := trial.activity.policy.Adapter.Input(trial.ctx, trial.activity, trial.sessions[1], request)
				trial.activity.mu.Unlock()
				if err != nil && !errors.Is(err, errStoryStreamPending) {
					t.Fatal(err)
				}
			}
			input(2401)
			if trial.activity.game.Snapshot().State["telthorTerminal"] != nil {
				t.Fatal("unpublished or withdrawn authority earned a new terminal", mode)
			}
			core.Published, core.PeerWithdrawn = published, withdrawn
			input(2402)
			terminal, _ := trial.activity.game.Snapshot().State["telthorTerminal"].(map[string]any)
			if terminal["authorityGeneration"] != float64(1) {
				t.Fatal("current published authority could not recover after control", terminal)
			}
		})
	}
}
