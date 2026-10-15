package bap

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"reflect"
	"testing"
	"time"
)

func ordinaryPreloadCapturedRequest(t *testing.T, session *Session, frame int) SelectedAccountRequest {
	t.Helper()
	data, err := os.ReadFile("../../../testdata/research/rpcs3/analysis/20261009-earth-native-recovery/ordinary-preload-boundary.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Chronology []struct {
			Frame int
			Kind  string
			Body  string `json:"schema_body_hex"`
			Hash  string `json:"body_sha256"`
		}
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	for _, record := range fixture.Chronology {
		if record.Frame != frame {
			continue
		}
		body, err := hex.DecodeString(record.Body)
		if err != nil {
			t.Fatal(err)
		}
		digest := sha256.Sum256(body)
		if hex.EncodeToString(digest[:]) != record.Hash {
			t.Fatal("independent native body hash differs", frame)
		}
		kind := SAClientAuthoritativeDataUpdate
		if record.Kind == "C0e" {
			kind = SAPeerLeaveRequest
		} else if record.Kind != "C15" {
			t.Fatal("fixture is not a world control", record.Kind)
		}
		request := NewSelectedAccountRequest(session.serviceToken, kind, body, 0)
		parsed, err := ParseSelectedAccountRequest(request.Marshal())
		if err != nil {
			t.Fatal(err)
		}
		return parsed
	}
	t.Fatal("missing native world-control frame", frame)
	return SelectedAccountRequest{}
}

func ordinaryDepartureTrial(t *testing.T) (*activityInstance, *Session, *Session, *Session) {
	t.Helper()
	a, main, primary, _ := postResetPreloadTrial(t, false)
	primary.outbound = make(chan outboundBatch, 8)
	primary.lifetime = t.Context()
	old := admitFreshPreloadServiceNamed(t, main, "ordinary-old-world")
	request := ordinaryPreloadCapturedRequest(t, old, 13066)
	runCheckpointExpiryRequest(t, old, request)
	if old.activity != a || old.restorationSocket != 4 || a.sockets[3] != old {
		t.Fatal("actual first C03/full native C15 did not bind its public role")
	}
	update, ok := decodeWorldAuthority(request.Body)
	if !ok || update.Requested == nil || update.Current == nil {
		t.Fatal("native ordinary preload lacks Current/Requested")
	}
	primary.towerBubble.current = resourcePointer(update.Current.bubbleReference)
	public := cloneWorldReference(update.Requested)
	public.Peer.Owner = old.selectedCore.Join.ServiceToken
	runCheckpointExpiryRequest(t, old, postResetPreloadRequest(old, worldAuthority{Current: public}))
	return a, main, primary, old
}

