"""One-off whole-reader rehearsal and refusal cases; no emulator/network access."""

import copy
import importlib.util
import json
from pathlib import Path
import struct
import sys
import tempfile
import types


ROOT = Path(__file__).resolve().parent


def module(name, path):
    spec = importlib.util.spec_from_file_location(name, path)
    result = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(result)
    return result


READER = module("waypoint_reader", ROOT / "P01-read-waypoint-map004.py")
DEFINITION = module("qualified_definition", ROOT / "P05-read-summary-definition002.py")


class Memory:
    def __init__(self):
        self.bytes = {}

    def set(self, address, value, size=4):
        self.bytes.update({address + i: byte for i, byte in enumerate(value.to_bytes(size, "big"))})

    def read(self, operation, address):
        size = {"read8": 1, "read16": 2, "read32": 4, "read64": 8}[operation]
        return int.from_bytes(bytes(self.bytes.get(address + i, 0) for i in range(size)), "big")


MEMORY = Memory()
F32, LIFE, MANAGER, STYLE, HUD, WORLD = (0x62000000, 0x62004000, 0x63000000,
                                       0x64000000, 0x65000000, 0x66000000)
for address, value in {0x01896D50: 0x60000000, 0x60000000: 0x60100000,
                       0x60100050: F32, 0x60100070: 0x2000, 0x60100074: 0,
                       F32: 0x80ABCDEF, F32 + 4: 1124, F32 + 8: 0x80802993,
                       F32 + 0x104: 0x2001, LIFE + 0x104: 0x2003,
                       F32 + 0x15C: 7, F32 + 0x170: 0x1200A031,
                       F32 + 0x114: 0x811C9DC5, F32 + 0x154: 0x811C9DC5,
                       0x01A1DC80: WORLD, WORLD + 0x110C: 56,
                       0x01ADAB1C: MANAGER, MANAGER: 1,
                       MANAGER + 0x14: 0x2000, MANAGER + 0x18: 0x150,
                       MANAGER + 0x20: 1, MANAGER + 0x2190: 0x2000,
                       MANAGER + 0x2194: 0x150, 0x01ADAB18: STYLE,
                       0x01ACBDF4: HUD, HUD + 0x900: 1,
                       0x01A1D714: 0x66800000, 0x01A1D728: 0x67000000,
                       0x01A1D72C: 0x1B0}.items():
    MEMORY.set(address, value)
for address, value in [(F32 + 0x110, 3), (F32 + 0x150, 9), (F32 + 0x151, 0),
                       (F32 + 0x118, 255), (F32 + 0x158, 255), (F32 + 0x174, 44),
                       (LIFE + 0x108, 3), (MANAGER + 0x434, 0),
                       (MANAGER + 0x435, 1), (STYLE + 9 * 10 + 0x19, 1)]:
    MEMORY.set(address, value, 1)
for address, value in [(F32 + 0x11A, 65535), (F32 + 0x15A, 65535), (F32 + 0x176, 42)]:
    MEMORY.set(address, value, 2)
for index, value in enumerate([-83.91325, -651.8061, 8.775662]):
    MEMORY.set(F32 + 0x160 + 4 * index, int.from_bytes(struct.pack(">f", value), "big"))
for index in range(20):
    MEMORY.set(0x66800008 + 4 * index, 0x12340001 if index == 0 else 0xFFFFFFFF)
