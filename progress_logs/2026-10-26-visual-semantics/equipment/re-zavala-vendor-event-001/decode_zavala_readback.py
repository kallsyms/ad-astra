"""Join the ordinary post-commit inventory tooltip to original native records."""

import hashlib
import json
from pathlib import Path
import sqlite3
import sys

ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/equipment")
sys.path[:0] = [str(ROOT), str(ROOT.parent / "shared/tools")]
from inspect_equip_trace import Reader, children
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient

CASE = ROOT / "evidence/cases/eq-zavala-vendor-readback-001/trial-001"
ELF = Path("/home/nickgregory/d1c/rpcs3-config/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.ca.elf")
KEY = 0x60000019D457B346


def main():
    assert hashlib.sha256(ELF.read_bytes()).hexdigest() == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    closed = json.loads((CASE / "closed-readback-receipt001.json").read_text())
    assert closed["both_owned_containers_stopped"] and closed["no_vendor_equip_or_dismantle_request"]
    database = sqlite3.connect("file:" + str(CASE / "final.sqlite") + "?mode=ro&immutable=1", uri=True)
    database.row_factory = sqlite3.Row
    reference = dict(database.execute("SELECT * FROM selected_item_references WHERE runtime_key_hex=?", (f"{KEY:016x}",)).fetchone())
    database.close()
    native = NativeSchemaReader(ElfImageClient(ELF, 0x10000))
    Reader.u = Reader.uint
    output = CASE / "native-persistence-review001"
    output.mkdir()
    records = []
    joined = False
    frames = [json.loads(line) for line in (CASE / "traces/decrypted_bap.jsonl").read_bytes().splitlines()]
    for frame in frames:
        if frame.get("direction") != "server_to_client" or frame.get("id") != 123:
            continue
        for index, child in enumerate(children(bytes.fromhex(frame["payload_hex"]))):
            parent, parent_key, sequence, flags, token, key, body = child
            if not body or not (token == 0x0EB6AC38 and key == KEY or token == 0xEB4B8439 and key == 0x200000000EF35EC8):
                continue
            schema = 0x80801732 if token == 0x0EB6AC38 else 0x80801743
            reader = Reader(body)
            fields = native.read(reader, schema)
            bits = reader.position
            padding = len(body) * 8 - bits
            assert 0 <= padding < 8 and reader.uint(padding) == 0
            stem = f"{frame['frame_order']}-{index}-{token:08x}-{key:016x}"
            (output / (stem + ".body.bin")).write_bytes(body)
            (output / (stem + ".native.json")).write_text(json.dumps(fields, indent=2) + "\n")
            row = {"frame": frame["frame_order"], "child_index": index, "parent": parent,
                   "parent_key": f"{parent_key:016x}", "sequence": sequence, "token": f"{token:08x}",
                   "key": f"{key:016x}", "schema": f"{schema:08x}", "bytes": len(body),
                   "native_bits": bits, "sha256": hashlib.sha256(body).hexdigest()}
            if token == 0x0EB6AC38:
                assert row["sha256"] == "48a01c70caff7c91fdc29b3c8a45ef33333fbd275db99e92642ab915a9886b64"
                assert fields[0]["value"] == KEY and fields[3]["value"] == 33124
            elif len(body) >= 12000:
                value = fields[0]["value"][3]["value"][1]["value"][reference["slot"]][0]["value"]
                assert value[0]["value"] == 33124 and value[1]["value"] == KEY
                assert value[2]["value"] - 0x80000000 == reference["meta0"] == 1
                row["reward_reference"] = reference
                joined = True
            records.append(row)
    assert joined and any(row["token"] == "0eb6ac38" for row in records)
    result = {"status": "Original full native reward body equals the committed action output; full selected membership contains the same owned key.",
              "records": records, "reference": reference, "original_tooltip": "client/018-reward-readback.png",
              "no_repeated_action": True, "limit": "Persistence readback only; no runtime exercise of the fixed C1a cleanup or completed reward UI in the original failing lifetime."}
    (output / "native-readback-receipt.json").write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps({"status": result["status"], "reference": reference, "records": len(records)}))


if __name__ == "__main__":
    main()
