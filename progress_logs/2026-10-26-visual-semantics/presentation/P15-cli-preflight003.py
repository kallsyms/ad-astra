#!/usr/bin/env python3
"""Fresh-process, offline mocked CLI main paths; never live RPCS3 evidence."""

import argparse
import importlib
import json
import os
from pathlib import Path
import runpy
import struct
import subprocess
import sys
import time


ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/presentation/results-team001")
EVIDENCE = Path("/mnt/nas/srv/tmp/d1-visual-semantics-20261026/presentation/results-team001/runtime002")
parser = argparse.ArgumentParser()
parser.add_argument("mode", choices=("reader", "caller"))
parser.add_argument("--scenario", choices=("miss", "qualified", "missing_metadata"), required=True)
args, forwarded = parser.parse_known_args()
assert os.environ.get("P15_OFFLINE_CLI_MOCK") == "1", "Never load the mock in a live client"
real_run = subprocess.run
real_replace = Path.replace
real_read_text, real_read_bytes = Path.read_text, Path.read_bytes


class Memory:
    def __init__(self):
        self.bytes = {}
        self.tables = {}
        self.resources = {0x80B1A06D: 0x70010000, 0x1001: 0x70020000, 0x1002: 0x70030000,
                          0x1010: 0x70040000, 0x1011: 0x70050000}
        for name in ("native-source-windows001.json", "eligibility-code003.json"):
            for window in json.loads((Path("/run/source") / name).read_text())["windows"]:
                self.blob(window["address"], bytes.fromhex(window["raw_hex"]))
        self.word(0x01896D50, 0x30001000)
        self.word(0x30001000, 0x30002000)
        for handle, address in self.resources.items():
            signed = handle if handle < 0x80000000 else handle - 0x100000000
            shifted = signed >> 13
            bank = shifted & ((((shifted & 0xFFFFFFFF) >> 18) | 0x3FF))
            if bank not in self.tables:
                self.tables[bank] = 0x61000000 + len(self.tables) * 0x100000
            table, data = 0x30002000 + bank * 64, self.tables[bank]
            self.word(table + 0x10, data); self.word(table + 0x30, 0x20); self.word(table + 0x34, 0xFFFFFFFF)
            slot = data + (handle & 0x1FFF) * 0x20
            self.word(slot + 8, (slot - address) & 0xFFFFFFFF)
        request = EVIDENCE / "probe/request.json"
        action = json.loads(request.read_text())["action"] if request.exists() else "capture"
        secondary = action == "setup95"
        selected_team = secondary and args.scenario == "qualified"
        self.word(0x01B28860, 0x60001000)
        state = 0x60001008
        self.value(state + 0x1820, 163, 2); self.value(state + 0x17EE, 163, 2)
        self.value(state + 0x1822, 95 if secondary else 0xFFFF, 2)
        self.word(state + 0x1824, 0 if secondary else 0xFFFFFFFF)
        self.word(0x01ACBE7C, 0x80B1A06D); self.word(0x01ACBE80, 0x920 if selected_team else 0xE0)
        self.word(0x70010004, 53); self.word(0x70010008, 8)
        rows = json.loads(Path("/run/source/known-config-rows003.json").read_text())
        self.blob(0x700100E0, bytes.fromhex(rows["normal"]))
        self.blob(0x70010920, bytes.fromhex(rows["team"]))
        self.word(0x60060110, 1); self.value(0x60060120, 0x2000000021F35EC8, 8)
        self.word(0x60064580, 0x80AA3D8B if selected_team else 0x80AA3D87)
        self.value(0x60065108, 3, 1)
        self.word(0x01A1D714, 0x30010000); self.word(0x01A1D728, 0x60070000); self.word(0x01A1D72C, 0x1B0)
        self.word(0x30010008, 0x80500001); self.value(0x60070018, 0x2000000021F35EC8, 8)
        self.word(0x60070050, 0x1001); self.word(0x60070054, 0x80500001)
        self.word(0x7002013C, 0xFFFFFFFF if args.scenario == "missing_metadata" else 0x1002)
        self.word(0x70020140, 0x20); self.word(0x6008000C, 0x80500001)
        self.value(0x60050000 + 0x16D44, 0, 2); self.value(0x60050000 + 0x16D46, 2, 2)
        for ordinal, handle in enumerate((0x1010, 0x1011)):
            self.value(0x60050000 + 0x15510 + ordinal * 2, ordinal, 2)
            self.word(0x60050000 + 0x510 + ordinal * 28, handle)
            self.word(0x60050000 + 0x514 + ordinal * 28, 0)
            self.word(0x60050000 + 0x518 + ordinal * 28, 0)
            self.value(self.resources[handle] + 0x108, ordinal, 1)
        self.word(0x01899968, 0x60090000); self.word(0x60090000, 0x80B10001)

    def blob(self, address, data):
        for offset, value in enumerate(data):
            self.bytes[address + offset] = value

    def value(self, address, value, size):
        self.blob(address, value.to_bytes(size, "big"))

    def word(self, address, value):
        self.value(address, value, 4)

    def read(self, name, address):
        size = {"read8": 1, "read16": 2, "read32": 4, "read64": 8}[name]
        return int.from_bytes(bytes(self.bytes.get(address + i, 0) for i in range(size)), "big")


