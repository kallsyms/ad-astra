package bap

import (
	"bytes"
	"context"
	"errors"
	"io"
	"testing"
	"time"
)

// Reuse an independently bound Echo pickup to test the shared declaration.
// This does not assert a native Sword of Crota pickup or recovery occurrence.
func TestAuthoredCarryRecoveryOnlyRequiresDeclaredPrimaryPickup(t *testing.T) {
	t.Parallel()
	for _, trial := range []struct {
		name   string
		mutate func(*authoredStrikeSpec)
		valid  bool
	}{
		{name: "pickup without deposit", valid: true},
		{name: "holder filter forbidden", mutate: func(spec *authoredStrikeSpec) {
			spec.Carries[0].HolderFilter = "unqualified-holder"
		}},
		{name: "deposit interaction forbidden", mutate: func(spec *authoredStrikeSpec) {
			spec.Carries[0].Interaction = "unqualified-deposit"
		}},
		{name: "missing pickup", mutate: func(spec *authoredStrikeSpec) {
			spec.Carries[0].Object = "unqualified-pickup"
		}},
		{name: "world pickup cannot replace primary", mutate: func(spec *authoredStrikeSpec) {
			for sceneIndex := range spec.Scenes {
				for bindingIndex := range spec.Scenes[sceneIndex].Bindings {
					binding := &spec.Scenes[sceneIndex].Bindings[bindingIndex]
					if binding.ID == spec.Carries[0].ID {
						binding.Role = 2
					}
				}
			}
		}},
		{name: "ordinary carry still requires deposit", mutate: func(spec *authoredStrikeSpec) {
			spec.Carries[0].RecoveryOnly = false
		}},
	} {
		t.Run(trial.name, func(t *testing.T) {
			spec := echoChamberSpec()
			carry := spec.Carries[0]
			carry.RecoveryOnly, carry.HolderFilter, carry.Interaction = true, "", ""
			spec.Carries = []authoredStrikeCarryBinding{carry}
			if trial.mutate != nil {
				trial.mutate(&spec)
			}
			_, err := spec.resolve()
			if (err == nil) != trial.valid {
				t.Fatalf("valid=%v, resolve error=%v", trial.valid, err)
			}
		})
	}
}

func TestAuthoredCarryRecoveryOnlyPublishesPickupWithoutDeposit(t *testing.T) {
	t.Parallel()
	activity, snapshot, spec, scenes := carryRecoveryTrial(t)
	carry := spec.Carries[0]
	carry.RecoveryOnly, carry.HolderFilter, carry.Interaction = true, "", ""
	spec.Carries = []authoredStrikeCarryBinding{carry}
	deposit, err := activity.authoredStrikeCarryCommands(snapshot, spec.Carries, scenes, nil)
	if err != nil || len(deposit) != 0 {
		t.Fatal("recovery-only pickup projected deposit authority", deposit, err)
	}
	commands, err := activity.authoredStrikeCarryRecoveryCommands(snapshot, spec.Carries, scenes)
	if err != nil || len(commands) != 1 || !commands[0].Restart {
		t.Fatal("current bound-death recovery was lost", commands, err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	session := activity.sockets[0]
	session.activity, session.selectedCoreOwned = activity, true
	session.outbound = make(chan outboundBatch, 1)
	connection := &storyPartialWriteConn{fail: true}
	session.conn, session.cryptoReady = connection, true
	session.crypto = newSessionCryptoFromPlaintext(sessionPlaintext())
	done := make(chan error, 1)
	go func() {
		done <- activity.projectStoryCommands(ctx, "recovery-only-bound-death", commands)
	}()
	failed := nextStoryBatch(t, ctx, session)
	if err := finishStoryBatch(session, failed); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("failed write control did not fail", err)
	}
	if err := <-done; !errors.Is(err, io.ErrClosedPipe) || activity.storyApplied["recovery-only-bound-death"] {
		t.Fatal("failed transport acknowledged recovery", err)
	}
	connection.fail = false
	go func() {
		done <- activity.projectStoryCommands(ctx, "recovery-only-bound-death", commands)
	}()
	retried := nextStoryBatch(t, ctx, session)
	if len(retried.messages) != len(failed.messages) {
		t.Fatal("recovery retry changed the publication size")
	}
	var records []orderedInitialSensorRecord
	for index, message := range retried.messages {
		if !bytes.Equal(message.payload, failed.messages[index].payload) || message.context != failed.messages[index].context {
			t.Fatal("recovery retry changed its frozen bytes or context", index)
		}
		response, err := ParseSelectedAccountResponse(message.payload)
		if err != nil {
			t.Fatal(err)
		}
		stream, err := parseSensorInitializationRecords(response.Body)
		if err != nil {
			t.Fatal(err)
		}
		records = append(records, stream.Records...)
	}
	if len(records) != 1 || records[0].Key != (StorySensorKey{echoSouthern, 4, 122}) {
		t.Fatal("recovery published another pickup, holder or deposit", records)
	}
	reader := newBubbleReader(records[0].Data)
	reset, present := reader.bit(), reader.bit()
	generation := int32(uint32(reader.u(32)) ^ 0x80000000)
	if !present || reset || generation != 8 || !reader.bit() || reader.err != nil {
		t.Fatal("replacement did not publish the new enabled pickup lifetime", generation, reader.err)
	}
	if err := finishStoryBatch(session, retried); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err != nil || !activity.storyApplied["recovery-only-bound-death"] {
		t.Fatal("successful transport did not acknowledge recovery", err)
	}
	if err := activity.projectStoryCommands(ctx, "recovery-only-bound-death", commands); err != nil || len(session.outbound) != 0 {
		t.Fatal("duplicate acknowledged recovery was sent again", err)
	}
	duplicate, err := activity.authoredStrikeCarryRecoveryCommands(snapshot, spec.Carries, scenes)
	if err != nil || len(duplicate) != 0 {
		t.Fatal("old bound-death observation replaced its new lifetime", duplicate, err)
	}
}
