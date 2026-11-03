#!/usr/bin/env python3
"""Decode five exact closed Warsat publications across defense and retirement."""

import hashlib
import json
from pathlib import Path
import sys


sys.path.insert(0, "/tmp/d1-visual-semantics-20261026/presentation-mask-source/tools")
from analyze_story_sensors import frames, sensor_records
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient
from verify_bubble_roundtrip import Bits


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def field(fields, offset):
    return next(row["value"] for row in fields if row["offset"] == offset)


def main():
    trace = Path("/mnt/srv/tmp/d1-visual-semantics-20261026/actors/trial-001/server/traces-ownerteam-ordinary003/decrypted_bap.jsonl")
    elf = Path("/mnt/srv/tmp/d1-visual-semantics-20261026/infrastructure/re-source/EBOOT.1.24.ca.elf")
    assert sha(trace.read_bytes()) == "41b6997477480fd829f6b3fcaa6bcfb62a5d32c885313fb4fa25acca88f1c238"
    assert sha(elf.read_bytes()) == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    native = NativeSchemaReader(ElfImageClient(elf, 0x10000))
    records = []
    for connection, row in frames(trace):
        if row["frame_order"] not in (3126, 3129, 3707, 3718, 3740):
            continue
        packet = bytes.fromhex(row["payload_hex"])
        assert row["id"] == 9 and row["direction"] == "server_to_client"
        assert int.from_bytes(packet[9:13], "big") == 5
        parsed = sensor_records(packet[17:], include_payload=True)
        for record in parsed["records"]:
            if record["key"] != "25211add" or (record["variant"], record["index"]) not in ((4, 41), (32, 0)):
                continue
            raw = bytes.fromhex(record["payload_hex"])
            bits = Bits(raw)
            reset, present = bits.u(1), bits.u(1)
            assert present
            schema = 0x808007d9 if record["variant"] == 4 else 0x80802a1b
            fields = native.read(bits, schema)
            authority_end = bits.pos
            if record["variant"] == 4:
                assert bits.u(1) == 0, "unexpected optional sensed suffix"
                values = {"generation": field(fields, "0") - 0x80000000,
                          "enabled": bool(field(fields, "4"))}
            else:
                values = {"phase": field(fields, "0") - 1,
                          "show_timer": bool(field(fields, "2c")),
                          "completed": field(fields, "30") - 0x80000000,
                          "required": field(fields, "34") - 0x80000000,
                          "player_mask": field(fields, "2c0") - 0x80000000}
            assert bits.pos == record["bits"]
            records.append({"connection": connection, "frame": row["frame_order"],
                "time": row["frame_ts"], "epoch": parsed["epoch"], "sequence": parsed["sequence"],
                "whole_packet_sha256": sha(packet), "whole_body_sha256": sha(packet[17:]),
                "record": record, "schema": f"{schema:08x}", "reset": reset,
                "authority_end_bit": authority_end, "consumed_bits": bits.pos, "values": values})
    assert len(records) == 9
    objects = [row["values"] for row in records if row["record"]["variant"] == 4]
    objectives = [row["values"] for row in records if row["record"]["variant"] == 32]
    assert objects == [{"generation": 5, "enabled": True}, {"generation": 5, "enabled": True},
                       {"generation": 6, "enabled": False},
                       {"generation": 6, "enabled": False}]
    assert [row["phase"] for row in objectives] == [3, 3, 3, 0, 0]
    assert [row["show_timer"] for row in objectives] == [True, True, True, False, False]
    assert [row["player_mask"] for row in objectives] == [1, 1, 1, 0, 0]
    output = Path("/mnt/srv/tmp/d1-visual-semantics-20261026/presentation/warsat-phase1582")
    output.mkdir(exist_ok=False)
    result = {"id": "P41-lifecycle-wire1582", "status": "pass",
              "trace": {"path": "epyc2:" + str(trace), "bytes": trace.stat().st_size,
                        "sha256": sha(trace.read_bytes())}, "canonical_ELF_sha256": sha(elf.read_bytes()),
              "source_deadline": 1793281128.710, "records": records,
              "limits": ["Only two exact controller records per whole S05 are decoded; all outer framing parsed.",
                         "Complete F32 authority and F4 authority plus absent sensed suffix consumed to exact record lengths.",
                         "Deadline failure is distinct from later observer collection timeout; no OwnerTeam success/transfer.",
                         "No causal phase-string contrast, explicit failure caption, audio or earned reward inferred."]}
    destination = output / "lifecycle-wire1582.json"
    destination.write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps({"path": str(destination), "bytes": destination.stat().st_size,
                      "sha256": sha(destination.read_bytes())}))


if __name__ == "__main__":
    main()
