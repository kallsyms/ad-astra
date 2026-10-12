package bap

import (
	"errors"
	"io"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func runPostResetCheckpointAction(t *testing.T, primary *Session, action func() error) {
	t.Helper()
	done := make(chan error, 1)
	go func() { done <- action() }()
	deadline := time.NewTimer(10 * time.Second)
	defer deadline.Stop()
	for {
		select {
		case batch := <-primary.outbound:
			if err := finishStoryBatch(primary, batch); err != nil {
				t.Fatal(err)
			}
		case err := <-done:
			if err != nil {
				t.Fatal(err)
			}
			return
		case <-deadline.C:
			t.Fatal("checkpoint publication did not finish")
		}
	}
}

// The native group can remain in the primary's private encounter while its
// separate public service preloads an adjacent scene. A later owned death must
// not turn that context into public simulation authority or retire the service
// before its independently captured C0e/C20/C24 cleanup sequence completes.
func scopedPublicCheckpointParticipant(t *testing.T) (*activityInstance, *Session, *Session, *Session) {
	t.Helper()
	a, main, primary, _ := postResetPreloadTrial(t, true)
	public := admitFreshPreloadService(t, main)
	updates := capturedPostResetPreload(t, public.selectedCore.Join.ServiceToken)
	for _, update := range updates {
		runCheckpointExpiryRequest(t, public, postResetPreloadRequest(public, update))
	}
	core := public.selectedCore
	if core.AuxiliaryScene == nil || core.AuxiliaryScene.Index != 88 || core.AuxiliaryTarget == nil || core.AuxiliaryTarget.Index != 88 || core.VisitedScenes[72] {
		t.Fatal("first reset did not establish an independent public target")
	}
	trial := newEarnedCheckpointTrial(t, willOfCrotaDefinition(), willOfCrotaSpec())
	trial.send("strike.scene.ready", map[string]any{"id": "terrestrial"})
	trial.death() // Independent native death classification, production script.
	// The fixture restores the already-served encounter state; its synthetic
	// startup/death outbox is not another native publication claim. Arming's
	// production contract begins after that durable dispatch/drain boundary.
	if err := trial.runtime.Drain(t.Context(), func(game.Command) error { return nil }); err != nil {
		t.Fatal(err)
	}
	a.game = trial.runtime
	primary.selectedCore.ClientSceneInitialized = true
	primary.towerBubble.current = resourcePointer(updates[0].Current.bubbleReference)
	primary.towerBubble.requested = nil
	primary.towerBubble.reconcileMembers(resourcePointer(int8(5)))
	if !a.checkpointSolo(primary) {
		t.Fatal("actual admitted primary did not prove solo ownership")
	}
	previousSerial := a.checkpoint.serial
	runPostResetCheckpointAction(t, primary, func() error {
		a.mu.Lock()
		defer a.mu.Unlock()
		return a.armMissionCheckpoint(t.Context(), primary, "second-owned-native-death")
	})
	a.mu.Lock()
	if a.checkpoint.state == nil || a.checkpoint.serial == previousSerial || a.checkpoint.timer == nil {
		a.mu.Unlock()
		t.Fatal("production owned death did not arm a new checkpoint")
	}
	a.checkpoint.timer.Stop()
	a.checkpoint.timer = nil
	a.mu.Unlock()
	runPostResetCheckpointAction(t, primary, func() error {
		a.mu.Lock()
		defer a.mu.Unlock()
		return a.checkpoint.beginNow(t.Context(), a, primary)
	})
	if a.checkpoint.state.step != 1 {
		t.Fatal("second owned checkpoint did not begin")
	}
	return a, main, primary, public
}

func TestScopedPublicPreloadParticipatesInSecondPrivateCheckpoint(t *testing.T) {
	a, main, _, public := scopedPublicCheckpointParticipant(t)
	core := public.selectedCore
	join, lease := public.resourceJoin, main.activityServiceLeases[public.id]
	privateSource := public.towerBubble.sensorOwners[9]
	publicSource := public.towerBubble.sensorOwners[11]
	if !publicSource.enabled {
		t.Fatal("fixture did not publish its public source")
	}
	leave, drain, _ := checkpointAuxiliaryPackets(t)
	runCheckpointExpiryRequest(t, public, NewSelectedAccountRequest(public.serviceToken, leave.Kind, leave.Body, 0))
	if public.selectedCore == nil || !public.selectedCore.PeerWithdrawn || public.resourceJoin != join || main.activityServiceLeases[public.id] != lease {
		t.Fatal("second peer cleanup retired authentication before its native drain")
	}
	if public.selectedCore.AuxiliaryTarget == nil || *public.selectedCore.AuxiliaryTarget != *core.AuxiliaryTarget || public.selectedCore.VisitedScenes[72] {
		t.Fatal("context participation changed public simulation scope")
	}
	if public.towerBubble.sensorOwners[9] != privateSource || public.towerBubble.sensorOwners[11].enabled {
		t.Fatal("auxiliary withdrawal changed private source or retained public source")
	}
	core.AuxiliaryTarget.Hash++
	if public.selectedCore.AuxiliaryTarget.Hash == core.AuxiliaryTarget.Hash {
		t.Fatal("same-lease scope copied through a mutable retired pointer")
	}
	runCheckpointExpiryRequest(t, public, NewSelectedAccountRequest(public.serviceToken, drain.Kind, drain.Body, 0))
	// C24 is ordinary authenticated revision bookkeeping, not world admission.
	runCheckpointExpiryRequest(t, public, checkpointExpiryCapturedRequest(t, 943, public.serviceToken))
	expiry := public.captureCheckpointAuxiliaryExpiry(t.Context(), io.EOF)
	if expiry == nil {
		t.Fatal("second orderly auxiliary expiry canceled its private primary")
	}
	state, serial := a.checkpoint.state, a.checkpoint.serial
	closeCheckpointExpiryForTest(t, public, expiry)
	if a.checkpoint.state != state || a.checkpoint.serial != serial || public.selectedCore != nil || public.resourceJoin != nil {
		t.Fatal("second auxiliary close lost checkpoint progress or retained authentication")
	}
}

func TestScopedCheckpointUsesLatestValidatedPublicReference(t *testing.T) {
	a, _, _, public := scopedPublicCheckpointParticipant(t)
	updates := capturedPostResetPreload(t, public.selectedCore.Join.ServiceToken)
	committed := cloneWorldReference(updates[0].Requested)
	committed.Hash++ // Ordinary same-index Current may choose a new spawn hash.
	committed.Peer.Owner = public.selectedCore.Join.ServiceToken
	runCheckpointExpiryRequest(t, public, postResetPreloadRequest(public, worldAuthority{Current: committed,
		Requested: &worldReference{bubbleReference: bubbleReference{Index: -1, Ordinal: -1, Hash: EmptyDefinitionHash}}, State: resourcePointer(int8(5))}))
	if public.selectedCore.AuxiliaryScene.bubbleReference != committed.bubbleReference || public.selectedCore.AuxiliaryTarget.Index != 88 {
		t.Fatal("normal same-scene Current lost its admission scope")
	}
	// The public service later observes the group's private encounter again;
	// this descriptive context does not erase the latest public scene binding.
	runCheckpointExpiryRequest(t, public, postResetPreloadRequest(public, worldAuthority{Current: updates[0].Current}))
	proof := public.prepareCheckpointAuxiliaryReload(t.Context(), public.selectedCore)
	if proof == nil || proof.publicScene == nil || *proof.publicScene != committed.bubbleReference || proof.current != a.checkpoint.state.current.bubbleReference {
		t.Fatal("second reset rejected a normal public spawn/reference change")
	}
	if public.selectedCore.AuxiliaryScene.Index != 88 || public.selectedCore.VisitedScenes[72] {
		t.Fatal("private context gained simulation authority on reentry")
	}
}

func TestScopedCheckpointContextCannotRestorePrivateGameplay(t *testing.T) {
	a, _, primary, public := scopedPublicCheckpointParticipant(t)
	old := public.selectedCore
	leave, drain, _ := checkpointAuxiliaryPackets(t)
	runCheckpointExpiryRequest(t, public, NewSelectedAccountRequest(public.serviceToken, leave.Kind, leave.Body, 0))
	runCheckpointExpiryRequest(t, public, NewSelectedAccountRequest(public.serviceToken, drain.Kind, drain.Body, 0))
	checkpointPrimaryAcquired(a, primary)
	private := capturedPostResetPreload(t, public.selectedCore.Join.ServiceToken)[0].Current
	private.Peer = &worldPeer{Role: 1}
	for _, control := range []worldAuthority{{Requested: private}, {Current: private}} {
		runCheckpointExpiryRequest(t, public, postResetPreloadRequest(public, control))
		core := public.selectedCore
		if core == old || !core.PeerWithdrawn || core.ClientSceneInitialized || core.VisitedScenes[72] {
			t.Fatal("private group control restored auxiliary simulation or gameplay")
		}
		if reference, committed := core.sceneReference(&public.towerBubble); reference == nil || reference.Index != 88 || committed {
			t.Fatal("private context replaced the independently admitted public scene")
		}
	}
	if handled, err := public.finishCheckpointAuxiliaryReload(t.Context()); !handled || err != nil {
		t.Fatal("private controls admitted gameplay", handled, err)
	}
	before := primary.towerBubble.sensorOwners[9]
	committed := capturedPostResetPreload(t, public.selectedCore.Join.ServiceToken)[0].Requested
	committed.Peer.Owner = public.selectedCore.Join.ServiceToken
	runCheckpointExpiryRequest(t, public, postResetPreloadRequest(public, worldAuthority{
		Current: committed, Requested: &worldReference{bubbleReference: bubbleReference{Index: -1, Ordinal: -1, Hash: EmptyDefinitionHash}},
		State: resourcePointer(int8(5)),
	}))
	if public.selectedCore.PeerWithdrawn || !public.selectedCore.ClientSceneInitialized || !public.selectedCore.VisitedScenes[88] ||
		public.selectedCore.VisitedScenes[72] || len(a.checkpoint.auxiliaryReloads) != 0 || primary.towerBubble.sensorOwners[9] != before {
		t.Fatal("own public Current did not finish publication independently of private checkpoint ownership")
	}
}

func scopedPublicExpiry(t *testing.T) (*activityInstance, *Session, *Session, *checkpointAuxiliaryExpiry) {
	t.Helper()
	a, main, primary, public := scopedPublicCheckpointParticipant(t)
	leave, drain, _ := checkpointAuxiliaryPackets(t)
	runCheckpointExpiryRequest(t, public, NewSelectedAccountRequest(public.serviceToken, leave.Kind, leave.Body, 0))
	runCheckpointExpiryRequest(t, public, NewSelectedAccountRequest(public.serviceToken, drain.Kind, drain.Body, 0))
	expiry := public.captureCheckpointAuxiliaryExpiry(t.Context(), io.EOF)
	if expiry == nil || expiry.publicScene == nil || expiry.current.Index != 72 || expiry.publicScene.Index != 88 {
		t.Fatal("missing independently scoped orderly expiry")
	}
	closeCheckpointExpiryForTest(t, public, expiry)
	checkpointPrimaryAcquired(a, primary)
	return a, main, primary, expiry
}

func TestScopedExpiryFreshPublicAdmissionDoesNotInheritPrivateSource(t *testing.T) {
	a, main, _, expiry := scopedPublicExpiry(t)
	fresh := admitFreshPreloadServiceNamed(t, main, "second-fresh-public-manager")
	ledger := fresh.selectedCore.Allocated
	updates := capturedPostResetPreload(t, fresh.selectedCore.Join.ServiceToken)
	for _, update := range updates {
		runCheckpointExpiryRequest(t, fresh, postResetPreloadRequest(fresh, update))
	}
	if !fresh.selectedCore.PeerWithdrawn || fresh.selectedCore.AuxiliaryTarget == nil || *fresh.selectedCore.AuxiliaryTarget != *expiry.publicScene ||
		fresh.selectedCore.VisitedScenes[72] || !fresh.selectedCore.VisitedScenes[88] || fresh.selectedCore.Allocated != ledger {
		t.Fatal("scoped replacement inherited old private authority or manager state")
	}
	committed := cloneWorldReference(updates[0].Requested)
	committed.Peer.Owner = fresh.selectedCore.Join.ServiceToken
	runCheckpointExpiryRequest(t, fresh, postResetPreloadRequest(fresh, worldAuthority{Current: committed,
		Requested: &worldReference{bubbleReference: bubbleReference{Index: -1, Ordinal: -1, Hash: EmptyDefinitionHash}}, State: resourcePointer(int8(5))}))
	if fresh.selectedCore.PeerWithdrawn || !fresh.selectedCore.ClientSceneInitialized || fresh.selectedCore.VisitedScenes[72] ||
		len(a.checkpoint.expiredAuxiliaries) != 0 || len(a.checkpoint.auxiliaryReloads) != 0 {
		t.Fatal("scoped fresh public commit did not finish its own publication")
	}
}

func TestScopedExpiryWaitsForPrimaryAcquireWithoutStrandingFreshAdmission(t *testing.T) {
	a, main, primary, expiry := scopedPublicExpiry(t)
	a.checkpoint.state.step = 1
	primary.towerBubble.sensorOwners[9].enabled = false
	fresh := admitFreshPreloadServiceNamed(t, main, "early-public-replacement")
	update := capturedPostResetPreload(t, fresh.selectedCore.Join.ServiceToken)[0]
	if err := fresh.bindStoryWorld(update); !errors.Is(err, errStoryStreamPending) {
		t.Fatal("early public replacement did not await primary acquisition", err)
	}
	if fresh.activity != nil || fresh.selectedCore.PeerWithdrawn || fresh.selectedCore.AuxiliaryTarget != nil ||
		len(a.checkpoint.auxiliaryReloads) != 0 || a.checkpoint.expiredAuxiliaries[4] != expiry {
		t.Fatal("pending acquire partially installed a stranded replacement")
	}
	checkpointPrimaryAcquired(a, primary)
	runCheckpointExpiryRequest(t, fresh, postResetPreloadRequest(fresh, update))
	if fresh.activity != a || !fresh.selectedCore.PeerWithdrawn || fresh.selectedCore.AuxiliaryTarget == nil ||
		fresh.selectedCore.AuxiliaryTarget.Index != 88 || fresh.selectedCore.VisitedScenes[72] {
		t.Fatal("delivered primary acquire could not retry the same fresh public admission")
	}
}

func TestScopedPublicCurrentRequiresItsOwnSuccessfulWrite(t *testing.T) {
	a, main, _, _ := scopedPublicExpiry(t)
	fresh := admitFreshPreloadServiceNamed(t, main, "delayed-public-replacement")
	updates := capturedPostResetPreload(t, fresh.selectedCore.Join.ServiceToken)
	for _, update := range updates {
		runCheckpointExpiryRequest(t, fresh, postResetPreloadRequest(fresh, update))
	}
	committed := cloneWorldReference(updates[0].Requested)
	committed.Peer.Owner = fresh.selectedCore.Join.ServiceToken
	request := postResetPreloadRequest(fresh, worldAuthority{Current: committed,
		Requested: &worldReference{bubbleReference: bubbleReference{Index: -1, Ordinal: -1, Hash: EmptyDefinitionHash}}, State: resourcePointer(int8(5))})
	fresh.conn = &storyPartialWriteConn{fail: true}
	done := make(chan error, 1)
	go func() { done <- fresh.handleGeneratedStory(t.Context(), request) }()
	batch := nextStoryBatch(t, t.Context(), fresh)
	if !fresh.selectedCore.PeerWithdrawn || len(a.checkpoint.auxiliaryReloads) != 1 {
		t.Fatal("prepared public Current admitted gameplay before its write")
	}
	if err := finishStoryBatch(fresh, batch); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("expected public Current write failure", err)
	}
	if err := <-done; !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("expected failed public Current handler", err)
	}
	if !fresh.selectedCore.PeerWithdrawn || fresh.ownsSensorIdle(fresh.sensorIdle) || len(a.checkpoint.auxiliaryReloads) != 1 {
		t.Fatal("failed public Current consumed the reload proof or enabled idle publication")
	}
	gameplay := request
	gameplay.Kind = SAKind06
	if err := fresh.handleGeneratedStory(t.Context(), gameplay); err == nil {
		t.Fatal("failed public Current admitted native sensor input")
	}
	runCheckpointExpiryRequest(t, fresh, request)
	if fresh.selectedCore.PeerWithdrawn || !fresh.selectedCore.ClientSceneInitialized || len(a.checkpoint.auxiliaryReloads) != 0 {
		t.Fatal("successful retry did not finish the frozen public scene publication")
	}
}

