package bap

import (
	"bytes"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"reflect"
	"testing"
)

//go:embed testdata/devils_lair_z_checkpoint_repeat.json
var devilsZCheckpointRepeat []byte

type zCheckpointRow struct {
	Frame int
	Hex   string
}

func zCheckpointReports(t *testing.T) ([]zCheckpointRow, zCheckpointRow) {
	t.Helper()
	var fixture struct {
		First       []zCheckpointRow
		SecondStart zCheckpointRow `json:"second_start"`
	}
	if err := json.Unmarshal(devilsZCheckpointRepeat, &fixture); err != nil {
		t.Fatal(err)
	}
	return fixture.First, fixture.SecondStart
}
func zCheckpointAuthority(t *testing.T, row zCheckpointRow) worldAuthority {
	t.Helper()
	raw, err := hex.DecodeString(row.Hex)
	if err != nil {
		t.Fatal(err)
	}
	d, ok := decodeWorldAuthority(raw)
	if !ok {
		t.Fatalf("Z frame%d", row.Frame)
	}
	return d
}
func zCheckpointContext(t *testing.T) (devilsLairCheckpoint, devilsCheckpointLive) {
	t.Helper()
	_, live := checkpointTestContext(t)
	ref := worldReference{bubbleReference: bubbleReference{Ordinal: 168, Index: 168, Hash: 0x37565730}}
	live.Membership.Members[2].Index = 168
	live.Membership.Members[5].Index = 16
	c, err := armDevilsLairCheckpoint("lair", live.SceneEpoch, live.SensorEpoch, ref, "Z/death1")
	if err != nil {
		t.Fatal(err)
	}
	p, err := c.begin(live, checkpointTestScene)
	if err != nil {
		t.Fatal(err)
	}
	applyCheckpointPlan(&live, p)
	return p.Next, live
}

func TestDevilsCheckpointZSecondExtraScalar(t *testing.T) {
	_, row := zCheckpointReports(t)
	d := zCheckpointAuthority(t, row)
	// The old decoder rejects this exact second-reset report solely on field1=2.
	phase, counter, err := decodeDevilsCheckpointExtra(d.ResetState)
	if err != nil || phase != 1 || counter != 2147557106 {
		t.Fatalf("Z frame12517 Extra: phase%d counter%d %v", phase, counter, err)
	}
}

