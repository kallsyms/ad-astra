package bap

import (
	"encoding/binary"
	"encoding/json"
	"io"
	"os"
	"reflect"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// Exercise the first C03 through the production handler, rather than directly
// creating a core and then sending an authenticated join retransmission.
func admitFreshPreloadService(t *testing.T, main *Session) *Session {
	return admitFreshPreloadServiceNamed(t, main, "fresh-public-preload")
}

func admitFreshPreloadServiceNamed(t *testing.T, main *Session, id string) *Session {
	t.Helper()
	account, character, err := main.accountProjectionState(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	accountKey, _ := parseHexUint64(account.ParentKeyHex)
	characterKey, _ := parseHexUint64(character.RuntimeKeyHex)
	fresh := &Session{id: id, role: "activity", server: main.server,
		authenticatedAccountID: main.authenticatedAccountID, lifetime: t.Context(), outbound: make(chan outboundBatch, 8)}
	main.server.Registry.register(fresh)
	if err := fresh.issueActivityServiceLease(nil); err != nil {
		t.Fatal(err)
	}
	token := fresh.currentServiceToken()
	join := SelectedAccountJoin{ServiceToken: binary.BigEndian.Uint64(token[:]), Identity: SelectedAccountJoinIdentity{
		AccountKey: accountKey, CharacterKey: characterKey, HardwareID: [8]byte{1, 2, 3, 4, 5, 6, 7, 8}, ConnectionIdentity: 4321,
	}}
	body, err := join.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	request := NewSelectedAccountRequest(token, SAJoinRequest, body, 0)
	if err := fresh.observeResourceJoin(t.Context(), request.Marshal()); err != nil {
		t.Fatal(err)
	}
	if fresh.selectedCore != nil {
		t.Fatal("first native join was pre-admitted")
	}
	t.Cleanup(func() {
		fresh.mu.Lock()
		fresh.stopSensorIdle()
		if fresh.selectedCore != nil {
			fresh.selectedCore.Publication.stop()
		}
		fresh.mu.Unlock()
	})
	runCheckpointExpiryRequest(t, fresh, request)
	if fresh.selectedCore == nil || fresh.selectedCore.Role != SelectedAccountCurrentWorldStream || fresh.selectedCore.Published {
		t.Fatal("first C03 did not establish a fresh deferred auxiliary manager")
	}
	return fresh
}

func capturedPostResetPreload(t *testing.T, token uint64) []worldAuthority {
	t.Helper()
	data, err := os.ReadFile("../../../testdata/research/rpcs3/analysis/20261009-earth-post-reset-preload/native-sequence.json")
	if err != nil {
		t.Fatal(err)
	}
	type reference struct {
		Ordinal int32
		Hash    uint32
		Index   int32
		Kind    int8
		Mode    int8
		Peer    *struct {
			Flags           byte
			Role            int8
			OwnerConnection string `json:"owner_connection"`
		}
	}
	var fixture struct {
		Updates []struct {
			Authority struct {
				Current, Requested *reference
				State              *int8
				Generation         *byte `json:"flags"`
				Other              *byte `json:"other_flags"`
			}
		} `json:"auxiliary_updates"`
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	convert := func(in *reference) *worldReference {
		if in == nil {
			return nil
		}
		out := &worldReference{bubbleReference: bubbleReference{Ordinal: in.Ordinal, Hash: in.Hash, Index: in.Index, Kind: in.Kind, Mode: in.Mode}}
		if in.Peer != nil {
			out.Peer = &worldPeer{Flags: in.Peer.Flags, Role: in.Peer.Role}
			switch in.Peer.OwnerConnection {
			case "zero":
			case "connection3":
				out.Peer.Owner = token
			default:
				t.Fatal("unrecognized normalized native peer owner")
			}
		}
		return out
	}
	var updates []worldAuthority
	for _, update := range fixture.Updates {
		in := update.Authority
		updates = append(updates, worldAuthority{Current: convert(in.Current), Requested: convert(in.Requested),
			Flags: in.Generation, OtherFlags: in.Other, State: in.State})
	}
	if len(updates) != 2 || updates[0].Current == nil || updates[0].Current.Index != 72 ||
		updates[0].Requested == nil || updates[0].Requested.Index != 88 || updates[1].Current != nil {
		t.Fatal("missing independent first-full/sparse native preload chronology")
	}
	return updates
}

func postResetPreloadRequest(session *Session, authority worldAuthority) SelectedAccountRequest {
	var body SchemaBitWriter
	body.WriteBit(true)
	writeWorldDelta(&body, authority)
	return NewSelectedAccountRequest(session.serviceToken, SAClientAuthoritativeDataUpdate, body.Bytes(), 0)
}

func setPostResetRuntime(t *testing.T, a *activityInstance) {
	t.Helper()
	runtime, err := game.OpenDefinition(t.Context(), t.Name()+"/recovered", a.owner, game.Definition{
		Activity: "will-of-crota",
		Source: `(function(ctx) {
                ctx.on("recovered", function() {
                    ctx.state.scene = "terrestrial";
                    ctx.state.sceneEpoch = 3;
                    ctx.state.interrupted = false;
                });
            })`,
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := runtime.Dispatch(t.Context(), game.Event{ID: "completed-reset", Type: "recovered"}); err != nil {
		t.Fatal(err)
	}
	a.game = runtime
}

func postResetPreloadBeforeCompletion(t *testing.T, history bool) (*activityInstance, *Session, *Session, *Session) {
	t.Helper()
	a, main, primary, auxiliary := checkpointExpiryTrial(t)
	// Native old Shore service occupies ordinary map11 role4 even
	// while the group's committed Current is the primary's map9.
	a.sockets[1], a.sockets[3] = nil, auxiliary
	auxiliary.restorationSocket = 4
	if proof, exists := a.checkpoint.auxiliaryReloads[auxiliary]; exists {
		proof.socket = 4
		a.checkpoint.auxiliaryReloads[auxiliary] = proof
	}
	if history {
		expiry := auxiliary.captureCheckpointAuxiliaryExpiry(t.Context(), io.EOF)
		if expiry == nil {
			t.Fatal("missing independently guarded old-role expiry")
		}
		closeCheckpointExpiryForTest(t, auxiliary, expiry)
		checkpointPrimaryAcquired(a, primary)
		a.checkpoint.state.step = 6
		setPostResetRuntime(t, a)
	} else {
		a.sockets[3] = nil
		a.checkpoint.cancel()
	}
	return a, main, primary, auxiliary
}

func checkpointPostResetCompletionPlan(a *activityInstance, primary *Session) checkpointPlan {
	next := *a.checkpoint.state
	next.step = 7
	membership := cloneMembershipDelta(primary.selectedCore.Membership)
	load := primary.selectedCore.Load
	load.Phase = 4
	membership.Load = load.Marshal()
	return checkpointPlan{Next: next, Actions: []checkpointAction{{Kind: "membership", Membership: &membership}}}
}

func deliverPostResetCompletion(t *testing.T, a *activityInstance, primary *Session) {
	t.Helper()
	primary.outbound = make(chan outboundBatch, 8)
	primary.lifetime = t.Context()
	primary.conn = &storyPartialWriteConn{}
	primary.cryptoReady, primary.crypto = true, newSessionCryptoFromPlaintext(sessionPlaintext())
	done := make(chan error, 1)
	go func() {
		a.mu.Lock()
		defer a.mu.Unlock()
		done <- a.checkpoint.deliver(t.Context(), a, primary, checkpointPostResetCompletionPlan(a, primary))
	}()
	batch := nextStoryBatch(t, t.Context(), primary)
	if err := finishStoryBatch(primary, batch); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}

func postResetPreloadTrial(t *testing.T, history bool) (*activityInstance, *Session, *Session, *Session) {
	t.Helper()
	a, main, primary, old := postResetPreloadBeforeCompletion(t, history)
	if history {
		deliverPostResetCompletion(t, a, primary)
		if a.sockets[3] != nil || len(a.checkpoint.expiredAuxiliaries) != 0 || a.checkpoint.state.step != 7 {
			t.Fatal("committed completion retained unbound old role reconstruction")
		}
	}
	return a, main, primary, old
}

func TestFreshPrivateCurrentPublicPreloadWithAndWithoutCheckpoint(t *testing.T) {
	t.Parallel()
	for _, history := range []bool{false, true} {
		name := "ordinary fresh target"
		if history {
			name = "completed checkpoint expired role"
		}
		t.Run(name, func(t *testing.T) {
			a, main, primary, auxiliary := postResetPreloadTrial(t, history)
			fresh := admitFreshPreloadService(t, main)
			updates := capturedPostResetPreload(t, fresh.selectedCore.Join.ServiceToken)
			if history {
				primary.towerBubble.current = resourcePointer(updates[0].Current.bubbleReference)
				primary.towerBubble.requested = resourcePointer(updates[0].Requested.bubbleReference)
			}
			beforeLedger := fresh.selectedCore.Allocated
			for _, update := range updates {
				runCheckpointExpiryRequest(t, fresh, postResetPreloadRequest(fresh, update))
			}
			core := fresh.selectedCore
			if fresh.activity != a || fresh.restorationSocket != 4 || a.sockets[3] != fresh || core.PeerWithdrawn ||
				core.AuxiliaryScene == nil || core.AuxiliaryScene.Index != 88 || core.AuxiliaryTarget == nil || core.AuxiliaryTarget.Index != 88 ||
				len(a.checkpoint.auxiliaryReloads) != 0 || len(a.checkpoint.expiredAuxiliaries) != 0 {
				t.Fatal("ordinary public target inherited private reset scope")
			}
			if core.ClientSceneInitialized || core.VisitedScenes[72] || !reflect.DeepEqual(core.Allocated, beforeLedger) ||
				core.MissionAuthority[StorySensorKey{0xfeedabcd, 4, 0}] != nil || fresh.towerBubble.sensorSequence == 98765 {
				t.Fatal("fresh preload acquired private source or inherited old manager state")
			}
			if reference, committed := core.sceneReference(&fresh.towerBubble); reference == nil || reference.Index != 88 || committed {
				t.Fatal("private context Current became target scene authority")
			}
			checkpointState := a.checkpoint.state
			lease := main.activityServiceLeases[fresh.id]
			auxiliary.closeMissionCheckpoint(nil)
			auxiliary.server.Registry.unregister(auxiliary.id)
			if main.activityServiceLeases[fresh.id] != lease || a.sockets[3] != fresh || a.checkpoint.state != checkpointState {
				t.Fatal("late old close retired the new target or completed primary fence")
			}
			committed := cloneWorldReference(updates[0].Requested)
			committed.Peer.Owner = core.Join.ServiceToken
			runCheckpointExpiryRequest(t, fresh, postResetPreloadRequest(fresh, worldAuthority{
				Current: committed, Requested: &worldReference{bubbleReference: bubbleReference{Index: -1, Ordinal: -1, Hash: EmptyDefinitionHash}},
				State: resourcePointer(int8(5)),
			}))
			if !core.ClientSceneInitialized || !core.VisitedScenes[88] || core.VisitedScenes[72] || core.PeerWithdrawn {
				t.Fatal("ordinary committed public Current did not initialize its own scene")
			}
			if reference, current := core.sceneReference(&fresh.towerBubble); reference == nil || reference.Index != 88 || !current {
				t.Fatal("committed public target lost normal scene authority")
			}
			if history && (a.checkpoint.state != checkpointState || a.checkpoint.state.step != 7) {
				t.Fatal("ordinary target consumed primary late-release protection")
			}
			if history {
				epoch := primary.towerBubble.epoch
				rows := runCheckpointExpiryRequest(t, primary, NewSelectedAccountRequest(primary.serviceToken, 0x19, authorityTestBody(9, 1, true), 0))
				if len(rows) != 0 || primary.towerBubble.epoch != epoch || a.checkpoint.state != checkpointState {
					t.Fatal("late old source mask purged the reacquired allocation lifetime")
				}
			}
		})
	}
}

func TestFreshPublicPreloadWaitsForInitialPublication(t *testing.T) {
	t.Parallel()
	a, main, primary, _ := postResetPreloadTrial(t, true)
	fresh := admitFreshPreloadService(t, main)
	updates := capturedPostResetPreload(t, fresh.selectedCore.Join.ServiceToken)
	primary.towerBubble.current = resourcePointer(updates[0].Current.bubbleReference)
	primary.towerBubble.requested = resourcePointer(updates[0].Requested.bubbleReference)
	done := make(chan error, 1)
	go func() { done <- fresh.handleGeneratedStory(t.Context(), postResetPreloadRequest(fresh, updates[0])) }()
	// Hold the actual first publication at its writer boundary. The new target
	// must not become a withdrawn reset source merely because delivery pauses.
	batch := nextStoryBatch(t, t.Context(), fresh)
	fresh.mu.Lock()
	core := fresh.selectedCore
	valid := fresh.activity == a && fresh.restorationSocket == 4 && core.AuxiliaryTarget != nil &&
		core.AuxiliaryTarget.Index == 88 && !core.PeerWithdrawn && !core.ClientSceneInitialized && !core.VisitedScenes[72]
	fresh.mu.Unlock()
	if !valid || len(a.checkpoint.auxiliaryReloads) != 0 {
		t.Fatal("pending initial target publication installed private reload authority")
	}
	if err := finishStoryBatch(fresh, batch); err != nil {
		t.Fatal(err)
	}
	deadline := time.NewTimer(10 * time.Second)
	defer deadline.Stop()
	for {
		select {
		case next := <-fresh.outbound:
			if err := finishStoryBatch(fresh, next); err != nil {
				t.Fatal(err)
			}
		case err := <-done:
			if err != nil {
				t.Fatal(err)
			}
			runCheckpointExpiryRequest(t, fresh, postResetPreloadRequest(fresh, updates[1]))
			if core.PeerWithdrawn || core.ClientSceneInitialized || core.VisitedScenes[72] {
				t.Fatal("delayed first publication admitted the context Current")
			}
			return
		case <-deadline.C:
			t.Fatal("initial publication did not finish after writer release")
		}
	}
}

func TestPrivateCurrentPublicTargetRequiresAuthoredPolicyAndLocalIntent(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		name   string
		mutate func(*selectedAccountCore, *worldAuthority)
		want   int32
	}{
		{name: "native implicit private Current", want: 88},
		{name: "explicit current owner", mutate: func(core *selectedAccountCore, update *worldAuthority) {
			update.Current.Peer = &worldPeer{Role: 1, Owner: core.Join.ServiceToken}
		}},
		{name: "foreign requested owner", mutate: func(core *selectedAccountCore, update *worldAuthority) {
			update.Requested.Peer.Owner = core.Join.ServiceToken + 1
		}},
		{name: "requested has no peer intent", mutate: func(_ *selectedAccountCore, update *worldAuthority) { update.Requested.Peer = nil }},
		{name: "requested peer role invalid", mutate: func(_ *selectedAccountCore, update *worldAuthority) { update.Requested.Peer.Role = 0 }},
		{name: "public source retains source first", mutate: func(_ *selectedAccountCore, update *worldAuthority) {
			update.Current = cloneWorldReference(update.Requested)
		}},
		{name: "private requested stays reset path", mutate: func(_ *selectedAccountCore, update *worldAuthority) {
			update.Requested.bubbleReference = update.Current.bubbleReference
		}},
		{name: "missing authored scene", mutate: func(_ *selectedAccountCore, update *worldAuthority) { update.Current.Index = 999 }},
		{name: "different ambient catalog", mutate: func(core *selectedAccountCore, _ *worldAuthority) { core.Catalog = "venus_world" }},
		{name: "primary stream", mutate: func(core *selectedAccountCore, _ *worldAuthority) { core.Role = SelectedAccountPrimaryStream }},
		{name: "activity has no private primary policy", mutate: func(core *selectedAccountCore, _ *worldAuthority) { core.Selection = restorationActivity }},
	} {
		t.Run(test.name, func(t *testing.T) {
			core := &selectedAccountCore{Selection: installedStrikeActivities[300].Selection,
				Role: SelectedAccountCurrentWorldStream, Catalog: "patrol_world", Join: SelectedAccountJoin{ServiceToken: 4321}}
			update := capturedPostResetPreload(t, core.Join.ServiceToken)[0]
			if test.mutate != nil {
				test.mutate(core, &update)
			}
			target := core.initialPublicAuxiliaryTarget(update)
			if test.want == 0 && target != nil || test.want != 0 && (target == nil || target.Index != test.want) {
				t.Fatal("public target choice did not retain authored policy and owner boundaries")
			}
		})
	}
}
