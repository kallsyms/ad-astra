"""Tests for RPCS3 guest-memory inspection, actor control, readback guards, and motion scanning."""

import contextlib
import copy
import io
import json
from pathlib import Path
import struct
import sys
import tempfile
from types import SimpleNamespace
import unittest
from unittest.mock import Mock, patch

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
import rpcs3_memory as memory
from rpcs3_memory_drive import route_legs

try:
    import numpy
except ImportError:
    numpy = None


def f32_word(value):
    return struct.unpack(">I", struct.pack(">f", value))[0]


def word_to_f32(word):
    return struct.unpack(">f", struct.pack(">I", word))[0]


class FakePineMemory:
    """Lightweight guest-memory double implementing the PINE read/write interface."""

    DIRECTOR = 0x306E0000
    PLAYERS = 0x306E8FB0
    INPUTS = 0x306E9000
    TABLE = 0x602AE300
    STRIDE = 0xC0
    BODIES = 0x32653D40
    BODY = 0x3265A000
    COMPONENT = 0x60522470
    MOVED_COMPONENT = 0x60522570

    def __init__(self, *, position=(1.0, 2.0, 3.0), owner=0x15FB8000, camera_mode=4, uuid="test"):
        self.words = {}
        self.uuid = uuid
        self.game_id = "NPUB31202"
        self.game_version = "01.24"
        self.emulation_status = "running"
        self.write_batches = []
        self.write_error = None
        self.on_write = None
        self.on_read = None

        self.owner = owner
        self.words[0x10000] = 0x12345678
        self.words[0x01B27FE8] = self.DIRECTOR
        self.words[0x01B28210] = self.PLAYERS
        self.words[0x01B294C4] = self.INPUTS
        self.words[0x01A1D9E8] = self.TABLE
        self.words[0x01A1D9EC] = self.STRIDE

        self.set_camera(camera_mode=camera_mode, player_index=0, position=(position[0], position[1], position[2] + 1.65))
        self.set_floats(self.INPUTS + 0x38, [0.0, 0.0])
        self.set_player_owner(owner)
        self.set_actor_slot(owner, position)
        self.set_physics_component(self.COMPONENT, owner, body_index=0, body_addr=self.BODY)
        self.set_physics_body(self.BODY, position)

    @property
    def actor_address(self):
        return self.TABLE + (self.owner & 0x1FFF) * self.STRIDE + 0x90

    def set_floats(self, address, values):
        for idx, value in enumerate(values):
            self.words[address + 4 * idx] = f32_word(value)

    def set_camera(self, *, camera_mode=4, player_index=0, position=(1.0, 2.0, 4.65), forward=(1.0, 0.0, 0.0)):
        self.words[self.DIRECTOR + 0x348] = player_index
        self.words[self.DIRECTOR + 0x3D8] = camera_mode
        base = self.PLAYERS + player_index * 0xA4C
        self.set_floats(base + 0xC, position)
        pose_base = base + 0x460
        pose_words = [
            *position, 0.0,
            0.0, 0.0, 0.0, 0.0,
            0.0, 0.0, *forward,
            0.0, 0.0, 1.0,
        ]
        self.set_floats(pose_base, pose_words)

    def set_player_owner(self, owner, *, primary=None, secondary=None):
        self.owner = owner
        self.words[self.PLAYERS + 0xDC] = owner if primary is None else primary
        self.words[self.PLAYERS + 0x440] = owner if secondary is None else secondary

    def set_actor_slot(self, owner, position, *, quaternion=(0.0, 0.0, 0.0, 1.0), scale=1.0):
        slot = owner & 0x1FFF
        row = self.TABLE + slot * self.STRIDE
        self.words[row + 0xC] = owner
        self.set_floats(row + 0x80, [*quaternion, *position, scale])
        return row + 0x90

    def set_physics_component(self, component, owner, *, body_index=0, body_addr=None, bodies=None):
        bodies_addr = self.BODIES if bodies is None else bodies
        self.words[component + 0x1C] = owner
        self.words[component + 0xF8] = bodies_addr
        self.words[component + 0x14C] = body_index
        if body_addr is not None and 0x30000000 <= bodies_addr < 0x40000000:
            self.words[bodies_addr + body_index * 0x40 + 0x20] = body_addr

    def set_physics_body(self, body, position, *, center_height=1.11, quat=(0.0, 0.0, 0.0, 1.0)):
        x, y, z = position
        self.set_floats(body + 0x120, [x, y, z, 0.0])
        self.set_floats(body + 0x130, [x, y, z + center_height, 25.0])
        self.set_floats(body + 0x140, [x, y, z + center_height, 0.0])
        self.set_floats(body + 0x160, quat)

    def status(self):
        return {"status": self.emulation_status}

    def query_string(self, key):
        return {
            "id": self.game_id,
            "game-version": self.game_version,
            "uuid": self.uuid,
        }[key]

    def read(self, kind, address):
        if self.on_read is not None:
            self.on_read(address)
        return self.words[address]

    def read_many(self, requests):
        result = []
        for _kind, address in requests:
            if self.on_read is not None:
                self.on_read(address)
            result.append(self.words[address])
        return result

    def write_many(self, writes):
        self.write_batches.append(list(writes))
        if self.write_error is not None:
            raise self.write_error
        for _kind, address, word in writes:
            self.words[address] = word
        if self.on_write is not None:
            self.on_write(writes)


