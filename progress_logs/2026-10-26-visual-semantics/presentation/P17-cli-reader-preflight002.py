#!/usr/bin/env python3
"""Fresh-process CLI reader checks with modeled memory; never live evidence."""
import argparse
import importlib
import json
import os
from pathlib import Path
import runpy
import struct
import sys

parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument("scenario", choices=("qualified", "wrong_team", "wrong_metadata_team", "missing_metadata", "wrong_config"))
parser.add_argument("--output", required=True)
parser.add_argument("--phase", type=int, choices=(3, 7), default=3)
parser.add_argument("--state", type=Path)
parser.add_argument("--admission", type=Path, default=Path("/run/preflight/admission-mock007.json"))
args = parser.parse_args()
assert os.environ.get("P15_OFFLINE_CLI_MOCK") == "1", "Never load the mock in a live client"
original_text, original_bytes = Path.read_text, Path.read_bytes
config = json.loads(Path("/run/source/entry-configuration001.json").read_text())
team_source = json.loads(Path("/run/source/anomaly-Team-source006.json").read_text())


class Memory:
    def __init__(self):
        self.bytes = {}
        self.resources = {0x80B1A06D: 0x70010000, 0x80AA3D91: 0x70020000,
                          0x1001: 0x70030000, 0x1002: 0x70040000,
                          0x1010: 0x70050000, 0x1011: 0x70060000, 0x1012: 0x70070000}
        for i, item in enumerate(team_source["Team_static_resources"]["rows"]):
            self.resources[0x1020 + i] = 0x71000000 + 0x10000 * i
            self.resources[int(item["config_tag"], 16)] = 0x72000000 + 0x10000 * i
        for name in ("entry-native-windows001.json", "anomaly-Team-source006.json"):
            for window in json.loads((Path("/run/source") / name).read_text())["windows"]:
                address = int(window["address"], 16) if isinstance(window["address"], str) else window["address"]
                self.blob(address, bytes.fromhex(window["raw_hex"]))
        self.word(0x01896D50, 0x30001000)
        self.word(0x30001000, 0x30002000)
        tables = {}
        for handle, address in self.resources.items():
            signed = handle if handle < 0x80000000 else handle - 0x100000000
            shifted = signed >> 13
            bank = shifted & ((((shifted & 0xFFFFFFFF) >> 18) | 0x3FF))
            if bank not in tables:
                tables[bank] = 0x61000000 + len(tables) * 0x100000
            table, data = 0x30002000 + bank * 64, tables[bank]
            self.word(table + 0x10, data)
            self.word(table + 0x30, 0x20)
            self.word(table + 0x34, 0xFFFFFFFF)
            slot = data + (handle & 0x1FFF) * 0x20
            self.word(slot + 8, (slot - address) & 0xFFFFFFFF)
        self.word(0x01B28860, 0x60001000)
        state = 0x60001008
        self.value(state + 0x1820, 128, 2)
        self.value(state + 0x1822, 96, 2)
        self.word(state + 0x1824, 0)
        self.value(state + 0x17EE, 128, 2)
        self.word(0x01ACBE7C, 0x80B1A06D)
        self.word(0x01ACBE80, 0xB60 if args.scenario != "wrong_config" else 0xE0)
        self.word(0x01ACBE78, 0x811C9DC5)
        self.word(0x70010004, 53)
        self.word(0x70010008, 8)
        self.blob(0x70010B60, bytes.fromhex(config["selected_configuration"]["row_hex"]))
        definition = config["definition"]
        self.blob(0x70020000, bytes.fromhex(definition["header_hex"]))
        self.blob(0x70020000 + definition["team_descriptor_offset"], bytes.fromhex(definition["team_descriptor_hex"]))
        relative = struct.unpack_from(">I", bytes.fromhex(definition["header_hex"]), 0x2C)[0]
        self.blob(0x70020000 + relative + 0x3C, bytes.fromhex(definition["player_descriptor_hex"]))
        self.word(0x60060104, 0x1010)
        self.word(0x60065104, 0x1011)
        self.word(0x60068104, 0x1012)
        self.word(0x60060110, 1)
        self.value(0x60060120, 0x2000000021F35EC8, 8)
        self.word(0x60064580, 0x80AA3D91)
        model = json.loads(args.state.read_text()) if args.state else {"phase": 3, "teams": []}
        self.value(0x60065108, model["phase"], 1)
        self.word(0x60060110 + 0x4210, len(model["teams"]))
        for i, row in enumerate(model["teams"]):
            address = 0x60060110 + 0x4214 + 0x38 * i
            self.value(address, row["Team"] & 255, 1)
            self.word(address + 4, len(row["Statistics"]))
            for j, value in enumerate(row["Statistics"]):
                self.blob(address + 8 + 4 * j, struct.pack(">f", value))
        self.word(0x60068004, 0x27C)
        self.word(0x60068008, 0x8080295E)
        self.word(0x60068014, 0x80802236)
        self.word(0x6006801C, 0x20FA2007)
        self.word(0x6006813C, 0x20FA2007)
        self.word(0x60068140, 0x180)
        self.word(0x60068108, 0x80802236)  # Poison legacy metadata location.
        self.value(0x60068144 + 0x3C, 0x2000000021F35EC8, 8)
        self.value(0x60068144 + 0x45, 17 if args.scenario == "wrong_team" else 16, 1)
        self.word(0x01A1D714, 0x30010000)
        self.word(0x01A1D728, 0x60070000)
        self.word(0x01A1D72C, 0x1B0)
        self.word(0x30010008, 0x80500001)
        self.value(0x60070018, 0x2000000021F35EC8, 8)
        self.word(0x60070050, 0x1001)
        self.word(0x60070054, 0x80500001)
        self.word(0x7003013C, 0xFFFFFFFF if args.scenario == "missing_metadata" else 0x1002)
        self.word(0x70030140, 0x20)
        self.value(0x70040020 + 9, 17 if args.scenario == "wrong_metadata_team" else 16, 1)
        self.word(0x01897C44, 0x01AB9D7C)
        self.word(0x01AB9D7C, 0x013E7CF0)
        self.word(0x013E7CF0 + 0x164, 0x01854060)
        self.word(0x01854060, 0x002FC9A4)
        self.value(0x60050000 + 0x16D44, 0, 2)
        self.value(0x60050000 + 0x16D46, 6, 2)
        for i, item in enumerate(team_source["Team_static_resources"]["rows"]):
            handle, config_handle = 0x1020 + i, int(item["config_tag"], 16)
            candidate, config_address = self.resources[handle], self.resources[config_handle]
            self.value(0x60050000 + 0x15510 + i * 2, i, 2)
            self.word(0x60050000 + 0x510 + i * 28, handle)
            self.word(candidate, config_handle)
            self.word(config_address - 4, 0x808008EF)
            self.blob(config_address, bytes.fromhex(item["definition_header_hex"]))
            self.value(candidate + 0x108, i + 16, 1)
        self.blob(0x70020000 + definition["entry_offset"], bytes.fromhex(definition["entry_hex"]))
        self.word(0x01ACBDF4, 0x73000000)
        entries = model.get("entries", [])
        self.word(0x60060110 + 0x4438, len(entries))
        for i, entry in enumerate(entries):
            self.word(0x60060110 + 0x443C + i*16, entry["Unknown00"] & 0xFFFFFFFF)
            self.value(0x60060110 + 0x4440 + i*16, entry["Unknown08"], 8)
            self.value(0x60060110 + 0x4448 + i*16, entry["Team"] & 255, 1)
        hud = model.get("hud", [])
        self.word(0x73000AE4, len(hud))
        for i, row in enumerate(hud):
            for j, key in enumerate(("content_key", "argument_key", "message_key", "perspective")):
                self.word(0x73000AE4 + 4 + i*16 + j*4, row[key])
        self.word(0x01899968, 0x60090000)
        self.word(0x60090000, 0x80B10001)

    def blob(self, address, data):
        for i, value in enumerate(data):
            self.bytes[address + i] = value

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

    def read(self, *arguments):
        return self.memory.read(*arguments)

    def read_many(self, requests):
        return [self.read(*request) for request in requests]

    def status(self):
        return {"status": "running"}

    def query_string(self, name):
        return {"uuid": "PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a", "id": "NPUB31202", "game-version": "01.24"}[name]

    def write(self, *unused):
        raise AssertionError("Reader called a write API")


