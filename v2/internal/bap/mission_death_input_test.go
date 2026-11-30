package bap

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

type nativeMissionDeathCase struct {
	Mission string                         `json:"mission"`
	Current int32                          `json:"current_index"`
	Reports []combatAdmissionFixtureReport `json:"reports"`
}

func capturedMissionDeaths(t *testing.T) []nativeMissionDeathCase {
	t.Helper()
	data, err := os.ReadFile("../../../testdata/research/rpcs3/analysis/20261015-mission-death-accounting/native-player-deaths.json")
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(data)) != "cda4d76286f7918702a7f513cc7a4fd8f196e1deadb48e7d4f7f3d47eb1cb01f" {
		t.Fatal("independent native death/spawn fixture changed", err)
	}
	var fixture struct {
		Cases []nativeMissionDeathCase `json:"cases"`
	}
	if err := json.Unmarshal(data, &fixture); err != nil || len(fixture.Cases) != 2 {
		t.Fatal("missing original native death cases", err)
	}
	return fixture.Cases
}

func nativeDeathRequest(t *testing.T, source *Session, report combatAdmissionFixtureReport) SelectedAccountRequest {
	t.Helper()
	body, err := hex.DecodeString(report.Body)
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(body)) != report.Hash {
		t.Fatal("native incident body changed", report.Frame, err)
	}
	return NewSelectedAccountRequest(source.serviceToken, SAIncident, body, 0)
}

type missionDeathTrial struct {
	ctx                    context.Context
	main, primary, ambient *Session
	activity               *activityInstance
	failStatsPublication   *atomic.Bool
}