class ReadbackTests(unittest.TestCase):
    """Behavioral relocation readback tests running real rpcs3_memory logic against FakePineMemory."""

    def setUp(self):
        self.mem = FakePineMemory(position=(2.0, 3.0, 4.0))
        self.process = (123, 10)
        self.life = {"process": self.process, "owner": self.mem.owner, "uuid": "test"}

    def run_readback(
        self,
        *,
        auto_address=True,
        auto_component=True,
        actor_addrs=None,
        comp_addrs=None,
        component=None,
    ):
        evidence = {}
        actor_iter = iter(actor_addrs) if actor_addrs is not None else None
        comp_iter = iter(comp_addrs) if comp_addrs is not None else None

        def discover_actor(_client):
            return next(actor_iter) if actor_iter is not None else self.mem.actor_address

        def discover_comp(_client, _obs):
            return next(comp_iter) if comp_iter is not None else self.mem.COMPONENT

        with (
            patch("rpcs3_assist_probe.process_identity", side_effect=lambda: self.process),
            patch.object(memory, "discover_actor_address", side_effect=discover_actor) as disc_actor,
            patch.object(memory, "discover_physics_component", side_effect=discover_comp) as disc_comp,
        ):
            result = memory.relocation_readback(
                self.mem,
                self.mem.actor_address,
                self.mem.COMPONENT if component is None else component,
                auto_address=auto_address,
                auto_component=auto_component,
                lifetime=self.life,
                evidence=evidence,
            )
        self.assertEqual(self.mem.write_batches, [])
        return result, evidence, disc_actor, disc_comp

    def test_auto_component_race_retries_only_reads(self):
        # Old component belongs to a different entity slot; moved component has our live owner.
        self.mem.set_physics_component(self.mem.COMPONENT, self.mem.owner + 1, body_addr=self.mem.BODY)
        self.mem.set_physics_component(self.mem.MOVED_COMPONENT, self.mem.owner, body_addr=self.mem.BODY)

        after, evidence, _, disc_comp = self.run_readback(
            comp_addrs=[self.mem.COMPONENT, self.mem.MOVED_COMPONENT]
        )
        self.assertEqual(disc_comp.call_count, 2)
        self.assertEqual(after["physics"]["owner"], self.mem.owner)
        self.assertEqual(evidence["reacquired"]["physics_component"], self.mem.MOVED_COMPONENT)
        self.assertEqual(len(evidence["verification_retries"]), 1)

    def test_persistent_race_is_bounded(self):
        self.mem.set_physics_component(self.mem.COMPONENT, self.mem.owner + 1, body_addr=self.mem.BODY)
        with (
            patch("rpcs3_assist_probe.process_identity", return_value=self.process),
            patch.object(memory, "discover_actor_address", return_value=self.mem.actor_address),
            patch.object(memory, "discover_physics_component", return_value=self.mem.COMPONENT) as disc_comp,
        ):
            with self.assertRaises(memory.PhysicsOwnerMismatch):
                memory.relocation_readback(
                    self.mem,
                    self.mem.actor_address,
                    self.mem.COMPONENT,
                    auto_address=True,
                    auto_component=True,
                    lifetime=self.life,
                    evidence={},
                )
        self.assertEqual(disc_comp.call_count, 3)
        self.assertEqual(self.mem.write_batches, [])

    def test_explicit_component_and_unrelated_failures_are_not_retried(self):
        scenarios = [
            ("explicit-wrong-owner", False, memory.PhysicsOwnerMismatch, lambda m: m.set_physics_component(m.COMPONENT, m.owner + 1, body_addr=m.BODY)),
            ("unsettled-posture", True, RuntimeError, lambda m: m.set_camera(position=(2.0, 3.0, 5.3))),
            ("physics-pos-mismatch", True, RuntimeError, lambda m: m.set_physics_body(m.BODY, (99.0, 3.0, 4.0))),
            ("invalid-body-table", True, RuntimeError, lambda m: m.set_physics_component(m.COMPONENT, m.owner, bodies=0)),
        ]
        for label, auto_component, exc_type, mutate in scenarios:
            with self.subTest(label=label):
                self.mem = FakePineMemory(position=(2.0, 3.0, 4.0))
                mutate(self.mem)
                calls = 0
                real_physics = memory.physics_snapshot

                def counting_physics(*args, **kwargs):
                    nonlocal calls
                    calls += 1
                    return real_physics(*args, **kwargs)

                with patch.object(memory, "physics_snapshot", side_effect=counting_physics):
                    with self.assertRaises(exc_type):
                        self.run_readback(auto_component=auto_component)
                self.assertEqual(calls, 1)
                self.assertEqual(self.mem.write_batches, [])

    def test_failed_snapshot_rechecks_lifetime_before_rediscovery(self):
        self.mem.set_physics_component(self.mem.COMPONENT, self.mem.owner + 1, body_addr=self.mem.BODY)
        mutated = False

        def mutate_owner_on_component_read(address):
            nonlocal mutated
            if not mutated and address == self.mem.COMPONENT + 0x1C:
                mutated = True
                # Simulate respawn generation change before the retry's lifetime recheck.
                new_owner = self.mem.owner + 0x10000
                self.mem.set_player_owner(new_owner)
                self.mem.set_actor_slot(new_owner, (2.0, 3.0, 4.0))

        self.mem.on_read = mutate_owner_on_component_read
        with (
            patch("rpcs3_assist_probe.process_identity", return_value=self.process),
            patch.object(memory, "discover_actor_address", return_value=self.mem.actor_address),
            patch.object(memory, "discover_physics_component", return_value=self.mem.COMPONENT) as disc_comp,
        ):
            with self.assertRaisesRegex(RuntimeError, "lifetime changed"):
                memory.relocation_readback(
                    self.mem,
                    self.mem.actor_address,
                    self.mem.COMPONENT,
                    auto_address=True,
                    auto_component=True,
                    lifetime=self.life,
                    evidence={},
                )
        disc_comp.assert_called_once()
        self.assertEqual(self.mem.write_batches, [])

    def test_actor_root_retry_requires_proven_same_owner_relocation(self):
        for relocated in (False, True):
            with self.subTest(relocated=relocated):
                self.mem = FakePineMemory(position=(2.0, 3.0, 4.0))
                original_addr = self.mem.actor_address
                # Corrupt the original slot's position so actor_snapshot raises real ActorRootMismatch.
                self.mem.set_actor_slot(self.mem.owner, (50.0, 50.0, 50.0))

                if relocated:
                    # Same owner generation relocated to slot +1 while discover_actor_address returns stale slot first.
                    moved_owner = self.mem.owner + 1
                    moved_addr = self.mem.set_actor_slot(moved_owner, (2.0, 3.0, 4.0))
                    self.mem.set_physics_component(self.mem.MOVED_COMPONENT, moved_owner, body_addr=self.mem.BODY)
                    # Lifetime check at attempt start sees original slot, then after ActorRootMismatch sees moved slot.
                    original_life = {"process": self.process, "owner": moved_owner, "uuid": "test"}
                    self.mem.set_player_owner(moved_owner)
                    with (
                        patch("rpcs3_assist_probe.process_identity", return_value=self.process),
                        patch.object(memory, "discover_actor_address", side_effect=[original_addr, moved_addr]) as disc_actor,
                        patch.object(memory, "discover_physics_component", return_value=self.mem.MOVED_COMPONENT),
                    ):
                        after = memory.relocation_readback(
                            self.mem,
                            original_addr,
                            self.mem.COMPONENT,
                            auto_address=True,
                            auto_component=True,
                            lifetime=original_life,
                            evidence={},
                        )
                    self.assertEqual(after["address"], moved_addr)
                    self.assertEqual(disc_actor.call_count, 2)
                else:
                    with (
                        patch("rpcs3_assist_probe.process_identity", return_value=self.process),
                        patch.object(memory, "discover_actor_address", return_value=original_addr) as disc_actor,
                        patch.object(memory, "discover_physics_component", return_value=self.mem.COMPONENT),
                    ):
                        with self.assertRaises(memory.ActorRootMismatch):
                            memory.relocation_readback(
                                self.mem,
                                original_addr,
                                self.mem.COMPONENT,
                                auto_address=True,
                                auto_component=True,
                                lifetime=self.life,
                                evidence={},
                            )
                    disc_actor.assert_called_once()

    def test_full_actor_path_never_repeats_write(self):
        mem = FakePineMemory(position=(1.0, 2.0, 3.0))

        def simulate_engine_tick(writes):
            # After write, engine updates head/camera to new position and compacts physics component.
            mem.set_camera(position=(2.0, 3.0, 5.65))
            mem.set_physics_component(mem.COMPONENT, mem.owner + 1, body_addr=mem.BODY)
            mem.set_physics_component(mem.MOVED_COMPONENT, mem.owner, body_addr=mem.BODY)

        mem.on_write = simulate_engine_tick

        with (
            tempfile.TemporaryDirectory() as folder,
            patch("rpcs3ctl.PineClient", return_value=mem),
            patch("rpcs3_assist_probe.process_identity", return_value=self.process),
            patch.object(memory, "discover_actor_address", return_value=mem.actor_address),
            patch.object(
                memory,
                "discover_physics_component",
                side_effect=[mem.COMPONENT, mem.COMPONENT, mem.MOVED_COMPONENT],
            ),
            patch.object(memory.time, "sleep"),
            contextlib.redirect_stdout(io.StringIO()),
        ):
            args = SimpleNamespace(
                ipc_port=28012,
                address="auto",
                physics_component="auto",
                position=[2, 3, 4],
                expect=[1, 2, 3],
                angles=None,
                output=str(Path(folder) / "evidence.json"),
            )
            memory.actor(args)
            proof = json.loads(Path(args.output).read_text())
        self.assertEqual(proof["status"], "applied")
        self.assertEqual(len(proof["verification_retries"]), 1)
        self.assertEqual(len(mem.write_batches), 1)
        self.assertEqual(proof["reacquired"]["physics_component"], mem.MOVED_COMPONENT)

    def test_write_failure_and_unsettled_result_never_repeat_write(self):
        for fail_write in (False, True):
            with self.subTest(fail_write=fail_write):
                mem = FakePineMemory(position=(1.0, 2.0, 3.0))
                if fail_write:
                    mem.write_error = RuntimeError("PINE write failed")
                else:
                    # Simulate engine snapping player elsewhere instead of requested [2, 3, 4].
                    def snap_elsewhere(_writes):
                        mem.set_actor_slot(mem.owner, (6.0, 3.0, 4.0))
                        mem.set_camera(position=(6.0, 3.0, 5.65))
                        mem.set_physics_body(mem.BODY, (6.0, 3.0, 4.0))

                    mem.on_write = snap_elsewhere

                with (
                    tempfile.TemporaryDirectory() as folder,
                    patch("rpcs3ctl.PineClient", return_value=mem),
                    patch("rpcs3_assist_probe.process_identity", return_value=self.process),
                    patch.object(memory, "discover_actor_address", return_value=mem.actor_address),
                    patch.object(memory, "discover_physics_component", return_value=mem.COMPONENT),
                    patch.object(memory.time, "sleep"),
                    contextlib.redirect_stdout(io.StringIO()),
                ):
                    args = SimpleNamespace(
                        ipc_port=28012,
                        address="auto",
                        physics_component="auto",
                        position=[2, 3, 4],
                        expect=[1, 2, 3],
                        angles=None,
                        output=str(Path(folder) / "evidence.json"),
                    )
                    message = "PINE write failed" if fail_write else "relocation did not settle"
                    with self.assertRaisesRegex(RuntimeError, message):
                        memory.actor(args)
                    proof = json.loads(Path(args.output).read_text())
                self.assertEqual(len(mem.write_batches), 1)
                self.assertEqual(proof["status"], "unverified")
                self.assertEqual(proof["failure_phase"], "write" if fail_write else "verification")

    def test_real_lifetime_guard_rejects_owner_process_uuid_and_camera_changes(self):
        for kind in ("owner", "pid", "starttime", "uuid", "camera", "valid"):
            with self.subTest(kind=kind):
                mem = FakePineMemory(position=(2.0, 3.0, 4.0))
                expected = copy.deepcopy(self.life)
                process = self.process
                if kind == "owner":
                    new_owner = mem.owner + 0x10000
                    mem.set_player_owner(new_owner)
                    mem.set_actor_slot(new_owner, (2.0, 3.0, 4.0))
                elif kind == "pid":
                    process = (124, 10)
                elif kind == "starttime":
                    process = (123, 11)
                elif kind == "uuid":
                    expected["uuid"] = "other"
                elif kind == "camera":
                    mem.set_camera(camera_mode=5, position=(2.0, 3.0, 5.65))

                with patch("rpcs3_assist_probe.process_identity", return_value=process):
                    if kind == "valid":
                        result, addr = memory.relocation_lifetime(mem, expected=expected)
                        self.assertEqual(result, self.life)
                        self.assertEqual(addr, mem.actor_address)
                    else:
                        with self.assertRaises(RuntimeError):
                            memory.relocation_lifetime(mem, expected=expected)
                self.assertEqual(mem.write_batches, [])


