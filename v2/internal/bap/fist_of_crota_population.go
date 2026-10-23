package bap

import "fmt"

type fistOfCrotaFixedActor struct {
	ID, Squad, Name             string
	Map, SquadIndex             int32
	Registry, Member, Combatant uint32
	Objective                   string
	Selector, Attachment        int32
}

var fistOfCrotaFixedActors = []fistOfCrotaFixedActor{
	{"omnigul", "sq_omnigul", "sq_omnigul__wizard", 2, 5, fistCrotaBlast, 0xbee2e8f0, 0xe8282cdf, "obj_blast_dlc01", 6, 7},
	{"blade", "ritual_spawn_of_crota_prefab.spawn_of_crota_squad", "ritual_spawn_of_crota_prefab.spawn_of_crota_squad__knight", 19, 6,
		fistCrotaRefinery, 0xa9226ab6, 0x2a3d6232, "ritual_spawn_of_crota_prefab._objective", 1, 1},
	{"sardon", "sq_knight_boss", "sq_knight_boss__boss", 15, 34, fistCrotaGrotto, 0x5cfe4c22, 0x2a3d6233, "obj_bonzo", 1, 0},
}

// Exact member categories and valid selector/attachment pairs are installed
// source facts. Finite counts, grouping and the two boss add releases are guide
// reconstruction. Cohort exhaustion is not independently personal kill credit.
var fistOfCrotaEncounters = map[string]missionEncounter{
	"blast-hive": {2, fistCrotaBlast, "obj_blast_dlc01", []missionEncounterGroup{
		{"sq_bonzo_blast_hive01", 1, 0, []int16{2}},
		{"sq_bonzo_blast_hive02", 3, 1, []int16{2}},
		{"sq_bonzo_blast_hive03", 4, 2, []int16{2}},
	}},
	"blast-fallen": {2, fistCrotaBlast, "obj_blast_dlc01", []missionEncounterGroup{
		{"sq_bonzo_blast_fallen01", 7, 6, []int16{2, 1}},
		{"sq_bonzo_blast_fallen02", 8, 5, []int16{2, 1}},
	}},
	"ritual": {19, fistCrotaRefinery, "ritual_spawn_of_crota_prefab._objective", []missionEncounterGroup{
		{"ritual_spawn_of_crota_prefab.ritual_acolytes_squad", 1, 1, []int16{1, 1, 1}},
	}},
	"passage": {19, fistCrotaRefinery, "oj_main", []missionEncounterGroup{
		{"sq_wave01", 1, 0, []int16{3}},
		{"sq_wave02", 1, 0, []int16{3}},
		{"sq_wave03", 2, 1, []int16{3}},
		{"sq_wave04", 3, 2, []int16{2}},
		{"sq_wave05", 3, 2, []int16{3}},
	}},
	"boss-thrall": {15, fistCrotaGrotto, "obj_bonzo", []missionEncounterGroup{
		{"sq_hall_thrall", 3, 2, []int16{3}},
		{"sq_lake_thrall", 4, 3, []int16{3}},
	}},
	"boss-acolytes": {15, fistCrotaGrotto, "obj_bonzo", []missionEncounterGroup{
		{"sq_shooters", 7, 5, []int16{3}},
	}},
}

func fistOfCrotaFixedPopulation(id string, retire bool) ([]storySensorCommand, error) {
	for _, actor := range fistOfCrotaFixedActors {
		if actor.ID != id {
			continue
		}
		scene, err := destinationPackageScene("fist-of-crota", actor.Map*8)
		if err != nil {
			return nil, err
		}
		members, err := missionSquadMembers("fist-of-crota", scene, actor.Registry, actor.Squad)
		if err != nil {
			return nil, err
		}
		return missionSquadCommands(scene, missionSquadDefinition{
			Registry: actor.Registry, Name: actor.Squad, Objective: actor.Objective,
			Selector: actor.Selector, Attachment: actor.Attachment, Members: members,
			FixedActors: []missionFixedActorDefinition{{Name: actor.Name, SquadIndex: int(actor.SquadIndex), MemberNameHash: actor.Member,
				State: ActorSensorState{Enabled: !retire}}},
		}, make([]int16, len(members)), true)
	}
	return nil, fmt.Errorf("unknown Fist fixed actor %q", id)
}

func fistOfCrotaCohortCommands(id string, snapshot map[string]any, retire bool) ([]storySensorCommand, error) {
	encounter := fistOfCrotaEncounters[id]
	squads, _ := snapshot["squads"].(map[string]any)
	var commands []storySensorCommand
	for _, group := range encounter.Groups {
		state, _ := squads[group.Name].(map[string]any)
		cohort := encounter
		cohort.Groups = []missionEncounterGroup{group}
		batch, err := missionEncounterCommands("fist-of-crota", cohort, retire || state["cleared"] == true)
		if err != nil {
			return nil, err
		}
		commands = append(commands, batch...)
	}
	return commands, nil
}

