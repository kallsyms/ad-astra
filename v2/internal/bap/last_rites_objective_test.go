package bap

import (
	"encoding/binary"
	"reflect"
	"testing"
)

func TestLastRitesSurvivalObjectiveSelectsAuthoredStayAliveRow(t *testing.T) {
	// The retained installed source has one 20-byte text row, with the title
	// hash resolving to "Stay Alive" in English bank 810968af. Category zero
	// does not require the category-one/five membership eligibility mask.
	config := lastRitesContract(t).raw(t, "8109604a")
	if binary.BigEndian.Uint32(config[1124+0x4c:]) != 0 ||
		binary.BigEndian.Uint32(config[1248:]) != 1 ||
		binary.BigEndian.Uint32(config[1252:]) != 0x808031d7 ||
		binary.BigEndian.Uint32(config[1264:]) != 0x4e99b2df ||
		binary.BigEndian.Uint32(config[1272:]) != 0x68646dce {
		t.Fatal("survival objective category or sole authored text row changed")
	}
	for _, phase := range []string{"survive", "extract"} {
		t.Run(phase, func(t *testing.T) {
			commands, err := lastRitesObjective(phase, map[string]any{"scene": "lens"})
			if err != nil {
				t.Fatal(err)
			}
			active := 0
			for _, command := range commands {
				objective, ok := command.State.(PlayerObjectiveState)
				if !ok || objective.Phase == 0 {
					continue
				}
				active++
				if command.Registry != lastRitesMission || command.Family != 32 ||
					command.Name != "lens_bomb_phase.survive_taken_objective._player_objective" ||
					objective.Phase != 3 || objective.Unknown0C == nil || *objective.Unknown0C != 0 ||
					objective.ShowTimer == nil || *objective.ShowTimer || objective.Timer == nil || objective.Timer.Running {
					t.Fatal("survival replaced its authored heading or requested an unsupported clock", command)
				}
			}
			if active != 1 {
				t.Fatal("survival must select exactly one authored objective", active)
			}
		})
	}
}

func TestLastRitesActualCoffinACKPublishesHeadingWithoutRepeatedActivation(t *testing.T) {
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
	// Extract uses the identical F32 state: expiration must not bounce the
	// objective phase or select another row to redisplay an expired banner.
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
