package bap

import (
	"encoding/json"
	"os"
	"testing"
)

// The descriptor identities and configuration columns are excerpts of the
// installed definition, independent of the server's common counter positions.
func crotasKillsColumn(t *testing.T) int {
	t.Helper()
	raw, err := os.ReadFile("testdata/crotas_end_scoreboard.json")
	if err != nil {
		t.Fatal(err)
	}
	var layout struct {
		Descriptors []struct {
			Index     int
			LabelHash string `json:"label_hash"`
			Label     string
		}
		Configs []struct {
			Key     string
			Columns []int
		}
	}
	if err := json.Unmarshal(raw, &layout); err != nil {
		t.Fatal(err)
	}
	if len(layout.Descriptors) != 15 {
		t.Fatal("missing installed raid descriptor vector")
	}
	for _, descriptor := range layout.Descriptors {
		if descriptor.LabelHash != "232708fc" || descriptor.Label != "Kills" {
			continue
		}
		for _, config := range layout.Configs {
			if config.Key == "811c9dc5" && len(config.Columns) == 1 && config.Columns[0] == descriptor.Index {
				return descriptor.Index
			}
		}
	}
	t.Fatal("default raid configuration does not expose installed Kills")
	return -1
}

func assertCrotasCounters(t *testing.T, board ActivityScoreboard, kills ...float32) {
	t.Helper()
	column := crotasKillsColumn(t)
	if board.Players == nil || len(*board.Players) != len(kills) {
		t.Fatal("wrong scoreboard player count")
	}
	for playerIndex, player := range *board.Players {
		if player.Statistics == nil || len(*player.Statistics) != 23 {
			t.Fatal("lost common wire vector capacity")
		}
		for index, value := range *player.Statistics {
			want := float32(0)
			if index == column {
				want = kills[playerIndex]
			}
			if value == nil {
				t.Fatalf("player%d descriptor%d absent, want%g", playerIndex, index, want)
			}
			if *value != want {
				t.Fatalf("player%d descriptor%d got%g want%g", playerIndex, index, *value, want)
			}
		}
	}
}

func TestCrotasStatsProjectionUsesInstalledColumns(t *testing.T) {
	t.Parallel()
	definition, err := missionCheckpointDefinition("crotas-end", "abyss", "abyss")
	if err != nil {
		t.Fatal(err)
	}
	key := StorySensorKey{definition.Admission.Registry, 15, definition.Admission.Scoreboard}
	core := &selectedAccountCore{Catalog: "crotas-end", Admission: &definition.Admission,
		MissionAuthority: map[StorySensorKey]missionSensorState{}}
	core.Join.Identity.CharacterKey = 0x20000000abcdef01
	world := uint64(73)
	rewards := []missionRewardItem{{}}
	priorPlayers := []ActivityScoreboardPlayer{{CharacterKey: &core.Join.Identity.CharacterKey, Rewards: &rewards}}
	core.MissionAuthority[key] = ActivityScoreboard{Players: &priorPlayers,
		ClockReference: &ActivityClockReference{WorldID: &world, Ticks: 123}}
	s := &Session{selectedCore: core, outbound: make(chan outboundBatch, 4)}
	a := &activityInstance{kind: "crotas-end"}
	a.sockets[0] = s
	go func() {
		for {
			select {
			case batch := <-s.outbound:
				batch.done <- nil
			case <-t.Context().Done():
				return
			}
		}
	}()
	stats := missionStats{Kills: 9, Precision: 3, Primary: 4, Deaths: 2}
	if err := a.projectMissionStatsState(t.Context(), stats); err != nil {
		t.Fatal(err)
	}
	board := core.MissionAuthority[key].(ActivityScoreboard)
	assertCrotasCounters(t, board, 9)
	if board.ClockReference.Ticks != 123 || *board.ClockReference.WorldID != world || (*board.Players)[0].Rewards != &rewards {
		t.Fatal("layout projection changed retained clock or rewards")
	}

	// Completion reasserts the same participant projection before its award.
	// Exercise that actual keyed group path with independent personal counters.
	a.owner = "host"
	core.Join.Identity.CharacterKey = 10
	peer := &activityInstance{owner: "guest", kind: "crotas-end"}
	peerCore := &selectedAccountCore{}
	peerCore.Join.Identity.CharacterKey = 20
	peer.sockets[0] = &Session{selectedCore: peerCore}
	group := &missionGroup{participants: []*activityInstance{a, peer},
		mains: map[*activityInstance]*Session{}, admitted: map[*activityInstance]bool{a: true, peer: true}}
	a.group, peer.group = group, group
	state := map[string]any{"participantStats": map[string]missionStats{
		"host": stats, "guest": {Kills: 5, Primary: 2, Deaths: 1},
	}}
	if err := a.projectParticipantMissionStats(t.Context(), state); err != nil {
		t.Fatal(err)
	}
	board = core.MissionAuthority[key].(ActivityScoreboard)
	assertCrotasCounters(t, board, 9, 5)
	if *(*board.Players)[0].CharacterKey != 10 || *(*board.Players)[1].CharacterKey != 20 {
		t.Fatal("layout projection changed group identities")
	}
}

