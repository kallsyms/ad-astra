package game_test

import (
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func swordCrotaTrial(t *testing.T) (*game.Instance, func(string, map[string]any)) {
	t.Helper()
	run, send := authoredMissionTrial(t, game.SwordCrotaDefinition())
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "hellmouth"})
	return run, send
}

func swordCrotaBanukTerminal(send func(string, map[string]any), generation int) {
	send("strike.quest.kill", map[string]any{"name": "banuk", "combatantHash": uint32(0xeb3f498b), "authorityGeneration": generation})
}

func swordCrotaQuota(send func(string, map[string]any), name string, generation, sequence int, quota, consumed []int) {
	send("strike.squad", map[string]any{"name": name, "sequence": sequence, "generation": generation,
		"authorityGeneration": generation, "quota": quota, "consumedByTemplate": consumed})
}

func swordCrotaIntro(t *testing.T) (*game.Instance, func(string, map[string]any)) {
	t.Helper()
	run, send := swordCrotaTrial(t)
	swordCrotaBanukTerminal(send, 1)
	swordCrotaQuota(send, "banuk", 1, 1, []int{2, 1}, []int{0, 1})
	send("strike.scene.ready", map[string]any{"id": "gatehouse"})
	worldsGraveDestroy(send, "overlook-knight", false)
	worldsGraveDestroy(send, "wizard", true)
	swordCrotaQuota(send, "sq_chainroom_melee1", 1, 1, []int{1, 1}, []int{1, 1})
	swordCrotaQuota(send, "sq_chainroom_support1", 1, 1, []int{1}, []int{1})
	if run.Snapshot().State["phase"] != "claim-sword" {
		t.Fatal("intro did not earn relic availability")
	}
	return run, send
}

func swordCrotaHeld(send func(string, map[string]any), changes map[string]any) {
	data := map[string]any{"name": "sword", "sequence": 1, "authorityGeneration": 1, "generation": 1,
		"hasLiveEntity": true, "hasParent": true, "parentIsSelectedCharacter": true,
		"parentCharacterKey": "2000000000000009", "parentPlayerSensor": map[string]any{"registry": uint32(0x4786c0e0), "family": 12, "index": 5}}
	for key, value := range changes {
		data[key] = value
	}
	send("strike.object", data)
}

func TestSwordCrotaBanukRequiresNamedTerminalAndCurrentCategoryInEitherOrder(t *testing.T) {
	for _, firstTerminal := range []bool{false, true} {
		run, send := swordCrotaTrial(t)
		if firstTerminal {
			swordCrotaBanukTerminal(send, 3)
		} else {
			swordCrotaQuota(send, "banuk", 3, 1, []int{2, 1}, []int{0, 1})
		}
		if run.Snapshot().State["banukDefeated"] == true {
			t.Fatal("one partial proof defeated Banuk")
		}
		if firstTerminal {
			swordCrotaQuota(send, "banuk", 3, 1, []int{2, 1}, []int{0, 1})
		} else {
			swordCrotaBanukTerminal(send, 3)
		}
		if run.Snapshot().State["phase"] != "reach-gatehouse" {
			t.Fatal("matching named terminal/category did not progress")
		}
	}
}

func TestSwordCrotaBanukRejectsQuotaOnlyAcolyteAndPriorGeneration(t *testing.T) {
	run, send := swordCrotaTrial(t)
	swordCrotaQuota(send, "banuk", 1, 1, []int{2, 1}, []int{2, 1})
	if run.Snapshot().State["banukDefeated"] == true {
		t.Fatal("quota including failed placement became Banuk death")
	}
	swordCrotaBanukTerminal(send, 2)
	if run.Snapshot().State["banukDefeated"] == true {
		t.Fatal("terminal borrowed another generation")
	}
	swordCrotaQuota(send, "banuk", 2, 2, []int{2, 1}, []int{2, 0})
	if run.Snapshot().State["banukDefeated"] == true {
		t.Fatal("Acolyte category replaced Banuk consumption")
	}
	send("strike.observation.restarted", nil)
	send("strike.scene.ready", map[string]any{"id": "hellmouth"})
	swordCrotaQuota(send, "banuk", 2, 3, []int{2, 1}, []int{2, 1})
	if run.Snapshot().State["banukDefeated"] == true {
		t.Fatal("partial terminal crossed Resume")
	}
}

func TestSwordCrotaClaimRejectsDeadForeignMissingAndStaleAttachments(t *testing.T) {
	for name, changes := range map[string]map[string]any{
		"dead": {"hasLiveEntity": false}, "unparented": {"hasParent": false},
		"foreign": {"parentIsSelectedCharacter": false}, "no_roster": {"parentPlayerSensor": nil},
		"empty_parent":     {"parentCharacterKey": "0000000000000000"},
		"wrong_generation": {"generation": 2}, "old_observation": {"observationEpoch": -1},
		"wrong_scene": {"scene": "hellmouth"}, "missing_name": {"name": "drop"},
	} {
		t.Run(name, func(t *testing.T) {
			run, send := swordCrotaIntro(t)
			swordCrotaHeld(send, changes)
			if run.Snapshot().State["swordClaimed"] == true {
				t.Fatal("invalid parent observation claimed relic")
			}
		})
	}
}

