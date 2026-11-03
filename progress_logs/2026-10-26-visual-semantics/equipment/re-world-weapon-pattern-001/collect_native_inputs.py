"""Qualify complete original World/item publications and the ordinary Lair launch."""

import argparse
import hashlib
import json
from pathlib import Path

from analyze_bap_activity_launches import parse_proto_fields, bytes_field, varint_field
from inspect_equip_trace import Reader, children
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient

from decode_whole_outputs import EXPECTED, ELF, decode


ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/equipment")
CHARACTER = 0x200000000EF35EC8
ITEM = 0x60000019D4484597
LAIR_SELECTOR = "08d0e0f7df0f1087ba8ba80f"


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--phase", choices=("A", "B", "A2"), required=True)
    parser.add_argument("--final", action="store_true")
    args = parser.parse_args()
    case = ROOT / "evidence/cases/eq-world-weapon-pattern-001" / args.phase
    output = case / ("native-final" if args.final else "native-initial")
    assert not output.exists()
    assert hashlib.sha256(ELF.read_bytes()).hexdigest() == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    raw = (case / "traces/decrypted_bap.jsonl").read_bytes()
    raw = raw[:raw.rfind(b"\n") + 1]
    frames = [json.loads(line) for line in raw.splitlines()]
    Reader.u = Reader.uint
    native = NativeSchemaReader(ElfImageClient(ELF, 0x10000))
    worlds, items, related, selections = [], [], [], []
    expected_item = (ROOT / "evidence/world-weapon-pattern-focused001/typed-outputs/A.item.bin").read_bytes()
    for frame in frames:
        payload = bytes.fromhex(frame.get("payload_hex", ""))
        if frame.get("direction") == "client_to_server" and frame.get("id") == 0x2A:
            fields = parse_proto_fields(payload)
            subtype, selector = varint_field(fields, 2), bytes_field(fields, 11)
            if subtype and subtype.value == 4 and selector and selector.body:
                selections.append({"frame_order": frame["frame_order"], "selector_hex": selector.body.hex()})
        if frame.get("direction") != "server_to_client" or frame.get("id") != 123:
            continue
        for parent, parent_key, sequence, flags, token, key, body in children(payload):
            if key not in (CHARACTER, ITEM):
                continue
            header = {"frame_order": frame["frame_order"], "parent_type": parent,
                      "parent_key": f"{parent_key:016x}", "sequence": sequence,
                      "flags": flags, "token": f"{token:08x}", "key": f"{key:016x}",
                      "bytes": len(body), "sha256": hashlib.sha256(body).hexdigest()}
            if parent == 0 and token == 0x30D274D2 and key == CHARACTER:
                decoded = decode(native, body, 0x808017FD)
                full = header["sha256"] == EXPECTED[args.phase]
                build = decoded["native_fields"][3]
                pattern = None
                if build["present"] and build["value"][6]["present"]:
                    primary = build["value"][6]["value"][6][0]
                    if primary["present"]:
                        record = primary["value"]
                        if record[0]["present"]:
                            assert record[0]["value"] == ITEM
                        if record[1]["present"]:
                            assert record[1]["value"] == 0x8E17
                        if record[2]["present"]:
                            pattern = record[2]["value"] - 32768
                            assert pattern == (8 if args.phase == "B" else 5), "World pattern overwrite"
                        if record[3]["present"]:
                            assert record[3]["value"] == 32768 + 2339
                if len(body) == 1616:
                    assert full, "unexpected complete World input"
                worlds.append(dict(header, complete_pinned_body=full,
                                   observed_pattern=pattern, body_hex=body.hex(), decoded=decoded))
            elif token == 0x0EB6AC38 and key == ITEM:
                decoded = decode(native, body, 0x80801732)
                assert body == expected_item, "held Marshal item body changed"
                items.append(dict(header, body_hex=body.hex(), decoded=decoded))
            else:
                related.append(dict(header, body_hex=body.hex()))
    assert worlds and any(row["complete_pinned_body"] for row in worlds)
    assert items and selections and selections[-1]["selector_hex"] == LAIR_SELECTOR
    output.mkdir()
    for label, rows in (("world", worlds), ("item", items)):
        for index, row in enumerate(rows):
            stem = label + "-" + str(row["frame_order"]) + "-" + str(index)
            (output / (stem + ".body.bin")).write_bytes(bytes.fromhex(row["body_hex"]))
    result = {"phase": args.phase, "expected_pattern": 8 if args.phase == "B" else 5,
              "trace_prefix_sha256": hashlib.sha256(raw).hexdigest(), "trace_prefix_bytes": len(raw),
              "World": worlds, "Marshal_item": items, "related_original_rows": related,
              "ordinary_launches": selections,
              "scope": "Full original native inputs and ordinary Lair selector; not a firing result or delivery claim from the builder journal."}
    (output / "receipt.json").write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps({"phase": args.phase, "world_rows": len(worlds), "item_rows": len(items),
                      "full_world_frames": [row["frame_order"] for row in worlds if row["complete_pinned_body"]],
                      "item_sha256": hashlib.sha256(expected_item).hexdigest(),
                      "launch": selections[-1]}, indent=2))


if __name__ == "__main__":
    main()
