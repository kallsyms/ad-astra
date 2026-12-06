package bap

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

// Block the real serialized writer, rather than manufacturing a publication
// receipt. Only this connection's first write is delayed; later mission output
// uses the same ordinary writer after the membership application commits.
type roiRaidFoundryGoalBlockedConn struct {
	net.Conn
	entered chan struct{}
	release chan struct{}
	first   sync.Once
	unblock sync.Once
	fail    atomic.Bool
}

func (connection *roiRaidFoundryGoalBlockedConn) Write(body []byte) (int, error) {
	connection.first.Do(func() {
		close(connection.entered)
		<-connection.release
	})
	if connection.fail.Load() {
		return len(body) / 2, io.ErrClosedPipe
	}
	return len(body), nil
}

func (connection *roiRaidFoundryGoalBlockedConn) allowWrite() {
	connection.unblock.Do(func() { close(connection.release) })
}

func TestROIRaidFoundryRequestAlreadyEnqueuedLoadAcknowledgement(t *testing.T) {
	for _, mode := range []string{"goal0", "failed_goal0_retry", "canceled_goal0_waiter", "ready_only", "missing_current", "earlier_goal3"} {
		t.Run(mode, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				trial := roiRaidFoundryRequestTrial(t, nil)
				activity, session := trial.activity, trial.sessions[1]
				join := NewSelectedAccountRequest(session.serviceToken, SAJoinRequest, nil, 0)
				roiRaidFoundryRequestIngress(t, session, roiRaidFoundryNestRequest(session))
				extra := func(value byte) SelectedAccountRequest {
					return roiRaidFoundryAuthorityRequest(session, worldAuthority{Requested: &worldReference{
						bubbleReference: bubbleReference{Index: 192, Ordinal: 192, Hash: roiRaidNestEntranceHash},
						Extra:           resourcePointer(value),
					}})
				}
				// The received R3 order adds a same-target scalar, withdraws
				// Current, and clears that scalar before admitting Current192.
				roiRaidFoundryRequestIngress(t, session, extra(1))
				if mode != "missing_current" {
					roiRaidFoundryRequestIngress(t, session, roiRaidFoundryAuthorityRequest(session, worldAuthority{
						Current: &worldReference{bubbleReference: bubbleReference{Index: -1, Ordinal: -1, Hash: EmptyDefinitionHash}},
					}))
				}
				roiRaidFoundryRequestIngress(t, session, extra(0))
				if mode != "missing_current" {
					roiRaidFoundryRequestIngress(t, session, roiRaidFoundryAuthorityRequest(session, worldAuthority{
						Current: &worldReference{bubbleReference: bubbleReference{Index: 192, Ordinal: 192, Hash: roiRaidNestEntranceHash}},
					}))
				}
				roiRaidFoundryRequestIngress(t, session, roiCampaignNativePlayerFeedback(t, session, 24, 1, false))
				roiRaidFoundryRequestIngress(t, session, roiCampaignNativePlayerFeedback(t, session, 24, 2, mode != "ready_only"))
				session.mu.Lock()
				core := session.selectedCore
				proof := getActivityExtension[roiRaidFoundryRequest](&core.extensions)
				session.mu.Unlock()
				if proof == nil {
					t.Fatal("native load continuation lost the earned request before its acknowledgement")
				}
				goalPhase := int8(0)
				if mode == "earlier_goal3" {
					goalPhase = 3
				} else {
					roiRaidFoundryRequestIngress(t, session, startupLoadRequest(join, 3, proof.target))
				}

				blocked := &roiRaidFoundryGoalBlockedConn{Conn: session.conn, entered: make(chan struct{}), release: make(chan struct{})}
				blocked.fail.Store(mode == "failed_goal0_retry")
				t.Cleanup(blocked.allowWrite)
				session.conn = blocked
				requestContext, cancelRequest := context.WithCancel(trial.ctx)
				defer cancelRequest()
				request := startupLoadRequest(join, goalPhase, proof.target)
				// Exercise the real generic C15 handler and ordinary publication
				// queue before invoking the production adapter. Keeping these
				// existing pipeline stages separate controls their async order.
				if handled, err := session.handleSelectedAccountCore(trial.ctx, request); !handled || err != nil {
					t.Fatal("generic acknowledgement ingress", handled, err)
				}
				queued, err := session.queueSelectedAccountPublication(trial.ctx, core, nil)
				if err != nil || queued == nil {
					t.Fatal("ordinary publisher did not own the first queued write", err)
				}
				select {
				case <-blocked.entered:
				case <-time.After(5 * time.Second):
					t.Fatal("ordinary publisher did not enqueue the acknowledgement")
				}
				session.mu.Lock()
				prepared := core.Publication.prepared
				if prepared == nil || !prepared.enqueued || prepared.finished == nil || prepared.data.load == nil ||
					prepared != queued.prepared || prepared.data.load.after.GoalPhase != goalPhase || prepared.written || !core.Publication.loadPending() {
					session.mu.Unlock()
					t.Fatal("fixture did not hold an already-enqueued, unapplied load acknowledgement")
				}
				frozenRows := clonePublicationRows(prepared.rows)
				session.mu.Unlock()
				if mode == "earlier_goal3" {
					// Preparation has applied Goal3 locally, while its write is
					// still blocked. A real Goal0 now belongs to the next queued
					// publication and must also commit before phase exit.
					request = startupLoadRequest(join, 0, proof.target)
					if handled, err := session.handleSelectedAccountCore(trial.ctx, request); !handled || err != nil {
						t.Fatal("Goal0 behind the earlier Goal3 write", handled, err)
					}
				}
				done := make(chan error, 1)
				go func() {
					activity.mu.Lock()
					defer activity.mu.Unlock()
					err := activity.input(requestContext, session, request)
					if err == nil {
						err = activity.activityAdapter().ReconcileScene(requestContext, activity, session)
					}
					done <- err
				}()
				synctest.Wait()
				select {
				case err := <-done:
					t.Fatal("adapter returned before the already-enqueued whole write", err)
				default:
				}
				if activity.game.Snapshot().State["phase"] != "foundry" {
					t.Fatal("an unwritten acknowledgement earned phase exit")
				}
				if mode == "canceled_goal0_waiter" {
					cancelRequest()
					synctest.Wait()
					if err := <-done; !errors.Is(err, context.Canceled) {
						t.Fatal("canceled adapter waiter", err)
					}
				}
				blocked.allowWrite()
				synctest.Wait()
				// The adapter must use the broadcast receipt, leaving the
				// ordinary publisher's original result channel available.
				select {
				case publisherError := <-queued.done:
					if mode == "failed_goal0_retry" && !errors.Is(publisherError, io.ErrClosedPipe) ||
						mode != "failed_goal0_retry" && publisherError != nil {
						t.Fatal("original publication result", publisherError)
					}
				default:
					t.Fatal("adapter consumed the ordinary publisher's result")
				}
				if mode != "canceled_goal0_waiter" {
					err := <-done
					if mode == "failed_goal0_retry" {
						if err == nil {
							t.Fatal("failed whole write was accepted")
						}
					} else if err != nil {
						t.Fatal("ordinary acknowledgement completion", err)
					}
				}
				if mode == "failed_goal0_retry" {
					session.mu.Lock()
					retained := core.Publication.prepared == prepared && !prepared.written && core.Publication.loadPending() &&
						getActivityExtension[roiRaidFoundryRequest](&core.extensions) == proof
					session.mu.Unlock()
					if !retained || activity.game.Snapshot().State["phase"] != "foundry" {
						t.Fatal("failed acknowledgement lost its frozen retry or acquired phase credit")
					}
					blocked.fail.Store(false)
				}
				if mode == "failed_goal0_retry" || mode == "canceled_goal0_waiter" {
					roiRaidFoundryRequestIngress(t, session, NewSelectedAccountRequest(session.serviceToken, SAActivityClientKeepaliveRequest, nil, 0))
				}
				if mode == "ready_only" || mode == "missing_current" {
					if activity.game.Snapshot().State["phase"] != "foundry" {
						t.Fatal("written Goal0 borrowed missing Current or Started")
					}
					return
				}
				session.mu.Lock()
				written := prepared.written
				unchanged := len(frozenRows) == len(prepared.rows)
				for index := range frozenRows {
					unchanged = unchanged && bytes.Equal(frozenRows[index].Body, prepared.rows[index].Body)
				}
				session.mu.Unlock()
				if !written || !unchanged {
					t.Fatal("acknowledgement did not retain the ordinary frozen receipt")
				}
				state := activity.game.Snapshot()
				if state.State["phase"] != "nest" || state.State["sceneEpoch"] != float64(5) || state.State["phaseCleared"] == true {
					t.Fatal("written native load did not enter only Nest travel", state.State["phase"])
				}
				roiRaidFoundryRequestIngress(t, session, request)
				if activity.game.Snapshot().State["phase"] != "nest" || activity.game.Snapshot().State["sceneEpoch"] != float64(5) {
					t.Fatal("duplicate acknowledgement earned another phase exit")
				}
			})
		})
	}
}
