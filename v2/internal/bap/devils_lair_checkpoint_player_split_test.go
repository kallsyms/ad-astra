package bap

import "testing"

func TestDevilsCheckpointExtra3AcknowledgedBeforeFreshPlayer(t *testing.T) {
	c, live := checkpointNRejoined(t)
	current := c.current
	empty := worldReference{bubbleReference: bubbleReference{Ordinal: -1, Index: -1, Hash: EmptyDefinitionHash}}
	ready := int8(5)
	d := worldAuthority{WorldPresent: true, Current: &current, Requested: &empty, State: &ready, SliceTransitionState: devilsCheckpointGoal(0, c.current, c.sliceTransitionStartTickWire), ResetState: devilsCheckpointExtra(3, c.resetStartTickWire)}
	live.WaitForPlayer = true // Session requires fresh core after this plan's reset.
	plan, err := c.advance(live, devilsCheckpointReport{Authority: &d}, checkpointTestScene)
	if err != nil {
		t.Fatal(err)
	}
	if plan.Next.step != 4 || !plan.Next.playerReadyAck {
		t.Fatal("did not retain delivered ready state at step4")
	}
	scenes := 0
	load2 := 0
	for _, a := range plan.Actions {
		if a.Kind == "scene" {
			scenes++
		}
		if a.Retry != nil {
			t.Fatal("coalesced ready resumed before fresh player")
		}
		if a.Membership != nil {
			r := newBubbleReader(a.Membership.Load)
			r.u(8)
			state := int(r.u(3)) - 1
			r.u(32)
			phase := int(r.u(3)) - 1
			if state != 2 {
				t.Fatalf("premature load state%d", state)
			}
			if phase == 0 {
				load2++
			}
		}
	}
	if scenes != 1 || load2 != 1 {
		t.Fatalf("reset/ready ack counts%d/%d", scenes, load2)
	}
	applyCheckpointPlan(&live, plan)
	c = plan.Next
	// No ready acknowledgement replay for a duplicate Extra3 while waiting.
	duplicate, err := c.advance(live, devilsCheckpointReport{Authority: &d}, checkpointTestScene)
	if err != nil || len(duplicate.Actions) != 0 {
		t.Fatalf("duplicate actions%+v %v", duplicate.Actions, err)
	}
	// Ordinary sparse updates cannot regress the acknowledged phase to3.
	state := int8(5)
	ordinary := worldAuthority{State: &state}
	ack, err := c.advance(live, devilsCheckpointReport{Authority: &ordinary}, checkpointTestScene)
	if err != nil || len(ack.Actions) != 1 {
		t.Fatalf("ordinary ack%+v %v", ack, err)
	}
	r := newBubbleReader(ack.Actions[0].Membership.Load)
	r.u(8)
	if r.u(3) != 3 {
		t.Fatal("ordinary update changed Load2")
	}
	r.u(32)
	if r.u(3) != 1 {
		t.Fatal("ordinary update regressed phase0")
	}
	applyCheckpointPlan(&live, ack)
	c = ack.Next
	// Fresh C11/C06 readiness resumes from the current revision. No scene or
	// Load2 is replayed, and the original operation counter remains in scope.
	live.WaitForPlayer = false
	resume, err := c.advance(live, devilsCheckpointReport{}, checkpointTestScene)
	if err != nil {
		t.Fatal(err)
	}
	if resume.Next.step != 5 || len(resume.Actions) != 2 || resume.Actions[0].Kind != "membership" || resume.Actions[1].Retry == nil {
		t.Fatalf("resume actions%+v", resume.Actions)
	}
	r = newBubbleReader(resume.Actions[0].Membership.Load)
	r.u(8)
	if r.u(3) != 4 {
		t.Fatal("missing Load3")
	}
	if resume.Actions[0].Membership.Revision != live.Membership.Revision+1 {
		t.Fatal("resume used stale held revision")
	}
	if resume.Next.resetStartTickWire != c.resetStartTickWire || resume.Next.sliceTransitionStartTickWire != c.sliceTransitionStartTickWire {
		t.Fatal("operation counter changed")
	}
}