// The preserved exports omit auth/C03 headers. Construct real fresh service
// leases and use the actual generated-story handler around byte-identical C12
// bodies; this proves current behavior without claiming historical lease roles.
func newMissionDeathTrial(t *testing.T, fixture nativeMissionDeathCase) missionDeathTrial {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	t.Cleanup(cancel)
	main := newPeerPublicationSession(t, NewRegistry(), nil, t.Name())
	_, character, err := main.accountProjectionState(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := main.server.Store.DB().ExecContext(ctx, `UPDATE characters SET runtime_key_hex=? WHERE id=?`, "2000000011f35ec8", character.ID); err != nil {
		t.Fatal(err)
	}
	selection := marsBlackGardenActivity
	if fixture.Mission == "gardens-spire" {
		selection = marsGardensSpireActivity
	}
	_, _ = main.resourceActivity.selectActivity(selection)
	if err := main.selectMissionInstance(ctx, true, 1, selection); err != nil {
		t.Fatal(err)
	}
	activity := main.missionInstance()
	primary, _ := admitGeneratedMissionForTest(t, main, t.Name()+"-primary", selection)
	if err := primary.attachGeneratedMission(activity.kind); err != nil {
		t.Fatal(err)
	}
	ambient, _ := admitGeneratedMissionForTest(t, main, t.Name()+"-ambient", selection)
	for _, source := range []*Session{primary, ambient} {
		core := source.selectedCore
		core.Published, core.ClientSceneInitialized = true, true
		core.Story.Started = true
		source.restorationWire().current = &bubbleReference{Index: fixture.Current}
		source.restorationWire().active = true
	}
	player := initialPlayerSensorState(0x2000000011f35ec8)
	player.Core = PlayerCore{ContentOrdinal: fixture.Current >> 3, DefinitionHash: EmptyDefinitionHash, Unknown08: true, Unknown09: true}
	key := primary.selectedCore.primaryPlayerSensorKey()
	primary.selectedCore.Senses = map[StorySensorKey]StorySenseRecord{key: {Sensor: key, Sequence: 1, PlayerState: &player}}
	if role := activity.activityAdapter().WorldSceneRole(ambient.selectedCore, fixture.Current); role != 0 {
		t.Fatal("original public death scene unexpectedly has authored authority", role)
	}
	var writers sync.WaitGroup
	failStatsPublication := &atomic.Bool{}
	for _, source := range []*Session{main, primary, ambient} {
		source.lifetime = ctx
		source.outbound = make(chan outboundBatch, 64)
		writers.Add(1)
		go func(source *Session) {
			defer writers.Done()
			for {
				select {
				case <-ctx.Done():
					return
				case batch := <-source.outbound:
					if batch.done != nil {
						var err error
						if source == primary && failStatsPublication.CompareAndSwap(true, false) {
							err = errors.New("injected stats publication failure")
						}
						batch.done <- err
					}
				}
			}
		}(source)
	}
	t.Cleanup(func() { activity.checkpoint.cancel(); cancel(); writers.Wait() })
	return missionDeathTrial{ctx, main, primary, ambient, activity, failStatsPublication}
}

func (trial missionDeathTrial) input(t *testing.T, source *Session, report combatAdmissionFixtureReport) {
	t.Helper()
	if err := source.handleGeneratedStory(trial.ctx, nativeDeathRequest(t, source, report)); err != nil {
		t.Fatal("native generated-story dispatch", report.Frame, err)
	}
}

func (trial missionDeathTrial) stats(t *testing.T) missionStats {
	t.Helper()
	data, err := json.Marshal(trial.activity.game.Snapshot().State["stats"])
	if err != nil {
		t.Fatal(err)
	}
	var stats missionStats
	if err := json.Unmarshal(data, &stats); err != nil {
		t.Fatal(err)
	}
	return stats
}

func TestMissionDeathNativeAmbientDispatchPersistsAndDeduplicatesAcrossSockets(t *testing.T) {
	for _, fixture := range capturedMissionDeaths(t) {
		t.Run(fixture.Mission, func(t *testing.T) {
			trial := newMissionDeathTrial(t, fixture)
			spawn, death, respawn := fixture.Reports[0], fixture.Reports[1], fixture.Reports[2]
			trial.input(t, trial.ambient, spawn)
			trial.input(t, trial.ambient, death)
			if stats := trial.stats(t); stats != (missionStats{Deaths: 1}) {
				t.Fatal("actual public-manager death did not persist exactly once", stats)
			}
			for range 2 {
				trial.input(t, trial.ambient, death)
				trial.input(t, trial.primary, death)
			}
			// The same Current service can be an authored reporter in another
			// scene. That ownership must not create another personal receipt.
			trial.ambient.activity, trial.ambient.restorationSocket = trial.activity, 2
			trial.activity.sockets[1] = trial.ambient
			trial.input(t, trial.ambient, death)
			if trial.stats(t).Deaths != 1 {
				t.Fatal("service/socket duplicate acquired another durable death", trial.stats(t))
			}
			// The ordinary adapter can reconcile its newly attached scene and
			// legitimately add unrelated revisions. Count committed combat
			// events rather than treating every game revision as another death.
			rows, err := trial.main.server.Store.DB().QueryContext(trial.ctx, `SELECT event_json FROM game_events WHERE instance_id=?`, trial.activity.id)
			if err != nil {
				t.Fatal(err)
			}
			deathEvents := 0
			for rows.Next() {
				var encoded []byte
				var event game.Event
				if err := rows.Scan(&encoded); err != nil {
					t.Fatal(err)
				}
				if err := json.Unmarshal(encoded, &event); err != nil {
					t.Fatal(err)
				}
				if event.Type == "combat.death-statistics" && event.Data["kind"] == "death" {
					deathEvents++
				}
				if event.Type == "combat.report" && event.Data["kind"] == "death" && event.Data["statisticsRecorded"] != true {
					t.Fatal("attached authority event did not retain separate accounted-death semantics", event)
				}
			}
			if err := rows.Err(); err != nil {
				t.Fatal(err)
			}
			rows.Close()
			if deathEvents != 1 {
				t.Fatal("service/socket duplicate acquired another durable combat receipt", deathEvents)
			}
			trial.ambient.activity, trial.ambient.restorationSocket = nil, 0
			trial.activity.sockets[1] = nil
			trial.input(t, trial.ambient, respawn)
			trial.input(t, trial.ambient, spawn) // Delayed older spawn cannot rewind the life.
			trial.input(t, trial.ambient, death)
			if trial.stats(t).Deaths != 1 || trial.activity.game.Snapshot().State["interrupted"] == true || trial.activity.checkpoint.pending != nil {
				t.Fatal("queued earlier-life death altered stats or checkpoint authority")
			}
			persisted, err := trial.main.server.Store.LoadGameState(trial.ctx, trial.activity.id)
			if err != nil {
				t.Fatal(err)
			}
			var snapshot game.Snapshot
			if err := json.Unmarshal(persisted, &snapshot); err != nil {
				t.Fatal(err)
			}
			if snapshot.State["stats"].(map[string]any)["deaths"] != float64(1) || len(snapshot.Pending) != 0 {
				t.Fatal("death was not durably committed and projected", string(persisted))
			}
			definition, _ := trial.activity.policy.gameDefinition()
			definition.ActivityHash = trial.activity.selection.ActivityHash
			restored, err := game.OpenDefinition(trial.ctx, trial.activity.id, trial.activity.owner, definition, trial.main.server.Store)
			if err != nil {
				t.Fatal(err)
			}
			if restored.Snapshot().State["stats"].(map[string]any)["deaths"] != float64(1) {
				t.Fatal("checkpoint/runtime restore lost the earned death")
			}
			if err := trial.activity.projectMissionStatsState(trial.ctx, restored.Snapshot().State["stats"]); err != nil {
				t.Fatal(err)
			}
			board := trial.primary.selectedCore.MissionAuthority[trial.primary.selectedCore.scoreboardSensorKey()].(ActivityScoreboard)
			values := *(*board.Players)[0].Statistics
			if *values[20] != 1 || *values[22] != 1 || *values[0] != 0 || *values[18] != 0 {
				t.Fatal("owned Results vector differs from persisted death statistics")
			}
			if trial.ambient.activity != nil || trial.ambient.restorationSocket != 0 {
				t.Fatal("ambient observer acquired authored authority")
			}
		})
	}
}

func TestMissionDeathNativeAmbientAdmissionControls(t *testing.T) {
	for _, fixture := range capturedMissionDeaths(t) {
		for _, name := range []string{"no spawn witness", "wrong account", "wrong character", "wrong catalog", "wrong token", "stale generation", "missing lease", "missing primary lease", "wrong lease role", "empty admission", "unpublished", "uninitialized", "withdrawn", "closed", "other scene", "same ordinal other scene", "pending load", "pending scene", "handoff", "primary disconnected", "primary not ready", "primary not started", "primary wrong content", "retired", "kill"} {
			t.Run(fixture.Mission+"/"+name, func(t *testing.T) {
				trial := newMissionDeathTrial(t, fixture)
				source, primary := trial.ambient, trial.primary
				core := source.selectedCore
				request := nativeDeathRequest(t, source, fixture.Reports[1])
				switch name {
				case "wrong account":
					core.Join.Identity.AccountKey++
				case "wrong character":
					core.Join.Identity.CharacterKey++
				case "wrong catalog":
					core.Catalog = "moon_world"
				case "wrong token":
					request.ServiceToken[0]++
				case "stale generation":
					source.resourceJoinGeneration++
				case "missing lease":
					delete(trial.main.activityServiceLeases, source.id)
				case "missing primary lease":
					delete(trial.main.activityServiceLeases, primary.id)
				case "wrong lease role":
					lease := trial.main.activityServiceLeases[source.id]
					lease.Role = SelectedAccountTargetWorldStream
					trial.main.activityServiceLeases[source.id] = lease
				case "unpublished":
					core.Published = false
				case "empty admission":
					core.combatAdmissionIdentity = [32]byte{}
				case "uninitialized":
					core.ClientSceneInitialized = false
				case "withdrawn":
					core.PeerWithdrawn = true
				case "closed":
					source.closed.Store(true)
				case "other scene":
					source.restorationWire().current.Index += 8
				case "same ordinal other scene":
					source.restorationWire().current.Index++
				case "pending load":
					core.PendingMissionSceneLoad = &WorldLoadReference{Index: fixture.Current + 8}
				case "pending scene":
					source.restorationWire().pendingScene = []byte{1}
				case "handoff":
					source.restorationWire().handoff = true
				case "primary disconnected":
					primary.closed.Store(true)
				case "primary not ready":
					primary.selectedCore.Senses[primary.selectedCore.primaryPlayerSensorKey()].PlayerState.Core.Unknown08 = false
				case "primary not started":
					primary.selectedCore.Story.Started = false
				case "primary wrong content":
					primary.selectedCore.Senses[primary.selectedCore.primaryPlayerSensorKey()].PlayerState.Core.ContentOrdinal++
				case "retired":
					trial.activity.retired = true
				case "kill":
					request, _ = capturedVenusVandalKill(t)
					request.ServiceToken = source.serviceToken
				}
				before := trial.activity.game.Snapshot().Revision
				err := source.handleGeneratedStory(trial.ctx, request)
				if name == "no spawn witness" {
					if err != nil || trial.stats(t).Deaths != 1 {
						t.Fatal("valid native death requires no additional spawn witness", err)
					}
				} else if trial.activity.game.Snapshot().Revision != before || trial.stats(t) != (missionStats{}) {
					t.Fatal("unqualified ambient source altered mission statistics", err, trial.stats(t))
				}
			})
		}
	}
}

func TestMissionDeathNativeRespawnOrderingAndPublicationRetry(t *testing.T) {
	for _, fixture := range capturedMissionDeaths(t) {
		for _, name := range []string{"respawn before first death", "primary before ambient", "publication retry", "primary publication retry"} {
			t.Run(fixture.Mission+"/"+name, func(t *testing.T) {
				trial := newMissionDeathTrial(t, fixture)
				death := fixture.Reports[1]
				switch name {
				case "respawn before first death":
					// Different services can reorder historical accounting. A new
					// life is not permission to discard its unseen predecessor.
					trial.input(t, trial.ambient, fixture.Reports[2])
				case "primary before ambient":
					trial.input(t, trial.primary, death)
				case "publication retry", "primary publication retry":
					trial.failStatsPublication.Store(true)
					reporter := trial.ambient
					if name == "primary publication retry" {
						reporter = trial.primary
					}
					if err := reporter.handleGeneratedStory(trial.ctx, nativeDeathRequest(t, reporter, death)); err == nil {
						t.Fatal("injected publication failure was not reached")
					}
					if trial.stats(t).Deaths != 1 || len(trial.activity.game.Snapshot().Pending) == 0 {
						t.Fatal("failed publication did not retain committed death and pending projection")
					}
				}
				trial.input(t, trial.ambient, death)
				trial.input(t, trial.primary, death)
				if trial.stats(t) != (missionStats{Deaths: 1}) || len(trial.activity.game.Snapshot().Pending) != 0 {
					t.Fatal("reordered/retried native report lost or repeated historical accounting", trial.stats(t))
				}
			})
		}
	}
}

func TestMissionDeathNativeAmbientReconnectRetainsReceipt(t *testing.T) {
	for _, fixture := range capturedMissionDeaths(t) {
		t.Run(fixture.Mission, func(t *testing.T) {
			trial := newMissionDeathTrial(t, fixture)
			death := fixture.Reports[1]
			trial.input(t, trial.ambient, death)
			previous := trial.ambient
			previous.closed.Store(true)
			join := *previous.resourceJoin
			body, err := join.Marshal()
			if err != nil {
				t.Fatal(err)
			}
			request := NewSelectedAccountRequest(previous.serviceToken, SAJoinRequest, body, 0)
			replacement := &Session{id: t.Name() + "-replacement", role: "activity", server: trial.main.server,
				authenticatedAccountID: trial.main.authenticatedAccountID, lifetime: trial.ctx}
			trial.main.server.Registry.register(replacement)
			if err := replacement.observeResourceJoin(trial.ctx, request.Marshal()); err != nil {
				t.Fatal(err)
			}
			if _, err := replacement.admitSelectedAccountCore(trial.ctx, request, trial.activity.selection); err != nil {
				t.Fatal(err)
			}
			replacement.selectedCore.Published, replacement.selectedCore.ClientSceneInitialized = true, true
			replacement.restorationWire().current = &bubbleReference{Index: fixture.Current}
			replacement.restorationWire().active = true
			trial.input(t, replacement, death)
			if trial.stats(t).Deaths != 1 || replacement.activity != nil || replacement.restorationSocket != 0 {
				t.Fatal("same-admission reconnect repeated death or acquired authored authority")
			}
			if err := previous.handleGeneratedStory(trial.ctx, nativeDeathRequest(t, previous, death)); err == nil {
				t.Fatal("retired transport retained gameplay admission")
			}
			if trial.stats(t).Deaths != 1 {
				t.Fatal("old transport changed durable death count")
			}
		})
	}
}
