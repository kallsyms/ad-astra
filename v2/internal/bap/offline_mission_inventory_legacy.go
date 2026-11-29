package bap

import (
	"fmt"
	"slices"
	"sort"
)

// Custom adapters predate authoredStrikeSpec. Reuse their typed binding maps
// and pure selectors, then join exact occurrences to their own source catalog.
// A few function-local selectors are a reviewed subset, with source paths and
// omissions recorded explicitly. This is not a second mission policy registry.
func offlineLegacyInventory(entry *OfflineMission) error {
	bindings := map[StorySensorKey]OfflineMissionBinding{}
	add := func(id string, role int, key StorySensorKey, event string) {
		if existing, present := bindings[key]; present {
			existing.InputEvents = slices.Compact(append(existing.InputEvents, event))
			bindings[key] = existing
			return
		}
		bindings[key] = OfflineMissionBinding{ID: id, Role: role, Catalog: entry.Catalog,
			Registry: fmt.Sprintf("%08x", key.Key), Family: key.Variant, Index: key.Index,
			InputEvents: []string{event}, Evidence: "typed_custom_binding_or_reviewed_selector"}
	}
	var sources []string
	switch entry.Kind {
	case "restoration":
		named, err := restorationBindings()
		if err != nil {
			return err
		}
		for id, key := range named {
			role, event := 1, "encounter.state"
			if key.Variant == 4 {
				role, event = 2, "interaction.evidence"
			}
			if key.Variant == 29 {
				event = "sensor.signal"
			}
			add(id, role, key, event)
		}
		sources = []string{"restoration_mission.go", "restoration_scan.go", "mission_stats.go"}
		entry.Unresolved = append(entry.Unresolved, "Restoration incidents 2934/2805 are correlated with typed object senses; authored 2805 target-token validation is not recovered. Scan delays 28/30/36 s are empirical server policy.")
	case "warmind":
		named, err := warmindBindings()
		if err != nil {
			return err
		}
		for id, binding := range named {
			event := "interaction.evidence"
			switch id {
			case "shore_arrival", "guards_entrance", "guards_room":
				event = "sensor.signal"
			case "array":
				event = "warmind.array.destroyed"
			case "pipe_room":
				event = "warmind.piperoom.state"
			case "pipe_spawn02":
				event = "warmind.pipe.monitor"
			case "pipe_room02a", "pipe_room02b":
				event = "warmind.pipe.squad"
			}
			add(id, binding.role, binding.key, event)
		}
		sources = []string{"warmind_objectives.go", "warmind_bindings.go", "warmind_defense.go", "warmind_piperoom.go", "warmind_pipe_encounters.go", "warmind_scan.go", "mission_stats.go"}
		entry.Unresolved = append(entry.Unresolved, "Warmind custom socket roles 3/4 are distinct auxiliary world scopes. Defense selectors are normal-difficulty only; tier 2 alternatives and unused wave 03c are excluded by production policy.")
	case "dark-within":
		add("lunar-ghost", 1, StorySensorKey{0x41d61614, 4, 46}, "interaction.evidence")
		sources = []string{"dark_within_objectives.go", "mission_stats.go"}
		entry.Incidents = append(entry.Incidents, OfflineMissionIncident{Event: "combat.report/dark_wizard", Tags: []uint16{1484, 1893, 2620, 402}, Source: "v2/internal/bap/mission_stats.go:darkWithinWizardKill", Unresolved: "Tags classify an owned terminal; they do not establish enemy allocation, visibility, damage or a unique actor lifetime."})
	case "devils-lair":
		named, err := devilsBindings()
		if err != nil {
			return err
		}
		for id, scene := range named {
			for key, name := range scene.squads {
				add(id+"/"+name, 1, key, "strike.squad.state")
			}
			if id == "refinery" {
				add("barrier-console", 1, scene.console, "strike.interaction.completed")
			}
		}
		refinery, err := packageScene(entry.Catalog, devilsSceneIdentities["refinery"].state)
		if err != nil {
			return err
		}
		triggerNames := map[string]string{
			"refinery_trash":     "phase01.pt_wake_trash01",
			"refinery_playfight": "phase01.pt_wake_playfight01",
			"blast_approach":     "phase03.obj_s1_phase03_m1._player_trigger",
		}
		for id, name := range triggerNames {
			sensor, err := refinery.sensorNamed("3c3ec728", name, 29)
			if err != nil {
				return err
			}
			key, err := sensor.sensorKey()
			if err != nil {
				return err
			}
			add(id, 1, key, "strike.sensor.signal")
		}
		actorSources := map[StorySensorKey]string{
			{0x634863c2, 37, 21}: "skiff_passenger",
			{0x634863c2, 2, 6}:   "walker_dropship",
			{0x634863c2, 2, 4}:   "walker_tank",
			{0xfe8501fa, 2, 4}:   "sepiks-vitality",
		}
		for key, name := range actorSources {
			event := "strike.walker.report"
			if name == "sepiks-vitality" {
				event = "strike.sepiks.vitality"
			}
			add(name, 1, key, event)
		}
		sources = []string{"devils_lair_objectives.go", "devils_lair_scenes.go", "devils_lair_approach.go", "devils_lair_sepiks_reinforcements.go", "mission_stats.go"}
		entry.Unresolved = append(entry.Unresolved, "Devils' Lair arrival additionally requires committed scene reference/hash and local squad sense; this inventory does not solve its scene/publication/epoch or reinforcement schedule predicates.")
	case "guardian-intro":
		for key, effect := range guardianCombatEffects {
			add(effect, 1, key, "guardian.effect:"+effect)
		}
		for key, effect := range map[StorySensorKey]string{
			{0xecf574b5, 29, 31}: "encounter-loaded", {0x992bb471, 29, 42}: "outside", {0x992bb471, 29, 30}: "inside",
			{0xfc0e45a3, 29, 105}: "enemy-introduction", {0xfc0e45a3, 29, 122}: "encounter-entered", {0xfc0e45a3, 29, 121}: "weapon-available",
			{0x992bb471, 29, 37}: "weapon-approach", {0x992bb471, 29, 34}: "weapon-objective", {0x992bb471, 29, 35}: "weapon-pickup",
		} {
			add(effect, 1, key, "guardian.effect:"+effect)
		}
		add("dock-boss-started", 1, StorySensorKey{0x062dd95d, 29, 16}, "guardian.boss.started")
		add("ghost-acknowledgement", 1, StorySensorKey{0xfc0e45a3, 4, 0}, "guardianGhostStateAcknowledged")
		add("ship-player", 1, StorySensorKey{storyCommonRegistry, 12, 5}, "guardian-final-load-admission")
		sources = []string{"guardian.go", "guardian_activity.go", "guardian_combat.go", "guardian_scene.go", "guardian_final.go", "mission_stats.go"}
		entry.Unresolved = append(entry.Unresolved, "Guardian custom trigger declarations include a reviewed function-local map subset. Ghost/light cue wall times are empirical policy. Weapon grant, cinematic retirement and final load require their separate whole-write/lifecycle guards.")
	default:
		entry.Unresolved = append(entry.Unresolved, "Custom adapter sensor binding extraction is omitted outside ordinary strike/story scope; script handlers and full catalog references remain available.")
		return nil
	}
	entry.BindingExtraction = "typed_custom_bindings_with_reviewed_subset"
	if entry.Kind == "restoration" || entry.Kind == "warmind" || entry.Kind == "dark-within" || entry.Kind == "devils-lair" {
		entry.Incidents = append(entry.Incidents,
			OfflineMissionIncident{Event: "interaction.evidence", Tags: []uint16{2934}, PayloadBytes: 13, Source: "v2/internal/bap/" + sources[0], Unresolved: "Owned phase/service and separate sensed-object completion are required; this row alone grants no interaction."},
			OfflineMissionIncident{Event: "interaction.evidence", Tags: []uint16{2805}, PayloadBytes: 58, Source: "v2/internal/bap/" + sources[0], Unresolved: "Correlated incident classification is separate from authored target-token/native-feasibility recovery."})
	}
	for _, path := range sources {
		entry.Sources = append(entry.Sources, OfflineMissionSource{Path: "v2/internal/bap/" + path, Evidence: "reviewed_custom_server_source"})
	}
	catalogScenes, err := loadPackageSceneCatalog(entry.Catalog)
	if err != nil {
		return err
	}
	found := map[StorySensorKey]bool{}
	for _, scene := range catalogScenes {
		var selected []OfflineMissionBinding
		for _, sensor := range scene.Sensors {
			key, err := sensor.sensorKey()
			if err != nil {
				return err
			}
			binding, present := bindings[key]
			if entry.Kind == "dark-within" && darkWithinSignal(key) {
				add(fmt.Sprintf("signal/%08x:%d:%d", key.Key, key.Variant, key.Index), 1, key, "sensor.signal")
				binding, present = bindings[key], true
			}
			if entry.Kind == "warmind" {
				record := StorySenseRecord{Sensor: key, Sequence: 1, NativeFields: map[int]uint64{7: 0}, State: 1, Words: [2]uint32{1, 0}}
				if event, accepted := warmindDefenseEvent(record); accepted {
					add(fmt.Sprintf("defense/%d:%d", key.Variant, key.Index), 1, key, event.Type)
					binding, present = bindings[key], true
				}
			}
			if entry.Kind == "guardian-intro" && key.Key == 0x062dd95d && key.Variant == 1 && key.Index >= 8 && key.Index <= 12 {
				add(fmt.Sprintf("dock-group-%d", key.Index), 1, key, "guardian.encounter.state")
				binding, present = bindings[key], true
			}
			if !present {
				continue
			}
			binding.Name = sensor.Name
			binding.ResourceGroups = offlineResourceGroups(sensor.ResourceGroups)
			binding.Global = sensor.Global
			binding.AuthSchema = offlineCopyPointer(sensor.AuthSchema)
			binding.SenseSchema = offlineCopyPointer(sensor.SenseSchema)
			selected = append(selected, binding)
			found[key] = true
		}
		if len(selected) == 0 {
			continue
		}
		summary := OfflineMissionScene{
			ID:        fmt.Sprintf("custom/%s", scene.StateHash),
			Index:     scene.MapBubble*8 + scene.StateIndex,
			MapBubble: scene.MapBubble, StateIndex: scene.StateIndex,
			StateHash: scene.StateHash, EntryTag: scene.EntryTag,
			Public: offlineCopyPointer(scene.Public), SensorCount: len(scene.Sensors),
			Families: map[int]int{}, Unbound: map[int]int{}, Bindings: selected,
		}
		for _, sensor := range scene.Sensors {
			summary.Families[sensor.Variant]++
			key, _ := sensor.sensorKey()
			if _, bound := bindings[key]; !bound {
				summary.Unbound[sensor.Variant]++
			}
		}
		sort.Slice(summary.Bindings, func(i, j int) bool { return summary.Bindings[i].ID < summary.Bindings[j].ID })
		entry.Scenes = append(entry.Scenes, summary)
	}
	for key, binding := range bindings {
		if !found[key] {
			return fmt.Errorf("%s known custom binding %s missing source catalog: %+v", entry.Kind, binding.ID, key)
		}
	}
	sort.Slice(entry.Scenes, func(i, j int) bool { return entry.Scenes[i].Index < entry.Scenes[j].Index })
	entry.Unresolved = append(entry.Unresolved, "Custom binding rows are catalog occurrences of known admitted selectors; scene/phase/role predicates remain in the referenced production source and are not solved by occurrence membership.")
	return nil
}
