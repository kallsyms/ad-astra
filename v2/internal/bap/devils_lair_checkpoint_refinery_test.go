package bap

import (
	"bytes"
	"encoding/hex"
	"reflect"
	"testing"
)

// Replay the verified Blast lifecycle structurally with explicit Refinery
// references. This is a reconstruction test, not a native Refinery wipe trace.
func checkpointAuthorityForScene(t *testing.T, raw []byte, policy checkpointScenePolicy) []byte {
	t.Helper()
	d, ok := decodeWorldAuthority(raw)
	if !ok {
		t.Fatal("native checkpoint authority")
	}
	old := worldReference{bubbleReference: bubbleReference{Ordinal: 16, Index: 16, Hash: 0xf70c9918}}
	target := worldReference{bubbleReference: bubbleReference{Ordinal: policy.Index, Index: policy.Index, Hash: checkpointSceneReference(t, policy).Hash}}
	for _, ref := range []*worldReference{d.Current, d.Requested} {
		if ref == nil || ref.Index < 0 {
			continue
		}
		if ref.Index != 16 || ref.Hash != old.Hash {
			t.Fatal("unexpected native reference")
		}
		ref.Index = policy.Index
		ref.Hash = checkpointSceneReference(t, policy).Hash
		if ref.Ordinal >= 0 {
			ref.Ordinal = policy.Index
		}
	}
	if len(d.SliceTransitionState) > 0 {
		phase, counter, err := decodeCheckpointGoal(d.SliceTransitionState, old)
		if err != nil {
			t.Fatal(err)
		}
		d.SliceTransitionState = checkpointGoal(phase, target, counter)
	}
	var w SchemaBitWriter
	w.WriteBit(true)
	writeWorldDelta(&w, d)
	return w.Bytes()
}

func TestDevilsCheckpointRefineryNativeEntryLifecycle(t *testing.T) {
	t.Parallel()
	entry, err := devilsRefineryCheckpointScene()
	if err != nil {
		t.Fatal(err)
	}
	initial, err := readInitialSensorRecords(entry)
	if err != nil {
		t.Fatal(err)
	}
	key := StorySensorKey{0x4786c0e0, 16, 3}
	life, err := readActivityLifetimeRecord(initial[key])
	if err != nil || life.PhaseIndex != 1 || life.MapBubble != 19 || life.PhaseHash != 0x45bc13af || life.Phase != ActivityLifetimePlaying {
		t.Fatal("Refinery entry lifecycle", life, err)
	}
	want := initial[key].Data
	wipeKey := StorySensorKey{0x4786c0e0, 34, 1}
	wantWipe, _ := hex.DecodeString("e400000001ffffffff0000000100000001000000007f000000")
	if r := initial[wipeKey]; r.Bits != 199 || !bytes.Equal(r.Data, wantWipe) {
		t.Fatal("native entry wipe")
	}
	locals := 0
	for key := range initial {
		if key.Variant == 12 || key.Variant == 15 || key.Variant == 17 {
			t.Fatal("player state retained", key)
		}
		if key.Key == 0x4c63792c {
			locals++
		} else if key.Key != 0x4786c0e0 && key.Key != 0x992bb471 && key.Key != 0x3c2f5ed5 && key.Key != 0x3c3ec728 {
			t.Fatal("foreign scene retained", key)
		}
	}
	if locals == 0 {
		t.Fatal("no refinery records")
	}
	reset, err := devilsCheckpointSceneLifecycle(entry, "refinery", false)
	if err != nil {
		t.Fatal(err)
	}
	records, err := readInitialSensorRecords(reset)
	if err != nil {
		t.Fatal(err)
	}
	for k, v := range initial {
		got := records[k]
		if k == key {
			expected := append([]byte(nil), want...)
			writeMSBUintBits(expected, 2, 4, 1)
			if !bytes.Equal(got.Data, expected) {
				t.Fatal("reset changed controller tail")
			}
		} else if k != wipeKey && (v.Bits != got.Bits || !bytes.Equal(v.Data, got.Data)) {
			t.Fatal("reset changed unrelated record", k)
		}
	}
	resume, err := devilsCheckpointSceneLifecycle(reset, "refinery", true)
	if err != nil {
		t.Fatal(err)
	}
	records, err = readInitialSensorRecords(resume)
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 2 || !bytes.Equal(records[key].Data, want) {
		t.Fatal("resume did not restore exact own controller")
	}
	if _, err = devilsCheckpointSceneLifecycle(entry, "blast", false); err == nil {
		t.Fatal("wrong controller baseline admitted")
	}
	if _, err = devilsCheckpointSceneLifecycle(entry, "lair", false); err == nil {
		t.Fatal("unsupported lair admitted")
	}
	entry[0] ^= 0xff
	again, err := devilsRefineryCheckpointScene()
	if err != nil || bytes.Equal(entry, again) {
		t.Fatal("mutable cached baseline")
	}
}

