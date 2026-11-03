"""Bounded read-only pattern/source guard for the exact owned grenade trial."""

import argparse
import json
from pathlib import Path
import time

from read_owned_stat_source import sample as sample_world
from rpcs3_assist_probe import player_snapshot, process_identity
from rpcs3_transition_state import UUID, verify_peer
from rpcs3ctl import PineClient


def signed_pattern(word):
    value = word >> 24
    return value - 256 if value >= 128 else value


def sample(client, guardian=None):
    start = time.monotonic()
    before = sample_world(client)
    actor, owner = player_snapshot(client, guardian)
    player, world = before["player_record"], before["native_world_record"]
    reads = []

    def words(address, count):
        if time.monotonic() - start > 10:
            raise RuntimeError("pattern read exceeded its 10-second bound")
        values = client.read_many([("read32", address + index * 4) for index in range(count)])
        reads.append((address, values))
        return values

    groups = {}
    for name, address, stride, count in (
        ("received_World", world + 0x40, 0x44, 17),
        # The source copy is player +0x840 and the array is assembled +0x418.
        # 0x840 + 0x418 = 0xc58; preserve the initial +0x1258 refusal.
        ("owned_assembled", player + (0x840 + 0x418), 0x44, 17),
        ("owned_materialized", player + 0x21D8, 0x8C, 35),
    ):
        records = [words(address + slot * stride, count) for slot in range(5)]
        pattern_word = 1 if name == "owned_materialized" else 0
        patterns = [signed_pattern(record[pattern_word]) for record in records]
        if patterns[1:] != [-1, 7, 9, 13] or patterns[0] not in (32, 23):
            raise RuntimeError("exact prepared grenade and four sibling patterns differ: " + name + " " + str(patterns))
        groups[name] = {"first_record": address, "stride": stride,
                        "patterns": patterns, "native_words": records}
    for address, expected in reads:
        actual = client.read_many([("read32", address + index * 4) for index in range(len(expected))])
        if actual != expected:
            raise RuntimeError("pattern/asset record changed during read; no application conclusion")
    player_snapshot(client, owner)
    after = sample_world(client)
    if {key: value for key, value in before.items() if key != "timestamp"} != {
            key: value for key, value in after.items() if key != "timestamp"}:
        raise RuntimeError("owned World/player generation or held weapon source changed")
    return {"timestamp": time.time(), "guardian": owner, "actor": actor,
            "world_source": before, "patterns": groups,
            "read_bytes_in_pattern_records": sum(len(values) * 4 for _, values in reads),
            "all_pattern_and_identity_readbacks_held": True, "writes": 0,
            "scope": "Source/application guard only. No grenade readiness, cooldown or gameplay effect is inferred."}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--pid", required=True, type=int)
    parser.add_argument("--guardian", type=lambda value: int(value, 0))
    parser.add_argument("--output", required=True, type=Path)
    args = parser.parse_args()
    if args.pid <= 0 or args.output.exists():
        parser.error("positive owned PID and fresh output required")
    result = {"status": "started", "writes": 0, "pid": args.pid}
    try:
        identity = process_identity()
        if identity[0] != args.pid:
            raise RuntimeError("tracked PID differs")
        verify_peer(28012, args.pid)
        client = PineClient(28012)
        if client.query_string("uuid") != UUID or client.status()["status"] != "running":
            raise RuntimeError("qualified current executable is not running")
        result.update(sample(client, args.guardian))
        if process_identity() != identity or client.query_string("uuid") != UUID or client.status()["status"] != "running":
            raise RuntimeError("emulator lifetime changed")
        verify_peer(28012, args.pid)
        result["status"] = "qualified_read_only"
    except BaseException as error:
        result.update(status="refused", error=str(error))
        with args.output.open("x") as file:
            json.dump(result, file, indent=2)
            file.write("\n")
        raise
    with args.output.open("x") as file:
        json.dump(result, file, indent=2)
        file.write("\n")
    print(json.dumps({"status": result["status"], "guardian": result["guardian"],
                      "patterns": {name: group["patterns"] for name, group in result["patterns"].items()},
                      "writes": 0}, indent=2))


if __name__ == "__main__":
    main()
