package bap

import (
	"context"
	"testing"
	"testing/synctest"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// A fireteam member's request may arm the shared mission deadline and then
// disconnect. The deadline still belongs to the activity and must fire while
// its required primary stream remains connected.
func TestMissionDeadlineOutlivesTheConnectionThatArmedIt(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		missionDeadlineOutlivesArmingConnection(t)
	})
}

func missionDeadlineOutlivesArmingConnection(t *testing.T) {
	definition := game.Definition{Activity: "deadline-test", Source: `(function(ctx) {
		ctx.on("deadline.elapsed", function() { ctx.state.elapsed = true; });
	})`}
	runtime, err := game.OpenDefinition(t.Context(), t.Name(), "host/character", definition, nil)
	if err != nil {
		t.Fatal(err)
	}
	a := &activityInstance{kind: "deadline-test", game: runtime}
	a.sockets[0] = &Session{id: "host"}
	guestRequest, guestDisconnected := context.WithCancel(context.Background())
	a.mu.Lock()
	a.scheduleMissionDeadline(guestRequest, &missionDeadline{
		At: time.Now().Add(50 * time.Millisecond).UnixMilli(), RequiredStreams: []int{0},
		Event: game.Event{ID: "deadline/1", Type: "deadline.elapsed"},
	}, func(context.Context) {})
	a.mu.Unlock()
	guestDisconnected()
	time.Sleep(time.Second)
	synctest.Wait()
	if runtime.Snapshot().State["elapsed"] != true {
		t.Fatal("deadline was dropped with the connection that armed it")
	}
}
