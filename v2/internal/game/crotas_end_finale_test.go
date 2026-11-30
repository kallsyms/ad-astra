package game_test

import (
	"fmt"
	"maps"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

type crotaFinaleTrial struct {
	*missionHarness
	now int64
}

func newCrotaFinaleSummoningTrial(t *testing.T, hard bool) *crotaFinaleTrial {
	t.Helper()
	h := openMission(t, game.CrotasEndDefinition(hard))
	const start = int64(1700000200000)
	advanceCrotasTestToFinale(t, h.run, start)
	trial := &crotaFinaleTrial{missionHarness: h, now: start + 201000}
	trial.send("raid.finale.gather", map[string]any{"sequence": 1, "count": 1, "all": true})
	return trial
}

func newCrotaFinaleTrial(t *testing.T, hard bool) *crotaFinaleTrial {
	t.Helper()
	trial := newCrotaFinaleSummoningTrial(t, hard)
	trial.now += 8000
	trial.elapsed()
	return trial
}

func (r *crotaFinaleTrial) send(kind string, data map[string]any) {
	r.t.Helper()
	payload := map[string]any{}
	if data != nil {
		maps.Copy(payload, data)
	}
	payload["epoch"] = r.snapshot().State["sceneEpoch"]
	payload["atUnixMilli"] = r.now
	r.dispatch(kind, payload)
}

func (r *crotaFinaleTrial) finale() map[string]any {
	return r.snapshot().State["crota"].(map[string]any)
}

func (r *crotaFinaleTrial) elapsed() {
	r.send("raid.finale.elapsed", map[string]any{"revision": r.finale()["revision"]})
}

func (r *crotaFinaleTrial) sense(sequence, generation, authority int, live bool) {
	r.send("raid.finale.oversoul", map[string]any{
		"sequence": sequence, "generation": generation, "authorityGeneration": authority, "hasLiveEntity": live,
	})
}

func TestCrotasCouncilGatesSongAndRetry(t *testing.T) {
	const start = int64(1700000200000)

	t.Run("side-gates-reconnect-and-cleanup", func(t *testing.T) {
		h := openMission(t, game.CrotasEndDefinition(false))
		advanceCrotasTestToCouncil(t, h.run, start)
		report := func(kind string, side, seq, consumed, count int) {
			h.dispatch("raid.council."+kind, map[string]any{
				"epoch": 5, "side": side, "sequence": seq,
				"authorityGeneration": 1, "generation": 1,
				"quota": []int{1}, "consumedByTemplate": []int{consumed}, "referenceMatchedMemberCount": count,
				"atUnixMilli": start + 10000,
			})
		}
		h.dispatch("raid.council.start", map[string]any{"epoch": 5, "atUnixMilli": start + 6000})
		// Shrieker before Wizard does not unlock; Wizard -> Shrieker on both sides unlocks boss.
		report("shrieker", 0, 1, 0, 1)
		report("shrieker", 0, 2, 1, 0)
		if h.hasCommand("encounter.activate", "council-shrieker-cleared-0") {
			t.Fatal("Shrieker cleared before Wizard")
		}
		report("wizard", 0, 1, 0, 1)
		report("wizard", 0, 2, 1, 0)
		report("shrieker", 0, 3, 0, 1)
		report("shrieker", 0, 4, 1, 0)
		// Stale generation after observation restart cannot clear side 1.
		h.dispatch("raid.observation.restarted", map[string]any{"atUnixMilli": start + 11000})
		h.reopen()
		h.dispatch("raid.council.wizard", map[string]any{"epoch": 5, "side": 1, "sequence": 1, "authorityGeneration": 1, "generation": 0, "quota": []int{1}, "consumedByTemplate": []int{1}})
		if h.hasCommand("encounter.activate", "council-shrieker-1") {
			t.Fatal("stale generation unlocked side 1 Shrieker")
		}
		report("wizard", 1, 2, 0, 1)
		report("wizard", 1, 3, 1, 0)
		report("shrieker", 1, 1, 0, 1)
		report("shrieker", 1, 2, 1, 0)
		if h.commandCount("encounter.activate", "council-vulnerable") != 1 || h.commandCount("encounter.activate", "council-barriers-open") != 1 {
			t.Fatal("both side gates did not expose Deathsinger")
		}
		// Previous epoch kill ignored; current kill cancels song and starts cleanup.
		h.dispatch("raid.council.boss", map[string]any{"epoch": 4, "killed": true, "atUnixMilli": start + 10000})
		h.dispatch("raid.council.boss", map[string]any{"epoch": 5, "killed": true, "atUnixMilli": start + 10000})
		h.dispatch("raid.council.elapsed", map[string]any{"epoch": 5, "stage": "song", "deadline": start + 156000, "atUnixMilli": start + 156000})
		if h.commandCount("encounter.activate", "council-boss-retire") != 1 || h.hasCommand("encounter.activate", "council-song-start") {
			t.Fatal("boss defeat did not cancel song")
		}
		deadline := h.snapshot().State["council"].(map[string]any)["deadline"]
		h.dispatch("raid.council.elapsed", map[string]any{"epoch": 5, "stage": "cleanup", "deadline": deadline, "atUnixMilli": start + 200000})
		h.requirePhase("finale")
		if h.commandCount("encounter.activate", "council-cleared") != 1 {
			t.Fatal("cleanup did not emit council-cleared once")
		}
	})

	t.Run("song-schedule-and-retry", func(t *testing.T) {
		for _, hard := range []bool{false, true} {
			t.Run(fmt.Sprintf("hard=%t", hard), func(t *testing.T) {
				h := openMission(t, game.CrotasEndDefinition(hard))
				advanceCrotasTestToCouncil(t, h.run, start)
				started := start + 6000
				deadline := started + 150000
				if hard {
					deadline = started + 90000
				}
				h.dispatch("raid.council.start", map[string]any{"epoch": 5, "atUnixMilli": started})
				h.reopen()
				h.dispatch("raid.observation.restarted", map[string]any{"atUnixMilli": started + 1000})
				h.dispatch("raid.council.elapsed", map[string]any{"epoch": 5, "stage": "song", "deadline": deadline, "atUnixMilli": deadline - 1})
				if h.hasCommand("encounter.activate", "council-song-start") {
					t.Fatal("early callback started song")
				}
				h.dispatch("raid.council.elapsed", map[string]any{"epoch": 5, "stage": "song", "deadline": deadline, "atUnixMilli": deadline})
				if h.commandCount("encounter.activate", "council-song-start") != 1 {
					t.Fatal("song did not start once at deadline")
				}
				h.dispatch("combat.report", map[string]any{"kind": "death", "solo": true})
				h.dispatch("raid.checkpoint.retry", map[string]any{"scene": "council", "epoch": 6})
				if h.commandCount("encounter.activate", "council-boss-retire") != 1 {
					t.Fatal("retry did not cancel song")
				}
			})
		}
	})
}

func TestCrotasFinaleMovementBoomersAndCompletion(t *testing.T) {
	t.Run("movement-ogres-and-completion", func(t *testing.T) {
		r := newCrotaFinaleTrial(t, false)
		if r.commandCount("encounter.activate", "finale-spawn-9") != 1 || r.commandCount("encounter.activate", "finale-combat-normal") != 1 {
			t.Fatal("summon did not open normal combat once")
		}
		// Center -> right -> center -> left; movement spawns paired Ogres without re-summoning Crota.
		for _, pos := range []int{1, 0, 2} {
			r.now += 60000
			r.elapsed()
			if r.commandCount("encounter.activate", fmt.Sprintf("finale-position-%d", pos)) != 1 {
				t.Fatalf("missing finale-position-%d", pos)
			}
		}
		if r.commandCount("encounter.activate", "finale-spawn-27") != 1 || r.commandCount("encounter.activate", "finale-spawn-29") != 1 {
			t.Fatal("movement did not spawn paired Ogres")
		}
		defeat := func(index int) {
			r.send("raid.finale.squad", map[string]any{"index": index, "sequence": 1, "authorityGeneration": 1, "generation": 1, "quota": []int{1}, "consumedByTemplate": []int{0}, "referenceMatchedMemberCount": 1})
			r.send("raid.finale.squad", map[string]any{"index": index, "sequence": 2, "authorityGeneration": 1, "generation": 1, "quota": []int{1}, "consumedByTemplate": []int{1}, "referenceMatchedMemberCount": 0})
		}
		defeat(11)
		r.now += 60000
		r.elapsed()
		if r.commandCount("encounter.activate", "finale-spawn-11") != 1 {
			t.Fatal("Swordbearer replaced while Ogres alive")
		}
		defeat(27)
		defeat(29)
		if r.commandCount("encounter.activate", "finale-spawn-11") != 2 {
			t.Fatal("both Ogre kills did not release next Swordbearer")
		}
		r.send("raid.finale.boss", map[string]any{"killed": true})
		r.requirePhase("mission_complete")
		r.dispatch("mission.countdown.elapsed", nil)
		r.dispatch("mission.countdown.elapsed", nil)
		r.requirePhase("postgame")
		if r.commandCount("activity.results", "") != 1 {
			t.Fatal("results handoff not once-only")
		}
	})

	t.Run("boomers-and-gatekeeper-followup", func(t *testing.T) {
		for _, hard := range []bool{false, true} {
			t.Run(fmt.Sprintf("hard=%t", hard), func(t *testing.T) {
				r := newCrotaFinaleTrial(t, hard)
				wantGK := 0
				if hard {
					wantGK = 1
				}
				if r.commandCount("encounter.activate", "finale-spawn-37") != wantGK {
					t.Fatal("wrong hard-mode Gatekeeper spawn policy")
				}
				report := func(index, seq, gen, auth, quota, consumed int) {
					r.send("raid.finale.squad", map[string]any{
						"index": index, "sequence": seq, "generation": gen, "authorityGeneration": auth,
						"quota": []int{quota}, "consumedByTemplate": []int{consumed}, "referenceMatchedMemberCount": quota - consumed,
					})
				}
				// Swordbearer death retires hard-mode Gatekeeper.
				report(11, 1, 1, 1, 1, 0)
				report(11, 2, 1, 1, 1, 1)
				if r.commandCount("encounter.activate", "finale-clear-37") != wantGK {
					t.Fatal("Swordbearer death did not retire Gatekeeper")
				}
				// Boomer pair clear spawns Wizard/Knight once across reconnect.
				report(19, 1, 1, 1, 2, 0)
				report(19, 2, 1, 1, 2, 1)
				if r.hasCommand("encounter.activate", "finale-spawn-32") {
					t.Fatal("partial Boomer pair spawned Knight")
				}
				report(19, 3, 1, 1, 2, 2)
				r.send("raid.observation.restarted", nil)
				r.reopen()
				report(20, 1, 1, 1, 2, 0)
				report(20, 2, 1, 1, 2, 2)
				if r.commandCount("encounter.activate", "finale-spawn-32") != 1 || r.commandCount("encounter.activate", "finale-spawn-31") != 1 {
					t.Fatal("Boomer tower follow-ups missing or duplicated")
				}
			})
		}
	})

	t.Run("retry-discards-old-summon", func(t *testing.T) {
		r := newCrotaFinaleSummoningTrial(t, true)
		r.send("combat.report", map[string]any{"kind": "death", "solo": true})
		r.dispatch("raid.checkpoint.retry", map[string]any{"scene": "finale", "epoch": 7})
		r.dispatch("raid.finale.elapsed", map[string]any{"epoch": 6, "revision": 1, "atUnixMilli": r.now + 100000})
		if r.finale()["stage"] != "waiting" || r.finale()["deadline"] != nil {
			t.Fatal("old summon escaped checkpoint retry")
		}
	})
}

func TestCrotasOversoulEnrageAndVitality(t *testing.T) {
	t.Run("oversoul-cancellation-deadline-and-wipe", func(t *testing.T) {
		r := newCrotaFinaleTrial(t, false)
		r.send("combat.report", map[string]any{"kind": "death", "personal": false})
		if r.hasCommand("encounter.activate", "finale-oversoul-start") {
			t.Fatal("non-personal death triggered Oversoul")
		}
		r.send("combat.report", map[string]any{"kind": "death", "personal": true})
		r.send("combat.report", map[string]any{"kind": "death", "personal": true})
		if r.commandCount("encounter.activate", "finale-oversoul-start") != 1 {
			t.Fatal("concurrent deaths overlapped Oversoul")
		}
		r.sense(1, 3, 4, true)
		r.sense(2, 4, 4, false)
		if r.hasCommand("encounter.activate", "finale-oversoul-clear") {
			t.Fatal("stale generation or initial absence cancelled Oversoul")
		}
		r.sense(3, 4, 4, true)
		r.send("raid.observation.restarted", nil)
		r.reopen()
		r.sense(1, 4, 4, false)
		if r.hasCommand("encounter.activate", "finale-oversoul-clear") {
			t.Fatal("reconnect borrowed old live witness")
		}
		r.sense(2, 4, 4, true)
		r.sense(3, 4, 4, false)
		if r.commandCount("encounter.activate", "finale-oversoul-clear") != 1 {
			t.Fatal("witnessed destruction did not cancel Oversoul")
		}
		r.now += 15000
		r.elapsed()
		if r.hasCommand("encounter.activate", "finale-oversoul-impact") {
			t.Fatal("cancelled Oversoul fired impact")
		}

		// Solo wipe retires active Oversoul immediately.
		r2 := newCrotaFinaleTrial(t, false)
		r2.send("combat.report", map[string]any{"kind": "death", "personal": true})
		r2.send("combat.report", map[string]any{"kind": "death", "personal": true, "solo": true})
		r2.now += 15000
		r2.elapsed()
		if r2.commandCount("encounter.activate", "finale-oversoul-clear") != 1 || r2.hasCommand("encounter.activate", "finale-oversoul-impact") {
			t.Fatal("solo wipe did not retire Oversoul")
		}
	})

	t.Run("enrage-ogres-and-oversoul-replenishment", func(t *testing.T) {
		r := newCrotaFinaleTrial(t, false)
		r.now += 720000
		r.elapsed()
		if r.commandCount("encounter.activate", "finale-oversoul-start") != 1 ||
			r.commandCount("encounter.activate", "finale-spawn-27") != 1 ||
			r.commandCount("encounter.activate", "finale-spawn-29") != 1 {
			t.Fatal("enrage did not summon Oversoul and Ogre pair")
		}
		// Destroyed Oversoul during enrage spawns replacement; boss kill stops Oversouls.
		r.sense(1, 1, 1, true)
		r.sense(2, 1, 1, false)
		if r.commandCount("encounter.activate", "finale-oversoul-start") != 2 {
			t.Fatal("enrage did not replace destroyed Oversoul")
		}
		// Completed Ogre pair replenishes on next elapsed tick.
		for _, idx := range []int{27, 29} {
			r.send("raid.finale.squad", map[string]any{"index": idx, "generation": 1, "authorityGeneration": 1, "sequence": 1, "quota": []int{1}, "consumedByTemplate": []int{0}})
			r.send("raid.finale.squad", map[string]any{"index": idx, "generation": 1, "authorityGeneration": 1, "sequence": 2, "quota": []int{1}, "consumedByTemplate": []int{1}})
		}
		r.reopen()
		r.elapsed()
		if r.commandCount("encounter.activate", "finale-spawn-27") != 2 || r.commandCount("encounter.activate", "finale-spawn-29") != 2 {
			t.Fatal("enrage did not replenish completed Ogre pair")
		}
		r.send("raid.finale.boss", map[string]any{"killed": true})
		r.requirePhase("mission_complete")
	})

	t.Run("hard-low-health-enrage-waits-for-shield-recovery", func(t *testing.T) {
		r := newCrotaFinaleSummoningTrial(t, true)
		// Early binding during summoning does not trigger enrage until combat shield recovery.
		r.send("raid.finale.vitality", map[string]any{"sequence": 1, "generation": 1, "authorityGeneration": 1, "bodyVitality": 15, "shieldVitality": 15, "retired": false})
		r.send("raid.finale.vitality", map[string]any{"sequence": 2, "authorityGeneration": 1, "bodyVitality": 2, "shieldVitality": 15, "retired": false})
		if r.hasCommand("encounter.activate", "finale-enraged") {
			t.Fatal("summoning vitality triggered enrage")
		}
		r.reopen()
		r.now += 8000
		r.elapsed()
		r.send("raid.finale.vitality", map[string]any{"sequence": 3, "authorityGeneration": 1, "bodyVitality": 2, "shieldVitality": 0, "retired": false})
		if r.hasCommand("encounter.activate", "finale-enraged") {
			t.Fatal("shield-down damage triggered enrage early")
		}
		r.send("raid.finale.vitality", map[string]any{"sequence": 4, "authorityGeneration": 1, "shieldVitality": 15, "retired": false})
		if r.commandCount("encounter.activate", "finale-enraged") != 1 {
			t.Fatal("shield recovery at low health did not trigger hard enrage once")
		}
		// Normal mode never triggers low-health enrage.
		norm := newCrotaFinaleTrial(t, false)
		norm.send("raid.finale.vitality", map[string]any{"sequence": 1, "generation": 1, "authorityGeneration": 1, "bodyVitality": 15, "shieldVitality": 15, "retired": false})
		norm.send("raid.finale.vitality", map[string]any{"sequence": 2, "generation": 1, "authorityGeneration": 1, "bodyVitality": 2, "shieldVitality": 15, "retired": false})
		if norm.hasCommand("encounter.activate", "finale-enraged") {
			t.Fatal("Normal mode received Hard enrage")
		}
	})
}
