"""Read the fresh trial's exact owned cost item and selected reference."""

import hashlib
import json
from pathlib import Path
import sys

ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/equipment")
sys.path[:0] = [str(ROOT), str(ROOT.parent / "shared/tools")]
from inspect_equip_trace import Reader, children
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient

BASE = ROOT / "evidence/cases/eq-cryptarch-sale-001/trial-001"
ELF = Path("/home/nickgregory/d1c/rpcs3-config/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.ca.elf")


def main():
    preparation = json.loads((BASE / "preparation-receipt.json").read_text())
    fixture = preparation["fixture"]
    input_key = int(fixture["item"]["runtime_key_hex"], 16)
    slot = fixture["reference"]["slot"]
    raw = (BASE / "traces/decrypted_bap.jsonl").read_bytes()
    raw = raw[:raw.rfind(b"\n") + 1]
    frames = [json.loads(line) for line in raw.splitlines()]
    assert not any(row.get("direction") == "client_to_server" and row.get("id") == 10
                   and row.get("payload_hex", "").startswith("0385") for row in frames)
    assert hashlib.sha256(ELF.read_bytes()).hexdigest() == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    Reader.u = Reader.uint
    native = NativeSchemaReader(ElfImageClient(ELF, 0x10000))
    items, references = [], []
    for row in frames:
        if row.get("direction") != "server_to_client" or row.get("id") != 123:
            continue
        for parent, parent_key, sequence, flags, token, key, body in children(bytes.fromhex(row["payload_hex"])):
            if not body or token not in (0x0EB6AC38, 0xEB4B8439):
                continue
            if token == 0x0EB6AC38 and key != input_key:
                continue
            if token == 0xEB4B8439 and key != 0x200000000EF35EC8:
                continue
            assert parent == 4 and parent_key == 0x4000000007BAD13F
            reader = Reader(body)
            fields = native.read(reader, 0x80801732 if token == 0x0EB6AC38 else 0x80801743)
            bits = reader.position
            padding = len(body) * 8 - bits
            assert 0 <= padding < 8 and reader.uint(padding) == 0
            entry = {"frame_order": row["frame_order"], "context": row["context"],
                     "key": f"{key:016x}", "token": f"{token:08x}", "sequence": sequence,
                     "bytes": len(body), "native_bits": bits,
                     "sha256": hashlib.sha256(body).hexdigest()}
            if token == 0x0EB6AC38:
                assert fields[0]["value"] == input_key and fields[3]["value"] == 0x87AF
                assert len(body) == 155 and bits == 1238
                items.append((entry, body, fields))
                continue
            root = fields[0].get("value")
            if root is None or root[3].get("value") is None:
                continue
            table = root[3]["value"][1].get("value")
            if table is None:
                continue
            ref = table[slot][0].get("value")
            if ref is None or ref[1]["value"] != input_key:
                continue
            assert ref[0]["value"] == 0x87AF
            assert ref[2]["value"] - 0x80000000 == 1
            assert ref[3]["value"] - 0x80000000 == fixture["reference"]["meta1"]
            assert ref[4]["value"] == 0x80000000
            entry.update(slot=slot, kind=0x87AF, count=1,
                         item_order=ref[3]["value"] - 0x80000000, flags=0)
            references.append((entry, body, fields))
    assert items and references, "Exact owned input/publication is not ready"
    assert len({entry[0]["sha256"] for entry in items}) == 1
    output = BASE / "native-before-decode"
    output.mkdir()
    for name, (entry, body, fields) in (("input-item", items[-1]), ("selected", references[-1])):
        (output / (name + ".body.bin")).write_bytes(body)
        (output / (name + ".native.json")).write_text(json.dumps(fields, indent=2) + "\n")
    result = {"input_items": [x[0] for x in items], "selected_references": [x[0] for x in references],
              "no_purchase_request_yet": True, "all_input_bodies_identical": True,
              "trace_prefix_sha256": hashlib.sha256(raw).hexdigest(), "trace_prefix_bytes": len(raw)}
    (output / "receipt.json").write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps(result, indent=2))


if __name__ == "__main__":
    main()
