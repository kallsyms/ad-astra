package bap

import (
	"fmt"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func roiRaidAdmitPlayerFixture(activity *activityInstance, session *Session) {
	activity.owner = "account/character"
	core := session.selectedCore
	core.Join.Identity.AccountKey = 1
	core.combatAdmissionIdentity = missionCombatAdmissionIdentity(core.Join)
}

func roiRaidObservedPlayer(t *testing.T, activity *activityInstance, session *Session) map[string]any {
	t.Helper()
	players := activity.game.Snapshot().State["players"].(map[string]any)
	id := fmt.Sprintf("id:%016x", session.selectedCore.Join.Identity.CharacterKey)
	value, _ := players[id].(map[string]any)
	return value
}

func TestROIRaidNativePlayerAdmissionAndDeathFenceActualDispatch(t *testing.T) {
	for _, trial := range []struct {
		name   string
		mutate func(*activityInstance, *Session)
		allow  bool
	}{
		{"ready-current-admission", func(*activityInstance, *Session) {}, true},
		{"missing-account", func(_ *activityInstance, s *Session) { s.selectedCore.Join.Identity.AccountKey = 0 }, false},
		{"missing-C03-identity", func(_ *activityInstance, s *Session) { s.selectedCore.combatAdmissionIdentity = [32]byte{} }, false},
		{"unpublished", func(_ *activityInstance, s *Session) { s.selectedCore.Published = false }, false},
		{"cold-F12", func(_ *activityInstance, s *Session) {
			s.selectedCore.Senses[s.selectedCore.primaryPlayerSensorKey()].PlayerState.Core.Unknown09 = false
		}, false},
		{"qualified-death", func(a *activityInstance, _ *Session) { a.observeCheckpointLife(); a.checkpointLife.dead = true }, false},
		{"native-dead", func(_ *activityInstance, s *Session) {
			s.selectedCore.Senses[s.selectedCore.primaryPlayerSensorKey()].PlayerState.Core.Unknown0A = true
		}, false},
	} {
		t.Run(trial.name, func(t *testing.T) {
			activity, session := roiRaidInputFixture(t, "foundry")
			roiRaidAdmitPlayerFixture(activity, session)
			trial.mutate(activity, session)
			roiRaidDispatchInput(t, activity, session, NewSelectedAccountRequest(session.serviceToken, SAKind06, nil, 0))
			value := roiRaidObservedPlayer(t, activity, session)
			if (value != nil) != trial.allow {
				t.Fatalf("native observed player=%v, want admitted=%v", value, trial.allow)
			}
			if trial.allow {
				id, life, valid := activity.roiRaidCurrentPlayer(session, activity.game.Snapshot().State)
				if !valid || id != "0000000012345678" || life != 1 {
					t.Fatal("translator cannot obtain current admitted player", id, life, valid)
				}
			}
		})
	}
}

func TestROIRaidNativePlayerRetryAndReplacementAllocateDistinctDurableLives(t *testing.T) {
	activity, session := roiRaidInputFixture(t, "foundry")
	roiRaidAdmitPlayerFixture(activity, session)
	observe := func() {
		t.Helper()
		roiRaidDispatchInput(t, activity, session, NewSelectedAccountRequest(session.serviceToken, SAKind06, nil, 0))
	}
	observe()
	observe()
	if roiRaidObservedPlayer(t, activity, session)["life"] != float64(1) {
		t.Fatal("duplicate native report allocated another life")
	}
	if err := activity.game.Dispatch(t.Context(), game.Event{ID: "qualified-current-death", Type: "combat.report",
		Data: map[string]any{"kind": "death", "participant": activity.owner}}); err != nil {
		t.Fatal(err)
	}
	activity.checkpointLife.dead = true
	key := session.selectedCore.primaryPlayerSensorKey()
	record := session.selectedCore.Senses[key]
	record.Sequence++
	session.selectedCore.Senses[key] = record
	observe()
	if value := roiRaidObservedPlayer(t, activity, session); value["alive"] != false || value["life"] != float64(1) {
		t.Fatal("F12 alone resurrected the qualified dead life", value)
	}
	// The common lifecycle clears this only after its authenticated C12 and
	// fresh F12 pair. The raid translator consumes that decision, not raw0A.
	activity.checkpointLife.dead = false
	observe()
	if value := roiRaidObservedPlayer(t, activity, session); value["alive"] != true || value["life"] != float64(2) {
		t.Fatal("qualified fresh lifetime was not distinct", value)
	}
	session.selectedCore.Join.CorrelationID++
	session.selectedCore.combatAdmissionIdentity = missionCombatAdmissionIdentity(session.selectedCore.Join)
	if _, _, current := activity.roiRaidCurrentPlayer(session, activity.game.Snapshot().State); current {
		t.Fatal("replacement admission borrowed the retired life before observation")
	}
	observe()
	if roiRaidObservedPlayer(t, activity, session)["life"] != float64(3) {
		t.Fatal("new C03 admission reused its predecessor's life")
	}
}

func TestROIRaidNativeRosterDepartureIsDistinctFromLoadingOrPartyWipe(t *testing.T) {
	activity, session := roiRaidInputFixture(t, "foundry")
	roiRaidAdmitPlayerFixture(activity, session)
	request := NewSelectedAccountRequest(session.serviceToken, SAKind06, nil, 0)
	roiRaidDispatchInput(t, activity, session, request)
	group := &missionGroup{participants: []*activityInstance{activity},
		admitted: map[*activityInstance]bool{activity: true}}
	activity.group = group
	// Retained admission during loading is still a participant. A missing
	// current player observation must not be promoted to a departure.
	session.towerBubble.pendingScene = []byte{0}
	if err := activity.roiRaidDepartedPlayers(t.Context(), activity.game.Snapshot().State); err != nil {
		t.Fatal(err)
	}
	if roiRaidObservedPlayer(t, activity, session)["connected"] != true {
		t.Fatal("loading removed an admitted player")
	}
	session.towerBubble.pendingScene = nil
	group.admitted[activity] = false
	roiRaidDispatchInput(t, activity, session, request)
	value := roiRaidObservedPlayer(t, activity, session)
	if value["alive"] != false || value["connected"] != false || activity.game.Snapshot().State["interrupted"] == true {
		t.Fatal("native roster departure retained player actions or created a wipe", value)
	}
}
