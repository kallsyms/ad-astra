package bap

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestROIKingEarnedRespawnGroupsMatchInstalledNamesAndLocations(t *testing.T) {
	body, err := os.ReadFile("../../../progress_logs/ps4-port/roi-king-respawn-groups.json")
	if err != nil {
		t.Fatal(err)
	}
	var source struct {
		Groups []struct {
			Name   string `json:"name"`
			Hash   uint32 `json:"hash"`
			Points []struct {
				Position []float64 `json:"position"`
			} `json:"points"`
			Stages []struct {
				Stage  string `json:"stage"`
				Earned string `json:"earned"`
			} `json:"stages"`
		} `json:"groups"`
	}
	if err := json.Unmarshal(body, &source); err != nil {
		t.Fatal(err)
	}
	if len(source.Groups) != 3 {
		t.Fatal("incomplete earned King respawn source")
	}
	chapter := roiKingChapter()
	for _, group := range source.Groups {
		if group.Hash != authoredNameHash(group.Name) || len(group.Points) != 3 {
			t.Fatal("respawn source lost its exact named authored group", group.Name)
		}
		for _, binding := range group.Stages {
			index := -1
			for stageIndex, stage := range chapter.Stages {
				if stage.ID == binding.Stage {
					index = stageIndex
				}
			}
			if index < 0 {
				t.Fatal("source respawn has no campaign stage", binding.Stage)
			}
			t.Run(binding.Stage, func(t *testing.T) {
				for _, earned := range []bool{false, true} {
					state := map[string]any{"stageIndex": float64(index), "scene": "slice-8", "earnedStages": map[string]any{binding.Earned: earned}}
					commands, err := chapter.effects(game.Command{Type: "objective.activate", Objective: binding.Stage}, state)
					if err != nil {
						t.Fatal(err)
					}
					life, ok := commands[0].State.(ActivityLifetimeState)
					if !ok {
						t.Fatal("current objective omitted lifetime authority")
					}
					if earned {
						if life.SpawnOverrideSlice != 8 || life.SpawnGroupName != group.Hash {
							t.Fatal("earned route lost the next authored respawn group", life)
						}
					} else if life.SpawnOverrideSlice != -1 || life.SpawnGroupName != EmptyDefinitionHash {
						t.Fatal("unearned stage borrowed a later respawn group", life)
					}
				}
			})
		}
	}
}

func TestROIKingRespawnOverrideUsesNativeLifetimeFieldEncoding(t *testing.T) {
	body, err := os.ReadFile("../../../progress_logs/ps4-port/roi-king-respawn-groups.json")
	if err != nil {
		t.Fatal(err)
	}
	var source struct {
		Wire struct {
			Schema string `json:"schema"`
			Count  int    `json:"field_count"`
			Fields []struct {
				Index int    `json:"index"`
				Kind  int    `json:"kind"`
				Width int    `json:"raw_bits_or_count_offset"`
				Bias  uint64 `json:"raw_parameter0"`
			} `json:"fields"`
		} `json:"native_lifetime_wire"`
	}
	if err := json.Unmarshal(body, &source); err != nil {
		t.Fatal(err)
	}
	if source.Wire.Schema != "808008a3" || source.Wire.Count != 16 || len(source.Wire.Fields) != 2 ||
		source.Wire.Fields[0].Index != 8 || source.Wire.Fields[0].Kind != 5 || source.Wire.Fields[0].Width != 10 || source.Wire.Fields[0].Bias != 1 ||
		source.Wire.Fields[1].Index != 9 || source.Wire.Fields[1].Kind != 9 || source.Wire.Fields[1].Width != 32 || source.Wire.Fields[1].Bias != 0 {
		t.Fatal("independent native lifetime spawn fields changed")
	}
	life := initialActivityLifetimeState(ActivityLifetimePlaying)
	life.SpawnOverrideSlice, life.SpawnGroupName = 8, 0x367749bf
	record, err := life.record(false)
	if err != nil {
		t.Fatal(err)
	}
	reader := newBubbleReader(record.Data)
	reader.build = bapwire.ClientBuildOrbis56578
	reset, present := reader.bit(), reader.bit()
	if reset || !present {
		t.Fatal("lifetime did not supply ordinary authority")
	}
	fields, err := scanSelectedSchemaState(reader, 0x808008a3, -1, 0, true)
	if err != nil || len(fields) != source.Wire.Count || reader.Position != record.Bits ||
		fields[8].Value != uint64(life.SpawnOverrideSlice)+source.Wire.Fields[0].Bias || fields[9].Value != uint64(life.SpawnGroupName) {
		t.Fatal("native lifetime spawn fields were not encoded completely", fields, reader.Position, err)
	}
}

