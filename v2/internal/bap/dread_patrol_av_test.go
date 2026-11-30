package bap

import (
	"fmt"
	"testing"
	"testing/synctest"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/game"
)

var dreadAVScoutKey = StorySensorKey{dreadPatrolMission, 28, 47}

func newDreadAVScoutTrial(t *testing.T) *retailPresentationTrial {
	t.Helper()
	earned := newEarnedCheckpointTrial(t, dreadPatrolDefinition(), dreadPatrolSpec())
	earned.send("strike.scene.ready", map[string]any{"id": "hull"})
	earned.send("strike.object", map[string]any{"name": "beacon0", "generation": 3, "authorityGeneration": 3,
		"hasLiveEntity": true, "authorityInteractionRevision": 1, "authorityInteractionActive": false,
		"interactionRevision": 1, "interactionActive": true})
	if earned.runtime.Snapshot().State["phase"] != "scout" {
		t.Fatal("registered beacon interaction did not earn scouting")
	}
	trial := newRetailPresentationTrial(t, retailPresentationOptions{Kind: "dread-patrol", Selection: dreadPatrolSelection,
		Scenes: map[int]int32{1: 8}, CutoffState: earned.runtime.Snapshot().State,
		CutoffEvidence: []string{"Registered beacon0 earned scouting; selected writer starts with constructor monitor0, no positive occupancy seeded."}})
	session := trial.sessions[1]
	clock := session.restorationWire().sensorClock()
	admitStrikePresentationSceneForTest(t, session)
	session.restorationWire().restoreSensorClock(clock)
	return trial
}

// Encode the independently understood native F28 sense layout, including its
// packet load epoch. These are constructed inputs, not an original Dread trace.
func dreadAVMonitorRequest(t *testing.T, session *Session, epoch byte, observations ...PlayerMonitorSense) SelectedAccountRequest {
	return dreadAVNativeMonitorRequest(t, session, dreadAVScoutKey, epoch, observations...)
}

func dreadAVNativeMonitorRequest(t *testing.T, session *Session, key StorySensorKey, epoch byte, observations ...PlayerMonitorSense) SelectedAccountRequest {
	t.Helper()
	schemas, err := loadSensedSchemas()
	if err != nil {
		t.Fatal(err)
	}
	var writer SchemaBitWriter
	writer.WriteUint(uint64(epoch)<<1, 10)
	sequence := max(uint32(100), session.selectedCore.Senses[key].Sequence+1)
	for index, sense := range observations {
		writer.WriteBit(true)
		writer.WriteUint(uint64(key.Key), 32)
		writer.WriteUint(29, 7)
		writer.WriteUint(uint64(key.Index+32768), 16)
		writer.WriteBit(true)
		anyMatched, allMatched := uint64(0), uint64(0)
		if sense.AnyMatched {
			anyMatched = 1
		}
		if sense.AllMatched {
			allMatched = 1
		}
		record := bapwire.SchemaRecord{Schema: bapwire.SchemaID(schemas[28]), Fields: bapwire.SchemaFields{
			0: {Scalar: anyMatched}, 1: {Scalar: allMatched}, 2: {Scalar: uint64(uint32(sense.MatchedCount) ^ 0x80000000)},
			3: {Scalar: uint64(uint32(sense.Unknown08) ^ 0x80000000)},
		}}
		if err := record.WriteTo(&writer); err != nil {
			t.Fatal(err)
		}
		writer.WriteUint(uint64(sequence+uint32(index)), 32)
	}
	writer.WriteBit(false)
	return NewSelectedAccountRequest(session.serviceToken, SAKind06, writer.Bytes(), 0)
}

func dreadAVProject(t *testing.T, trial *retailPresentationTrial, id, objective string) error {
	t.Helper()
	a := trial.activity
	return a.policy.Adapter.Project(trial.ctx, a, game.Command{ID: id, Type: "encounter.activate", Objective: objective}, a.game.Snapshot().State)
}

func dreadAVInput(t *testing.T, trial *retailPresentationTrial, request SelectedAccountRequest, feedback bool) {
	t.Helper()
	session := trial.sessions[1]
	if feedback {
		if _, err := session.destinationCoreSensorFeedback(request); err != nil {
			t.Fatal("actual F28 feedback", err)
		}
	}
	a := trial.activity
	a.mu.Lock()
	defer a.mu.Unlock()
	if err := a.input(trial.ctx, session, request); err != nil {
		t.Fatal("actual ordinary mission input", err)
	}
}

