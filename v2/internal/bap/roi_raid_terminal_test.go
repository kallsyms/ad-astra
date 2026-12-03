package bap

import (
	"errors"
	"fmt"
	"maps"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestROIRaidActualTerminalNeedsCurrentBoundReportAndLaterRetiredZero(t *testing.T) {
	// Retarget an independently captured ordinary terminal's victim and map.
	// This exercises the production translator; it is not an Orbis capture.
	var source []byte
	for _, candidate := range loadActorLifecycleFixture(t).Cases {
		request := actorLifecycleRequest(t, candidate.Terminal)
		incident, err := DecodeStoryIncident(request.Body)
		if err != nil {
			continue
		}
		report, err := DecodeCombatIncident(incident)
		if err == nil && authoredStrikeOrdinaryActorKillReport(incident, report) {
			source = request.Body
			break
		}
	}
	if source == nil {
		t.Fatal("independent ordinary terminal fixture is unavailable")
	}
	for _, trial := range []struct {
		name         string
		report       bool
		member       uint32
		mapBubble    int32
		liveBody     uint64
		retireBefore bool
		finalRetired uint64
		finalGen     uint64
		depleted     bool
		allow        bool
		sparse       bool
		replacedJoin bool
	}{
		{"earned", true, 0x5cfe4c22, 24, 14, false, 1, 1, true, true, false, false},
		{"earned-sparse-shield", true, 0x5cfe4c22, 24, 14, false, 1, 1, true, true, true, false},
		{"replaced-join", true, 0x5cfe4c22, 24, 14, false, 1, 1, true, false, true, true},
		{"before-shield-depletion", true, 0x5cfe4c22, 24, 14, false, 1, 1, false, false, true, false},
		{"no-terminal", false, 0x5cfe4c22, 24, 14, false, 1, 1, true, false, true, false},
		{"foreign-member", true, 0x5cfe4c23, 24, 14, false, 1, 1, true, false, false, false},
		{"foreign-map", true, 0x5cfe4c22, 21, 14, false, 1, 1, true, false, false, false},
		{"unbound-default", true, 0x5cfe4c22, 24, 15, false, 1, 1, true, false, true, false},
		{"zero-before-report", true, 0x5cfe4c22, 24, 14, true, 1, 1, true, false, true, false},
		{"live-zero", true, 0x5cfe4c22, 24, 14, false, 0, 1, true, false, true, false},
		{"different-generation", true, 0x5cfe4c22, 24, 14, false, 1, 2, true, false, false, false},
	} {
		t.Run(trial.name, func(t *testing.T) {
			activity, session := roiRaidInputFixture(t, "nest-boss")
			request := firewallAVNativeTerminal(t, source, 0x31ef8182, trial.member, 77)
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
			roiRaidAdmitPlayerFixture(activity, session)
			session.resourceJoinGeneration = 1
			key := StorySensorKey{roiRaidVosikRegistry, 2, 10}
			session.selectedCore.MissionAuthority[key] = ActorSensorState{Enabled: true, Generation: resourcePointer(uint32(1))}
			input := func(sequence uint32, body, retired, generation uint64) {
				t.Helper()
				record := StorySenseRecord{Sensor: key, Sequence: sequence, NativeFields: map[int]uint64{0: generation, 6: 0, 8: body, 9: 0, 10: retired, 11: 0}}
				if trial.sparse {
					delete(record.NativeFields, 9)
				}
				batch := aKellRisingNativeActorBatch(t, record)
				writeMSBUintBits(batch, 0, 10, 6)
				request := NewSelectedAccountRequest(session.serviceToken, SAKind06, batch, 0)
				commitActorInputForTest(t, session.selectedCore, request)
				if trial.replacedJoin && sequence == 13 {
					if err := activity.input(t.Context(), session, request); !errors.Is(err, errStoryStreamPending) {
						t.Fatal("replacement join did not retire the fixture's pending writer", err)
					}
				} else {
					roiRaidDispatchInput(t, activity, session, request)
				}
			}
			input(10, 15, 0, 1)
			// Charge/carry prerequisites remain an explicit trusted fixture;
			// only the terminal discriminator uses real encoded C12/C06 input.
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
			for lane := range 3 {
				send("player.present", map[string]any{"player": fmt.Sprint(lane), "playerLife": 1})
			}
			for batch := 1; batch <= 3; batch++ {
				send("vosik.charges", map[string]any{"batch": batch})
				for lane := range 3 {
					pickup := map[string]any{"pickup": fmt.Sprintf("charge/%d/%d", batch, lane), "pickupGeneration": 1, "kind": "charge"}
					send("pickup.created", pickup)
					pickup["player"], pickup["playerLife"] = fmt.Sprint(lane), 1
					send("pickup.taken", pickup)
					pickup["actor"], pickup["actorGeneration"] = fmt.Sprintf("%08x:2:10", roiRaidVosikRegistry), 1
					pickup["batch"], pickup["lane"], pickup["nativeImpact"] = batch, lane, true
					send("charge.impact", pickup)
				}
			}
			if trial.depleted {
				send("vosik.shield", map[string]any{"depleted": true, "actor": fmt.Sprintf("%08x:2:10", roiRaidVosikRegistry),
					"actorGeneration": 1})
			}
			input(11, trial.liveBody, 0, 1)
			if trial.retireBefore {
				input(12, 0, 1, 1)
			}
			if trial.report {
				request.ServiceToken = session.serviceToken
				roiRaidDispatchInput(t, activity, session, request)
			}
			if trial.replacedJoin {
				session.resourceJoinGeneration++
			}
			input(13, 0, trial.finalRetired, trial.finalGen)
			state := activity.game.Snapshot()
			if cleared := state.State["phaseCleared"] == true; cleared != trial.allow {
				t.Fatalf("production terminal earned=%v, want%v", cleared, trial.allow)
			}
			credits := 0
			for _, command := range state.Pending {
				if command.Type == "strike.quest.credit" && command.Objective == "roi-raid.vosik" {
					credits++
				}
			}
			wantedCredits := 0
			if trial.allow {
				wantedCredits = 1
			}
			if credits != wantedCredits {
				t.Fatal("native terminal did not emit exactly its own quest objective", credits)
			}
		})
	}
}