func TestOrdinaryStoryWorldLeaveAllowsFreshAdmission(t *testing.T) {
	for _, closeBeforeReplacement := range []bool{false, true} {
		name := "departed transport still open"
		if closeBeforeReplacement {
			name = "departed transport closed and unregistered"
		}
		t.Run(name, func(t *testing.T) {
			a, main, primary, old := ordinaryDepartureTrial(t)
			oldCore, generation := old.selectedCore, old.resourceJoinGeneration
			marker := StorySensorKey{0xfeedabcd, 4, 0}
			oldCore.MissionAuthority[marker] = ObjectInitialState{Enabled: true}
			oldCore.Allocated[entityMaskBytes-1] = 0xa0
			old.towerBubble.sensorSequence = 98765
			checkpoint := a.checkpoint.state
			runCheckpointExpiryRequest(t, old, ordinaryPreloadCapturedRequest(t, old, 7496))
			if old.selectedCore != nil || old.resourceJoin != nil || old.activity != nil ||
				old.restorationSocket != 0 || a.sockets[3] != nil || a.sockets[0] != primary {
				t.Fatal("completed ordinary leave retained its auxiliary admission/role")
			}
			if _, exists := main.activityServiceLeases[old.id]; exists {
				t.Fatal("departed manager retained a gameplay service lease")
			}
			if closeBeforeReplacement {
				old.closed.Store(true)
				old.closeMissionCheckpoint(nil)
				main.server.Registry.unregister(old.id)
			}
			fresh := admitFreshPreloadServiceNamed(t, main, "ordinary-new-world")
			ledger := fresh.selectedCore.Allocated
			runCheckpointExpiryRequest(t, fresh, ordinaryPreloadCapturedRequest(t, fresh, 13066))
			// The sparse owner-bearing continuation uses the newly issued token;
			// raw captured full C15 and leave bodies above remain unchanged.
			updates := capturedPostResetPreload(t, fresh.selectedCore.Join.ServiceToken)
			runCheckpointExpiryRequest(t, fresh, postResetPreloadRequest(fresh, updates[1]))
			core := fresh.selectedCore
			if a.sockets[3] != fresh || fresh.activity != a || fresh.restorationSocket != 4 ||
				core.AuxiliaryTarget == nil || core.AuxiliaryTarget.Index != 88 || core.PeerWithdrawn {
				t.Fatal("fresh authenticated public target did not use ordinary role admission")
			}
			if core.MissionAuthority[marker] != nil || core.MissionSeed == oldCore.MissionSeed ||
				fresh.towerBubble.sensorSequence == 98765 || !reflect.DeepEqual(core.Allocated, ledger) ||
				core.StoryRecovery != nil || core.VisitedScenes[72] {
				t.Fatal("fresh preload inherited retired authority, framing, reservation or private scene")
			}
			owner := cloneWorldReference(updates[0].Requested)
			owner.Peer.Owner = core.Join.ServiceToken
			runCheckpointExpiryRequest(t, primary, postResetPreloadRequest(primary, worldAuthority{Requested: owner}))
			runCheckpointExpiryRequest(t, fresh, postResetPreloadRequest(fresh, worldAuthority{Current: owner}))
			if !core.ClientSceneInitialized || !core.VisitedScenes[88] || core.VisitedScenes[72] {
				t.Fatal("own public Current did not commit its scoped scene")
			}
			lease := main.activityServiceLeases[fresh.id]
			if old.retireSelectedAccountAfterLeave(oldCore, generation) {
				t.Fatal("late old completion retired an admission twice")
			}
			old.closed.Store(true)
			old.closeMissionCheckpoint(nil)
			main.server.Registry.unregister(old.id)
			if a.sockets[3] != fresh || main.activityServiceLeases[fresh.id] != lease || a.checkpoint.state != checkpoint {
				t.Fatal("late departed cleanup changed the fresh role/lease or primary checkpoint")
			}
		})
	}
}

func TestOrdinaryPublicManagerLeavePreservesSameSocketAdmission(t *testing.T) {
	main, session := admittedPublicWorldForTest(t, cosmodromePatrolActivity)
	core := session.selectedCore
	lease := main.activityServiceLeases[session.id]
	if session.activity != nil || session.restorationSocket != 0 {
		t.Fatal("public manager unexpectedly owns a story role")
	}
	body, err := core.Join.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	join := NewSelectedAccountRequest(session.serviceToken, SAJoinRequest, body, 0)
	leave := NewSelectedAccountRequest(session.serviceToken, SAPeerLeaveRequest, (SelectedAccountPeerLeaveBody{}).Marshal(), 0)
	if handled, err := session.handleSelectedAccountCore(t.Context(), leave); err != nil || !handled {
		t.Fatal("public manager leave", err)
	}
	if session.selectedCore != nil || main.activityServiceLeases[session.id] != lease {
		t.Fatal("unbound public manager lost its authenticated open service lease")
	}
	if err := session.observeResourceJoin(t.Context(), join.Marshal()); err != nil {
		t.Fatal(err)
	}
	if _, err := session.admitSelectedAccountCore(t.Context(), join, cosmodromePatrolActivity); err != nil {
		t.Fatal("same-socket C03 readmission", err)
	}
	if session.selectedCore == core || session.activity != nil || main.activityServiceLeases[session.id] != lease {
		t.Fatal("public readmission reused the departed core or claimed a story role")
	}
}

