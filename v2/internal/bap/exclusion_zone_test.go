package bap

import (
	"bytes"
	"context"

	"errors"

	"io"

	"reflect"

	"testing"
	"time"
)

func TestExclusionZoneEarnedDoorPublicationKeepsFrozenWholeWriteRetry(t *testing.T) {
	t.Parallel()
	definition := exclusionZoneDefinition()
	scene, err := destinationPackageScene(definition.Catalog, 144)
	if err != nil {
		t.Fatal(err)
	}
	core := &selectedAccountCore{Catalog: definition.Catalog, Selection: marsExclusionZoneActivity, Definition: definition.Global, Role: SelectedAccountPrimaryStream}
	if err := definition.Adapter.InitializeScene(core, scene); err != nil {
		t.Fatal(err)
	}
	activity := &activityInstance{kind: definition.Kind}
	connection := &storyPartialWriteConn{fail: true}
	session := &Session{selectedCore: core, selectedCoreOwned: true, activity: activity, restorationSocket: 1,
		outbound: make(chan outboundBatch, 1), conn: connection, cryptoReady: true, crypto: newSessionCryptoFromPlaintext(sessionPlaintext())}
	activity.sockets[0] = session
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	command := exclusionZoneBunkerPassage("o_door")
	key := StorySensorKey{exclusionZoneBunker, 4, 0}
	before := core.MissionAuthority[key]
	done := make(chan error, 1)
	go func() {
		done <- activity.projectStoryCommands(ctx, "owned-control-door", []storySensorCommand{command})
	}()
	failed := nextStoryBatch(t, ctx, session)
	plan := activity.storyPending["owned-control-door"]
	if plan == nil || activity.storyApplied["owned-control-door"] || !reflect.DeepEqual(before, plan.owners[1].baseline[key]) {
		t.Fatal("staged motion lost the published closed baseline")
	}
	if err := finishStoryBatch(session, failed); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("partial write did not refuse acknowledgement", err)
	}
	if err := <-done; !errors.Is(err, io.ErrClosedPipe) || activity.storyApplied["owned-control-door"] {
		t.Fatal("failed motion was acknowledged", err)
	}
	connection.fail = false
	go func() {
		done <- activity.projectStoryCommands(ctx, "owned-control-door", []storySensorCommand{command})
	}()
	retry := nextStoryBatch(t, ctx, session)
	if len(failed.messages) != len(retry.messages) {
		t.Fatal("retry changed the frozen message count")
	}
	for index, message := range failed.messages {
		if !bytes.Equal(message.payload, retry.messages[index].payload) || message.context != retry.messages[index].context {
			t.Fatal("retry changed frozen mission authority bytes")
		}
	}
	if err := finishStoryBatch(session, retry); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err != nil || !activity.storyApplied["owned-control-door"] {
		t.Fatal("complete retry failed to acknowledge the retained door", err)
	}
	state := core.MissionAuthority[key].(ObjectInitialState)
	if !state.Enabled || len(state.Arguments) != 1 || state.Arguments[0].Fields.Channel2Target != 1 || state.Arguments[0].Fields.Channel0Target != 0 {
		t.Fatal("earned passage overwrote unrelated channels or missed motion channel2", state)
	}
}
