package bap

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"testing"
)

type checkpointReceipt struct {
	Countdown struct {
		Clock int32
		Hex   string
	}
	Authority []struct {
		Frame int
		Hex   string
	}
	Release []struct {
		Kind          SelectedAccountKind
		Source, Epoch byte
		Tail          *byte
		Nonzero       map[int]byte `json:"nonzero_mask_bytes"`
	}
}

func checkpointFixture(t *testing.T) checkpointReceipt {
	t.Helper()
	b, e := os.ReadFile("../../../progress_logs/mission-player-state-20260917-evidence/devils-lair-checkpoint.json")
	if e != nil {
		t.Fatal(e)
	}
	var x checkpointReceipt
	if e = json.Unmarshal(b, &x); e != nil {
		t.Fatal(e)
	}
	return x
}
func checkpointTestContext(t *testing.T) (sceneCheckpoint, checkpointLive) {
	t.Helper()
	ref := worldReference{bubbleReference: bubbleReference{Ordinal: 16, Index: 16, Hash: 0xf70c9918, Kind: 0, Mode: 0}}
	c, e := armDevilsLairCheckpoint("blast", 3, 0, ref, "owned-death/4")
	if e != nil {
		t.Fatal(e)
	}
	members := make([]bubbleMember, 40)
	for i := range members {
		members[i].Index = -1
	}
	members[2] = bubbleMember{Index: 16, Kind: 0, Owner: 1, Group: 0, Ready: true, Unknown20: 1}
	members[5] = bubbleMember{Index: 168, Kind: 0, Owner: 1, Group: 0, Unknown20: 1, Name: []byte{1, 2, 3}}
	mask := uint32(1)
	m := towerMembership{Revision: 50, Groups: 1, Members: members, Load: make([]byte, 12), Counters: [3]*uint32{&mask, &mask, &mask}}
	return c, checkpointLive{Membership: m, Group: 0, SceneEpoch: 3, SensorEpoch: 0, Clock: 14882}
}
func checkpointTestScene(scene string, epoch byte) ([]byte, error) {
	var w SchemaBitWriter
	w.WriteUint(0, 8)
	w.WriteBit(false)
	w.WriteUint(0, 32)
	w.WriteBit(false)
	controller, _ := hex.DecodeString("d060000001116f04eaa00000008080004d8a0020472771400000000ffffffff02393b8a01fffe047277140")
	for _, r := range []struct {
		k StorySensorKey
		r initialSensorRecord
	}{{StorySensorKey{0x634863c2, 3, 0}, initialSensorRecord{[]byte{0xc0}, 2}}, {StorySensorKey{0x4786c0e0, 16, 3}, initialSensorRecord{controller, 341}}, {StorySensorKey{0x4786c0e0, 34, 1}, checkpointWipeIdleRecord(false)}} {
		w.WriteBit(true)
		w.WriteUint(uint64(r.k.Key), 32)
		w.WriteUint(uint64(r.k.Variant+1), 7)
		w.WriteUint(uint64(r.k.Index+32768), 16)
		w.WriteUint(uint64(r.r.Bits), 32)
		writeOpaqueBits(&w, r.r.Data, r.r.Bits)
	}
	w.WriteBit(false)
	return w.Bytes(), nil
}
func applyCheckpointPlan(live *checkpointLive, p checkpointPlan) {
	live.SensorEpoch = p.Next.epoch
	for _, a := range p.Actions {
		if a.Membership != nil {
			live.Membership = *a.Membership
		}
		if a.Retry != nil {
			live.SceneEpoch = p.Next.sceneEpoch + 1
		}
	}
}

