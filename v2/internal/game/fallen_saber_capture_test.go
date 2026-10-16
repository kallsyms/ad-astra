package game_test

import (
	"maps"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func saberCaptureReport(sequence, generation, revision, owner, at int) map[string]any {
	return map[string]any{"name": "warsat_ghost", "sequence": sequence,
		"generation": generation, "authorityGeneration": generation, "hasLiveEntity": true,
		"atUnixMilli": at, "resourceJoin": "0000000000000003",
		"capture": map[string]any{"revision": revision, "resetRevision": 2*revision + 1,
			"holdReset": false, "ownerResetRevision": 0, "ownerTeam": owner, "playerTeam": 0}}
}

func earnSaberCapture(send func(string, map[string]any)) {
	baseline := saberCaptureReport(2, 2, 1, -1, 2000)
	baseline["capture"].(map[string]any)["fractionLowerBound"] = 1
	send("strike.object", baseline)
	send("strike.object", saberCaptureReport(3, 2, 1, 0, 181000))
}

func saberCaptureTrial(t *testing.T) (*game.Instance, func(string, map[string]any)) {
	t.Helper()
	runtime, send := authoredMissionTrial(t, game.FallenSaberDefinition())
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "warsat"})
	send("strike.object", map[string]any{"name": "warsat_ghost", "sequence": 1, "atUnixMilli": 1000,
		"generation": 2, "authorityGeneration": 2, "authorityInteractionRevision": 1,
		"authorityInteractionActive": false, "interactionRevision": 1, "interactionActive": true})
	send("strike.monitor", map[string]any{"name": "warsat_ring", "sequence": 1, "count": 1, "atUnixMilli": 1000})
	return runtime, send
}

func TestFallenSaberCaptureOwnerTerminalCompletesBeforeDeadline(t *testing.T) {
	runtime, send := saberCaptureTrial(t)
	endpoint := saberCaptureReport(2, 2, 1, -1, 2000)
	endpoint["capture"].(map[string]any)["fractionLowerBound"] = 1
	endpoint["capture"].(map[string]any)["fractionCode"] = 15
	send("strike.object", endpoint)
	if runtime.Snapshot().State["warsatComplete"] != false {
		t.Fatal("fraction endpoint granted success")
	}
	// Native terminal can omit fraction or return fraction zero. Owner transfer,
	// following the current nonlocal baseline, is the completion witness.
	terminal := saberCaptureReport(3, 2, 1, 0, 181000)
	terminal["capture"].(map[string]any)["fractionCode"] = 0
	send("strike.object", terminal)
	send("strike.object", terminal)
	state := runtime.Snapshot().State
	if state["phase"] != "shore_scan" || state["warsatComplete"] != true || state["downloadMilliseconds"] != float64(180000) {
		t.Fatal("native capture did not advance with time remaining", state)
	}
	completions := 0
	for _, command := range runtime.Snapshot().Pending {
		if command.Type == "objective.complete" && command.Objective == "warsat" {
			completions++
		}
		if command.Type == "activity.complete" || command.Type == "strike.quest.credit" {
			t.Fatal("capture granted strike rewards")
		}
	}
	if completions != 1 {
		t.Fatal("capture completion repeated", completions)
	}
}

func TestFallenSaberMaximumExpiryRetriesWithoutCaptureSuccess(t *testing.T) {
	runtime, send := saberCaptureTrial(t)
	send("strike.download.elapsed", map[string]any{"deadline": 2000, "atUnixMilli": 206000})
	state := runtime.Snapshot().State
	if state["phase"] != "warsat_await_ghost" || state["warsatComplete"] != false ||
		state["warsatRevision"] != float64(2) || state["downloadMilliseconds"] != float64(0) {
		t.Fatal("maximum expiry granted success or stranded defense", state)
	}
	send("strike.object", saberCaptureReport(2, 2, 1, 0, 206001))
	if runtime.Snapshot().State["phase"] != "warsat_await_ghost" {
		t.Fatal("old terminal crossed retry")
	}
	send("strike.object", map[string]any{"name": "warsat_ghost", "sequence": 3, "atUnixMilli": 207000,
		"generation": 2, "authorityGeneration": 2, "authorityInteractionRevision": 2,
		"authorityInteractionActive": false, "interactionRevision": 2, "interactionActive": true})
	if state := runtime.Snapshot().State; state["warsatOccupied"] != true || state["downloadSample"] != float64(207000) {
		t.Fatal("unchanged positive ring witness failed to start the retry clock", state)
	}
	send("strike.object", saberCaptureReport(4, 2, 2, -1, 208000))
	send("strike.object", saberCaptureReport(5, 2, 2, 0, 209000))
	if runtime.Snapshot().State["phase"] != "shore_scan" {
		t.Fatal("fresh ordinary attempt could not recover")
	}
}

