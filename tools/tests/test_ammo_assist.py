import io
import json
import sys
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from rpcs3_ammo_assist import refill_reserves
from rpcs3_assist_probe import AssistSuspended
from rpcs3_weapon_ammo import read_weapons
from test_weapon_ammo import Snapshot


class WritableSnapshot(Snapshot):
    def __init__(self):
        super().__init__()
        self.writes = []

    def write_many(self, requests):
        for kind, address, value in requests:
            if kind != "write32":
                raise AssertionError(kind)
            self.writes.append((address, value))
            self.store(address, [value])

    def observe(self):
        return read_weapons(self, self.owner, self.selector_handle)


class AmmoAssistTest(unittest.TestCase):
    def test_refill_preserves_loaded_shot_and_requires_native_reload(self):
        client = WritableSnapshot()
        before = client.observe()
        log = io.StringIO()
        self.assertTrue(refill_reserves(client, before, log))
        after = client.observe()
        self.assertEqual([(w["loaded"], w["reserve"]) for w in after["weapons"]],
                         [(72, 643), (3, 13), (1, 3)])
        self.assertEqual(len(client.writes), 1)
        self.assertEqual([json.loads(line)["status"] for line in log.getvalue().splitlines()],
                         ["planned", "written"])
        self.assertFalse(refill_reserves(client, after, log))
        self.assertEqual(len(client.writes), 1)

    def test_reused_owner_never_writes(self):
        client = WritableSnapshot()
        before = client.observe()
        weapon = client.fixture["weapons"][2]
        client.store(int(weapon["entity_address"], 16) + 12,
                     [weapon["entity_owner"] ^ 0x2000])
        log = io.StringIO()
        with self.assertRaises(RuntimeError):
            refill_reserves(client, before, log)
        self.assertEqual(client.writes, [])
        self.assertEqual(log.getvalue(), "")

    def test_partial_write_failure_retains_plan_without_retry(self):
        client = WritableSnapshot()
        before = client.observe()
        original = client.write_many

        def fail_after_write(requests):
            original(requests)
            raise OSError("connection lost after possible write")

        client.write_many = fail_after_write
        log = io.StringIO()
        with self.assertRaises(OSError):
            refill_reserves(client, before, log)
        self.assertEqual(len(client.writes), 1)
        self.assertEqual([json.loads(line)["status"] for line in log.getvalue().splitlines()],
                         ["planned"])

    def test_firing_race_suspends_before_write_and_fresh_sample_can_refill(self):
        client = WritableSnapshot()
        before = client.observe()
        primary = before["weapons"][0]
        client.store(primary["magazine_address"] + 0x188, [primary["loaded"] - 1])
        log = io.StringIO()
        with self.assertRaises(AssistSuspended):
            refill_reserves(client, before, log)
        self.assertEqual(client.writes, [])
        self.assertEqual(log.getvalue(), "")
        self.assertTrue(refill_reserves(client, client.observe(), log))
        after = client.observe()["weapons"][0]
        self.assertEqual(after["loaded"], primary["loaded"] - 1)
        self.assertEqual(after["reserve"], 644)


if __name__ == "__main__":
    unittest.main()
