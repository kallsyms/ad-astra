"""Decode the original target20B100 Dread race's complete objective authorities."""
import argparse
import hashlib
import json
from pathlib import Path
import sys

REPO = Path(__file__).resolve().parents[4]
sys.path.insert(0, str(REPO / "tools"))
from analyze_story_sensors import sensor_records
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient
from verify_bubble_roundtrip import Bits


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def present(fields, offset):
    row, = [row for row in fields if row["offset"] == offset]
    if not row["present"]:
        raise ValueError("required objective field absent: " + offset)
    return row["value"]


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--trace", type=Path, required=True)
    parser.add_argument("--elf", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    trace_hash = digest(args.trace)
    if trace_hash != "277e56e0f0749474c571a653009cf06ffbfcf035f8d510cfec377b03c8052384":
        raise ValueError("not the exact target20B100 original trace")
    elf_hash = digest(args.elf)
    if elf_hash != "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8":
        raise ValueError("unqualified canonical descriptor ELF")
    native = NativeSchemaReader(ElfImageClient(args.elf, 0x10000))
    rows = []
    for line in args.trace.read_text().splitlines():
        frame = json.loads(line)
        if (frame.get("direction") != "server_to_client" or frame.get("id") != 9 or
                not 1793665129.10 <= frame.get("frame_ts", 0) <= 1793665194.28):
            continue
        payload = bytes.fromhex(frame["payload_hex"])
        if len(payload) < 17 or int.from_bytes(payload[9:13], "big") != 5:
            continue
        if len(payload) != 17 + int.from_bytes(payload[13:17], "big"):
            raise ValueError("truncated original S05 envelope")
        stream = sensor_records(payload[17:], True)
        for record in stream["records"]:
            if (record["key"], record["variant"], record["index"]) != ("2fe3797f", 32, 17):
                continue
            bits = Bits(bytes.fromhex(record["payload_hex"]))
            reset, authority = bits.u(1), bits.u(1)
            if not authority:
                raise ValueError("race objective authority omitted")
            fields = native.read(bits, 0x80802a1b)
            if bits.pos != record["bits"]:
                raise ValueError("complete native authority boundary differs")
            padding = len(bytes.fromhex(record["payload_hex"])) * 8 - bits.pos
            if not 0 <= padding < 8 or bits.u(padding):
                raise ValueError("nonzero or excess record padding")
            if frame["conn_index"] != 1:
                raise ValueError("not the original admitted primary stream")
            rows.append({
                "frame": frame["frame_order"], "frame_unix": frame["frame_ts"],
                "connection": frame["conn_index"], "response_context": frame["context"],
                "sensor_sequence": stream["sequence"], "sensor_epoch": stream["epoch"],
                "reset": reset, "record": record, "native_fields": fields,
                "logical": {"Phase": present(fields, "0") - 1,
                            "Completed": present(fields, "30") - 0x80000000,
                            "Required": present(fields, "34") - 0x80000000},
                "original_frame_sha256": hashlib.sha256(payload).hexdigest(),
            })
    active = [row for row in rows if row["logical"]["Phase"] == 3]
    if not active or any(row["logical"] != {"Phase": 3, "Completed": 0, "Required": 20} for row in active):
        raise ValueError("target20 pre-contact authority differs")
    if active[-1]["frame_unix"] >= 1793665140.696576 or rows[-1]["logical"] != {"Phase": 0, "Completed": 0, "Required": 0}:
        raise ValueError("target20 ordinary completion retirement differs")
    if any(left["sensor_sequence"] >= right["sensor_sequence"] for left, right in zip(rows, rows[1:])):
        raise ValueError("objective publications are not strictly ordered")
    result = {
        "trace_original": "a7950x:/home/nickgregory/d1-visual-semantics-20261026/actors/dread-race-policy083/active-traces100/decrypted_bap.jsonl",
        "trace_sha256": trace_hash, "canonical_elf_sha256": elf_hash,
        "target": "2fe3797f:32:17", "authored_name": "race_wall_phase.quest_deadflower_race._player_objective",
        "authority_schema": "80802a1b", "complete_records": len(rows), "rows": rows,
        "scope": "Complete actual delivered authorities decoded with native descriptors. These are not live received-cache or HUD samples. Actual pre-contact active objective carries Required20/Completed0. Ordinary completion retires this objective; no delivered Completed20 field is claimed. Reducer clamp and visible next objective are separate witnesses.",
        "new_runtime": True, "new_native_field_write": False, "automatic_grade": False,
    }
    with args.output.open("x") as output:
        json.dump(result, output, indent=2)
        output.write("\n")
    print(json.dumps({"records": len(rows), "refusals": 0,
                      "output_sha256": digest(args.output), "automatic_grade": False}))


if __name__ == "__main__":
    main()
