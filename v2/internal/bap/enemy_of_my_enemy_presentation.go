package bap

import (
	"fmt"
	"strings"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

const enemyOfMyEnemyNarrative uint32 = 0x9368148a

var enemyOfMyEnemySequenceNames = []string{
	"_seq_boots_on_ground", "_seq_approach_cabal_ship", "_seq_cabal_falling_back", "_seq_enter_cabal_ship",
	"_seq_discover_cabal_terminal", "_seq_scan_cabal_terminal", "_seq_see_rocksteady",
	"_seq_get_to_rupture_first_time", "_seq_trigger_volume_near_first_statue",
	"_seq_scan_statue_1", "_seq_scan_statue_2", "_seq_scan_statue_3", "_seq_scan_statue_final_complete", "_seq_approach_rupture",
	"_seq_thrall_spilling_out", "_seq_forget_about_thrall", "_seq_rupture_repels_players",
	"_seq_taken_boss_spawns", "_seq_taken_boss_defeated",
}

// The installed mission's event-named F5 controllers own complete authored
// sequences, including their internal dialogue delays. Only the corresponding
// earned arrival, volume, scan or encounter edge starts one; objective
// restoration is not a new edge. Raw source spans are retained in
// testdata/enemy-of-my-enemy-av-source.json. Reminders, Ta'aun and rupture animation
// producers remain separate until their actual event/actor joins are recovered.
func enemyOfMyEnemyPresentation(command game.Command, state map[string]any) ([]storySensorCommand, bool, error) {
	if command.Type != "encounter.activate" || !strings.HasPrefix(command.Objective, "presentation/") {
		return nil, false, nil
	}
	name, earned := "", false
	switch command.Objective {
	case "presentation/boots-on-ground":
		name, earned = "_seq_boots_on_ground", state["scene"] == "hull" && state["phase"] == "weaken" && state["hullAdmitted"] == true
	case "presentation/ship-approach":
		name, earned = "_seq_approach_cabal_ship", state["scene"] == "hull" && state["phase"] == "weaken"
	case "presentation/cabal-falling-back":
		name, earned = "_seq_cabal_falling_back", state["scene"] == "hull" && state["hullCleared"] == true
	case "presentation/enter-ship":
		name, earned = "_seq_enter_cabal_ship", state["scene"] == "hold" && state["phase"] == "hold" && state["holdEntered"] == true && state["hullCleared"] == true
	case "presentation/terminal-discovered":
		name, earned = "_seq_discover_cabal_terminal", state["scene"] == "hold" && state["phase"] == "terminal" && state["holdCleared"] == true
	case "presentation/cabal-team":
		name, earned = "_seq_see_rocksteady", state["scene"] == "mausoleum" && state["phase"] == "rupture" && state["terminalScanned"] == true
	case "presentation/first-rupture":
		name, earned = "_seq_get_to_rupture_first_time", state["scene"] == "mausoleum" && state["phase"] == "first-statue" && state["terminalScanned"] == true
	case "presentation/statue-near":
		name, earned = "_seq_trigger_volume_near_first_statue", state["scene"] == "mausoleum" && state["phase"] == "first-statue" && state["terminalScanned"] == true
	case "presentation/rupture-opening":
		name, earned = "_seq_approach_rupture", state["scene"] == "mausoleum" && state["phase"] == "approach" && state["firstStatueScanned"] == true
	case "presentation/thrall-spilling":
		name, earned = "_seq_thrall_spilling_out", state["scene"] == "mausoleum" && state["phase"] == "contain" && state["firstStatueScanned"] == true
	case "presentation/get-through":
		name, earned = "_seq_forget_about_thrall", state["scene"] == "mausoleum" && state["phase"] == "enter-rupture" && state["containmentCleared"] == true
	case "presentation/rupture-repels":
		name, earned = "_seq_rupture_repels_players", state["scene"] == "mausoleum" && state["phase"] == "echo" && state["containmentCleared"] == true
	case "presentation/terminal-scanned":
		name, earned = "_seq_scan_cabal_terminal", state["terminalScanned"] == true
	case "presentation/statue-1":
		name, earned = "_seq_scan_statue_1", state["firstStatueScanned"] == true
	case "presentation/statue-2", "presentation/statue-3":
		statues, _ := state["otherStatuesScanned"].(map[string]any)
		count := 0
		for _, scanned := range statues {
			if scanned == true {
				count++
			}
		}
		name, earned = "_seq_scan_statue_2", state["firstStatueScanned"] == true && count >= 1
		if command.Objective == "presentation/statue-3" {
			// Both ordinary recordings use the final-complete response after
			// the third physical scan. The separate statue3 dialogue remains
			// an unresolved source response, not simultaneous extra speech.
			name, earned = "_seq_scan_statue_final_complete", state["firstStatueScanned"] == true && count >= 2
		}
	case "presentation/echo-arrived":
		name, earned = "_seq_taken_boss_spawns", state["scene"] == "mausoleum" && state["phase"] == "echo" && state["containmentCleared"] == true && state["echoArrivalPending"] == false
	case "presentation/echo-defeated":
		name, earned = "_seq_taken_boss_defeated", state["echoDead"] == true && state["completed"] == true
	}
	if name == "" || !earned {
		return nil, true, fmt.Errorf("enemy of my enemy presentation %q lacks its earned event", command.Objective)
	}
	return []storySensorCommand{primarySequenceCommand(enemyOfMyEnemyNarrative, name, 0)}, true, nil
}