class ActorControlTests(unittest.TestCase):
    def test_auto_relocation_revalidates_components_after_compaction(self):
        mem = FakePineMemory(position=(1.0, 2.0, 3.0))
        moved_owner = mem.owner + 1

        def compact_after_write(_writes):
            mem.set_camera(position=(2.0, 3.0, 5.65))
            mem.set_player_owner(moved_owner)
            mem.set_actor_slot(moved_owner, (2.0, 3.0, 4.0))
            mem.set_physics_component(mem.MOVED_COMPONENT, moved_owner, body_addr=mem.BODY)

        mem.on_write = compact_after_write
        # Allow owner slot change across compaction while preserving full owner generation check via lifetime mock.
        before_addr = mem.actor_address
        after_addr = mem.TABLE + (moved_owner & 0x1FFF) * mem.STRIDE + 0x90
        with (
            tempfile.TemporaryDirectory() as folder,
            patch("rpcs3ctl.PineClient", return_value=mem),
            patch("rpcs3_assist_probe.process_identity", return_value=(123, 10)),
            patch.object(memory, "discover_actor_address", side_effect=[before_addr, after_addr]),
            patch.object(
                memory,
                "discover_physics_component",
                side_effect=[mem.COMPONENT, mem.MOVED_COMPONENT],
            ),
            patch.object(
                memory,
                "relocation_lifetime",
                side_effect=[
                    ({"process": (123, 10), "owner": mem.owner, "uuid": "test"}, before_addr),
                    ({"process": (123, 10), "owner": mem.owner, "uuid": "test"}, before_addr),
                    ({"process": (123, 10), "owner": moved_owner, "uuid": "test"}, after_addr),
                    ({"process": (123, 10), "owner": moved_owner, "uuid": "test"}, after_addr),
                ],
            ),
            patch.object(
                memory,
                "physics_snapshot",
                side_effect=[
                    {
                        "component": mem.COMPONENT,
                        "body": mem.BODY,
                        "owner": mem.owner,
                        "positions": [[1, 2, 3, 0], [1, 2, 4.11, 0], [1, 2, 4.11, 0]],
                    },
                    {"component": mem.MOVED_COMPONENT, "body": mem.BODY, "owner": mem.owner},
                ],
            ),
            patch.object(memory.time, "sleep"),
            contextlib.redirect_stdout(io.StringIO()),
        ):
            args = SimpleNamespace(
                ipc_port=28012,
                address="auto",
                physics_component="auto",
                position=[2, 3, 4],
                expect=[1, 2, 3],
                angles=None,
                output=str(Path(folder) / "write.json"),
            )
            memory.actor(args)
            proof = json.loads(Path(args.output).read_text())
        self.assertEqual(proof["status"], "applied")
        self.assertEqual(
            proof["reacquired"],
            {"actor_address": after_addr, "physics_component": mem.MOVED_COMPONENT},
        )
        self.assertEqual(len(mem.write_batches), 1)

    def test_actor_discovery_rejects_stale_transform_copies(self):
        data = bytearray(3 * 0xC0)
        for i in range(3):
            struct.pack_into(">8f", data, i * 0xC0 + 0x80, 0, 0, 0, 1, 1, 2, 3, 1)
            struct.pack_into(">I", data, i * 0xC0 + 0xC, 0x1EFB8001)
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
            patch("rpcs3_memory.referenced_player_transform", return_value=0x602AE300 + 0xC0 + 0x90),
            patch("rpcs3_memory.actor_snapshot"),
        ):
            self.assertEqual(memory.discover_actor_address(client), 0x602AE300 + 0xC0 + 0x90)
        client.write_many.assert_not_called()

    def test_sole_nearby_transform_requires_independent_player_identity(self):
        table, player = 0x602AE300, 0x306E8FB0
        own_handle = 0x1EFB8000
        for nearby_owner in ("own", "teammate"):
            with self.subTest(nearby_owner=nearby_owner):
                data = bytearray(2 * 0xC0)
                positions = ([1, 2, 3], [20, 2, 3])
                if nearby_owner == "teammate":
                    positions = tuple(reversed(positions))
                for index, position in enumerate(positions):
                    struct.pack_into(">I", data, index * 0xC0 + 0xC, own_handle + index)
                    struct.pack_into(">8f", data, index * 0xC0 + 0x80, 0, 0, 0, 1, *position, 1)
                client = Mock()
                client.read_many.side_effect = [
                    [table, 0xC0, player],
                    [table, 0xC0, own_handle, own_handle],
                ]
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
                        self.assertEqual(memory.discover_actor_address(client), table + 0x90)
                        snapshot.assert_called_once_with(client, table + 0x90)
                    else:
                        with self.assertRaisesRegex(RuntimeError, "referenced player"):
                            memory.discover_actor_address(client)
                        snapshot.assert_not_called()
                client.write_many.assert_not_called()

    def test_no_positional_candidate_keeps_reference_and_nearby_head_guards(self):
        for position, accepted in (([1.0, 2.0, 3.4], True), ([20.0, 2.0, 3.0], False)):
            with self.subTest(position=position):
                mem = FakePineMemory(position=position, owner=0x1EFB8000)
                mem.set_camera(position=(1.0, 2.0, 4.65))
                data = bytearray(0xC0)
                struct.pack_into(">I", data, 0xC, mem.owner)
                struct.pack_into(">8f", data, 0x80, 0, 0, 0, 1, *position, 1)
                with (
                    patch("rpcs3_memory.sys.platform", "linux"),
                    patch("rpcs3ctl.read_pid", return_value=123),
                    patch("pathlib.Path.read_text", return_value="rpcs3"),
                    patch("pathlib.Path.open", return_value=io.StringIO("vm::g_base_addr = 100000000")),
                    patch("rpcs3_memory.os.open", return_value=10),
                    patch("rpcs3_memory.os.close"),
                    patch("rpcs3_memory.os.pread", side_effect=[bytes.fromhex("12345678"), data]),
                ):
                    if accepted:
                        self.assertEqual(memory.discover_actor_address(mem), mem.TABLE + 0x90)
                    else:
                        with self.assertRaisesRegex(RuntimeError, "local player's root"):
                            memory.discover_actor_address(mem)
                self.assertEqual(mem.write_batches, [])

    def test_coincident_live_entities_require_player_reference_match(self):
        data = bytearray(2 * 0xC0)
        table = 0x602AE300
        for i in range(2):
            struct.pack_into(">8f", data, i * 0xC0 + 0x80, 0, 0, 0, 1, 1, 2, 3, 1)
            struct.pack_into(">I", data, i * 0xC0 + 0xC, 0x1EFB8000 + i)
        client = Mock()
        client.read_many.return_value = [table, 0xC0, 0x306E8FB0]
        client.read.return_value = 0x12345678
        for referenced in (table + 0xC0 + 0x90, table + 3 * 0xC0 + 0x90):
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
                if referenced == table + 0xC0 + 0x90:
                    self.assertEqual(memory.discover_actor_address(client), referenced)
                    snapshot.assert_called_once_with(client, referenced)
                else:
                    with self.assertRaisesRegex(RuntimeError, "referenced player"):
                        memory.discover_actor_address(client)
                    snapshot.assert_not_called()
        client.write_many.assert_not_called()

    def test_physics_requires_local_owner_and_stationary_motion_history(self):
        mem = FakePineMemory(position=(1.0, 2.0, 3.0), owner=0x24FB8000)
        observed = {
            "address": mem.actor_address,
            "position": [1.0, 2.0, 3.0],
            "camera": {"position": [1.0, 2.0, 4.65]},
        }
        mem.set_physics_component(mem.COMPONENT, 1, body_addr=mem.BODY)
        with self.assertRaisesRegex(RuntimeError, "another entity"):
            memory.physics_snapshot(mem, observed, mem.COMPONENT)

        mem.set_physics_component(mem.COMPONENT, mem.owner, body_addr=mem.BODY)
        state = memory.physics_snapshot(mem, observed, mem.COMPONENT)
        self.assertEqual(state["body"], mem.BODY)

        # Social camera follows behind the player rather than at eye position.
        social = {
            **observed,
            "head_position": [1.0, 2.0, 4.65],
            "camera": {"camera_mode": 0, "position": [1.0, -1.0, 5.0]},
        }
        self.assertEqual(memory.physics_snapshot(mem, social, mem.COMPONENT)["body"], mem.BODY)

        # Non-stationary body history is rejected.
        mem.set_floats(mem.BODY + 0x130, [0.5, 2.0, 4.11, 25.0])
        with self.assertRaisesRegex(RuntimeError, "stationary"):
            memory.physics_snapshot(mem, observed, mem.COMPONENT)

        # Crouched body is valid only with matching settled eye height.
        for eye_height, center, accepted in (
            (1.0, 0.75, True),
            (1.0, 1.11, False),
            (1.65, 0.75, False),
            (1.3, 0.9, False),
        ):
            observed["camera"]["position"][2] = 3.0 + eye_height
            mem.set_physics_body(mem.BODY, (1.0, 2.0, 3.0), center_height=center)
            if accepted:
                self.assertEqual(memory.physics_snapshot(mem, observed, mem.COMPONENT)["owner"], mem.owner)
            else:
                with self.assertRaises(RuntimeError):
                    memory.physics_snapshot(mem, observed, mem.COMPONENT)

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
        mem = FakePineMemory(position=(20.0, 2.0, 3.0), camera_mode=0)
        mem.set_camera(camera_mode=0, position=(1.0, 2.0, 4.65))
        with self.assertRaisesRegex(RuntimeError, "following camera owner"):
            memory.actor_snapshot(mem, mem.actor_address)
        self.assertEqual(mem.write_batches, [])

    def test_social_empty_primary_owner_still_requires_live_generation(self):
        mem = FakePineMemory(owner=0x15FB8000)
        mem.set_player_owner(0x15FB8000, primary=0, secondary=0x15FB8000)
        self.assertEqual(
            memory.referenced_player_transform(mem, mem.PLAYERS, social=True),
            mem.actor_address,
        )
        with self.assertRaisesRegex(RuntimeError, "do not agree"):
            memory.referenced_player_transform(mem, mem.PLAYERS)
        mem.words[mem.TABLE + 0xC] = 0x25FB8000
        with self.assertRaisesRegex(RuntimeError, "generation"):
            memory.referenced_player_transform(mem, mem.PLAYERS, social=True)
        mem.set_player_owner(0x15FB8000, primary=0x25FB8000, secondary=0x15FB8000)
        with self.assertRaisesRegex(RuntimeError, "do not agree"):
            memory.referenced_player_transform(mem, mem.PLAYERS, social=True)

    def test_position_probe_requires_opt_in_and_never_claims_relocation(self):
        mem = FakePineMemory(position=(1.0, 2.0, 3.0))

        def update_head_after_write(_writes):
            mem.set_camera(position=(2.0, 3.0, 5.65))

        mem.on_write = update_head_after_write
        with (
            tempfile.TemporaryDirectory() as tmp,
            patch("rpcs3ctl.PineClient", return_value=mem),
        ):
            args = SimpleNamespace(
                ipc_port=28012,
                angles=None,
                expect_angles=None,
                address=mem.actor_address,
                position=[2, 3, 4],
                expect=[0, 2, 3],
                output=str(Path(tmp) / "proof.json"),
            )
            with self.assertRaisesRegex(RuntimeError, "not authoritative"):
                memory.actor(args)
            self.assertEqual(mem.write_batches, [])
            args.allow_unverified_position = True
            with self.assertRaisesRegex(RuntimeError, "moved since"):
                memory.actor(args)
            self.assertEqual(mem.write_batches, [])

            args.expect = [1, 2, 3]
            with patch.object(memory.time, "sleep"), contextlib.redirect_stdout(io.StringIO()):
                memory.actor(args)
            proof = json.loads(Path(args.output).read_text())
            self.assertEqual(proof["status"], "idle_only_unverified")
            self.assertEqual(
                proof["writes"],
                [
                    ["write32", mem.actor_address, 0x40000000],
                    ["write32", mem.actor_address + 4, 0x40400000],
                    ["write32", mem.actor_address + 8, 0x40800000],
                ],
            )
            self.assertEqual(proof["after"]["position"], [2.0, 3.0, 4.0])

    def test_failed_readback_distinguishes_completed_write_from_write_failure(self):
        for write_fails in (False, True):
            with self.subTest(write_fails=write_fails):
                mem = FakePineMemory(position=(1.0, 2.0, 3.0))
                if write_fails:
                    mem.write_error = RuntimeError("PINE write failed")
                else:
                    # Leave camera/head far behind so post-write actor_snapshot rejects the state.
                    pass
                with (
                    tempfile.TemporaryDirectory() as tmp,
                    patch("rpcs3ctl.PineClient", return_value=mem),
                    patch.object(memory.time, "sleep"),
                    contextlib.redirect_stdout(io.StringIO()),
                ):
                    args = SimpleNamespace(
                        ipc_port=28012,
                        angles=None,
                        expect_angles=None,
                        address=mem.actor_address,
                        position=[10, 3, 4],
                        expect=[1, 2, 3],
                        allow_unverified_position=True,
                        output=str(Path(tmp) / "proof.json"),
                    )
                    message = "PINE write failed" if write_fails else "post-write verification failed"
                    with self.assertRaisesRegex(RuntimeError, message):
                        memory.actor(args)
                    proof = json.loads(Path(args.output).read_text())
                self.assertEqual(len(mem.write_batches), 1)
                self.assertEqual(proof["status"], "unverified")
                self.assertEqual(proof["write_call_returned"], not write_fails)
                self.assertEqual(proof["failure_phase"], "write" if write_fails else "verification")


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
                result[2] += 0x2000
            return result
        words = {}
        for offset, values in zip(
            (0x120, 0x130, 0x140, 0x160), self.positions + [self.quaternion]
        ):
            for idx, value in enumerate(values):
                words[self.body + offset + 4 * idx] = f32_word(value)
        return [words[address] for _kind, address in requests]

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
        self.before = {
            "address": self.client.address,
            "position": [1, 2, 3],
            "uuid": "game",
            "camera": {"camera_mode": 4, "position": [1, 2, 4.65]},
        }
        self.after = copy.deepcopy(self.before)
        self.after["position"] = [2, 2, 3]

    def observe(self, lifetime=None):
        with (
            patch.object(
                memory,
                "relocation_lifetime",
                side_effect=lifetime or [(self.life, self.client.address), (self.life, self.client.address)],
            ) as fence,
            patch.object(memory, "actor_snapshot", side_effect=[self.before, self.after]),
            patch.object(
                memory, "discover_physics_component", side_effect=AssertionError("must not scan")
            ),
        ):
            result = memory.observe_actor_motion(
                self.client, self.client.component, self.client.owner
            )
        fence.assert_called_with(self.client, expected=self.life)
        return result

    def test_moving_history_is_observed_without_relocation_permission(self):
        result = self.observe()
        self.assertEqual(result["position"], [2, 2, 3])
        self.assertTrue(result["motion_observation"]["coherent"])
        self.assertFalse(result["motion_observation"]["relocation_eligible"])
        self.assertNotEqual(
            result["physics"]["positions"][1][:3],
            result["physics"]["positions"][2][:3],
        )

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
        for final in (
            RuntimeError("player lifetime changed"),
            (self.life, self.client.address + 0xC0),
        ):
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
        args = SimpleNamespace(
            ipc_port=28012,
            address="auto",
            position=None,
            angles=None,
            observe_motion=True,
            physics_component=self.client.component,
            expect_owner=self.client.owner,
        )
        with (
            patch("rpcs3ctl.PineClient", return_value=self.client),
            patch.object(
                memory,
                "observe_actor_motion",
                return_value={"motion_observation": {"coherent": False}},
            ) as observe,
            contextlib.redirect_stdout(io.StringIO()),
        ):
            self.assertEqual(memory.actor(args), 0)
        observe.assert_called_once_with(self.client, self.client.component, self.client.owner)

    def test_original_relocation_guard_still_rejects_moving_history(self):
        observed = copy.deepcopy(self.before)
        observed["position"] = [1.5, 2, 3]
        observed["camera"]["position"] = [1.5, 2, 4.65]
        with self.assertRaisesRegex(RuntimeError, "stationary"):
            memory.physics_snapshot(self.client, observed, self.client.component)

    def test_cli_requires_explicit_owner_component_and_forbids_writes(self):
        base = {
            "ipc_port": 28012,
            "address": "auto",
            "physics_component": self.client.component,
            "expect_owner": self.client.owner,
            "position": None,
            "angles": None,
            "observe_motion": True,
        }
        for change in (
            {"position": [1, 2, 3]},
            {"angles": [0, 0]},
            {"physics_component": "auto"},
            {"expect_owner": None},
            {"expect_owner": 0},
            {"address": self.client.address},
        ):
            with (
                self.subTest(change=change),
                patch("rpcs3ctl.PineClient") as pine,
                self.assertRaises(ValueError),
            ):
                memory.actor(SimpleNamespace(**(base | change)))
            pine.assert_not_called()


