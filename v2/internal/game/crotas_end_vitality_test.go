package game_test

import "testing"

func TestCrotaEarlyActorBindingSurvivesSparseCombatVitality(t *testing.T) {
	r := newCrotaFinaleSummoningTrial(t, true)
	r.send("raid.finale.vitality", map[string]any{"sequence": 1, "generation": 1,
		"authorityGeneration": 1, "bodyVitality": 15, "shieldVitality": 15, "retired": false})
	// Even an intermediate value during summoning must not release combat policy.
	r.send("raid.finale.vitality", map[string]any{"sequence": 2,
		"authorityGeneration": 1, "bodyVitality": 2, "shieldVitality": 15, "retired": false})
	if r.count("finale-enraged") != 0 {
		t.Fatal("summoning vitality triggered combat before its release")
	}
	r.reopen()
	r.now += 8000
	r.elapsed()
	r.send("raid.finale.vitality", map[string]any{"sequence": 3,
		"authorityGeneration": 1, "bodyVitality": 2, "shieldVitality": 0, "retired": false})
	if r.count("finale-enraged") != 0 {
		t.Fatal("shield-down damage shortened the sword window")
	}
	r.send("raid.finale.vitality", map[string]any{"sequence": 4,
		"authorityGeneration": 1, "shieldVitality": 15, "retired": false})
	if r.count("finale-enraged") != 1 {
		t.Fatal("generation acknowledged during summoning was lost before sparse combat recovery")
	}
}

func TestCrotaHardLowHealthWaitsForNativeRecovery(t *testing.T) {
	r := newCrotaFinaleTrial(t, true)
	health := func(sequence int, fields map[string]any) {
		fields["sequence"], fields["authorityGeneration"] = sequence, 4
		if _, ok := fields["retired"]; !ok {
			fields["retired"] = false
		}
		r.send("raid.finale.vitality", fields)
	}
	health(1, map[string]any{"generation": 3, "bodyVitality": 2, "shieldVitality": 15})
	health(2, map[string]any{"generation": 4, "bodyVitality": 15, "shieldVitality": 15})
	health(3, map[string]any{"bodyVitality": 3, "shieldVitality": 15})
	health(4, map[string]any{"bodyVitality": 2})
	if r.count("finale-enraged") != 0 {
		t.Fatal("old generation, full/above-threshold health or old shield state triggered enrage")
	}
	health(5, map[string]any{"shieldVitality": 0})
	health(4, map[string]any{"shieldVitality": 15})
	if r.count("finale-enraged") != 0 {
		t.Fatal("stale shield report shortened native vulnerability")
	}
	// A reconnect must not combine an old low-health witness with a new
	// manager's synthetic full-shield default while its actor is unbound.
	r.send("raid.observation.restarted", map[string]any{})
	r.reopen()
	health(1, map[string]any{"shieldVitality": 15})
	health(2, map[string]any{"generation": 4, "bodyVitality": 15, "shieldVitality": 15})
	health(3, map[string]any{"bodyVitality": 2, "shieldVitality": 0})
	health(4, map[string]any{"retired": true})
	health(5, map[string]any{"shieldVitality": 15})
	if r.count("finale-enraged") != 0 {
		t.Fatal("observer replacement or retirement retained an unsafe health witness")
	}
	health(6, map[string]any{"bodyVitality": 2, "shieldVitality": 0})
	health(7, map[string]any{"shieldVitality": 15})
	health(8, map[string]any{"bodyVitality": 1, "shieldVitality": 15})
	r.elapsed()
	if r.count("finale-enraged") != 1 || r.count("finale-oversoul-start") != 1 ||
		r.count("finale-spawn-27") != 1 || r.count("finale-spawn-29") != 1 {
		t.Fatal("living low-health recovery did not enter enrage exactly once")
	}
	if r.g.Snapshot().State["phase"] != "finale" {
		t.Fatal("health threshold incorrectly completed raid")
	}
}

func TestCrotaVitalityCannotCompleteOrEnrageNormal(t *testing.T) {
	for _, hard := range []bool{false, true} {
		r := newCrotaFinaleTrial(t, hard)
		for sequence, raw := range []int{15, 0} {
			r.send("raid.finale.vitality", map[string]any{"sequence": sequence + 1, "generation": 1,
				"authorityGeneration": 1, "bodyVitality": raw, "shieldVitality": 15, "retired": false})
		}
		if !hard {
			r.send("raid.finale.vitality", map[string]any{"sequence": 3, "generation": 1,
				"authorityGeneration": 1, "bodyVitality": 2, "shieldVitality": 15, "retired": false})
		}
		if r.count("finale-enraged") != 0 || r.g.Snapshot().State["phase"] != "finale" {
			t.Fatal("synthetic extrema caused progression or Normal received Hard policy")
		}
	}
}
