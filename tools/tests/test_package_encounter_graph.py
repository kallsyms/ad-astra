import copy
import json
from pathlib import Path
import struct
import sys
import unittest

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
import package_encounter_graph as graph
import package_component_graph
import package_placement


class EncounterGraphTests(unittest.TestCase):
    def test_chalice_status_patterns_keep_activation_and_periodic_dispatch_separate(self):
        fixture = json.loads((Path(__file__).parent / "fixtures/chalice-status-patterns.json").read_text())
        tags = {int(tag, 16): (int(row["class_id"], 16), bytes.fromhex(row["hex"]), tag)
                for tag, row in fixture["tags"].items()}
        touched, edges = graph.inspect_tag(0x80d57782, tags[0x80d57782])
        status = touched["status_patterns"]
        self.assertEqual(status["activation"], {"name": "", "pattern": "80d577c7"})
        periodic, = status["periodic"]
        self.assertEqual((periodic["interval_seconds"], periodic["pattern"]), (0.5, "80d577c7"))
        self.assertEqual([(target, relation) for target, relation, _ in edges],
                         [(0x80d577c7, "status_activation_pattern"),
                          (0x80d577c7, "status_periodic_pattern")])
        pattern, _ = graph.inspect_tag(0x80d577c7, tags[0x80d577c7])
        conditional, = pattern["actions"]
        self.assertEqual(conditional["operator"], "all")
        self.assertEqual(conditional["predicates"][0]["identifier"], "b8e3a61d")
        self.assertFalse(conditional["predicates"][0]["invert"])
        self.assertEqual(conditional["on_true"], [])
        self.assertEqual(conditional["on_false"][0]["entity"], "80d577fb")

        delay, delay_edges = graph.inspect_tag(0x80d55455, tags[0x80d55455])
        self.assertEqual(delay["status_patterns"]["activation"]["pattern"], "80d55598")
        self.assertEqual(delay["status_patterns"]["periodic"], [])
        self.assertEqual([(target, relation) for target, relation, _ in delay_edges],
                         [(0x80d55598, "status_activation_pattern")])
        expiration, expiration_edges = graph.inspect_tag(0x80d5784b, tags[0x80d5784b])
        self.assertEqual(expiration["status_patterns"]["activation"]["pattern"], "ffffffff")
        periodic, = expiration["status_patterns"]["periodic"]
        self.assertEqual((periodic["interval_seconds"], periodic["pattern"]), (0.5, "80d57890"))
        self.assertEqual([(target, relation) for target, relation, _ in expiration_edges],
                         [(0x80d57890, "status_periodic_pattern")])
        removal, _ = graph.inspect_tag(0x80d57890, tags[0x80d57890])
        conditional, = removal["actions"]
        self.assertEqual(conditional["predicates"][0]["identifier"], "d1cbdbbd")
        self.assertEqual(conditional["on_true"], [])
        action, = conditional["on_false"]
        self.assertEqual((action["kind"], action["schema"], action["identifier"]),
                         ("identifier_action", "80802906", "b8e3a61d"))

        countdown, countdown_edges = graph.inspect_tag(0x80d55695, tags[0x80d55695])
        self.assertEqual(countdown["timer"],
                         {"identifier": "20d02ecc", "duration": 3.5,
                          "rate": 0, "expiry_pattern": "816e3cda"})
        self.assertEqual([(target, relation) for target, relation, _ in countdown_edges],
                         [(0x816e3cda, "timer_expiry")])
        polling, _ = graph.inspect_tag(0x816e3cd0, tags[0x816e3cd0])
        periodic, = polling["status_patterns"]["periodic"]
        self.assertEqual((periodic["interval_seconds"], periodic["pattern"]), (1, "816e3cdb"))
        start, _ = graph.inspect_tag(0x816e3cdb, tags[0x816e3cdb])
        conditional, = start["actions"]
        self.assertEqual(conditional["predicates"][0]["identifier"], "b8e3a61d")
        self.assertEqual(conditional["on_true"], [])
        command, = conditional["on_false"]
        self.assertEqual((command["kind"], command["identifier"], command["rate"]),
                         ("timer_command", "20d02ecc", 5))
        self.assertTrue(command["set_rate"])
        self.assertFalse(command["set_duration"])
        expiry, _ = graph.inspect_tag(0x816e3cda, tags[0x816e3cda])
        action, = expiry["actions"]
        self.assertEqual((action["kind"], action["identifier"]), ("identifier_action", "20d02ecc"))

        cls, blob, name = tags[0x80d57782]
        malformed = bytearray(blob)
        struct.pack_into(">I", malformed, touched["status_patterns"]["periodic"][0]["offset"], 0x7f800000)
        with self.assertRaisesRegex(ValueError, "nonfinite scalar"):
            graph.inspect_tag(0x80d57782, (cls, malformed, name))

    def test_holders_follow_distinct_native_status_entities(self):
        fixture = json.loads((Path(__file__).parent / "fixtures/chalice-holders.json").read_text())
        # Adjacent holders have the same preceding metadata word, but apply
        # different entities: Shadow Touched versus regeneration.
        expected = {"80d576de": "80d57713", "80d576e1": "80d57714"}
        for tag, entity in expected.items():
            with self.subTest(tag=tag):
                blob = bytes.fromhex(fixture["tags"][tag]["hex"])
                definition, edges = graph.inspect_tag(int(tag, 16), (0x80800861, blob, tag))
                self.assertEqual(definition["holder"]["entity"], entity)
                self.assertEqual([(target, relation) for target, relation, _ in edges],
                                 [(int(entity, 16), "holder_entity")])

    def test_standalone_ai_definition_preserves_selector_and_attachment_ordinals(self):
        fixture = json.loads((Path(__file__).parent / "fixtures/chalice-controller-views.json").read_text())
        blob = bytes.fromhex(fixture["tags"]["80d57ab0"]["hex"])
        definition, _ = graph.inspect_tag(0x80d57ab0, (0x80800861, blob, "80d57ab0"))
        policies = definition["ai"]["policies"]
        # Native upper-area policy row4 selects index6, not index4.
        self.assertEqual((policies[4]["selector"], policies[4]["firing_area_sets"]),
                         (6, ["a773c623:42:212"]))
        self.assertEqual((policies[2]["selector"], policies[2]["name_hash"]),
                         (3, "b889f74c"))  # Independently named boss_summon.
        broken = bytearray(blob)
        struct.pack_into(">I", broken, 0x750 + 12, len(definition["ai"]["selectors"]))
        with self.assertRaisesRegex(ValueError, "selector outside"):
            graph.inspect_tag(0x80d57ab0, (0x80800861, broken, "invalid-selector"))

    @classmethod
    def setUpClass(cls):
        source = json.loads((Path(__file__).parent / "fixtures/encounter-patterns.json").read_text())
        cls.tags = {int(tag, 16): (int(row["class_id"], 16), bytes.fromhex(row["hex"]), tag)
                    for tag, row in source["tags"].items()}

    def test_entity_bindings_join_boss_phase_and_preserve_inherited_views(self):
        fixture = json.loads((Path(__file__).parent / "fixtures/saber-component-bindings.json").read_text())
        boss = bytes.fromhex(fixture["tags"]["80cc20be"]["hex"])
        definition, _ = graph.inspect_tag(0x80cc20be, (0x80800734, boss, "80cc20be"))
        bindings = definition["component_bindings"]
        # The event's independently named boss_phase input reads expression
        # channel26; that channel's input reads the native named-variable view.
        event = next(row for row in bindings if row["input"]["resource"] == "80cc20e0"
                     and row["input"]["view_offset"] == 0xcbc)
        self.assertEqual((event["output"]["resource"], event["output_index"]),
                         ("80cc20c8", 26))
        variable = next(row for row in bindings if row["input"]["resource"] == "80cc20c8"
                        and row["input"]["view_offset"] == 0x1668)
        self.assertEqual((variable["output"]["resource"], variable["output"]["view_offset"],
                          variable["output"]["schema"]), ("80cc20e5", 0x12c, "8080053b"))
        deposit = bytes.fromhex(fixture["tags"]["80cc27a2"]["hex"])
        inherited = package_component_graph.entity_bindings(deposit)[0]["output"]
        self.assertEqual((inherited["resource"], inherited["component_resource"]),
                         ("80aad746", "80aad785"))
        broken = bytearray(boss)
        struct.pack_into(">H", broken, event["offset"] + 16, len(definition["components"]))
        with self.assertRaisesRegex(ValueError, "component index"):
            package_component_graph.entity_bindings(broken)

    def test_entity_interface_exports_preserve_all_matching_components(self):
        fixture = json.loads((Path(__file__).parent / "fixtures/saber-component-bindings.json").read_text())
        charge = bytes.fromhex(fixture["tags"]["80cc27a0"]["hex"])
        exports = package_component_graph.entity_interface_exports(charge, 0xbd097d7a)
        # The native ObjectSense getter enumerates 80800568. The installed
        # charge exports it three times, even though none of these component
        # inheritance lists names that interface. Preserve all implementations.
        self.assertEqual([row["export_index"] for row in exports], [113, 114, 115])
        self.assertEqual([row["component_resource"] for row in exports],
                         ["80cc27cb", "80cc27cc", "816ba419"])
        self.assertEqual([row["interface_metadata"] for row in exports],
                         ["80aaf3be", "80aaf354", "80aabcc3"])
        self.assertEqual([row["definition_view_offset"] for row in exports],
                         [0x4cc, 0x2a0, 0x18c])
        self.assertEqual(package_component_graph.entity_interface_exports(charge, 0), [])
        broken = bytearray(charge)
        hash_start = 0x28 + struct.unpack_from(">I", charge, 0x30)[0] + 0x18
        struct.pack_into(">I", broken, hash_start + exports[0]["hash_bucket"] * 8 + 4,
                         0x00717fff)
        with self.assertRaisesRegex(ValueError, "export range"):
            package_component_graph.entity_interface_exports(broken, 0xbd097d7a)

    def test_authored_navpoints_keep_scoped_names_and_map_transforms(self):
        fixture = json.loads((Path(__file__).parent / "fixtures/pits-activity-points.json").read_text())
        blob = bytes.fromhex(fixture["hex"])
        definition, _ = graph.inspect_tag(0x80d568d0, (0x80800861, blob, "80d568d0"))
        points = {p["key"]: p for p in definition["activity_points"]}
        self.assertEqual(len(points), 15)
        ghost = points["3e3c20e0:44:75"]
        self.assertEqual(ghost["name"], "phase00.pf_i_door._nav_point")
        self.assertEqual(ghost["map_bubble"], 12)
        # Independently placed Ghost object and this waypoint occupy the same
        # gate platform. The boss point belongs to a different map, not phase12.
        self.assertAlmostEqual(ghost["position"][1], -125.542, places=3)
        self.assertEqual(points["3e3c20e0:44:72"]["map_bubble"], 14)
        broken = bytearray(blob)
        struct.pack_into(">H", broken, ghost["offset"] + 4, 60)
        with self.assertRaisesRegex(ValueError, "unique scoped binding"):
            graph.activity_points(broken, definition["root_offset"])
        broken = bytearray(blob)
        struct.pack_into(">I", broken, ghost["offset"], 0)
        with self.assertRaisesRegex(ValueError, "name hash"):
            graph.activity_points(broken, definition["root_offset"])

    def test_native_spawn_groups_keep_shared_map_checkpoints_distinct(self):
        fixture = json.loads((Path(__file__).parent / "fixtures/crota-spawn-points.json").read_text())
        blob = bytes.fromhex(fixture["hex"])
        definition, _ = graph.inspect_tag(0x810b0724, (0x80800701, blob, "810b0724"))
        groups = {}
        for point in definition["spawn_points"]:
            groups.setdefault(point["name_hash"], []).append(point["position"])
        self.assertEqual(len(definition["spawn_points"]), 45)
        self.assertEqual([len(groups[name]) for name in ["0c76999d", "73253222", "10be84b5"]], [6, 6, 7])
        # Actual bad retry location identified the default group independently.
        self.assertAlmostEqual(groups["2ea8fb98"][0][1], 479.3494, places=3)
        self.assertTrue(all(782 < point[1] < 787 and -1147 < point[2] < -1146
                            for point in groups["73253222"]))
        self.assertTrue(all(point[2] > -1135 for point in groups["10be84b5"]))
        broken = bytearray(blob)
        struct.pack_into(">I", broken, 20, 0x80800501)
        with self.assertRaises(ValueError):
            graph.spawn_points(broken)

    def test_native_poison_requires_player_without_poison_and_without_sword(self):
        # Independent conditional/consumer analysis is retained in
        # captures/rpcs3/analysis/20261006-crotas-end/bridge-poison-patterns-ak.json.
        actions = graph.parse_pattern(self.tags[0x8108e530][1])
        entry = actions[0]
        self.assertEqual(entry["operator"], "all")
        self.assertEqual([(p["kind"], p["identifier"], p["invert"]) for p in entry["predicates"]],
                         [("player", "811c9dc5", False), ("attached_effect", "5f33bf0a", True)])
        sword = entry["on_true"][0]
        self.assertEqual(sword["predicates"][0]["identifier"], "cdd7ea91")
        self.assertEqual(sword["on_true"], [])
        self.assertEqual(sword["on_false"][0]["entity"], "8108e693")
        exit_action = graph.parse_pattern(self.tags[0x8108e531][1])[0]
        self.assertFalse(exit_action["predicates"][1]["invert"])
        self.assertEqual(exit_action["on_true"][0]["identifier"], "5f33bf0a")

    def test_conditional_operator_uses_native_byte_without_changing_children(self):
        # Native 005dd100 passes definition+4; 00c0d980 reads list+4 as a
        # signed byte. Use the retained original tag, changing only that byte.
        original = self.tags[0x8108e530][1]
        self.assertEqual(original[0x34:0x38], bytes.fromhex("00000000"))
        expected = graph.parse_pattern(original)
        self.assertEqual(expected[0]["offset"], 0x2c)
        self.assertEqual(expected[0]["operator"], "all")
        any_mode = bytearray(original)
        any_mode[0x34] = 1
        expected[0]["operator"] = "any"
        self.assertEqual(graph.parse_pattern(any_mode), expected)

    def test_relic_switches_rates_without_resetting_native_durations(self):
        for tag, duration, rate in [(0x810962aa, 30, 0), (0x810962ab, 45, 5)]:
            definition, edges = graph.inspect_tag(tag, self.tags[tag])
            self.assertEqual((definition["timer"]["duration"], definition["timer"]["rate"]),
                             (duration, rate))
            self.assertEqual(edges[0][0], 0x8166a3a1)
        actions = graph.parse_pattern(self.tags[0x810963c1][1])
        self.assertEqual([(a["identifier"], a["set_duration"], a["set_rate"], a["rate"])
                          for a in actions], [("5ce9b348", False, True, 5), ("0e6d1bbb", False, True, 0)])
        self.assertEqual(graph.parse_pattern(self.tags[0x8166a3a1][1])[0]["kind"], "remove_entity")

    def test_immunity_selects_entities_before_testing_properties(self):
        # Native005dd204/005de10c select a new cohort, then apply the nested
        # predicate. Flattening this into an attachment to the caller is wrong.
        definition, edges = graph.inspect_tag(0x8108e5b5, self.tags[0x8108e5b5])
        selection, = definition["actions"]
        self.assertFalse(selection["include_players"])
        self.assertTrue(selection["include_iterator_1"])
        condition, = selection["actions"]
        self.assertEqual(condition["predicates"][0]["unknown_00"], "91f04fce")
        self.assertEqual(condition["on_false"], [])
        self.assertEqual(condition["on_true"][0]["entity"], "8108e5a8")
        self.assertEqual(edges[0][0], 0x8108e5a8)

    def test_opaque_darkness_containers_do_not_hide_effect_dependencies(self):
        # Installed darkness_snare pattern: both decrement and increment
        # paths manage disable-movement/sprint entities. These references
        # were previously lost behind the first opaque container.
        definition, edges = graph.inspect_tag(0x8108e111, self.tags[0x8108e111])
        self.assertTrue(definition["actions"][0]["unresolved"])
        self.assertEqual([tag for tag, relation, _ in edges if relation == "action_entity"],
                         [0x8108e114, 0x8108e115, 0x8108e114, 0x8108e115])
        # Corrupt a nested list: do not scan for another plausible array.
        blob = bytearray(self.tags[0x8108e111][1])
        struct.pack_into(">I", blob, 0x27c, 0)
        with self.assertRaises(ValueError):
            graph.parse_pattern(blob)

    def test_boss_damage_responses_preserve_section_ownership(self):
        # Registered boss definitions, independent of the server's policy.
        # Crota separates sword health damage from the ordinary weapon shield;
        # its shield's response references the native recovery effect.
        crota, edges = graph.inspect_tag(0x8108e4b8, self.tags[0x8108e4b8])
        damage = crota["damage"]
        health, shield = damage["sections"][:2]
        self.assertEqual(damage["shield_sections"], [{"processing_priority": 0, "section_index": 1}])
        self.assertEqual((health["kind"], shield["kind"]), (0, 1))
        self.assertEqual(health["default_damage_scale"], 0)
        self.assertEqual(shield["default_damage_scale"], 1)
        self.assertEqual(health["rules"][0]["include_properties"], [67])
        action, = shield["responses"][0]["actions"]
        self.assertEqual(action["entity"], "8108e5a8")
        self.assertTrue(action["use_damage_instigator"])
        # The authored name says shield_depleted, but the native consumer
        # independently proves this is an upward crossing during recovery.
        response = shield["responses"][0]
        self.assertEqual(response["crossing_direction"], "increasing")
        self.assertAlmostEqual(response["vitality_threshold"], 0.01)
        self.assertFalse(response["once_per_component"])
        self.assertTrue(action["unresolved"])
        self.assertIn((0x8108e5a8, "damage_response_entity", action["offset"] + 4), edges)
        # Multiple responses in one section must not drift into the following
        # record. This also distinguishes response ordinals from section IDs.
        ir_yut, _ = graph.inspect_tag(0x81096242, self.tags[0x81096242])
        self.assertEqual([[r["response_index"] for r in s["responses"]]
                          for s in ir_yut["damage"]["sections"]],
                         [[0, 1, 2, 3, 4], [], [5, 6, 7]])
        broken = bytearray(self.tags[0x8108e4b8][1])
        struct.pack_into(">I", broken, 0x1284, 0x8080ffff)
        with self.assertRaises(ValueError):
            graph.inspect_tag(0x8108e4b8, (0x80800861, broken, "bad-response-array"))

    def test_recovery_impulse_exports_restoration_not_hit_damage(self):
        # Independent native0043f988/00444a00/00444850 analysis establishes
        # the section routing; this is the untouched376-byte package tag.
        definition, edges = graph.inspect_tag(0x8108e520, self.tags[0x8108e520])
        restoration, = definition["damage_impulse"]["behaviors"]
        self.assertEqual(restoration["kind"], "vitality_restoration")
        self.assertEqual((restoration["body_amount"], restoration["shield_amount"]), (0, 750))
        self.assertTrue(restoration["body_requires_full_shields"])
        self.assertFalse(restoration["shield_requires_full_body"])
        self.assertFalse(restoration["carry_unused_body_to_shield"])
        self.assertFalse(restoration["unresolved"])
        self.assertEqual(edges, [])
        cls, raw, name = self.tags[0x8108e520]
        changed = bytearray(raw)
        changed[restoration["offset"]] = 127
        unknown, _ = graph.inspect_tag(0x8108e520, (cls, changed, name))
        self.assertTrue(unknown["damage_impulse"]["behaviors"][0]["unresolved"])
        changed[restoration["offset"] + 1] = 2
        with self.assertRaisesRegex(ValueError, "result flag"):
            graph.inspect_tag(0x8108e520, (cls, changed, name))

    def test_chalice_regeneration_keeps_sustained_duration_separate_from_restoration(self):
        fixture = json.loads((Path(__file__).parent / "fixtures/chalice-regeneration.json").read_text())
        tags = {int(tag, 16): (int(row["class_id"], 16), bytes.fromhex(row["hex"]), tag)
                for tag, row in fixture["tags"].items()}
        event, _ = graph.inspect_tag(0x80d57784, tags[0x80d57784])
        trigger, = event["events"]["triggers"]
        self.assertEqual([(child["group"], child["index"]) for child in trigger["children"]],
                         [("sustained", 0), ("one_shots", 0)])
        sustained, = event["events"]["sustained"]
        action, = event["events"]["one_shots"]
        self.assertEqual(sustained["delay_seconds"], [0, 0])
        self.assertAlmostEqual(sustained["duration_seconds"][0], 3.7, places=5)
        self.assertTrue(sustained["payload_unresolved"])
        self.assertEqual((action["resource"], action["delay_seconds"]), ("80d554ce", [0, 0]))
        impulse, _ = graph.inspect_tag(0x80d554ce, tags[0x80d554ce])
        restoration, = impulse["damage_impulse"]["behaviors"]
        self.assertEqual((restoration["kind"], restoration["mode"],
                          restoration["body_amount"], restoration["shield_amount"]),
                         ("vitality_restoration", 0, 1, 1))
        self.assertFalse(restoration["body_requires_full_shields"])
        self.assertFalse(restoration["shield_requires_full_body"])

    def test_authored_impulses_preserve_hit_properties_and_target_routing(self):
        fixture = json.loads((Path(__file__).parent / "fixtures/authored-damage-impulses.json").read_text())
        tags = {int(tag, 16): (int(row["class_id"], 16), bytes.fromhex(row["hex"]), tag)
                for tag, row in fixture["tags"].items()}
        # Three independently authored Taniks effects must not collapse to
        # "no behavior" merely because they lack restoration overrides.
        for tag, amount in [(0x80d4df9c, 5600), (0x80d4df9d, 12600), (0x80d4df9e, 11200)]:
            definition, _ = graph.inspect_tag(tag, tags[tag])
            impulse = definition["damage_impulse"]
            self.assertEqual(impulse["description"]["base_damage"], [amount, amount])
            self.assertEqual(impulse["behaviors"], [])
        # The actual relic carries the property independently proven to pass
        # Crota's body rule; category alone does not identify that eligibility.
        sword, _ = graph.inspect_tag(0x810963e8, tags[0x810963e8])
        description = sword["damage_impulse"]["description"]
        self.assertEqual((description["category"], description["properties"]), (4, [9, 67]))
        event, _ = graph.inspect_tag(0x80d4df85, tags[0x80d4df85])
        action, = event["events"]["one_shots"]
        self.assertEqual(action["resource"], "80d4df9d")
        self.assertFalse(action["target_parent_entity"])
        cls, raw, name = tags[0x80d4df85]
        broken = bytearray(raw)
        broken[action["offset"] + 0x78] = 2
        with self.assertRaisesRegex(ValueError, "parent-target flag"):
            graph.inspect_tag(0x80d4df85, (cls, broken, name))

    def test_walker_legs_reduce_body_health_instead_of_killing_the_actor(self):
        # The retail guide says all six legs kill the Walker; independently,
        # each authored leg response subtracts17 percentage points from body.
        definition, _ = graph.inspect_tag(0x80ccb8f9, self.tags[0x80ccb8f9])
        damage = definition["damage"]
        transfers = []
        for section in damage["sections"]:
            for response in section["responses"]:
                for action in response["actions"]:
                    if action.get("kind") == "reduce_section_vitality":
                        self.assertEqual(response["vitality_threshold"], 0)
                        self.assertEqual(response["crossing_direction"], "decreasing")
                        self.assertTrue(response["once_per_component"])
                        self.assertEqual(action["section_hash"], "6dfe676d")
                        transfers.append(action["percentage_points"])
        self.assertEqual(transfers, [17] * 6)
        self.assertGreater(sum(transfers), 100)
        body = next(s for s in damage["sections"] if s["name_hash"] == "6dfe676d")
        death = body["responses"][0]["actions"][0]
        self.assertTrue(death["request_death"])
        self.assertTrue(death["suppress_if_already_dead"])

    def test_sepiks_performance_interface_names_the_task_separately_from_inputs(self):
        definition, edges = graph.inspect_tag(0x80cb93e6, self.tags[0x80cb93e6])
        interface = definition["ai_interface"]
        category = next(c for c in interface["performance_categories"]
                        if c["category_hash"] == "afb11a12")
        self.assertEqual(category["action_hashes"], ["28992a3a"])
        self.assertEqual(len(interface["named_inputs"]), 45)
        self.assertIn((0x80cd1a71, "compiled_ai", 0x40), edges)

    def test_malok_ai_value_inputs_keep_consumer_ordinals_and_names(self):
        fixture = json.loads((Path(__file__).parent / "fixtures/malok-ai-inputs.json").read_text())
        blob = bytes.fromhex(fixture["hex"])
        definition, _ = graph.inspect_tag(0x80d580bf, (0x80800861, blob, "80d580bf"))
        inputs = definition["ai_definition"]["value_inputs"]
        phase = next(row for row in inputs if row["name_hash"] == "ed8750e2")
        shield = next(row for row in inputs if row["name_hash"] == "ddb0f48b")
        # These are AI consumer ordinals, not expression output indices or
        # mission phase values. Malok's entity separately binds input5 to
        # expression output1, while its shield getter is unbound.
        self.assertEqual((phase["index"], phase["offset"]), (5, 4172))
        self.assertEqual(shield["index"], 2)
        self.assertEqual((phase["getter_resource"], phase["getter_schema"]),
                         ("80d580bf", "8080077d"))
        broken = bytearray(blob)
        struct.pack_into(">I", broken, definition["root_offset"] + 0x1a0, 0xffffffff)
        with self.assertRaises(ValueError):
            graph.inspect_tag(0x80d580bf, (0x80800861, broken, "bad-input-array"))

    def test_malok_fallback_graph_and_phase_sequences_are_distinct_from_named_inputs(self):
        fixture = json.loads((Path(__file__).parent / "fixtures/malok-ai-interface.json").read_text())
        blob = bytes.fromhex(fixture["hex"])
        interface = package_component_graph.ai_interface(blob)
        self.assertEqual(interface["fallback_graph"], 110)
        self.assertIn(1401, [graph for row in interface["named_inputs"] for graph in row["graphs"]])
        sequences = {row["name_hash"]: row for row in interface["sequences"]}
        for name, resource, suffix in [
            ("fe73c0a9", "80d58106", "phase_2_transition.sequence.tft"),
            ("0ccd4632", "80d58104", "phase_3_transition.sequence.tft"),
            ("eb9afc50", "80d55ddc", "taken_knight_fire_breath.sequence.tft"),
        ]:
            self.assertEqual(sequences[name]["resource"], resource)
            self.assertTrue(sequences[name]["path"].endswith(suffix))
        broken = bytearray(blob)
        struct.pack_into(">I", broken, 0x1c, len(blob))
        with self.assertRaises(ValueError):
            package_component_graph.ai_interface(broken)

    def test_sepiks_candidate_arguments_specialize_the_ai_component(self):
        definition, _ = graph.inspect_tag(0x80cb93b3, self.tags[0x80cb93b3])
        for tier in definition["candidate_placements"][0]["tiers"]:
            candidate, = tier
            placement = candidate["placement"]
            package_placement.bind_arguments(placement, self.tags)
            argument, = placement["arguments"]
            self.assertEqual(argument["component"], "80cb93dd")
            self.assertEqual(argument["component_index"], 30)
            self.assertEqual(argument["base_initialization"]["schema"], "80801354")
            self.assertEqual(argument["identity_hashes"][:2], [candidate["name_hash"]] * 2)
        # Arguments are relative linked nodes, not adjacent fixed-size rows.
        cls, blob, filename = self.tags[0x80cb93b3]
        corrupt = bytearray(blob)
        struct.pack_into(">i", corrupt, argument["offset"], -4)
        struct.pack_into(">i", corrupt, argument["offset"] - 4, 4)
        with self.assertRaises(ValueError):
            graph.inspect_tag(0x80cb93b3, (cls, corrupt, filename))

    def test_relic_binding_reaches_existing_timer_pattern(self):
        definition, _ = graph.inspect_tag(0x8109635c, self.tags[0x8109635c])
        self.assertEqual(definition["pattern_binding"]["pattern"], "810963c1")
        catalog = dict(game="test", scenario=dict(tag="1", scenes=[]), objects=[])
        result = graph.export(catalog, self.tags, [0x8109635c])
        self.assertIn("810963c1", result["definitions"])
        self.assertEqual([(a["identifier"], a["rate"])
                          for a in result["definitions"]["810963c1"]["actions"]],
                         [("5ce9b348", 5), ("0e6d1bbb", 0)])
        cls, raw, filename = self.tags[0x8109635c]
        blob = bytearray(raw)
        struct.pack_into(">I", blob, 0xb8, 0x8080ffff)
        unknown, edges = graph.inspect_tag(0x8109635c, (cls, blob, filename))
        self.assertTrue(unknown["pattern_binding"]["unresolved"])
        self.assertEqual(edges, [])

    def test_shield_recovery_orders_delay_restoration_and_immunity(self):
        definition, edges = graph.inspect_tag(0x8108e4cb, self.tags[0x8108e4cb])
        event = definition["events"]
        self.assertEqual(event["inputs"][0]["name_hash"], "ddb0f48b")
        self.assertEqual(event["triggers"][0]["range"][1], 0)
        sequence = event["triggers"][1]
        self.assertEqual([(child["group"], child["index"]) for child in sequence["children"]],
                         [("sustained", 0), ("one_shots", 0), ("one_shots", 1)])
        self.assertEqual(event["sustained"][0]["duration_seconds"], [4.5, 4.5])
        self.assertEqual([(tag, relation) for tag, relation, _ in edges],
                         [(0x8108e520, "event_impulse"), (0x8108e5b5, "event_pattern")])
        cls, raw, name = self.tags[0x8108e4cb]
        broken = bytearray(raw)
        # An index into another namespace must not accidentally resolve.
        struct.pack_into(">H", broken, 0x582, 200)
        with self.assertRaisesRegex(ValueError, "child index"):
            graph.inspect_tag(0x8108e4cb, (cls, broken, name))

    def test_sepiks_has_a_once_only_body_death_without_crota_shield_policy(self):
        definition, _ = graph.inspect_tag(0x80cb9a54, self.tags[0x80cb9a54])
        damage = definition["damage"]
        self.assertEqual(damage["shield_sections"], [])
        body = damage["sections"][0]
        self.assertEqual(body["default_damage_scale"], 1)
        response, = body["responses"]
        self.assertEqual(response["vitality_threshold"], 0)
        self.assertEqual(response["crossing_direction"], "decreasing")
        self.assertTrue(response["once_per_component"])
        self.assertTrue(response["actions"][0]["request_death"])
        self.assertEqual(response["actions"][0]["unknown_flags"], 2)

    def test_oversoul_destruction_separates_death_from_attached_effect(self):
        # Native00442468 and0043ae6c independently establish these effects;
        # neither the entity name nor an on-screen disappearance proves death.
        definition, edges = graph.inspect_tag(0x8108e461, self.tags[0x8108e461])
        response, = definition["damage"]["sections"][0]["responses"]
        death, child = response["actions"]
        self.assertEqual(death["kind"], "damage_death_request")
        self.assertTrue(death["request_death"])
        self.assertEqual(death["unknown_flags"], 0)
        self.assertEqual(child["kind"], "replace_retained_child")
        self.assertEqual((child["entity"], child["child_slot"], child["use_damage_instigator"]),
                         ("8108e506", 0, False))
        self.assertIn((0x8108e506, "damage_response_entity", child["offset"] + 4), edges)
        # Unknown bits must survive analysis without acquiring guessed names.
        cls, raw, name = self.tags[0x8108e461]
        blob = bytearray(raw)
        blob[death["offset"]] |= 0x80
        changed, _ = graph.inspect_tag(0x8108e461, (cls, blob, name))
        action = changed["damage"]["sections"][0]["responses"][0]["actions"][0]
        self.assertTrue(action["request_death"])
        self.assertTrue(action["unresolved"])
        self.assertEqual(action["unknown_flags"], 0x80)

    def test_corrupt_pointer_and_array_class_fail_without_scanning_a_replacement(self):
        for offset, value in [(0x24, 0x7fffffff), (0x74, 0x80800070), (0, 0)]:
            blob = bytearray(self.tags[0x8108e530][1])
            struct.pack_into(">I", blob, offset, value)
            with self.subTest(offset=offset), self.assertRaises(ValueError):
                graph.parse_pattern(blob)

    def test_unknown_actions_stay_unresolved_and_missing_edges_stay_visible(self):
        blob = bytearray(self.tags[0x810963c1][1])
        struct.pack_into(">I", blob, 0x30, 0x8080ffff)
        action = graph.parse_pattern(blob)[0]
        self.assertTrue(action["unresolved"])
        self.assertNotIn("kind", action)
        catalog = dict(game="test", scenario=dict(tag="1", scenes=[]), objects=[])
        tags = copy.copy(self.tags)
        del tags[0x8166a3a1]
        result = graph.export(catalog, tags, [0x810962aa])
        self.assertIn(dict(tag="8166a3a1", reason="missing_explicit_reference"), result["unresolved"])

    def test_partial_extract_preserves_missing_controller_and_available_graph(self):
        catalog = dict(game="test", scenario=dict(tag="80d54fdb", scenes=[
            dict(state_hash="12345678", map_bubble=9, state_index=72,
                 objects=["80d576d0"])]), objects=[dict(
            tag="80d576d0",
            slots=[dict(key="41a5545b", variant=24, index=75,
                        name="pf_miasma.ho_blight_floor_status_vol_left")],
            placements=[dict(map_bubble=9, placed_tags=[],
                             entity_placement_tag="ffffffff", phase_hash="12345678",
                             bindings=[dict(config_tag="80d576de", key="41a5545b",
                                            variant=24, index=75, descriptor_offset=16,
                                            component_class="80800740")])])])
        result = graph.export(catalog, self.tags, [0x8109635c])
        controller, = result["controllers"]
        self.assertEqual(controller["name"], "pf_miasma.ho_blight_floor_status_vol_left")
        self.assertEqual(controller["unresolved"], "missing_controller_definition")
        self.assertNotIn("sensor_reference_candidates", controller)
        self.assertIn(dict(tag="80d576de", reason="missing_explicit_reference"),
                      result["unresolved"])
        self.assertIn("810963c1", result["definitions"])


if __name__ == "__main__":
    unittest.main()
