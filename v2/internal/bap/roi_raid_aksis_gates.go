package bap

import (
	"fmt"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// The installed holder components name their effect entities; the existing
// holder/filter consumer selects one current fixed actor. No fabricated health,
// shield fraction, completion bit or actor replacement implements a damage gate.
func roiRaidAksisBossGates(invulnerable, shielded, interactable bool) []storySensorCommand {
	var commands []storySensorCommand
	for _, gate := range []struct {
		Filter string
		Index  int16
		Holder string
		On     bool
	}{
		{"boss.of_invulnerable", 147, "boss.ho_invulnerable", invulnerable},
		{"boss.of_invulnerable", 147, "boss.ho_core_invulnerable", invulnerable},
		{"boss.of_boss_shield", 150, "boss.ho_boss_shield", shielded},
		{"boss.of_boss_interactable", 151, "boss.ho_boss_interactable", interactable},
	} {
		filter := nullSensorReference()
		var predicates []ObjectFilterPredicate
		if gate.On {
			filter = SensorReference{roiRaidAksisRegistry, 33, gate.Index}
			predicates = []ObjectFilterPredicate{ActorFilterPredicate{Actor: SensorReference{roiRaidAksisRegistry, 2, 93}}}
		}
		// Both invulnerability holders use the same target set; emitting it
		// once avoids duplicate sparse commands for the same native key.
		if gate.Holder != "boss.ho_core_invulnerable" {
			commands = append(commands, primarySensorCommand(roiRaidAksisRegistry, gate.Filter, 33,
				ObjectFilterState{Predicates: predicates}))
		}
		commands = append(commands, primarySensorCommand(roiRaidAksisRegistry, gate.Holder, 24,
			HolderSensorState{Filter: filter}))
	}
	return commands
}

func roiRaidAksisGateCommands(command game.Command, state map[string]any) ([]storySensorCommand, bool, error) {
	if state["phase"] != "guard-boss" {
		return nil, true, fmt.Errorf("aksis boss effect belongs to another phase")
	}
	var commands []storySensorCommand
	switch command.Objective {
	case "aksis-teleport-0", "aksis-teleport-1", "aksis-teleport-2", "aksis-teleport-3":
		position, _ := roiRaidAksisCommandOrdinal(command.Objective, "aksis-teleport-", 4)
		// Native obj_boss policy rows3..6 independently join the four
		// fas_interrupt[0..3] areas. Visible teleport remains a native check;
		// the same allocated boss receives this route without a restart.
		commands = append(commands, roiRaidAksisBossRoute(int32(position)+4, int32(position)+3))
		commands = append(commands, roiRaidAksisBossGates(true, false, true)...)
	case "aksis-stun":
		commands = append(commands, roiRaidAksisBossGates(false, false, false)...)
		// Retail reshuffles empowerment after each accepted stun. Withdraw
		// the old native attachments before the next ordered assignment, even
		// when a three-person party receives exactly the same target set.
		commands = append(commands, roiRaidAksisEmpowermentWithdrawal()...)
	case "aksis-density":
		commands = append(commands, roiRaidAksisBossGates(true, false, false)...)
		commands = append(commands, roiRaidAksisEmpowermentWithdrawal()...)
	case "aksis-final-stand":
		commands = append(commands, roiRaidAksisBossGates(false, false, false)...)
		commands = append(commands, roiRaidAksisEmpowermentWithdrawal()...)
	default:
		return nil, false, nil
	}
	return commands, true, nil
}

func roiRaidAksisBossRoute(selector, attachment int32) storySensorCommand {
	return primarySensorCommand(roiRaidAksisRegistry, "boss.sq_boss", 1,
		missionRoutedSquadState(SensorReference{roiRaidAksisRegistry, 3, 33}, selector, attachment, []int16{0}))
}
