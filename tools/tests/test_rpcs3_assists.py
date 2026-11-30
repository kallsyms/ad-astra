"""Tests for RPCS3 owned-component probe, vitality assist, and super assist."""

import json
from pathlib import Path
import struct
import sys
import tempfile
import unittest
from unittest.mock import Mock, patch

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from rpcs3_assist_probe import (
    AssistReadRace,
    AssistSuspended,
    OwnedComponentProbe,
    player_snapshot,
)
from rpcs3_memory import PlayerReferenceDisagreement
import rpcs3_super_assist as super_assist
from rpcs3_vitality_assist import (
    BASELINE,
    DEFINITION,
    MAX_PREWRITE_LIMIT_TRANSITIONS,
    OFFSETS,
    SCHEMA,
    UUID,
    combined_assistance,
    component_candidates,
    maintain_limits,
    maintained_values,
    planned_values,
    refresh_damage,
)


def float_word(value):
    return struct.unpack(">I", struct.pack(">f", value))[0]


class FakeClock:
    def __init__(self):
        self.now = 0.0

    def read(self):
        return self.now

    def sleep(self, seconds):
        self.now += seconds


class OwnedComponentProbeTests(unittest.TestCase):
    def setUp(self):
        self.component = 0x60388DB0
        self.handle = 0x25FACD24
        tables, data, size = 0x60100000, 0x60200000, 24
        table = tables + ((self.handle >> 13) & 1023) * 64
        self.slot = data + (self.handle & 8191) * size
        self.memory = {
            0x01896D50: 0x60000100,
            0x60000100: tables,
            table + 0x10: data,
            table + 0x30: size,
            table + 0x34: 0xFFFFFFFF,
        }
        self.move(self.component)
        self.client = Mock()
        self.client.read.side_effect = lambda op, address: self.memory[address]
        self.client.read_many.side_effect = lambda ops: [self.memory[addr] for _, addr in ops]
        self.client.status.return_value = {"status": "running"}
        self.client.query_string.side_effect = {
            "uuid": UUID,
            "id": "NPUB31202",
            "game-version": "01.24",
        }.__getitem__
        self.actor = {"uuid": UUID, "camera": {"camera_mode": 4}}
        self.camera = patch(
            "rpcs3_assist_probe.camera_mode",
            side_effect=lambda client: self.actor["camera"]["camera_mode"],
        ).start()
        self.process = patch(
            "rpcs3_assist_probe.process_identity", return_value=(7, 1234)
        ).start()
        self.player = patch(
            "rpcs3_assist_probe.player_snapshot",
            side_effect=lambda client, owner: (self.actor, 123),
        ).start()
        self.addCleanup(patch.stopall)
        self.initial = {"uuid": UUID, "pid": 7, "owner": 123, "component": self.component}
        self.probe = OwnedComponentProbe(self.client, self.initial, DEFINITION, SCHEMA, OFFSETS)

    def move(self, component):
        self.memory[self.slot + 8] = (self.slot - component) & 0xFFFFFFFF
        for offset, value in ((0, DEFINITION), (8, SCHEMA), (0x14, self.handle), (0x1C, 123)):
            self.memory[component + offset] = value
        for offset, value in zip(OFFSETS, (65, 65, 85, 85)):
            self.memory[component + offset] = float_word(value)

    def test_resource_compaction_follows_handle_not_stale_copy(self):
        self.move(0x60400000)
        self.assertEqual(self.probe.read()["component"], 0x60400000)
        with self.assertRaisesRegex(RuntimeError, "moved before write"):
            self.probe.guard({"component": self.component})
        self.client.write_many.assert_not_called()

    def test_handle_generation_owner_schema_pid_and_pid_reuse_fail_closed(self):
        for offset, value in ((0x14, self.handle + 0x800000), (0x1C, 456), (8, 0), (0, 0)):
            previous = self.memory[self.component + offset]
            self.memory[self.component + offset] = value
            with self.assertRaises(RuntimeError):
                self.probe.read()
            self.memory[self.component + offset] = previous
        for identity in ((8, 1234), (7, 5678)):
            self.process.return_value = identity
            with self.assertRaisesRegex(RuntimeError, "emulator lifetime"):
                self.probe.read()
        self.client.write_many.assert_not_called()

    def test_camera_zero_does_not_require_actor_caches_and_resume_never_adopts_owner(self):
        self.actor["camera"]["camera_mode"] = 0
        self.player.side_effect = RuntimeError("player entity references do not agree")
        self.player.reset_mock()
        with self.assertRaises(AssistSuspended):
            self.probe.read()
        self.player.assert_not_called()
        self.actor["camera"]["camera_mode"] = 4
        self.player.side_effect = None
        self.player.return_value = (self.actor, 456)
        with self.assertRaisesRegex(RuntimeError, "player lifetime"):
            self.probe.read()
        self.client.write_many.assert_not_called()

    def test_player_generation_and_executable_guards(self):
        self.player.side_effect = None
        self.player.return_value = (self.actor, 456)
        with self.assertRaisesRegex(RuntimeError, "player lifetime"):
            self.probe.read()
        self.player.return_value = (self.actor, 123)
        self.client.query_string.side_effect = lambda key: "wrong"
        with self.assertRaisesRegex(RuntimeError, "executable"):
            self.probe.read()

    def test_camera_zero_and_pause_suspend_but_death_camera_fails(self):
        self.actor["camera"]["camera_mode"] = 0
        with self.assertRaises(AssistSuspended):
            self.probe.read()
        self.memory[self.component + 8] = 0
        self.player.reset_mock()
        with self.assertRaises(AssistSuspended):
            self.probe.read()
        self.player.assert_not_called()
        self.actor["camera"]["camera_mode"] = 4
        with self.assertRaisesRegex(RuntimeError, "schema"):
            self.probe.read()
        self.memory[self.component + 8] = SCHEMA
        self.actor["camera"]["camera_mode"] = 5
        with self.assertRaises(RuntimeError) as caught:
            self.probe.read()
        self.assertNotIsInstance(caught.exception, AssistSuspended)
        self.client.status.return_value = {"status": "paused"}
        with self.assertRaises(AssistSuspended):
            self.probe.read()
        self.process.return_value = (8, 1234)
        with self.assertRaisesRegex(RuntimeError, "emulator lifetime"):
            self.probe.read()

    def test_same_owner_torn_read_retries_without_any_write(self):
        self.player.side_effect = [AssistReadRace("torn"), (self.actor, 123)]
        with patch("rpcs3_assist_probe.time.sleep") as sleep:
            self.assertEqual(self.probe.read()["read_attempts"], 2)
            sleep.assert_called_once_with(0.05)
        self.client.write_many.assert_not_called()

    def test_recheck_relocation_restarts_full_probe_before_returning(self):
        self.player.side_effect = player_snapshot
        old, moved, player = 0x60000090, 0x60001090, 0x60110000
        self.memory.update({0x01B28210: player, old - 0x90 + 0xC: 123, moved - 0x90 + 0xC: 123})
        with (
            patch(
                "rpcs3_memory.pose_snapshot",
                return_value={"player_index": 0, "camera_mode": 4},
            ),
            patch("rpcs3_memory.actor_snapshot", return_value=self.actor),
            patch(
                "rpcs3_memory.referenced_player_transform",
                side_effect=[
                    old,
                    RuntimeError("player entity references do not agree"),
                    moved,
                    moved,
                    moved,
                ],
            ),
            patch("rpcs3_assist_probe.time.sleep") as sleep,
        ):
            self.assertEqual(self.probe.read()["read_attempts"], 2)
            sleep.assert_called_once_with(0.05)
        self.client.write_many.assert_not_called()

    def test_super_camera_transition_suspends_without_accepting_failed_pose(self):
        self.player.side_effect = player_snapshot
        address, player = 0x60000090, 0x60110000
        self.memory.update({0x01B28210: player, address - 0x90 + 0xC: 123})
        failure = RuntimeError("transform does not match the following camera owner")
        with (
            patch(
                "rpcs3_memory.pose_snapshot",
                return_value={"player_index": 0, "camera_mode": 4},
            ),
            patch("rpcs3_memory.actor_snapshot", side_effect=failure),
            patch("rpcs3_memory.referenced_player_transform", return_value=address),
        ):
            self.camera.side_effect = [4, 0]
            with self.assertRaises(AssistSuspended):
                self.probe.read()
            self.client.write_many.assert_not_called()

            self.camera.side_effect = [4, 4]
            with self.assertRaises(RuntimeError) as caught:
                self.probe.read()
            self.assertNotIsInstance(caught.exception, AssistSuspended)

            self.camera.side_effect = [4, 0]
            self.memory[address - 0x90 + 0xC] = 456
            with self.assertRaisesRegex(RuntimeError, "player lifetime changed"):
                self.probe.read()
            self.client.write_many.assert_not_called()

    def test_retry_revalidates_uuid_and_pid_start_before_rediscovery(self):
        for changed in ("uuid", "pid-start"):
            with self.subTest(changed=changed):
                self.player.side_effect = AssistReadRace("same-owner recheck raced")
                self.player.reset_mock()
                self.process.return_value = (7, 1234)
                self.client.query_string.side_effect = {
                    "uuid": UUID,
                    "id": "NPUB31202",
                    "game-version": "01.24",
                }.__getitem__

                def mutate(_delay):
                    if changed == "uuid":
                        self.client.query_string.side_effect = lambda key: "changed"
                    else:
                        self.process.return_value = (7, 5678)

                with patch("rpcs3_assist_probe.time.sleep", side_effect=mutate):
                    with self.assertRaisesRegex(RuntimeError, "executable|emulator lifetime"):
                        self.probe.read()
                self.assertEqual(self.player.call_count, 1)
                self.client.write_many.assert_not_called()

    def test_torn_read_retry_is_bounded_and_revalidates_pid(self):
        self.player.side_effect = AssistReadRace("torn")
        self.player.reset_mock()
        with patch("rpcs3_assist_probe.time.sleep") as sleep:
            with self.assertRaises(AssistReadRace):
                self.probe.read()
            self.assertEqual(self.player.call_count, 4)
            self.assertEqual(sleep.call_count, 3)
        self.player.reset_mock()
        self.process.side_effect = [(7, 1234), (8, 1234)]
        with patch("rpcs3_assist_probe.time.sleep"):
            with self.assertRaisesRegex(RuntimeError, "emulator lifetime"):
                self.probe.read()
        self.assertEqual(self.player.call_count, 1)
        self.client.write_many.assert_not_called()

    def test_retry_does_not_adopt_new_owner_or_ignore_bad_schema(self):
        self.player.side_effect = [AssistReadRace("torn"), (self.actor, 456)]
        with patch("rpcs3_assist_probe.time.sleep"):
            with self.assertRaisesRegex(RuntimeError, "player lifetime"):
                self.probe.read()
        self.player.side_effect = None
        self.player.return_value = (self.actor, 123)
        self.memory[self.component + 8] = 0
        with patch("rpcs3_assist_probe.time.sleep") as sleep:
            with self.assertRaisesRegex(RuntimeError, "schema"):
                self.probe.read()
            sleep.assert_not_called()

    def test_bound_initial_and_actor_resolution_disagreement_suspend_without_write(self):
        for where in ("initial", "actor", "persistent-recheck"):
            with self.subTest(where=where):
                self.player.side_effect = player_snapshot
                address, player = 0x60000090, 0x60110000
                self.memory.update({0x01B28210: player, address - 0x90 + 0xC: 123})
                mismatch = PlayerReferenceDisagreement(123, 0)
                if where == "initial":
                    resolutions = [mismatch]
                elif where == "persistent-recheck":
                    resolutions = [address, mismatch, mismatch]
                else:
                    resolutions = [address]
                actors = [mismatch, self.actor] if where == "actor" else [self.actor, self.actor]
                with (
                    patch(
                        "rpcs3_memory.pose_snapshot",
                        return_value={"player_index": 0, "camera_mode": 4},
                    ),
                    patch("rpcs3_memory.actor_snapshot", side_effect=actors),
                    patch(
                        "rpcs3_memory.referenced_player_transform",
                        side_effect=resolutions + [address, address],
                    ),
                ):
                    with self.assertRaises(AssistSuspended):
                        self.probe.read()
                    self.assertEqual(self.probe.read()["owner"], 123)
                self.client.write_many.assert_not_called()

    def test_suspension_never_binds_or_adopts_another_owner(self):
        self.player.side_effect = PlayerReferenceDisagreement(123, 0)
        with self.assertRaises(PlayerReferenceDisagreement):
            OwnedComponentProbe(self.client, self.initial, DEFINITION, SCHEMA, OFFSETS)
        self.player.side_effect = PlayerReferenceDisagreement(456, 789)
        with self.assertRaisesRegex(RuntimeError, "player lifetime") as caught:
            self.probe.read()
        self.assertNotIsInstance(caught.exception, AssistSuspended)
        self.player.side_effect = PlayerReferenceDisagreement(123, 456)
        with self.assertRaises(AssistSuspended):
            self.probe.read()
        self.player.side_effect = None
        self.player.return_value = (self.actor, 456)
        with self.assertRaisesRegex(RuntimeError, "player lifetime"):
            self.probe.read()
        self.client.write_many.assert_not_called()

    def test_resuming_cache_suspension_rechecks_all_guards(self):
        for changed in ("pid", "start", "uuid", "schema", "generation"):
            with self.subTest(changed=changed):
                self.process.return_value = (7, 1234)
                self.client.query_string.side_effect = {
                    "uuid": UUID,
                    "id": "NPUB31202",
                    "game-version": "01.24",
                }.__getitem__
                self.move(self.component)
                self.player.side_effect = PlayerReferenceDisagreement(123, 0)
                with self.assertRaises(AssistSuspended):
                    self.probe.read()
                self.player.side_effect = None
                self.player.return_value = (self.actor, 123)
                if changed == "pid":
                    self.process.return_value = (8, 1234)
                elif changed == "start":
                    self.process.return_value = (7, 1235)
                elif changed == "uuid":
                    self.client.query_string.side_effect = lambda key: "wrong"
                elif changed == "schema":
                    self.memory[self.component + 8] = 0
                else:
                    self.memory[self.component + 0x14] = self.handle + 1
                with self.assertRaises(RuntimeError) as caught:
                    self.probe.read()
                self.assertNotIsInstance(caught.exception, AssistSuspended)
                self.client.write_many.assert_not_called()