class FakePine:
    def __init__(self, port):
        assert port == 28012
        self.memory = Memory()

    def read(self, name, address):
        return self.memory.read(name, address)

    def read_many(self, requests):
        return [self.read(*request) for request in requests]

    def status(self):
        return {"status": "running"}

    def query_string(self, name):
        return {"uuid": "PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a", "id": "NPUB31202", "game-version": "01.24"}[name]

    def write(self, *unused):
        raise AssertionError("Offline reader called a write API")


def mock_proc_text(path, *values, **options):
    if str(path) == "/proc/4242/stat":
        return "4242 (rpcs3) " + " ".join(["S"] + ["0"] * 18 + ["424242"])
    return real_read_text(path, *values, **options)


def mock_proc_bytes(path):
    return b"/run/rpcs3\0" if str(path) == "/proc/4242/cmdline" else real_read_bytes(path)


def request_replace(path, destination):
    output = real_replace(path, destination)
    if str(destination) == str(EVIDENCE / "probe/request.json"):
        request = json.loads(output.read_text())
        assert request["domain"] == "results_config" and request["scope"] == "activity"
        assert request["action"] in ("capture", "setup95", "restore")
        assert request["expected_session_id"] == "activity-mocked" and request["catalog"] == "restoration"
        now = int(time.time() * 1000)
        receipt = {"case_id": request["case_id"], "status": "observed" if request["action"] == "capture" else "written",
                   "binary_sha256": "ccbaee997c037c2b8e31be7db38bac158104efe54868b56d4521733eb4c0c3ea",
                   "started_unix_milli": now, "finished_unix_milli": now,
                   "result": {"offline_mock_transport": True}}
        with (EVIDENCE / "probe/receipts.jsonl").open("a") as stream:
            stream.write(json.dumps(receipt) + "\n")
    return output


def transport(command, *values, **options):
    assert command[:2] == ["docker", "exec"]
    position = command.index("d1-presentation-results-team002-client")
    argv = command[position + 1:]
    if argv[:2] == ["python3", "/run/tools/rpcs3ctl.py"]:
        assert argv[2] == "pad" and argv[3] in ("stick", "clear")
        return subprocess.CompletedProcess(command, 0, "mock ordinary pad acknowledgement\n", "")
    assert argv[:2] == ["python3", "/run/local-tools/P15-read-config-prequalification003.py"]
    return real_run(["python3", "/run/local-tools/P15-cli-preflight003.py", "reader", "--scenario", args.scenario,
                     *argv[2:]], *values, **options)


if args.mode == "reader":
    # Import real modules first, so missing dependencies are not hidden by mock
    # module stubs. Only the transport/native values are substituted afterwards.
    sys.path.insert(0, "/run/tools")
    control = importlib.import_module("rpcs3ctl")
    memory = importlib.import_module("rpcs3_memory")
    sensors = importlib.import_module("rpcs3_sensor_catalog")
    control.PineClient = FakePine
    memory.discover_actor_address = lambda client: 0x60080090
    memory.actor_snapshot = lambda client, address: {"uuid": "PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a",
                                                    "position": [47.22, -738.73, 10.27], "camera": {"camera_mode": 4}}
    sensors.catalog = lambda client: {"activity_registry": 147, "registry_address": 0x60050000,
                                     "sensors": [{"key": "4786c0e0", "variant": family, "index": index,
                                                  "auth_schema": schema, "initial_pending": False,
                                                  "resource_address": address}
                                                 for family, index, schema, address in [(15, 0, "808008d0", 0x60060000),
                                                                                         (16, 3, "808008a3", 0x60065000)]]}
    Path.read_text, Path.read_bytes = mock_proc_text, mock_proc_bytes
    sys.argv = ["/run/local-tools/P15-read-config-prequalification003.py", *forwarded]
    runpy.run_path(sys.argv[0], run_name="__main__")
else:
    subprocess.run = transport
    Path.replace = request_replace
    sys.argv = [str(ROOT / "P15-config-prequalification003.py")]
    runpy.run_path(sys.argv[0], run_name="__main__")
