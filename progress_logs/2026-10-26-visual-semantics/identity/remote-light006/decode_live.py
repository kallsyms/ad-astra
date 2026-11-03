#!/usr/bin/env python3
"""Independently join original writer receipts to native-decoded live packets."""

import argparse
import hashlib
import json
from pathlib import Path
import sys


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--case", type=Path, required=True)
    parser.add_argument("--trace", type=Path, required=True)
    parser.add_argument("--tools", type=Path, required=True)
    parser.add_argument("--elf", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    sys.path.insert(0, str(args.tools))
    from analyze_bap7b_capture import parse_bap7b_payload
    from offline_schema_record import NativeSchemaReader
    from resolve_bap7b_descriptors import ElfImageClient
    from verify_bubble_roundtrip import Bits

    sha = lambda data: hashlib.sha256(data).hexdigest()
    assert sha(args.elf.read_bytes()) == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    native = NativeSchemaReader(ElfImageClient(args.elf, 0x10000))
    binding = json.loads((args.case / "fresh-session-binding.json").read_text())
    observer = binding["observer_conn"]
    rows = []
    for line_number, line in enumerate(args.trace.read_text().splitlines(), 1):
        row = json.loads(line)
        row["original_line"] = line_number
        rows.append(row)
    results = []
    for stage, value in (("A8", 8), ("B42", 42), ("A2-8", 8), ("original-cleanup", 8)):
        receipts = json.loads((args.case / f"{stage}-receipts.json").read_text())
        complete, = [r for r in receipts if r["status"] == "written"]
        planned, = [r for r in receipts if r["status"] == "planned"]
        whole, = [r for r in receipts if r["status"] == "whole_write_completed"]
        assert complete["result"]["whole_write_completed"]
        payload = complete["result"]["payload_hex"]
        frame, = [r for r in rows if r.get("conn_index") == observer
                  and r.get("direction") == "server_to_client" and r.get("id") == 123
                  and r.get("payload_hex") == payload]
        assert frame["context"] == planned["context"] == whole["context"]
        assert sha(bytes.fromhex(payload)) == whole["payload_sha256"]
        parent, = parse_bap7b_payload({}, bytes.fromhex(payload))
        assert parent.parent_type == 2 and parent.parent_key == 0x4000000007BAD13F
        children = []
        for child in parent.children:
            schema = {0x3E3ACE74: 0x808018B7, 0xE274E8AF: 0x80801810}[child.token]
            bits = Bits(child.payload)
            fields = native.read(bits, schema)
            consumed = bits.pos
            padding = len(child.payload) * 8 - consumed
            assert 0 <= padding < 8 and not any(bits.u(1) for _ in range(padding))
            children.append(dict(token=f"{child.token:08x}", key=f"{child.key:016x}",
                                 body_hex=child.payload.hex(), body_sha256=sha(child.payload),
                                 bytes=len(child.payload), native_bits=consumed, fields=fields))
        full, = [c for c in children if c["token"] == "e274e8af" and c["fields"][3]["present"]]
        assert full["fields"][3]["value"][1]["value"] ^ 0x80000000 == value
        bracket = json.loads((args.case / f"{stage}-wire-bracket.json").read_text())
        assert bracket["later_compact_values"] == []
        results.append(dict(stage=stage, light=value, sequence=parent.sequence,
                            flags=parent.flags, frame_order=frame["frame_order"],
                            context=frame["context"], original_line=frame["original_line"],
                            timestamp=frame["frame_ts"], children=children,
                            screenshot_bracket=[bracket["screenshot_start"], bracket["screenshot_end"]]))
    baseline, changed, reverted, cleanup = results
    assert [r["sequence"] for r in results] == list(range(baseline["sequence"], baseline["sequence"] + 4))
    for result in results[1:]:
        assert result["flags"] == baseline["flags"]
        for old, new in zip(baseline["children"], result["children"], strict=True):
            assert (old["token"], old["key"], old["bytes"]) == (new["token"], new["key"], new["bytes"])
            if old["body_hex"] == new["body_hex"]:
                continue
            assert result is changed and new["token"] == "e274e8af"
            normalized = json.loads(json.dumps(new["fields"]))
            normalized[3]["value"][1]["value"] = old["fields"][3]["value"][1]["value"]
            assert normalized == old["fields"]
    full_body = lambda r: bytes.fromhex(next(c["body_hex"] for c in r["children"]
                                           if c["token"] == "e274e8af" and c["fields"][3]["present"]))
    a, b = full_body(baseline), full_body(changed)
    assert a == full_body(reverted) == full_body(cleanup)
    changed_bits = [bit for bit in range(len(a) * 8) if (a[bit // 8] ^ b[bit // 8]) & (1 << (7 - bit % 8))]
    journal = [json.loads(l) for l in (args.case / "batch-journal.jsonl").read_text().splitlines()]
    start = journal[0]["at"]
    end = results[-1]["screenshot_bracket"][1]
    resource_rows = []
    requests = []
    for row in rows:
        if not start <= row.get("frame_ts", -1) <= end:
            continue
        if row.get("direction") == "client_to_server" and row.get("id") in (12, 14):
            requests.append({k: row[k] for k in ("frame_order", "conn_index", "id", "context", "payload_hex", "frame_ts")})
        if row.get("direction") != "server_to_client" or row.get("id") != 123:
            continue
        parents = parse_bap7b_payload({}, bytes.fromhex(row["payload_hex"]))
        resource_rows.append(dict(frame_order=row["frame_order"], conn=row["conn_index"],
                                  parents=[dict(type=p.parent_type, key=f"{p.parent_key:016x}") for p in parents]))
    assert len(resource_rows) == 4 and all(row["parents"] == [dict(type=2, key="4000000007bad13f")] for row in resource_rows)
    result = dict(status="native packets qualified; visual result separately reviewed", observer_conn=observer,
                  trace_sha256=sha(args.trace.read_bytes()), records=results, changed_full_body_bits=changed_bits,
                  sole_leaf="80801810.field3/808016f8.field1", exact_full_body_restore=True,
                  interval_resource_publications=resource_rows, interval_subscription_requests=requests,
                  source_world_and_compact_retention="Private final writer guards compared captured P0/P2 source+Join before every actual write; no P0/selected resource publication in measured interval.")
    with args.output.open("x") as file:
        json.dump(result, file, indent=2)
        file.write("\n")
    print(json.dumps({k: result[k] for k in ("observer_conn", "changed_full_body_bits", "exact_full_body_restore")}))


if __name__ == "__main__":
    main()
