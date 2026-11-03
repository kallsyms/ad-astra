"""Moving observations retain ownership without granting relocation eligibility."""
import copy
from pathlib import Path
import struct
import sys
from types import SimpleNamespace
import unittest
from unittest.mock import patch

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
import rpcs3_memory as memory


class BodyMemory:
    table = 0x602AE300
    owner = 0x24FB8000
    component = 0x60522470
    bodies = 0x32653D40
    body = 0x3265A000
    address = table + 0x90

    def __init__(self):
        self.header = [self.table, 0xC0, self.owner, self.bodies, 1]
        self.positions = [[1.5, 2, 3, 0], [1.3, 2, 4.11, 25], [1.5, 2, 4.11, 0]]
        self.quaternion = [0, 0, 0, 1]
        self.header_reads = 0
        self.body_reads = 0
        self.change_header = False
        self.change_body = False

    def read_many(self, requests):
        if requests[0][1] == 0x01A1D9E8:
            self.header_reads += 1
            result = list(self.header)
            if self.change_header and self.header_reads == 2:
                result[2] += 0x2000  # Same slot, another full generation.
            return result
        words = {}
        for offset, values in zip((0x120, 0x130, 0x140, 0x160), self.positions + [self.quaternion]):
            for i, value in enumerate(values):
                words[self.body + offset + 4 * i] = struct.unpack(">I", struct.pack(">f", value))[0]
        return [words[address] for kind, address in requests]

    def read(self, kind, address):
        if (kind, address) != ("read32", self.bodies + 0x60):
            raise AssertionError("unexpected body pointer read")
        self.body_reads += 1
        return self.body + (16 if self.change_body and self.body_reads == 2 else 0)

    def write_many(self, requests):
        raise AssertionError("observer must not write")


class MotionObserverTests(unittest.TestCase):
    def setUp(self):
        self.client = BodyMemory()
        self.life = {"process": (123, 10), "owner": self.client.owner, "uuid": "game"}
        self.before = {"address": self.client.address, "position": [1, 2, 3],
                       "uuid": "game", "camera": {"camera_mode": 4, "position": [1, 2, 4.65]}}
        self.after = copy.deepcopy(self.before)
        self.after["position"] = [2, 2, 3]

    def observe(self, lifetime=None):
        with patch.object(memory, "relocation_lifetime", side_effect=lifetime or [
                (self.life, self.client.address), (self.life, self.client.address)]) as fence, \
             patch.object(memory, "actor_snapshot", side_effect=[self.before, self.after]), \
             patch.object(memory, "discover_physics_component", side_effect=AssertionError("must not scan")):
            result = memory.observe_actor_motion(self.client, self.client.component, self.client.owner)
        fence.assert_called_with(self.client, expected=self.life)
        return result

    def test_moving_history_is_observed_without_relocation_permission(self):
        result = self.observe()
        self.assertEqual(result["position"], [2, 2, 3])
        self.assertTrue(result["motion_observation"]["coherent"])
        self.assertFalse(result["motion_observation"]["relocation_eligible"])
        self.assertNotEqual(result["physics"]["positions"][1][:3],
                            result["physics"]["positions"][2][:3])

    def test_movement_during_prior_discovery_does_not_reuse_its_pose(self):
        original = copy.deepcopy(self.before)

        def discovery(client, observed):
            self.assertEqual(observed["position"], [1, 2, 3])
            self.before["position"] = [11, 2, 3]
            self.after["position"] = [12, 2, 3]
            self.client.positions[0][0] = 11.5
            return self.client.component

        with patch.object(memory, "discover_physics_component", side_effect=discovery) as discover:
            component = memory.discover_physics_component(self.client, original)
        self.assertEqual(component, self.client.component)
        self.assertEqual(discover.call_count, 1)
        result = self.observe()
        self.assertEqual(result["motion_observation"]["root_before"], [11, 2, 3])
        self.assertEqual(result["position"], [12, 2, 3])
        self.assertTrue(result["motion_observation"]["coherent"])

    def test_same_slot_foreign_generation_refuses(self):
        self.client.header[2] += 0x2000
        with self.assertRaisesRegex(memory.PhysicsOwnerMismatch, "full owner"):
            self.observe()
        self.assertEqual(self.client.body_reads, 0)

    def test_late_header_and_body_pointer_changes_refuse(self):
        for field in ("change_header", "change_body"):
            with self.subTest(field=field):
                self.client = BodyMemory()
                setattr(self.client, field, True)
                with self.assertRaisesRegex(memory.PhysicsOwnerMismatch, "changed during"):
                    self.observe()

    def test_late_lifetime_and_root_changes_refuse(self):
        for final in (RuntimeError("player lifetime changed"),
                      (self.life, self.client.address + 0xC0)):
            with self.subTest(final=final), self.assertRaises(RuntimeError):
                self.observe([(self.life, self.client.address), final])

    def test_unbracketed_motion_is_explicitly_unavailable(self):
        self.client.positions[0][0] = 99
        result = self.observe()
        self.assertFalse(result["motion_observation"]["coherent"])
        self.assertFalse(result["motion_observation"]["relocation_eligible"])

    def test_malformed_body_table_and_nonfinite_state_refuse(self):
        for kind in ("slot", "nonfinite"):
            with self.subTest(kind=kind):
                self.client = BodyMemory()
                if kind == "slot":
                    self.client.header[3] = 0x3FFFFFF0
                else:
                    self.client.positions[0][0] = float("nan")
                with self.assertRaises(RuntimeError):
                    self.observe()

    def test_cli_read_only_path_uses_exact_component_owner(self):
        args = SimpleNamespace(ipc_port=28012, address="auto", position=None, angles=None,
                               observe_motion=True, physics_component=self.client.component,
                               expect_owner=self.client.owner)
        with patch("rpcs3ctl.PineClient", return_value=self.client), \
             patch.object(memory, "observe_actor_motion", return_value={"motion_observation": {"coherent": False}}) as observe, \
             unittest.mock.patch("sys.stdout"):
            self.assertEqual(memory.actor(args), 0)
        observe.assert_called_once_with(self.client, self.client.component, self.client.owner)

    def test_original_relocation_guard_still_rejects_moving_history(self):
        observed = copy.deepcopy(self.before)
        observed["position"] = [1.5, 2, 3]
        observed["camera"]["position"] = [1.5, 2, 4.65]
        with self.assertRaisesRegex(RuntimeError, "stationary"):
            memory.physics_snapshot(self.client, observed, self.client.component)

    def test_cli_requires_explicit_owner_component_and_forbids_writes(self):
        base = dict(ipc_port=28012, address="auto", physics_component=self.client.component,
                    expect_owner=self.client.owner, position=None, angles=None, observe_motion=True)
        for change in ({"position": [1, 2, 3]}, {"angles": [0, 0]},
                       {"physics_component": "auto"}, {"expect_owner": None},
                       {"expect_owner": 0}, {"address": self.client.address}):
            with self.subTest(change=change), patch("rpcs3ctl.PineClient") as pine, \
                 self.assertRaises(ValueError):
                memory.actor(SimpleNamespace(**(base | change)))
            pine.assert_not_called()


if __name__ == "__main__":
    unittest.main()
