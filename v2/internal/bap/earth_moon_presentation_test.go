package bap

import (
	"encoding/json"
	"fmt"
	"os"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

type earthMoonPresentationSource struct {
	Kind, Catalog, Registry, Name, Sequence string
	Index                                   int
	Components                              []struct {
		Actions []struct {
			Schema string
			Fields []struct {
				Role     string
				Subtitle *struct {
					Resolved bool
					Hash     string
				} `json:"subtitle"`
			} `json:"audio_subtitle_fields"`
		} `json:"actions"`
	} `json:"components"`
}

func earthMoonPresentationSources(t *testing.T) []earthMoonPresentationSource {
	t.Helper()
	blob, err := os.ReadFile("testdata/earth-moon-presentation-source.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Controllers []earthMoonPresentationSource
	}
	if err := json.Unmarshal(blob, &fixture); err != nil {
		t.Fatal(err)
	}
	return fixture.Controllers
}

func TestEarthMoonPresentationUsesInstalledSpeechAndColdStoppedAuthority(t *testing.T) {
	sources := earthMoonPresentationSources(t)
	for kind, presentation := range earthMoonPresentations {
		definition, exists := activityDefinitionByKind(kind)
		if !exists || definition.Mission == nil {
			t.Fatal("missing registered story", kind)
		}
		for cue, name := range presentation.Cues {
			t.Run(kind+"/"+cue, func(t *testing.T) {
				var source *earthMoonPresentationSource
				for i := range sources {
					candidate := &sources[i]
					if candidate.Kind == kind && candidate.Name == name && candidate.Registry == fmt.Sprintf("%08x", presentation.Registry) {
						source = candidate
					}
				}
				if source == nil || source.Sequence == "ffffffff" {
					t.Fatal("cue has no independently extracted asset binding")
				}
				spoken := false
				for _, component := range source.Components {
					for _, action := range component.Actions {
						for _, field := range action.Fields {
							spoken = spoken || action.Schema == "808007aa" && field.Role == "primary" && field.Subtitle != nil && field.Subtitle.Resolved
						}
					}
				}
				if !spoken {
					t.Fatal("candidate is not a resolved installed speech action")
				}
				commands, handled := earthMoonPresentationCommands(kind, game.Command{Type: "encounter.activate", Objective: "presentation/" + cue})
				wantCommands := 1
				if cue == "finished" {
					wantCommands++
				}
				if !handled || len(commands) != wantCommands {
					t.Fatal("exact cue was not projected")
				}
				command := commands[0]
				key, err := command.sensorKey(source.Catalog)
				if err != nil || key != (StorySensorKey{presentation.Registry, 5, source.Index}) {
					t.Fatal("projection did not resolve the independent scoped controller", key, err)
				}
				sequence, ok := command.State.(SequenceSensorState)
				if !ok || command.Role != 1 || command.Restart || sequence.Marker != 0 || sequence.Source != nullSensorReference() || len(sequence.Arguments) != 0 {
					t.Fatal("speech introduced a source, argument or unsupported restart")
				}
				catalog, err := loadPackageScenes()
				if err != nil {
					t.Fatal(err)
				}
				found := false
				for _, scene := range catalog[source.Catalog] {
					if _, err := scene.sensorNamed(source.Registry, source.Name, 5); err != nil {
						continue
					}
					core := &selectedAccountCore{Catalog: source.Catalog, Role: SelectedAccountPrimaryStream}
					if err := definition.Mission.InitializeScene(core, scene); err != nil {
						t.Fatal(err)
					}
					state, ok := core.MissionAuthority[key].(SequenceSensorState)
					if !ok || state.Marker != SequenceStoppedMarker || state.StartTick != -1 {
						t.Fatal("cold initialization omitted or started narration", state)
					}
					found = true
					break
				}
				if !found {
					t.Fatal("narrative controller omitted from cold constructor")
				}
			})
		}
	}
	for _, command := range []game.Command{
		{Type: "objective.activate", Objective: "presentation/finished"},
		{Type: "encounter.activate", Objective: "presentation/unknown"},
	} {
		if _, handled := earthMoonPresentationCommands("last-array", command); handled {
			t.Fatal("unqualified command selected speech")
		}
	}
}

func TestEarthMoonOutroHasNoGuessedMusicChoice(t *testing.T) {
	blob, err := os.ReadFile("testdata/earth-moon-presentation-source.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Outros []struct {
			Catalog, Key, Name, Resource string
			Index                        int
			Parameters                   []json.RawMessage
		} `json:"outro_controllers"`
	}
	if err := json.Unmarshal(blob, &fixture); err != nil {
		t.Fatal(err)
	}
	for kind, presentation := range earthMoonPresentations {
		commands, handled := earthMoonPresentationCommands(kind, game.Command{Type: "encounter.activate", Objective: "presentation/finished"})
		if !handled || len(commands) != 2 {
			t.Fatal("earned finale omitted its outro", kind)
		}
		outro := commands[1]
		found := false
		for _, source := range fixture.Outros {
			if source.Key != fmt.Sprintf("%08x", presentation.Registry) || source.Name != presentation.Outro {
				continue
			}
			if len(source.Parameters) != 0 || source.Resource != "80cc3ca1" && source.Resource != "80d56a10" {
				t.Fatal("music controller requires an unrecovered choice", kind)
			}
			key, err := outro.sensorKey(source.Catalog)
			state, ok := outro.State.(SequenceSensorState)
			if err != nil || key != (StorySensorKey{presentation.Registry, 5, source.Index}) || !ok || len(state.Arguments) != 0 || state.Marker != 0 || outro.Restart {
				t.Fatal("outro guessed a music mask or wrong controller", kind, err)
			}
			found = true
		}
		if !found {
			t.Fatal("outro lacks an independent empty parameter table", kind)
		}
	}
}

func TestEarthMoonRestorationOpeningNarration(t *testing.T) {
	policy := restorationPresentationAdapter().StartupPresentation
	if policy == nil || policy.AfterPlayingTicks != 25 {
		t.Fatal("Restoration lacks its captured landing interval")
	}
	found := false
	for _, command := range policy.Commands {
		found = found || command.Registry == 0x0de80b0d && command.Family == 5 && command.Name == "seq_d_o1_s01"
	}
	if !found {
		t.Fatal("Restoration opening omitted its landing speech")
	}
}

func TestEarthMoonDarkWithinMotionWarningRetainsRetailStartup(t *testing.T) {
	for _, effect := range []string{"activity.player-ready/dark-within", "objective.activate/dark_clear_hive"} {
		commands, err := storyEffectCommands(effect)
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, command := range commands {
			found = found || command.Family == 5 && command.Name == "seq_d_o2_s04"
		}
		if found != (effect == "activity.player-ready/dark-within") {
			t.Fatal("motion warning contradicts retail45006 startup", effect)
		}
	}
}
