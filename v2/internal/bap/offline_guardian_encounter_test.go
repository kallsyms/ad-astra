//go:build offlineaudit

package bap

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"path/filepath"
	"testing"
	"testing/synctest"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// Diagnostic full-handler windows: cutoff728 precedes Current112/clientGoal3.
// Cutoff731 also restores already-published globals730 and replays pending728.
// All later inputs are actual client requests. Expected output is opened only
// after generation, preserving discrepancies in complete row order and bodies.
func TestOfflineGuardianEncounterFromPriorState(t *testing.T) {
	for _, sample := range []struct {
		input         int
		dispatch      uint32
		queuedGlobals bool
	}{{728, 0, false}, {731, 0, false}, {731, 388, false}, {728, 388, true}} {
		input := sample.input
		t.Run(fmt.Sprintf("cutoff%d-dispatch%d-queuedGlobals%v", input, sample.dispatch, sample.queuedGlobals), func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				path, err := resolveRepoRelativePath("captures/ps3/analysis/guardian-intro/reassembled-full-mission.jsonl")
				if err != nil {
					t.Fatal(err)
				}
				prior := readStartupAuditPrior(t, path, 1, input)
				frames := startupAuditConnectionFrames(t, path, 1, input)
				var generated []SelectedAccountResponse
				s, _, ctx := startupSessionWithJoin(t, guardianActivity, prior.token, prior.join, func(batch outboundBatch) {
					generated = append(generated, feedbackBatchRows(t, batch)...)
				})
				runtime, err := game.Open(ctx, "ordered-encounter", "declared-prior-owner", "guardian-intro", game.GuardianScript, nil)
				if err != nil {
					t.Fatal(err)
				}
				a := &activityInstance{kind: "guardian-intro", game: runtime}
				a.sockets[0] = s
				s.activity, s.restorationSocket, s.serviceToken = a, 1, prior.token
				core := s.selectedCore
				s.lifetime = ctx
				defer s.retireSelectedAccountCore()
				core.MissionAuthority[StorySensorKey{0x4786c0e0, 16, 3}] = prior.lifetime
				for key, state := range prior.retained {
					core.MissionAuthority[key] = state
				}
				core.Membership = towerMembership{}
				var requests []Plaintext
				var priorSensor SelectedAccountResponse
				for _, frame := range frames {
					payload, err := hex.DecodeString(frame.PayloadHex)
					if err != nil {
						t.Fatal(err)
					}
					if frame.ID == MsgSelectedAccountReq && frame.Order == input {
						request, err := ParseSelectedAccountRequest(payload)
						if err != nil {
							t.Fatal(err)
						}
						requests = append(requests, Plaintext{Payload: request.Marshal(), Context: frame.Context})
					}
					if frame.ID == MsgSelectedAccountReq && frame.Order < input {
						request, err := ParseSelectedAccountRequest(payload)
						if err != nil {
							t.Fatal(err)
						}
						if request.Kind == SAMembershipAcknowledgement && len(request.Body) == 4 {
							core.MembershipAcknowledged = binary.BigEndian.Uint32(request.Body)
						}
					}
					if frame.ID != MsgSelectedAccountResp || frame.Order >= input {
						continue
					}
					row, err := ParseSelectedAccountResponse(payload)
					if err != nil {
						t.Fatal(err)
					}
					s.towerBubble.observe(row)
					switch row.RowKind {
					case SASensorAuthUpdate:
						priorSensor = row
						stream, err := parseSensorInitializationRecords(row.Body)
						if err != nil {
							t.Fatal(err)
						}
						keys := make(map[StorySensorKey]bool, len(stream.Records))
						for _, record := range stream.Records {
							keys[record.Key] = true
							core.VisitedSensors[record.Key] = true
						}
						if bitAt(row.Body, stream.HeaderBits-1) != 0 {
							// A full preloaded scene can precede Current. Prove its local
							// authored keys from this earlier snapshot and earlier load;
							// do not misclassify it as the withdrawn previous Current.
							index := core.Globals.ReferenceIndex
							if len(core.Membership.Load) != 0 {
								load, err := ParseMembershipLoadState(core.Membership.Load)
								if err != nil {
									t.Fatal(err)
								}
								if load.GoalPhase == 2 || load.GoalPhase == 3 {
									index = load.Goal.Index
								}
							}
							scene, err := destinationPackageScene(core.Catalog, index)
							if err != nil {
								t.Fatal(err)
							}
							locals, missing := 0, 0
							for _, definition := range scene.Sensors {
								if definition.Global || !sensorResourceScopeAllows(definition, core.Role) {
									continue
								}
								key, err := definition.sensorKey()
								if err != nil {
									t.Fatal(err)
								}
								locals++
								if !keys[key] {
									missing++
								}
							}
							if locals > 0 && missing == 0 {
								core.ClientSceneInitialized = true
								core.VisitedScenes[index] = true
								t.Logf("earlier full scene frame%d requested insertion%d local keys%d", frame.Order, index, locals)
							} else {
								t.Logf("prior stream frame%d has %d/%d requested scene local keys", frame.Order, locals-missing, locals)
							}
						}
					case SAReplicateMembership:
						membership, ok := decodeTowerMembership(row.Body)
						if !ok {
							t.Fatal("prior membership decode", frame.Order)
						}
						core.mergeMembership(membership)
					case SAGlobalActivityState:
						core.Globals, err = ParseGlobalActivityState(row.Body)
					case 2:
						core.World, err = ParseWorldGlobalsState(row.Body)
					}
					if err != nil {
						t.Fatal(err)
					}
				}
				core.Load, err = ParseMembershipLoadState(core.Membership.Load)
				if err != nil {
					t.Fatal(err)
				}
				group, ok := core.localMembershipGroup()
				if !ok {
					t.Fatal("prior membership has no admitted owner")
				}
				b := &s.towerBubble
				b.active = core.ClientSceneInitialized
				b.members = append([]bubbleMember(nil), core.Membership.Members...)
				b.revision, b.localGroup = core.Membership.Revision, group
				if authority := core.Membership.Slots[group].Authority; authority != nil {
					if authority.Current != nil {
						value := authority.Current.bubbleReference
						b.current = &value
					}
					if authority.Requested != nil {
						value := authority.Requested.bubbleReference
						b.requested = &value
					}
					if authority.Flags != nil {
						b.memberVersion = *authority.Flags
					}
				}
				b.global, err = core.Globals.Marshal()
				if err != nil {
					t.Fatal(err)
				}
				b.world = core.World.Marshal()
				b.responseContext = prior.responseContext
				b.restoreSensorClock(sensorClockState{Sequence: prior.sequence, Frame: prior.sequence, At: time.Now()})
				t.Logf("prior context%d sequence%d membership%d load%+v current%+v requested%+v", prior.responseContext, prior.sequence, core.Membership.Revision, core.Load, b.current, b.requested)
				if sample.dispatch != 0 {
					if sample.dispatch < prior.sequence {
						t.Fatal("external dispatch precedes prior floor")
					}
					b.restoreSensorClock(sensorClockState{Sequence: sample.dispatch, Frame: sample.dispatch, At: time.Now()})
				}
				store, err := db.Open(ctx, filepath.Join(t.TempDir(), "encounter.sqlite"), "guardian-intro")
				if err != nil {
					t.Fatal(err)
				}
				defer store.Close()
				s.server = &Server{Store: store}
				_, character, err := store.SelectedAccount(ctx)
				if err != nil {
					t.Fatal(err)
				}
				characterKey, err := parseHexUint64(character.RuntimeKeyHex)
				if err != nil || characterKey != prior.join.Identity.CharacterKey {
					t.Fatal("fixture investment identity differs from preceding admission", character.RuntimeKeyHex, prior.join.Identity.CharacterKey, err)
				}
				first := core.MissionAuthority[core.Guardian.MovieKeys[0]].(CinematicSensorState)
				second := core.MissionAuthority[core.Guardian.MovieKeys[1]].(CinematicSensorState)
				if first.Phase != cinematicClearRevision || second.Phase != cinematicClearRevision || core.Load.Goal.Index != 112 {
					t.Fatal("earlier retired intro/load baseline missing")
				}
				// Both earlier movies are Retired and the server requests playable
				// slice112: restore the corresponding logical intro continuation.
				core.Guardian.Movie, core.Guardian.PlayableRequested = 2, true
				if prior.lifetime.Phase == ActivityLifetimePlaying {
					t.Fatal("earlier lifetime already Playing")
				}
				// This boundary includes earlier published scene authority; no fresh scene
				// payload is supplied from targets. The native manager has acknowledged17.
				t.Logf("prior initialized%v visited%v acknowledged%d", core.ClientSceneInitialized, core.VisitedScenes, core.MembershipAcknowledged)
				// Restore the earlier successful publication into the live admission's
				// idle ownership. Declared virtual time does not elapse in this audit.
				receipt := s.captureSensorWrite(selectedAccountResponseBatch([]SelectedAccountResponse{priorSensor}))
				if receipt == nil {
					t.Fatal("missing earlier sensor write")
				}
				s.finishSensorWrite(receipt, true)
				if sample.queuedGlobals {
					// Explicit additional prior-state input, not inferred from target730
					// or proved by a preceding client trigger: an earlier globals refresh
					// was prepared before Current728, but its dispatch remains pending.
					// Build its bytes from the earlier retained typed globals, then let
					// the actual owner preserve this frozen stage across the new input.
					global, err := core.Globals.Marshal()
					if err != nil {
						t.Fatal(err)
					}
					s.mu.Lock()
					core.Publication.pending.globals = []SelectedAccountResponse{
						NewSelectedAccountResponse(prior.token, SAGlobalActivityState, global),
						NewSelectedAccountResponse(prior.token, 2, core.World.Marshal()),
					}
					prepared := s.prepareSelectedAccountPublicationLocked(core)
					s.mu.Unlock()
					if prepared == nil || len(prepared.rows) != 2 {
						t.Fatal("declared earlier globals did not prepare")
					}
				}
				if input == 731 {
					// The cutoff has already published its independent earlier globals
					// at730, but has not echoed/applied C15 from728. Reconstruct only
					// that outstanding actual request under the restored prior scene.
					for _, plain := range guardianEncounterRequests(t, path, 728) {
						if err := s.handleSelectedAccount(ctx, plain); err != nil {
							t.Fatal(err)
						}
					}
					if len(generated) != 0 {
						t.Fatal("prior pending request unexpectedly published", len(generated))
					}
				}
				for _, order := range []int{728, 731, 736, 737} {
					if order < input {
						continue
					}
					var inputs []Plaintext
					if order == input {
						inputs = requests
					} else {
						inputs = guardianEncounterRequests(t, path, order)
					}
					for _, plain := range inputs {
						request, err := ParseSelectedAccountRequest(plain.Payload)
						if err != nil {
							t.Fatal(err)
						}
						t.Logf("actual input frame%d C%02x context%d", order, request.Kind, plain.Context)
						if err := s.handleSelectedAccount(ctx, plain); err != nil {
							t.Fatal("actual handler", order, err)
						}
					}
					// Explicit local coordinator scheduling input; no target revision or row
					// body enters this flush. It follows the incident/sense and final Goal0.
					if order == 731 || order == 737 || order == 728 && sample.queuedGlobals {
						if err := s.flushSelectedAccountPublication(ctx, core); err != nil {
							t.Fatal("coordinator", err)
						}
					}
				}
				var expected []SelectedAccountResponse
				for _, frame := range startupAuditConnectionFrames(t, path, 1, 739) {
					if frame.ID != MsgSelectedAccountResp || frame.Order < input {
						continue
					}
					payload, err := hex.DecodeString(frame.PayloadHex)
					if err != nil {
						t.Fatal(err)
					}
					row, err := ParseSelectedAccountResponse(payload)
					if err != nil {
						t.Fatal(err)
					}
					row.Context = frame.Context
					expected = append(expected, row)
				}
				exact := 0
				for _, group := range []struct {
					name string
					rows []SelectedAccountResponse
				}{{"generated", generated}, {"expected", expected}} {
					for i, row := range group.rows {
						t.Logf("%s row%d kind%02x context%d bytes%d prefix%x", group.name, i, row.RowKind, row.Context, len(row.Body), row.Body[:min(32, len(row.Body))])
					}
				}
				for i := 0; i < min(len(generated), len(expected)); i++ {
					matches := generated[i].Context == expected[i].Context && bytes.Equal(generated[i].Marshal(), expected[i].Marshal())
					if matches {
						exact++
					}
					if input == 731 && i < 4 && !matches {
						t.Fatalf("original encounter response%d differs from independent target", i)
					}
				}
				if input == 731 && len(generated) < 4 {
					t.Fatal("missing original encounter response window")
				}
				t.Logf("encounter window diagnostic generated%d expected%d complete ordered matches%d; supplied simulation dispatch%d (zero means immediate prior floor), declared queued globals%v", len(generated), len(expected), exact, sample.dispatch, sample.queuedGlobals)
				if sample.dispatch != 0 && (exact != len(expected) || len(generated) != len(expected)) {
					t.Fatal("conditional complete encounter window differs")
				}
				if len(generated) == 0 || len(expected) != map[int]int{728: 11, 731: 9}[input] {
					t.Fatal("missing encounter window output", len(generated), len(expected))
				}
			})
		})
	}
}

// Filter on metadata before decoding payloads: later expected responses do not
// become builder inputs while collecting actual requests in subsequent frames.
func guardianEncounterRequests(t *testing.T, path string, order int) []Plaintext {
	t.Helper()
	return guardianChronologyRequests(t, path, 1, order)
}
