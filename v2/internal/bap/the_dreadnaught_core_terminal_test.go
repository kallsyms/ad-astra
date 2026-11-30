package bap

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func recordedDreadnaughtCoreRequests(t *testing.T) map[string]SelectedAccountRequest {
	t.Helper()
	blob, err := os.ReadFile("testdata/the-dreadnaught-passage-terminal.json")
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(blob)) != "7f628f052c34620a549367c510ec07a66fe337edf9eea584f9cab7f4bb298030" {
		t.Fatal("actual passage fixture changed", err)
	}
	var fixture struct {
		Rows []struct {
			Role string              `json:"role"`
			Kind SelectedAccountKind `json:"kind"`
			Body string              `json:"inner_hex"`
			SHA  string              `json:"inner_sha256"`
		} `json:"rows"`
	}
	if err := json.Unmarshal(blob, &fixture); err != nil || len(fixture.Rows) != 5 {
		t.Fatal("incomplete genuine terminal/removal fixture", err)
	}
	requests := map[string]SelectedAccountRequest{}
	for _, row := range fixture.Rows {
		body, err := hex.DecodeString(row.Body)
		if err != nil || fmt.Sprintf("%x", sha256.Sum256(body)) != row.SHA {
			t.Fatal("safe inner body differs", row.Role, err)
		}
		requests[row.Role] = SelectedAccountRequest{Kind: row.Kind, Body: body}
	}
	return requests
}

func TestTheDreadnaughtRecordedBareTerminalPreservesDecodedIdentityDomain(t *testing.T) {
	requests := recordedDreadnaughtCoreRequests(t)
	in, err := DecodeStoryIncident(requests["terminal"].Body)
	if err != nil {
		t.Fatal(err)
	}
	report, err := DecodeCombatIncident(in)
	if err != nil || !theDreadnaughtBareObjectTerminal(in, report) || authoredStrikeObjectDestructionReport(in, report) ||
		report.Victim.Identity.Unknown08 != 0 || report.Victim.Identity.Unknown09 != 0 || report.Victim.Identity.Unknown0A != -1 {
		t.Fatal("raw biased codes were confused with decoded terminal identity", report, err)
	}
	for _, negative := range []struct {
		name   string
		change func(*StoryIncident, *CombatIncident)
	}{
		{"unrelated object terminal", func(_ *StoryIncident, r *CombatIncident) { r.Victim.Identity.Unknown0A = 6 }},
		{"raw code used as enum", func(_ *StoryIncident, r *CombatIncident) { r.Victim.Identity.Unknown0A = 2 }},
		{"named victim", func(_ *StoryIncident, r *CombatIncident) { r.Victim.Unknown10 = resourcePointer(uint32(1)) }},
		{"foreign attacker", func(_ *StoryIncident, r *CombatIncident) { r.Attacker.CharacterKey = resourcePointer(uint64(1)) }},
		{"other map", func(_ *StoryIncident, r *CombatIncident) { r.Context.Unknown3C = 16 }},
		{"zero serial", func(_ *StoryIncident, r *CombatIncident) { r.Context.Header.Serial = 0 }},
		{"extra tag", func(i *StoryIncident, _ *CombatIncident) { i.Events = append(i.Events, 950) }},
		{"ambiguous tail", func(_ *StoryIncident, r *CombatIncident) {
			r.CompatibleTails = append(r.CompatibleTails, r.CompatibleTails[0])
		}},
	} {
		t.Run(negative.name, func(t *testing.T) {
			i, r := in, report
			negative.change(&i, &r)
			if theDreadnaughtBareObjectTerminal(i, r) {
				t.Fatal("unqualified terminal admitted")
			}
		})
	}
	player, err := DecodeStorySense(requests["player"].Body)
	if err != nil || len(player.Records) != 1 || player.Records[0].Sensor.Variant != 12 {
		t.Fatal("intervening actual batch is not player-only", player, err)
	}
	removed, err := DecodeStorySense(requests["removal"].Body)
	if err != nil || removed.Records[0].Sensor != (StorySensorKey{theDreadnaughtMission, 4, 11}) ||
		removed.Records[0].Enabled || len(removed.Records[0].Values) != 0 || removed.Records[0].Sequence != 2 {
		t.Fatal("actual removal became a bound-dead getter", removed, err)
	}
}

