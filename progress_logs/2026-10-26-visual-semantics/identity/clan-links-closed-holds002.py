#!/usr/bin/env python3
"""Compare complete ordinary companion bodies in the closed clan-text trial."""
import argparse
import hashlib
import json
import sqlite3
import sys
from pathlib import Path


def db_summary(path):
    connection = sqlite3.connect(f"file:{path}?mode=ro&immutable=1", uri=True)
    try:
        assert connection.execute("PRAGMA quick_check").fetchone() == ("ok",)
        assert not connection.execute("PRAGMA foreign_key_check").fetchall()
        tables = {}
        for (name,) in connection.execute(
            "SELECT name FROM sqlite_master WHERE type='table' ORDER BY name"
        ):
            quoted = '"' + name.replace('"', '""') + '"'
            rows = sorted(repr(row) for row in connection.execute("SELECT * FROM " + quoted))
            tables[name] = {
                "count": len(rows),
                "rows_sha256": hashlib.sha256("\n".join(rows).encode()).hexdigest(),
            }
        schema = connection.execute(
            "SELECT type,name,tbl_name,sql FROM sqlite_master ORDER BY type,name"
        ).fetchall()
        return {
            "tables": tables,
            "schema_sha256": hashlib.sha256(repr(schema).encode()).hexdigest(),
        }
    finally:
        connection.close()


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--runtime", type=Path, required=True)
    parser.add_argument("--tools", type=Path, required=True)
    parser.add_argument("--source-db", type=Path, required=True)
    args = parser.parse_args()
    sys.path.insert(0, str(args.tools))
    from analyze_bap7b_capture import parse_bap7b_payload
    from verify_bubble_roundtrip import Bits

    trace = args.runtime / "evidence/traces/decrypted_bap.jsonl"
    records = []
    for line in trace.read_bytes().splitlines():
        frame = json.loads(line)
        if frame.get("kind") != "bap_frame" or frame.get("direction") != "server_to_client":
            continue
        payload = bytes.fromhex(frame.get("payload_hex", ""))
        resource = payload if frame.get("id") == 123 else None
        if frame.get("id") == 11 and payload.startswith(bytes.fromhex("00c800ce")):
            bits = Bits(payload)
            bits.u(32)
            if bits.u(5) == 3:
                resource = bytes(bits.u(8) for _ in range(bits.u(16)))
        if resource is None:
            continue
        for parent in parse_bap7b_payload(frame, resource):
            for child in parent.children:
                # Existing exact owned character only. These are raw equality
                # checks, not a new claim about a native display accessor.
                if child.key != 0x200000000EF35EC8 or child.token not in (
                    0x7D473C17, 0xEB4B8439, 0xE274E8AF, 0x30D274D2
                ):
                    continue
                records.append({
                    "frame_order": frame["frame_order"],
                    "frame_ts": frame["frame_ts"],
                    "context": frame["context"],
                    "parent": parent.parent_type,
                    "flags": parent.flags,
                    "token": f"{child.token:08x}",
                    "bytes": len(child.payload),
                    "sha256": hashlib.sha256(child.payload).hexdigest(),
                    "body_hex": child.payload.hex(),
                })
    equality = {}
    selected_initial_frames = {136, 815, 1278, 1515, 1636}
    for token in ("7d473c17", "eb4b8439", "e274e8af", "30d274d2"):
        # P4's initial selected publication uses flags0. Match its exact first
        # post-C01f8 frames; flags1 is the full reset for the other three pages.
        full = [row for row in records if row["token"] == token and row["bytes"] > 0
                and (row["frame_order"] in selected_initial_frames
                     if token == "eb4b8439" else row["flags"] & 1)]
        equality[token] = {
            "full_frames": [row["frame_order"] for row in full],
            "bytes": sorted({row["bytes"] for row in full}),
            "unique_full_body_hashes": sorted({row["sha256"] for row in full}),
            "all_bodies_equal": len({row["sha256"] for row in full}) == 1,
        }
        assert len(full) == 5

    source = db_summary(args.source_db)
    closed = db_summary(args.runtime / "evidence/closed-server.sqlite")
    assert len(source["tables"]) == len(closed["tables"]) == 59
    changed = [name for name in source["tables"]
               if source["tables"][name] != closed["tables"][name]]
    result = {
        "trace_sha256": hashlib.sha256(trace.read_bytes()).hexdigest(),
        "resource_records": records,
        "complete_body_equality": equality,
        "db": {
            "source_sha256": hashlib.sha256(args.source_db.read_bytes()).hexdigest(),
            "source": source,
            "closed": closed,
            "changed_tables": changed,
            "schema_equal": source["schema_sha256"] == closed["schema_sha256"],
        },
        "limits": "Raw full-body equality only. Sparse updates/invalidations stay in records; no native cache, remote consumer, earned clan membership or per-parent visual attribution.",
    }
    output = args.runtime / "evidence/closed-holds002.json"
    with output.open("x") as stream:
        json.dump(result, stream, indent=2)
        stream.write("\n")
    print(json.dumps({"path": str(output), "equality": equality,
                      "changed_db_tables": changed}))


if __name__ == "__main__":
    main()
