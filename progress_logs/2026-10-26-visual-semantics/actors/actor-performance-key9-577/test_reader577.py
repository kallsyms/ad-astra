"""Finite complete-CLI and independent native-guard controls for task6."""
import contextlib
import copy
import io
import json
from pathlib import Path
import struct
import sys
import tempfile
import types
import unittest
from unittest.mock import patch

import read_performance577 as reader
import reader_fixture577 as fixture

HERE = Path(__file__).resolve().parent
SOURCE = json.loads((HERE / "native_source577.json").read_text())
CHARACTER = 0x2000000021F35EC8
PROCESS = (69, 123456)


def put_bytes(client, address, data):
    if len(data) % 4:
        raise ValueError("word fixture expected")
    client.put(address, *struct.unpack(">" + "I" * (len(data) // 4), data))


def native_fixture(mode="idle"):
    client, registry, slot = fixture.pilot_fixture()
    original_read = client.read

    def read(kind, address):
        if kind == "read64":
            return original_read("read32", address) << 32 | original_read("read32", address + 4)
        return original_read(kind, address)

    client.read = read
    client.status = lambda: {"status": "running"}
    client.query_string = lambda name: reader.UUID
    for row in SOURCE["native_spans"]:
        put_bytes(client, int(row["start"], 16), bytes.fromhex(row["raw_hex"]))
    # Extend the retained independent route071 memory fixture with the new
    # exact installed exports and native task references, not a Go mirror.
    controller, actor = slot(6)[1], 0x66000000 + 4 * 0x28E0
    owner = 0x24680001
    entity = 0x64800000 + 0xC0
    sensor_registry = 0x610F0000
    client.put(0x01A1DEC0, 1 << 16)
    client.put(0x01917100 + 64 + 0x30, sensor_registry)
    client.put(sensor_registry + 4, 1)
    client.put(sensor_registry + 8, 100, 0, reader.pilot.KEY, registry["context_handle"])
    controller_handle = 0x009A0004
    fixture.resource_fixture(client, controller_handle, controller)
    client.put(controller, 0x80D0037B, 0xA64, 0x80800904)
    client.put(sensor_registry + 0x510 + 28 * 6, controller_handle, 0, 0)
    fixture.resource_fixture(client, 0x80D0BF36, 0x72010000)
    fixture.resource_fixture(client, 0x80D1A832, 0x72020000)
    client.put(actor + 0x1C, 0x80D1A832, 0x811C9DC5)
    client.put(0x72020000 + 0x10, 116 << 16)
    client.put(0x72020000 + 0x40, 0x80D1AD6D)
    client.put(0x01A1DF60, 0)
    client.put(0x01A1DF68 + 0xA8, 0xCBFDCA32)
    client.put(actor + 0x1E70, 0, int(mode == "active"))
    director = 0x610F1000
    client.put(0x01ABC8AC, director)
    client.put(director + 0x90, 144)
    player_row, f12 = 0x610F2000, 0x62800000
    f12_handle = 0x00A40009
    fixture.resource_fixture(client, f12_handle, f12)
    client.put(player_row + 0x50, f12_handle)
    client.put(f12 + 8, 0x8080295E)
    client.put(f12 + 0x180, CHARACTER >> 32, CHARACTER & 0xFFFFFFFF)
    data, stride = 0x65000000, 0x1000
    client.put(0x01A21CB8, data, stride)
    client.put(0x01A21CD4, 0)
    group = data + 3 * stride
    client.put(group, 0, 0x80D0BF36, 0)
    client.put(group + 0x14, reader.ABSENT)
    table = 0x72010000 + 0x1C
    client.put(table, 0, 32, 0x40)
    client.put(table + 0x10, 0x100)
    for index in range(32):
        client.put(table + 0x40 + 0x18 + index * 8, 0, 0)
    specifications = [
        (0xF14A44EC, 0x8080276F, 0x1000, 0x009C0005,
         [0x809DCB91, 0x39C, 0x80802639], 0x018F2358, 0x01BD8938),
        (0x4061480D, 0x808023F9, 0x2000, 0x009E0006,
         [0x809DC5FB, 0x67C, 0x808020D9], 0x018F1B6C, 0x01BD0338),
        (0xA5A47448, 0x8080079A, 0x3000, 0x00A00007,
         [0x809DCA9A, 0x350, 0x80800610], 0x018DF4E8, 0x01AB4EC0),
    ]
    addresses = []
    for index, (guid, type_id, offset, handle, definition, global_cell, type_object) in enumerate(specifications):
        value = (guid + (guid << 4)) & 0xFFFFFFFF
        value ^= value >> 10
        value = (value + (value << 7)) & 0xFFFFFFFF
        value ^= value >> 13
        bucket = table + 0x40 + 0x18 + (value & 31) * 8
        while client.memory[bucket] != 0:
            client.put(bucket + 4, client.memory[bucket + 4] | 0x8000)
            bucket = table + 0x40 + 0x18 + (((bucket - table - 0x40 - 0x18) // 8 + 1) & 31) * 8
        client.put(bucket, guid, index << 16 | 1)
        record = table + 0x100 + 0x20 + 28 * index
        client.put(record, 0, offset, 0, type_id)
        address = 0x62700000 + offset
        fixture.resource_fixture(client, handle, address)
        client.put(address, *definition)
        client.put(address + 0x14, handle)
        client.put(address + 0x1C, owner)
        client.put(global_cell, type_object)
        client.put(type_object, type_id)
        addresses.append(address)
    parent, child, task = addresses
    client.put(0x018C1170, 0x8080276F)
    client.put(0x018C06C0, 0x808023F9)
    client.put(parent + 0x2AC, 1, 0x5000)
    client.put(parent + 0x5000 + 0x2D0, 0, 0, 0x809DD80E, 0x009E0006, 0, 0x808023F9)
    fixture.resource_fixture(client, 0x809DD80E, 0x73000000)
    client.put(0x73000000 + 0x10, 0x10)
    client.put(0x73000000 + 0x38, 0x01885E98, 0)
    client.put(child + 0x254, 13, 0xE8)
    task_row = child + 0xE8 + 0x268 + 6 * 56
    client.put(task_row + 0x2C, 0x00A00007, 0)
    client.put(child + 0x31C, reader.ABSENT if mode == "idle" else 6)
    client.put(0x01A21138, 1 << (owner & 31))
    if mode == "active":
        client.put(0x64000000 + 0xB8, 1)
        runtime = controller + 0x180
        client.put(runtime + 8, 0)
        client.put(runtime + 0x10, 1)
        payload_handle, payload = 0x00A20008, 0x62900000
        fixture.resource_fixture(client, payload_handle, payload)
        client.put(runtime + 0x820, 0x013E7478, 0, 0, 0x12340004, payload_handle, 0)
        client.put(payload + 0x10, 0x07EBF354, 0x5783B29A, 0x811C9DC5)
    return client, dict(process=list(PROCESS), character=f"{CHARACTER:016x}"), dict(
        actor=actor, owner=owner, entity=entity, parent=parent, child=child, task=task,
        task_row=task_row, player_row=player_row)


@contextlib.contextmanager
def runtime_modules(client, positions):
    modules = {
        "rpcs3ctl": types.SimpleNamespace(PineClient=lambda port: client),
        "rpcs3_assist_probe": types.SimpleNamespace(
            process_identity=lambda: PROCESS,
            player_snapshot=lambda client, guardian=None: ({"address": 0x610F3000, "position": [0, 0, 0]}, 77)),
        "rpcs3_transition_state": types.SimpleNamespace(verify_peer=lambda port, pid: None),
        "read_lair_player_reference": types.SimpleNamespace(
            read_player_candidates=lambda client, guardian, character: {"player_row": positions["player_row"]}),
    }
    with patch.dict(sys.modules, modules):
        yield modules


class Controls(unittest.TestCase):
    def test_complete_main_idle_and_actual_task6(self):
        for mode in ("idle", "active"):
            client, binding, at = native_fixture(mode)
            with tempfile.TemporaryDirectory() as tmp, runtime_modules(client, at):
                root = Path(tmp)
                (root / "binding.json").write_text(json.dumps(binding))
                output = root / "actual.json"
                with contextlib.redirect_stdout(io.StringIO()):
                    code = reader.main(["--binding", str(root / "binding.json"), "--source",
                                        str(HERE / "native_source577.json"), "--generation", "3",
                                        "--mode", mode, "--output", str(output)])
                value = json.loads(output.read_text())
                self.assertEqual(code, 0, value.get("error"))
                self.assertTrue(value["qualified"])
                self.assertEqual(value["current_task"], -1 if mode == "idle" else 6)
                self.assertEqual((value["writes"], value["controls"]), (0, 0))

    def test_exact_prerequisite_refusals(self):
        cases = [
            ("effective pending-command", lambda c, a: c.put(0x01A1DF68 + 0xA8, 0x811C9DC5)),
            ("current task", lambda c, a: c.put(a["child"] + 0x31C, 5)),
            ("not active", lambda c, a: c.put(0x01A21138, 0)),
            ("task6 initialized", lambda c, a: c.put(a["task_row"] + 0x2C, reader.ABSENT, 0)),
            ("owner", lambda c, a: c.put(a["task"] + 0x1C, a["owner"] + 0x800000)),
            ("registry alignment", lambda c, a: c.put(0x018C1170, 0x808023F9)),
            ("actual category0", lambda c, a: c.put(a["parent"] + 0x5000 + 0x2D0 + 16, 4)),
            ("AI interface", lambda c, a: c.put(a["actor"] + 0x1C, 0x80D1A833)),
        ]
        for message, mutate in cases:
            with self.subTest(message=message):
                client, binding, at = native_fixture()
                mutate(client, at)
                with runtime_modules(client, at), self.assertRaisesRegex(RuntimeError, message):
                    reader.sample(client, binding, 3, SOURCE)

    def test_active_requires_graph_and_exact_key_body(self):
        for mutate, expected in [
            (lambda c, a: c.put(a["actor"] + 0x1E70, 0, 0), "not admitted"),
            (lambda c, a: c.put(0x62900000 + 0x14, 0x7D0D39A9), "task body"),
        ]:
            client, binding, at = native_fixture("active")
            mutate(client, at)
            with runtime_modules(client, at), self.assertRaisesRegex(RuntimeError, expected):
                reader.sample(client, binding, 3, SOURCE, "active")

    def test_late_full_task_owner_replacement_refuses(self):
        client, binding, at = native_fixture()
        original = client.read
        count = 0

        def read(kind, address):
            nonlocal count
            if kind == "read32" and address == at["child"] + 0x31C:
                count += 1
                if count == 2:
                    client.put(at["task"] + 0x1C, at["owner"] + 0x800000)
            return original(kind, address)

        client.read = read
        with runtime_modules(client, at), self.assertRaisesRegex(RuntimeError, "changed|owner"):
            reader.sample(client, binding, 3, SOURCE)

    def test_main_wrong_source_and_missing_output_refuse_without_native_reads(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            (root / "source.json").write_text("{}")
            (root / "binding.json").write_text("{}")
            calls = []
            with patch.dict(sys.modules, {"rpcs3ctl": types.SimpleNamespace(PineClient=lambda port: calls.append(port))}):
                with contextlib.redirect_stdout(io.StringIO()):
                    code = reader.main(["--binding", str(root / "binding.json"), "--source",
                                        str(root / "source.json"), "--generation", "3",
                                        "--output", str(root / "refused.json")])
                self.assertEqual(code, 1)
                self.assertEqual(calls, [])
                with self.assertRaisesRegex(RuntimeError, "prepared directory"):
                    reader.main(["--binding", str(root / "binding.json"), "--source",
                                 str(root / "source.json"), "--generation", "3",
                                 "--output", str(root / "missing" / "result.json")])
                self.assertEqual(calls, [])


if __name__ == "__main__":
    unittest.main()
