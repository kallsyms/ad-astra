package bap

import (
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"reflect"
	"testing"
)

//go:embed testdata/devils_lair_n_checkpoint_authority.json
var devilsNCheckpointAuthority []byte

func checkpointNReports(t *testing.T) []worldAuthority {
	t.Helper()
	var rows []struct{ Hex string }
	if err := json.Unmarshal(devilsNCheckpointAuthority, &rows); err != nil {
		t.Fatal(err)
	}
	var reports []worldAuthority
	for _, r := range rows {
		raw, _ := hex.DecodeString(r.Hex)
		d, ok := decodeWorldAuthority(raw)
		if !ok {
			t.Fatal("N authority")
		}
		reports = append(reports, d)
	}
	return reports
}
func checkpointNRejoined(t *testing.T) (sceneCheckpoint, checkpointLive) {
	t.Helper()
	c, live, _ := checkpointLReports(t)
	for _, d := range checkpointNReports(t) {
		p, err := c.advance(live, checkpointReport{Authority: &d, Released: true, Purged: true}, checkpointTestScene)
		if err != nil {
			t.Fatal(err)
		}
		applyCheckpointPlan(&live, p)
		c = p.Next
	}
	if c.step != 3 {
		t.Fatalf("N step%d", c.step)
	}
	return c, live
}
func TestDevilsCheckpointNRetainsSparseRejoinFields(t *testing.T) {
	t.Parallel()
	c, live := checkpointNRejoined(t)
	if c.generation != 4 || c.observed.Requested.Index != 152 || *c.observed.State != 2 || c.observed.Current.Index != -1 {
		t.Fatalf("N accumulated authority=%+v", c.observed)
	}
	reports := checkpointNReports(t)
	p, err := c.advance(live, checkpointReport{Authority: &reports[1]}, checkpointTestScene)
	if err != nil || len(p.Actions) != 0 {
		t.Fatalf("duplicate N Goal3: %v %+v", err, p.Actions)
	}
}

func TestDevilsCheckpointReadySparseAndCoalesced(t *testing.T) {
	t.Parallel()
	for _, order := range [][]int{{0, 1, 2, 3}, {1, 2, 3, 0}, {0, 3, 2, 1}, {3, 2, 1, 0}} {
		t.Run(string(rune('A'+order[0]))+string(rune('A'+order[1])), func(t *testing.T) {
			c, live := checkpointNRejoined(t)
			current := c.current
			empty := worldReference{bubbleReference: bubbleReference{Ordinal: -1, Index: -1, Hash: EmptyDefinitionHash}}
			ready := int8(5)
			fields := []worldAuthority{
				{SliceTransitionState: checkpointGoal(0, c.current, c.sliceTransitionStartTickWire), ResetState: checkpointExtra(3, c.resetStartTickWire)},
				{WorldPresent: true, Current: &current},
				{WorldPresent: true, Requested: &empty},
				{WorldPresent: true, State: &ready},
			}
			scenes, retries := 0, 0
			for n, i := range order {
				p, err := c.advance(live, checkpointReport{Authority: &fields[i]}, checkpointTestScene)
				if err != nil {
					t.Fatalf("part%d: %v", i, err)
				}
				for _, a := range p.Actions {
					if a.Kind == "scene" {
						scenes++
					}
					if a.Kind == "retry" {
						retries++
					}
				}
				applyCheckpointPlan(&live, p)
				c = p.Next
				if n < 3 && c.step != 3 {
					t.Fatalf("incomplete sparse ready advanced step%d", c.step)
				}
			}
			if c.step != 5 || scenes != 1 || retries != 1 {
				t.Fatalf("step%d scenes%d retries%d", c.step, scenes, retries)
			}
			// Repetition cannot reinstall scenes or issue another game retry.
			p, err := c.advance(live, checkpointReport{Authority: &fields[0]}, checkpointTestScene)
			if err != nil || len(p.Actions) != 0 {
				t.Fatal("coalesced ready duplicate", err)
			}
			for _, phase := range []int8{4, 0} {
				d := worldAuthority{ResetState: checkpointExtra(phase, c.resetStartTickWire)}
				p, err = c.advance(live, checkpointReport{Authority: &d}, checkpointTestScene)
				if err != nil {
					t.Fatal(err)
				}
				applyCheckpointPlan(&live, p)
				c = p.Next
			}
			if c.step != 7 {
				t.Fatal("load not completed")
			}
		})
	}
}

