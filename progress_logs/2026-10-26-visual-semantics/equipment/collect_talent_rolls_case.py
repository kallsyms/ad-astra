#!/usr/bin/env python3
"""Join the three original acquired-sight states without changing live state."""

import hashlib
import json
from pathlib import Path

from collect_scalar_case import differences
from inspect_equip_trace import Reader, children, decode


CASE = Path("/run/evidence/cases/eq-talent-rolls-001")
TRACE = CASE / "decrypted_bap.frozen.jsonl"
SCHEMA = Path("/run/lock-source/internal/bapwire/schema.json")
ITEM = 0x60000019D457B339
RUNTIME_FRAMES = (7787, 7922, 8035)
WORLD_FRAMES = (7805, 7942, 8053)


def digest(data):
    return hashlib.sha256(data).hexdigest()


def main():
    data = TRACE.read_bytes()
    definitions = json.loads(SCHEMA.read_text())
    frames = {frame["frame_order"]: frame for frame in
              (json.loads(line) for line in data.splitlines()) if "frame_order" in frame}
    runtime, selected, world, bodies = [], [], [], {}
    for order in (*RUNTIME_FRAMES, *WORLD_FRAMES):
        frame = frames[order]
        if frame.get("conn_index") != 8 or frame["id"] != 123 or frame["direction"] != "server_to_client":
            raise SystemExit("exact original connection and resource frame required")
        for parent_type, parent_key, sequence, flags, token, key, body in children(bytes.fromhex(frame["payload_hex"])):
            if not body:
                continue
            record = {"frame_order": order, "context": frame["context"],
                      "parent_type": parent_type, "parent_key": f"{parent_key:016x}",
                      "sequence": sequence, "flags": flags, "token": f"{token:08x}",
                      "key": f"{key:016x}", "body_bytes": len(body), "body_sha256": digest(body)}
            if order in RUNTIME_FRAMES and token == 0x0EB6AC38 and key == ITEM:
                record["encoded_fields"] = decode(Reader(body), definitions, 0x80801732)
                runtime.append(record)
                bodies[order] = body
            elif order in RUNTIME_FRAMES and token == 0xEB4B8439 and len(body) == 12901:
                selected.append(record)
            elif order in WORLD_FRAMES and token == 0x30D274D2:
                world.append(record)
    if len(runtime) != 3 or len(selected) != 3 or len(world) != 3:
        raise SystemExit("one exact target runtime, selected and world body per leg required")
    comparisons = []
    for a, b in zip(runtime, runtime[1:]):
        left, right = bodies[a["frame_order"]], bodies[b["frame_order"]]
        comparisons.append({"before_frame": a["frame_order"], "after_frame": b["frame_order"],
                            "encoded_changes": differences(a["encoded_fields"], b["encoded_fields"]),
                            "changed_body_bits": [bit for bit in range(len(left) * 8)
                                                  if ((left[bit // 8] ^ right[bit // 8]) >> (7 - bit % 8)) & 1]})
    states = [json.loads((CASE / (name + ".json")).read_text())["state"] for name in ("A", "B", "A2")]
    shots = []
    for folder in ("736-roll-sight-baseline-hover", "755-roll-B-sight-hover", "778-roll-A2-sight-hover"):
        path = Path("/run/evidence/client") / folder / "002-wait.png"
        shots.append({"path": "client/" + folder + "/002-wait.png", "sha256": digest(path.read_bytes())})
    record = {"method": "Exact original native schema bodies, same owned session and acquired sight context",
              "frozen_trace": {"path": str(TRACE), "bytes": len(data), "sha256": digest(data)},
              "schema_sha256": digest(SCHEMA.read_bytes()), "runtime_publications": runtime,
              "comparisons": comparisons, "runtime_A2_equals_A": bodies[7787] == bodies[8035],
              "selected_publications": selected, "selected_all_exact_equal": len({r["body_sha256"] for r in selected}) == 1,
              "world_publications": world, "world_all_exact_equal": len({r["body_sha256"] for r in world}) == 1,
              "database_A_B_changes": differences(states[0], states[1]),
              "database_A2_equals_A": states[0] == states[2], "screenshots": shots,
              "native_selection_requests": [frames[order] for order in (7786, 7921, 8034)],
              "native_selection_successes": [frames[order] for order in (7788, 7923, 8036)]}
    with (CASE / "roll-evidence.json").open("x") as stream:
        stream.write(json.dumps(record, indent=2) + "\n")
    print(json.dumps({key: value for key, value in record.items() if key not in
                      ("runtime_publications", "native_selection_requests", "native_selection_successes")}, indent=2))


if __name__ == "__main__":
    main()
