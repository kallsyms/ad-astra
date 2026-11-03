"""Reproduce the exact cold Tower record isolation and transition chronology."""

import argparse
import copy
import hashlib
import json
from pathlib import Path
import sys

REPO = Path(__file__).resolve().parents[4]
sys.path.insert(0, str(REPO / "tools"))

from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient
from verify_bubble_roundtrip import Bits, authority


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def field(fields, offset):
    result = next(item for item in fields if item["offset"] == offset)
    assert result["present"]
    return result


def envelopes(path):
    raw = path.read_bytes()
    assert raw.endswith(b"\n"), "closed trace must contain complete lines"
    for line in raw.splitlines():
        row = json.loads(line)
        if row.get("kind") != "bap_frame" or row.get("id") not in (8, 9):
            continue
        payload = bytes.fromhex(row["payload_hex"])
        if len(payload) < 17 or (row["id"] == 9 and payload[0] != 1):
            continue
        start = 21 if row["id"] == 8 else 17
        count = int.from_bytes(payload[13:17], "big")
        assert len(payload) == start + count
        yield row, int.from_bytes(payload[9:13], "big"), payload[start:]


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--run-root", type=Path,
                        default=REPO / ".d1/runlogs/cold-tower-state010")
    parser.add_argument("--output", type=Path,
                        default=Path(__file__).with_name("actual-native-proof017.json"))
    args = parser.parse_args()
    elf = REPO / ".d1/ps3-capture/EBOOT.1.24.ca.elf"
    assert digest(elf) == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    native = NativeSchemaReader(ElfImageClient(elf, 0x10000))
    traces = {"A": "closed-trace015.jsonl", "B": "closed-trace016.jsonl",
              "A2": "closed-trace017.jsonl"}
    relocations = {"A": "hangar-route/0-boundary-relocation.json",
                   "B": "doorway016/enter-hangar-write.json",
                   "A2": "hangar-route017/0-boundary-relocation.json"}
    controls = []
    results = []
    for phase, filename in traces.items():
        root = args.run_root / phase
        path = root / filename
        records = list(envelopes(path))
        initial = [(row, body) for row, kind, body in records
                   if row["direction"] == "server_to_client" and kind == 1]
        assert initial
        row, body = initial[0]
        bits = Bits(body)
        decoded = native.read(bits, 0x80800B8F)
        assert bits.pos == len(body) * 8 == 1888
        states = [field(item, "1")["value"] - 128
                  for item in field(decoded, "14")["value"]]
        expected = [0] * 5 + [-1] * 59
        expected[2] = -1 if phase == "B" else 0
        assert states == expected
        refreshes = []
        for refresh, refresh_body in initial:
            refresh_bits = Bits(refresh_body)
            refresh_native = native.read(refresh_bits, 0x80800B8F)
            assert refresh_bits.pos == len(refresh_body) * 8 == 1888
            refresh_states = [field(item, "1")["value"] - 128
                              for item in field(refresh_native, "14")["value"]]
            assert refresh_states == expected
            refreshes.append({"frame": refresh["frame_order"],
                              "time": refresh["frame_ts"],
                              "body_sha256": hashlib.sha256(refresh_body).hexdigest(),
                              "all_selector_values_held": True})
        assert field(decoded, "10")["value"] - 0x80000000 == 5
        assert field(decoded, "54")["value"] - 1 == 24
        assert field(decoded, "5c")["value"] == 0xDF967705
        tail = field(decoded, "60")["value"]
        assert field(tail, "5c8")["value"] - 0x8000 == 1
        normalized = copy.deepcopy(decoded)
        field(field(normalized, "60")["value"], "4c0")["value"] = 0
        field(field(normalized, "14")["value"][2], "1")["value"] = 128
        controls.append(normalized)
        journal = root / relocations[phase]
        relocation = json.loads(journal.read_text())
        assert relocation["status"] == "applied" and relocation["write_call_returned"]
        assert relocation["requested"] == [56.113548, 14.905386, 2.508094]
        assert relocation["requested_angles"] == [1.4877402782440186, 0]
        assert relocation["before"]["camera"]["camera_mode"] == 0
        assert relocation["after"]["camera"]["camera_mode"] == 0
        events = []
        for event, kind, record in records:
            if event["conn_index"] != row["conn_index"]:
                continue
            if event["direction"] != "client_to_server" or kind not in (17, 21):
                continue
            entry = {"frame": event["frame_order"], "time": event["frame_ts"],
                     "relative_to_doorway_write": event["frame_ts"] - relocation["time"],
                     "kind": kind, "body_hex": record.hex()}
            if kind == 17:
                assert len(record) == 8
                entry["loaded_map"] = int.from_bytes(record[4:], "big") - 0x80000000
            else:
                prefix = authority(record, allow_unparsed_tail=True)
                if not any(key in prefix for key in ("current", "requested", "state")):
                    continue
                entry["authority_prefix"] = prefix
            events.append(entry)
        maps = [event["loaded_map"] for event in events if event["kind"] == 17]
        currents = [event["authority_prefix"]["current"]["ordinal"] for event in events
                    if event["kind"] == 21 and "current" in event["authority_prefix"]]
        assert 24 in currents and 3 in maps
        if phase == "B":
            assert 0 in currents and 0 in maps
            assert 16 not in currents and 2 not in maps
        else:
            assert 16 in currents and 2 in maps
        results.append({"phase": phase, "trace": str(path), "trace_bytes": path.stat().st_size,
                        "trace_sha256": digest(path), "S01_frame": row["frame_order"],
                        "S01_body_hex": body.hex(), "S01_sha256": hashlib.sha256(body).hexdigest(),
                        "complete_native_bits": bits.pos, "BubbleStates": states,
                        "WorldServerTime": field(tail, "4c0")["value"],
                        "all_complete_S01_refreshes": refreshes,
                        "doorway_journal_sha256": digest(journal),
                        "doorway_write_time": relocation["time"], "events": events})
    assert controls[0] == controls[1] == controls[2]
    result = {"id": "actual-cold-Tower-A-B-A2-native017", "status": "PASS",
              "case_id": "environment::ENV.FIELD.GlobalActivityState.BubbleStates",
              "source_id": "sym_fd6b05735b34e5bc42eae2a7",
              "canonical_ELF_sha256": digest(elf), "records": results,
              "all_native_companions_equal_after_only_clock_and_expected_State2_projection": True,
              "limits": "Three generated private-server S01s decoded with pristine native descriptors, not retail captures. C15 tails remain unparsed. Identical doorway relocation/forward input is disclosed. B has no deep Hangar relocation or rescue; its map0/Current0 and nonplayable-camera outcome is distinct from graceful disabled-barrier semantics. No general -1 domain, algorithm, native combat or production-bug claim."}
    with args.output.open("x") as stream:
        json.dump(result, stream, indent=2)
        stream.write("\n")
    print(json.dumps({"status": "PASS", "output": str(args.output), "whole_records": 3}))


if __name__ == "__main__":
    main()