func TestDevilsCheckpointSparseAuthorityIsolation(t *testing.T) {
	t.Parallel()
	c, live := checkpointNRejoined(t)
	// A request restart may advance its version while this exact target is
	// acquired but unloaded. It mirrors membership without advancing reset.
	version := byte(5)
	update, err := c.advance(live, checkpointReport{Authority: &worldAuthority{Flags: &version}}, checkpointTestScene)
	if err != nil || len(update.Actions) != 1 || update.Actions[0].Kind != "membership" || update.Next.step != 3 || update.Next.playerReadyAck ||
		update.Actions[0].Membership.Members[2].Ready || update.Actions[0].Membership.Members[2].GroupStates[live.Group] != version {
		t.Fatal("valid request version escaped membership-only acquired state", err)
	}
	for _, name := range []string{"zero-generation", "counter", "foreign-current", "foreign-request", "scene-epoch", "early-extra0"} {
		t.Run(name, func(t *testing.T) {
			d := worldAuthority{WorldPresent: true}
			l := live
			switch name {
			case "zero-generation":
				v := byte(0)
				d.Flags = &v
			case "counter":
				d.SliceTransitionState = checkpointGoal(3, c.current, c.sliceTransitionStartTickWire+1)
			case "foreign-current":
				v := c.current
				v.Hash++
				d.Current = &v
			case "foreign-request":
				v := c.current
				v.Index = 16
				d.Requested = &v
			case "scene-epoch":
				l.SceneEpoch++
			case "early-extra0":
				d.ResetState = checkpointExtra(0, c.resetStartTickWire)
			}
			before := c
			p, err := c.advance(l, checkpointReport{Authority: &d}, checkpointTestScene)
			if err == nil || len(p.Actions) != 0 || !reflect.DeepEqual(c, before) {
				t.Fatal("invalid authority mutated operation")
			}
		})
	}
	// A new arm does not inherit the old operation's ready references or phases.
	fresh, err := armDevilsLairCheckpoint("refinery", live.SceneEpoch, live.SensorEpoch, c.current, "next-death")
	if err != nil {
		t.Fatal(err)
	}
	if fresh.haveExtra || fresh.haveGoal || fresh.observed.Current != nil || fresh.observed.Flags != nil {
		t.Fatal("new operation inherited authority")
	}
	p, err := fresh.begin(live, checkpointTestScene)
	if err != nil {
		t.Fatal(err)
	}
	applyCheckpointPlan(&live, p)
	fresh = p.Next
	stale := checkpointNReports(t)[1]
	if _, err = fresh.advance(live, checkpointReport{Authority: &stale, Released: true, Purged: true}, checkpointTestScene); err == nil {
		t.Fatal("previous operation Goal3 initialized new operation")
	}
}

func TestDevilsCheckpointAuthorityPlanDoesNotAlias(t *testing.T) {
	t.Parallel()
	c, live, _ := checkpointLReports(t)
	d := checkpointNReports(t)[0]
	before := c
	p, err := c.advance(live, checkpointReport{Authority: &d, Released: true, Purged: true}, checkpointTestScene)
	if err != nil {
		t.Fatal(err)
	}
	*d.Flags = 99
	d.Requested.Hash++
	d.SliceTransitionState[0] ^= 0x80
	if !reflect.DeepEqual(c, before) || *p.Next.observed.Flags != 4 || p.Next.observed.Requested.Hash != 0x3b7ef6f6 {
		t.Fatal("input/prior state alias")
	}
	// Ordinary in-flight authority before any operation counter is ignored for
	// accumulation; it cannot establish a stale generation for the new reload.
	d = worldAuthority{WorldPresent: true, Flags: new(byte), Current: &c.current}
	prior, err := c.advance(live, checkpointReport{Authority: &d}, checkpointTestScene)
	if err != nil {
		t.Fatal(err)
	}
	if prior.Next.observed.Current != nil || prior.Next.observed.Flags != nil {
		t.Fatal("pre-operation authority was retained")
	}
}

