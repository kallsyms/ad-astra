#!/usr/bin/env python3
"""Finite mocked registry snapshots and refusal invariants; no emulator."""
import importlib.util
import json
from pathlib import Path
import unittest

ROOT = Path(__file__).resolve().parent
spec = importlib.util.spec_from_file_location("gear021", ROOT / "read_player_gear_registry021.py")
gear = importlib.util.module_from_spec(spec)
spec.loader.exec_module(gear)


class Memory:
    def __init__(self):
        self.data = {}
        self.calls = 0
        self.on_read = None

    def put(self, address, values):
        for index, value in enumerate(values):
            self.data[address + 4 * index] = value

    def read_many(self, operations):
        self.calls += 1
        if self.on_read:
            self.on_read(self, operations)
        assert all(operation == "read32" for operation, _ in operations)
        return [self.data[address] for _, address in operations]


def fixture():
    authored = json.loads((ROOT / "root-child-source-fixture021.json").read_bytes())
    client = Memory()
    data, facade, bitset, bitmap = 0x30000000, 0x30010000, 0x30020000, 0x30030000
    component_table, entity_table = 0x30040000, 0x30050000
    token = authored["child"]["expected_token"]
    root_token = authored["root"]["expected_token"]
    owner, registration = authored["entity_owner"], 0x08802000
    body, root_body = authored["child"]["address"], authored["root"]["address"]
    client.put(gear.REGISTRY, [facade, 0, data, 12, 79, 1, 8, 12, 0xFFFFFFFF, 0, 0, 0, 1, 0, 0, 0])
    client.put(facade, [data, 0, bitset, 0, 12, 0, (78 << 16) | 79, 0])
    client.put(bitset, [3, 96, bitmap])
    client.put(bitmap, [1, 0, 0])
    client.put(data, [0, token, 17])
    client.put(gear.COMPONENT_POOL, [0, 0, component_table, 24, 8192, 0, 4, 24,
                                    0xFFFFFFFF, 0xFFFFFFFF, 0, 0, authored["pool_identity"], 0, 0, 0])
    client.put(gear.ENTITY_POOL, [0, 0, entity_table, 0xC0, 64, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0])
    root_slot = component_table + authored["root"]["index"] * 24
    child_slot = component_table + authored["child"]["index"] * 24
    client.put(root_slot, [0, authored["root"]["counter"], (root_slot - root_body) & 0xFFFFFFFF,
                           owner, 0, gear.ABSENT])
    client.put(child_slot, [0, authored["child"]["counter"], (child_slot - body) & 0xFFFFFFFF,
                            root_token, 0, gear.ABSENT])
    client.put(root_body, authored["root"]["runtime_prefix"])
    words = [0] * (0x230 // 4)
    words[5], words[7] = token, owner
    words[0x14C // 4] = token
    words[0x1F4 // 4], words[0x1FC // 4] = 0x1234, gear.ABSENT
    words[0x20C // 4] = gear.ABSENT
    words[0x228 // 4] = registration
    words[0x22C // 4] = 0x01010000
    client.put(body, words)
    entity = entity_table + 2 * 0xC0
    client.put(entity, [0, 0, 0, owner])
    client.put(entity + 0x3C, [root_token])
    client.put(gear.PLAYER_CACHE_REFERENCE, [0x1234])
    client.put(0x004C71CC, [0x909D0004, 0x38C0007F, 0x90BD00AC])
    for address, value in gear.CODE_GUARDS.items():
        client.put(address, [value])
    return client, dict(data=data, facade=facade, bitmap=bitmap, body=body,
                        entity=entity, token=token, owner=owner, root_token=root_token,
                        root_slot=root_slot, child_slot=child_slot, root_body=root_body)


IDENTITY = dict(pid=27, start_ticks=1234, uuid="fixture", title="NPUB31202")


class RegistryChecks(unittest.TestCase):
    def observe(self, client):
        return gear.snapshot(client, lambda: dict(IDENTITY))

    def test_stable_complete_candidate_and_no_ownership_label(self):
        client, roots = fixture()
        result = self.observe(client)
        self.assertEqual(len(result["registered_records"]), 1)
        self.assertEqual(len(result["player_candidates"]), 1)
        candidate = result["player_candidates"][0]
        self.assertEqual(candidate["component_token"], roots["token"])
        self.assertEqual(candidate["entity_owner"], roots["owner"])
        self.assertEqual(candidate["material_interface"]["status"], "empty_cached_view")
        self.assertEqual(result["writes"], 0)
        self.assertNotIn("avatar", candidate)
        self.assertEqual(gear.compare(result, result)[0]["change"], "unchanged")

    def test_uninitialized_component_view_is_retained_without_following(self):
        client, roots = fixture()
        client.put(roots["body"] + 0x22C, [0x01000000])
        client.put(roots["body"] + 0x20C, [0])
        result = self.observe(client)
        self.assertEqual(result["player_candidates"][0]["material_interface"]["status"],
                         "uninitialized_cached_view")

    def test_complete_empty_registry(self):
        client, roots = fixture()
        client.put(roots["facade"] + 24, [(79 << 16) | 79])
        client.put(roots["bitmap"], [0, 0, 0])
        self.assertEqual(self.observe(client)["player_candidates"], [])

    def test_nonplayer_row_is_retained_without_following_token(self):
        client, roots = fixture()
        client.put(roots["data"], [4, gear.ABSENT])
        result = self.observe(client)
        self.assertEqual(result["registered_records"][0]["registration_type"], 4)
        self.assertEqual(result["player_candidates"], [])

    def test_refusals(self):
        cases = {
            "count": lambda c, r: c.put(r["facade"] + 24, [(77 << 16) | 79]),
            "tail_bit": lambda c, r: c.put(r["bitmap"] + 8, [1 << 15]),
            "registry_extent": lambda c, r: c.put(gear.REGISTRY + 16, [80]),
            "counter_extent": lambda c, r: c.put(gear.REGISTRY + 24, [12]),
            "component_generation": lambda c, r: c.put(r["body"] + 20, [r["token"] + 0x2000]),
            "entity_generation": lambda c, r: c.put(r["entity"] + 12, [r["owner"] + 0x2000]),
            "back_reference": lambda c, r: c.put(r["body"] + 0x228, [0x6001]),
            "common_reference": lambda c, r: c.put(r["body"] + 0x14C, [0x2002]),
            "source_code": lambda c, r: c.put(0x004C71CC, [0]),
        }
        for name, corrupt in cases.items():
            with self.subTest(name=name):
                client, roots = fixture()
                corrupt(client, roots)
                with self.assertRaises(ValueError):
                    self.observe(client)

    def test_stale_registry_counter_and_body_recheck_refuse(self):
        for target in ("counter", "body"):
            with self.subTest(target=target):
                client, roots = fixture()
                location = roots["data"] + 8 if target == "counter" else roots["body"] + 0x48
                seen = 0
                def change(memory, operations):
                    nonlocal seen
                    if ("read32", location) in operations:
                        seen += 1
                        if seen == 2:
                            memory.data[location] += 1
                client.on_read = change
                with self.assertRaisesRegex(ValueError, "changed"):
                    self.observe(client)

    def test_lifetime_and_duplicate_component_refuse(self):
        client, roots = fixture()
        count = 0
        def identity():
            nonlocal count
            count += 1
            return {**IDENTITY, "start_ticks": 1234 + count}
        with self.assertRaisesRegex(ValueError, "identity changed"):
            gear.snapshot(client, identity)
        client, roots = fixture()
        client.put(roots["facade"] + 24, [(77 << 16) | 79])
        client.put(roots["bitmap"], [3, 0, 0])
        client.put(roots["data"] + 12, [0, roots["token"], 18])
        with self.assertRaisesRegex(ValueError, "duplicate"):
            self.observe(client)

    def test_cached_interface_owner_and_comparison_keep_candidates(self):
        client, roots = fixture()
        # This existing typed view refers back to the same owned component.
        client.put(roots["body"] + 0x20C, [roots["root_token"]])
        before = self.observe(client)
        self.assertEqual(before["player_candidates"][0]["material_interface"]["status"],
                         "cached_root_in_owned_entity_chain")
        client.put(roots["body"] + 0x48, [99])
        after = self.observe(client)
        self.assertEqual(gear.compare(before, after)[0]["change"], "changed")
        self.assertEqual(len(gear.compare(before, after)), 1)

    def test_foreign_cached_material_object_refuses(self):
        client, roots = fixture()
        client.put(roots["body"] + 0x20C, [0x0C046005])
        with self.assertRaisesRegex(ValueError, "outside owned entity chain"):
            self.observe(client)

    def test_root_prefix_is_not_a_child_token_or_owner_field(self):
        client, roots = fixture()
        client.put(roots["body"] + 0x20C, [roots["root_token"]])
        result = self.observe(client)
        material = result["player_candidates"][0]["material_interface"]
        self.assertEqual(material["status"], "cached_root_in_owned_entity_chain")
        self.assertEqual(material["object_header"][5], 0x0BADF00D)
        self.assertNotEqual(material["object_header"][5], roots["root_token"])
        self.assertNotEqual(material["object_header"][7], roots["owner"])

    def test_pool_counter_and_child_prefix_diagnostics_are_preserved(self):
        for mode in ("counter", "prefix"):
            with self.subTest(mode=mode):
                client, roots = fixture()
                diagnostic = {}
                if mode == "counter":
                    client.put(roots["child_slot"] + 4, [24])
                else:
                    client.put(roots["body"] + 0x14, [0xDEADBEEF])
                with self.assertRaises(ValueError):
                    gear.snapshot(client, lambda: dict(IDENTITY), diagnostic)
                attempt = diagnostic["object_attempts"][0]
                self.assertEqual(attempt["token"], roots["token"])
                self.assertEqual(len(attempt["slot_words"]), 6)
                if mode == "counter":
                    self.assertEqual(attempt["counter"], 24)
                    self.assertNotEqual(attempt["expected_token"], attempt["token"])
                else:
                    self.assertEqual(attempt["prefix_words"][5], 0xDEADBEEF)

    def test_owned_root_chain_cycle_refuses(self):
        client, roots = fixture()
        client.put(roots["root_slot"] + 0x14, [roots["root_token"]])
        with self.assertRaisesRegex(ValueError, "cycle"):
            self.observe(client)

    def test_independent_native_registration_token_forms(self):
        self.assertEqual(gear.registration_handle(0x12, 0x6B, 3), 0x35824003)
        self.assertEqual(gear.registration_handle(0x40001234, 5, 7), 0xAA468007)

    def test_bound_and_refused_comparison(self):
        client, _ = fixture()
        old = gear.MAX_BYTES
        try:
            gear.MAX_BYTES = 16
            with self.assertRaisesRegex(ValueError, "limit"):
                self.observe(client)
        finally:
            gear.MAX_BYTES = old
        with self.assertRaises(ValueError):
            gear.compare({"status": "refused_diagnostic_only"}, {})


if __name__ == "__main__":
    suite = unittest.defaultTestLoader.loadTestsFromTestCase(RegistryChecks)
    result = unittest.TextTestRunner(verbosity=2).run(suite)
    receipt = dict(tests_run=result.testsRun, errors=len(result.errors),
                   failures=len(result.failures), successful=result.wasSuccessful(),
                   runtime_actions=0)
    print(json.dumps(receipt))
    raise SystemExit(0 if result.wasSuccessful() else 1)
