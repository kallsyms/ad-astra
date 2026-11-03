#!/usr/bin/env python3
"""Narrow fake-memory refusal controls for the exact read-only receiver."""
import copy
import importlib.util
from pathlib import Path
import struct
import unittest

spec = importlib.util.spec_from_file_location("timer_reader", Path(__file__).with_name("object-timer-reader009.py"))
m = importlib.util.module_from_spec(spec)
spec.loader.exec_module(m)


class Memory:
    def __init__(self):
        self.values = {}
        self.hook = None

    def read(self, kind, address):
        if self.hook:
            self.hook(kind, address)
        return self.values[(kind, address)]

    def read_many(self, requests):
        return [self.read(*r) for r in requests]

    def query_string(self, name):
        return {"uuid": m.UUID, "id": "NPUB31202", "game-version": "01.24"}[name]

    def status(self):
        return {"status": "running"}

    def set(self, address, value, kind="read32"):
        self.values[(kind, address)] = value


def fixture():
    c = Memory()
    address, owner, handle = 0x60004000, 0x123456, 0x456789
    for off, value in zip((0, 4, 8, 0x14, 0x1C), (m.TIMER, 0x144, m.SCHEMA, handle, owner)):
        c.set(address + off, value)
    for off, value in zip((0x20, 0x24, 0x40), (1, 1, 0)):
        c.set(address + off, value, "read8")
    for index, value in enumerate((0, 300, 0, 300, 42, 0)):
        c.set(address + 0x28 + 4 * index, value)
    for off in (0x64, 0x8C, 0xB4):
        c.set(address + off, m.ABSENT)
    for off in (0xE8, 0xEC):
        c.set(address + off, 0)
    mapping, rows, local, header, data = 0x30001000, 0x60010000, 0x30002000, 0x30020000, 0x61000000
    for ptr, value in ((0x01A1D714, mapping), (0x01A1D728, rows), (0x01A1D72C, 0x1B0),
                       (0x01B294F0, local), (0x01B29450, header), (header + 4, data)):
        c.set(ptr, value)
    for index in range(20):
        c.set(mapping + 8 + 4 * index, owner if index == 0 else m.ABSENT)
    c.set(rows + 0x18, m.CHARACTER, "read64")
    c.set(rows + 0x4C, 0x20000)
    c.set(local + 0xC, 0x20000)
    c.set(local + 0xCC, 0x20000)
    c.set(local + 0xD4, 1, "read8")
    c.set(data + 0xC, 0x20000)
    c.set(data + 0x644, owner)
    c.set(0x01AB6710, 0x30030000)
    c.set(0x30030004, 30)
    c.set(0x30030008, struct.unpack(">I", struct.pack(">f", 1 / 30))[0])
    c.set(0x3003000C, 1000)
    c.set(0x01ABC8AC, 0x30040000)
    c.set(0x30040090, 32)
    resource, sensor = 0x60050000, 0x60051000
    c.set(resource + 0x110, 8)
    c.set(resource + 0x114, 1, "read8")
    e = dict(key="f8b8a075", variant=4, index=3, resource_handle=0x2244,
             resource_address=resource, sensor_address=sensor, auth_schema="808007d9",
             sense_schema="80800387", activity=4, initial_pending=False, update_pending=False)
    actor = dict(uuid=m.UUID, position=[1., 2., 3.], angles=[0., 0.],
                 camera=dict(camera_mode=4, player_index=0))
    deps = dict(identity=lambda: (12, 345), verify_peer=lambda port, pid: None,
                player_snapshot=lambda client, guardian: (copy.deepcopy(actor), owner),
                cache_snapshot=lambda client: dict(health=85., shield=82.5, maximum_health=85.,
                                                  maximum_shield=82.5, camera_mode=4, player_index=0),
                catalog=lambda client: dict(activity_registry=4, sensors=[copy.deepcopy(e)]),
                read_target=lambda client, entry, config: dict(entity_handle=f"{owner:08x}", sensed_has_live_entity=True),
                resolve=lambda client, h: address)
    binding = dict(process=[12, 345], guardian=owner, activity_registry=4, entry=e,
                   target_owner=f"{owner:08x}", generation=8, sample_tick=42,
                   timer_handle=handle, pose=[1., 2., 3.], angles=[0., 0.])
    return c, address, owner, handle, deps, binding


