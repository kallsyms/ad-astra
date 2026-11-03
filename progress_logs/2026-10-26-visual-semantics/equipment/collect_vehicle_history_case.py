#!/usr/bin/env python3
"""Freeze the fixed-inventory vehicle source613 discovery contrast."""

import hashlib
import json
from pathlib import Path

from collect_scalar_case import differences
from inspect_equip_trace import Reader, children, decode


CASE = Path("/run/evidence/cases/eq-vehicle-discovery-002")
TRACE = Path("/run/evidence/server/variant2-run002-traces/decrypted_bap.jsonl")
SCHEMA = Path("/run/lock-source/internal/bapwire/schema.json")


def main():
    frozen = CASE / "frozen-bap.jsonl"
    if not frozen.exists():
        data = TRACE.read_bytes()
        with frozen.open("xb") as stream:
            stream.write(data[:data.rfind(b"\n") + 1])
    data = frozen.read_bytes()
    definitions = json.loads(SCHEMA.read_text())
    wanted = {4167, 4538, 4661}
    native = {}
    bodies = {}
    for line in data.splitlines():
        frame = json.loads(line)
        if frame.get("frame_order") not in wanted or frame.get("id") != 123 or frame.get("direction") != "server_to_client":
            continue
        for parent_type, parent_key, sequence, flags, token, key, body in children(bytes.fromhex(frame["payload_hex"])):
            if token != 0xEB4B8439 or len(body) != 12901:
                continue
            reader = Reader(body)
            fields = decode(reader, definitions, 0x80801714)
            if len(fields.get(11, [])) != 2048:
                continue
            order = frame["frame_order"]
            if order in native:
                raise SystemExit("ambiguous full selected history body")
            bodies[order] = body
            native[order] = {"frame_order": order, "context": frame["context"], "parent_type": parent_type,
                "parent_key": f"{parent_key:016x}", "sequence": sequence, "flags": flags,
                "token": f"{token:08x}", "key": f"{key:016x}", "body_bytes": len(body),
                "body_sha256": hashlib.sha256(body).hexdigest(), "encoded_fields": fields,
                "source613": fields[11][613][0]}
    if set(native) != wanted:
        raise SystemExit("missing exact original full history body")
    comparisons = []
    for before, after, context in ((4167, 4538, "fixed inventory true-to-false"), (4538, 4661, "fixed inventory false-to-true restoration")):
        a, b = bodies[before], bodies[after]
        bits = [i for i in range(len(a) * 8) if ((a[i // 8] ^ b[i // 8]) >> (7 - i % 8)) & 1]
        comparisons.append({"before_frame": before, "after_frame": after, "context": context,
            "changed_body_bits": bits, "encoded_changes": differences(native[before]["encoded_fields"], native[after]["encoded_fields"])})
    screens = ["416-vehicle-S10-restored-hover/002-wait.png",
               "432-vehicle-discovery-false-Equipment-open/008-wait.png",
               "433-vehicle-discovery-false-hover/002-wait.png",
               "449-vehicle-discovery-restored-Equipment-open/008-wait.png",
               "450-vehicle-discovery-restored-hover/002-wait.png"]
    shots = []
    for name in screens:
        path = Path("/run/evidence/client") / name
        if path.exists():
            shots.append({"path": "client/" + name, "sha256": hashlib.sha256(path.read_bytes()).hexdigest()})
    record = {"method": "Exact full native selected schema bodies at fixed level20 and fixed valid vehicle inventory",
        "frozen_trace": {"path": str(frozen), "bytes": len(data), "sha256": hashlib.sha256(data).hexdigest()},
        "schema_sha256": hashlib.sha256(SCHEMA.read_bytes()).hexdigest(), "publications": list(native.values()),
        "comparisons": comparisons, "full_native_true_restored": bodies[4167] == bodies[4661], "screenshots": shots}
    with (CASE / "history-evidence.json").open("x") as stream:
        stream.write(json.dumps(record, indent=2) + "\n")
    print(json.dumps({"frozen_trace": record["frozen_trace"], "comparisons": comparisons,
        "full_native_true_restored": record["full_native_true_restored"], "screenshots": shots}, indent=2))


if __name__ == "__main__":
    main()
