"""Read the exact received Primary pattern and ordinary owned ammo, without writes."""

import argparse
import json
from pathlib import Path
import struct
import time

from read_owned_stat_source_base import sample as source_sample
from rpcs3_ammo_pickups import checked_pointer
from rpcs3_assist_probe import player_snapshot
from rpcs3_transition_state import UUID, verify_peer
from rpcs3_vitality_assist import inspect
from rpcs3_weapon_ammo import SELECTOR_DEFINITION, SELECTOR_SCHEMA, read_weapons
from rpcs3ctl import PineClient


# Pristine native descriptors supply these object offsets/stride. The existing
# source reader separately qualifies the World row and owned player pool/base.
WORLD_BUILD = 0x30
BUILD_EQUIPMENT = 0x1E8
PRIMARY_SLOT = 6
EQUIPMENT_STRIDE = 0x30
ASSEMBLED_CONTEXT = 0x840
ASSEMBLED_BUILD = 0x408
PRIMARY_KEY = 0x60000019D4484597
ACCOUNT_KEY = "4000000007bad13f"


def decode_equipment(raw):
    if len(raw) != EQUIPMENT_STRIDE:
        raise RuntimeError("exact native equipment record extent required")
    key = struct.unpack_from(">Q", raw)[0]
    kind, pattern, art = struct.unpack_from(">hhh", raw, 8)
    # Native kind is the signed compact index. The serialized RawBAPKind
    # includes the bias bit; empty -1 is serialized as 0x7fff.
    return {"key": f"{key:016x}", "native_kind": kind,
            "raw_kind_equivalent": kind + 32768, "pattern": pattern,
            "art": art, "raw_hex": raw.hex()}


def sample(client, expected_pattern, expected_pid, expected_owner=None):
    before = source_sample(client)
    if before["account_key"] != ACCOUNT_KEY:
        raise RuntimeError("exact owned account key differs")
    offset = BUILD_EQUIPMENT + PRIMARY_SLOT*EQUIPMENT_STRIDE
    world_address = before["native_world_record"] + WORLD_BUILD + offset
    assembled_address = before["player_record"] + ASSEMBLED_CONTEXT + ASSEMBLED_BUILD + offset

    def equipment(address):
        checked_pointer(address, EQUIPMENT_STRIDE)
        words = client.read_many([("read32", address + i*4) for i in range(EQUIPMENT_STRIDE//4)])
        return decode_equipment(struct.pack(">12I", *words))

    world = equipment(world_address)
    assembled = equipment(assembled_address)
    if world["key"] != f"{PRIMARY_KEY:016x}" or world["raw_kind_equivalent"] != 0x8E17:
        raise RuntimeError("received native Primary identity differs: " + json.dumps(world))
    if world["pattern"] != expected_pattern or world["art"] != 2339:
        raise RuntimeError("received native Primary pattern/art differs: " + json.dumps(world))
    if assembled["key"] != f"{PRIMARY_KEY:016x}":
        raise RuntimeError("assembled Primary instance key differs")
    if not -1 <= assembled["pattern"] < 142:
        raise RuntimeError("assembled pattern exceeds the qualified installed domain")

    # This is the unchanged standard read-only ammo discovery. Passing the
    # selector definition/schema and no offsets reads no vitality pools.
    discovered = inspect(client, SELECTOR_DEFINITION, SELECTOR_SCHEMA, ())
    if discovered["pid"] != expected_pid:
        raise RuntimeError("ammo discovery process differs from the owned PID")
    if expected_owner is not None and discovered["owner"] != expected_owner:
        raise RuntimeError("owned guardian changed since the measurement baseline")
    actor, owner = player_snapshot(client, discovered["owner"])
    handle = client.read("read32", discovered["component"] + 0x14)
    ammo = read_weapons(client, owner, handle)
    if ammo["active_slot"] != 0 or not ammo["weapons"][0].get("equipped"):
        raise RuntimeError("ordinary active Primary is not ready")
    player_snapshot(client, owner)

    if equipment(world_address) != world or equipment(assembled_address) != assembled:
        raise RuntimeError("native equipment changed during observation")
    after = source_sample(client)
    identity = ("native_world_record", "player_record", "player_handle", "generation",
                "account_key", "primary_runtime_key")
    if any(before[key] != after[key] for key in identity):
        raise RuntimeError("native World/player ownership or generation changed")
    if before["world_primary_native_words"] != after["world_primary_native_words"]:
        raise RuntimeError("received raw weapon-stat input changed during observation")
    return {
        "status": "qualified_readonly_observation", "timestamp": time.time(),
        "owner": owner, "actor": actor, "source": before,
        "world_equipment_address": world_address,
        "assembled_equipment_address": assembled_address,
        "world_equipment": world, "assembled_equipment": assembled,
        "assembled_pattern_matches_received": assembled["pattern"] == world["pattern"],
        "weapon_snapshot": ammo,
        "scope": "Read-only owner/key/received-pattern and ammo observation. Assembled/configuration differences are observations, not independently inferred effects or a reason to bypass identity/type guards.",
    }


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--pid", type=int, required=True)
    parser.add_argument("--port", type=int, default=28012)
    parser.add_argument("--phase", choices=("A", "B", "A2"), required=True)
    parser.add_argument("--owner", type=int)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    if args.pid <= 0 or args.output.exists():
        parser.error("require a positive owned PID and fresh output")
    result = {"status": "refused", "pid": args.pid, "phase": args.phase,
              "started": time.time(), "guest_writes": 0, "controller_inputs": 0}
    try:
        verify_peer(args.port, args.pid)
        client = PineClient(port=args.port)
        if client.query_string("uuid") != UUID or client.status()["status"] != "running":
            raise RuntimeError("exact running supported executable required")
        result.update(sample(client, 8 if args.phase == "B" else 5, args.pid, args.owner))
        verify_peer(args.port, args.pid)
        if client.query_string("uuid") != UUID or client.status()["status"] != "running":
            raise RuntimeError("game lifecycle changed during observation")
    except Exception as error:
        result.update(status="refused", error=str(error), finished=time.time())
        with args.output.open("x") as stream:
            json.dump(result, stream, indent=2)
            stream.write("\n")
        raise
    result["finished"] = time.time()
    with args.output.open("x") as stream:
        json.dump(result, stream, indent=2)
        stream.write("\n")
    primary = result["weapon_snapshot"]["weapons"][0]
    print(json.dumps({"owner": result["owner"], "received_pattern": result["world_equipment"]["pattern"],
                      "assembled_pattern": result["assembled_equipment"]["pattern"],
                      "loaded": primary["loaded"], "reserve": primary["reserve"],
                      "state_definition": primary["definition"]}, indent=2))


if __name__ == "__main__":
    main()