func TestDevilsCheckpointNativeCountdownAndRelease(t *testing.T) {
	t.Parallel()
	x := checkpointFixture(t)
	countdown := activityDefinitions[devilsLairActivity].Checkpoints.Countdown
	state, e := checkpointCountdownState(x.Countdown.Clock, countdown)
	if e != nil {
		t.Fatal(e)
	}
	r, e := state.record(true)
	if e != nil {
		t.Fatal(e)
	}
	want, _ := hex.DecodeString(x.Countdown.Hex)
	if r.Bits != 199 || !bytes.Equal(r.Data, want) {
		t.Fatalf("countdown %x", r.Data)
	}
	for _, clock := range []int32{0, -1} {
		if _, e := checkpointCountdownState(clock, countdown); e == nil {
			t.Fatal("accepted invalid clock")
		}
	}
	var p checkpointRelease
	for _, r := range x.Release {
		if r.Kind == 0x18 {
			actual, e := p.response(r.Epoch)
			if e != nil {
				t.Fatal(e)
			}
			b := newBubbleReader(actual)
			if b.u(3) != uint64(r.Source) || b.u(8) != uint64(r.Epoch) {
				t.Fatal("prefix")
			}
			for i := 0; i < entityMaskBytes; i++ {
				if b.u(8) != uint64(r.Nonzero[i]) {
					t.Fatalf("mask byte%d", i)
				}
			}
			if !b.padding() {
				t.Fatal("tail")
			}
			continue
		}
		b := make([]byte, entityMaskBytes+1)
		b[0] = r.Source
		for i, v := range r.Nonzero {
			b[i+1] = v
		}
		if r.Tail != nil {
			b = append(b, *r.Tail)
		}
		var e error
		p, e = p.add(r.Kind, b, r.Source)
		if e != nil {
			t.Fatal(e)
		}
	}
	if _, e := (checkpointRelease{}).response(1); e == nil {
		t.Fatal("incomplete accepted")
	}
}

func TestDevilsCheckpointNativeRoundtrip(t *testing.T) {
	t.Parallel()
	c, live := checkpointTestContext(t)
	original := live.Membership.Members[5]
	p, e := c.begin(live, checkpointTestScene)
	if e != nil {
		t.Fatal(e)
	}
	if len(p.Actions) != 3 {
		t.Fatal(p.Actions)
	}
	if got := hex.EncodeToString(p.Actions[0].Membership.Load); got != "0150000744440000811c9dc5" {
		t.Fatal(got)
	}
	if got := hex.EncodeToString(p.Actions[2].Membership.Load); got != "01700007444c0411f70c9918" {
		t.Fatal(got)
	}
	applyCheckpointPlan(&live, p)
	c = p.Next
	retries, scenes := 0, 1
	for _, row := range checkpointFixture(t).Authority {
		if row.Frame < 9818 || row.Frame > 9879 {
			continue
		}
		raw, _ := hex.DecodeString(row.Hex)
		d, ok := decodeWorldAuthority(raw)
		if !ok {
			t.Fatal(row.Frame)
		}
		report := checkpointReport{Authority: &d}
		p, e = c.advance(live, report, checkpointTestScene)
		if e != nil {
			t.Fatalf("frame%d: %v", row.Frame, e)
		}
		applyCheckpointPlan(&live, p)
		c = p.Next
		// Native C20/C19 follow both coalesced 9818 C15 reports.
		if row.Frame == 9818 && len(d.SliceTransitionState) > 0 {
			p, e = c.advance(live, checkpointReport{Released: true, Purged: true}, checkpointTestScene)
			if e != nil {
				t.Fatal(e)
			}
			applyCheckpointPlan(&live, p)
			c = p.Next
		}
		for _, a := range p.Actions {
			if a.Retry != nil {
				retries++
				if a.Retry.Type != "strike.checkpoint.retry" || a.Retry.Data["epoch"] != uint64(4) {
					t.Fatal(a.Retry)
				}
			}
			if a.Kind == "scene" {
				scenes++
			}
		}
		if !reflect.DeepEqual(live.Membership.Members[5], original) {
			t.Fatal("unrelated member changed")
		}
		for _, mask := range live.Membership.Counters {
			if mask == nil || *mask != 1 {
				t.Fatal("recipient mask changed")
			}
		}
	}
	if c.step != 7 || retries != 1 || scenes != 2 {
		t.Fatalf("step%d retry%d scenes%d", c.step, retries, scenes)
	}
}

