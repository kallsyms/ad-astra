#!/usr/bin/env python3
"""Freeze one fixed-gear weapon discovery contrast from explicit original frames."""

import argparse
import re
import hashlib
import json
from pathlib import Path

from collect_scalar_case import differences
from inspect_equip_trace import Reader, children, decode


CASE = None
TRACE = Path("/run/evidence/server/variant2-run002-traces/decrypted_bap.jsonl")
SCHEMA = Path("/run/lock-source/internal/bapwire/schema.json")


def main():
    global CASE
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--config", type=Path, required=True)
    args = parser.parse_args()
    config = json.loads(args.config.read_text())
    if not re.fullmatch(r"[A-Za-z0-9_-]{1,90}", config["case_id"]):
        raise SystemExit("bounded evidence case required")
    slot = config["source_slot"]
    if slot not in (614, 616) or len(config["frames"]) != 3:
        raise SystemExit("exact weapon discovery source and three original frames required")
    CASE = Path("/run/evidence/cases") / config["case_id"]
    frozen = CASE / "frozen-bap.jsonl"
    if not frozen.exists():
        data = TRACE.read_bytes()
        with frozen.open("xb") as stream:
            stream.write(data[:data.rfind(b"\n") + 1])
    data = frozen.read_bytes()
    definitions = json.loads(SCHEMA.read_text())
    a_frame, b_frame, a2_frame = config["frames"]
    wanted = set(config["frames"])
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
                "source_slot": slot, "native_value": fields[11][slot][0]}
    if set(native) != wanted:
        raise SystemExit("missing exact original full history body")
    comparisons = []
    for before, after, context in ((a_frame, b_frame, "fixed gear true-to-false"), (b_frame, a2_frame, "fixed gear false-to-true restoration")):
        a, b = bodies[before], bodies[after]
        bits = [i for i in range(len(a) * 8) if ((a[i // 8] ^ b[i // 8]) >> (7 - i % 8)) & 1]
        comparisons.append({"before_frame": before, "after_frame": after, "context": context,
            "changed_body_bits": bits, "encoded_changes": differences(native[before]["encoded_fields"], native[after]["encoded_fields"])})
    screens = config["screens"]
    shots = []
    for name in screens:
        path = Path("/run/evidence/client") / name
        if path.exists():
            shots.append({"path": "client/" + name, "sha256": hashlib.sha256(path.read_bytes()).hexdigest()})
    record = {"method": "Exact full native selected schema bodies at fixed level 20 and fixed valid weapon equipment",
        "frozen_trace": {"path": str(frozen), "bytes": len(data), "sha256": hashlib.sha256(data).hexdigest()},
        "schema_sha256": hashlib.sha256(SCHEMA.read_bytes()).hexdigest(), "publications": list(native.values()),
        "comparisons": comparisons, "full_native_true_restored": bodies[a_frame] == bodies[a2_frame], "screenshots": shots}
    with (CASE / "history-evidence.json").open("x") as stream:
        stream.write(json.dumps(record, indent=2) + "\n")
    print(json.dumps({"frozen_trace": record["frozen_trace"], "comparisons": comparisons,
        "full_native_true_restored": record["full_native_true_restored"], "screenshots": shots}, indent=2))


if __name__ == "__main__":
    main()
