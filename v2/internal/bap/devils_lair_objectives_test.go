package bap

import "testing"

func TestDevilsAuthoredEncounterBindings(t *testing.T) {
	t.Parallel()
	bindings, err := devilsBindings()
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		scene, name string
		key         StorySensorKey
	}{
		{"refinery", "sq_objective_fallen01a", StorySensorKey{0x4c63792c, 1, 24}},
		{"refinery", "sq_objective_fallen03c", StorySensorKey{0x4c63792c, 1, 44}},
		{"blast", "sq_tank", StorySensorKey{0x634863c2, 1, 3}},
		{"lair", "sq_bossbattle_boss01", StorySensorKey{0xfe8501fa, 1, 3}},
	} {
		if got := bindings[tc.scene].squads[tc.key]; got != tc.name {
			t.Fatalf("%s %v =%s", tc.scene, tc.key, got)
		}
	}
	if bindings["refinery"].console != (StorySensorKey{0x4c63792c, 4, 66}) {
		t.Fatal("wrong console")
	}
}
func TestDevilsBarrierNeedsActualInteraction(t *testing.T) {
	t.Parallel()
	r := StorySenseRecord{State: 1, Enabled: true, Words: [2]uint32{1, 0}, Sequence: 2, Values: []StoryValue{{Schema: 0x80802021, Bool: true}, {Schema: 0x80802a74}}}
	if !devilsBarrierInteractionSense(r) {
		t.Fatal("completed console not recognized")
	}
	for _, change := range []func(*StorySenseRecord){func(r *StorySenseRecord) { r.Values = append([]StoryValue(nil), r.Values...); r.Values[0].Bool = false }, func(r *StorySenseRecord) { r.Enabled = false }, func(r *StorySenseRecord) { r.State = 2 }, func(r *StorySenseRecord) { r.Sequence = 0 }, func(r *StorySenseRecord) { r.Values = r.Values[:1] }, func(r *StorySenseRecord) { r.Counter = 1 }} {
		bad := r
		change(&bad)
		if devilsBarrierInteractionSense(bad) {
			t.Fatal("initial/incomplete console accepted")
		}
	}
}
