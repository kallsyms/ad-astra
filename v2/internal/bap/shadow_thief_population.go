package bap

// Counts and timing reconstruct ordinary server policy. Native AI rows and
// template category order come from the installed strike_vampire package.
var shadowEncounters = map[string]missionEncounter{
	"launch-tubes": {3, shadowLaunch, "obj_launchtubes_hive", []missionEncounterGroup{
		{"sq_court_hive01", 4, 3, []int16{3, 1}},
	}},
	"warrens": {8, shadowWarrens, "obj_moonthrone_portal1", []missionEncounterGroup{
		{"sq_captain", 5, 4, []int16{1, 2}},
		{"sq_vandals_right", 6, 5, []int16{3}},
		{"sq_sniper_rock", 7, 6, []int16{2}},
		{"sq_vandal_sword_left", 13, 12, []int16{2}},
		{"sq_vandal_sword_right", 14, 13, []int16{2}},
	}},
	"eye": {7, shadowKetch, "obj_moonbay_eye", []missionEncounterGroup{
		{"sq_eye_capt_bouncer", 4, 3, []int16{1}},
		{"sq_eye_shock_vandals", 5, 4, []int16{2, 1}},
		{"sq_eye_dagger_dregs", 6, 5, []int16{3}},
	}},
	"walker": {7, shadowKetch, "obj_moonbay_tank", []missionEncounterGroup{
		{"sq_far_balcony_sniper_left", 3, 2, []int16{2}},
		{"sq_far_balcony_sniper_center", 4, 3, []int16{2}},
		{"sq_far_balcony_sniper_right", 5, 4, []int16{2}},
		{"sq_front_left_vandals", 10, 9, []int16{3}},
		{"sq_front_right_vandals", 16, 15, []int16{3}},
		// The ordinary Walker fight includes a Captain pressing the entry
		// position. Its finite count is reconstruction; the matching named
		// selector and policy row are independently authored in80d4de46.
		{"sq_front_right_captain", 19, 18, []int16{1}},
	}},
	"chase": {7, shadowKetch, "obj_moonbay_chase", []missionEncounterGroup{
		{"sq_chase_shanks", 1, 0, []int16{3}},
		{"sq_chase_dregs", 2, 1, []int16{3}},
	}},
	"final": {7, shadowKetch, "obj_moonbay_boss", []missionEncounterGroup{
		{"sq_boss_right_vandal[0]", 3, 0, []int16{3, 1}},
		{"sq_boss_left_dreg[0]", 6, 3, []int16{3, 1}},
	}},
	"final-reinforcements-1": {7, shadowKetch, "obj_moonbay_boss", []missionEncounterGroup{
		{"sq_boss_right_shank[0]", 4, 1, []int16{4}},
		{"sq_boss_right_capt[0]", 5, 2, []int16{1}},
	}},
	"final-reinforcements-2": {7, shadowKetch, "obj_moonbay_boss", []missionEncounterGroup{
		{"sq_boss_left_sniper[0]", 7, 4, []int16{3}},
		{"sq_boss_left_maj_shank[0]", 8, 5, []int16{1}},
		{"sq_boss_left_capt", 10, 7, []int16{1}},
	}},
}

type shadowFixedActor struct {
	ID, Encounter, Squad, Actor, Objective string
	Map                                    int32
	Registry                               uint32
	SquadIndex, ActorIndex                 int
	Member, Combatant                      uint32
	Selector, Attachment                   int32
	Holder, Filter                         string
	FilterIndex                            int
}

var shadowFixedActors = []shadowFixedActor{
	{ID: "warrens-taniks", Encounter: "warrens-boss", Squad: "sq_boss", Actor: "sq_boss__boss",
		Objective: "obj_moonthrone_ketch", Map: 8, Registry: shadowWarrens, SquadIndex: 8, ActorIndex: 9,
		Member: 0x5cfe4c22, Combatant: shadowTaniksCombatant, Selector: 3, Attachment: 2},
	{ID: "eye-taniks", Encounter: "eye", Squad: "sq_eye_boss", Actor: "sq_eye_boss__boss",
		Objective: "obj_moonbay_eye", Map: 7, Registry: shadowKetch, SquadIndex: 164, ActorIndex: 165,
		Member: 0x5cfe4c22, Combatant: shadowTaniksCombatant, Selector: 3, Attachment: 2,
		Holder: "ho_boss_damage_spider_tank", Filter: "of_boss_eye", FilterIndex: 199},
	{ID: "walker", Encounter: "walker", Squad: "sq_tank", Actor: "sq_tank__pilot",
		Objective: "obj_moonbay_tank", Map: 7, Registry: shadowKetch, SquadIndex: 97, ActorIndex: 98,
		Member: 0x6dcfb1b9, Combatant: shadowWalkerCombatant, Selector: 1, Attachment: 0},
	{ID: "chase-taniks", Encounter: "chase", Squad: "sq_boss_tank", Actor: "sq_boss_tank__boss",
		Objective: "obj_moonbay_chase", Map: 7, Registry: shadowKetch, SquadIndex: 124, ActorIndex: 125,
		Member: 0x5cfe4c22, Combatant: shadowTaniksCombatant, Selector: 3, Attachment: 2,
		Holder: "ho_boss_damage_chase", Filter: "of_boss_tank", FilterIndex: 200},
	{ID: "final-taniks", Encounter: "final", Squad: "sq_boss_final", Actor: "sq_boss_final__boss",
		Objective: "obj_moonbay_boss", Map: 7, Registry: shadowKetch, SquadIndex: 126, ActorIndex: 127,
		Member: 0x5cfe4c22, Combatant: shadowTaniksCombatant, Selector: 2, Attachment: 0,
		Holder: "ho_boss_damage_final", Filter: "of_boss_final", FilterIndex: 201},
}

func shadowThiefFixed(actor shadowFixedActor, enabled, restart bool) ([]storySensorCommand, error) {
	scene, err := destinationPackageScene("shadow-thief", actor.Map*8)
	if err != nil {
		return nil, err
	}
	members, err := missionSquadMembers("shadow-thief", scene, actor.Registry, actor.Squad)
	if err != nil {
		return nil, err
	}
	return missionSquadCommands(scene, missionSquadDefinition{
		Registry: actor.Registry, Name: actor.Squad, Objective: actor.Objective,
		Selector: actor.Selector, Attachment: actor.Attachment, Members: members,
		FixedActors: []missionFixedActorDefinition{{Name: actor.Actor, SquadIndex: actor.SquadIndex,
			MemberNameHash: actor.Member, State: ActorSensorState{Enabled: enabled}}},
	}, []int16{0}, restart)
}

func shadowThiefContinuity(actor shadowFixedActor, enabled bool) []storySensorCommand {
	if actor.Holder == "" {
		return nil
	}
	filter := nullSensorReference()
	var predicates []ObjectFilterPredicate
	if enabled {
		filter = SensorReference{actor.Registry, 33, int16(actor.FilterIndex)}
		predicates = []ObjectFilterPredicate{ActorFilterPredicate{Actor: SensorReference{actor.Registry, 2, int16(actor.ActorIndex)}}}
	}
	// The holder attaches the authored impulse entity to this actor controller.
	// It preserves native amount/scaling and parent damage-interface routing;
	// the exact carried health still requires a native recipient spot-check.
	return []storySensorCommand{
		primarySensorCommand(actor.Registry, actor.Filter, 33, ObjectFilterState{Predicates: predicates}),
		primarySensorCommand(actor.Registry, actor.Holder, 24, HolderSensorState{Filter: filter}),
	}
}