class PlayerReferenceTests(unittest.TestCase):
    def test_agreeing_owner_resolves_live_table(self):
        client = Mock()
        client.read_many.return_value = [0x60200000, 0xC0, 0x62FB82E0, 0x62FB82E0]
        client.read.return_value = 0x62FB82E0
        self.assertEqual(
            memory.referenced_player_transform(client, 0x306E8FB0),
            0x60200000 + 0x2E0 * 0xC0 + 0x90,
        )

    def test_rejects_disagreement_and_stale_generation(self):
        cases = [
            ([0x60200000, 0xC0, 0x62FB82E0, 0x62FB82E1], 0x62FB82E0),
            ([0x60200000, 0xC0, 0x62FB82E0, 0x62FB82E0], 0x12FB82E0),
            ([0x60200000, 0xC0, 0xFFFFFFFF, 0xFFFFFFFF], 0xFFFFFFFF),
        ]
        for values, table_owner in cases:
            client = Mock()
            client.read_many.return_value = values
            client.read.return_value = table_owner
            with self.assertRaises(RuntimeError):
                memory.referenced_player_transform(client, 0x306E8FB0)
            client.write_many.assert_not_called()

    def test_only_cache_disagreement_has_suspendable_type(self):
        cases = [
            ([0x60200000, 0xC0, 123, 456], 123, True),
            ([0x60200000, 0xC0, 123, 0], 123, True),
            ([0, 0xC0, 123, 456], 123, False),
            ([0x60200000, 0, 123, 456], 123, False),
            ([0x60200000, 0xC0, 0xFFFFFFFF, 0xFFFFFFFF], 0xFFFFFFFF, False),
            ([0x60200000, 0xC0, 123, 123], 456, False),
        ]
        for values, owner, typed in cases:
            with self.subTest(values=values, owner=owner):
                client = Mock()
                client.read_many.return_value = values
                client.read.return_value = owner
                with self.assertRaises(RuntimeError) as caught:
                    memory.referenced_player_transform(client, 0x306E8FB0)
                self.assertEqual(
                    isinstance(caught.exception, memory.PlayerReferenceDisagreement), typed
                )
                if typed:
                    self.assertEqual(
                        (caught.exception.first, caught.exception.second), tuple(values[2:])
                    )
                    client.read.assert_not_called()
                client.write_many.assert_not_called()


