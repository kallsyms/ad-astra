package bap

import (
	"errors"
	"io"
	"testing"
	"testing/synctest"
	"time"
)

func roiRaidFoundrySourceReleaseTrial(t *testing.T) (*retailPresentationTrial, *roiRaidFoundryRequest, byte) {
	t.Helper()
	trial := roiRaidFoundryRequestTrial(t, nil)
	session := trial.sessions[1]
	roiRaidFoundryRequestIngress(t, session, roiRaidFoundryNestRequest(session))
	session.mu.Lock()
	core, wire := session.selectedCore, session.restorationWire()
	proof := getActivityExtension[roiRaidFoundryRequest](&core.extensions)
	slot, valid := sensorSlotForBubble(wire.current.Index)
	owned := valid && wire.sensorOwner != 0 && wire.sensorOwners[slot].enabled && wire.sensorOwners[slot].owner == wire.sensorOwner
	session.mu.Unlock()
	if proof == nil || !owned || slot != 21 {
		t.Fatal("fixture lacks its admitted, published Foundry source ownership")
	}
	return trial, proof, byte(slot)
}

func roiRaidFoundryAbdication(session *Session, source byte) SelectedAccountRequest {
	// The ordinary native shape has one source byte and three complete entity
	// class masks. A minimal nonempty mask exposes membership withdrawal too.
	return NewSelectedAccountRequest(session.serviceToken, 0x20, authorityTestBody(source, 1, false), 0)
}

func roiRaidFoundryAssertCommittedRelease(t *testing.T, session *Session, proof *roiRaidFoundryRequest, source byte) {
	t.Helper()
	session.mu.Lock()
	core, wire := session.selectedCore, session.restorationWire()
	release := wire.entityReleases[source]
	ready := core.missionSceneReadiness
	valid := core.PhaseScenes.observed && core.PhaseScenes.current == proof.current &&
		core.PhaseScenes.occurrence == proof.source.occurrence && wire.current != nil &&
		wire.current.Index == proof.current.Index && wire.current.Hash == proof.current.Hash && wire.current.Ordinal == -1 &&
		wire.sensorReleased[source] && !wire.sensorOwners[source].enabled && release != nil &&
		release.entered && release.withdrawn && release.membershipWithdrawn && release.claimed[0] == 1 && len(release.deliveredClaims) > 0 &&
		ready != nil && ready.receivedCurrent && ready.observation == proof.source
	retained := getActivityExtension[roiRaidFoundryRequest](&core.extensions) == proof
	guard := proof.validateStoryPublication(session, core)
	session.mu.Unlock()
	if !valid {
		t.Fatal("actual C20 did not commit the source release while preserving received Current")
	}
	if !retained || guard != nil {
		t.Fatal("whole-written source abdication retired the earned adjacent request", guard)
	}
}

func TestROIRaidFoundryRequestRetainsWholeWrittenSourceAbdication(t *testing.T) {
	trial, proof, source := roiRaidFoundrySourceReleaseTrial(t)
	activity, session := trial.activity, trial.sessions[1]
	roiRaidFoundryRequestIngress(t, session, roiRaidFoundryAbdication(session, source))
	roiRaidFoundryAssertCommittedRelease(t, session, proof, source)
	if activity.game.Snapshot().State["phase"] != "foundry" {
		t.Fatal("entity abdication alone earned a gameplay phase exit")
	}
	// Exercise the remaining ordinary handoff producers as well as sparse C15.
	roiRaidFoundryRequestIngress(t, session, NewSelectedAccountRequest(session.serviceToken, 0x19, authorityTestBody(source, 2, true), 0))
	extra := func(value byte) SelectedAccountRequest {
		return roiRaidFoundryAuthorityRequest(session, worldAuthority{Requested: &worldReference{
			bubbleReference: bubbleReference{Index: 192, Ordinal: 192, Hash: roiRaidNestEntranceHash}, Extra: resourcePointer(value),
		}})
	}
	roiRaidFoundryRequestIngress(t, session, extra(1))
	roiRaidFoundryRequestIngress(t, session, roiRaidFoundryAuthorityRequest(session, worldAuthority{Current: &worldReference{
		bubbleReference: bubbleReference{Index: -1, Ordinal: -1, Hash: EmptyDefinitionHash},
	}}))
	roiRaidFoundryRequestIngress(t, session, NewSelectedAccountRequest(session.serviceToken, 0x1a, authorityTestPurge(1), 0))
	roiRaidFoundryRequestIngress(t, session, extra(0))
	roiRaidFoundryRequestIngress(t, session, NewSelectedAccountRequest(session.serviceToken, 0x1a, authorityTestPurge(2), 0))
	roiRaidFoundryRequestIngress(t, session, roiRaidFoundryAuthorityRequest(session, worldAuthority{Current: &worldReference{
		bubbleReference: bubbleReference{Index: 192, Ordinal: 192, Hash: roiRaidNestEntranceHash},
	}}))
	roiRaidFoundryRequestIngress(t, session, roiCampaignNativePlayerFeedback(t, session, 24, 1, false))
	roiRaidFoundryRequestIngress(t, session, roiCampaignNativePlayerFeedback(t, session, 24, 2, true))
	if activity.game.Snapshot().State["phase"] != "foundry" {
		t.Fatal("destination readiness bypassed its incomplete load")
	}
	join := NewSelectedAccountRequest(session.serviceToken, SAJoinRequest, nil, 0)
	roiRaidFoundryRequestIngress(t, session, startupLoadRequest(join, 3, proof.target))
	if activity.game.Snapshot().State["phase"] != "foundry" {
		t.Fatal("Goal3 supplied idle completion")
	}
	idle := startupLoadRequest(join, 0, proof.target)
	roiRaidFoundryRequestIngress(t, session, idle)
	state := activity.game.Snapshot().State
	if state["phase"] != "nest" || state["sceneEpoch"] != float64(5) || state["phaseCleared"] == true {
		t.Fatal("actual entity release, destination Started and written idle load did not enter only Nest", state["phase"])
	}
	roiRaidFoundryRequestIngress(t, session, idle)
	if activity.game.Snapshot().State["phase"] != "nest" || activity.game.Snapshot().State["sceneEpoch"] != float64(5) {
		t.Fatal("duplicate load acknowledgement earned another exit")
	}
}