func TestOrdinaryStoryWorldDepartureRejectsUnownedLeave(t *testing.T) {
	for _, name := range []string{"malformed body", "foreign token", "stale core", "stale generation", "foreign lease", "replaced role", "mission publishing", "deferred snapshot", "new frozen owner"} {
		t.Run(name, func(t *testing.T) {
			a, main, _, old := ordinaryDepartureTrial(t)
			core, generation := old.selectedCore, old.resourceJoinGeneration
			request := ordinaryPreloadCapturedRequest(t, old, 7496)
			switch name {
			case "malformed body":
				request.Body = request.Body[:19]
			case "foreign token":
				request.ServiceToken[0] ^= 0xff
			case "stale core":
				core = &selectedAccountCore{Story: old.selectedCore.Story, Role: SelectedAccountCurrentWorldStream}
			case "stale generation":
				generation++
			case "foreign lease":
				lease := main.activityServiceLeases[old.id]
				lease.Session = &Session{id: "foreign"}
				main.activityServiceLeases[old.id] = lease
			case "replaced role":
				a.sockets[3] = &Session{id: "replacement"}
			case "mission publishing":
				core.MissionPublishing = true
			case "deferred snapshot":
				core.DeferredMissionSnapshot = &missionSnapshotDemand{}
			case "new frozen owner":
				a.storyPending = map[string]*storyDeliveryPlan{"new-effect": {owners: map[int]*storyDeliveryOwner{4: {target: old, core: core, generation: generation}}}}
			}
			previous := a.sockets[3]
			if name == "malformed body" || name == "foreign token" {
				if err := old.handleGeneratedStory(t.Context(), request); err == nil {
					t.Fatal("invalid native leave accepted")
				}
			} else if old.retireSelectedAccountAfterLeave(core, generation) {
				t.Fatal("unowned departure detached a role")
			}
			if old.selectedCore == nil || old.resourceJoin == nil || a.sockets[3] != previous {
				t.Fatal("rejected leave mutated admission or another role")
			}
		})
	}
}

func ordinaryDepartureEffect(t *testing.T, old *Session) (storySensorCommand, StorySensorKey) {
	t.Helper()
	scene, err := destinationPackageScene(old.selectedCore.Catalog, 88)
	if err != nil {
		t.Fatal(err)
	}
	for _, definition := range scene.Sensors {
		key, err := definition.sensorKey()
		if err != nil {
			t.Fatal(err)
		}
		if key.Variant == 4 {
			return storySensorCommand{Role: 4, Registry: key.Key, Name: definition.Name, Family: 4,
				State: ObjectInitialState{Enabled: true}, Restart: true}, key
		}
	}
	t.Fatal("independent authored public scene lacks an object")
	return storySensorCommand{}, StorySensorKey{}
}

func TestOrdinaryStoryWorldDepartureSettlesFrozenEffects(t *testing.T) {
	for _, late := range []bool{false, true} {
		name := "failed write preserves owner and exact retry"
		if late {
			name = "canceled waiter recognizes late receipt once"
		}
		t.Run(name, func(t *testing.T) {
			a, main, _, old := ordinaryDepartureTrial(t)
			wait, stop := context.WithTimeout(t.Context(), 10*time.Second)
			defer stop()
			core := old.selectedCore
			command, key := ordinaryDepartureEffect(t, old)
			attempt, cancel := context.WithCancel(t.Context())
			defer cancel()
			done := make(chan error, 1)
			go func() {
				a.mu.Lock()
				defer a.mu.Unlock()
				done <- a.projectStoryCommands(attempt, "before-departure", []storySensorCommand{command})
			}()
			batch := nextStoryBatch(t, wait, old)
			if late {
				cancel()
				if err := awaitLeaveResult(t, wait, done); !errors.Is(err, context.Canceled) {
					t.Fatal(err)
				}
				if err := finishStoryBatch(old, batch); err != nil {
					t.Fatal(err)
				}
			} else {
				old.conn = &storyPartialWriteConn{fail: true}
				if err := finishStoryBatch(old, batch); !errors.Is(err, io.ErrClosedPipe) {
					t.Fatal(err)
				}
				if err := awaitLeaveResult(t, wait, done); !errors.Is(err, io.ErrClosedPipe) {
					t.Fatal(err)
				}
			}
			state := core.MissionAuthority[key].(ObjectInitialState)
			if a.storyPending["before-departure"] == nil || !core.MissionPublishing {
				t.Fatal("undelivered/canceled effect lost its exact retained owner")
			}
			leave := ordinaryPreloadCapturedRequest(t, old, 7496)
			if !late {
				go func() { done <- old.handleGeneratedStory(t.Context(), leave) }()
				retry := nextStoryBatch(t, wait, old)
				if !reflect.DeepEqual(retry.messages[0].payload, batch.messages[0].payload) || retry.messages[0].context != batch.messages[0].context {
					t.Fatal("leave re-created the frozen effect instead of retrying its exact bytes")
				}
				if err := finishStoryBatch(old, retry); !errors.Is(err, io.ErrClosedPipe) {
					t.Fatal(err)
				}
				if err := awaitLeaveResult(t, wait, done); !errors.Is(err, io.ErrClosedPipe) {
					t.Fatal(err)
				}
				if a.sockets[3] != old || old.selectedCore != core || a.storyPending["before-departure"] == nil {
					t.Fatal("failed effect drain detached its owner")
				}
			}
			old.conn = &storyPartialWriteConn{}
			rows := runCheckpointExpiryRequest(t, old, leave)
			if late && len(rows) != 0 {
				t.Fatal("late successful effect was sent again during leave")
			}
			if old.selectedCore != nil || a.sockets[3] != nil || a.storyPending["before-departure"] != nil || !a.storyApplied["before-departure"] {
				t.Fatal("settled immutable effect did not release the departed role")
			}
			if !reflect.DeepEqual(core.MissionAuthority[key], state) {
				t.Fatal("leave re-applied the controller restart")
			}
			fresh := admitFreshPreloadServiceNamed(t, main, "after-frozen-effect")
			runCheckpointExpiryRequest(t, fresh, ordinaryPreloadCapturedRequest(t, fresh, 13066))
			a.mu.Lock()
			err := a.projectStoryCommands(t.Context(), "before-departure", []storySensorCommand{command})
			a.mu.Unlock()
			if err != nil || len(fresh.outbound) != 0 || !a.storyApplied["before-departure"] {
				t.Fatal("completed old effect applied again to the fresh manager", err)
			}
		})
	}
}

