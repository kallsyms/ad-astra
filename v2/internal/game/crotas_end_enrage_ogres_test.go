package game_test

import "testing"

func TestCrotaEnrageReplenishesOnlyCompletedOgrePairs(t *testing.T) {
	r := newCrotaFinaleTrial(t, false)
	r.now += 720000
	r.elapsed()
	if r.count("finale-spawn-27") != 1 || r.count("finale-spawn-29") != 1 {
		t.Fatal("enrage did not request initial pair")
	}
	report := func(index, generation, sequence, consumed int) {
		r.send("raid.finale.squad", map[string]any{"index": index, "generation": generation,
			"authorityGeneration": generation, "sequence": sequence, "quota": []int{1},
			"consumedByTemplate": []int{consumed}})
	}
	for _, index := range []int{27, 29} {
		report(index, 1, 1, 0)
	}
	report(27, 1, 2, 1)
	r.elapsed()
	if r.count("finale-spawn-27") != 1 {
		t.Fatal("one Ogre's death overlapped surviving pair")
	}
	report(29, 1, 2, 1)
	report(29, 1, 3, 1)
	if r.count("finale-spawn-27") != 1 {
		t.Fatal("completion synchronously spawned replacement")
	}
	r.reopen()
	r.elapsed()
	r.elapsed()
	if r.count("finale-spawn-27") != 2 || r.count("finale-spawn-29") != 2 {
		t.Fatal("durable replacement was lost or duplicated")
	}
	for _, index := range []int{27, 29} {
		r.send("raid.finale.squad", map[string]any{"index": index, "generation": 1,
			"authorityGeneration": 2, "sequence": 4, "quota": []int{1}, "consumedByTemplate": []int{1}})
	}
	r.elapsed()
	if r.count("finale-spawn-27") != 2 {
		t.Fatal("old depletion overlapped new live Ogres")
	}
	for _, index := range []int{27, 29} {
		report(index, 2, 5, 0)
		report(index, 2, 6, 1)
	}
	r.elapsed()
	if r.count("finale-spawn-27") != 3 || r.count("finale-spawn-29") != 3 {
		t.Fatal("enrage pressure stopped after a single replacement")
	}
}
