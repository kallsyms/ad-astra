package bap

import (
	"errors"
	"io"
	"testing"
)

func TestCompletedCheckpointEndsUnboundReconstructionInEveryRole(t *testing.T) {
	for _, history := range []bool{false, true} {
		for _, intent := range []string{"private Current only", "private Requested", "different public role"} {
			t.Run(intent+"/history="+map[bool]string{false: "none", true: "completed"}[history], func(t *testing.T) {
				a, main, _, _ := postResetPreloadTrial(t, history)
				fresh := admitFreshPreloadService(t, main)
				update := capturedPostResetPreload(t, fresh.selectedCore.Join.ServiceToken)[0]
				switch intent {
				case "private Current only":
					update.Requested = nil
				case "private Requested":
					update.Requested.bubbleReference = update.Current.bubbleReference
				case "different public role":
					// Authored public map7 uses role2, independently of the
					// former closed Shore map11 role4 in the native fixture.
					update.Requested.Index, update.Requested.Ordinal = 56, 56
				}
				runCheckpointExpiryRequest(t, fresh, postResetPreloadRequest(fresh, update))
				core := fresh.selectedCore
				if core.PeerWithdrawn || len(a.checkpoint.auxiliaryReloads) != 0 || len(a.checkpoint.expiredAuxiliaries) != 0 {
					t.Fatal("completed history reopened active reset reconstruction")
				}
				if intent == "different public role" {
					if fresh.activity != a || fresh.restorationSocket != 2 || a.sockets[1] != fresh || core.AuxiliaryTarget == nil || core.AuxiliaryTarget.Index != 56 {
						t.Fatal("ordinary public target depended on the old role")
					}
				} else if fresh.activity != nil {
					t.Fatal("implicit private context acquired a normal public role")
				}
			})
		}
	}
}

func TestCheckpointCompletionRetirementWaitsForWrittenDelivery(t *testing.T) {
	a, _, primary, old := postResetPreloadBeforeCompletion(t, true)
	primary.outbound = make(chan outboundBatch, 8)
	primary.conn = &storyPartialWriteConn{fail: true}
	primary.cryptoReady, primary.crypto = true, newSessionCryptoFromPlaintext(sessionPlaintext())
	plan := checkpointPostResetCompletionPlan(a, primary)
	done := make(chan error, 1)
	go func() {
		a.mu.Lock()
		defer a.mu.Unlock()
		done <- a.checkpoint.deliver(t.Context(), a, primary, plan)
	}()
	batch := nextStoryBatch(t, t.Context(), primary)
	if a.checkpoint.state.step != 6 || a.sockets[3] != old || len(a.checkpoint.expiredAuxiliaries) != 1 {
		t.Fatal("pending completion retired its old role before delivery")
	}
	if err := finishStoryBatch(primary, batch); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("expected failed completion write", err)
	}
	if err := <-done; !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("expected delivery failure", err)
	}
	if a.checkpoint.state.step != 6 || a.sockets[3] != old || len(a.checkpoint.expiredAuxiliaries) != 1 {
		t.Fatal("failed completion consumed the old role receipt")
	}
	primary.conn = &storyPartialWriteConn{}
	go func() {
		a.mu.Lock()
		defer a.mu.Unlock()
		done <- a.checkpoint.flush(t.Context(), a, primary)
	}()
	batch = nextStoryBatch(t, t.Context(), primary)
	if err := finishStoryBatch(primary, batch); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if a.checkpoint.state.step != 7 || a.sockets[3] != nil || len(a.checkpoint.expiredAuxiliaries) != 0 {
		t.Fatal("written completion did not retire the exact unbound old role")
	}
}

func TestCheckpointOldAuxiliaryEOFCanFollowPrimaryCompletion(t *testing.T) {
	a, _, primary, old := checkpointExpiryTrial(t)
	checkpointPrimaryAcquired(a, primary)
	a.checkpoint.state.step = 6
	setPostResetRuntime(t, a)
	deliverPostResetCompletion(t, a, primary)
	if !old.selectedCore.PeerWithdrawn || len(a.checkpoint.auxiliaryReloads) != 1 {
		t.Fatal("completion retired a still-bound delayed peer")
	}
	expiry := old.captureCheckpointAuxiliaryExpiry(t.Context(), io.EOF)
	if expiry == nil {
		t.Fatal("owned old EOF after primary completion lost its proof")
	}
	state := a.checkpoint.state
	closeCheckpointExpiryForTest(t, old, expiry)
	if a.checkpoint.state != state || state.step != 7 || a.sockets[1] != nil || len(a.checkpoint.expiredAuxiliaries) != 0 {
		t.Fatal("completed old EOF canceled primary or retained reconstruction")
	}
}

func TestCheckpointBoundReplacementCanFinishAfterPrimaryCompletion(t *testing.T) {
	a, main, primary, old := checkpointExpiryTrial(t)
	expiry := old.captureCheckpointAuxiliaryExpiry(t.Context(), io.EOF)
	closeCheckpointExpiryForTest(t, old, expiry)
	checkpointPrimaryAcquired(a, primary)
	fresh := admitFreshPreloadService(t, main)
	_, _, requested := checkpointAuxiliaryPackets(t)
	runCheckpointExpiryRequest(t, fresh, NewSelectedAccountRequest(fresh.serviceToken, requested.Kind, requested.Body, 0))
	if !fresh.selectedCore.PeerWithdrawn || len(a.checkpoint.auxiliaryReloads) != 1 {
		t.Fatal("missing pre-completion bound delayed reconstruction")
	}
	a.checkpoint.state.step = 6
	setPostResetRuntime(t, a)
	deliverPostResetCompletion(t, a, primary)
	if !fresh.selectedCore.PeerWithdrawn || len(a.checkpoint.expiredAuxiliaries) != 1 || a.sockets[1] != fresh {
		t.Fatal("primary completion retired a fresh bound replacement")
	}
	runCheckpointExpiryRequest(t, fresh, checkpointReplacementCurrent(t, fresh))
	if fresh.selectedCore.PeerWithdrawn || !fresh.selectedCore.ClientSceneInitialized || len(a.checkpoint.expiredAuxiliaries) != 0 {
		t.Fatal("delayed bound Current failed to finish its own publication")
	}
}
