package bap

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"testing"
)

func capturedCrotasEntranceDeath(t *testing.T, primary *Session) SelectedAccountRequest {
	t.Helper()
	raw, err := os.ReadFile("testdata/crota-entrance-personal-death023.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		BodyHex string `json:"body_hex"`
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	body, err := hex.DecodeString(fixture.BodyHex)
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(body)) != "f6b19070cb525f426b2837a6309621b4159912457552d6b9c10f5455a07306a7" {
		t.Fatal("original owned Crota rocket-death body changed", err)
	}
	incident, err := DecodeStoryIncident(body)
	if err != nil {
		t.Fatal(err)
	}
	if kind, serial, _ := classifyMissionCombat(incident); kind != "death" || serial != "7957b5e6" {
		t.Fatal("original incident is not the retained ordinary death", kind, serial)
	}
	return NewSelectedAccountRequest(primary.serviceToken, SAIncident, body, 0)
}

// The original023 self-rocket was followed by a frame-handler error and a new
// activity connection. Replay its unmodified C12 through the normal handler;
// a valid personal death in the entrance must not attempt an encounter wipe.
func TestCrotasActualEntranceDeathKeepsPersonalRespawn(t *testing.T) {
	trial := newRetailPresentationTrial(t, retailPresentationOptions{
		Kind: "crotas-end", Selection: crotasEndActivity,
		Scenes: map[int]int32{1: 16}, OwnerCharacterKey: 0x2000000011f35ec8,
	})
	activity, primary := trial.activity, trial.sessions[1]
	if !activity.checkpointSolo(primary) || activity.game.Snapshot().State["interrupted"] != false {
		t.Fatal("regression requires the actual admitted solo, uninterrupted entrance")
	}
	core := primary.selectedCore
	before := activity.game.Snapshot()
	request := capturedCrotasEntranceDeath(t, primary)
	if err := primary.handleGeneratedStory(trial.ctx, request); err != nil {
		t.Fatal("ordinary owned entrance death rejected", err)
	}
	after := activity.game.Snapshot()
	stats := after.State["stats"].(map[string]any)
	if stats["deaths"] != float64(1) || stats["kills"] != float64(0) ||
		after.State["phase"] != "hellmouth-descent" || after.State["scene"] != before.State["scene"] ||
		after.State["sceneEpoch"] != before.State["sceneEpoch"] || after.State["interrupted"] != false ||
		after.State["checkpointRequired"] != false {
		t.Fatal("personal death changed the earned encounter or lost its statistic", after.State)
	}
	if activity.checkpoint.state != nil || primary.closed.Load() || primary.selectedCore != core ||
		primary.activity != activity || activity.sockets[0] != primary {
		t.Fatal("personal death armed a checkpoint or retired the owned admission")
	}
	if err := primary.handleGeneratedStory(trial.ctx, request); err != nil {
		t.Fatal("duplicate original death rejected", err)
	}
	if activity.game.Snapshot().Revision != after.Revision {
		t.Fatal("duplicate original death changed the journal")
	}
}

// This unit cutoff changes only the starting encounter. The same native death
// must retain the real script's interrupted-Abyss checkpoint behavior.
func TestCrotasActualInterruptedDeathStillArmsCheckpoint(t *testing.T) {
	trial := newRetailPresentationTrial(t, retailPresentationOptions{
		Kind: "crotas-end", Selection: crotasEndActivity,
		Scenes: map[int]int32{1: 0}, OwnerCharacterKey: 0x2000000011f35ec8,
		CutoffState:    map[string]any{"phase": "abyss", "scene": "abyss", "sceneEpoch": float64(2)},
		CutoffEvidence: []string{"unit starting encounter; original023 C12 body remains unchanged"},
	})
	activity, primary := trial.activity, trial.sessions[1]
	// The single admitted native simulator owns this unit fixture's Current0.
	wire := primary.restorationWire()
	wire.sensorOwner = 41
	wire.sensorOwners[0] = bubbleSensorOwner{owner: 41, enabled: true, generation: 1}
	if !activity.checkpointSolo(primary) {
		t.Fatal("positive control lacks the admitted solo participant")
	}
	t.Cleanup(func() {
		activity.mu.Lock()
		defer activity.mu.Unlock()
		activity.checkpoint.cancel()
	})
	if err := primary.handleGeneratedStory(trial.ctx, capturedCrotasEntranceDeath(t, primary)); err != nil {
		t.Fatal("real interrupted-death path failed", err)
	}
	state := activity.game.Snapshot().State
	if state["interrupted"] != true || state["stats"].(map[string]any)["deaths"] != float64(1) ||
		activity.checkpoint.state == nil || !activity.checkpoint.countdownPublished {
		t.Fatal("interrupted encounter did not retain its normal checkpoint countdown", state)
	}
}
