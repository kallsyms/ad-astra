#!/usr/bin/env python3
"""Decode complete native F15 records from closed originals; never infer render."""

import argparse
import copy
import hashlib
import json
import struct
from pathlib import Path
import sys

sys.path.insert(0, "/tmp/d1-visual-semantics-20261026/presentation-rewards-v3-source/tools")
from analyze_story_sensors import frames, sensor_records
from decode_bap_schema_bits import ElfImageClient
from offline_schema_record import NativeSchemaReader
from verify_bubble_roundtrip import Bits


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--trace", required=True, type=Path)
    parser.add_argument("--connection", required=True, type=int)
    parser.add_argument("--output", required=True, type=Path)
    args = parser.parse_args()
    assert not args.output.exists()
    elf = Path("/mnt/srv/tmp/d1-visual-semantics-20261026/infrastructure/re-source/EBOOT.1.24.ca.elf")
    elf_sha = hashlib.sha256(elf.read_bytes()).hexdigest()
    assert elf_sha == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    native = NativeSchemaReader(ElfImageClient(elf, 0x10000))
    records = []
    for connection, frame in frames(args.trace):
        packet = bytes.fromhex(frame["payload_hex"])
        if connection != args.connection or frame["id"] != 9 or len(packet) < 17 or int.from_bytes(packet[9:13], "big") != 5:
            continue
        stream = sensor_records(packet[17:], include_payload=True)
        for record in stream["records"]:
            if (record["key"], record["variant"], record["index"]) != ("4786c0e0", 15, 0):
                continue
            payload = bytes.fromhex(record["payload_hex"])
            bits = Bits(payload)
            reset, present = bits.u(1), bits.u(1)
            if not present:
                assert bits.pos == record["bits"]
                continue
            fields = native.read(bits, 0x808008D0)
            assert bits.pos == record["bits"], "Incomplete native authority decode"
            players = []
            controlled = copy.deepcopy(fields)
            if fields[0]["present"]:
                for index, wrapper in enumerate(fields[0]["value"][1]["value"]):
                    player = wrapper[0]["value"]
                    reward = player[3]
                    count = reward["value"][0]["value"] if reward["present"] else None
                    players.append({"character_key_hex": f"{player[0]['value']:016x}" if player[0]["present"] else None,
                                    "rewards_present": reward["present"], "reward_count": count,
                                    "rewards_native_tree": reward["value"],
                                    "statistics": [struct.unpack(">f", item[0]["value"].to_bytes(4, "big"))[0] if item[0]["present"] else None
                                                   for item in player[2]["value"][1]["value"]] if player[2]["present"] else None})
                    if player[2]["present"] and len(player[2]["value"][1]["value"]) > 10:
                        controlled[0]["value"][1]["value"][index][0]["value"][2]["value"][1]["value"][10][0]["value"] = "TARGET_PLAYER_STATISTIC_10"
            clock = None
            if fields[5]["present"]:
                tick = fields[5]["value"][0]["value"] ^ 0x80000000
                if tick >= 0x80000000:
                    tick -= 0x100000000
                world = fields[5]["value"][1]
                clock = {"ticks": tick, "world_id_decimal": str(world["value"]) if world["present"] else None,
                         "world_id_hex": f"{world['value']:016x}" if world["present"] else None}
                controlled[5]["value"][0]["value"] = "ORDINARY_CLOCK_TICKS"
            canonical = json.dumps(controlled, sort_keys=True, separators=(",", ":")).encode()
            records.append({"frame": frame["frame_order"], "time_unix": frame["frame_ts"], "context": frame["context"],
                            "epoch": stream["epoch"], "reset": reset, "bits": record["bits"], "consumed_bits": bits.pos,
                            "packet_sha256": hashlib.sha256(packet).hexdigest(),
                            "payload_left_aligned_sha256": hashlib.sha256(payload).hexdigest(),
                            "payload_hex": record["payload_hex"], "players_present": fields[0]["present"],
                            "players": players, "clock": clock, "controlled_native_tree_sha256": hashlib.sha256(canonical).hexdigest(),
                            "native_tree": fields})
    result = {"trace": str(args.trace), "trace_sha256": hashlib.sha256(args.trace.read_bytes()).hexdigest(),
              "connection": args.connection, "native_elf_sha256": elf_sha, "schema": "808008d0", "schema_start_bit": 2,
              "hash_convention": "SHA256 of left-aligned payload_hex bytes; schema begins after reset+authority bits.",
              "control_mask": "Only player statistic10 value and ordinary ClockReference.Ticks removed; all other native fields, Rewards and presence retained.",
              "records": records, "limit": "Original wire decode only; render and earned award claims require separate evidence."}
    with args.output.open("x") as stream:
        stream.write(json.dumps(result, indent=2) + "\n")
    print(json.dumps({"records": len(records), "reward_records": [{"frame": row["frame"], "counts": [p["reward_count"] for p in row["players"]]}
                                                                 for row in records if row["players_present"]], "output": str(args.output)}))


if __name__ == "__main__":
    main()