func fistOfCrotaPopulation(id string, snapshot map[string]any) ([]storySensorCommand, error) {
	if id == "blast" {
		commands, err := fistOfCrotaFixedPopulation("omnigul", false)
		if err != nil {
			return nil, err
		}
		for _, name := range []string{"blast-hive", "blast-fallen"} {
			batch, err := fistOfCrotaCohortCommands(name, snapshot, false)
			if err != nil {
				return nil, err
			}
			commands = append(commands, batch...)
		}
		// Omnigul is a passage encounter, not a mandatory kill. Attach the
		// authored invulnerability entity to its exact fixed actor. Native
		// damage/retreat behavior remains separate from this source routing.
		return append(commands,
			storySensorCommand{Role: 1, Registry: fistCrotaBlast, Name: "of_omnigul_invulnerable", Family: 33,
				State: ObjectFilterState{Predicates: []ObjectFilterPredicate{ActorFilterPredicate{Actor: SensorReference{fistCrotaBlast, 2, 6}}}}},
			storySensorCommand{Role: 1, Registry: fistCrotaBlast, Name: "ho_invulnerable", Family: 24,
				State: HolderSensorState{Filter: SensorReference{fistCrotaBlast, 33, 103}}}), nil
	}
	if id == "ritual" || id == "ritual-restore" {
		revision, err := fistOfCrotaRitualRevision(snapshot)
		if err != nil {
			return nil, err
		}
		commands, err := fistOfCrotaCohortCommands("ritual", snapshot, false)
		if err != nil {
			return nil, err
		}
		if id == "ritual-restore" {
			for index := range commands {
				command := &commands[index]
				state, squad := command.State.(SquadSensorState)
				if !squad {
					continue
				}
				// This newly restored prior cohort can still have survivors.
				// Retain its published lifetime; allocate only if authority was
				// actually lost. A cleared zero-demand cohort stays retired.
				command.Restart = false
				if state.DesiredMemberCounts != nil {
					for _, count := range *state.DesiredMemberCounts {
						if count > 0 {
							command.ResumeAllocation = true
							break
						}
					}
				}
			}
		}
		return append(commands,
			storySensorCommand{Role: 1, Registry: fistCrotaRefinery,
				Name: "ritual_spawn_of_crota_prefab.spawner_object", Family: 4, State: ObjectInitialState{Enabled: true}},
			storySensorCommand{Role: 1, Registry: fistCrotaRefinery,
				Name: "ritual_spawn_of_crota_prefab._player_monitor", Family: 28,
				State: PlayerMonitorState{Filter: nullSensorReference(), Unknown08: revision}}), nil
	}
	if id == "blade" {
		return fistOfCrotaFixedPopulation(id, false)
	}
	if id == "passage" {
		commands, err := fistOfCrotaFixedPopulation("blade", true)
		if err != nil {
			return nil, err
		}
		batch, err := fistOfCrotaCohortCommands(id, snapshot, false)
		if err != nil {
			return nil, err
		}
		return append(commands, batch...), nil
	}
	if id == "approach" {
		return []storySensorCommand{fistOfCrotaGrounded(false), fistOfCrotaTrigger(true),
			{Role: 1, Registry: fistCrotaGrotto, Name: "o_wizard_spawn", Family: 4, State: ObjectInitialState{Enabled: true}}}, nil
	}
	if id == "boss" {
		commands, err := fistOfCrotaFixedPopulation("sardon", false)
		if err != nil {
			return nil, err
		}
		return append(commands, fistOfCrotaTrigger(false), fistOfCrotaGrounded(true)), nil
	}
	if id == "boss-thrall" || id == "boss-acolytes" {
		if snapshot["scene"] != "grotto" || snapshot["phase"] != "boss" || snapshot["bossStarted"] != true || snapshot["completed"] == true {
			return nil, nil
		}
		return fistOfCrotaCohortCommands(id, snapshot, false)
	}
	if id == "finished" {
		commands, err := fistOfCrotaFixedPopulation("sardon", true)
		if err != nil {
			return nil, err
		}
		for _, name := range []string{"boss-thrall", "boss-acolytes"} {
			batch, err := fistOfCrotaCohortCommands(name, snapshot, true)
			if err != nil {
				return nil, err
			}
			commands = append(commands, batch...)
		}
		return append(commands, fistOfCrotaTrigger(false), fistOfCrotaGrounded(false),
			storySensorCommand{Role: 1, Registry: fistCrotaGrotto, Name: "o_wizard_spawn", Family: 4, State: ObjectInitialState{}}), nil
	}
	return nil, fmt.Errorf("unknown Fist encounter %q", id)
}