MEMORY.set(0x67000018, 0x2000000011F35EC8, 8)
MEMORY.set(0x67000008, 0x0102030405060708, 8)
CATALOG = {"activity_registry": 1, "sensors": [
    {"key": "1200a031", "variant": 32, "index": 1, "auth_schema": "80802a1b",
     "initial_pending": False, "resource_address": F32, "sensor_address": F32 + 0x2000},
    {"key": "4786c0e0", "variant": 16, "index": 3, "auth_schema": "808008a3",
     "initial_pending": False, "resource_address": LIFE, "sensor_address": F32 + 0x6000}
]}
LIFETIME = {"uuid": READER.UUID, "owner": 0x12340001, "process": [1234, "fixture"]}
EXPECTED = "2000000011f35ec8"
positive = READER.snapshot(MEMORY, CATALOG, DEFINITION.resolve)
assert positive["current_map_projection"] == 7 and positive["this_registration_selected"]
assert READER.player_binding(MEMORY, LIFETIME, EXPECTED)["group"] == 0
map13 = copy.deepcopy(MEMORY)
map13.set(F32 + 0x15C, 13)
map13.set(MANAGER + 0x435, 0, 1)
assert READER.snapshot(map13, CATALOG, DEFINITION.resolve, 13)["waypoint_map"] == 13
assert READER.snapshot(map13, CATALOG, DEFINITION.resolve, 13)["current_map_projection"] == 7
checks = ["positive Map7 and reviewed Map13 with held current-map7/mode0", "owned player row/key/GROUP join"]
negative_words = [("manager count9", MANAGER, 9), ("manager count0", MANAGER, 0),
                  ("wrong registered offset", MANAGER + 0x18, 0x154),
                  ("wrong definition schema", F32 + 8, 0x80800000),
                  ("different current ordinal", WORLD + 0x110C, 104),
                  ("different map", F32 + 0x15C, 13),
                  ("too many candidates", MANAGER + 0x20, 9),
                  ("too many UI records", HUD + 0x900, 9),
                  ("absent style pointer", 0x01ADAB18, 0),
                  ("nonfinite coordinate", F32 + 0x160, 0x7F800000)]
for name, address, value in negative_words:
    sample = copy.deepcopy(MEMORY)
    sample.set(address, value)
    try:
        READER.snapshot(sample, CATALOG, DEFINITION.resolve)
    except ValueError:
        checks.append("refuses " + name)
    else:
        raise AssertionError("accepted " + name)
for name, address, value, size in [("different target", F32 + 0x176, 43, 2),
                                   ("different Kind", F32 + 0x150, 0, 1),
                                   ("objective Phase0", F32 + 0x110, 0, 1),
                                   ("changed effective mode", F32 + 0x151, 1, 1),
                                   ("Results lifetime", LIFE + 0x108, 7, 1),
                                   ("nonnull child Source", F32 + 0x158, 28, 1)]:
    sample = copy.deepcopy(MEMORY)
    sample.set(address, value, size)
    try:
        READER.snapshot(sample, CATALOG, DEFINITION.resolve)
    except ValueError:
        checks.append("refuses " + name)
    else:
        raise AssertionError("accepted " + name)
for name, address, value, size in [("wrong owned character", 0x67000018, 0x200000000EF35EC8, 8),
                                   ("wrong GROUP", 0x67000004, 1, 1),
                                   ("duplicate owner row", 0x6680000C, 0x12340001, 4)]:
    sample = copy.deepcopy(MEMORY)
    sample.set(address, value, size)
    try:
        READER.player_binding(sample, LIFETIME, EXPECTED)
    except ValueError:
        checks.append("refuses " + name)
    else:
        raise AssertionError("accepted " + name)

# Execute main with the actual pinned resolver import and only stub native I/O.
sys.modules["rpcs3ctl"] = types.SimpleNamespace(PineClient=lambda port: MEMORY)
sys.modules["rpcs3_sensor_catalog"] = types.SimpleNamespace(catalog=lambda client: CATALOG)
sys.modules["rpcs3_transition_state"] = types.SimpleNamespace(verify_peer=lambda port, pid: None)
sys.modules["rpcs3_memory"] = types.SimpleNamespace(
    relocation_lifetime=lambda client, expected=None: (LIFETIME, 0x12340000),
    actor_snapshot=lambda client, address: {"uuid": READER.UUID, "camera": {"camera_mode": 4}})
with tempfile.TemporaryDirectory(prefix="waypoint-reader-offline-") as temporary:
    base = Path(temporary)
    admission = {"checks_passed": True, "current": {"Index": 56}, "epoch": 0,
                 "join": {"character_key_hex": EXPECTED}}
    (base / "admission.json").write_text(json.dumps(admission))
    sys.argv = ["reader", "--admission", str(base / "admission.json"), "--definition-helper",
                str(ROOT / "P05-read-summary-definition002.py"), "--output", str(base / "output.json")]
    READER.main()
    assert json.loads((base / "output.json").read_text())["before"]["this_registration_selected"]
checks.append("whole main path/pinned actual resolver import/output serialization, stub native I/O")
print(json.dumps({"status": "passed", "checks": checks, "runtime": False}, indent=2))