func TestDevilsCheckpointRefineryPolicyScope(t *testing.T) {
	t.Parallel()
	policy, _ := missionCheckpointScene("devils-lair", "refinery")
	ref := worldReference{bubbleReference: bubbleReference{Ordinal: 152, Index: 152, Hash: checkpointSceneReference(t, policy).Hash}}
	if _, err := armDevilsLairCheckpoint("refinery", 2, 3, ref, "owned-death"); err != nil {
		t.Fatal(err)
	}
	for _, phase := range []string{"barrier", "refinery_wave_1", "refinery_wave_2", "refinery_wave_3"} {
		if !missionCheckpointPhase("devils-lair", "refinery", phase) {
			t.Fatal(phase)
		}
	}
	for _, phase := range []string{"reach_refinery", "reach_blast", "walker", "mission_complete", "postgame", "refinery_wave_4"} {
		if missionCheckpointPhase("devils-lair", "refinery", phase) {
			t.Fatal("foreign phase", phase)
		}
	}
	for _, scene := range []string{"blast", "lair", ""} {
		if _, err := armDevilsLairCheckpoint(scene, 2, 3, ref, "owned-death"); err == nil {
			t.Fatal("wrong scene", scene)
		}
	}
	ref.Ordinal++
	if _, err := armDevilsLairCheckpoint("refinery", 2, 3, ref, "owned-death"); err == nil {
		t.Fatal("mismatched scene ordinal")
	}
}

func TestDevilsCheckpointRefineryRetainsMembershipAndMasks(t *testing.T) {
	t.Parallel()
	_, live := checkpointTestContext(t)
	policy, _ := missionCheckpointScene("devils-lair", "refinery")
	live.Membership.Members[2].Index = policy.Index
	current := worldReference{bubbleReference: bubbleReference{Ordinal: policy.Index, Index: policy.Index, Hash: checkpointSceneReference(t, policy).Hash}}
	c, err := armDevilsLairCheckpoint("refinery", live.SceneEpoch, live.SensorEpoch, current, "owned-refinery-death")
	if err != nil {
		t.Fatal(err)
	}
	unrelated := live.Membership.Members[5]
	generate := func(string, byte) ([]byte, error) {
		body, e := devilsRefineryCheckpointScene()
		if e != nil {
			return nil, e
		}
		return devilsCheckpointSceneLifecycle(body, "refinery", false)
	}
	apply := func(p checkpointPlan) {
		t.Helper()
		for _, a := range p.Actions {
			if (a.Kind == "withdraw" || a.Kind == "acquire") && a.SensorSlot != 19 {
				t.Fatal("wrong source slot", a.SensorSlot)
			}
			if a.Retry != nil && (a.Retry.Data["scene"] != "refinery" || a.Retry.Data["epoch"] != uint64(4)) {
				t.Fatal("wrong retry lifetime", a.Retry)
			}
		}
		applyCheckpointPlan(&live, p)
		c = p.Next
		if !reflect.DeepEqual(live.Membership.Members[5], unrelated) {
			t.Fatal("unrelated member changed")
		}
		for _, m := range live.Membership.Counters {
			if m == nil || *m != 1 {
				t.Fatal("recipient mask changed")
			}
		}
	}
	plan, err := c.begin(live, generate)
	if err != nil {
		t.Fatal(err)
	}
	apply(plan)
	for _, row := range checkpointFixture(t).Authority {
		raw, _ := hex.DecodeString(row.Hex)
		raw = checkpointAuthorityForScene(t, raw, policy)
		d, ok := decodeWorldAuthority(raw)
		if !ok {
			t.Fatal("transformed fixture")
		}
		plan, err = c.advance(live, checkpointReport{Authority: &d}, generate)
		if err != nil {
			t.Fatal(err)
		}
		apply(plan)
		if row.Frame == 9818 && len(d.SliceTransitionState) > 0 {
			plan, err = c.advance(live, checkpointReport{Released: true, Purged: true}, generate)
			if err != nil {
				t.Fatal(err)
			}
			apply(plan)
		}
	}
	if c.step != 7 || live.SceneEpoch != 4 {
		t.Fatal("incomplete reconstructed lifecycle", c.step)
	}
}
