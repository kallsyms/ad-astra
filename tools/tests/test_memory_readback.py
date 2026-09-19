"""Post-write verification is read-only and bounded to the original lifetime."""
import contextlib
import copy
import io
import json
from pathlib import Path
import sys
import tempfile
from types import SimpleNamespace
import unittest
from unittest.mock import Mock, patch

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
import rpcs3_memory as memory


class ReadbackTests(unittest.TestCase):
    def setUp(self):
        self.life = {"process": (123, 10), "owner": 0x15FB8000, "uuid": "test"}
        self.after = {"address": 0x602AE390, "position": [2, 3, 4], "uuid": "test"}
        self.physics = {"component": 0x60522570, "owner": self.life["owner"], "body": 0x3265A000}
        self.client = Mock()

    def readback(self, **kwargs):
        options = dict(auto_address=True, auto_component=True,
                       lifetime=self.life, evidence={})
        options.update(kwargs)
        result = memory.relocation_readback(self.client, self.after["address"],
                                            0x60522470, **options)
        self.client.write_many.assert_not_called()
        return result, options["evidence"]

    def test_auto_component_race_retries_only_reads(self):
        with patch.object(memory, "relocation_lifetime", return_value=(self.life, self.after["address"])), \
             patch.object(memory, "discover_actor_address", return_value=self.after["address"]), \
             patch.object(memory, "actor_snapshot", side_effect=lambda *_: dict(self.after)), \
             patch.object(memory, "discover_physics_component", side_effect=[0x60522470, 0x60522570]) as discover, \
             patch.object(memory, "physics_snapshot", side_effect=[memory.PhysicsOwnerMismatch("physics component belongs to another entity"), self.physics]):
            after, evidence = self.readback()
        self.assertEqual(discover.call_count, 2)
        self.assertEqual(after["physics"]["owner"], self.life["owner"])
        self.assertEqual(evidence["reacquired"]["physics_component"], 0x60522570)
        self.assertEqual(len(evidence["verification_retries"]), 1)

    def test_persistent_race_is_bounded(self):
        with patch.object(memory, "relocation_lifetime", return_value=(self.life, self.after["address"])), \
             patch.object(memory, "discover_actor_address", return_value=self.after["address"]), \
             patch.object(memory, "actor_snapshot", return_value=self.after), \
             patch.object(memory, "discover_physics_component", return_value=0x60522470) as discover, \
             patch.object(memory, "physics_snapshot", side_effect=memory.PhysicsOwnerMismatch("wrong owner")):
            with self.assertRaises(memory.PhysicsOwnerMismatch):
                self.readback()
        self.assertEqual(discover.call_count, 3)
        self.client.write_many.assert_not_called()

    def test_explicit_component_and_unrelated_failures_are_not_retried(self):
        for auto, failure in [(False, memory.PhysicsOwnerMismatch("wrong owner")),
                              (True, RuntimeError("player posture must settle before relocating")),
                              (True, RuntimeError("physics position does not match the local player")),
                              (True, RuntimeError("invalid rigid-body table"))]:
            with self.subTest(error=str(failure)), \
                 patch.object(memory, "relocation_lifetime", return_value=(self.life, self.after["address"])), \
                 patch.object(memory, "discover_actor_address", return_value=self.after["address"]), \
                 patch.object(memory, "actor_snapshot", return_value=self.after), \
                 patch.object(memory, "discover_physics_component", return_value=0x60522470), \
                 patch.object(memory, "physics_snapshot", side_effect=failure) as physics:
                with self.assertRaises(type(failure)):
                    self.readback(auto_component=auto)
                self.assertEqual(physics.call_count, 1)
        self.client.write_many.assert_not_called()

    def test_failed_snapshot_rechecks_lifetime_before_rediscovery(self):
        with patch.object(memory, "relocation_lifetime", side_effect=[
                  (self.life, self.after["address"]), RuntimeError("player lifetime changed")]), \
             patch.object(memory, "discover_actor_address", return_value=self.after["address"]), \
             patch.object(memory, "actor_snapshot", return_value=self.after), \
             patch.object(memory, "discover_physics_component", return_value=0x60522470) as discover, \
             patch.object(memory, "physics_snapshot", side_effect=memory.PhysicsOwnerMismatch("wrong owner")):
            with self.assertRaisesRegex(RuntimeError, "lifetime changed"):
                self.readback()
            discover.assert_called_once()

    def test_actor_root_retry_requires_proven_same_owner_relocation(self):
        moved = self.after["address"] + 0xC0
        for changed in (False, True):
            with self.subTest(changed=changed), \
                 patch.object(memory, "relocation_lifetime", side_effect=[
                     (self.life, self.after["address"]), (self.life, moved if changed else self.after["address"]),
                     (self.life, moved), (self.life, moved)]), \
                 patch.object(memory, "discover_actor_address", side_effect=[self.after["address"], moved]) as discover, \
                 patch.object(memory, "actor_snapshot", side_effect=[memory.ActorRootMismatch("root mismatch"), {**self.after, "address": moved}]), \
                 patch.object(memory, "discover_physics_component", return_value=0x60522570), \
                 patch.object(memory, "physics_snapshot", return_value=self.physics):
                if changed:
                    after, _ = self.readback()
                    self.assertEqual(after["address"], moved)
                else:
                    with self.assertRaises(memory.ActorRootMismatch):
                        self.readback()
                    discover.assert_called_once()

    def test_full_actor_path_never_repeats_write(self):
        before = {**self.after, "position": [1, 2, 3]}
        initial_physics = {**self.physics, "positions": [[1, 2, 3, 0], [1, 2, 4.11, 0], [1, 2, 4.11, 0]]}
        with tempfile.TemporaryDirectory() as folder, \
             patch("rpcs3ctl.PineClient", return_value=self.client), \
             patch.object(memory, "relocation_lifetime", return_value=(self.life, self.after["address"])), \
             patch.object(memory, "discover_actor_address", return_value=self.after["address"]), \
             patch.object(memory, "actor_snapshot", side_effect=[before, dict(self.after), dict(self.after)]), \
             patch.object(memory, "discover_physics_component", side_effect=[0x60522470, 0x60522470, 0x60522570]), \
             patch.object(memory, "physics_snapshot", side_effect=[initial_physics, memory.PhysicsOwnerMismatch("wrong owner"), self.physics]), \
             patch.object(memory.time, "sleep"), contextlib.redirect_stdout(io.StringIO()):
            self.client.status.return_value = {"status": "running"}
            args = SimpleNamespace(ipc_port=28012, address="auto", physics_component="auto",
                                   position=[2, 3, 4], expect=[1, 2, 3], angles=None,
                                   output=str(Path(folder)/"evidence.json"))
            memory.actor(args)
            proof = json.loads(Path(args.output).read_text())
            self.assertEqual(proof["status"], "applied")
            self.assertEqual(len(proof["verification_retries"]), 1)
            self.client.write_many.assert_called_once()

    def test_write_failure_and_unsettled_result_never_repeat_write(self):
        for fail_write in (False, True):
            client = Mock()
            client.status.return_value = {"status": "running"}
            before = {**self.after, "position": [1, 2, 3]}
            bad_after = {**self.after, "position": [6, 3, 4]}
            initial = {**self.physics, "positions": [[1, 2, 3, 0], [1, 2, 4.11, 0], [1, 2, 4.11, 0]]}
            if fail_write:
                client.write_many.side_effect = RuntimeError("PINE write failed")
            with self.subTest(fail_write=fail_write), tempfile.TemporaryDirectory() as folder, \
                 patch("rpcs3ctl.PineClient", return_value=client), \
                 patch.object(memory, "relocation_lifetime", return_value=(self.life, self.after["address"])), \
                 patch.object(memory, "discover_actor_address", return_value=self.after["address"]), \
                 patch.object(memory, "actor_snapshot", return_value=before), \
                 patch.object(memory, "discover_physics_component", return_value=0x60522470), \
                 patch.object(memory, "physics_snapshot", return_value=initial), \
                 patch.object(memory, "relocation_readback", return_value=bad_after) as readback, \
                 patch.object(memory.time, "sleep"), contextlib.redirect_stdout(io.StringIO()):
                args = SimpleNamespace(ipc_port=28012, address="auto", physics_component="auto",
                                       position=[2, 3, 4], expect=[1, 2, 3], angles=None,
                                       output=str(Path(folder)/"evidence.json"))
                message = "PINE write failed" if fail_write else "relocation did not settle"
                with self.assertRaisesRegex(RuntimeError, message):
                    memory.actor(args)
                client.write_many.assert_called_once()
                self.assertEqual(readback.call_count, 0 if fail_write else 1)
                proof = json.loads(Path(args.output).read_text())
                self.assertEqual(proof["status"], "unverified")
                self.assertEqual(proof["failure_phase"], "write" if fail_write else "verification")

    def test_real_lifetime_guard_rejects_owner_process_uuid_and_camera_changes(self):
        client = Mock()
        client.query_string.side_effect = lambda key: {"id": "NPUB31202", "game-version": "01.24", "uuid": "test"}[key]
        client.status.return_value = {"status": "running"}
        for kind in ("owner", "pid", "starttime", "uuid", "camera", "valid"):
            expected = copy.deepcopy(self.life)
            process = self.life["process"]
            owner = self.life["owner"]
            mode = 4
            if kind == "owner": owner += 0x10000  # Same slot, different full generation.
            if kind == "pid": process = (124, 10)
            if kind == "starttime": process = (123, 11)
            if kind == "uuid": expected["uuid"] = "other"
            if kind == "camera": mode = 5
            client.read.side_effect = [0x306E8FB0, owner]
            with self.subTest(kind=kind), \
                 patch("rpcs3_assist_probe.process_identity", return_value=process), \
                 patch.object(memory, "pose_snapshot", return_value={"player_index": 0, "camera_mode": mode}), \
                 patch.object(memory, "referenced_player_transform", return_value=self.after["address"]):
                if kind == "valid":
                    result, _ = memory.relocation_lifetime(client, expected=expected)
                    self.assertEqual(result, self.life)
                else:
                    with self.assertRaises(RuntimeError):
                        memory.relocation_lifetime(client, expected=expected)
        client.write_many.assert_not_called()