class PlayerSnapshotTests(unittest.TestCase):
    def test_cached_player_still_requires_both_handles_and_table_generation(self):
        client = Mock()
        player, table, handle = 0x60100000, 0x60200000, 0x123
        row = table + (handle & 8191) * 0xC0
        memory = {
            0x01B28210: player,
            0x01A1D9E8: table,
            0x01A1D9EC: 0xC0,
            player + 0xDC: handle,
            player + 0x440: handle,
            row + 0xC: handle,
        }
        client.read.side_effect = lambda op, addr: memory[addr]
        client.read_many.side_effect = lambda ops: [memory[addr] for _, addr in ops]
        with (
            patch(
                "rpcs3_memory.pose_snapshot",
                return_value={"player_index": 0, "camera_mode": 4},
            ),
            patch("rpcs3_memory.actor_snapshot", return_value={"uuid": UUID}),
        ):
            self.assertEqual(player_snapshot(client)[1], handle)
            memory[player + 0x440] = handle + 1
            with self.assertRaisesRegex(RuntimeError, "references"):
                player_snapshot(client)
            memory[player + 0x440] = handle
            memory[row + 0xC] = handle + 0x2000
            with self.assertRaisesRegex(RuntimeError, "generation"):
                player_snapshot(client)

    def test_only_exact_root_mismatch_with_same_generation_is_retryable(self):
        client = Mock()
        client.read.side_effect = lambda op, addr: 123 if addr == 0x6000000C else 0x60100000
        with (
            patch(
                "rpcs3_memory.pose_snapshot",
                return_value={"player_index": 0, "camera_mode": 4},
            ),
            patch("rpcs3_memory.referenced_player_transform", return_value=0x60000090),
            patch("rpcs3_memory.actor_snapshot") as snapshot,
        ):
            snapshot.side_effect = RuntimeError("transform does not match the local player's root")
            with self.assertRaises(AssistReadRace):
                player_snapshot(client, 123)
            with self.assertRaisesRegex(RuntimeError, "player lifetime") as caught:
                player_snapshot(client, 456)
            self.assertNotIsInstance(caught.exception, AssistReadRace)
            snapshot.side_effect = RuntimeError("actor transform signature mismatch")
            with self.assertRaisesRegex(RuntimeError, "signature") as caught:
                player_snapshot(client, 123)
            self.assertNotIsInstance(caught.exception, AssistReadRace)

    def test_reference_recheck_retry_requires_strict_same_owner_resolution(self):
        for changed in ("none", "owner", "table", "generation", "persistent"):
            with self.subTest(changed=changed):
                client = Mock()
                old, moved, player = 0x60000090, 0x60001090, 0x60100000
                reads = iter([player, player, player + 4 if changed == "table" else player])

                def read(op, address):
                    if address == 0x01B28210:
                        return next(reads)
                    if changed == "owner" and address == moved - 0x90 + 0xC:
                        return 456
                    return 123

                client.read.side_effect = read
                if changed == "generation":
                    last = RuntimeError("player entity generation changed")
                elif changed == "persistent":
                    last = RuntimeError("player entity references do not agree")
                else:
                    last = moved
                with (
                    patch(
                        "rpcs3_memory.pose_snapshot",
                        return_value={"player_index": 0, "camera_mode": 4},
                    ),
                    patch("rpcs3_memory.actor_snapshot", return_value={"uuid": UUID}),
                    patch(
                        "rpcs3_memory.referenced_player_transform",
                        side_effect=[
                            old,
                            RuntimeError("player entity references do not agree"),
                            last,
                        ],
                    ) as resolve,
                ):
                    with self.assertRaises(RuntimeError) as caught:
                        player_snapshot(client, 123)
                    self.assertEqual(isinstance(caught.exception, AssistReadRace), changed == "none")
                    self.assertEqual(resolve.call_count, 3)
                client.write_many.assert_not_called()

    def test_initial_reference_mismatch_is_not_retryable(self):
        client = Mock()
        with (
            patch(
                "rpcs3_memory.pose_snapshot",
                return_value={"player_index": 0, "camera_mode": 4},
            ),
            patch(
                "rpcs3_memory.referenced_player_transform",
                side_effect=RuntimeError("player entity references do not agree"),
            ) as resolve,
        ):
            with self.assertRaises(RuntimeError) as caught:
                player_snapshot(client, 123)
            self.assertNotIsInstance(caught.exception, AssistReadRace)
            self.assertEqual(resolve.call_count, 1)

    def test_changed_generation_during_root_mismatch_is_not_retryable(self):
        client = Mock()
        client.read.side_effect = lambda op, addr: 123 if addr == 0x6000000C else 0x60100000
        with (
            patch(
                "rpcs3_memory.pose_snapshot",
                return_value={"player_index": 0, "camera_mode": 4},
            ),
            patch(
                "rpcs3_memory.referenced_player_transform",
                side_effect=[0x60000090, RuntimeError("player entity generation changed")],
            ),
            patch(
                "rpcs3_memory.actor_snapshot",
                side_effect=RuntimeError("transform does not match the local player's root"),
            ),
        ):
            with self.assertRaisesRegex(RuntimeError, "generation changed") as caught:
                player_snapshot(client, 123)
            self.assertNotIsInstance(caught.exception, AssistReadRace)


