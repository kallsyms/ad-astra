package bap

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

var firstFirewallTakenKnights = game.FirstFirewallTakenKnightNames()

func firstFirewallKnightCombatant(name string) uint32 {
	// Candidate AI interfaces and overrides are retained independently in
	// first-firewall-fixed-actors.json, including the distinct Taken identity.
	if slices.Contains(firstFirewallTakenKnights, name) {
		return 0x932e9cf2
	}
	return 0xcfff7271
}

var firstFirewallWaves = func() []missionEncounter {
	var waves []missionEncounter
	for _, names := range game.FirstFirewallWaveNames() {
		wave := missionEncounter{MapBubble: 17, Registry: firstFirewallCore, Objective: "obj_rasputin_m6"}
		for _, name := range names {
			// Every puzzle squad binds its own installed fixed actor. Keep
			// dynamic F1 demand zero while retaining its selector2/row1 route.
			wave.Groups = append(wave.Groups, missionEncounterGroup{Name: name, Selector: 2, Attachment: 1, Counts: []int16{0}})
		}
		waves = append(waves, wave)
	}
	return waves
}()

// The installed puzzle squads have no placements. The separate typed
// spawner00..08/10..14 resources supply the formation's authored regions.
// Pairing their numeric suffixes is preservation policy, not a recovered
// server script. Kandorak reuses slot00 under the same explicit policy.
func firstFirewallPlacementSource(scene packageSceneDefinition, name string) (SensorReference, error) {
	if scene.MapBubble != 17 {
		return SensorReference{}, fmt.Errorf("firewall placements belong to the vault scene")
	}
	registry := fmt.Sprintf("%08x", firstFirewallCore)
	if _, err := scene.sensorNamed(registry, name, 1); err != nil {
		return SensorReference{}, err
	}
	suffix, ok := strings.CutPrefix(name, "sq_minions_")
	if !ok || len(suffix) < 2 {
		return SensorReference{}, fmt.Errorf("unknown Firewall placement recipient %q", name)
	}
	ordinal, err := strconv.Atoi(suffix[1:])
	if err != nil || ordinal < 0 || ordinal > 14 || ordinal == 9 {
		return SensorReference{}, fmt.Errorf("unsupported Firewall placement slot %q", name)
	}
	provider := fmt.Sprintf("spawner%02d", ordinal)
	if ordinal == 7 {
		provider = "spawner07a"
	}
	sensor, err := scene.sensorNamed(registry, provider, 1)
	if err != nil {
		return SensorReference{}, err
	}
	return SensorReference{firstFirewallCore, 1, int16(sensor.Index)}, nil
}

func firstFirewallPlacedSquadCommands(scene packageSceneDefinition, definition missionSquadDefinition, counts []int16) ([]storySensorCommand, error) {
	placement, err := firstFirewallPlacementSource(scene, definition.Name)
	if err != nil {
		return nil, err
	}
	commands, err := missionSquadCommands(scene, definition, counts, true)
	if err != nil {
		return nil, err
	}
	state := commands[0].State.(SquadSensorState)
	state.PlacementSource = &placement
	commands[0].State = state
	return commands, nil
}

func firstFirewallPopulation(id string, state map[string]any) ([]storySensorCommand, error) {
	if id != "current" && id != "finished" {
		return nil, fmt.Errorf("unknown Firewall encounter %q", id)
	}
	if state["scene"] != "vault" {
		return nil, nil
	}
	wave, ok := state["wave"].(float64)
	if !ok || wave < 0 || wave > float64(len(firstFirewallWaves)) || wave != float64(int(wave)) {
		return nil, fmt.Errorf("invalid Firewall wave")
	}
	var commands []storySensorCommand
	// The guide has Taken Knights with Kandorak. Reuse only installed Taken
	// candidates; five supporting actors is a preservation population policy,
	// not a recovered retail server count. They do not gate the boss reward.
	bossAdds := []string{"sq_minions_a1", "sq_minions_a4", "sq_minions_a5", "sq_minions_a6", "sq_minions_a8"}
	cleared, _ := state["clearedCohorts"].(map[string]any)
	cohorts := game.FirstFirewallWaveCohorts()
	scene, err := destinationPackageScene("first-firewall", 136)
	if err != nil {
		return nil, err
	}
	for index, encounter := range firstFirewallWaves {
		for _, group := range encounter.Groups {
			active := id != "finished" && state["phase"] == "waves" && index == int(wave)
			for _, cohort := range cohorts[index] {
				if cleared[cohort.ID] == true && slices.Contains(cohort.Actors, group.Name) {
					active = false
				}
			}
			if id != "finished" && state["phase"] == "boss" && slices.Contains(bossAdds, group.Name) {
				active = true
			}
			members, err := missionSquadMembers("first-firewall", scene, encounter.Registry, group.Name)
			if err != nil {
				return nil, err
			}
			squad, err := scene.sensorNamed(fmt.Sprintf("%08x", encounter.Registry), group.Name, 1)
			if err != nil {
				return nil, err
			}
			batch, err := firstFirewallPlacedSquadCommands(scene, missionSquadDefinition{
				Registry: encounter.Registry, Name: group.Name, Objective: encounter.Objective,
				Selector: group.Selector, Attachment: group.Attachment, Members: members,
				FixedActors: []missionFixedActorDefinition{{Name: group.Name + "__ai", SquadIndex: squad.Index,
					MemberNameHash: 0x70772d33, State: ActorSensorState{Enabled: active}}},
			}, group.Counts)
			if err != nil {
				return nil, err
			}
			commands = append(commands, batch...)
		}
	}
	members, err := missionSquadMembers("first-firewall", scene, firstFirewallCore, "sq_minions_e0")
	if err != nil {
		return nil, err
	}
	activeBoss := id != "finished" && state["phase"] == "boss"
	boss, err := firstFirewallPlacedSquadCommands(scene, missionSquadDefinition{
		Registry: firstFirewallCore, Name: "sq_minions_e0", Objective: "obj_rasputin_m6",
		Selector: 1, Attachment: 0, Members: members,
		FixedActors: []missionFixedActorDefinition{{Name: "sq_minions_e0__ai", SquadIndex: 94,
			MemberNameHash: 0x70772d33, State: ActorSensorState{Enabled: activeBoss}}},
	}, []int16{0})
	if err != nil {
		return nil, err
	}
	commands = append(commands, boss...)
	// Power outage and restoration use the placed map devices, independently
	// from population. Target polarity remains subject to native validation.
	power := float32(0)
	if state["phase"] == "console" || id == "finished" {
		power = 1
	}
	for _, name := range []string{"o_core_lights", "o_rasputin_controls"} {
		commands = append(commands, storySensorCommand{Role: 1, Registry: firstFirewallCore, Name: name, Family: 4,
			DeviceTargets: []DeviceChannelTarget{{Channel: objectDeviceMotionChannel, Target: power}}})
	}
	return commands, nil
}