func TestScopedExpiryCannotBecomePrivateOnlyAdmission(t *testing.T) {
	for _, requested := range []bool{false, true} {
		t.Run(map[bool]string{false: "Current only", true: "private Requested"}[requested], func(t *testing.T) {
			a, main, _, expiry := scopedPublicExpiry(t)
			fresh := admitFreshPreloadServiceNamed(t, main, "private-only-replacement")
			update := capturedPostResetPreload(t, fresh.selectedCore.Join.ServiceToken)[0]
			update.Requested = nil
			if requested {
				update.Requested = cloneWorldReference(update.Current)
			}
			if err := fresh.bindStoryWorld(update); err == nil {
				t.Fatal("private-only context consumed a public manager's expiry")
			}
			if fresh.activity != nil || fresh.selectedCore.PeerWithdrawn || fresh.selectedCore.VisitedScenes[72] || a.checkpoint.expiredAuxiliaries[4] != expiry {
				t.Fatal("rejected private context changed scope or consumed retained history")
			}
		})
	}
}

func TestScopedCheckpointParticipantNeedsExactAuthoredGroupContext(t *testing.T) {
	for _, test := range []struct {
		name   string
		mutate func(*selectedAccountCore)
	}{
		{"missing group context", func(core *selectedAccountCore) { core.Membership.Slots[0].Authority.Current = nil }},
		{"changed reference hash", func(core *selectedAccountCore) { core.Membership.Slots[0].Authority.Current.Hash++ }},
		{"foreign group owner", func(core *selectedAccountCore) {
			core.Membership.Slots[0].Authority.Current.Peer = &worldPeer{Role: 1, Owner: 0xabcdef}
		}},
		{"private scope self owner", func(core *selectedAccountCore) {
			core.Membership.Slots[0].Authority.Current.Peer = &worldPeer{Role: 1, Owner: core.Join.ServiceToken}
		}},
		{"changed admission target", func(core *selectedAccountCore) { core.AuxiliaryTarget.Index++ }},
		{"no public admission scope", func(core *selectedAccountCore) { core.AuxiliaryTarget = nil }},
	} {
		t.Run(test.name, func(t *testing.T) {
			_, _, _, public := scopedPublicCheckpointParticipant(t)
			core := public.selectedCore
			test.mutate(core)
			if proof := public.prepareCheckpointAuxiliaryReload(t.Context(), core); proof != nil {
				t.Fatal("unproved private group context participated in the primary checkpoint")
			}
		})
	}
}