class VitalityPlanningTests(unittest.TestCase):
    def test_discovery_rejects_enemy_and_wrong_schema(self):
        data = bytearray(0x600)
        for offset, owner, schema in [(0, 123, SCHEMA), (0x200, 456, SCHEMA), (0x400, 123, 0)]:
            for rel, value in [(0, DEFINITION), (8, schema), (0x1C, owner)]:
                struct.pack_into(">I", data, offset + rel, value)
        self.assertEqual(list(component_candidates(data, 0x60000000, 123)), [0x60000000])
        self.assertEqual(list(component_candidates(data[:0x40], 0x60000000, 123)), [])

    def test_scale_is_bounded_and_cannot_stack(self):
        state = {"limits": list(BASELINE)}
        self.assertEqual(planned_values(state, 100), [8250, 8250, 8500, 8500])
        for scale in (0, 1, 101, float("nan"), float("inf")):
            with self.assertRaises(ValueError):
                planned_values(state, scale)
        with self.assertRaises(RuntimeError):
            planned_values({"limits": [8250] * 4}, 2)

    def test_level_one_intro_baseline_and_restore(self):
        baseline = [65, 65, 85, 85]
        boosted = planned_values({"limits": baseline}, 100)
        self.assertEqual(boosted, [6500, 6500, 8500, 8500])
        receipt = {
            "status": "applied",
            "uuid": UUID,
            "pid": 1,
            "owner": 123,
            "limits": baseline,
            "requested": boosted,
        }
        self.assertEqual(
            planned_values({"pid": 1, "owner": 123, "limits": boosted}, receipt=receipt),
            baseline,
        )
        with self.assertRaises(RuntimeError):
            planned_values({"limits": [66, 65, 85, 85]}, 100)

    def test_restore_requires_same_lifetime_owner_and_current_limits(self):
        receipt = {
            "status": "applied",
            "uuid": UUID,
            "pid": 1,
            "owner": 123,
            "limits": list(BASELINE),
            "requested": [8250, 8250, 8500, 8500],
        }
        state = {"pid": 1, "owner": 123, "limits": receipt["requested"]}
        self.assertEqual(planned_values(state, receipt=receipt), list(BASELINE))
        for field, value in [("pid", 2), ("owner", 456), ("limits", list(BASELINE))]:
            with self.assertRaises(RuntimeError):
                planned_values(dict(state, **{field: value}), receipt=receipt)