func TestFallenSaberCapturePreservesFirstTerminalReceipt(t *testing.T) {
	runtime, send := saberCaptureTrial(t)
	send("strike.object", saberCaptureReport(2, 2, 1, 0, 2000))
	if runtime.Snapshot().State["warsatComplete"] != false {
		t.Fatal("first local owner completed without a baseline")
	}
	send("strike.object", saberCaptureReport(3, 2, 1, -1, 3000))
	send("strike.object", saberCaptureReport(4, 2, 1, 0, 5000))
	send("strike.object", saberCaptureReport(5, 2, 1, 0, 300000))
	state := runtime.Snapshot().State
	terminal, present := state["warsatCaptureTerminal"].(map[string]any)
	if !present || terminal["atUnixMilli"] != float64(5000) || terminal["sequence"] != float64(4) || state["downloadMilliseconds"] != float64(4000) {
		t.Fatal("later local report replaced the first native terminal receipt", state)
	}
}

func TestFallenSaberUnfinishedCaptureReentryRequiresFreshGhostAndOwnerBaseline(t *testing.T) {
	runtime, send := saberCaptureTrial(t)
	send("strike.object", saberCaptureReport(2, 2, 1, -1, 2000))
	old := maps.Clone(runtime.Snapshot().State)
	send("strike.scene.ready", map[string]any{"id": "route-11"})
	send("strike.scene.ready", map[string]any{"id": "warsat"})
	state := runtime.Snapshot().State
	if state["phase"] != "warsat_await_ghost" || state["warsatRevision"] != float64(2) || state["warsatComplete"] != false {
		t.Fatal("reentered capture retained a vanished receiver or skipped Ghost", state)
	}
	stale := saberCaptureReport(3, 2, 1, 0, 3000)
	stale["epoch"], stale["observationEpoch"] = old["sceneEpoch"], old["observationEpoch"]
	send("strike.object", stale)
	send("strike.object", map[string]any{"name": "warsat_ghost", "sequence": 1, "atUnixMilli": 4000,
		"generation": 3, "authorityGeneration": 3, "authorityInteractionRevision": 2,
		"authorityInteractionActive": false, "interactionRevision": 2, "interactionActive": true})
	send("strike.object", saberCaptureReport(2, 3, 2, 0, 5000))
	if runtime.Snapshot().State["warsatComplete"] != false {
		t.Fatal("reentry inherited earlier owner baseline")
	}
	send("strike.object", saberCaptureReport(3, 3, 2, -1, 6000))
	send("strike.object", saberCaptureReport(4, 3, 2, 0, 7000))
	if runtime.Snapshot().State["phase"] != "shore_scan" {
		t.Fatal("fresh reentry receiver failed to complete")
	}
}

func TestFallenSaberCaptureRequiresCurrentBaselineAndScope(t *testing.T) {
	for _, name := range []string{"first-local", "held", "old-reset", "owner-reset", "wrong-revision", "wrong-generation", "old-scene", "old-observation", "new-join", "new-team", "duplicate-sequence", "reconnect", "missing-capture"} {
		t.Run(name, func(t *testing.T) {
			runtime, send := saberCaptureTrial(t)
			if name != "first-local" {
				send("strike.object", saberCaptureReport(2, 2, 1, -1, 2000))
			}
			terminal := saberCaptureReport(3, 2, 1, 0, 5000)
			capture := terminal["capture"].(map[string]any)
			switch name {
			case "held":
				capture["holdReset"] = true
			case "old-reset":
				capture["resetRevision"] = 1
			case "owner-reset":
				capture["ownerResetRevision"] = 1
			case "wrong-revision":
				capture["revision"] = 2
			case "wrong-generation":
				terminal["generation"], terminal["authorityGeneration"] = 3, 3
			case "old-scene":
				terminal["scene"] = "bunker"
			case "old-observation":
				terminal["observationEpoch"] = -1
			case "new-join":
				terminal["resourceJoin"] = "0000000000000004"
			case "new-team":
				capture["playerTeam"], capture["ownerTeam"] = 1, 1
			case "duplicate-sequence":
				terminal["sequence"] = 2
			case "reconnect":
				send("strike.observation.restarted", nil)
			case "missing-capture":
				delete(terminal, "capture")
			}
			send("strike.object", maps.Clone(terminal))
			if runtime.Snapshot().State["warsatComplete"] != false {
				t.Fatal("unqualified terminal granted success", name)
			}
		})
	}
}
