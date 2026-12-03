package bap

import (
	"fmt"
	"maps"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func roiRaidOrdinaryKillFixture(t *testing.T) []byte {
	t.Helper()
	for _, candidate := range loadActorLifecycleFixture(t).Cases {
		request := actorLifecycleRequest(t, candidate.Terminal)
		incident, err := DecodeStoryIncident(request.Body)
		if err != nil {
			continue
		}
		report, err := DecodeCombatIncident(incident)
		if err == nil && authoredStrikeOrdinaryActorKillReport(incident, report) {
			return request.Body
		}
	}
	t.Fatal("independent ordinary terminal fixture is unavailable")
	return nil
}

func TestROIRaidAksisNativeFinalStandRequiresCurrentLifeTerminalAndLaterRetirement(t *testing.T) {
	// Only the final damage/terminal discriminator crosses the encoded native
	// adapter here. Carry, empowerment and prior stun are explicit trusted
	// policy fixtures, not claims that those Orbis producers are recovered.
	source := roiRaidOrdinaryKillFixture(t)
	for _, trial := range []struct {
		name         string
		report       bool
		member       uint32
		mapBubble    int32
		finalBody    uint64
		finalGen     uint64
		retireBefore bool
		expire       bool
		allow        bool
	}{
		{"earned", true, 0x5cfe4c22, 9, 1, 1, false, false, true},
		{"no-report", false, 0x5cfe4c22, 9, 1, 1, false, false, false},
		{"wrong-member", true, 0x5cfe4c23, 9, 1, 1, false, false, false},
		{"wrong-map", true, 0x5cfe4c22, 24, 1, 1, false, false, false},
		{"damage-without-final-stand", true, 0x5cfe4c22, 9, 14, 1, false, false, false},
		{"skipped-last-positive-code", true, 0x5cfe4c22, 9, 2, 1, false, false, false},
		{"different-life", true, 0x5cfe4c22, 9, 1, 2, false, false, false},
		{"retired-before-report", true, 0x5cfe4c22, 9, 1, 1, true, false, false},
		{"expired-final-stand", true, 0x5cfe4c22, 9, 1, 1, false, true, false},
	} {
		t.Run(trial.name, func(t *testing.T) {
			activity, session := roiRaidInputFixture(t, "guard-boss")
			request := firewallAVNativeTerminal(t, source, 0xfd294e14, trial.member, 77)
			request = risingTideEncodeTerminalContext(t, request.Body, trial.mapBubble, 77)
			incident, err := DecodeStoryIncident(request.Body)
			if err != nil {
				t.Fatal(err)
			}
			report, err := DecodeCombatIncident(incident)
			if err != nil {
				t.Fatal(err)
			}
			session.selectedCore.Join.Identity.CharacterKey = report.Context.Header.Subject.Key
			key := StorySensorKey{roiRaidAksisRegistry, 2, 93}
			session.selectedCore.MissionAuthority[key] = ActorSensorState{Enabled: true, Generation: resourcePointer(uint32(1))}
			input := func(sequence uint32, body, retired, generation uint64) {
				t.Helper()
				record := StorySenseRecord{Sensor: key, Sequence: sequence,
					NativeFields: map[int]uint64{0: generation, 6: 0, 8: body, 9: 0, 10: retired, 11: 0}}
				batch := aKellRisingNativeActorBatch(t, record)
				writeMSBUintBits(batch, 0, 10, 6)
				update := NewSelectedAccountRequest(session.serviceToken, SAKind06, batch, 0)
				commitActorInputForTest(t, session.selectedCore, update)
				roiRaidDispatchInput(t, activity, session, update)
			}
			input(10, 14, 0, 1)
			sequence := 100
			send := func(kind string, data map[string]any) {
				t.Helper()
				sequence++
				data = maps.Clone(data)
				data["epoch"], data["source"], data["generation"] = 1, kind, 1
				data["sequence"], data["atUnixMilli"] = sequence, time.Now().UnixMilli()
				if err := activity.game.Dispatch(t.Context(), game.Event{ID: fmt.Sprint(sequence), Type: "roi." + kind, Data: data}); err != nil {
					t.Fatal(err)
				}
			}
			for player := range 4 {
				send("player.observed", map[string]any{"player": fmt.Sprint(player), "participant": fmt.Sprint(player),
					"admission": fmt.Sprintf("%064x", player+1)})
			}
			for lane := range 3 {
				captain, servitor := fmt.Sprintf("captain/%d", lane), fmt.Sprintf("servitor/%d", lane)
				cannon, charge := fmt.Sprintf("cannon/%d", lane), fmt.Sprintf("charge/%d", lane)
				send("actor.spawned", map[string]any{"actor": captain, "actorGeneration": 1, "kind": "cannon-captain", "element": "arc"})
				send("actor.terminal", map[string]any{"actor": captain, "actorGeneration": 1, "nativeTerminal": true})
				send("pickup.created", map[string]any{"actor": captain, "actorGeneration": 1, "pickup": cannon, "pickupGeneration": 1, "kind": "cannon", "element": "arc"})
				send("pickup.taken", map[string]any{"player": "0", "playerLife": 1, "pickup": cannon, "pickupGeneration": 1})
				send("actor.spawned", map[string]any{"actor": servitor, "actorGeneration": 1, "kind": "servitor", "element": "arc"})
				send("actor.terminal", map[string]any{"actor": servitor, "actorGeneration": 1, "nativeTerminal": true,
					"player": "0", "playerLife": 1, "pickup": cannon, "pickupGeneration": 1, "weaponPickup": cannon, "weaponElement": "arc"})
				send("pickup.released", map[string]any{"player": "0", "playerLife": 1, "pickup": cannon, "pickupGeneration": 1})
				send("pickup.created", map[string]any{"actor": servitor, "actorGeneration": 1, "pickup": charge, "pickupGeneration": 1, "kind": "charge"})
				send("pickup.taken", map[string]any{"player": "1", "playerLife": 1, "pickup": charge, "pickupGeneration": 1})
				send("charge.impact", map[string]any{"actor": "3b251237:2:93", "actorGeneration": 1,
					"player": "1", "playerLife": 1, "pickup": charge, "pickupGeneration": 1, "nativeImpact": true})
			}
			// The preceding native effect/party delivery is trusted scaffolding
			// for this test's final C12/F2 terminal boundary, not a new grant.
			aksis := activity.game.Snapshot().State["aksis"].(map[string]any)
			assignment := aksis["empowermentAssignments"].(map[string]any)["1"].(map[string]any)
			send("aksis.empowered", map[string]any{"revision": 1, "players": assignment["players"], "nativePublished": true})
			send("aksis.teleport", map[string]any{"position": 2, "deadline": time.Now().Add(time.Minute).UnixMilli()})
			send("aksis.stun", map[string]any{"player": "1", "playerLife": 1, "position": 2, "nativeInteraction": true})
			if activity.game.Snapshot().State["aksis"].(map[string]any)["stage"] != "damage" {
				t.Fatal("trusted prerequisite fixture did not reach damage")
			}
			input(11, trial.finalBody, 0, 1)
			if trial.expire {
				sequence++
				deadline := activity.game.Snapshot().State["aksis"].(map[string]any)["finalDeadline"].(float64)
				if err := activity.game.Dispatch(t.Context(), game.Event{ID: "final-expired", Type: "roi.elapsed", Data: map[string]any{
					"epoch": 1, "source": "clock", "generation": 1, "sequence": sequence, "atUnixMilli": int64(deadline) + 1,
				}}); err != nil {
					t.Fatal(err)
				}
			}
			if trial.retireBefore {
				input(12, 0, 1, 1)
			}
			if trial.report {
				request.ServiceToken = session.serviceToken
				roiRaidDispatchInput(t, activity, session, request)
			}
			input(13, 0, 1, trial.finalGen)
			input(14, 0, 1, trial.finalGen)
			snapshot := activity.game.Snapshot()
			if completed := snapshot.State["completed"] == true; completed != trial.allow {
				t.Fatalf("native final completion=%v, want %v", completed, trial.allow)
			}
			if trial.finalBody > 1 && (snapshot.State["failure"] != "aksis-unqualified-retirement" || snapshot.State["checkpointRequired"] != true) {
				t.Fatal("a corroborated retirement without a final stand stranded the attempt")
			}
			for _, command := range snapshot.Pending {
				if command.Type == "activity.results" {
					t.Fatal("native completion published Results before its countdown")
				}
			}
			if err := activity.game.Dispatch(t.Context(), game.Event{ID: "results-countdown", Type: "mission.countdown.elapsed"}); err != nil {
				t.Fatal(err)
			}
			snapshot = activity.game.Snapshot()
			wanted := 0
			if trial.allow {
				wanted = 1
			}
			for _, effect := range []struct{ kind, name string }{
				{"strike.quest.credit", "roi-raid.aksis"}, {"activity.complete", "wrath-of-the-machine"}, {"activity.results", "wrath-of-the-machine"},
			} {
				count := 0
				for _, command := range snapshot.Pending {
					if command.Type == effect.kind && command.Objective == effect.name {
						count++
					}
				}
				if count != wanted {
					t.Fatal("native final terminal did not retain exactly its own award/Results", effect, count, wanted)
				}
			}
		})
	}
}
