package bap

import (
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"testing"
)

// P00ad3cf, primary; Extra4 arrives before any new player C06.
//
//go:embed testdata/devils_lair_p_checkpoint_authority.json
var devilsPCheckpointAuthority []byte

func TestDevilsCheckpointPRetainsExtra4WhileAwaitingPlayer(t *testing.T) {
	c, live, _ := checkpointLReports(t)
	live.WaitForPlayer = true
	var reports []struct {
		Frame int
		Hex   string
	}
	if err := json.Unmarshal(devilsPCheckpointAuthority, &reports); err != nil {
		t.Fatal(err)
	}
	for _, row := range reports {
		b, _ := hex.DecodeString(row.Hex)
		d, ok := decodeWorldAuthority(b)
		if !ok {
			t.Fatal("invalid P receipt")
		}
		plan, err := c.advance(live, devilsCheckpointReport{Authority: &d, Released: row.Frame >= 1721, Purged: row.Frame >= 1721}, checkpointTestScene)
		if err != nil {
			t.Fatalf("Pframe%d: %v", row.Frame, err)
		}
		for _, a := range plan.Actions {
			if a.Retry != nil {
				t.Fatal("P resumed without player")
			}
		}
		applyCheckpointPlan(&live, plan)
		c = plan.Next
	}
	if c.step != 4 || !c.playerReadyAck {
		t.Fatal("lost waiting stage")
	}
	extra, _, err := decodeDevilsCheckpointExtra(c.observed.ResetState)
	if err != nil || extra != 4 {
		t.Fatal("Extra4 not retained")
	}
	// A duplicate or an unrelated sparse update cannot dispatch a retry, and
	// the core's later arrival does not need the client to repeat Extra4.
	for _, d := range []worldAuthority{{ResetState: devilsCheckpointExtra(4, c.resetStartTickWire)}, {State: c.observed.State}} {
		plan, err := c.advance(live, devilsCheckpointReport{Authority: &d}, checkpointTestScene)
		if err != nil {
			t.Fatal(err)
		}
		for _, a := range plan.Actions {
			if a.Retry != nil || a.Kind == "scene" {
				t.Fatal("duplicate reset/resume")
			}
		}
		applyCheckpointPlan(&live, plan)
		c = plan.Next
	}
	live.WaitForPlayer = false
	plan, err := c.advance(live, devilsCheckpointReport{}, checkpointTestScene)
	if err != nil {
		t.Fatal(err)
	}
	if plan.Next.step != 6 || len(plan.Actions) != 3 || plan.Actions[1].Retry == nil {
		t.Fatalf("ordered resume%+v", plan.Actions)
	}
	for i, want := range map[int]int{0: 3, 2: 4} {
		r := newBubbleReader(plan.Actions[i].Membership.Load)
		r.u(8)
		if got := int(r.u(3)) - 1; got != want {
			t.Fatalf("load%d want%d", got, want)
		}
	}
	// Counter and scene changes still cannot combine separate operations.
	bad := worldAuthority{ResetState: devilsCheckpointExtra(4, c.resetStartTickWire+1)}
	if _, err := c.advance(live, devilsCheckpointReport{Authority: &bad}, checkpointTestScene); err == nil {
		t.Fatal("foreign counter admitted")
	}
	live.SceneEpoch++
	if _, err := c.advance(live, devilsCheckpointReport{}, checkpointTestScene); err == nil {
		t.Fatal("foreign lifetime admitted")
	}
}
