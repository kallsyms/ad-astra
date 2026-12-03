"""Safety controls for the source-qualified, player-only resource writer."""
import contextlib
import io
import json
from pathlib import Path
import runpy
import struct
import sys
import tempfile
import types
import unittest
from unittest.mock import patch

from assist_memory import PlayerChanged

SCRIPT = Path(__file__).with_name("vitality_refresh.py")


class NativeMemory:
    def __init__(self, **changes):
        self.start_ticks = 123
        self.current = [0.6405460834503174, 1.0, 1.0, 1.0]
        self.secondary = bytes(160)
        self.writes = []
        self.dead = False
        self.lost_after_write = False
        self.native_change_after = False
        self.changed = False
        self.fail_write = False
        self.bad_readback = False
        self.bad_image = False
        self.body = 0x123
        self.closed = False
        self.__dict__.update(changes)

    def component(self, component, player):
        if self.writes and self.lost_after_write:
            raise ValueError("actual player lifetime changed")
        return 1000

    def u32(self, address):
        assert address == 1000 + 0x30C
        return int(self.dead)

    def read(self, address, fmt):
        if fmt == "q":
            assert address == 1000 + 0x2F8
            return (10000 - address,)
        assert address == 10016 and fmt == "f"
        return (0.8 if self.writes and self.bad_readback else self.current[0],)

    def write(self, address, data):
        self.writes.append((address, data))
        if self.fail_write:
            raise OSError("uncertain native write")
        assert address == 10016 and len(data) == 4
        self.current[0] = struct.unpack("<f", data)[0]

    def close(self):
        self.closed = True


def run_control(memory):
    modules = {name: types.ModuleType(name) for name in
               ("assist_memory", "damage_observe", "vitality_assist")}
    modules["assist_memory"].Memory = lambda pid, writable=False: memory
    modules["assist_memory"].PlayerChanged = PlayerChanged
    modules["vitality_assist"].discover = lambda value: (
        dict(body=memory.body, owner=0x456, pid=9, start_ticks=123),
        dict(handle=0x789, definition=0x80A6A128))
    modules["damage_observe"].load_contract = lambda path: {}

    def image(value, contract):
        if memory.bad_image:
            raise ValueError("native damage getter fingerprint differs")

    def array(value, base, offset, count, schema, stride):
        assert base == 1000 and count == 4
        if offset == 0x2F0:
            assert schema == 0x808028DF and stride == 4
            if memory.writes and memory.native_change_after and not memory.changed:
                # Independent native damage/bookkeeping after immediate write
                # verification is allowed; no second helper write is needed.
                memory.current[0] = 0.9
                memory.current[1] = 0.95
                memory.secondary = bytes([1]) + bytes(159)
                memory.changed = True
            return struct.pack("<4f", *memory.current)
        assert offset == 0x318 and schema == 0x80802C31 and stride == 40
        return memory.secondary

    modules["damage_observe"].check_image = image
    modules["damage_observe"].array = array
    with tempfile.TemporaryDirectory() as directory:
        output = Path(directory) / "write.jsonl"
        argv = [str(SCRIPT), "9", "--start-ticks", "123", "--body", "00000123",
                "--contract", "source.json", "--refresh", "--once",
                "--output", str(output)]
        error = None
        with patch.dict(sys.modules, modules), patch.object(sys, "argv", argv):
            with contextlib.redirect_stdout(io.StringIO()):
                try:
                    runpy.run_path(str(SCRIPT), run_name="__main__")
                except (ValueError, OSError) as caught:
                    error = caught
        rows = [json.loads(row) for row in output.read_text().splitlines()] if output.exists() else []
    return error, rows


class RefreshControls(unittest.TestCase):
    def test_recorded_native_damage_refresh_writes_only_one_current_float(self):
        memory = NativeMemory()
        error, rows = run_control(memory)
        self.assertIsNone(error)
        self.assertEqual(memory.writes, [(10016, struct.pack("<f", 1.0))])
        self.assertEqual(memory.current, [1.0] * 4)
        self.assertEqual(memory.secondary, bytes(160))
        self.assertTrue(memory.closed)
        self.assertTrue(any(row["kind"] == "verified" for row in rows))

    def test_later_native_damage_and_secondary_updates_are_not_helper_writes(self):
        memory = NativeMemory(native_change_after=True)
        error, rows = run_control(memory)
        self.assertIsNone(error)
        self.assertEqual(len(memory.writes), 1)
        verified = next(row for row in rows if row["kind"] == "verified")
        self.assertTrue(verified["native_changed_after"])
        self.assertEqual(verified["written_value"], 1.0)

    def test_stale_and_dead_boundaries_write_nothing(self):
        for changes in (dict(body=0x124), dict(start_ticks=124), dict(dead=True),
                        dict(current=[0.5, 0.0, 1.0, 1.0]), dict(bad_image=True)):
            with self.subTest(changes=changes):
                memory = NativeMemory(**changes)
                error, _ = run_control(memory)
                self.assertIsNotNone(error)
                self.assertEqual(memory.writes, [])

    def test_uncertain_write_readback_and_lifetime_loss_never_retry(self):
        for changes in (dict(fail_write=True), dict(bad_readback=True),
                        dict(lost_after_write=True)):
            with self.subTest(changes=changes):
                memory = NativeMemory(**changes)
                error, rows = run_control(memory)
                self.assertIsNotNone(error)
                self.assertEqual(len(memory.writes), 1)
                self.assertFalse(any(row["kind"] == "verified" for row in rows))

    def test_full_current_meter_is_observed_without_writing(self):
        memory = NativeMemory(current=[1.0] * 4)
        error, rows = run_control(memory)
        self.assertIsNone(error)
        self.assertEqual(memory.writes, [])

    def test_observed_empty_first_layer_is_not_native_death(self):
        memory = NativeMemory(current=[0.0, 0.9520609974861145, 1.0, 1.0])
        error, rows = run_control(memory)
        self.assertIsNone(error)
        self.assertEqual(len(memory.writes), 1)
        self.assertEqual(memory.current[1], 0.9520609974861145)


if __name__ == "__main__":
    unittest.main()