class DamageRefreshTests(unittest.TestCase):
    def run_probe(self, guards, floats, owner=123):
        client = Mock()
        client.status.return_value = {"status": "running"}
        client.read_many.side_effect = [guards, [float_word(v) for v in floats]]
        client.read.return_value = owner
        state = {"component": 0x60001000, "owner": 123, "pid": 7}
        with (
            tempfile.TemporaryDirectory() as directory,
            patch("rpcs3_vitality_assist.inspect", return_value=state),
            patch("rpcs3_vitality_assist.time.monotonic", side_effect=[0, 0, 0, 0, 2]),
            patch("rpcs3_vitality_assist.time.sleep"),
        ):
            try:
                refresh_damage(client, 1, Path(directory) / "writes.jsonl")
            finally:
                self.client = client
        return client

    def test_only_known_player_damage_pools_are_zeroed(self):
        client = self.run_probe([DEFINITION, SCHEMA, 123, 4, 0x80802C31], [50 / 82.5, 50 / 82.5, 0, 0])
        client.write_many.assert_called_once_with(
            [("write32", 0x60001000 + offset, 0) for offset in (0x4E0, 0x4EC, 0x508, 0x514)]
        )

    def test_bad_layout_or_nonfinite_damage_never_writes(self):
        cases = [
            ([DEFINITION, SCHEMA, 456, 4, 0x80802C31], [0] * 4),
            ([DEFINITION, SCHEMA, 123, 4, 0x80802C31], [float("nan"), 0, 0, 0]),
        ]
        for guards, floats in cases:
            with self.assertRaises(RuntimeError):
                self.run_probe(guards, floats)
            self.client.write_many.assert_not_called()

    def test_owner_changed_between_read_and_write_is_rejected(self):
        with self.assertRaises(RuntimeError):
            self.run_probe([DEFINITION, SCHEMA, 123, 4, 0x80802C31], [0.5, 0.5, 0, 0], owner=456)
        self.client.write_many.assert_not_called()


