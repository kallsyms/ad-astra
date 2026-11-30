package bap

import (
	"reflect"
	"testing"
)

func TestLastRitesActualCoffinACKPublishesHeadingWithoutRepeatedActivation(t *testing.T) {
	t.Parallel()
	trial := newLastRitesInputTrial(t)
	earnLastRitesFuneralInput(t, trial)
	key := StorySensorKey{lastRitesMission, 32, 36}
	if trial.core.MissionAuthority[key].(PlayerObjectiveState).Phase != 0 {
		t.Fatal("survival heading became active before essence extraction")
	}
	body := capturedLastRitesCoffinACK(t)
	trial.advance(NewSelectedAccountRequest(trial.primary.serviceToken, SAKind06, body, 0))
	objective := trial.core.MissionAuthority[key].(PlayerObjectiveState)
	if objective.Phase != 3 || objective.Unknown0C == nil || *objective.Unknown0C != 0 ||
		objective.ShowTimer == nil || *objective.ShowTimer {
		t.Fatal("actual essence acknowledgement omitted the authored survival heading", objective)
	}
	before := trial.activity.game.Snapshot()
	writes := trial.primary.conn.(*storyPartialWriteConn).writes
	trial.advance(NewSelectedAccountRequest(trial.primary.serviceToken, SAKind06, body, 0))
	if !reflect.DeepEqual(before, trial.activity.game.Snapshot()) ||
		trial.primary.conn.(*storyPartialWriteConn).writes != writes {
		t.Fatal("duplicate essence acknowledgement republished the banner or reset survival")
	}

	commands, err := lastRitesObjective("extract", before.State)
	if err != nil {
		t.Fatal(err)
	}
	for _, command := range commands {
		if command.Name == "lens_bomb_phase.survive_taken_objective._player_objective" {
			if command.Restart || !reflect.DeepEqual(objective, command.State) {
				t.Fatal("extraction changed the active phase or selected text row", command)
			}
		}
	}
}
