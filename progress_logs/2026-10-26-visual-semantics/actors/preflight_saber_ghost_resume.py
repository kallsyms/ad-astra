#!/usr/bin/env python3
"""Offline execution preflight; no network, controller, PINE or guest writes."""
import copy
import hashlib
import importlib.util
import json
from pathlib import Path
import struct
import sys
import tempfile
from types import SimpleNamespace
from unittest.mock import patch

HERE = Path(__file__).resolve().parent
REPO = HERE.parents[2]
sys.path[:0] = [str(REPO / "tools"), str(REPO / "tools/tests"), str(HERE)]
import read_saber_ghost as observer
import run_saber_ghost_enabled_resume as batch
from decode_bap_schema_bits import BitReader
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient
from rpcs3_echo_wall_probe import Reader
from test_echo_wall_probe import RetainedClient
from rpcs3_mission_route import validate_route


frozen = json.loads((REPO / ".d1/visual-semantics-actors-current/ghost-link-offline-inputs.json").read_text())


class Bits(BitReader):
    def u(self, width):
        return self.read_uint(width)


elf = REPO / ".d1/ps3-capture/EBOOT.1.24.ca.elf"
native = NativeSchemaReader(ElfImageClient(elf, 0x10000))
record, = frozen["original_F63"]
bits = Bits(bytes.fromhex(record["record"]["payload_hex"]))
reset, present = bits.u(1), bits.u(1)
fields = native.read(bits, 0x808030CC)
sense = bits.u(1)
assert (reset, present, sense, bits.nbit) == (1, 1, 0, 36)
assert fields == [{"offset": "0", "present": True, "value": 0x80000000},
                  {"offset": "4", "present": True, "value": 0}]
for name in ("fallen_saber_shore_grottos.json", "fallen_saber_shore_hatch_front_measured_floor.json"):
    validate_route(json.loads((REPO / "tools/input_examples/routes" / name).read_text()))

requests, tapes = [], []
states = {"cb4a0b0c:63:9": {"RestartRevision": 0, "Enabled": False},
          "3e36929d:22:84": {"Channels": [{"Target": 0, "Revision": 0, "Immediate": False} for _ in range(3)]}}
states["3e36929d:22:84"]["Channels"][0].update(Target=1, Revision=1)
baselines = {}


def fake_run(command, **kwargs):
    if command[0] == "docker":
        tapes.append(command)
    else:
        item = json.loads(kwargs["input"])
        requests.append(item)
        key = "cb4a0b0c:63:9" if item["family"] == 63 else "3e36929d:22:84"
        result = {"session_id": "offline", "current": {"Index": 120}}
        action = item["action"]
        if action == "inspect":
            result["states"] = copy.deepcopy(states)
        elif action == "capture":
            baselines[item["baseline_id"]] = copy.deepcopy(states[key])
            result["baseline"] = copy.deepcopy(states[key])
        else:
            result["before"] = copy.deepcopy(states[key])
            if action == "setup":
                states[key] = copy.deepcopy(item["setup_state"])
            elif action == "publish":
                assert item["field"] == "/Enabled"
                states[key]["Enabled"] = item["value"]
            else:
                assert action == "restore"
                states[key] = copy.deepcopy(baselines[item["baseline_id"]])
            result["committed"] = copy.deepcopy(states[key])
        json.dump({"status": "observed" if action in ("inspect", "capture") else "written", "result": result}, kwargs["stdout"])
    return SimpleNamespace(returncode=0, stderr="")


with tempfile.TemporaryDirectory() as temp:
    root = Path(temp)
    (root / "probe").mkdir()
    with patch.object(batch, "ROOT", root), patch.object(sys, "argv", ["batch", "--pid", "1", "--guardian", "2", "--session", "offline"]), \
            patch.object(batch.subprocess, "run", fake_run), patch.object(batch.time, "sleep"):
        batch.main()
    assert json.loads((root / "probe/f63-saber-enabled002/completed.json").read_text())["ghost_restored_exactly"]
assert len(requests) == 7 and len(tapes) == 4

source = RetainedClient()
row = source.floor["bound_resolution"]
reference = [int(v, 16) for v in row["reference"]]
physical = row["component"]
source.values[row["resource_root"]] = row["resource_table"] - ((reference[1] >> 13) & 0x3FF) * 64
for offset, value in ((0, 0x809A4805), (4, 0x204), (8, 0x80803139), (0x14, reference[1])):
    source.values[physical + offset] = value
