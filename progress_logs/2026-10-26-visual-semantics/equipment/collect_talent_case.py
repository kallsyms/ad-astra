#!/usr/bin/env python3
"""Freeze and independently decode one recorded native talent action."""

import argparse
import hashlib
import json
from pathlib import Path

from collect_scalar_case import differences
from inspect_equip_trace import Reader, children, decode


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--case-dir", type=Path, required=True)
    parser.add_argument("--trace", type=Path, required=True)
    parser.add_argument("--schema", type=Path, required=True)
    parser.add_argument("--runtime-key", required=True)
    parser.add_argument("--request-frame", type=int, required=True)
    parser.add_argument("--connection", type=int, required=True)
    parser.add_argument("--screen", action="append", default=[])
    args = parser.parse_args()
    frozen = args.case_dir / "frozen-bap.jsonl"
    if frozen.exists():
        data = frozen.read_bytes()
    else:
        data = args.trace.read_bytes()
        data = data[:data.rfind(b"\n") + 1]
        frozen.write_bytes(data)
    frames = [json.loads(line) for line in data.splitlines()]
    frames = [r for r in frames if r.get("conn_index") == args.connection]
    request = next(r for r in frames if r["frame_order"] == args.request_frame)
    payload = bytes.fromhex(request["payload_hex"])
    key = int(args.runtime_key, 16)
    if request["id"] != 10 or payload[:2] != b"\x03\x21" or int.from_bytes(payload[2:10], "big") != key:
        raise SystemExit("request does not match the exact native talent purchase")
    completion = next(r for r in frames if r["frame_order"] > args.request_frame
                      and r.get("id") == 11 and r.get("context") == request["context"])
    definitions = json.loads(args.schema.read_text())
    baselines = {}
    publications = []
    for frame in frames:
        if frame.get("id") != 123 or frame.get("direction") != "server_to_client":
            continue
        if frame["frame_order"] > completion["frame_order"]:
            break
        for parent_type, parent_key, sequence, flags, token, resource_key, body in children(bytes.fromhex(frame["payload_hex"])):
            if token == 0x0EB6AC38 and resource_key == key:
                schema_id, label = 0x80801732, "runtime_item"
            elif token == 0x30D274D2:
                schema_id, label = 0x808017FD, "world_character"
            else:
                continue
            reader = Reader(body)
            decoded = decode(reader, definitions, schema_id)
            record = {"frame_order": frame["frame_order"], "context": frame["context"],
                      "frame_ts": frame["frame_ts"], "parent_type": parent_type,
                      "parent_key": f"{parent_key:016x}", "sequence": sequence, "flags": flags,
                      "token": f"{token:08x}", "key": f"{resource_key:016x}",
                      "body_sha256": hashlib.sha256(body).hexdigest(), "bits_consumed": reader.position,
                      "body_bits": len(body) * 8, "encoded_fields": decoded, "kind": label}
            if frame["frame_order"] < args.request_frame:
                baselines[label] = record
            else:
                baseline = baselines.get(label)
                if baseline is None:
                    raise SystemExit(f"missing independent native baseline for {label}")
                record["encoded_changes_from_baseline"] = differences(baseline["encoded_fields"], decoded)
                publications.append(record)
    snapshots = [json.loads((args.case_dir / name).read_text()) for name in ("A.json", "B.json")]
    states = [r["state"] for r in snapshots]
    talents = [json.loads(next(r["state_json"] for r in s["item_talent_state"] if r["item_id"] == args.runtime_key)) for s in states]
    result = {"method": "Frozen original BAP frames, independent schema decoding and read-only SQLite snapshots",
              "frozen_trace": {"path": str(frozen), "bytes": len(data), "sha256": hashlib.sha256(data).hexdigest()},
              "schema_sha256": hashlib.sha256(args.schema.read_bytes()).hexdigest(),
              "request": request, "completion": completion, "baselines": baselines,
              "publications": publications, "talent_changes": differences(*talents),
              "changed_tables": [k for k in states[0] if states[0][k] != states[1][k]],
              "new_native_upgrade_receipts": [r for r in states[1]["item_talent_upgrades"] if r not in states[0]["item_talent_upgrades"]],
              "screenshots": [{"path": p, "sha256": hashlib.sha256(Path(p).read_bytes()).hexdigest()} for p in args.screen]}
    (args.case_dir / "purchase-evidence.json").write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps({"frozen_trace": result["frozen_trace"], "talent_changes": result["talent_changes"],
                      "changed_tables": result["changed_tables"], "publications": [
                          {"kind": r["kind"], "frame_order": r["frame_order"], "changes": r["encoded_changes_from_baseline"]}
                          for r in publications], "screenshots": result["screenshots"]}, indent=2))


if __name__ == "__main__":
    main()