class LimitMaintenanceTests(unittest.TestCase):
    def test_fixed_policy_never_compounds_or_adopts_respawn(self):
        for baseline in ([65, 65, 85, 85], list(BASELINE)):
            boosted = [v * 100 for v in baseline]
            self.assertEqual(maintained_values({"owner": 123, "limits": baseline}, 123), boosted)
            self.assertIsNone(maintained_values({"owner": 123, "limits": boosted}, 123))
            with self.assertRaises(RuntimeError):
                maintained_values({"owner": 456, "limits": baseline}, 123)
            with self.assertRaises(RuntimeError):
                maintained_values({"owner": 123, "limits": [v * 100 for v in boosted]}, 123)

    def probe(self, next_state=None, verification=None):
        state = {"pid": 7, "owner": 123, "component": 0x60001000, "limits": [65, 65, 85, 85]}
        desired = [float_word(v) for v in (6500, 6500, 8500, 8500)]
        client = Mock()
        client.read_many.side_effect = [
            [DEFINITION, SCHEMA, 123],
            desired if verification is None else verification,
        ]
        with (
            tempfile.TemporaryDirectory() as directory,
            patch("rpcs3_vitality_assist.inspect", side_effect=[state, next_state or state]),
            patch("rpcs3_vitality_assist.time.monotonic", side_effect=[0, 0, 2]),
            patch("rpcs3_vitality_assist.time.sleep"),
        ):
            path = Path(directory) / "receipt.jsonl"
            try:
                maintain_limits(client, 1, path)
            finally:
                self.client = client
                self.receipts = (
                    [json.loads(line) for line in path.read_text().splitlines()]
                    if path.exists()
                    else []
                )
        return client

    def test_verified_player_only_write_is_recorded(self):
        client = self.probe()
        self.assertEqual([row["status"] for row in self.receipts], ["started", "planned", "applied"])
        self.assertEqual(
            [op[1] for op in client.write_many.call_args.args[0]],
            [0x60001020, 0x60001024, 0x60001098, 0x6000109C],
        )

    def test_owner_or_camera_change_exits_without_write(self):
        cases = (
            {"pid": 7, "owner": 456, "component": 0x60001000, "limits": [65, 65, 85, 85]},
            {"pid": 8, "owner": 123, "component": 0x60001000, "limits": [65, 65, 85, 85]},
            RuntimeError("playable camera required"),
        )
        for next_state in cases:
            with self.assertRaises(RuntimeError):
                self.probe(next_state=next_state)
            self.client.write_many.assert_not_called()

    def test_failed_verification_never_claims_applied(self):
        with self.assertRaisesRegex(RuntimeError, "post-write"):
            self.probe(verification=[0] * 4)
        self.assertEqual([row["status"] for row in self.receipts], ["started", "planned"])

    def test_already_boosted_does_not_write(self):
        self.probe(
            next_state={"pid": 7, "owner": 123, "component": 0x60001000, "limits": [6500, 6500, 8500, 8500]}
        )
        self.client.write_many.assert_not_called()

    def test_read_only_compaction_retries_same_owner_before_writing(self):
        first = {"pid": 7, "owner": 123, "component": 0x60001000, "limits": [65, 65, 85, 85]}
        moved = dict(first, component=0x60002000)
        client = Mock()
        desired = [float_word(v) for v in (6500, 6500, 8500, 8500)]
        client.read_many.side_effect = [[DEFINITION, SCHEMA, 123], desired]
        with (
            tempfile.TemporaryDirectory() as directory,
            patch(
                "rpcs3_vitality_assist.inspect",
                side_effect=[first, RuntimeError("component moved while scanning"), moved],
            ),
            patch("rpcs3_vitality_assist.time.monotonic", side_effect=[0, 0, 0.2, 2]),
            patch("rpcs3_vitality_assist.time.sleep"),
        ):
            path = Path(directory) / "receipt.jsonl"
            maintain_limits(client, 1, path)
            self.assertEqual(
                [json.loads(line)["status"] for line in path.read_text().splitlines()],
                ["started", "scan_moved", "planned", "applied"],
            )
        self.assertEqual(client.write_many.call_args.args[0][0][1], 0x60002020)
        self.assertEqual(client.write_many.call_count, 1)

    def test_repeated_compaction_and_changed_owner_after_retry_never_write(self):
        first = {"pid": 7, "owner": 123, "component": 0x60001000, "limits": [65, 65, 85, 85]}
        scenarios = (
            [first] + [RuntimeError("component moved while scanning")] * 9,
            [first, RuntimeError("component moved while scanning"), dict(first, owner=456)],
        )
        for states in scenarios:
            client = Mock()
            with (
                tempfile.TemporaryDirectory() as directory,
                patch("rpcs3_vitality_assist.inspect", side_effect=states),
                patch("rpcs3_vitality_assist.time.monotonic", return_value=0),
                patch("rpcs3_vitality_assist.time.sleep"),
            ):
                with self.assertRaises(RuntimeError):
                    maintain_limits(client, 1, Path(directory) / "receipt.jsonl")
            client.write_many.assert_not_called()


