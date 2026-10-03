package bap

import "strings"

// Authored interaction filters shared by public-world entry. The predicate
// tokens identify placed content, not account or mission-instance identities.
// Native equality-mode semantics of Unknown00 remain unresolved; these are
// schema80800952's stable zero enum and named content token (see dated RE log).
func publicWorldEntryFilter(catalog, registry, name string) (uint32, bool) {
	if catalog == "patrol_world" {
		switch registry + ":" + name {
		case "a2f66e1a:obj_placement_m2_o1._object_filter":
			return 0xeaa339a4, true
		case "a2f66e1a:of_m01_handler":
			return 0x31cad01c, true
		case "96268dc5:obj_m2_o2b_placement._object_filters[0]":
			return 0xc9a2ca78, true
		case "96268dc5:obj_m2_o2b_placement._object_filters[1]":
			return 0x9742d95d, true
		case "96268dc5:ip_bounty_dry_sea2._object_filter":
			return 0x83afccf8, true
		}
	}
	if catalog == "venus_world" && registry == "b9d50318" && name == "m2_trigger_object_filter" {
		return 0x75dc8d45, true
	}
	return 0, false
}

func publicWorldStoppedSequence() SequenceSensorState {
	return SequenceSensorState{StartTick: -1, Marker: SequenceStoppedMarker, Source: nullSensorReference()}
}

// The Ishtar map28 ambient sequence starts with its world's lifetime, including
// preloads before Current. StartTick is sequence time in that world's clock;
// zero denotes its origin, not the later packet's dispatch sample. This is a
// reconstructed named area policy (July28 and July30), not a component default:
// other Venus/Mars seq_ambient_music placements remain stopped. The original
// producer script is unresolved; native00c8e164/00c8dff0 consume this authority.
func publicWorldEntrySequence(catalog string, scene packageSceneDefinition, def SensorInitialDefinition) SequenceSensorState {
	state := publicWorldStoppedSequence()
	if catalog == "venus_world" && scene.MapBubble == 28 && scene.StateIndex == 0 && def.Name == "seq_ambient_music" {
		state.StartTick, state.Marker = 0, 0
	}
	return state
}

// Resolve the placement's object/filter pair through authored names, keeping
// its dynamic filter reference structural rather than copying an S05 payload.
func publicWorldEntryObject(catalog, registry, name string) (string, bool) {
	if catalog != "patrol_world" {
		return "", false
	}
	switch registry + ":" + name {
	case "a2f66e1a:obj_placement_m2_o1._object":
		return "obj_placement_m2_o1._object_filter", true
	case "96268dc5:obj_m2_o2b_placement._objects[0]":
		return "obj_m2_o2b_placement._object_filters[0]", true
	case "96268dc5:obj_m2_o2b_placement._objects[1]":
		return "obj_m2_o2b_placement._object_filters[1]", true
	case "96268dc5:ip_bounty_dry_sea2._object":
		return "ip_bounty_dry_sea2._object_filter", true
	}
	return "", false
}

// Authored public-event approach volumes are observation sources. Enabling
// them does not itself create an event encounter or grant a mission objective.
func publicWorldEntryTrigger(name string) bool {
	if strings.HasPrefix(name, "pf_event_dropship_multipoint_fallen[") {
		return strings.HasSuffix(name, ".pt_drill_pre_engage") || strings.HasSuffix(name, ".pt_event_dropship")
	}
	return strings.HasPrefix(name, "pf_event_vex_block[") && strings.HasSuffix(name, ".pt_engagement")
}
