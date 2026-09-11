import contextlib
import io
import json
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
    def test_physics_requires_local_owner_and_stationary_motion_history(self):
        from unittest.mock import Mock

        client = Mock()
        observed = {"address": 0x602AE390, "position": [1, 2, 3]}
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
                return_value={"camera_mode": 0, "player_index": 0},
            ),
            patch(
                "rpcs3_memory.floats",
                side_effect=[[1, 2, 4.65], [0, 0, 0, 1, 20, 2, 3, 1]],
            ),
        ):
            with self.assertRaisesRegex(RuntimeError, "local player's root"):
                actor_snapshot(client, 0x602AE390)
        client.write_many.assert_not_called()

    def test_position_probe_requires_opt_in_and_never_claims_relocation(self):
        before = {"position": [1, 2, 3], "uuid": "game"}
        after = {"position": [2, 3, 4], "uuid": "game"}
        with (
            tempfile.TemporaryDirectory() as tmp,
            patch("rpcs3ctl.PineClient") as client,
        ):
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
