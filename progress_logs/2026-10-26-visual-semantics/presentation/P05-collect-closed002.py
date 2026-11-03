#!/usr/bin/env python3
"""One-off read-only audit of the closed Primary Weapon Kills trial."""

import hashlib
import json
from pathlib import Path
import sqlite3
import sys

sys.path.insert(0, "/tmp/d1-visual-semantics-20261026/presentation-rewards-v3-source/tools")
from analyze_story_sensors import frames, sensor_records
from decode_bap_schema_bits import ElfImageClient
from offline_schema_record import NativeSchemaReader
from verify_bubble_roundtrip import Bits


CLOSED = Path("/mnt/srv/tmp/d1-visual-semantics-20261026/presentation/trial-001/server/closed-primary-002")
ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/presentation")
ELF = Path("/mnt/srv/tmp/d1-visual-semantics-20261026/infrastructure/re-source/EBOOT.1.24.ca.elf")


def artifact(path):
    return {"path": str(path), "bytes": path.stat().st_size,
            "sha256": hashlib.sha256(path.read_bytes()).hexdigest()}


def signed32(value):
    value ^= 0x80000000
    return value if value < 0x80000000 else value - 0x100000000


def main():
    assert artifact(ELF)["sha256"] == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    reader = NativeSchemaReader(ElfImageClient(ELF, 0x10000))
    trace = CLOSED / "decrypted_bap.jsonl"
    lifetimes = []
    for connection, frame in frames(trace):
        packet = bytes.fromhex(frame["payload_hex"])
        if connection != 1 or frame["id"] != 9 or len(packet) < 17 or int.from_bytes(packet[9:13], "big") != 5:
            continue
        for record in sensor_records(packet[17:], include_payload=True)["records"]:
            if (record["key"], record["variant"], record["index"]) != ("4786c0e0", 16, 3):
                continue
            bits = Bits(bytes.fromhex(record["payload_hex"]))
            reset, present = bits.u(1), bits.u(1)
            if not present:
                continue
            fields = reader.read(bits, 0x808008A3)
            assert bits.pos == record["bits"]
            lifetimes.append({"frame": frame["frame_order"], "time_unix": frame["frame_ts"],
                              "context": frame["context"], "bits": record["bits"], "reset": reset,
                              "phase": fields[0]["value"] - 1,
                              "phase_index": signed32(fields[3]["value"]),
                              "seed_4c4": signed32(fields[7]["value"]),
                              "payload_hex": record["payload_hex"], "native_tree": fields})
    out = CLOSED / "native-f16-decode.json"
    assert not out.exists()
    out.write_text(json.dumps({"trace": artifact(trace), "schema_start_bit": 2,
                               "records": lifetimes}, indent=2) + "\n")
    receipts = [json.loads(line) for line in (CLOSED / "probe/receipts.jsonl").read_text().splitlines()]
    scoreboard = json.loads((CLOSED / "native-f15-decode.json").read_text())["records"]
    joins = []
    for receipt in receipts:
        if receipt["status"] != "written":
            continue
        result = receipt["result"]
        candidates = lifetimes if "-playing" in receipt["case_id"] or "-results" in receipt["case_id"] else scoreboard
        matches = [row for row in candidates
                   if row["payload_hex"] == result["committed_record_hex"]
                   and row["bits"] == result["committed_record_bits"]
                   and row["context"] == result["response_context_after"]]
        if matches:
            assert len(matches) == 1
            joins.append({"case_id": receipt["case_id"], "frame": matches[0]["frame"],
                          "time_unix": matches[0]["time_unix"], "context": matches[0]["context"],
                          "bits": matches[0]["bits"], "original_payload_exact": True,
                          "request_sha256": receipt["request_sha256"],
                          "finished_unix_milli": receipt["finished_unix_milli"]})
    required = ["P03-STATS-012-slot10-P05-PRIMARY-002-" + phase for phase in ("B", "A2")]
    assert all(any(row["case_id"] == case for row in joins) for case in required)
    tables = ["items", "item_talent_state", "selected_item_references", "character_equipment",
              "activity_awards", "weekly_award_claims", "quest_progress", "quest_progress_events",
              "quest_reward_claims", "reward_progressions", "reward_progression_layouts",
              "characters", "account_currencies", "account_history"]
    db = sqlite3.connect("file:" + str(CLOSED / "server-primary-002.sqlite") + "?mode=ro", uri=True)
    db.execute("ATTACH DATABASE ? AS original", (str(ROOT / "server/rewards-stabilized-002.sqlite"),))
    audit = {}
    for table in tables:
        removed = db.execute(f'SELECT count(*) FROM (SELECT * FROM original."{table}" EXCEPT SELECT * FROM main."{table}")').fetchone()[0]
        added = db.execute(f'SELECT count(*) FROM (SELECT * FROM main."{table}" EXCEPT SELECT * FROM original."{table}")').fetchone()[0]
        audit[table] = {"removed_or_modified": removed, "added_or_modified": added}
        assert removed == added == 0, table
    db.close()
    result = {"experiment_id": "P05-PRIMARY-002", "trace": artifact(trace),
              "original_wire_joins": joins, "native_f15": artifact(CLOSED / "native-f15-decode.json"),
              "native_f16": artifact(out), "fixture": artifact(ROOT / "server/rewards-stabilized-002.sqlite"),
              "fixture_full_row_audit": audit,
              "cleanup_receipts": [{key: row.get(key) for key in ("case_id", "status", "error", "started_unix_milli", "finished_unix_milli")}
                                   for row in receipts if "cleanup" in row["case_id"]]}
    target = CLOSED / "exact-wire-fixture-audit.json"
    assert not target.exists()
    target.write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps({"output": artifact(target), "joins": joins, "audited_tables": len(tables)}, indent=2))


if __name__ == "__main__":
    main()