func swordCrotaPractice(send func(string, map[string]any)) {
	swordCrotaQuota(send, "sq_chainroom_wave0_melee3", 1, 1, []int{1, 1}, []int{1, 1})
	swordCrotaQuota(send, "sq_chainroom_wave0_support2", 1, 1, []int{1, 1}, []int{1, 1})
}

// The independent20261022 AV source fixture records the two guide contracts,
// qualified source footage and numbered native wave identities. The old
// AnyOrder case asserted our all-at-once policy, not a retail observation.
func TestSwordCrotaClaimPracticeThenEarnedPrinceTerminals(t *testing.T) {
	for _, attemptFuture := range []bool{false, true} {
		run, send := swordCrotaIntro(t)
		worldsGraveDestroy(send, "prince-1", false)
		if run.Snapshot().State["completed"] == true {
			t.Fatal("Prince report before claim completed activity")
		}
		swordCrotaHeld(send, nil)
		if run.Snapshot().State["phase"] != "practice" {
			t.Fatal("qualified selected parent did not claim relic")
		}
		swordCrotaHeld(send, map[string]any{"sequence": 2})
		swordCrotaHeld(send, map[string]any{"sequence": 3, "hasParent": false, "parentIsSelectedCharacter": false})
		if attemptFuture {
			worldsGraveDestroy(send, "prince-3", false)
		}
		if run.Snapshot().State["princeStage"] != float64(0) {
			t.Fatal("unearned terminal skipped practice")
		}
		swordCrotaPractice(send)
		for i, actor := range []string{"prince-1", "prince-2", "prince-3"} {
			if attemptFuture && i < 2 {
				worldsGraveDestroy(send, "prince-3", false)
			}
			worldsGraveDestroy(send, actor, i == 1)
			if i < 2 && run.Snapshot().State["completed"] == true {
				t.Fatal("fewer than three distinct deaths completed activity")
			}
		}
		state := run.Snapshot().State
		if state["completed"] != true || state["stats"].(map[string]any)["kills"] != float64(0) {
			t.Fatal("three destructions did not complete independently of player attribution", state)
		}
		counts := map[string]int{}
		for _, command := range run.Snapshot().Pending {
			counts[command.Type]++
		}
		if counts["activity.complete"] != 1 || counts["strike.quest.credit"] != 1 {
			t.Fatal("completion credit was not once-only", counts)
		}
		send("mission.countdown.elapsed", nil)
		if run.Snapshot().State["phase"] != "postgame" {
			t.Fatal("results did not follow automatic mission end")
		}
	}
}

func TestSwordCrotaResumeRetainsClaimAndClearsOnlyTransientObservationProof(t *testing.T) {
	run, send := swordCrotaIntro(t)
	swordCrotaHeld(send, nil)
	swordCrotaPractice(send)
	worldsGraveDestroy(send, "prince-1", false)
	send("strike.observation.restarted", nil)
	state := run.Snapshot().State
	if state["scene"] != "" || state["swordClaimed"] != true || state["clearedActors"].(map[string]any)["prince-1"] != true || state["princeStage"] != float64(2) {
		t.Fatal("Resume lost earned claim/death or kept admitted scene")
	}
	swordCrotaHeld(send, nil)
	send("strike.scene.ready", map[string]any{"id": "gatehouse"})
	if run.Snapshot().State["phase"] != "princes" {
		t.Fatal("fresh same-scene admission did not restore Princes")
	}
	worldsGraveDestroy(send, "prince-2", false)
	worldsGraveDestroy(send, "prince-3", false)
	if run.Snapshot().State["completed"] != true {
		t.Fatal("remaining actual deaths after Resume did not complete")
	}
}

func TestSwordCrotaRecoveryRequiresPresentDeadGetterAfterLiveAndDoesNotUnclaim(t *testing.T) {
	run, send := swordCrotaIntro(t)
	swordCrotaHeld(send, nil)
	swordCrotaHeld(send, map[string]any{"sequence": 2, "hasLiveEntity": false, "hasParent": false, "boundDead": true})
	send("strike.carry.batch-complete", map[string]any{"resourceJoin": "0000000000000001", "boundDeaths": []map[string]any{
		{"name": "sword", "authorityGeneration": 1, "sequence": 2},
	}})
	state := run.Snapshot().State
	if state["swordClaimed"] != true || state["carryRecoveryRequests"].(map[string]any)["sword"] == nil {
		t.Fatal("dead relic did not request guarded recovery or revoked earned claim")
	}
}
