package bap

import (
	"bytes"
	"context"
	"errors"
	"io"
	"testing"
	"time"
)

func TestCrotaRetirementPublishesOneNewGenerationWithoutReplenishment(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	core := &selectedAccountCore{Catalog: "crotas-end"}
	spawn := missionPopulationCommands(crotasEndFinaleRegistry, missionPopulation{"sq_knights_red_center", 1, 4, 2, 0})[0]
	key, err := spawn.sensorKey(core.Catalog)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := core.applyMissionSensorCommand(key, spawn.State, spawn.Restart, 1); err != nil {
		t.Fatal(err)
	}
	prior := *core.MissionAuthority[key].(SquadSensorState).Generation
	conn := &storyPartialWriteConn{fail: true}
	a := &activityInstance{kind: "crotas-end"}
	s := &Session{selectedCore: core, selectedCoreOwned: true, activity: a, restorationSocket: 1,
		outbound: make(chan outboundBatch, 1), conn: conn, cryptoReady: true,
		crypto: newSessionCryptoFromPlaintext(sessionPlaintext())}
	a.sockets[0] = s
	commands := missionPopulationCommands(crotasEndFinaleRegistry, missionPopulation{Name: "sq_knights_red_center"})
	done := make(chan error, 1)
	project := func() { done <- a.projectStoryCommands(ctx, "retire-swordbearer", commands) }
	go project()
	failed := nextStoryBatch(t, ctx, s)
	if err := finishStoryBatch(s, failed); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("expected transport failure", err)
	}
	if err := <-done; !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	assertRetired := func() {
		t.Helper()
		state := core.MissionAuthority[key].(SquadSensorState)
		if state.Generation == nil || *state.Generation != prior+1 || state.Unknown74 != 0 {
			t.Fatal("clear did not retain one native cohort-disposal generation")
		}
		if state.DesiredMemberCounts == nil || len(*state.DesiredMemberCounts) != 1 || (*state.DesiredMemberCounts)[0] != 0 {
			t.Fatal("retirement retained positive replenishment demand")
		}
	}
	assertRetired()
	conn.fail = false
	go project()
	retry := nextStoryBatch(t, ctx, s)
	if len(retry.messages) != len(failed.messages) || !bytes.Equal(retry.messages[0].payload, failed.messages[0].payload) {
		t.Fatal("retry changed the committed retirement authority")
	}
	if err := finishStoryBatch(s, retry); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if err := a.projectStoryCommands(ctx, "retire-swordbearer", commands); err != nil {
		t.Fatal(err)
	}
	assertRetired()
	if len(s.outbound) != 0 || conn.writes != 2 {
		t.Fatal("duplicate retirement published another generation")
	}
}
