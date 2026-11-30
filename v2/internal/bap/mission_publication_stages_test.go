package bap

import (
	"context"
	"math"
	"reflect"
	"testing"
	"time"
)

func TestStoryStagesPreserveRoleBarriersAndIntermediateObjectives(t *testing.T) {
	t.Parallel()
	a := &activityInstance{kind: "devils-lair"}
	for role := range 2 {
		core := &selectedAccountCore{Catalog: "devils-lair"}
		a.sockets[role] = &Session{selectedCore: core, selectedCoreOwned: true, activity: a, restorationSocket: role + 1, outbound: make(chan outboundBatch, 1), towerBubble: towerBubbleState{sensorSequence: 500, responseContext: 100}}
	}
	initial, err := devilsLairEffectCommands("objective.activate/devils_lair_reach_refinery")
	if err != nil {
		t.Fatal(err)
	}
	phase := initial[0]
	phase.State = PlayerObjectiveState{Phase: 2}
	music := initial[1]
	otherRole := music
	otherRole.Role = 2
	advance := phase
	advance.State = PlayerObjectiveState{Phase: 3}
	// Role1 phase2 must be applied before role2's action. Returning to role1
	// creates another stage, and repeating its objective creates a third.
	commands := []storySensorCommand{phase, otherRole, phase, music, advance}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	type delivery struct {
		role  int
		batch outboundBatch
	}
	deliveries := make(chan delivery, 2)
	for role, target := range a.sockets[:2] {
		go func() {
			for {
				select {
				case batch := <-target.outbound:
					select {
					case deliveries <- delivery{role + 1, batch}:
					case <-ctx.Done():
						return
					}
				case <-ctx.Done():
					return
				}
			}
		}()
	}
	done := make(chan error, 1)
	go func() { done <- a.projectStoryCommands(ctx, "ordered-stages", commands) }()
	previousContext := map[int]uint32{1: 100, 2: 100}
	previousSequence := map[int]uint32{1: 500, 2: 500}
	var roles, phases []int
	emitted := 0
	for _, expectedRole := range []int{1, 2, 1} {
		select {
		case delivery := <-deliveries:
			if delivery.role != expectedRole {
				t.Fatalf("role barrier reordered publication: got %d want %d", delivery.role, expectedRole)
			}
			for _, message := range delivery.batch.messages {
				response, err := ParseSelectedAccountResponse(message.payload)
				if err != nil {
					t.Fatal(err)
				}
				parsed, err := parseSensorInitializationRecords(response.Body)
				if err != nil {
					t.Fatal(err)
				} // rejects duplicate keys
				sequence := uint32(readMSBUintBits(response.Body, 9, 32))
				if message.context != previousContext[delivery.role]+1 || sequence != previousSequence[delivery.role]+uint32(len(parsed.Records)) || bitAt(response.Body, 41) != 0 {
					t.Fatal("stage lost logical clock progress, allocated a phantom context or reset the stream")
				}
				previousContext[delivery.role], previousSequence[delivery.role] = message.context, sequence
				roles = append(roles, delivery.role)
				emitted += len(parsed.Records)
				for _, record := range parsed.Records {
					if record.Key.Variant == 32 {
						r := newBubbleReader(record.Data)
						if r.bit() || !r.bit() || !r.bit() {
							t.Fatal("objective stage changed native reset/presence")
						}
						phases = append(phases, int(r.u(3))-1)
					}
				}
			}
			delivery.batch.done <- nil
		case <-ctx.Done():
			t.Fatal("stage publication stalled")
		}
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(roles, []int{1, 2, 1, 1}) || !reflect.DeepEqual(phases, []int{2, 2, 3}) || emitted != len(commands) {
		t.Fatalf("intermediate stages collapsed: roles=%v phases=%v records=%d", roles, phases, emitted)
	}
	if err := a.projectStoryCommands(ctx, "ordered-stages", commands); err != nil {
		t.Fatal(err)
	}
	if len(deliveries) != 0 {
		t.Fatal("duplicate effect emitted another stage")
	}
	key, err := phase.sensorKey(a.kind)
	if err != nil {
		t.Fatal(err)
	}
	record, err := a.sockets[0].selectedCore.MissionAuthority[key].record(true)
	if err != nil {
		t.Fatal(err)
	}
	r := newBubbleReader(record.Data)
	r.u(3)
	if r.u(3) != 4 {
		t.Fatal("fresh reset lost final objective phase")
	}
}

func TestStoryStageCounterExhaustionDoesNotCommitEarlierStage(t *testing.T) {
	t.Parallel()
	a := &activityInstance{kind: "devils-lair"}
	core := &selectedAccountCore{Catalog: "devils-lair"}
	target := &Session{selectedCore: core, selectedCoreOwned: true, activity: a, restorationSocket: 1, outbound: make(chan outboundBatch, 1), towerBubble: towerBubbleState{responseContext: math.MaxUint32 - 1, sensorSequence: 10}}
	a.sockets[0] = target
	commands, err := devilsLairEffectCommands("objective.activate/devils_lair_reach_refinery")
	if err != nil {
		t.Fatal(err)
	}
	before := target.towerBubble
	for range 2 {
		if err := a.projectStoryCommands(context.Background(), "overflow", commands); err == nil {
			t.Fatal("unsendable later stage accepted")
		}
		if !reflect.DeepEqual(before, target.towerBubble) || len(core.MissionAuthority) != 0 || len(a.storyApplied) != 0 || len(target.outbound) != 0 {
			t.Fatal("failed staged response consumed state or delivery counters")
		}
	}
}

func TestOversizedMissionStageRejectsRatherThanSplittingDependencies(t *testing.T) {
	t.Parallel()
	// Two individually sendable records exceed the framing budget together.
	// A dependent stage must fail instead of creating a callback boundary.
	record := initialSensorRecord{Data: make([]byte, maxMissionStageBody/2), Bits: (maxMissionStageBody / 2) * 8}
	var stages missionPublicationStages
	if err := stages.add(StorySensorKey{1, 1, 0}, record); err != nil {
		t.Fatal(err)
	}
	if err := stages.add(StorySensorKey{1, 2, 1}, record); err == nil {
		t.Fatal("oversized dependent stage was accepted or split")
	}
	if len(stages.stages) != 0 {
		t.Fatal("size limit introduced a partial application stage")
	}
}