func TestOrdinaryStoryWorldDeparturePreservesActiveAndLostTransportOwners(t *testing.T) {
	for _, closed := range []bool{false, true} {
		t.Run(map[bool]string{false: "live owner refuses replacement", true: "unexpected EOF retains recovery"}[closed], func(t *testing.T) {
			a, main, _, old := ordinaryDepartureTrial(t)
			oldCore := old.selectedCore
			old.closed.Store(closed) // Ordinary EOF does not execute successful C0e.
			if closed {
				main.server.Registry.unregister(old.id)
			}
			fresh := admitFreshPreloadServiceNamed(t, main, "transport-replacement")
			authority, ok := decodeWorldAuthority(ordinaryPreloadCapturedRequest(t, fresh, 13066).Body)
			if !ok {
				t.Fatal("invalid independent C15")
			}
			err := fresh.bindStoryWorld(authority)
			if !closed {
				if err == nil || a.sockets[3] != old {
					t.Fatal("fresh service replaced a live scene owner", err)
				}
				return
			}
			if err != nil || a.sockets[3] != fresh || fresh.selectedCore.MissionSeed != oldCore.MissionSeed {
				t.Fatal("unexpected transport replacement lost existing recovery", err)
			}
		})
	}
}

func TestOrdinaryStoryWorldDepartureWaitsForFailedPublication(t *testing.T) {
	a, _, _, old := ordinaryDepartureTrial(t)
	core := old.selectedCore
	core.Publication.pending.globals = []SelectedAccountResponse{NewSelectedAccountResponse(old.serviceToken, 2, []byte{1})}
	old.conn = &storyPartialWriteConn{fail: true}
	done := make(chan error, 1)
	request := ordinaryPreloadCapturedRequest(t, old, 7496)
	go func() { done <- old.handleGeneratedStory(t.Context(), request) }()
	batch := nextStoryBatch(t, t.Context(), old)
	if err := finishStoryBatch(old, batch); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	if err := awaitLeaveResult(t, t.Context(), done); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	if old.selectedCore != core || a.sockets[3] != old {
		t.Fatal("failed leave publication freed a still-owned role")
	}
	old.conn = &storyPartialWriteConn{}
	runCheckpointExpiryRequest(t, old, ordinaryPreloadCapturedRequest(t, old, 7496))
	if old.selectedCore != nil || a.sockets[3] != nil {
		t.Fatal("successful frozen publication retry retained departed role")
	}
}

func TestOrdinaryStoryWorldDepartureDoesNotDetachCheckpointReset(t *testing.T) {
	a, main, _, auxiliary := checkpointExpiryTrial(t)
	core, lease := auxiliary.selectedCore, main.activityServiceLeases[auxiliary.id]
	if !core.PeerWithdrawn || auxiliary.retireSelectedAccountAfterLeave(core, auxiliary.resourceJoinGeneration) {
		t.Fatal("ordinary departure accepted a checkpoint-withdrawn peer")
	}
	if auxiliary.selectedCore != core || a.sockets[1] != auxiliary || main.activityServiceLeases[auxiliary.id] != lease {
		t.Fatal("checkpoint peer reset lost authentication or role")
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if auxiliary.captureCheckpointAuxiliaryExpiry(ctx, io.EOF) != nil {
		t.Fatal("canceled reset became an ordinary departure")
	}
}