owner = frozen["hatch_sample"]["physical"]["owner"]
for offset, value in ((0x88, 0), (0x184, struct.unpack(">I", struct.pack(">f", 3))[0]),
                      (0x188, 0), (0x18D, 0), (0x190, 0), (0x1C, owner)):
    source.values[physical + offset] = value
resource, sensor = 0x60100000, 0x60110000
for offset, value in ((0, 0x80CC24F5), (4, 0x1A8), (8, 0x808031F0), (0x104, 0x12345678),
                      (0x140, 0), (0x144, 0), (0x148, 0), (0x14C, 0), (0x150, 0),
                      (0x154, reference[0]), (0x158, reference[1])):
    source.values[resource + offset] = value
for offset, value in enumerate((0xCB4A0B0C, 0x3F000009, 0x8080315E, 0x808030CC)):
    source.values[sensor + offset * 4] = value
entry = {"key": "cb4a0b0c", "variant": 63, "index": 9, "activity": 15,
         "sense_schema": "8080315e", "auth_schema": "808030cc", "initial_pending": False,
         "update_pending": False, "resource_address": resource, "sensor_address": sensor}


held_hatch_target = 1


class FakeHatch:
    def __init__(self, pid, guardian):
        self.reader, self.client, self.identity = Reader(source), source, (pid, 123)

    def context(self):
        return (1, 2, 3)

    def sample(self):
        sample = copy.deepcopy(frozen["hatch_sample"])
        sample["physical"]["motion_current"] = sample["physical"]["motion_target"] = held_hatch_target
        return sample


refusals = []
with patch.object(observer, "HatchReader", FakeHatch), patch.object(observer, "catalog", lambda _: {"sensors": [entry]}), \
        patch.object(observer, "player_snapshot", lambda *args: ({"position": [1, 2, 3]}, 2)):
    reader = observer.ScannerReader(1, 2)
    reader.sample(1)
    for name, address, value in (("marker", row["marker_address"], reference[0] ^ 1),
                                 ("header", physical + 8, 0), ("handle", physical + 0x14, 0),
                                 ("revision", physical + 0x188, 1), ("progress", physical + 0x190, 0x3F800000),
                                 ("owner", physical + 0x1C, owner ^ 1)):
        previous = source.values[address]
        source.values[address] = value
        try:
            reader.sample(1)
        except RuntimeError:
            refusals.append(name)
        else:
            raise AssertionError("missing refusal: " + name)
        finally:
            source.values[address] = previous

    def screenshot(command, **kwargs):
        assert command[-1] == "--full-screen"
        Path(command[-2]).write_bytes(b"offline synthetic screen; not native evidence")
        return SimpleNamespace(returncode=0)

    with tempfile.TemporaryDirectory() as temp:
        for phase, enabled, target, count in (("S", 0, 0, 1), ("A", 0, 1, 4), ("B", 1, 1, 4), ("C", 0, 1, 4), ("R", 0, 0, 1)):
            held_hatch_target = target
            source.values[resource + 0x144] = source.values[physical + 0x88] = enabled
            output = Path(temp) / phase
            arguments = ["observer", "--pid", "1", "--guardian", "2", "--enabled", str(enabled),
                         "--hatch-target", str(target), "--frames", str(count), "--output", str(output)]
            with patch.object(sys, "argv", arguments), patch.object(observer.subprocess, "run", screenshot), patch.object(observer.time, "sleep"):
                observer.main()
            assert len(json.loads((output / "samples.json").read_text())) == count

receipt = {"status": "offline full-path preflight passed", "requests": requests,
           "tape_commands": tapes, "guard_refusals": refusals, "original_F63_record": record,
           "native_decoded_fields": fields, "route_validation": "both unchanged routes passed",
           "source_hashes": {p.name: hashlib.sha256(p.read_bytes()).hexdigest()
                             for p in (HERE / "read_saber_ghost.py", HERE / "run_saber_ghost_enabled_resume.py")},
           "limits": "Request/screenshot/clock/PINE/world interfaces were stubbed. The scanner-specific synthetic header/state uses an independently retained allocation resolver fixture. This executes all code paths without qualifying a live binding, prompt or effect."}
(HERE / "ghost-link-resume-offline-preflight.json").write_text(json.dumps(receipt, indent=2) + "\n")
print(json.dumps({"requests": len(requests), "tapes": len(tapes), "guard_refusals": refusals}))
