#!/usr/bin/env python3
"""Submit exactly one ordered, fixed-leaf request; never retry a publication."""

import argparse
import hashlib
import json
from pathlib import Path
import sqlite3
import time


def body(values):
    bits = [0] * 14 + [1, 0]
    for value in values:
        bits.extend((1, value >> 1, value & 1))
    bits.extend([0] * 11)
    bits.extend([0] * (-len(bits) % 8))
    return bytes(sum(bit << (7 - j) for j, bit in enumerate(bits[i:i + 8]))
                 for i in range(0, len(bits), 8))


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--root", type=Path, required=True)
    parser.add_argument("--phase", type=int, choices=(0, 1, 2), required=True)
    parser.add_argument("--session", required=True)
    args = parser.parse_args()
    control = args.root / "evidence/server/offers248-control"
    request_path = control / "request.json"
    receipt_path = control / "receipts.jsonl"
    prior = [json.loads(line) for line in receipt_path.read_text().splitlines()] if receipt_path.exists() else []
    if len(prior) != args.phase or any(row["status"] != "written" for row in prior):
        raise RuntimeError("exact preceding written phases required; no retry")
    connection = sqlite3.connect(f"file:{args.root / 'server/server.sqlite'}?mode=ro", uri=True)
    values = bytes.fromhex(connection.execute(
        "SELECT state_hex FROM account_offers WHERE account_id='pair-leader'").fetchone()[0])
    profile = connection.execute("SELECT progression_json FROM characters WHERE id=?",
                                 ("pair-leader:generated-destination:titan-light8",)).fetchone()[0]
    connection.close()
    if len(values) != 256 or [values[i] for i in (1, 221, 231, 248)] != [2, 3, 2, 3]:
        raise RuntimeError("source companions differ")
    profile_sha = hashlib.sha256(profile.encode()).hexdigest()
    if profile_sha != "593d8841f82a093cf34c6d7595be2203b19a3b2dbdafb7fc6be4404f209c3c01":
        raise RuntimeError("prepared profile changed")
    previous = bytearray(values)
    previous[248] = 2 if args.phase == 2 else 3
    request = {"case_id": f"offers009-phase{args.phase}", "phase": args.phase,
               "expected_session_id": args.session, "expected_profile_sha256": profile_sha,
               "expected_source_offers_sha256": hashlib.sha256(values).hexdigest(),
               "expected_previous_body_sha256": hashlib.sha256(body(previous)).hexdigest(),
               "deadline_unix_milli": int(time.time() * 1000) + 5000}
    saved = control / f"request-phase{args.phase}.json"
    with saved.open("x") as stream:
        stream.write(json.dumps(request, indent=2) + "\n")
    temporary = control / "request.pending"
    temporary.write_bytes(saved.read_bytes())
    temporary.replace(request_path)
    deadline = time.monotonic() + 7
    while time.monotonic() < deadline:
        rows = [json.loads(line) for line in receipt_path.read_text().splitlines()] if receipt_path.exists() else []
        matches = [row for row in rows if row["request"]["case_id"] == request["case_id"]]
        if matches:
            if len(matches) != 1:
                raise RuntimeError("duplicate receipt")
            row = matches[0]
            print(json.dumps({"phase": args.phase, "status": row["status"],
                              "result": row.get("result"), "error": row.get("error")}))
            return
        time.sleep(0.1)
    raise RuntimeError("publication outcome uncertain; inspect evidence, do not retry")


if __name__ == "__main__":
    main()
