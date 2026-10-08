import copy
import json
from pathlib import Path
import struct
import sys
import unittest

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
import package_encounter_graph as graph
import package_placement


class EncounterGraphTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        source = json.loads((Path(__file__).parent / "fixtures/encounter-patterns.json").read_text())
        cls.tags = {int(tag, 16): (int(row["class_id"], 16), bytes.fromhex(row["hex"]), tag)
                    for tag, row in source["tags"].items()}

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


if __name__ == "__main__":
    unittest.main()