func TestDevilsCheckpointRejectsStaleOrIncomplete(t *testing.T) {
	t.Parallel()
	c, live := checkpointTestContext(t)
	before := c
	fail := func(string, byte) ([]byte, error) { return nil, fmt.Errorf("generator failed") }
	if _, e := c.begin(live, fail); e == nil {
		t.Fatal("missing scene accepted")
	}
	if !reflect.DeepEqual(before, c) {
		t.Fatal("mutated before delivery")
	}
	for _, modify := range []func(*checkpointLive){func(v *checkpointLive) { v.SceneEpoch++ }, func(v *checkpointLive) { v.SensorEpoch++ }, func(v *checkpointLive) { v.Membership.Revision = ^uint32(0) }, func(v *checkpointLive) { v.Membership.Members = nil }} {
		v := live
		modify(&v)
		if _, e := c.begin(v, checkpointTestScene); e == nil {
			t.Fatal("bad context accepted")
		}
	}
	for _, row := range checkpointFixture(t).Authority {
		raw, _ := hex.DecodeString(row.Hex)
		d, ok := decodeWorldAuthority(raw)
		if !ok {
			continue
		}
		if len(d.SliceTransitionState) > 0 {
			for n := 0; n < len(d.SliceTransitionState); n++ {
				if _, _, e := decodeCheckpointGoal(d.SliceTransitionState[:n], c.current); e == nil {
					t.Fatal("truncated goal accepted")
				}
			}
			foreign := c.current
			foreign.Hash++
			if _, _, e := decodeCheckpointGoal(d.SliceTransitionState, foreign); e == nil {
				t.Fatal("foreign goal accepted")
			}
		}
	}
	// Retrying an uncommitted plan is deterministic; a committed Begin is a no-op.
	p, e := c.begin(live, checkpointTestScene)
	if e != nil {
		t.Fatal(e)
	}
	again, e := c.begin(live, checkpointTestScene)
	if e != nil || !reflect.DeepEqual(p, again) {
		t.Fatal("retry changed plan")
	}
	applyCheckpointPlan(&live, p)
	again, e = p.Next.begin(live, checkpointTestScene)
	if e != nil || len(again.Actions) != 0 {
		t.Fatal("duplicate Begin")
	}
}

func TestDevilsCheckpointControllerLifecycle(t *testing.T) {
	t.Parallel()
	body, _ := checkpointTestScene("blast", 1)
	reset, err := devilsCheckpointSceneLifecycle(body, "blast", false)
	if err != nil {
		t.Fatal(err)
	}
	records, err := readInitialSensorRecords(reset)
	if err != nil {
		t.Fatal(err)
	}
	want, _ := hex.DecodeString("c460000001116f04eaa00000008080004d8a0020472771400000000ffffffff02393b8a01fffe047277140")
	if !bytes.Equal(records[StorySensorKey{0x4786c0e0, 16, 3}].Data, want) {
		t.Fatal("native reset controller mismatch")
	}
	resume, err := devilsCheckpointSceneLifecycle(reset, "blast", true)
	if err != nil {
		t.Fatal(err)
	}
	records, err = readInitialSensorRecords(resume)
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 2 {
		t.Fatal("resume replayed local squads")
	}
	want, _ = hex.DecodeString("d060000001116f04eaa00000008080004d8a0020472771400000000ffffffff02393b8a01fffe047277140")
	if !bytes.Equal(records[StorySensorKey{0x4786c0e0, 16, 3}].Data, want) {
		t.Fatal("native resume controller mismatch")
	}
	want, _ = hex.DecodeString("f400000001ffffffff0000000100000001000000007f000000")
	if !bytes.Equal(records[StorySensorKey{0x4786c0e0, 34, 1}].Data, want) {
		t.Fatal("native wipe clear mismatch")
	}
}

// Captured entry connections used by the checkpoint reconstruction fixtures.
// These hashes are independent of scenario state hashes and scene policy.
func checkpointSceneReference(t *testing.T, policy checkpointScenePolicy) worldReference {
	t.Helper()
	hashes := map[int32]uint32{0: 0xc22b3fee, 16: 0xf70c9918, 152: 0x3b7ef6f6, 168: 0x37565730}
	hash, ok := hashes[policy.Index]
	if !ok {
		t.Fatalf("missing fixture connection for scene %d", policy.Index)
	}
	return worldReference{bubbleReference: bubbleReference{Ordinal: policy.Index, Index: policy.Index, Hash: hash}}
}

func armDevilsLairCheckpoint(scene string, sceneEpoch uint64, sensorEpoch byte, current worldReference, ownedDeathID string) (sceneCheckpoint, error) {
	policy, supported := missionCheckpointScene("devils-lair", scene)
	if !supported {
		return sceneCheckpoint{}, fmt.Errorf("unsupported Devils Lair checkpoint scene %q", scene)
	}
	return armSceneCheckpoint(policy, "strike.checkpoint.retry", scene, sceneEpoch, sensorEpoch, current, ownedDeathID)
}
