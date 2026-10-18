package bap

import (
	"fmt"
	"strings"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

const enemyOfMyEnemyNarrative uint32 = 0x9368148a

// The installed mission's event-named F5 controllers own complete authored
// sequences, including their internal dialogue delays. Only the corresponding
// earned scan/encounter edge starts one; objective restoration is not a new edge.
// Source roots/configs and retail event order are retained in the presentation
// pass's ttk-special coverage.json. Reminders, Ta'aun and rupture animation
// producers remain separate until their actual event/actor joins are recovered.
func enemyOfMyEnemyPresentation(command game.Command, state map[string]any) ([]storySensorCommand, bool, error) {
	if command.Type != "encounter.activate" || !strings.HasPrefix(command.Objective, "presentation/") {
		return nil, false, nil
	}
	name, earned := "", false
	switch command.Objective {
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
			name, earned = "_seq_scan_statue_3", state["firstStatueScanned"] == true && count >= 2
		}
	case "presentation/echo-arrived":
		name, earned = "_seq_taken_boss_spawns", state["containmentCleared"] == true
	case "presentation/echo-defeated":
		name, earned = "_seq_taken_boss_defeated", state["echoDead"] == true && state["completed"] == true
	}
	if name == "" || !earned {
		return nil, true, fmt.Errorf("enemy of my enemy presentation %q lacks its earned event", command.Objective)
	}
	return []storySensorCommand{primarySequenceCommand(enemyOfMyEnemyNarrative, name, 0)}, true, nil
}
