package bap

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestROIKingNativeWorshipperKillAndPendingReconnect(t *testing.T) {
	for _, reconnect := range []bool{false, true} {
		name := "first-kill"
		if reconnect {
			name = "failed-publication-reconnect"
		}
		t.Run(name, func(t *testing.T) {
			fixture := loadROIKingWorshipperFixture(t)
			chapter := roiKingChapter()
			prefix, err := game.OpenDefinition(t.Context(), t.Name()+"/prefix", "fixture", chapter.gameDefinition(), nil)
			if err != nil {
				t.Fatal(err)
			}
			if err := prefix.Dispatch(t.Context(), game.Event{ID: "create", Type: "activity.created"}); err != nil {
				t.Fatal(err)
			}
			cutoff := prefix.Snapshot().State
			cutoff["stageIndex"], cutoff["phase"], cutoff["scene"] = float64(7), "eliminate-worshippers", ""
			earned := map[string]any{}
			for _, stage := range chapter.Stages[:7] {
				earned[stage.ID] = true
			}
			cutoff["earnedStages"] = earned
			trial := newRetailPresentationTrial(t, retailPresentationOptions{
				Kind: chapter.Kind, Selection: chapter.Selection, Scenes: map[int]int32{1: 8}, MainWriter: true,
				SensorEpochs:      map[int]byte{1: fixture.RetirementLoadEpoch},
				OwnerCharacterKey: 0x2000000011f35ec8, CutoffState: cutoff,
				CutoffEvidence: []string{"explicit offline seven-stage prefix; native worshipper allocation, terminal and recovery are under test"},
			})
			activity, primary := trial.activity, trial.sessions[1]
			activity.startedAt = trial.origin
			defer activity.cancelMissionDeadline()
			input := func(request SelectedAccountRequest) error {
				if request.Kind == SAKind06 {
					// The real retired frame belongs to native load epoch1. Bind
					// constructed readiness/live witnesses to that same load; the
					// actual retirement body already has these bits unchanged.
					flag := readMSBUintBits(request.Body, 0, 10) & 1
					writeMSBUintBits(request.Body, 0, 10, uint64(fixture.RetirementLoadEpoch)<<1|flag)
				}
				if err := primary.handleSelectedAccount(t.Context(), Plaintext{Payload: request.Marshal()}); err != nil {
					return err
				}
				return primary.flushSelectedAccountPublication(t.Context(), primary.selectedCore)
			}
			if err := input(roiCampaignNativePlayerFeedback(t, primary, 1, 1, true)); err != nil {
				t.Fatal(err)
			}
			roiCampaignPublishNativeWorld(t, trial)
			resolved, err := chapter.spec().resolve()
			if err != nil {
				t.Fatal(err)
			}
			actors := map[string]StorySensorKey{}
			for key, binding := range resolved[8].bindings {
				if key.Variant == 2 && key.Key == roiKingWorld {
					actors[binding.ID] = key
				}
			}
			if len(actors) < 4 {
				t.Fatal("source worshippers missing", actors)
			}
			key := actors["worshipper-3"]
			before := map[string]ActorSensorState{}
			for name, key := range actors {
				if name == "sepiks-final" {
					continue
				}
				before[name] = primary.selectedCore.MissionAuthority[key].(ActorSensorState)
			}
			demand := before["worshipper-3"]
			if !demand.Enabled || demand.Generation == nil || *demand.Generation == 0 {
				t.Fatal("current worshipper was not allocated", demand)
			}
			if err := input(NewSelectedAccountRequest(primary.serviceToken, SAKind06,
				aKellRisingActorSense(t, key, *demand.Generation, 1, 14, false), 0)); err != nil {
				t.Fatal(err)
			}
			definition := *activity.policy
			adapter := *definition.Adapter
			project := adapter.Project
			failure := errors.New("explicit failed worshipper refresh publication")
			if reconnect {
				adapter.Project = func(ctx context.Context, activity *activityInstance, command game.Command, state map[string]any) error {
					if command.Type == "encounter.activate" && command.Objective == "current" {
						return failure
					}
					return project(ctx, activity, command, state)
				}
				definition.Adapter, activity.policy = &adapter, &definition
			}
			terminal := roiKingWorshipperTerminal(t, primary)
			err = input(terminal)
			if err == nil {
				// The actual native failure followed the owned C12 terminal by
				// a retired/zero F2 getter in the same authority generation.
				fixture := loadROIKingWorshipperFixture(t)
				body, errDecode := hex.DecodeString(fixture.RetirementBodyHex)
				if errDecode != nil {
					t.Fatal(errDecode)
				}
				err = input(NewSelectedAccountRequest(primary.serviceToken, SAKind06, body, 0))
			}
			if reconnect && !errors.Is(err, failure) || !reconnect && err != nil {
				t.Fatal("native first terminal/publication boundary", err)
			}
			if reconnect {
				adapter.Project = project
				if len(activity.game.Snapshot().Pending) == 0 {
					t.Fatal("failed publication lost its durable current command")
				}
				if err := adapter.Resume(t.Context(), activity, "native-worshipper-reconnect"); err != nil {
					t.Fatal(err)
				}
				pending := activity.game.Snapshot().State
				if pending["scene"] != "" || pending["needsRestore"] != true || pending["sceneToRestore"] != "slice-8" {
					t.Fatal("transport reset did not retain the real restore target", pending)
				}
				if err := activity.drain(t.Context()); err != nil {
					t.Fatal("pending current command blocked native readiness", err)
				}
				if err := input(roiCampaignNativePlayerFeedback(t, primary, 1, 2, true)); err != nil {
					t.Fatal("ordinary fresh native scene readiness", err)
				}
			}
			state := activity.game.Snapshot().State
			if state["phase"] != "eliminate-worshippers" || state["scene"] != "slice-8" || state["needsRestore"] != false ||
				state["stageProofs"].(map[string]any)["actor/worshipper-3"] != true || !reflect.DeepEqual(state["earnedStages"], earned) ||
				state["completed"] == true || len(activity.game.Snapshot().Pending) != 0 {
				t.Fatal("first kill/reconnect lost its proof or advanced the encounter", state)
			}
			for name, prior := range before {
				current := primary.selectedCore.MissionAuthority[actors[name]].(ActorSensorState)
				if current.Enabled != (name != "worshipper-3") || !reflect.DeepEqual(current.Generation, prior.Generation) {
					t.Fatal("refresh restarted a survivor or resumed a disabled victim", name, prior, current)
				}
			}
			if err := input(terminal); err != nil {
				t.Fatal("duplicate terminal", err)
			}
			if activity.game.Snapshot().State["phase"] != "eliminate-worshippers" {
				t.Fatal("duplicate terminal advanced the remaining actors")
			}
		})
	}
}

