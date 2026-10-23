package game_test

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

type nexusAudioHarness struct {
	t       *testing.T
	runtime *game.Instance
	store   *definitionStore
	serial  int
}

func newNexusAudioHarness(t *testing.T) *nexusAudioHarness {
	t.Helper()
	h := &nexusAudioHarness{t: t, store: &definitionStore{}}
	h.reopen()
	h.send("activity.ready", nil)
	return h
}

func (h *nexusAudioHarness) reopen() {
	h.t.Helper()
	var err error
	h.runtime, err = game.OpenDefinition(h.t.Context(), h.t.Name(), "guardian", game.NexusDefinition(), h.store)
	if err != nil {
		h.t.Fatal(err)
	}
}

func (h *nexusAudioHarness) send(kind string, data map[string]any) {
	h.t.Helper()
	h.serial++
	if data == nil {
		data = map[string]any{}
	}
	state := h.runtime.Snapshot().State
	for key, stateKey := range map[string]string{"scene": "scene", "epoch": "sceneEpoch", "observationEpoch": "observationEpoch"} {
		if _, supplied := data[key]; !supplied {
			data[key] = state[stateKey]
		}
	}
	if err := h.runtime.Dispatch(h.t.Context(), game.Event{ID: fmt.Sprint(h.serial), Type: kind, Data: data}); err != nil {
		h.t.Fatal(err)
	}
}

func (h *nexusAudioHarness) scene(name string) {
	h.send("strike.scene.ready", map[string]any{"id": name})
}

func (h *nexusAudioHarness) clear(name string) {
	h.send("strike.squad", map[string]any{"name": name, "sequence": h.serial + 1,
		"generation": 1, "authorityGeneration": 1, "quota": []int{1}, "consumedByTemplate": []int{1}})
}

func (h *nexusAudioHarness) cueCount(name string) int {
	h.t.Helper()
	count := 0
	for _, command := range h.runtime.Snapshot().Pending {
		if command.Type == "encounter.activate" && command.Objective == "presentation/"+name {
			count++
		}
	}
	return count
}

func TestNexusAudioApproachRequiresEarnedTravelAndOwnedOverlookEvent(t *testing.T) {
	h := newNexusAudioHarness(t)
	h.scene("dig_site")
	if h.cueCount("dig-site") != 0 {
		t.Fatal("unearned Dig Site arrival issued the approach cue")
	}
	h.scene("engineering")
	h.send("strike.trigger", map[string]any{"name": "overlook"})
	for i := 1; i <= 2; i++ {
		h.clear(fmt.Sprintf("servitor_%d", i))
	}
	if h.cueCount("dig-site") != 0 || h.cueCount("overlook") != 0 {
		t.Fatal("approach narration preceded its earned boundary")
	}
	h.clear("servitor_3")
	h.scene("dig_site")
	if h.cueCount("dig-site") != 1 {
		t.Fatal("first earned Dig Site admission omitted the source-joined cue")
	}
	h.scene("engineering")
	h.scene("dig_site")
	if h.cueCount("dig-site") != 1 {
		t.Fatal("restoring earned travel repeated the earlier narration")
	}
	h.scene("ruins")
	if h.cueCount("overlook") != 0 {
		t.Fatal("arena scene admission substituted for the authored player trigger")
	}
	h.send("strike.trigger", map[string]any{"name": "overlook", "epoch": -1})
	h.send("strike.trigger", map[string]any{"name": "another-trigger"})
	if h.cueCount("overlook") != 0 {
		t.Fatal("stale or unrelated trigger issued the overlook cue")
	}
	h.send("strike.trigger", map[string]any{"name": "overlook"})
	h.send("strike.trigger", map[string]any{"name": "overlook"})
	if h.cueCount("overlook") != 1 {
		t.Fatal("owned overlook trigger was omitted or repeated")
	}
	for i := 1; i <= 6; i++ {
		h.clear(fmt.Sprintf("guard_%d", i))
	}
	h.send("strike.trigger", map[string]any{"name": "overlook"})
	if h.cueCount("boss-open") != 1 || h.cueCount("overlook") != 1 || h.runtime.Snapshot().State["phase"] != "boss" {
		t.Fatal("new approach narration changed the earned boss gate or replayed late")
	}
}

func TestNexusAudioIntentSurvivesReopenAndCheckpointRetry(t *testing.T) {
	h := newNexusAudioHarness(t)
	h.scene("engineering")
	for i := 1; i <= 3; i++ {
		h.clear(fmt.Sprintf("servitor_%d", i))
	}
	h.reopen()
	h.send("strike.observation.restarted", nil)
	h.scene("dig_site")
	h.scene("ruins")
	h.send("strike.trigger", map[string]any{"name": "overlook"})
	h.reopen()
	h.send("strike.observation.restarted", nil)
	h.send("combat.report", map[string]any{"kind": "death", "checkpointWipe": true})
	state := h.runtime.Snapshot().State
	h.send("strike.checkpoint.retry", map[string]any{"epoch": state["sceneEpoch"].(float64) + 1})
	h.send("strike.trigger", map[string]any{"name": "overlook"})
	if h.cueCount("dig-site") != 1 || h.cueCount("overlook") != 1 {
		t.Fatal("durable reopen or retry lost once-only presentation intent")
	}
	if state := h.runtime.Snapshot().State; state["engineeringComplete"] != true || state["phase"] != "guards" {
		t.Fatal("presentation changed checkpoint reconstruction or earlier earned progress", state)
	}
}

func TestNexusAudioLegacyEarnedTravelDoesNotInventApproachHistory(t *testing.T) {
	h := newNexusAudioHarness(t)
	h.scene("engineering")
	for i := 1; i <= 3; i++ {
		h.clear(fmt.Sprintf("servitor_%d", i))
	}
	// This explicitly models an older saved state lacking the new optional
	// pending intent; no earlier audio observation is manufactured for it.
	saved := h.runtime.Snapshot()
	delete(saved.State, "presentationDigSitePending")
	data, err := json.Marshal(saved)
	if err != nil {
		t.Fatal(err)
	}
	h.store.state = data
	h.reopen()
	h.scene("dig_site")
	if h.cueCount("dig-site") != 0 || h.runtime.Snapshot().State["engineeringComplete"] != true {
		t.Fatal("legacy earned travel gained an invented historical cue or lost its gate")
	}
}
