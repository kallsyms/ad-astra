package game_test

import (
	"encoding/json"
	"testing"
)

func TestWintersRunMusicIntroDoesNotInventLegacyStartup(t *testing.T) {
	h := newWintersAudioHarness(t)
	saved := h.runtime.Snapshot()
	delete(saved.State, "musicIntroPending")
	data, err := json.Marshal(saved)
	if err != nil {
		t.Fatal(err)
	}
	h.store.state = data
	h.reopen()
	h.send("activity.ready", nil)
	h.scene("headlands")
	h.scene("ember_caves")
	h.send("strike.observation.restarted", nil)
	for _, command := range h.runtime.Snapshot().Pending {
		if command.Type == "encounter.activate" && command.Objective == "music_intro" {
			t.Fatal("an older ready snapshot gained a historical opening cue")
		}
	}
	if h.runtime.Snapshot().State["phase"] != "approach" {
		t.Fatal("legacy intro policy changed the approach objective")
	}
}