type roiKingWorshipperFixture struct {
	TerminalBodyHex     string `json:"terminal_body_hex"`
	RetirementBodyHex   string `json:"retirement_body_hex"`
	RetirementLoadEpoch byte   `json:"retirement_load_epoch"`
}

func loadROIKingWorshipperFixture(t *testing.T) roiKingWorshipperFixture {
	t.Helper()
	body, err := os.ReadFile("testdata/roi-king-worshipper-retirement.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture roiKingWorshipperFixture
	if err := json.Unmarshal(body, &fixture); err != nil {
		t.Fatal(err)
	}
	return fixture
}

func roiKingWorshipperTerminal(t *testing.T, primary *Session) SelectedAccountRequest {
	t.Helper()
	fixture := loadROIKingWorshipperFixture(t)
	body, err := hex.DecodeString(fixture.TerminalBodyHex)
	if err != nil {
		t.Fatal(err)
	}
	canonical, err := fromOrbisIncident.translate(body)
	if err != nil {
		t.Fatal(err)
	}
	incident, err := DecodeStoryIncident(canonical)
	if err != nil {
		t.Fatal(err)
	}
	report, err := DecodeCombatIncident(incident)
	if err != nil || report.Attacker.CharacterKey == nil ||
		*report.Attacker.CharacterKey != primary.selectedCore.Join.Identity.CharacterKey ||
		report.Victim.Identity.CombatantNameHash == nil || *report.Victim.Identity.CombatantNameHash != 0x54cfab9c ||
		report.Victim.Unknown10 == nil || *report.Victim.Unknown10 != 0x19c57e67 {
		t.Fatal("actual native worshipper fixture lost selected ownership or source identity", report, err)
	}
	return NewSelectedAccountRequest(primary.serviceToken, SAIncident, body, 0)
}
