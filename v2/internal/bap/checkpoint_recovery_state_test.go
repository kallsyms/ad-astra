package bap

import (
	"bytes"
	"context"
	"testing"
)

func TestCheckpointIndependentOperationClocksAndReference(t *testing.T) {
	t.Parallel()
	for _, reference := range []byte{1, 2, 3} {
		c, live, _ := checkpointLReports(t)
		d := checkpointMReport(t)
		d.ResetState = (WorldResetState{Phase: 2, Unknown01: 7, StartTick: 14502}).Marshal()
		d.SliceTransitionState = (WorldSliceTransitionState{Phase: 2, Reference: WorldLoadReference{Unknown00: reference, Index: c.current.Index, Hash: c.current.Hash}, StartTick: 14504}).Marshal()
		p, err := c.advance(live, checkpointReport{Authority: &d, Released: true, Purged: true}, checkpointTestScene)
		if err != nil {
			t.Fatal(err)
		}
		if p.Next.step != 2 || len(p.Actions) != 2 {
			t.Fatalf("recovery did not withdraw: %+v", p)
		}
		ack := p.Actions[1].Membership.Slots[0].Authority
		if !bytes.Equal(ack.ResetState, d.ResetState) || !bytes.Equal(ack.SliceTransitionState, d.SliceTransitionState) {
			t.Fatal("acknowledgement changed independent operation identities")
		}
		applyCheckpointPlan(&live, p)
		c = p.Next
		changed, err := ParseWorldSliceTransitionState(d.SliceTransitionState)
		if err != nil {
			t.Fatal(err)
		}
		changed.Reference.Unknown00++
		d.SliceTransitionState = changed.Marshal()
		if next, err := c.advance(live, checkpointReport{Authority: &d}, checkpointTestScene); err == nil || len(next.Actions) != 0 {
			t.Fatal("changed operation reference accepted")
		}
	}
}

func TestCheckpointPublishedDoorSurvivesResetRefresh(t *testing.T) {
	t.Parallel()
	core := &selectedAccountCore{Catalog: "devils-lair", Role: SelectedAccountPrimaryStream, PlayerCharacterKey: 9, VisitedScenes: map[int32]bool{}, VisitedSensors: map[StorySensorKey]bool{}}
	if _, err := core.destinationSensorSnapshot(168, true); err != nil {
		t.Fatal(err)
	}
	body, err := devilsCheckpointCompleteScene("lair")
	if err != nil {
		t.Fatal(err)
	}
	baseline, err := readInitialSensorRecords(body)
	if err != nil {
		t.Fatal(err)
	}
	session := &Session{selectedCore: core}
	owner := &storyDeliveryOwner{target: session, core: core}
	definition, err := missionCheckpointDefinition("devils-lair", "lair", "sepiks")
	if err != nil {
		t.Fatal(err)
	}
	// This unit constructs the first new-epoch delivery directly, bypassing
	// deliver(), which normally freezes the initial scene-reset fact.
	checkpoint := checkpointSession{
		definition: definition,
		state:      &sceneCheckpoint{scene: "lair"},
		pending: &checkpointDelivery{
			owner:      owner,
			resetScene: true,
			plan: checkpointPlan{
				Next:    sceneCheckpoint{scene: "lair", step: 1},
				Actions: []checkpointAction{{Kind: "scene", Scene: body}},
			},
			rows: []SelectedAccountResponse{{RowKind: SASensorAuthUpdate, Body: body}},
		},
	}
	if err := checkpoint.flush(context.Background(), &activityInstance{}, session); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		refresh, err := core.buildDestinationSensorSnapshot(168, true, true)
		if err != nil {
			t.Fatal(err)
		}
		records, err := readInitialSensorRecords(refresh)
		if err != nil {
			t.Fatal(err)
		}
		key := StorySensorKey{0x3c3ec728, 4, 26}
		before, after := baseline[key], records[key]
		if before.Bits != after.Bits || !bytes.Equal(before.Data, after.Data) {
			t.Fatalf("reset refresh lost successfully published door authority: before %x/%d after %x/%d state %#v", before.Data, before.Bits, after.Data, after.Bits, core.MissionAuthority[key])
		}
	}
}
