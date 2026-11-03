import contextlib
import io
import json
import struct
from pathlib import Path
import sys
import tempfile
from types import SimpleNamespace
import unittest
from unittest.mock import patch

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from rpcs3_memory import actor, actor_snapshot, physics_snapshot
from rpcs3_memory_drive import route_legs


class ActorControlTests(unittest.TestCase):
    def test_auto_relocation_revalidates_components_after_compaction(self):
        before = {"address": 0x602AE390, "position": [1, 2, 3], "uuid": "test"}
        after = {"address": 0x602AE450, "position": [2, 3, 4], "uuid": "test"}
        physics = {"component": 0x60522470, "body": 0x3265A000, "owner": 7,
                   "positions": [[1, 2, 3, 0], [1, 2, 4.11, 0], [1, 2, 4.11, 0]]}
        with (
            tempfile.TemporaryDirectory() as folder,
            patch("rpcs3ctl.PineClient") as client,
            patch("rpcs3_memory.actor_snapshot", side_effect=[before, after]),
            patch("rpcs3_memory.discover_actor_address", side_effect=[before["address"], after["address"]]),
            patch("rpcs3_memory.discover_physics_component", side_effect=[0x60522470, 0x60522570]),
            patch("rpcs3_memory.physics_snapshot", side_effect=[physics, {"component": 0x60522570, "owner": 7}]) as snapshot,
            patch("rpcs3_memory.time.sleep"),
            patch("rpcs3_memory.relocation_lifetime", side_effect=lambda client, observed=None, expected=None:
                  ({"process": (123, 10), "owner": 7, "uuid": "test"}, before["address"] if observed else after["address"])),
            contextlib.redirect_stdout(io.StringIO()),
        ):
            client.return_value.status.return_value = {"status": "running"}
            args = SimpleNamespace(ipc_port=28012, address="auto", physics_component="auto",
                position=[2, 3, 4], expect=[1, 2, 3], angles=None,
                output=str(Path(folder)/"write.json"))
            actor(args)
            proof = json.loads(Path(args.output).read_text())
            self.assertEqual(proof["status"], "applied")
            self.assertEqual(proof["reacquired"], {"actor_address": after["address"], "physics_component": 0x60522570})
            snapshot.assert_called_with(client.return_value, after, 0x60522570)
            client.return_value.write_many.assert_called_once()

    def test_actor_discovery_rejects_stale_transform_copies(self):
        from unittest.mock import Mock
        from rpcs3_memory import discover_actor_address

        data = bytearray(3 * 0xC0)
        for i in range(3):
            struct.pack_into(">8f", data, i*0xC0+0x80, 0, 0, 0, 1, 1, 2, 3, 1)
        # Only slot 1 has its own live owner handle. The other rows copy it.
        for i in range(3):
            struct.pack_into(">I", data, i*0xC0+0xC, 0x1EFB8001)
        client = Mock()
        client.read_many.return_value = [0x602AE300, 0xC0, 0x306E8FB0]
        client.read.return_value = 0x12345678
        with (
            patch("rpcs3_memory.sys.platform", "linux"),
            patch("rpcs3_memory.pose_snapshot", return_value={"camera_mode": 4, "player_index": 0}),
            patch("rpcs3_memory.floats", return_value=[1, 2, 4.65]),
            patch("rpcs3ctl.read_pid", return_value=123),
            patch("pathlib.Path.read_text", return_value="rpcs3"),
            patch("pathlib.Path.open", return_value=io.StringIO("vm::g_base_addr = 100000000")),
            patch("rpcs3_memory.os.open", return_value=10),
            patch("rpcs3_memory.os.close"),
            patch("rpcs3_memory.os.pread", side_effect=[bytes.fromhex("12345678"), data]),
            patch("rpcs3_memory.referenced_player_transform", return_value=0x602AE300+0xC0+0x90),
            patch("rpcs3_memory.actor_snapshot"),
        ):
            self.assertEqual(discover_actor_address(client), 0x602AE300+0xC0+0x90)
        client.write_many.assert_not_called()

    def test_sole_nearby_transform_requires_independent_player_identity(self):
        from unittest.mock import Mock
        from rpcs3_memory import discover_actor_address

        table, player = 0x602AE300, 0x306E8FB0
        own_handle = 0x1EFB8000
        for nearby_owner in ("own", "teammate"):
            with self.subTest(nearby_owner=nearby_owner):
                data = bytearray(2 * 0xC0)
                positions = ([1, 2, 3], [20, 2, 3])
                if nearby_owner == "teammate":
                    positions = tuple(reversed(positions))
                for index, position in enumerate(positions):
                    struct.pack_into(">I", data, index*0xC0+0xC, own_handle+index)
                    struct.pack_into(">8f", data, index*0xC0+0x80,
                                     0, 0, 0, 1, *position, 1)
                client = Mock()
                # These are the real independent +DC/+440 player references,
                # followed by their full-generation table check, not head data.
                client.read_many.side_effect = [
                    [table, 0xC0, player], [table, 0xC0, own_handle, own_handle]]
                client.read.side_effect = [0x12345678, own_handle]
                with (
                    patch("rpcs3_memory.sys.platform", "linux"),
                    patch("rpcs3_memory.pose_snapshot", return_value={"camera_mode": 4, "player_index": 0}),
                    patch("rpcs3_memory.floats", return_value=[1, 2, 4.65]),
                    patch("rpcs3ctl.read_pid", return_value=123),
                    patch("pathlib.Path.read_text", return_value="rpcs3"),
                    patch("pathlib.Path.open", return_value=io.StringIO("vm::g_base_addr = 100000000")),
                    patch("rpcs3_memory.os.open", return_value=10),
                    patch("rpcs3_memory.os.close"),
                    patch("rpcs3_memory.os.pread", side_effect=[bytes.fromhex("12345678"), data]),
                    patch("rpcs3_memory.actor_snapshot") as snapshot,
                ):
                    if nearby_owner == "own":
                        self.assertEqual(discover_actor_address(client), table+0x90)
                        snapshot.assert_called_once_with(client, table+0x90)
                    else:
                        with self.assertRaisesRegex(RuntimeError, "referenced player"):
                            discover_actor_address(client)
                        snapshot.assert_not_called()
                client.write_many.assert_not_called()

    def test_no_positional_candidate_keeps_reference_and_nearby_head_guards(self):
        from unittest.mock import Mock
        from rpcs3_memory import discover_actor_address

        table, player = 0x602AE300, 0x306E8FB0
        own_handle = 0x1EFB8000
        for position, accepted in (([1, 2, 3.4], True), ([20, 2, 3], False)):
            with self.subTest(position=position):
                data = bytearray(0xC0)
                struct.pack_into(">I", data, 0xC, own_handle)
                struct.pack_into(">8f", data, 0x80, 0, 0, 0, 1, *position, 1)
                client = Mock()
                client.read_many.side_effect = lambda requests: (
                    [table, 0xC0, player] if len(requests) == 3
                    else [table, 0xC0, own_handle, own_handle])
                client.read.side_effect = lambda kind, address: {
                    0x10000: 0x12345678, table+0xC: own_handle,
                    0x01B28210: player, 0x01B294C4: 0x306E9000}[address]
                client.query_string.side_effect = lambda name: {
                    "id": "NPUB31202", "game-version": "01.24", "uuid": "test"}[name]
                client.status.return_value = {"status": "running"}
                with (
                    patch("rpcs3_memory.sys.platform", "linux"),
                    patch("rpcs3_memory.pose_snapshot", return_value={"camera_mode": 4, "player_index": 0}),
                    patch("rpcs3_memory.floats", side_effect=[
                        [1, 2, 4.65], [1, 2, 4.65], [0, 0, 0, 1, *position, 1], [0, 0]]),
                    patch("rpcs3ctl.read_pid", return_value=123),
                    patch("pathlib.Path.read_text", return_value="rpcs3"),
                    patch("pathlib.Path.open", return_value=io.StringIO("vm::g_base_addr = 100000000")),
                    patch("rpcs3_memory.os.open", return_value=10),
                    patch("rpcs3_memory.os.close"),
                    patch("rpcs3_memory.os.pread", side_effect=[bytes.fromhex("12345678"), data]),
                ):
                    if accepted:
                        self.assertEqual(discover_actor_address(client), table+0x90)
                    else:
                        with self.assertRaisesRegex(RuntimeError, "local player's root"):
                            discover_actor_address(client)
                client.write_many.assert_not_called()

    def test_coincident_live_entities_require_player_reference_match(self):
        from unittest.mock import Mock
        from rpcs3_memory import discover_actor_address
        data = bytearray(2 * 0xC0)
        table = 0x602AE300
        for i in range(2):
            struct.pack_into(">8f", data, i*0xC0+0x80, 0, 0, 0, 1, 1, 2, 3, 1)
            struct.pack_into(">I", data, i*0xC0+0xC, 0x1EFB8000+i)
        client = Mock()
        client.read_many.return_value = [table, 0xC0, 0x306E8FB0]
        client.read.return_value = 0x12345678
        for referenced in [table+0xC0+0x90, table+3*0xC0+0x90]:
            with (
                patch("rpcs3_memory.sys.platform", "linux"),
                patch("rpcs3_memory.pose_snapshot", return_value={"camera_mode": 4, "player_index": 0}),
                patch("rpcs3_memory.floats", return_value=[1, 2, 4.65]),
                patch("rpcs3ctl.read_pid", return_value=123),
                patch("pathlib.Path.read_text", return_value="rpcs3"),
                patch("pathlib.Path.open", return_value=io.StringIO("vm::g_base_addr = 100000000")),
                patch("rpcs3_memory.os.open", return_value=10),
                patch("rpcs3_memory.os.close"),
                patch("rpcs3_memory.os.pread", side_effect=[bytes.fromhex("12345678"), data]),
                patch("rpcs3_memory.referenced_player_transform", return_value=referenced),
                patch("rpcs3_memory.actor_snapshot") as snapshot,
            ):
                if referenced == table+0xC0+0x90:
                    self.assertEqual(discover_actor_address(client), referenced)
                    snapshot.assert_called_once_with(client, referenced)
                else:
                    with self.assertRaisesRegex(RuntimeError, "referenced player"):
                        discover_actor_address(client)
                    snapshot.assert_not_called()
        client.write_many.assert_not_called()

    def test_physics_requires_local_owner_and_stationary_motion_history(self):
        from unittest.mock import Mock

        client = Mock()
        observed = {"address": 0x602AE390, "position": [1, 2, 3],
                    "camera": {"position": [1, 2, 4.65]}}
        client.read_many.return_value = [0x602AE300, 0xC0, 1, 0x32653D40, 0]
        with self.assertRaisesRegex(RuntimeError, "another entity"):
            physics_snapshot(client, observed, 0x60522470)
        client.read.assert_not_called()
        client.read_many.return_value[2] = 0x24FB8000
        client.read.return_value = 0x3265A000
        with patch(
            "rpcs3_memory.floats",
            side_effect=[[1, 2, 3, 0], [1, 2, 4.11, 25], [1, 2, 4.11, 0], [0, 0, 0, 1]],
        ):
            state = physics_snapshot(client, observed, 0x60522470)
            self.assertEqual(state["body"], 0x3265A000)
        # Tower's following camera is not at the player's eye position.
        social = {**observed, "head_position": [1, 2, 4.65],
                  "camera": {"camera_mode": 0, "position": [1, -1, 5]}}
        with patch("rpcs3_memory.floats", side_effect=[
            [1, 2, 3, 0], [1, 2, 4.11, 25], [1, 2, 4.11, 0], [0, 0, 0, 1],
        ]):
            self.assertEqual(physics_snapshot(client, social, 0x60522470)["body"], 0x3265A000)
        with patch(
            "rpcs3_memory.floats",
            side_effect=[
                [1, 2, 3, 0],
                [0.5, 2, 4.11, 25],
                [1, 2, 4.11, 0],
                [0, 0, 0, 1],
            ],
        ):
            with self.assertRaisesRegex(RuntimeError, "stationary"):
                physics_snapshot(client, observed, 0x60522470)

        # The crouched body is valid only with the matching settled eye height.
        for eye_height, center, accepted in [(1.0, .75, True), (1.0, 1.11, False),
                                              (1.65, .75, False), (1.3, .9, False)]:
            observed["camera"]["position"][2] = 3 + eye_height
            with patch("rpcs3_memory.floats", side_effect=[
                [1, 2, 3, 0], [1, 2, 3+center, 25], [1, 2, 3+center, 0], [0, 0, 0, 1],
            ]):
                if accepted:
                    self.assertEqual(physics_snapshot(client, observed, 0x60522470)["owner"], 0x24FB8000)
                else:
                    with self.assertRaises(RuntimeError):
                        physics_snapshot(client, observed, 0x60522470)

    def test_route_rejects_reversed_bubbles_and_unbounded_input(self):
        route = {
            "legs": [
                {
                    "from": 24,
                    "to": 16,
                    "position": [1, 2, 3],
                    "angles": [0, 0],
                    "forward_seconds": 2,
                },
                {
                    "from": 16,
                    "to": 24,
                    "position": [4, 5, 6],
                    "angles": [1, 0],
                    "forward_seconds": 2,
                },
            ]
        }
        self.assertEqual(len(route_legs(route)), 2)
        route["legs"][0]["forward_seconds"] = 60
        with self.assertRaisesRegex(ValueError, "eight seconds"):
            route_legs(route)
        route["legs"].reverse()
        with self.assertRaisesRegex(ValueError, "Plaza"):
            route_legs(route)

    def test_refuses_other_entity_even_with_valid_transform(self):
        from unittest.mock import Mock

        client = Mock()
        client.query_string.side_effect = lambda key: {
            "id": "NPUB31202",
            "game-version": "01.24",
        }[key]
        client.status.return_value = {"status": "running"}
        client.read.return_value = 0x306E8FB0
        with (
            patch(
                "rpcs3_memory.pose_snapshot",
                return_value={"camera_mode": 0, "player_index": 0, "position": [1, 2, 4.65]},
            ),
            patch(
                "rpcs3_memory.floats",
                side_effect=[[1, 2, 4.65], [0, 0, 0, 1, 20, 2, 3, 1]],
            ),
        ):
            with self.assertRaisesRegex(RuntimeError, "following camera owner"):
                actor_snapshot(client, 0x602AE390)
        client.write_many.assert_not_called()

    def test_social_empty_primary_owner_still_requires_live_generation(self):
        from unittest.mock import Mock
        from rpcs3_memory import referenced_player_transform
        client = Mock()
        client.read_many.return_value = [0x602AE300, 0xC0, 0, 0x15FB8000]
        client.read.return_value = 0x15FB8000
        self.assertEqual(referenced_player_transform(client, 0x306E8FB0, social=True), 0x602AE390)
        with self.assertRaisesRegex(RuntimeError, 'do not agree'):
            referenced_player_transform(client, 0x306E8FB0)
        client.read.return_value = 0x25FB8000
        with self.assertRaisesRegex(RuntimeError, 'generation'):
            referenced_player_transform(client, 0x306E8FB0, social=True)
        client.read_many.return_value[2] = 0x25FB8000
        with self.assertRaisesRegex(RuntimeError, 'do not agree'):
            referenced_player_transform(client, 0x306E8FB0, social=True)

    def test_position_probe_requires_opt_in_and_never_claims_relocation(self):
        before = {"position": [1, 2, 3], "uuid": "game"}
        after = {"position": [2, 3, 4], "uuid": "game"}
        with (
            tempfile.TemporaryDirectory() as tmp,
            patch("rpcs3ctl.PineClient") as client,
        ):
            client.return_value.status.return_value = {"status": "running"}
            args = SimpleNamespace(
                ipc_port=28012,
                angles=None,
                expect_angles=None,
                address=0x602AE390,
                position=[2, 3, 4],
                expect=[0, 2, 3],
                output=str(Path(tmp) / "proof.json"),
            )
            with patch("rpcs3_memory.actor_snapshot", return_value=before):
                with self.assertRaisesRegex(RuntimeError, "not authoritative"):
                    actor(args)
                client.return_value.write_many.assert_not_called()
                args.allow_unverified_position = True
                with self.assertRaisesRegex(RuntimeError, "moved since"):
                    actor(args)
            client.return_value.write_many.assert_not_called()
            args.expect = [1, 2, 3]
            with (
                patch("rpcs3_memory.actor_snapshot", side_effect=[before, after]),
                patch("rpcs3_memory.time.sleep"),
                contextlib.redirect_stdout(io.StringIO()),
            ):
                actor(args)
            proof = json.loads(Path(args.output).read_text())
            self.assertEqual(proof["status"], "idle_only_unverified")
            self.assertEqual(
                proof["writes"],
                [
                    ["write32", 0x602AE390, 0x40000000],
                    ["write32", 0x602AE394, 0x40400000],
                    ["write32", 0x602AE398, 0x40800000],
                ],
            )
            self.assertEqual(proof["after"], after)

    def test_failed_readback_distinguishes_completed_write_from_write_failure(self):
        before = {"position": [1, 2, 3], "uuid": "game"}
        for write_fails in (False, True):
            with self.subTest(write_fails=write_fails), tempfile.TemporaryDirectory() as tmp, \
                    patch("rpcs3ctl.PineClient") as client, \
                    patch("rpcs3_memory.time.sleep"), contextlib.redirect_stdout(io.StringIO()):
                client.return_value.status.return_value = {"status": "running"}
                args = SimpleNamespace(ipc_port=28012, angles=None, expect_angles=None,
                                       address=0x602AE390, position=[2, 3, 4], expect=[1, 2, 3],
                                       allow_unverified_position=True, output=str(Path(tmp)/"proof.json"))
                if write_fails:
                    client.return_value.write_many.side_effect = RuntimeError("PINE write failed")
                with patch("rpcs3_memory.actor_snapshot", side_effect=[
                        before, RuntimeError("player must be stationary before relocating")]):
                    message = "PINE write failed" if write_fails else "post-write verification failed"
                    with self.assertRaisesRegex(RuntimeError, message):
                        actor(args)
                client.return_value.write_many.assert_called_once()
                proof = json.loads(Path(args.output).read_text())
                self.assertEqual(proof["status"], "unverified")
                self.assertEqual(proof["write_call_returned"], not write_fails)
                self.assertEqual(proof["failure_phase"], "write" if write_fails else "verification")