@unittest.skipIf(numpy is None, "motion scanning requires NumPy")
class MotionScanTests(unittest.TestCase):
    def test_finds_offset_character_position_and_rejects_timer(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            samples = []
            for idx, (x, y) in enumerate([(1, 2), (2, 2), (2, 3)]):
                folder = root / str(idx)
                folder.mkdir()
                samples.append(str(folder))
                values = [x, y, 3, 100, 200, x, y + 2, 1, 300, 400, idx, 0, 0]
                (folder / "data.bin").write_bytes(struct.pack(">13f", *values))
                pose = {"position": [x, y, 3], "forward": [0, 1, 0]}
                manifest = {
                    "pid": 7,
                    "uuid": "game",
                    "process_start_ticks": "100",
                    "pose_before": pose,
                    "pose_after": pose,
                    "segments": [{"address": 0x60000000, "size": 52, "file": "data.bin"}],
                }
                (folder / "snapshot.json").write_text(json.dumps(manifest))
            args = SimpleNamespace(
                snapshots=samples, tolerance=0.003, output=str(root / "out.json")
            )
            with contextlib.redirect_stdout(io.StringIO()):
                memory.locate_motion(args)
            result = json.loads(Path(args.output).read_text())
            self.assertEqual([row["address"] for row in result], [0x60000000, 0x60000014])
            self.assertEqual(result[1]["offset_from_camera"], [0, 2, -2])

            manifest["process_start_ticks"] = "101"
            (Path(samples[-1]) / "snapshot.json").write_text(json.dumps(manifest))
            with self.assertRaisesRegex(ValueError, "same game process"):
                memory.locate_motion(args)


if __name__ == "__main__":
    unittest.main()