func TestDreadPatrolAVScoutUsesCommittedMonitorDuringUnrelatedFailedWrite(t *testing.T) {
	for _, unrelated := range []bool{false, true} {
		t.Run(fmt.Sprint(unrelated), func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				trial := newDreadAVScoutTrial(t)
				a, session := trial.activity, trial.sessions[1]
				id, objective := "dread-av/withheld-monitor", "current"
				if unrelated {
					if err := dreadAVProject(t, trial, id, objective); err != nil {
						t.Fatal(err)
					}
					id, objective = "dread-av/withheld-voice", "presentation/beacon-0"
				}
				trial.connections[1].fail.Store(true)
				if err := dreadAVProject(t, trial, id, objective); err == nil || len(a.storyPending) == 0 {
					t.Fatal("real writer failure did not leave an immutable pending plan", err)
				}
				trial.connections[1].fail.Store(false)
				revision := int32(a.game.Snapshot().State["scoutRevision"].(float64))
				request := dreadAVMonitorRequest(t, session, session.restorationWire().sensorEpoch,
					PlayerMonitorSense{AnyMatched: true, AllMatched: true, MatchedCount: 1, Unknown08: revision})
				if _, err := session.destinationCoreSensorFeedback(request); err != nil {
					t.Fatal(err)
				}
				update, err := DecodeStorySense(request.Body)
				if err != nil {
					t.Fatal(err)
				}
				if event := a.dreadPatrolMonitorEvent(session, update); (event != nil) != unrelated {
					t.Fatal("prepared monitor or unrelated pending VO changed admission", unrelated, event)
				}
				if err := dreadAVProject(t, trial, id, objective); err != nil {
					t.Fatal("retry exact failed write", err)
				}
				dreadAVInput(t, trial, dreadAVMonitorRequest(t, session, session.restorationWire().sensorEpoch,
					PlayerMonitorSense{AnyMatched: true, AllMatched: true, MatchedCount: 1, Unknown08: revision}), true)
				if a.game.Snapshot().State["scoutDeadline"].(float64) <= 0 {
					t.Fatal("published current positive monitor did not start continuous scouting")
				}
				dreadAVInput(t, trial, dreadAVMonitorRequest(t, session, session.restorationWire().sensorEpoch,
					PlayerMonitorSense{AllMatched: true, Unknown08: revision}), true)
				if a.game.Snapshot().State["scoutDeadline"] != float64(0) || a.game.Snapshot().State["scoutComplete"] == true {
					t.Fatal("exit did not cancel continuous scouting without earning completion")
				}
			})
		})
	}
}

func TestDreadPatrolAVScoutRejectsStaleUnacceptedAndTransientOccupancy(t *testing.T) {
	for _, negative := range []string{"old-load", "unaccepted", "old-challenge", "transient", "foreign-selection", "not-started", "stale-player"} {
		t.Run(negative, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				trial := newDreadAVScoutTrial(t)
				if err := dreadAVProject(t, trial, "dread-av/scout", "current"); err != nil {
					t.Fatal(err)
				}
				a, session := trial.activity, trial.sessions[1]
				core := session.selectedCore
				epoch := session.restorationWire().sensorEpoch
				revision := int32(a.game.Snapshot().State["scoutRevision"].(float64))
				feedback := true
				sense := PlayerMonitorSense{AnyMatched: true, AllMatched: true, MatchedCount: 1, Unknown08: revision}
				switch negative {
				case "old-load":
					epoch--
				case "unaccepted":
					feedback = false
				case "old-challenge":
					sense.Unknown08--
				case "foreign-selection":
					core.Selection = shadowCallSelection
				case "not-started":
					core.Story.Started = false
				case "stale-player":
					core.respawnRestrictionReady = nil
					core.respawnRestrictionFloor = core.Senses[core.primaryPlayerSensorKey()].Sequence
				}
				observations := []PlayerMonitorSense{sense}
				if negative == "transient" {
					observations = append(observations, PlayerMonitorSense{AllMatched: true, Unknown08: revision})
				}
				dreadAVInput(t, trial, dreadAVMonitorRequest(t, session, epoch, observations...), feedback)
				if a.game.Snapshot().State["scoutDeadline"] != float64(0) || a.game.Snapshot().State["scoutComplete"] == true {
					t.Fatal("ineligible source observation earned scouting", negative)
				}
			})
		})
	}
}