func TestROIRaidFoundryRequestClearedOrdinalRequiresItsSourceRelease(t *testing.T) {
	for _, mode := range []string{"no_release", "wrong_release_source", "not_entered", "not_withdrawn", "membership_not_withdrawn", "sensor_not_released", "empty_claimed_mask", "changed_index", "changed_hash", "changed_native_current", "changed_native_hash", "changed_native_occurrence", "unowned_session"} {
		t.Run(mode, func(t *testing.T) {
			trial, proof, source := roiRaidFoundrySourceReleaseTrial(t)
			session := trial.sessions[1]
			if mode != "no_release" {
				// Only real entity ingress and its successful serialized write
				// establish positive evidence. Mutations below remove one fence
				// from that evidence; none invent a successful receipt.
				if handled, err := session.handleSelectedAccountCore(t.Context(), roiRaidFoundryAbdication(session, source)); !handled || err != nil {
					t.Fatal("real source abdication", handled, err)
				}
			}
			session.mu.Lock()
			core, wire := session.selectedCore, session.restorationWire()
			release := wire.entityReleases[source]
			switch mode {
			case "no_release":
				cleared := *wire.current
				cleared.Ordinal = -1
				wire.current = &cleared
			case "wrong_release_source":
				wire.entityReleases[source+1] = release
				delete(wire.entityReleases, source)
			case "not_entered":
				release.entered = false
			case "not_withdrawn":
				release.withdrawn = false
			case "membership_not_withdrawn":
				release.membershipWithdrawn = false
			case "sensor_not_released":
				wire.sensorReleased[source] = false
			case "empty_claimed_mask":
				release.claimed = [entityMaskBytes]byte{}
			case "changed_index":
				wire.current.Index += 8
			case "changed_hash":
				wire.current.Hash ^= 1
			case "changed_native_current":
				core.PhaseScenes.current.Index += 8
			case "changed_native_hash":
				core.PhaseScenes.current.Hash ^= 1
			case "changed_native_occurrence":
				core.PhaseScenes.occurrence++
			case "unowned_session":
				session.selectedCoreOwned = false
			}
			err := proof.validateStoryPublication(session, core)
			session.mu.Unlock()
			if err == nil {
				t.Fatal("cleared ordinal borrowed unqualified release evidence", mode)
			}
			if trial.activity.game.Snapshot().State["phase"] != "foundry" {
				t.Fatal("unqualified release earned gameplay credit")
			}
		})
	}
}

func TestROIRaidFoundryRequestSourceReleaseWaitsForWholeWrite(t *testing.T) {
	for _, failed := range []bool{false, true} {
		name := "blocked_then_written"
		if failed {
			name = "failed_write"
		}
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				trial, proof, source := roiRaidFoundrySourceReleaseTrial(t)
				session := trial.sessions[1]
				blocked := &roiRaidFoundryGoalBlockedConn{Conn: session.conn, entered: make(chan struct{}), release: make(chan struct{})}
				blocked.fail.Store(failed)
				t.Cleanup(blocked.allowWrite)
				session.conn = blocked
				done := make(chan error, 1)
				go func() {
					_, err := session.handleSelectedAccountCore(trial.ctx, roiRaidFoundryAbdication(session, source))
					done <- err
				}()
				select {
				case <-blocked.entered:
				case err := <-done:
					t.Fatal("source release did not reach its real writer", err)
				case <-time.After(5 * time.Second):
					t.Fatal("source release writer was not reached")
				}
				session.mu.Lock()
				core, wire := session.selectedCore, session.restorationWire()
				release := wire.entityReleases[source]
				uncommitted := *wire.current == proof.current && !wire.sensorReleased[source] &&
					wire.sensorOwners[source].enabled && (release == nil || !release.withdrawn) && core.PhaseScenes.current == proof.current
				original := wire.current
				cleared := *original
				cleared.Ordinal = -1
				wire.current = &cleared
				premature := proof.validateStoryPublication(session, core)
				wire.current = original
				session.mu.Unlock()
				if !uncommitted || premature == nil || trial.activity.game.Snapshot().State["phase"] != "foundry" {
					t.Fatal("an unwritten C20 supplied cleared-ordinal or gameplay authority")
				}
				blocked.allowWrite()
				synctest.Wait()
				err := <-done
				if failed {
					if !errors.Is(err, io.ErrClosedPipe) {
						t.Fatal("failed entity publication", err)
					}
					session.mu.Lock()
					stillUncommitted := *wire.current == proof.current && !wire.sensorReleased[source] && wire.sensorOwners[source].enabled &&
						(wire.entityReleases[source] == nil || !wire.entityReleases[source].withdrawn)
					session.mu.Unlock()
					if !stillUncommitted {
						t.Fatal("failed whole write committed source release")
					}
					return
				}
				if err != nil {
					t.Fatal(err)
				}
				roiRaidFoundryAssertCommittedRelease(t, session, proof, source)
			})
		})
	}
}
