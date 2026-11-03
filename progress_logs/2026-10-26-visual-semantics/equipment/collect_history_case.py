#!/usr/bin/env python3
"""Freeze the shader discovery history legs without conflating level contexts."""

import hashlib
import json
from pathlib import Path

from collect_scalar_case import differences
from inspect_equip_trace import Reader, children, decode


CASE = Path("/run/evidence/cases/eq-shader-discovery-level20-002")
TRACE = Path("/run/evidence/server/variant2-run002-traces/decrypted_bap.jsonl")
SCHEMA = Path("/run/lock-source/internal/bapwire/schema.json")


def main():
    frozen = CASE / "frozen-bap.jsonl"
    if not frozen.exists():
        data = TRACE.read_bytes()
        frozen.write_bytes(data[:data.rfind(b"\n") + 1])
    data = frozen.read_bytes()
    definitions = json.loads(SCHEMA.read_text())
    wanted = {72, 631, 1376, 2027, 2152}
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
                "source609": fields[11][609][0]}
    if set(native) != wanted:
        raise SystemExit("missing exact original full history body")
    comparisons = []
    for before, after, context in ((72, 631, "level2 false-to-true"), (1376, 2027, "level20 true-to-false"), (2027, 2152, "level20 false-to-true restoration")):
        a, b = bodies[before], bodies[after]
        bits = [i for i in range(len(a) * 8) if ((a[i // 8] ^ b[i // 8]) >> (7 - i % 8)) & 1]
        comparisons.append({"before_frame": before, "after_frame": after, "context": context,
            "changed_body_bits": bits, "encoded_changes": differences(native[before]["encoded_fields"], native[after]["encoded_fields"])})
    screens = ["156-shader-slot-locked.png", "173-shader-carried-drawer/002-wait.png",
               "174-Chatterwhite-carried-hover/002-wait.png", "208-shader-slot-center/002-wait.png",
               "234-discovery-false-shader-hover/004-wait.png", "251-discovery-restored-shader-hover/004-wait.png"]
    shots = []
    for name in screens:
        path = Path("/run/evidence/client") / name
        if path.exists():
            shots.append({"path": "client/" + name, "sha256": hashlib.sha256(path.read_bytes()).hexdigest()})
    record = {"method": "Exact full native selected schema bodies; level2 and settled level20 contexts compared separately",
        "frozen_trace": {"path": str(frozen), "bytes": len(data), "sha256": hashlib.sha256(data).hexdigest()},
        "schema_sha256": hashlib.sha256(SCHEMA.read_bytes()).hexdigest(), "publications": list(native.values()),
        "comparisons": comparisons, "level20_full_native_true_restored": bodies[1376] == bodies[2152], "screenshots": shots}
    (CASE / "history-evidence.json").write_text(json.dumps(record, indent=2) + "\n")
    print(json.dumps({"frozen_trace": record["frozen_trace"], "comparisons": comparisons,
        "level20_full_native_true_restored": record["level20_full_native_true_restored"], "screenshots": shots}, indent=2))


if __name__ == "__main__":
    main()