class CombinedAssistanceTests(unittest.TestCase):
    def make_state(self, limits):
        return {"uuid": UUID, "pid": 7, "owner": 123, "component": 0x60300000, "limits": list(limits)}

    def run_assist(
        self,
        *,
        limits=None,
        damage=None,
        observations=None,
        guards=None,
        write_error=None,
        bad_verification=False,
        duration=0.5,
        finish_after_write=False,
    ):
        self.clock = FakeClock()
        self.state = self.make_state(limits or [65, 65, 85, 85])
        self.probe = Mock()
        self.probe.read.side_effect = observations
        self.probe.read.return_value = self.state
        self.probe.guard.side_effect = guards
        self.probe.guard.return_value = self.state

        component = self.state["component"]
        memory = {component + offset: float_word(v) for offset, v in zip(OFFSETS, self.state["limits"])}
        memory.update({component + 0x4D0: 4, component + 0x4D4: 0x80802C31})
        for offset, v in zip((0x4E0, 0x4EC, 0x508, 0x514), damage or [0, 0, 0.1, 0.1]):
            memory[component + offset] = float_word(v)

        self.client = Mock()

        def read_many(requests):
            if bad_verification and self.client.write_many.called:
                return [0 for _ in requests]
            return [memory[addr] for _, addr in requests]

        def write_many(writes):
            if write_error is not None:
                raise write_error
            for _, addr, word_val in writes:
                memory[addr] = word_val
            if finish_after_write:
                self.clock.now = duration + 1.0

        self.client.read_many.side_effect = read_many
        self.client.write_many.side_effect = write_many

        with (
            tempfile.TemporaryDirectory() as directory,
            patch("rpcs3_vitality_assist.inspect", return_value=self.state),
            patch("rpcs3_assist_probe.OwnedComponentProbe", return_value=self.probe),
            patch("rpcs3_vitality_assist.time.monotonic", side_effect=self.clock.read),
            patch("rpcs3_vitality_assist.time.sleep", side_effect=self.clock.sleep),
        ):
            path = Path(directory) / "receipt.jsonl"
            try:
                combined_assistance(self.client, duration, path)
            finally:
                self.rows = [json.loads(line) for line in path.read_text().splitlines()]

    def test_combines_fixed_limits_and_damage_with_observation_receipts(self):
        self.run_assist()
        writes = self.client.write_many.call_args_list[0].args[0]
        self.assertEqual(
            [addr - self.state["component"] for _, addr, _ in writes],
            [*OFFSETS, 0x4E0, 0x4EC, 0x508, 0x514],
        )
        self.assertEqual(
            [val for _, _, val in writes[:4]],
            [float_word(v) for v in (6500, 6500, 8500, 8500)],
        )
        observed = [row for row in self.rows if row["status"] == "observed"]
        self.assertEqual(len(observed), 3)
        self.assertIn("inspection_seconds", observed[0])
        self.assertEqual(observed[0]["limits"], [65, 65, 85, 85])

    def test_already_scaled_no_compounding_or_unnecessary_write(self):
        self.run_assist(limits=[6500, 6500, 8500, 8500], damage=[0] * 4)
        self.client.write_many.assert_not_called()

    def test_following_camera_skips_until_deadline_without_writes(self):
        self.run_assist(observations=[AssistSuspended("camera0")] * 3)
        self.client.write_many.assert_not_called()
        self.assertEqual([row["status"] for row in self.rows], ["started"] + ["suspended"] * 3)
        self.assertGreaterEqual(self.clock.now, 0.5)

    def test_prewrite_cache_suspension_expires_without_writes(self):
        self.run_assist(guards=AssistSuspended("player reference caches disagree"))
        self.client.write_many.assert_not_called()
        self.assertEqual(len([row for row in self.rows if row["status"] == "suspended"]), 3)
        self.assertGreaterEqual(self.clock.now, 0.5)

    def test_invalid_guard_and_unknown_limits_fail_without_write(self):
        with self.assertRaisesRegex(RuntimeError, "owner changed"):
            self.run_assist(observations=[RuntimeError("owner changed")])
        self.client.write_many.assert_not_called()
        self.assertEqual(self.rows[-1]["status"], "failed")

        with self.assertRaisesRegex(RuntimeError, "nonbaseline"):
            self.run_assist(limits=[650000, 650000, 850000, 850000])
        self.client.write_many.assert_not_called()

    def test_prewrite_native_reset_reacquires_before_one_verified_write(self):
        baseline = self.make_state([65, 65, 85, 85])
        boosted = self.make_state([6500, 6500, 8500, 8500])
        self.run_assist(
            damage=[0.25] * 4,
            observations=[boosted, baseline],
            guards=[baseline, baseline, boosted],
            duration=1.0,
            finish_after_write=True,
        )
        self.client.write_many.assert_called_once()
        self.assertEqual(self.probe.read.call_count, 2)
        self.assertEqual(
            [row["status"] for row in self.rows],
            ["started", "observed", "prewrite_limits_changed", "observed", "planned", "written"],
        )
        changed = self.rows[2]
        self.assertEqual(changed["previous"], boosted["limits"])
        self.assertEqual(changed["current"], baseline["limits"])
        self.assertEqual(changed["attempt"], 1)
        self.assertEqual(len(self.client.write_many.call_args.args[0]), 8)

    def test_prewrite_boost_is_reacquired_without_compounding(self):
        baseline = self.make_state([65, 65, 85, 85])
        boosted = self.make_state([6500, 6500, 8500, 8500])
        self.run_assist(
            damage=[0.25] * 4,
            observations=[baseline, boosted],
            guards=[boosted, boosted, boosted],
            duration=1.0,
            finish_after_write=True,
        )
        self.client.write_many.assert_called_once()
        writes = self.client.write_many.call_args.args[0]
        self.assertEqual(len(writes), 4)
        self.assertTrue(all(val == 0 for _, _, val in writes))

    def test_unknown_or_different_baseline_transition_never_writes(self):
        baseline = self.make_state([65, 65, 85, 85])
        for limits in (
            [66, 65, 85, 85],
            [8250, 8250, 8500, 8500],
            [82.5, 82.5, 85, 85],
            [float("nan"), 65, 85, 85],
        ):
            with self.subTest(limits=limits):
                with self.assertRaisesRegex(RuntimeError, "limits changed before write"):
                    self.run_assist(
                        damage=[0.25] * 4,
                        observations=[baseline],
                        guards=[self.make_state(limits)],
                        duration=1.0,
                    )
                self.client.write_many.assert_not_called()
                self.assertEqual(self.rows[-1]["status"], "failed")

    def test_repeated_known_transitions_are_bounded_without_writes(self):
        baseline = self.make_state([65, 65, 85, 85])
        boosted = self.make_state([6500, 6500, 8500, 8500])
        attempts = MAX_PREWRITE_LIMIT_TRANSITIONS + 1
        with self.assertRaisesRegex(RuntimeError, "limits kept changing before write"):
            self.run_assist(
                damage=[0.25] * 4,
                observations=[boosted] * attempts,
                guards=[baseline] * attempts,
                duration=1.0,
            )
        self.client.write_many.assert_not_called()
        self.assertEqual(self.probe.read.call_count, attempts)
        self.assertEqual(self.rows[-1]["status"], "failed")

    def test_same_probe_suspends_read_only_and_revalidates_before_write(self):
        baseline = self.make_state([65, 65, 85, 85])
        boosted = self.make_state([6500, 6500, 8500, 8500])
        self.run_assist(
            damage=[0.25] * 4,
            observations=[AssistSuspended("following camera"), baseline],
            guards=[baseline, boosted],
            duration=1.0,
            finish_after_write=True,
        )
        self.client.write_many.assert_called_once()
        self.assertEqual(
            [row["status"] for row in self.rows],
            ["started", "suspended", "observed", "planned", "written"],
        )

    def test_lifetime_change_after_read_only_reset_never_writes(self):
        baseline = self.make_state([65, 65, 85, 85])
        boosted = self.make_state([6500, 6500, 8500, 8500])
        with self.assertRaisesRegex(RuntimeError, "player lifetime changed"):
            self.run_assist(
                damage=[0.25] * 4,
                observations=[boosted, RuntimeError("player lifetime changed")],
                guards=[baseline],
                duration=1.0,
            )
        self.client.write_many.assert_not_called()

    def test_failed_or_ambiguous_write_and_bad_damage_are_never_retried(self):
        baseline = self.make_state([65, 65, 85, 85])
        boosted = self.make_state([6500, 6500, 8500, 8500])

        with self.assertRaisesRegex(RuntimeError, "damage fraction"):
            self.run_assist(damage=[float("nan"), 0, 0, 0])
        self.client.write_many.assert_not_called()

        for kwargs, post_guard in (
            ({"write_error": RuntimeError("uncertain write")}, boosted),
            ({"write_error": AssistSuspended("disagreement after write entered")}, boosted),
            ({"bad_verification": True}, boosted),
            ({}, AssistSuspended("camera changed after write")),
        ):
            with self.subTest(kwargs=kwargs, post_guard=post_guard):
                with self.assertRaises(RuntimeError):
                    self.run_assist(
                        damage=[0.25] * 4,
                        observations=[baseline],
                        guards=[baseline, post_guard],
                        duration=1.0,
                        **kwargs,
                    )
                self.client.write_many.assert_called_once()
                self.assertEqual(self.probe.read.call_count, 1)
                self.assertEqual([row["status"] for row in self.rows][-2:], ["planned", "failed"])


