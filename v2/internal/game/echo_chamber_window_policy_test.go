package game_test

import (
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestEchoBoundScriptUsesSharedWindowDuration(t *testing.T) {
	trial := newEchoWindowTrial(t)
	state := trial.instance.Snapshot().State
	if got := int64(state["bossWindowDeadline"].(float64)) - trial.now; got != game.EchoChamberBossWindowDurationMillis {
		t.Fatal("actual bound script deadline differs from its shared policy", got)
	}
	trial.timer(state, trial.now+game.EchoChamberBossWindowDurationMillis-1)
	if trial.instance.Snapshot().State["bossWindowOpen"] != true {
		t.Fatal("shared window closed before its deadline")
	}
	trial.timer(state, trial.now+game.EchoChamberBossWindowDurationMillis)
	if trial.instance.Snapshot().State["bossWindowOpen"] != false {
		t.Fatal("shared window remained open at its deadline")
	}
}

func TestEchoBoundWindowRejectsUnsafeDeadline(t *testing.T) {
	trial := newEchoBossTrial(t)
	const maxSafeInteger = int64(1<<53 - 1)
	trial.now = maxSafeInteger - game.EchoChamberBossWindowDurationMillis + 1
	trial.deposit("boss_deposit_0", 2, 2)
	if state := trial.instance.Snapshot().State; state["bossCycle"] != float64(0) || state["bossWindowOpen"] != false {
		t.Fatal("overflowing deadline accepted a combat delivery", state)
	}
	trial.now--
	trial.deposit("boss_deposit_0", 2, 2)
	if state := trial.instance.Snapshot().State; state["bossCycle"] != float64(1) ||
		state["bossWindowDeadline"] != float64(maxSafeInteger) {
		t.Fatal("largest safe shared deadline rejected a valid delivery", state)
	}
}
