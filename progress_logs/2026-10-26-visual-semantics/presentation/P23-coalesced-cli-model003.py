#!/usr/bin/env python3
"""CPU-only fresh-process CLI harness; no real PINE connection or controls."""
import importlib.util
import os
from pathlib import Path
import runpy
import struct
import sys
import types

assert os.environ.get("P23_OFFLINE_CLI_MOCK") == "1"
root = Path(__file__).parent
spec = importlib.util.spec_from_file_location("p23_fake", root / "P23-fake-memory001.py")
fake = importlib.util.module_from_spec(spec)
spec.loader.exec_module(fake)
client, address, owner, handle, deps, binding = fake.fixture()
model = sys.argv.pop(1)
assert model in ("A", "B", "wrong-owner", "retired", "new-pointer")
if model == "B":
    client.set(address + 0x30, 300)
    client.set(address + 0x34, 0)
    client.set(address + 0xE8, struct.unpack(">I", struct.pack(">f", 1))[0])
elif model == "wrong-owner":
    client.set(address + 0x1C, owner + 1)
elif model == "retired":
    original = deps["read_target"]
    deps["read_target"] = lambda *args: {**original(*args), "sensed_has_live_entity": False}
elif model == "new-pointer":
    client.set(0x01B29450, 0x30020010)

# Model a real large catalog vector to exercise multiple bounded IPC packets.
original_catalog = deps["catalog"]
def large_catalog(connection):
    connection.read_many([("read32", address)] * 15000)
    return original_catalog(connection)
deps["catalog"] = large_catalog


def install(name, **members):
    module = types.ModuleType(name)
    for key, value in members.items():
        setattr(module, key, value)
    sys.modules[name] = module


install("rpcs3ctl", PineClient=lambda port: client)
install("rpcs3_assist_probe", process_identity=deps["identity"], player_snapshot=deps["player_snapshot"],
        resolve_component=deps["resolve"])
install("rpcs3_transition_state", verify_peer=deps["verify_peer"])
install("rpcs3_sensor_catalog", catalog=deps["catalog"])
install("rpcs3_interaction_target", read_target=deps["read_target"])
install("rpcs3_vitality_assist", discover_owned_component=lambda *args: (12, address))
install("rpcs3_vitals", snapshot=deps["cache_snapshot"])
sys.argv[0] = str(root / "P23-coalesced-timer003.py")
runpy.run_path(sys.argv[0], run_name="__main__")