def proc_text(path, *arguments, **options):
    if str(path) == "/proc/4242/stat":
        return "4242 (rpcs3) " + " ".join(["S"] + ["0"] * 18 + ["424242"])
    return original_text(path, *arguments, **options)


def proc_bytes(path):
    return b"/run/rpcs3\0" if str(path) == "/proc/4242/cmdline" else original_bytes(path)


sys.path.insert(0, "/run/tools")
control = importlib.import_module("rpcs3ctl")
sensors = importlib.import_module("rpcs3_sensor_catalog")
control.PineClient = FakePine
sensors.catalog = lambda client: {
    "activity_registry": 147, "registry_address": 0x60050000,
    "sensors": [{"key": "c2dacaf7", "variant": family, "index": index,
                 "auth_schema": schema, "initial_pending": False,
                 "resource_address": address, "sensor_address": sensor_address, **({"resource_handle": 0x20FA2007} if family == 12 else {})}
                for family, index, schema, address, sensor_address in [
                    (15, 1, "808008d0", 0x60060000, 0x70050000),
                    (16, 3, "808008a3", 0x60065000, 0x70060000),
                    (12, 7, "808022a5", 0x60068000, 0x70070000)]]}
Path.read_text, Path.read_bytes = proc_text, proc_bytes
sys.argv = ["/run/local-tools/P17-read-entry-team001.py", "--pid", "4242", "--start-ticks", "424242",
            "--character", "2000000021f35ec8", "--phase", str(args.phase), "--admission", str(args.admission),
            "--output", args.output]
runpy.run_path(sys.argv[0], run_name="__main__")