func TestCrotasCheckpointStatisticsUseInstalledColumns(t *testing.T) {
	t.Parallel()
	definition, err := missionCheckpointDefinition("crotas-end", "abyss", "abyss")
	if err != nil {
		t.Fatal(err)
	}
	rows, err := checkpointPlayerRecords(definition.Admission, 0x20000000abcdef01,
		missionStats{Kills: 17, Precision: 3, Primary: 6, Deaths: 2}, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range rows {
		if row.Key.Variant != 15 {
			continue
		}
		board, reset, err := parseActivityScoreboard(row.initialSensorRecord)
		if err != nil || !reset {
			t.Fatal("invalid checkpoint scoreboard", err)
		}
		assertCrotasCounters(t, board, 17)
		return
	}
	t.Fatal("checkpoint omitted scoreboard")
}

func TestMissionStatisticLayoutScopeAndSparseClear(t *testing.T) {
	t.Parallel()
	stats := missionStats{Kills: 8, Primary: 3, Precision: 2, Deaths: 1}
	common, err := missionScoreboard(123, stats, false)
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []StorySensorKey{activityScoreboardKey, {crotasEndCommonRegistry, 15, 1}, {crotasEndCommonRegistry, 12, 0}} {
		board, err := missionScoreboardForSensor(key, common)
		if err != nil || board.Players != common.Players {
			t.Fatal("raid layout changed an unrelated recipient", key, err)
		}
	}
	key := StorySensorKey{crotasEndCommonRegistry, 15, 0}
	raid, err := missionScoreboardForSensor(key, common)
	if err != nil {
		t.Fatal(err)
	}
	values := *(*raid.Players)[0].Statistics
	if *(*(*common.Players)[0].Statistics)[0] != 8 {
		t.Fatal("layout projection mutated source counters")
	}
	for slot, value := range values {
		original := (*(*common.Players)[0].Statistics)[slot]
		if slot == crotasKillsColumn(t) {
			if value == nil || *value != 8 {
				t.Fatal("sparse raid update lost known kills")
			}
		} else if original != nil {
			if value == nil || *value != 0 {
				t.Fatal("sparse update retained an unrelated common counter", slot)
			}
		} else if value != nil {
			t.Fatal("sparse update invented an unsupported raid value", slot)
		}
	}
	// The actual standalone sensor builder must use the same recipient policy.
	body, err := buildMissionStatsSensorState(key, stats, true)
	if err != nil {
		t.Fatal(err)
	}
	records, err := readInitialSensorRecords(body)
	if err != nil {
		t.Fatal(err)
	}
	board, reset, err := parseActivityScoreboard(records[key])
	if err != nil || reset {
		t.Fatal("invalid projected counter delta", err)
	}
	assertCrotasCounters(t, board, 8)
	zero, err := missionScoreboard(123, missionStats{}, true)
	if err != nil {
		t.Fatal(err)
	}
	zero, err = missionScoreboardForSensor(key, zero)
	if err != nil {
		t.Fatal(err)
	}
	assertCrotasCounters(t, zero, 0)
	short := []*float32{resourcePointer(float32(1))}
	malformed := ActivityScoreboard{Players: resourcePointer([]ActivityScoreboardPlayer{{Statistics: &short}})}
	if _, err := missionScoreboardForSensor(key, malformed); err == nil {
		t.Fatal("accepted a non-common input vector")
	}
}