func TestTheDreadnaughtNormalInputCorrelatesActualTerminalThenRemoval(t *testing.T) {
	for _, scenario := range []string{"actual ordered inputs", "neutral player packetization", "removal before terminal", "publication pending", "Ready only", "old generation", "replacement join", "foreign scene", "ambiguous scanned cores",
		"foreign runtime owner", "foreign runtime instance", "retired activity", "foreign retained join", "foreign retained account", "foreign selected player", "foreign player authority", "missing player authority", "unbound runtime activity",
		"reject then ready replay", "reject then enabled replay", "ordinary delivery failure replay"} {
		t.Run(scenario, func(t *testing.T) {
			requests := recordedDreadnaughtCoreRequests(t)
			definition := theDreadnaughtDefinition()
			adapter := *definition.Adapter
			definition.Adapter = &adapter
			spec := theDreadnaughtSpec()
			ordinaryDefinition := spec.Definition
			spec.Definition = func() game.Definition {
				bound := ordinaryDefinition()
				bound.ActivityHash = theDreadnaughtSelection.ActivityHash
				return bound
			}
			trial := newEarnedCheckpointTrial(t, definition, spec)
			trial.send("strike.scene.ready", map[string]any{"id": "landing"})
			trial.send("strike.scene.ready", map[string]any{"id": "cores"})
			trial.send("strike.observation.restarted", nil)
			trial.send("strike.scene.ready", map[string]any{"id": "cores"})
			if err := trial.runtime.Drain(t.Context(), func(game.Command) error { return nil }); err != nil {
				t.Fatal(err)
			}
			main := newPeerPublicationSession(t, NewRegistry(), nil, t.Name())
			ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
			main.lifetime, main.outbound = ctx, make(chan outboundBatch, 8)
			main.conn, main.cryptoReady, main.crypto = &storyPartialWriteConn{}, true, newSessionCryptoFromPlaintext(sessionPlaintext())
			done := make(chan struct{})
			go func() {
				defer close(done)
				for {
					select {
					case <-ctx.Done():
						return
					case batch := <-main.outbound:
						err := main.writeMessages(batch.messages)
						if batch.done != nil {
							batch.done <- err
						}
					}
				}
			}()
			t.Cleanup(func() { cancel(); <-done })
			if _, err := main.resourceActivity.selectActivity(theDreadnaughtSelection); err != nil {
				t.Fatal(err)
			}
			activity := &activityInstance{id: trial.runtime.Snapshot().ID, owner: trial.runtime.Snapshot().Owner,
				kind: definition.Kind, selection: theDreadnaughtSelection, policy: &definition, game: trial.runtime}
			main.activity = activity
			session, join := admitGeneratedMissionForTest(t, main, "core-primary", theDreadnaughtSelection)
			session.lifetime, session.outbound = ctx, make(chan outboundBatch, 8)
			activity.sockets[0], session.activity = session, activity
			advanceLaterMovieRequest(t, session, NewSelectedAccountRequest(join.ServiceToken, SASendClientHeartbeat, []byte{0}, 0))
			core := session.selectedCore
			// Finish the actual leased load publications. A seeded current
			// reference cannot make the constructor's phase2 load settled.
			initialGoal := core.Load.Goal
			advanceLaterMovieRequest(t, session, startupLoadRequest(join, 3, initialGoal))
			advanceLaterMovieRequest(t, session, startupLoadRequest(join, 0, initialGoal))
			if core.Load.GoalPhase != 0 || core.Publication.loadPending() || !core.Published {
				t.Fatal("ordinary whole-write load did not settle")
			}
			// Match the recorded owner after the ordinary authenticated lease,
			// as the existing coolant terminal fixture does. The five complete
			// native request bodies remain unchanged; this is an ingress fixture.
			core.Join.Identity.CharacterKey = 0x2000000011f35ec8
			core.PlayerCharacterKey = core.Join.Identity.CharacterKey
			session.resourceJoin.Identity.CharacterKey = core.Join.Identity.CharacterKey
			scene, err := destinationPackageScene("the-dreadnaught", 72)
			if err != nil {
				t.Fatal(err)
			}
			if err := adapter.InitializeScene(core, scene); err != nil {
				t.Fatal(err)
			}
			core.ClientSceneInitialized = true
			core.Story.Ready, core.Story.Started = true, true
			player := initialPlayerSensorState(0)
			player.Core = PlayerCore{ContentOrdinal: 9, Unknown08: true, Unknown09: true}
			playerKey := core.primaryPlayerSensorKey()
			core.MissionAuthority[playerKey] = missionPlayerState{initialPlayerSensorState(core.Join.Identity.CharacterKey)}
			core.Senses = map[StorySensorKey]StorySenseRecord{playerKey: {Sensor: playerKey, Sequence: 1, PlayerState: &player}}
			session.selectedCoreOwned, session.restorationSocket, session.resourceJoinGeneration = true, 1, 3
			session.towerBubble.active = true
			session.towerBubble.current = &bubbleReference{Index: 72, Ordinal: 1, Hash: EmptyDefinitionHash}
			for index := range theDreadnaughtCoreNames {
				core.MissionAuthority[StorySensorKey{theDreadnaughtMission, 4, 10 + index}] = ObjectInitialState{Enabled: true, Generation: 1, Arguments: []ObjectInitialArgument{{ReportBoundEntity: true}}}
			}
			core.MissionAuthority[StorySensorKey{theDreadnaughtMission, 63, 18}] = GhostLinkState{Enabled: true, RestartRevision: 2}
			if _, err := runSaberShorePublication(t, session, func(ctx context.Context) error {
				return adapter.Project(ctx, activity, game.Command{ID: "fixture-serving-cores", Type: "objective.activate", Objective: "cores"}, trial.runtime.Snapshot().State)
			}); err != nil {
				t.Fatal("ordinary serving lifetime publication", err)
			}
			life, playing := core.MissionAuthority[core.lifetimeSensorKey()].(ActivityLifetimeState)
			if !playing || life.Phase != ActivityLifetimePlaying {
				t.Fatal("serving core lifetime was not committed")
			}
			adapter.Project = func(context.Context, *activityInstance, game.Command, map[string]any) error { return nil }
			rejectedWrongScene := false
			input := func(role string) {
				t.Helper()
				request := requests[role]
				request.ServiceToken = join.ServiceToken
				if request.Kind == SAKind06 {
					// Preserve the independent native schema/values, framing them
					// under this fixture's admitted current load epoch and lease.
					request.Body = append([]byte(nil), request.Body...)
					writeMSBUintBits(request.Body, 0, 10, uint64(session.restorationWire().sensorEpoch)<<1)
					if _, err := session.destinationCoreSensorFeedback(request); err != nil {
						if scenario == "foreign scene" && role == "removal" && err.Error() == "destination observation outside current authored resource scope" {
							rejectedWrongScene = true
							return // Rejected ingress must never reach the adapter.
						}
						t.Fatal(role, "owned whole-packet ingress", err)
					}
				}
				if err := adapter.Input(ctx, activity, session, request); err != nil {
					t.Fatal(role, err)
				}
			}
			input("live")
			input("scan")
			if !theDreadnaughtCoreFlag(trial.runtime.Snapshot().State, "coreScanned", "passage") {
				t.Fatal("actual Ghost input did not scan passage")
			}
			switch scenario {
			case "foreign runtime owner":
				activity.owner = "foreign-owner"
			case "foreign runtime instance":
				activity.id = "foreign-instance"
			case "retired activity":
				activity.retired = true
			case "foreign retained join":
				session.resourceJoin.Identity.CharacterKey++
			case "foreign retained account":
				session.resourceJoin.Identity.AccountKey++
			case "foreign selected player":
				core.PlayerCharacterKey++
			case "foreign player authority":
				core.MissionAuthority[playerKey] = missionPlayerState{initialPlayerSensorState(1)}
			case "missing player authority":
				delete(core.MissionAuthority, playerKey)
			case "unbound runtime activity":
				activity.selection.ActivityHash = 0
			case "removal before terminal":
				input("removal")
			case "publication pending":
				core.MissionPublishing = true
			case "ordinary delivery failure replay":
				core.MissionPublishing = true
			case "Ready only":
				core.Story.Started = false
			case "reject then ready replay":
				core.Story.Started = false
			case "reject then enabled replay":
				core.MissionAuthority[StorySensorKey{theDreadnaughtMission, 4, 11}] = ObjectInitialState{Generation: 1, Arguments: []ObjectInitialArgument{{ReportBoundEntity: true}}}
			case "old generation":
				core.MissionAuthority[StorySensorKey{theDreadnaughtMission, 4, 11}] = ObjectInitialState{Enabled: true, Generation: 2, Arguments: []ObjectInitialArgument{{ReportBoundEntity: true}}}
			case "foreign scene":
				session.towerBubble.current.Index = 128
			case "ambiguous scanned cores":
				trial.send("strike.ghost-link", map[string]any{"name": "scan:breech", "authorityRevision": 2, "restartRevision": 2, "scanning": false, "normalizedProgress": 1})
			}
			if scenario == "ordinary delivery failure replay" {
				ordinaryInput := adapter.Input
				deliveryFailure := errors.New("ordinary publication failed")
				adapter.Input = theDreadnaughtCoreTerminalInput(func(context.Context, *activityInstance, *Session, SelectedAccountRequest) error {
					return deliveryFailure
				})
				if err := adapter.Input(ctx, activity, session, requests["terminal"]); !errors.Is(err, deliveryFailure) {
					t.Fatal("lost ordinary failure", err)
				}
				adapter.Input = ordinaryInput
				core.MissionPublishing = false
				input("terminal")
			} else {
				input("terminal")
			}
			if scenario == "reject then ready replay" {
				core.Story.Started = true
				input("terminal")
			}
			if scenario == "reject then enabled replay" {
				core.MissionAuthority[StorySensorKey{theDreadnaughtMission, 4, 11}] = ObjectInitialState{Enabled: true, Generation: 1, Arguments: []ObjectInitialArgument{{ReportBoundEntity: true}}}
				input("terminal")
			}
			if theDreadnaughtCoreFlag(trial.runtime.Snapshot().State, "coreDead", "passage") {
				t.Fatal("terminal alone credited destruction")
			}
			if scenario == "replacement join" {
				session.resourceJoinGeneration++
			}
			input("player")
			if scenario == "neutral player packetization" {
				for sequence := uint32(56); sequence < 76; sequence++ {
					neutral := startupPlayerSensorRequest(t, join, playerKey, 9, sequence, true, true)
					if err := adapter.Input(ctx, activity, session, neutral); err != nil {
						t.Fatal(err)
					}
				}
			}
			input("removal")
			if scenario == "foreign scene" && !rejectedWrongScene {
				t.Fatal("foreign Cores removal bypassed ordinary resource-scope admission")
			}
			got := theDreadnaughtCoreFlag(trial.runtime.Snapshot().State, "coreDead", "passage")
			if got != (scenario == "actual ordered inputs" || scenario == "neutral player packetization") {
				t.Fatal("terminal/removal scope differs", scenario, trial.runtime.Snapshot().State)
			}
			before := trial.runtime.Snapshot()
			input("terminal")
			input("removal")
			if len(trial.runtime.Snapshot().Pending) != len(before.Pending) {
				t.Fatal("replayed terminal duplicated core effects")
			}
			if got && trial.runtime.Snapshot().State["phase"] != "cores" {
				t.Fatal("one core bypassed remaining objectives")
			}
		})
	}
}