func TestDevilsCheckpointZRepeatedOperation(t *testing.T) {
	rows, second := zCheckpointReports(t)
	c, live := zCheckpointContext(t)
	advance := func(d worldAuthority) devilsCheckpointPlan {
		t.Helper()
		before := c
		p, err := c.advance(live, devilsCheckpointReport{Authority: &d, Released: true, Purged: true}, checkpointTestScene)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(c, before) {
			t.Fatal("planner mutated source")
		}
		applyCheckpointPlan(&live, p)
		c = p.Next
		return p
	}
	// First iteration is Z's captured complete first reset. Remaining iterations
	// reuse its handshake shape with explicit synthetic opaque-byte/counter values.
	// Only the second iteration's opening report is actual Z12517.
	for iteration, field1 := range []byte{1, 2, 173, 255, 0} {
		counter := uint32(2147550425)
		if iteration > 0 {
			var err error
			c, err = armDevilsLairCheckpoint("lair", live.SceneEpoch, live.SensorEpoch, c.current, fmt.Sprintf("Z/death%d", iteration+1))
			if err != nil {
				t.Fatal(err)
			}
			if c.haveExtra || c.haveGoal || c.observed.ResetState != nil || c.resetUnknown01 != 0 {
				t.Fatal("new operation inherited old state")
			}
			p, err := c.begin(live, checkpointTestScene)
			if err != nil {
				t.Fatal(err)
			}
			applyCheckpointPlan(&live, p)
			c = p.Next
			counter = uint32(2147557106 + iteration - 1)
			start := zCheckpointAuthority(t, second)
			if iteration > 1 {
				start.ResetState = devilsCheckpointExtraFields(1, field1, counter)
				start.SliceTransitionState = devilsCheckpointGoal(1, c.current, counter)
			}
			advance(start)
			before := c
			for _, bad := range []worldAuthority{
				{ResetState: devilsCheckpointExtraFields(2, field1^1, counter)},
				{ResetState: devilsCheckpointExtraFields(2, field1, counter-1)},
			} {
				if _, err := c.advance(live, devilsCheckpointReport{Authority: &bad}, checkpointTestScene); err == nil {
					t.Fatal("mixed Extra operation accepted")
				}
				if !reflect.DeepEqual(c, before) {
					t.Fatal("rejected delta changed operation")
				}
			}
		}
		retries, echoes := 0, 0
		for _, row := range rows {
			d := zCheckpointAuthority(t, row)
			if iteration > 0 {
				if len(d.ResetState) > 0 {
					phase, _, _ := decodeDevilsCheckpointExtra(d.ResetState)
					d.ResetState = devilsCheckpointExtraFields(phase, field1, counter)
				}
				if len(d.SliceTransitionState) > 0 {
					phase, _, err := decodeDevilsCheckpointGoal(d.SliceTransitionState, c.current)
					if err != nil {
						t.Fatal(err)
					}
					d.SliceTransitionState = devilsCheckpointGoal(phase, c.current, counter)
				}
			}
			p := advance(d)
			for _, a := range p.Actions {
				if a.Retry != nil {
					retries++
					if a.Retry.Data["epoch"] != uint64(4+iteration) {
						t.Fatal("retry epoch", a.Retry)
					}
				}
				if a.Membership == nil {
					continue
				}
				wire, ok := decodeTowerMembership(a.Membership.marshal())
				if !ok {
					t.Fatal("serialized membership")
				}
				if wire.Slots[0].Authority == nil {
					continue
				}
				ack := wire.Slots[0].Authority
				if len(ack.ResetState) > 0 {
					phase, k, n, err := decodeDevilsCheckpointExtraFields(ack.ResetState)
					if err != nil || k != field1 || n != counter {
						t.Fatalf("serialized Extra echo%d/%d/%d: %v", phase, k, n, err)
					}
					if phase == 2 {
						echoes++
					}
				}
				if len(ack.SliceTransitionState) > 0 {
					if _, _, err := decodeDevilsCheckpointGoal(ack.SliceTransitionState, c.current); err != nil {
						t.Fatal("Goal reference byte changed", err)
					}
				}
			}
			step := c.step
			duplicate := advance(d)
			if c.step != step {
				t.Fatalf("duplicate frame%d advanced phase", row.Frame)
			}
			for _, action := range duplicate.Actions {
				// Ordinary sparse fields may be acknowledged again. They must
				// not repeat lifecycle or gameplay actions.
				if action.Kind != "membership" {
					t.Fatalf("duplicate frame%d repeated %s", row.Frame, action.Kind)
				}
			}
		}
		if c.step != 7 || c.resetUnknown01 != field1 || retries != 1 || echoes == 0 {
			t.Fatalf("iteration%d step%d field1%d retries%d echoes%d", iteration, c.step, c.resetUnknown01, retries, echoes)
		}
	}
}

func TestDevilsCheckpointExtraScalarFraming(t *testing.T) {
	for value := 0; value <= 255; value++ {
		for phase := int8(0); phase <= 4; phase++ {
			body := devilsCheckpointExtraFields(phase, byte(value), 0x80011ef2)
			p, k, c, err := decodeDevilsCheckpointExtraFields(body)
			if err != nil || p != phase || k != byte(value) || c != 0x80011ef2 {
				t.Fatal("scalar roundtrip", p, k, c, err)
			}
		}
	}
	body := devilsCheckpointExtraFields(1, 2, 0x80011ef2)
	for _, bad := range [][]byte{body[:5], append(append([]byte(nil), body...), 0), append([]byte{0}, body[1:]...), append([]byte{0xff}, body[1:]...)} {
		if _, _, _, err := decodeDevilsCheckpointExtraFields(bad); err == nil {
			t.Fatal("malformed Extra accepted", bad)
		}
	}
	bad := append([]byte(nil), body...)
	bad[len(bad)-1] |= 1
	if _, _, _, err := decodeDevilsCheckpointExtraFields(bad); err == nil {
		t.Fatal("nonzero padding accepted")
	}
	if !bytes.Equal(devilsCheckpointExtra(1, 123), devilsCheckpointExtraFields(1, 1, 123)) {
		t.Fatal("native first-operation encoding changed")
	}
}
