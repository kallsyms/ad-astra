package bap

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// This fixture is selected from the independently extracted installed binding
// inventory, including its config hashes and declared scene scopes. It is not
// generated from the production cue table or from test-authored sensor names.
func TestTTKPresentationColdServingControllersMatchInstalledSource(t *testing.T) {
	var source struct {
		Sequences []struct {
			Catalog, Registry, Name, Sequence string
			ConfigSHA256                      string `json:"config_sha256"`
			AuthSchema                        string `json:"auth_schema"`
			Index                             int
			Scenes                            []int32
		} `json:"sequences"`
	}
	blob, err := os.ReadFile("testdata/ttk-presentation-source.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(blob, &source); err != nil {
		t.Fatal(err)
	}
	if len(source.Sequences) != 77 {
		t.Fatal("installed finite presentation source set changed", len(source.Sequences))
	}
	initialized := map[string]map[StorySensorKey]initialSensorRecord{}
	for _, row := range source.Sequences {
		t.Run(row.Catalog+"/"+row.Name, func(t *testing.T) {
			registry, err := strconv.ParseUint(row.Registry, 16, 32)
			if err != nil || row.Sequence == "ffffffff" || len(row.ConfigSHA256) != 64 || row.AuthSchema != "808029a1" {
				t.Fatal("invalid installed sequence binding", row, err)
			}
			definition, ok := activityDefinitionByKind(row.Catalog)
			if !ok {
				t.Fatal("source activity lacks its registered policy")
			}
			key := StorySensorKey{uint32(registry), 5, row.Index}
			for _, index := range row.Scenes {
				cacheKey := fmt.Sprintf("%s/%d", row.Catalog, index)
				records := initialized[cacheKey]
				if records == nil {
					core := selectedAccountCore{Catalog: definition.Catalog, Role: SelectedAccountPrimaryStream, Definition: definition.Global}
					body, err := core.buildDestinationSensorSnapshot(index, true, true)
					if err != nil {
						t.Fatal("actual serving scene constructor", index, err)
					}
					records, err = readInitialSensorRecords(body)
					if err != nil {
						t.Fatal(err)
					}
					initialized[cacheKey] = records
				}
				record, exists := records[key]
				if !exists {
					t.Fatal("source-declared controller omitted from serving initialization", index, key)
				}
				assertPublicSequenceAuthority(t, record, SequenceSensorState{StartTick: -1, Marker: SequenceStoppedMarker, Source: nullSensorReference()})
			}
		})
	}
}

func TestTTKPresentationRejectsUnearnedAndUnknownEvents(t *testing.T) {
	for _, catalog := range []string{"coming-war", "cayde-stash", "the-dreadnaught", "lost-to-light", "promethean-code", "last-rites", "regicide"} {
		for _, cue := range ttkCampaignPresentationCues(catalog, nil) {
			command := game.Command{Type: "encounter.activate", Objective: "presentation/" + cue.ID}
			if _, handled, err := ttkCampaignPresentation(catalog, command, nil); !handled || err == nil {
				t.Fatal("an unearned narrative event was accepted", catalog, cue.ID, err)
			}
		}
		if _, handled, err := ttkCampaignPresentation(catalog, game.Command{Type: "encounter.activate", Objective: "presentation/unknown"}, nil); !handled || err == nil {
			t.Fatal("unknown narrative intent was silently discarded", catalog, err)
		}
	}
}

func TestTTKPresentationGlobalAgeSurvivesNextSceneConstructor(t *testing.T) {
	definition := enemyOfMyEnemyDefinition()
	core := selectedAccountCore{Catalog: definition.Catalog, Role: SelectedAccountPrimaryStream, Definition: definition.Global}
	if _, err := core.buildDestinationSensorSnapshot(96, true, true); err != nil {
		t.Fatal(err)
	}
	key := StorySensorKey{enemyOfMyEnemyNarrative, 5, 7}
	started := SequenceSensorState{StartTick: 321, Marker: 0, Source: nullSensorReference()}
	core.MissionAuthority[key] = started
	core.Published = true
	body, err := core.buildDestinationSensorSnapshot(152, true, true)
	if err != nil {
		t.Fatal(err)
	}
	records, err := readInitialSensorRecords(body)
	if err != nil {
		t.Fatal(err)
	}
	// A successfully started global can finish across a natural crossing.
	// The next scene's stopped constructor applies only to absent authority.
	assertPublicSequenceAuthority(t, records[key], started)
}