class ReaderTest(unittest.TestCase):
    def test_actual_capture_and_timer(self):
        c, a, o, h, deps, binding = fixture()
        result = m.capture(c, binding, "u", **deps)
        self.assertEqual(result["timer"]["fraction"], 0)
        self.assertEqual(result["clock"]["hz"], 30)
        self.assertEqual(result["living"]["character"], f"{m.CHARACTER:016x}")
        self.assertEqual(result["memory_writes"], 0)

    def test_receiver_header_owner_null_callbacks_and_output_refusals(self):
        for off, value in ((0, 123), (4, 0x148), (8, 0x8080215B), (0x14, 2), (0x1C, 1),
                           (0x64, 0), (0x8C, 0), (0xB4, 0), (0xE8, 0x7FC00000)):
            with self.subTest(offset=hex(off)):
                c, a, o, h, deps, binding = fixture()
                c.set(a + off, value)
                with self.assertRaises(RuntimeError):
                    m.timer_state(c, a, o, h, deps["resolve"])

    def test_whole_receiver_race_discard(self):
        for off, kind, value in ((0x20, "read8", 0), (0x28, "read32", 1),
                                 (0xB4, "read32", 0), (0, "read32", 0)):
            with self.subTest(offset=hex(off)):
                c, a, o, h, deps, binding = fixture()
                count = 0
                def resolve(client, handle):
                    nonlocal count
                    count += 1
                    if count == 2:
                        c.set(a + off, value, kind)
                    return a
                with self.assertRaises(RuntimeError):
                    m.timer_state(c, a, o, h, resolve)

    def test_receiver_compaction_refuses_old_tail(self):
        c, a, o, h, deps, binding = fixture()
        calls = iter((a, a + 0x100))
        with self.assertRaises(RuntimeError):
            m.timer_state(c, a, o, h, lambda *_: next(calls))

    def test_living_body_hid_character_and_health_refusals(self):
        cases = [("read32", 0x61000644, m.ABSENT),
                 ("read32", 0x300020CC, 1), ("read8", 0x300020D4, 0),
                 ("read64", 0x60010018, m.CHARACTER + 1)]
        for kind, address, value in cases:
            with self.subTest(address=hex(address)):
                c, a, o, h, deps, binding = fixture()
                c.set(address, value, kind)
                with self.assertRaises(RuntimeError):
                    m.living(c, o, player_snapshot=deps["player_snapshot"], cache_snapshot=deps["cache_snapshot"])
        c, a, o, h, deps, binding = fixture()
        cache = deps["cache_snapshot"](c)
        cache["health"] = 0
        with self.assertRaises(RuntimeError):
            m.living(c, o, player_snapshot=deps["player_snapshot"], cache_snapshot=lambda c: cache)

    def test_final_catalog_and_authority_drift(self):
        for drift in ("entry", "core", "callback", "guardian", "current", "clock"):
            with self.subTest(drift=drift):
                c, a, o, h, deps, binding = fixture()
                original = deps["catalog"]
                count = 0
                def cat(client):
                    nonlocal count
                    count += 1
                    snapshot = original(client)
                    if count == 2:
                        if drift == "entry": snapshot["sensors"][0]["resource_handle"] += 1
                        if drift == "core": c.set(a + 0x28, 99)
                        if drift == "callback": c.set(a + 0x64, 0)
                        if drift == "guardian": c.set(0x30001008, 999)
                        if drift == "current": c.set(0x30040090, 24)
                        if drift == "clock": c.set(0x01AB6710, 0x30030004)
                    return snapshot
                deps["catalog"] = cat
                with self.assertRaises(RuntimeError):
                    m.capture(c, binding, "u", **deps)

    def test_refusal_retains_exact_read_header(self):
        c, a, o, h, deps, binding = fixture()
        c.set(a + 8, 123)
        with self.assertRaises(m.ObservationRefused) as refused:
            m.timer_state(c, a, o, h, deps["resolve"])
        self.assertEqual(refused.exception.partial["header"], [m.TIMER, 0x144, 123, h, o])
        self.assertEqual(refused.exception.partial["address"], a)
        self.assertNotIn("core_words", refused.exception.partial)

    def test_late_catalog_owner_failure_retains_initial_native(self):
        c, a, o, h, deps, binding = fixture()
        original = deps["catalog"]
        count = 0
        def cat(client):
            nonlocal count
            count += 1
            if count == 2: c.set(0x30001008, 999)
            return original(client)
        deps["catalog"] = cat
        with self.assertRaises(m.ObservationRefused) as refused:
            m.capture(c, binding, "u", **deps)
        raw = refused.exception.partial
        self.assertIn("timer", raw)
        self.assertIn("final_selected_entries", raw)
        self.assertIn("nested_refusal", raw)

    def test_authority_pending_is_after_all_source_owner_guards(self):
        for late_drift in (False, True):
            with self.subTest(late_drift=late_drift):
                c, a, o, h, deps, binding = fixture()
                if late_drift:
                    original = deps["catalog"]; count = 0
                    def cat(client):
                        nonlocal count
                        count += 1
                        if count == 2: c.set(0x30040090, 33)
                        return original(client)
                    deps["catalog"] = cat
                with self.assertRaises(m.ObservationRefused) as refused:
                    m.capture(c, binding, "b", **deps)
                self.assertEqual(isinstance(refused.exception, m.TimerAuthorityPending), not late_drift)


if __name__ == "__main__":
    unittest.main(verbosity=2)
