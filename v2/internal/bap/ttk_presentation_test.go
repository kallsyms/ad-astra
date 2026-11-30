package bap

import (
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestTTKPresentationRejectsUnearnedAndUnknownEvents(t *testing.T) {
	t.Parallel()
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
	t.Parallel()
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

	assertPublicSequenceAuthority(t, records[key], started)
}