class SuperAssistanceTests(unittest.TestCase):
    def test_ongoing_out_of_range_read_suspends_without_writing_then_recovers(self):
        client, probe = Mock(), Mock()
        identity = {"owner": 123, "component": 0x60300000}
        probe.read.side_effect = [
            dict(identity, limits=[1.2, 1.0]),
            dict(identity, limits=[0.5, 0.5]),
        ]
        client.read_many.return_value = [super_assist.DEFINITION, super_assist.SCHEMA, 123]
        with tempfile.TemporaryDirectory() as directory:
            output = Path(directory) / "writes.jsonl"
            with (
                patch("rpcs3_assist_probe.OwnedComponentProbe", return_value=probe),
                patch.object(super_assist, "component_is_current", return_value=True),
                patch.object(super_assist.time, "monotonic", side_effect=[0, 0.1, 0.2, 0.6]),
                patch.object(super_assist.time, "sleep"),
            ):
                super_assist.run_refills(client, identity, 0.5, output)
            records = [json.loads(line) for line in output.read_text().splitlines()]
        self.assertEqual(
            [record["status"] for record in records],
            ["suspended", "planned", "written"],
        )
        self.assertIn("1.2", records[0]["reason"])
        client.write_many.assert_called_once()
        self.assertEqual(records[1]["before"]["energy"], 0.5)
        probe.guard.assert_called_once()

    def test_initial_discovery_rejects_out_of_range_energy(self):
        with patch.object(super_assist, "inspect", return_value={"limits": [1.2, 1.0]}):
            with self.assertRaisesRegex(RuntimeError, "outside supported range"):
                super_assist.inspect_energy(Mock())

    def test_nonfinite_energy_is_fatal_even_during_maintenance(self):
        probe = Mock()
        probe.read.return_value = {"limits": [float("nan"), 0.5]}
        with self.assertRaisesRegex(RuntimeError, "non-finite"):
            super_assist.inspect_energy(Mock(), probe)


if __name__ == "__main__":
    unittest.main()
