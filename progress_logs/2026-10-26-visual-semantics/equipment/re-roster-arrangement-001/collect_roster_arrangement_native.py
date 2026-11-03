"""Qualify the original roster response and retain all native child bodies."""

import argparse
import hashlib
import json
from pathlib import Path
import sys

ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/equipment")
sys.path.insert(0, str(ROOT / "evidence/roster-arrangement-stage001"))
from decode_roster_arrangement_outputs import decode, EXPECTED, TARGET, ELF
from inspect_equip_trace import Reader, children
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--phase", choices=("A", "B", "A2"), required=True)
    parser.add_argument("--final", action="store_true")
    args = parser.parse_args()
    case = ROOT / "evidence/cases/eq-roster-arrangement-001" / args.phase
    output = case / ("native-final" if args.final else "native-initial")
    assert not output.exists()
    raw = (case / "traces/decrypted_bap.jsonl").read_bytes()
    raw = raw[:raw.rfind(b"\n") + 1]
    frames = [json.loads(line) for line in raw.splitlines()]
    responses = [frame for frame in frames if frame.get("direction") == "server_to_client"
                 and frame.get("id") == 11 and frame.get("payload_hex", "").startswith("00c800ce")]
    assert len(responses) == 1
    frame = responses[0]
    assert hashlib.sha256(ELF.read_bytes()).hexdigest() == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    Reader.u = Reader.uint
    native = NativeSchemaReader(ElfImageClient(ELF, 0x10000))
    records = decode(bytes.fromhex(frame["payload_hex"]), native)
    card = next(row for row in records if int(row["key"], 16) == TARGET)
    assert card["sha256"] == EXPECTED[args.phase] and card["bytes"] == 950 and card["native_bits"] == 7595
    equipment = card["native_fields"][4]["value"][6]["value"][3][0]["value"]
    assert equipment[0]["value"] == 0x60000019D457A789
    assert equipment[1]["value"] == 32979 and equipment[2]["value"] == 32767
    value = equipment[3]["value"] - 32768
    assert value == (780 if args.phase == "B" else 197)
    ordinary = []
    for row in frames:
        if row.get("direction") != "server_to_client" or row.get("id") != 123:
            continue
        for parent, parent_key, sequence, flags, token, key, body in children(bytes.fromhex(row["payload_hex"])):
            ordinary.append({"frame_order": row["frame_order"], "parent_type": parent,
                             "parent_key": f"{parent_key:016x}", "token": f"{token:08x}",
                             "key": f"{key:016x}", "bytes": len(body),
                             "sha256": hashlib.sha256(body).hexdigest()})
            if token == 0x7D473C17 and key == TARGET:
                assert hashlib.sha256(body).hexdigest() == EXPECTED[args.phase], "later target card overwrite"
    output.mkdir()
    for record in records:
        stem = record["token"] + "-" + record["key"]
        (output / (stem + ".body.bin")).write_bytes(bytes.fromhex(record["body_hex"]))
        (output / (stem + ".native.json")).write_text(json.dumps(record["native_fields"], indent=2) + "\n")
    result = {"phase": args.phase, "native_value": value, "original_frame": frame,
              "trace_prefix_sha256": hashlib.sha256(raw).hexdigest(), "trace_prefix_bytes": len(raw),
              "records": records, "ordinary_resource_rows": ordinary,
              "scope": "Original native response, complete consumption/padding and held context. Client visible application remains a separate screenshot observation."}
    (output / "receipt.json").write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps({"phase": args.phase, "frame_order": frame["frame_order"], "value": value,
                      "card_sha256": card["sha256"], "ordinary_rows": len(ordinary)}, indent=2))


if __name__ == "__main__":
    main()
