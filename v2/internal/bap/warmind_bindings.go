package bap

import "sync"

// Authored names bind within one scene/registry. Registry aliases across scenes
// are deliberately forbidden: different public hosts own distinct namespaces.
var warmindBindings = sync.OnceValues(func() (map[string]warmindInteraction, error) {
	out := make(map[string]warmindInteraction)
	for _, b := range []struct {
		name, state, registry, authored string
		role, family                    int
	}{
		{"sparrow_link", "f2b526ed", "a2f66e1a", "obj_placement_m2_o1._object", 3, 4},
		{"amplifier_ship", "cdc222ab", "96268dc5", "obj_m2_o2b_placement._objects[1]", 4, 4},
		{"amplifier_coast", "cdc222ab", "96268dc5", "obj_m2_o2b_placement._objects[0]", 4, 4},
		{"skywatch_terminal", "bec55037", "85639451", "obj_placement_m2_o3a._object", 1, 4},
		{"pipe_room", "bec55037", "85639451", "sq_fallen_piperoom01a", 1, 1},
		{"pipe_spawn02", "bec55037", "85639451", "pm_fallen_piperoom_spawn02", 1, 28},
		{"pipe_room02a", "bec55037", "85639451", "sq_fallen_piperoom02a", 1, 1},
		{"pipe_room02b", "bec55037", "85639451", "sq_fallen_piperoom02b", 1, 1},
		{"array", "bec55037", "85639451", "obj_placement_m2_o4b._object", 1, 4},
		{"shore_arrival", "cdc222ab", "79d97fdd", "cosmo_m2_phase01_dry_sea.obj_m2_o2a._player_trigger", 4, 29},
		{"guards_entrance", "bec55037", "85639451", "pt_fallen_guards_spawn01", 1, 29},
		{"guards_room", "bec55037", "85639451", "pt_fallen_guards_spawn02", 1, 29},
	} {
		scene, err := packageScene("warmind", b.state)
		if err != nil {
			return nil, err
		}
		def, err := scene.sensorNamed(b.registry, b.authored, b.family)
		if err != nil {
			return nil, err
		}
		key, err := def.sensorKey()
		if err != nil {
			return nil, err
		}
		out[b.name] = warmindInteraction{b.role, key, b.name}
	}
	return out, nil
})
