#!/usr/bin/env python3
"""Inspect retained Walker F37 traffic; never control a client or infer a drop."""

import argparse
import hashlib
import json
from pathlib import Path
import subprocess
import sys


REPO = Path(__file__).resolve().parents[4]
HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(REPO / "tools"))

from analyze_story_sensors import first_sense_record, sensor_records
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient
from verify_bubble_roundtrip import Bits


TRACE = "/home/nickgregory/d1-generated-acceptance-20260926/native-lair-ac-20261003/trial.jsonl"
TRACE_SHA = "7c7fbdb1cfc75bd13b4e55eecbbfe073a3658019d136c9bf1803c7c6512dc613"
ELF_SHA = "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
TARGET = ("634863c2", 37, 21)


def digest(data):
    return hashlib.sha256(data).hexdigest()


def pin(path):
    data = path.read_bytes()
    return {"path": str(path.relative_to(REPO)), "bytes": len(data), "sha256": digest(data)}


def reference(fields):
    values = fields[1]["value"]
    return {
        "registry": f"{values[0]['value']:08x}",
        "family": values[1]["value"] - 1,
        "index": values[2]["value"] - 32768,
    }


def first_f37(body, native):
    first = first_sense_record(body)
    if not first or (first["key"], first["variant"], first["index"]) != TARGET:
        return None
    bits = Bits(body)
    bits.u(first["payload_start_bit"])
    if bits.u(1) != 1:
        raise ValueError("F37 sensed body absent")
    fields = native.read(bits, 0x8080228D)
    sequence = bits.u(32)
    record_end = bits.pos
    more = bool(bits.u(1))
    return {
        "prefix": first["prefix"],
        "native_fields": fields,
        "scalar": fields[0]["value"],
        "passenger": reference(fields),
        "sequence": sequence,
        "first_record_end_bit": record_end,
        "more_records": more,
        "scope": "Complete first F37 record only; following coalesced records are not decoded.",
    }


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--no-write", action="store_true")
    args = parser.parse_args()
    elf = REPO / ".d1/ps3-capture/EBOOT.1.24.ca.elf"
    if digest(elf.read_bytes()) != ELF_SHA:
        raise ValueError("canonical ELF mismatch")
    native = NativeSchemaReader(ElfImageClient(elf, 0x10000))
    raw = subprocess.check_output(["ssh", "a3950x", "cat", TRACE], timeout=60)
    if digest(raw) != TRACE_SHA:
        raise ValueError("original closed AC trace mismatch")
    authority, first_sensed = [], []
    counts = {"S05_batches": 0, "C06_batches": 0}
    for line in raw.splitlines():
        row = json.loads(line)
        if row.get("kind") != "bap_frame" or row.get("id") not in (8, 9):
            continue
        payload = bytes.fromhex(row["payload_hex"])
        if len(payload) < 17:
            continue
        kind = int.from_bytes(payload[9:13], "big")
        if (row["id"], kind) not in ((9, 5), (8, 6)):
            continue
        expected = 17 + int.from_bytes(payload[13:17], "big") + (4 if row["id"] == 8 else 0)
        if len(payload) != expected:
            raise ValueError("selected envelope length mismatch")
        context = {"frame": row["frame_order"], "time": row["frame_ts"],
                   "connection": row["conn_index"], "whole_payload_sha256": digest(payload)}
        if row["id"] == 8:
            counts["C06_batches"] += 1
            found = first_f37(payload[21:], native)
            if found is not None:
                first_sensed.append({**context, **found, "whole_payload_hex": payload.hex()})
            continue
        counts["S05_batches"] += 1
        stream = sensor_records(payload[17:], include_payload=True)
        for record in stream["records"]:
            if (record["key"], record["variant"], record["index"]) != TARGET:
                continue
            bits = Bits(bytes.fromhex(record["payload_hex"]))
            reset, present = bool(bits.u(1)), bool(bits.u(1))
            fields = native.read(bits, 0x80802213) if present else None
            sense = None
            if bits.u(1):
                sense = {"wrapper_flag": bool(bits.u(1)), "reset": bool(bits.u(1))}
                if bits.u(1):
                    sense["fields"] = native.read(bits, 0x8080228D)
                sense["sequence"] = bits.u(32)
            if bits.pos != record["bits"]:
                raise ValueError("F37 record extent mismatch")
            authority.append({**context, "epoch": stream["epoch"], "sequence": stream["sequence"],
                              "record": record, "reset": reset, "native_fields": fields,
                              "scalar": fields[0]["value"] if fields else None,
                              "passenger": reference(fields) if fields else None,
                              "initial_sense": sense, "consumed_bits": bits.pos})
    fixture = REPO / "progress_logs/2026-09-19-strike-sense-fixtures.json"
    hardware = []
    for case in json.loads(fixture.read_text())["cases"]:
        found = first_f37(bytes.fromhex(case["body_hex"]), native)
        if found is not None:
            hardware.append({"frame": case["frame"], "time": case["frame_ts"], **found})
    selected_paths = [fixture, Path(__file__),
                      REPO / "tools/analyze_story_sensors.py", REPO / "tools/offline_schema_record.py",
                      REPO / "tools/verify_bubble_roundtrip.py", REPO / "tools/resolve_bap7b_descriptors.py"]
    result = {
        "id": "lair-passenger-retained110-wire001",
        "source": {"host": "a3950x", "path": TRACE, "bytes": len(raw), "sha256": digest(raw)},
        "canonical_elf_sha256": ELF_SHA,
        "target": {"registry": TARGET[0], "family": TARGET[1], "index": TARGET[2]},
        "counts": counts,
        "whole_F37_S05_records": authority,
        "C06_first_record_matches_only": first_sensed,
        "retained_hardware_fixture_first_record_matches_only": hardware,
        "pins": [pin(path) for path in selected_paths],
        "limits": [
            "All AC S05 framing was consumed. Only first identifiers of AC C06 batches were examined; later F37 records may exist.",
            "Hardware fixture source is the original July27 PS3 capture, distinct from AC emulator lifetime; no cross-lifetime join.",
            "No runtime invocation, live component/cache/F2+a18 or engine attachment sample was captured by this review.",
            "No screenshot/video time or visible drop is inferred from wire traffic, state names or later Walker combat.",
        ],
    }
    data = (json.dumps(result, indent=2) + "\n").encode()
    if not args.no_write:
        (HERE / "wire001.json").write_bytes(data)
    print(json.dumps({"sha256": digest(data), "counts": counts, "authority_records": len(authority),
                      "C06_first_matches": len(first_sensed), "hardware_first_matches": len(hardware)}))


if __name__ == "__main__":
    main()
