#!/usr/bin/env python3
"""Decode the actual General Take's membership publications and completion."""
import hashlib
import importlib.util
import json
from pathlib import Path
import sys

OWN = Path(__file__).resolve().parent
REPO = OWN.parents[3]
sys.path.insert(0, str(REPO / "tools"))
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient

spec = importlib.util.spec_from_file_location("privacy", OWN.parent / "privacy-review001/decode_retained_privacy.py")
privacy = importlib.util.module_from_spec(spec)
spec.loader.exec_module(privacy)


def digest(data):
    return hashlib.sha256(data).hexdigest()


def main():
    path = REPO / ".d1/runlogs/publicslots001/session005/trace-general005.jsonl"
    rows = [json.loads(line) for line in path.read_text().splitlines()]
    elf = ElfImageClient(REPO / ".d1/ps3-capture/EBOOT.1.24.ca.elf", 0x10000)
    assert digest(elf.data) == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    decoder = NativeSchemaReader(elf)
    plans = {0xeb4b8439: (0x80801714, 3, 320, 0, 0x200000000ef35ec8),
             0xb5df2907: (0x808018c7, 6, 326, 128, 0x4000000007bad13f)}
    before, after = {}, {}
    for row in rows:
        order = row.get("frame_order", 0)
        if row.get("conn_index") != 0 or row.get("id") != 0x7b or order >= 1251:
            continue
        parents = privacy.parse_bap7b_payload(row, bytes.fromhex(row["payload_hex"]))
        for parent in parents:
            for child in parent.children:
                if child.token not in plans or not child.payload:
                    continue
                schema, field, length, index, key = plans[child.token]
                assert parent.parent_type == 4 and parent.parent_key == 0x4000000007bad13f
                assert child.key == key
                reader = privacy.Reader(child.payload)
                fields = decoder.read(reader, schema)
                if not fields[field]["present"] or not fields[field]["value"][1]["present"]:
                    continue
                refs = fields[field]["value"][1]["value"]
                assert len(refs) == length
                values = [value["value"] for value in refs[index][0]["value"]]
                consumed = reader.nbit
                padding = len(child.payload) * 8 - consumed
                assert 0 <= padding <= 7 and reader.read_uint(padding) == 0
                record = {"frame": order, "timestamp": row["frame_ts"], "context": row["context"],
                          "parent_type": parent.parent_type, "parent_key": f"{parent.parent_key:016x}",
                          "sequence": parent.sequence, "parent_flags": parent.flags,
                          "token": f"{child.token:08x}", "key": f"{key:016x}", "schema": f"{schema:08x}",
                          "body_bytes": len(child.payload), "sha256": digest(child.payload),
                          "consumed_bits": consumed, "zero_padding_bits": padding,
                          "array_length": length, "index": index, "five_reference_fields": values}
                (before if order < 1246 else after)[child.token] = record
    empty = [32767, 0, 0x80000000, 0x80000000, 0x80000000]
    assert before[0xeb4b8439]["five_reference_fields"] == empty
    assert before[0xb5df2907]["five_reference_fields"] == [34372, 0x6000001ad457b332, 0x80000001, 0x80000081, 0x80000000]
    assert after[0xeb4b8439]["five_reference_fields"] == [34372, 0x6000001ad457b332, 0x80000001, 0x80000025, 0x80000000]
    assert after[0xb5df2907]["five_reference_fields"] == empty
    request = next(row for row in rows if row.get("conn_index") == 0 and row["frame_order"] == 1246)
    response = next(row for row in rows if row.get("conn_index") == 0 and row["frame_order"] == 1251)
    assert request["payload_hex"] == "01959a976000001ad457b33286448000000100"
    assert response["payload_hex"] == "00c8019518000005c0" and request["context"] == response["context"] == 284
    reader = privacy.Reader(bytes.fromhex(response["payload_hex"]))
    assert [reader.read_uint(n) for n in [16, 16, 4, 32, 4]] == [200, 0x195, 1, 0x8000005c, 0]
    originals = json.loads((OWN / "runtime005-originals.json").read_text())
    result = {"id": "general-take-native-proof005", "status": "root_review_requested",
              "native_pid": 61, "main_connection": 0, "request_frame": 1246, "response_frame": 1251,
              "context": 284, "request": request["payload_hex"], "success": response["payload_hex"],
              "decoded_completion": {"status": 200, "token": 405, "result": 0, "generated_status_sequence": 92, "zero_padding_bits": 4},
              "before": list(before.values()), "publication_before_success": list(after.values()),
              "originals": [row for row in originals if Path(row["path"]).name.startswith(("072-", "073-", "074-", "077-"))],
              "database_receipts": ["general-before005.json", "general-take005.json"],
              "observed": "One ordinary Take moved Weapon Parts count1 from General Vault to the selected character Materials drawer; acquired-item notice and tile disappearance observed.",
              "limits": ["Immediate Vault counter/tooltip remained cached at1/72; no refreshed counter claim", "Single owned material stack; no general selector or unrelated item behavior claim", "Store9a85 remained unsupported in this serving build and is recorded separately"],
              "trace_snapshot": {"path": str(path.relative_to(REPO)), "bytes": path.stat().st_size, "sha256": digest(path.read_bytes())}}
    output = OWN / "general-take-native-proof005.json"
    output.write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps({"path": str(output.relative_to(REPO)), "sha256": digest(output.read_bytes()),
                      "before_frames": [x["frame"] for x in before.values()], "after_frames": [x["frame"] for x in after.values()]}))


if __name__ == "__main__":
    main()
