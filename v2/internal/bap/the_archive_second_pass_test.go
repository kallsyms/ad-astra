package bap

import (
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"testing"
	"testing/synctest"
)

type archiveSecondRepairCase struct {
	ID      string `json:"id"`
	Token   string `json:"token_hex"`
	Voice   int    `json:"voice_index"`
	Records []struct {
		Frame  int
		Time   float64
		Kind   string
		Body   string `json:"inner_body_hex"`
		SHA256 string `json:"body_sha256"`
		Bytes  int    `json:"body_bytes"`
	} `json:"records"`
}

// Native client bodies are immutable. The preceding earned combat and live
// survivors are explicit offline premises, rather than the historical combat
// outcome of those captures. No native server-output or audible parity follows.
func TestTheArchiveSecondPassOriginalRepairsCarryLiveAttackersThroughSelectedWriter(t *testing.T) {
	blob, err := os.ReadFile("testdata/the-archive-native-repairs.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Version int `json:"format_version"`
		Sources []json.RawMessage
		Cases   []archiveSecondRepairCase
	}
	if err := json.Unmarshal(blob, &fixture); err != nil || fixture.Version != 1 || len(fixture.Sources) != 2 || len(fixture.Cases) != 2 {
		t.Fatal("missing original native repair sources", err)
	}
	for index, source := range fixture.Cases {
		t.Run(source.ID, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				earned := archiveAVEarnedCore(t)
				cutoff := earned.runtime.Snapshot().State
				cutoff["scene"] = ""
				trial, send := newArchiveAVServing(t, cutoff, 208)
				send("strike.scene.ready", map[string]any{"id": "vault"})
				send("strike.interaction", map[string]any{"name": "core"})
				archiveAVServingClear(t, trial, send, 1, "")
				if index == 1 {
					send("strike.interaction", map[string]any{"name": "repair-1"})
					archiveAVServingClear(t, trial, send, 2, "")
				}
				beforeMusic := archiveAVWriterState(t, trial, 25)
				if beforeMusic.Marker != 0 || !reflect.DeepEqual(beforeMusic.Arguments, []uint32{2}) {
					t.Fatal("repair premise did not retain the earned low music branch", beforeMusic)
				}
				live := map[StorySensorKey]missionSensorState{}
				for _, group := range theArchiveCohorts[source.ID].Groups {
					key := archiveAVKey(t, theArchiveVault, 1, group.Name)
					live[key] = trial.sessions[1].selectedCore.MissionAuthority[key]
				}
				if index == 1 {
					for _, actor := range theArchiveFixedActors {
						if actor.ID == "vault-vandal-1" || actor.ID == "vault-vandal-2" {
							key := archiveAVKey(t, actor.Registry, 2, actor.Name)
							live[key] = trial.sessions[1].selectedCore.MissionAuthority[key]
						}
					}
				}
				inputNumber := int64(0)
				input := func(row archiveSecondRepairCase) {
					t.Helper()
					inputNumber++
					if len(row.Records) != 2 {
						t.Fatal("original Ghost/held interaction pair lost a frame", row.ID)
					}
					for _, record := range row.Records {
						body := retailPresentationBytes(t, record.Body, record.SHA256, fmt.Sprint(record.Frame))
						if len(body) != record.Bytes || record.Kind != "C12" {
							t.Fatal("original repair input framing changed", record.Frame)
						}
						trial.AdvanceTo(t, trial.originUS+inputNumber*10_000+int64((record.Time-row.Records[0].Time)*1_000_000))
						trial.activity.mu.Lock()
						err := trial.activity.input(trial.ctx, trial.sessions[1], SelectedAccountRequest{
							ServiceToken: trial.sessions[1].serviceToken, Kind: SAIncident, Body: body,
						})
						trial.activity.mu.Unlock()
						if err != nil {
							t.Fatal("original native repair through registered Input", row.ID, record.Frame, err)
						}
					}
				}
				mark := trial.Mark()
				input(fixture.Cases[1-index])
				if trial.activity.game.Snapshot().State["phase"] != source.ID {
					t.Fatal("other repair's original token advanced this repair")
				}
				trial.AssertNone(t, mark, StorySensorKey{theArchiveNarrative, 5, 15}, StorySensorKey{theArchiveNarrative, 5, 17})
				mark = trial.Mark()
				input(source)
				state := trial.activity.game.Snapshot().State
				if state["phase"] != "defend" || state["defenseWave"] != float64(index+2) {
					t.Fatal("original held repair did not advance its earned defense", source.ID, state["phase"], state["defenseWave"])
				}
				archiveAVActive(t, trial, mark, source.Voice)
				for key, before := range live {
					after := trial.sessions[1].selectedCore.MissionAuthority[key]
					switch old := before.(type) {
					case SquadSensorState:
						current := after.(SquadSensorState)
						if !reflect.DeepEqual(old.Generation, current.Generation) || !reflect.DeepEqual(old.SpawnSeed, current.SpawnSeed) ||
							!reflect.DeepEqual(old.DesiredMemberCounts, current.DesiredMemberCounts) {
							t.Fatal("native repair changed surviving squad allocation", key, old, current)
						}
					case ActorSensorState:
						current := after.(ActorSensorState)
						if !current.Enabled || !reflect.DeepEqual(old.Generation, current.Generation) {
							t.Fatal("native repair recreated or retired a living fixed Vandal", key, old, current)
						}
					default:
						t.Fatal("repair premise lacks a published attacker", key, before)
					}
				}
				if after := archiveAVWriterState(t, trial, 25); !equalRetailPresentationState(beforeMusic, after, true) {
					t.Fatal("repair skipped later final-cohort music or restarted playback", beforeMusic, after)
				}
				trial.AssertNone(t, mark, StorySensorKey{theArchiveNarrative, 5, 12}, StorySensorKey{theArchiveNarrative, 5, 13}, StorySensorKey{theArchiveNarrative, 5, 19})
				mark = trial.Mark()
				input(source)
				trial.AssertNone(t, mark, StorySensorKey{theArchiveNarrative, 5, source.Voice})
				writer, err := json.Marshal(map[string]any{
					"sequences": trial.Observations(), "populations": trial.PopulationObservations(),
				})
				if err != nil {
					t.Fatal(err)
				}
				t.Logf("D1_ARCHIVE_SECOND_PASS_WRITER_JSON=%s", writer)
				t.Logf("original native %s token=%s preserved %d live squad/actor owners, music tick=%d and delayed final branch", source.ID, source.Token, len(live), beforeMusic.StartTick)
			})
		})
	}
}