func TestROIKingNativeEscapePublishesEarnedRespawnGroup(t *testing.T) {
	chapter := roiKingChapter()
	prefix, err := game.OpenDefinition(t.Context(), t.Name()+"/cutoff", "fixture", chapter.gameDefinition(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := prefix.Dispatch(t.Context(), game.Event{ID: "create", Type: "activity.created"}); err != nil {
		t.Fatal(err)
	}
	cutoff := prefix.Snapshot().State
	cutoff["stageIndex"], cutoff["phase"], cutoff["scene"] = float64(3), "escape-gondola", ""
	cutoff["earnedStages"] = map[string]any{"capture-observatory": true, "restart-gondola": true, "ride-gondola": true}
	trial := newRetailPresentationTrial(t, retailPresentationOptions{
		Kind: chapter.Kind, Selection: chapter.Selection, Scenes: map[int]int32{1: 8}, MainWriter: true,
		OwnerCharacterKey: 0x2000000011f35ec8, CutoffState: cutoff,
		CutoffEvidence: []string{"explicit offline prior station/power/ride cutoff; actual owned escape and published lifetime are under test"},
	})
	activity, primary := trial.activity, trial.sessions[1]
	activity.startedAt = trial.origin
	defer activity.cancelMissionDeadline()
	input := func(request SelectedAccountRequest) {
		t.Helper()
		if err := primary.handleSelectedAccount(t.Context(), Plaintext{Payload: request.Marshal()}); err != nil {
			t.Fatal(err)
		}
		if err := primary.flushSelectedAccountPublication(t.Context(), primary.selectedCore); err != nil {
			t.Fatal(err)
		}
	}
	input(roiCampaignNativePlayerFeedback(t, primary, 1, 1, true))
	core := primary.selectedCore
	lifetimeKey := StorySensorKey{storyCommonRegistry, 16, 3}
	if life, ok := core.MissionAuthority[lifetimeKey].(ActivityLifetimeState); !ok || life.SpawnOverrideSlice != -1 {
		t.Fatal("pre-escape lifetime acquired the upper ridge group", core.MissionAuthority[lifetimeKey])
	}
	trigger := func(owner uint64) SelectedAccountRequest {
		t.Helper()
		body, err := toOrbisIncident.translate(triggerIncidentBody(t, owner, StorySensorKey{roiKingMission, 29, 99}))
		if err != nil {
			t.Fatal(err)
		}
		return NewSelectedAccountRequest(primary.serviceToken, SAIncident, body, 0)
	}
	input(trigger(core.Join.Identity.CharacterKey + 1))
	if activity.game.Snapshot().State["phase"] != "escape-gondola" {
		t.Fatal("foreign escape granted a later respawn")
	}
	input(trigger(core.Join.Identity.CharacterKey))
	life, ok := core.MissionAuthority[lifetimeKey].(ActivityLifetimeState)
	if !ok || life.SpawnOverrideSlice != 8 || life.SpawnGroupName != 0x367749bf ||
		activity.game.Snapshot().State["phase"] != "ascend-mountain" {
		t.Fatal("earned native escape omitted its current lifetime spawn override", life)
	}
}

func TestROICampaignHardWipeLifetimeRetainsCurrentPhaseAndAuthoredGroup(t *testing.T) {
	for _, sample := range []struct {
		chapter roiCampaignChapter
		scene   string
		phase   string
		mapID   int32
		index   int32
		hash    uint32
		spawn   uint32
	}{
		{roiKingChapter(), "slice-8", "ascend-mountain", 1, 3, 0x79ca3cce, 0x367749bf},
		{roiKingChapter(), "slice-8", "reach-temple", 1, 4, 0xddbb0394, 0x8c8553cc},
		{roiKingChapter(), "slice-8", "defeat-sepiks", 1, 5, 0x148751b9, 0x351e4961},
		{roiDownloadChapter(), "slice-0", "repel-cabal-two", 0, 4, 0x29190cc3, 0},
		{roiDownloadChapter(), "slice-40", "enter-clovis-bray", 5, 0, 0xe38af847, 0xd84ee8ad},
		{roiDownloadChapter(), "slice-136", "enter-clovis-bray", 17, 0, 0xe38af847, 0},
		{roiKingChapter(), "slice-0", "ascend-mountain", 0, 3, 0x79ca3cce, 0},
		{roiTombChapter(), "slice-152", "unlock-elevator", 19, 3, 0x8849883c, 0},
		{roiTombChapter(), "slice-152", "descend-iron-tomb", 19, 4, 0x6e109129, 0x52e15803},
		{roiTombChapter(), "slice-64", "descend-iron-tomb", 8, 4, 0x6e109129, 0},
		{roiTombChapter(), "slice-152", "open-outer-vault", 19, 5, 0xcd69a187, 0x23b316d7},
		{roiTombChapter(), "slice-152", "escape-explosion", 19, 7, 0x404a3af7, roiTombChamberRespawn},
	} {
		t.Run(sample.chapter.Kind+"/"+sample.scene+"/"+sample.phase, func(t *testing.T) {
			activity := sample.chapter.definition()
			checkpoint, err := checkpointDefinitionFor(activity, sample.scene, sample.phase)
			if err != nil {
				t.Fatal(err)
			}
			body, err := activity.Checkpoints.Generate(sample.scene)
			if err != nil {
				t.Fatal(err)
			}
			for _, playing := range []bool{false, true} {
				service := checkpointSession{definition: checkpoint,
					generate: func(string, byte) ([]byte, error) { return body, nil }}
				generate := service.ownedGenerator
				if playing {
					generate = service.resumeGenerator
				}
				restored, err := generate(sample.scene, 2)
				if err != nil {
					t.Fatal(err)
				}
				parsed, err := parseSensorInitializationRecords(restored)
				if err != nil {
					t.Fatal(err)
				}
				found := false
				for _, record := range parsed.Records {
					if record.Key != (StorySensorKey{checkpoint.Admission.Registry, 16, checkpoint.Admission.Lifetime}) {
						continue
					}
					life, err := readActivityLifetimeRecord(record.initialSensorRecord)
					if err != nil || life.MapBubble != sample.mapID || life.PhaseIndex != sample.index || life.PhaseHash != sample.hash {
						t.Fatal("hard wipe borrowed the scene's initial phase or another map", life, err)
					}
					phase := ActivityLifetimeInitial
					if playing {
						phase = ActivityLifetimePlaying
					}
					if life.Phase != phase || sample.spawn != 0 && (life.SpawnGroupName != sample.spawn || life.SpawnOverrideSlice != sample.mapID*8) ||
						sample.spawn == 0 && (life.SpawnGroupName != EmptyDefinitionHash || life.SpawnOverrideSlice != -1) {
						t.Fatal("hard wipe lost its lifecycle/group or borrowed a target-map spawn", life)
					}
					found = true
				}
				if !found {
					t.Fatal("hard wipe omitted its current lifetime")
				}
			}
		})
	}
}