func TestDevilsCheckpointRejoinFieldsAfterGoalThree(t *testing.T) {
	t.Parallel()
	c, live, _ := checkpointLReports(t)
	counter := uint32(77)
	first := worldAuthority{ResetState: checkpointExtra(1, counter), SliceTransitionState: checkpointGoal(1, c.current, counter)}
	next := worldAuthority{ResetState: checkpointExtra(2, counter)}
	for _, d := range []worldAuthority{first, next} {
		p, err := c.advance(live, checkpointReport{Authority: &d, Released: true, Purged: true}, checkpointTestScene)
		if err != nil {
			t.Fatal(err)
		}
		applyCheckpointPlan(&live, p)
		c = p.Next
	}
	if c.step != 2 {
		t.Fatal(c.step)
	}
	empty := worldReference{bubbleReference: bubbleReference{Ordinal: -1, Index: -1, Hash: EmptyDefinitionHash}}
	request := c.current
	flags := byte(4)
	state := int8(2)
	reports := []worldAuthority{
		{SliceTransitionState: checkpointGoal(3, c.current, counter)},
		{WorldPresent: true, Current: &empty},
		{WorldPresent: true, Requested: &request},
		{WorldPresent: true, Flags: &flags},
		{WorldPresent: true, State: &state},
	}
	var wire towerBubbleState
	acquired := 0
	for i, d := range reports {
		p, err := c.advance(live, checkpointReport{Authority: &d}, checkpointTestScene)
		if err != nil {
			t.Fatal(err)
		}
		for _, a := range p.Actions {
			if a.Kind == "acquire" {
				acquired++
				if i != len(reports)-1 {
					t.Fatal("incomplete rejoin acquired")
				}
			}
			if a.Membership != nil {
				wire.observe(SelectedAccountResponse{RowKind: SAReplicateMembership, Body: a.Membership.marshal()})
			}
		}
		applyCheckpointPlan(&live, p)
		c = p.Next
	}
	if c.step != 3 || acquired != 1 || wire.current == nil || wire.current.Index != -1 || wire.requested == nil || wire.requested.Index != 152 || wire.members[2].GroupStates[0] != 4 {
		t.Fatalf("rejoin/cache step%d acquire%d current%+v requested%+v", c.step, acquired, wire.current, wire.requested)
	}
}

func TestDevilsCheckpointNRejoinAcknowledgementUpdatesWireCache(t *testing.T) {
	t.Parallel()
	c, live, _ := checkpointLReports(t)
	var wire towerBubbleState
	for _, d := range checkpointNReports(t) {
		p, err := c.advance(live, checkpointReport{Authority: &d, Released: true, Purged: true}, checkpointTestScene)
		if err != nil {
			t.Fatal(err)
		}
		for _, a := range p.Actions {
			if a.Membership != nil {
				wire.observe(SelectedAccountResponse{RowKind: SAReplicateMembership, Body: a.Membership.marshal()})
			}
		}
		applyCheckpointPlan(&live, p)
		c = p.Next
	}
	if wire.current == nil || wire.current.Index != -1 || wire.requested == nil || wire.requested.Index != 152 || wire.members[2].GroupStates[0] != 4 {
		t.Fatalf("N sparse rejoin cache current%+v requested%+v", wire.current, wire.requested)
	}
}
