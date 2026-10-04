package bap

import (
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"reflect"
	"testing"
)

//go:embed testdata/devils_lair_m_checkpoint_authority.json
var devilsMCheckpointAuthority []byte

func checkpointMReport(t *testing.T) worldAuthority {
	t.Helper()
	var row struct{ Hex string }
	if err := json.Unmarshal(devilsMCheckpointAuthority, &row); err != nil {
		t.Fatal(err)
	}
	b, err := hex.DecodeString(row.Hex)
	if err != nil {
		t.Fatal(err)
	}
	d, ok := decodeWorldAuthority(b)
	if !ok {
		t.Fatal("M1234 schema")
	}
	return d
}

func TestDevilsCheckpointMInitialPhaseTwo(t *testing.T) {
	c, live, _ := checkpointLReports(t)
	m := checkpointMReport(t)
	advance := func(report devilsCheckpointReport) devilsCheckpointPlan {
		t.Helper()
		p, err := c.advance(live, report, checkpointTestScene)
		if err != nil {
			t.Fatal(err)
		}
		applyCheckpointPlan(&live, p)
		c = p.Next
		return p
	}
	// M1231/1232 complete the validated release before its first C15 report.
	if p := advance(devilsCheckpointReport{Released: true, Purged: true}); len(p.Actions) != 0 {
		t.Fatal("release alone advanced")
	}
	p := advance(devilsCheckpointReport{Authority: &m})
	if c.step != 2 || len(p.Actions) != 2 || p.Actions[0].Kind != "withdraw" || p.Actions[1].Kind != "membership" {
		t.Fatalf("start actions=%+v step%d", p.Actions, c.step)
	}
	ack := p.Actions[1].Membership.Slots[0].Authority
	phase, counter, err := decodeDevilsCheckpointGoal(ack.SliceTransitionState, c.current)
	if err != nil || phase != 2 || counter != 2147488038 {
		t.Fatalf("Goal2 acknowledgement: %d/%d %v", phase, counter, err)
	}
	if !reflect.DeepEqual(ack.ResetState, m.ResetState) || !reflect.DeepEqual(ack.SliceTransitionState, m.SliceTransitionState) {
		t.Fatal("observed phases changed")
	}
	if p := advance(devilsCheckpointReport{Authority: &m}); len(p.Actions) != 0 {
		t.Fatal("duplicate phase2 withdrew twice")
	}
	// Goal2 never acquires or resumes. Exercise a later native Goal3 and the
	// captured remainder with only the owned scene/counters translated.
	policy, _ := devilsCheckpointPolicy("refinery")
	acquired, retried := 0, 0
	for _, row := range checkpointFixture(t).Authority {
		if row.Frame < 9826 {
			continue
		}
		raw, _ := hex.DecodeString(row.Hex)
		d, _ := decodeWorldAuthority(checkpointAuthorityForScene(t, raw, policy))
		// The synthetic continuation also belongs to M's member generation,
		// not the hardware capture's generation18.
		if d.Flags != nil {
			v := *m.Flags
			d.Flags = &v
		}
		if len(d.ResetState) > 0 {
			phase, _, _ := decodeDevilsCheckpointExtra(d.ResetState)
			d.ResetState = devilsCheckpointExtra(phase, c.resetStartTickWire)
		}
		if len(d.SliceTransitionState) > 0 {
			phase, _, _ := decodeDevilsCheckpointGoal(d.SliceTransitionState, c.current)
			d.SliceTransitionState = devilsCheckpointGoal(phase, c.current, c.sliceTransitionStartTickWire)
		}
		p = advance(devilsCheckpointReport{Authority: &d})
		for _, a := range p.Actions {
			if a.Kind == "acquire" {
				acquired++
			}
			if a.Kind == "retry" {
				retried++
			}
		}
	}
	if c.step != 7 || acquired != 1 || retried != 1 {
		t.Fatalf("step%d acquired%d retried%d", c.step, acquired, retried)
	}
}

func TestDevilsCheckpointMInitialPhaseTwoBoundaries(t *testing.T) {
	cases := []string{"no-release", "no-purge", "missing-extra", "missing-goal", "foreign-request", "no-request", "no-flags", "wrong-state", "current-not-empty", "future-extra", "future-goal"}
	for _, name := range cases {
		t.Run(name, func(t *testing.T) {
			c, live, _ := checkpointLReports(t)
			d := checkpointMReport(t)
			report := devilsCheckpointReport{Authority: &d, Released: true, Purged: true}
			switch name {
			case "no-release":
				report.Released = false
			case "no-purge":
				report.Purged = false
			case "missing-extra":
				d.ResetState = nil
			case "missing-goal":
				d.SliceTransitionState = nil
			case "foreign-request":
				v := *d.Requested
				v.Hash++
				d.Requested = &v
			case "no-request":
				d.Requested = nil
			case "no-flags":
				d.Flags = nil
			case "wrong-state":
				v := int8(3)
				d.State = &v
			case "current-not-empty":
				v := c.current
				d.Current = &v
			case "future-extra":
				d.ResetState = devilsCheckpointExtra(3, 2147488038)
			case "future-goal":
				d.SliceTransitionState = devilsCheckpointGoal(3, c.current, 2147488038)
			}
			before := c
			p, err := c.advance(live, report, checkpointTestScene)
			if err == nil || len(p.Actions) != 0 || !reflect.DeepEqual(c, before) {
				t.Fatalf("unproven startup accepted: %v", err)
			}
		})
	}
	// Once bound, later reports cannot silently select a different operation.
	for _, field := range []string{"extra", "goal"} {
		t.Run("later-"+field+"-counter", func(t *testing.T) {
			c, live, _ := checkpointLReports(t)
			d := checkpointMReport(t)
			p, err := c.advance(live, devilsCheckpointReport{Authority: &d, Released: true, Purged: true}, checkpointTestScene)
			if err != nil {
				t.Fatal(err)
			}
			applyCheckpointPlan(&live, p)
			c = p.Next
			if field == "extra" {
				d.ResetState = devilsCheckpointExtra(2, c.resetStartTickWire+1)
			} else {
				d.SliceTransitionState = devilsCheckpointGoal(2, c.current, c.sliceTransitionStartTickWire+1)
			}
			p, err = c.advance(live, devilsCheckpointReport{Authority: &d}, checkpointTestScene)
			if err == nil || len(p.Actions) != 0 {
				t.Fatal("mixed operation accepted")
			}
		})
	}
}
