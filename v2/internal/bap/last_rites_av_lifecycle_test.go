package bap

import (
	"reflect"
	"slices"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func lastRitesAVSurvivalTrial(t *testing.T) *earnedCheckpointTrial {
	t.Helper()
	trial := newEarnedCheckpointTrial(t, lastRitesDefinition(), lastRitesSpec())
	trial.send("strike.scene.ready", map[string]any{"id": "lens"})
	trial.send("strike.object", map[string]any{"name": "husk", "generation": 2, "authorityGeneration": 2,
		"hasLiveEntity": true, "hasParent": true, "parentIsSelectedCharacter": true,
		"parentCharacterKey": "200000000ef35ec8", "parentPlayerSensor": map[string]any{"registry": storyCommonRegistry, "family": 12, "index": 5}})
	ttkObjectReceipt(trial, "deposit")
	trial.send("strike.trigger", map[string]any{"name": "bridge-end"})
	trial.send("strike.trigger", map[string]any{"name": "hallway-end"})
	revision := trial.runtime.Snapshot().State["scanRevision"]
	trial.send("strike.ghost-link", map[string]any{"name": "coffin", "authorityRevision": revision,
		"restartRevision": revision, "scanning": false, "normalizedProgress": 1, "atUnixMilli": 1000})
	return trial
}

func TestLastRitesAVPendingCancellationAndCommittedRetryMusicOwnership(t *testing.T) {
	trial := lastRitesAVSurvivalTrial(t)
	mark := len(trial.runtime.Snapshot().Pending)
	ttkCancelledWipe(t, trial)
	for _, command := range trial.runtime.Snapshot().Pending[mark:] {
		if command.Objective == "music/0" {
			t.Fatal("uncommitted cancellation released current music")
		}
	}
	trial.send("combat.report", map[string]any{"kind": "death", "solo": false, "checkpointWipe": true})
	mark = len(trial.runtime.Snapshot().Pending)
	trial.resetRetry(32)
	var music []string
	for _, command := range trial.runtime.Snapshot().Pending[mark:] {
		if slices.Contains([]string{"music/0", "music/16"}, command.Objective) {
			music = append(music, command.Objective)
		}
	}
	if !slices.Equal(music, []string{"music/0", "music/16"}) {
		t.Fatal("committed retry failed stop-before-reacquire ordering", music)
	}
	state := trial.runtime.Snapshot().State
	commands, err := lastRitesRestore(state, false)
	if err != nil {
		t.Fatal(err)
	}
	for _, command := range commands {
		if squad, ok := command.State.(SquadSensorState); ok && squad.DesiredMemberCounts != nil {
			for _, count := range *squad.DesiredMemberCounts {
				if count > 0 && (!command.Restart || command.ResumeAllocation) {
					t.Fatal("committed retry reused the old supply", command)
				}
			}
		}
	}
}

func TestLastRitesAVLegacyDeathReacquiresMusicOnSameEpochRespawn(t *testing.T) {
	trial := lastRitesAVSurvivalTrial(t)
	trial.send("combat.report", map[string]any{"kind": "death", "solo": true})
	if trial.runtime.Snapshot().State["musicMask"] != float64(0) {
		t.Fatal("accepted historical interruption did not release playback")
	}
	trial.send("player.respawned", nil)
	if trial.runtime.Snapshot().State["musicMask"] != float64(16) {
		t.Fatal("same-epoch accepted respawn left earned survival music stopped")
	}
	before := trial.runtime.Snapshot()
	trial.send("player.respawned", nil)
	if !reflect.DeepEqual(before.State, trial.runtime.Snapshot().State) || len(before.Pending) != len(trial.runtime.Snapshot().Pending) {
		t.Fatal("duplicate respawn restarted the encounter or music")
	}
}

func TestLastRitesAVColdAndRetainedMusicConstructors(t *testing.T) {
	for _, index := range []int32{0, 16, 32} {
		scene, err := destinationPackageScene("last-rites", index)
		if err != nil {
			t.Fatal(err)
		}
		core := &selectedAccountCore{Catalog: "last-rites", Selection: lastRitesSelection, Role: SelectedAccountPrimaryStream}
		initialize := lastRitesDefinition().Mission.InitializeScene
		if err := initialize(core, scene); err != nil {
			t.Fatal(err)
		}
		key := StorySensorKey{lastRitesAudio, 11, 26}
		if state, ok := core.MissionAuthority[key].(MusicSensorState); !ok || !slices.Equal(state.Arguments, []uint32{0}) {
			t.Fatal("cold constructor omitted explicit complete stop", index, core.MissionAuthority[key])
		}
		core.MissionAuthority[key] = MusicSensorState{Arguments: []uint32{16}}
		if err := initialize(core, scene); err != nil {
			t.Fatal(err)
		}
		if state := core.MissionAuthority[key].(MusicSensorState); !slices.Equal(state.Arguments, []uint32{16}) {
			t.Fatal("replacement constructor reset a retained music word", index, state)
		}
	}
}

func TestLastRitesAVMusicRejectsUnearnedAndUnsupportedChoices(t *testing.T) {
	for _, id := range []string{"music/1", "music/4", "music/16", "music/32", "music/2", "music/8", "music/63"} {
		_, handled, err := lastRitesMusic(game.Command{Type: "encounter.activate", Objective: id}, map[string]any{})
		if !handled || err == nil {
			t.Fatal("unearned/unsupported branch escaped mission policy", id, handled, err)
		}
	}
}
