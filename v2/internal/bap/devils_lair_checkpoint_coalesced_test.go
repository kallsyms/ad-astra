package bap

import (
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"reflect"
	"testing"
)

//go:embed testdata/devils_lair_l_checkpoint_authority.json
var devilsLCheckpointAuthority []byte

func checkpointLReports(t *testing.T) (devilsLairCheckpoint, devilsCheckpointLive, []worldAuthority) {
	t.Helper()
	_, live := checkpointTestContext(t)
	ref := worldReference{bubbleReference: bubbleReference{Ordinal: 152, Index: 152, Hash: 0x3b7ef6f6}}
	c, err := armDevilsLairCheckpoint("refinery", 3, 0, ref, "L/death/1")
	if err != nil {
		t.Fatal(err)
	}
	live.Membership.Members[2].Index = 152
	generate := func(string, byte) ([]byte, error) { return devilsRefineryCheckpointScene() }
	p, err := c.begin(live, generate)
	if err != nil {
		t.Fatal(err)
	}
	applyCheckpointPlan(&live, p)
	c = p.Next
	var rows []struct {
		Frame int
		Hex   string
	}
	if err = json.Unmarshal(devilsLCheckpointAuthority, &rows); err != nil {
		t.Fatal(err)
	}
	var ds []worldAuthority
	for _, r := range rows {
		raw, _ := hex.DecodeString(r.Hex)
		d, ok := decodeWorldAuthority(raw)
		if !ok {
			t.Fatal(r.Frame)
		}
		ds = append(ds, d)
	}
	return c, live, ds
}

func TestDevilsCheckpointLCoalescedWithdrawRejoin(t *testing.T) {
	c, live, ds := checkpointLReports(t)
	advance := func(r devilsCheckpointReport) devilsCheckpointPlan {
		t.Helper()
		p, err := c.advance(live, r, checkpointTestScene)
		if err != nil {
			t.Fatal(err)
		}
		applyCheckpointPlan(&live, p)
		c = p.Next
		return p
	}
	if p := advance(devilsCheckpointReport{Authority: &ds[0]}); len(p.Actions) != 0 || c.step != 1 {
		t.Fatal("Extra1+Goal1 prematurely withdrew")
	}
	// Actual C20/C19 frames1030/1031 between the two C15 records.
	if p := advance(devilsCheckpointReport{Released: true, Purged: true}); len(p.Actions) != 0 || c.step != 1 {
		t.Fatal("release without Extra2 advanced")
	}
	p := advance(devilsCheckpointReport{Authority: &ds[1]})
	var kinds []string
	for _, a := range p.Actions {
		kinds = append(kinds, a.Kind)
	}
	if !reflect.DeepEqual(kinds, []string{"withdraw", "membership", "acquire", "membership"}) || c.step != 3 {
		t.Fatalf("coalesced actions %v step%d", kinds, c.step)
	}
	if p.Actions[1].Membership.Revision >= p.Actions[3].Membership.Revision {
		t.Fatal("membership ordering")
	}
	if p.Actions[1].Membership.Slots[0].Authority.Current.Ordinal != -1 {
		t.Fatal("withdraw did not precede acquire")
	}
	if p.Actions[3].Membership.Slots[0].Authority.Requested.Index != 152 {
		t.Fatal("wrong rejoin reference")
	}
	if p := advance(devilsCheckpointReport{Authority: &ds[1]}); len(p.Actions) != 0 {
		t.Fatal("duplicate replayed acquire")
	}
	// Resume the native remainder, rebased only to Refinery and L's counters.
	policy, _ := devilsCheckpointPolicy("refinery")
	for _, r := range checkpointFixture(t).Authority {
		if r.Frame < 9837 {
			continue
		}
		raw, _ := hex.DecodeString(r.Hex)
		raw = checkpointAuthorityForScene(t, raw, policy)
		d, _ := decodeWorldAuthority(raw)
		if len(d.ResetState) > 0 {
			phase, _, _ := decodeDevilsCheckpointExtra(d.ResetState)
			d.ResetState = devilsCheckpointExtra(phase, c.resetStartTickWire)
		}
		if len(d.SliceTransitionState) > 0 {
			phase, _, _ := decodeDevilsCheckpointGoal(d.SliceTransitionState, c.current)
			d.SliceTransitionState = devilsCheckpointGoal(phase, c.current, c.sliceTransitionStartTickWire)
		}
		advance(devilsCheckpointReport{Authority: &d})
	}
	if c.step != 7 {
		t.Fatalf("native continuation stopped at%d", c.step)
	}
}

func TestDevilsCheckpointIndependentSparseReadiness(t *testing.T) {
	for _, goalFirst := range []bool{false, true} {
		t.Run(map[bool]string{true: "goal-before-extra2", false: "extra2-before-goal"}[goalFirst], func(t *testing.T) {
			c, live, ds := checkpointLReports(t)
			extra1 := worldAuthority{ResetState: ds[0].ResetState}
			goal1 := worldAuthority{SliceTransitionState: ds[0].SliceTransitionState}
			extra2 := worldAuthority{ResetState: ds[1].ResetState}
			first, second := goal1, extra2
			if !goalFirst {
				first, second = second, first
			}
			reports := []worldAuthority{extra1, extra1, first, first, second, second}
			withdrawals := 0
			for _, d := range reports {
				p, err := c.advance(live, devilsCheckpointReport{Authority: &d, Released: true, Purged: true}, checkpointTestScene)
				if err != nil {
					t.Fatal(err)
				}
				for _, a := range p.Actions {
					if a.Kind == "withdraw" {
						withdrawals++
					}
				}
				applyCheckpointPlan(&live, p)
				c = p.Next
			}
			if withdrawals != 1 || c.step != 2 {
				t.Fatalf("withdrawals%d step%d", withdrawals, c.step)
			}
			p, err := c.advance(live, devilsCheckpointReport{Authority: &ds[1]}, checkpointTestScene)
			if err != nil || p.Next.step != 3 {
				t.Fatalf("rejoin %v step%d", err, p.Next.step)
			}
		})
	}
}

func TestDevilsCheckpointLRejectsMixedOperationsAndIncompleteRejoin(t *testing.T) {
	for _, bad := range []string{"extra-counter", "goal-counter", "no-release", "no-purge", "foreign-request", "no-goal1", "no-extra2"} {
		t.Run(bad, func(t *testing.T) {
			c, live, ds := checkpointLReports(t)
			first := ds[0]
			if bad == "no-goal1" {
				first.SliceTransitionState = nil
			}
			p, err := c.advance(live, devilsCheckpointReport{Authority: &first}, checkpointTestScene)
			if err != nil {
				t.Fatal(err)
			}
			applyCheckpointPlan(&live, p)
			c = p.Next
			d := ds[1]
			report := devilsCheckpointReport{Authority: &d, Released: true, Purged: true}
			switch bad {
			case "extra-counter":
				d.ResetState = devilsCheckpointExtra(2, c.resetStartTickWire+1)
			case "goal-counter":
				d.SliceTransitionState = devilsCheckpointGoal(3, c.current, c.sliceTransitionStartTickWire+1)
			case "no-release":
				report.Released = false
			case "no-purge":
				report.Purged = false
			case "foreign-request":
				ref := *d.Requested
				ref.Index = 16
				d.Requested = &ref
			case "no-extra2":
				d.ResetState = nil
			}
			before := c
			p, err = c.advance(live, report, checkpointTestScene)
			if err == nil || len(p.Actions) != 0 || !reflect.DeepEqual(c, before) {
				t.Fatalf("invalid input advanced: %v actions%v", err, p.Actions)
			}
		})
	}
}
