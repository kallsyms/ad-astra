package bap

import (
	"fmt"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// offlineEncounterIncident keeps unsupported evidence visible and admits only
// the bounded domain inputs implemented here. It does not reconstruct session
// ownership, transport admission, physical proximity or actor death lifetimes.
func offlineEncounterIncident(body []byte, scene resolvedStrikeScene, authority map[StorySensorKey]missionSensorState, character uint64) (*game.Event, map[string]any, error) {
	incident, err := DecodeStoryIncident(body)
	if err != nil {
		return nil, nil, err
	}
	diagnostic := map[string]any{"events": incident.Events, "status": "unsupported"}
	if interaction, err := DecodeInteractionIncident(incident); err == nil {
		diagnostic["kind"], diagnostic["target"] = "interaction", fmt.Sprintf("%08x", interaction.Target)
		diagnostic["serial"] = interaction.Header.Serial
		diagnostic["owner"] = fmt.Sprintf("%016x", interaction.Header.Subject.Key)
		diagnostic["position"] = interaction.Position
		if !interaction.ownedBy(character) {
			diagnostic["status"] = "ownership_unproven"
			return nil, diagnostic, nil
		}
		var matches []resolvedStrikeBinding
		for _, binding := range scene.bindings {
			if binding.sourceRole() == 1 && binding.InteractionToken != 0 && binding.InteractionToken == interaction.Target {
				matches = append(matches, binding)
			}
		}
		if len(matches) != 1 {
			diagnostic["status"] = "unresolved_binding"
			return nil, diagnostic, nil
		}
		binding := matches[0]
		diagnostic["name"] = binding.ID
		controller, exists := authority[binding.key].(ObjectInitialState)
		if !exists || !controller.Enabled {
			diagnostic["status"] = "candidate_controller_disabled"
			return nil, diagnostic, nil
		}
		diagnostic["status"] = "admitted"
		return &game.Event{
			ID:   fmt.Sprintf("interaction/%s/%d/%d", binding.ID, controller.Generation, interaction.Header.Serial),
			Type: "strike.interaction",
			Data: map[string]any{"name": binding.ID, "serial": interaction.Header.Serial,
				"token": interaction.Target, "authorityGeneration": controller.Generation},
		}, diagnostic, nil
	}
	if report, err := DecodeCombatIncident(incident); err == nil {
		kind, _, _ := classifyMissionCombat(incident)
		diagnostic["kind"], diagnostic["serial"] = "combat_observation", report.Context.Header.Serial
		diagnostic["classification"] = kind
		diagnostic["victim"] = report.Victim
		// A decoded victim is not automatically joined to a squad or an actor
		// lifetime. Keep the observation; do not manufacture an actor death.
	}
	return nil, diagnostic, nil
}
