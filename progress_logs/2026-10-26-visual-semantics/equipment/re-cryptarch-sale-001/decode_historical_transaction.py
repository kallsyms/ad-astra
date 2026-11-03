"""Decode the exact closed October 4 ordinary Cryptarch exchange."""

import hashlib
import json
from pathlib import Path
import sys


ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/equipment")
sys.path[:0] = [str(ROOT), str(ROOT.parent / "shared/tools")]
from inspect_equip_trace import Reader, children
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient

BASE = ROOT / "evidence/cryptarch-sale-history001"
TRACE = BASE / "server/native-gameplay-20261004-world-traces/decrypted_bap.jsonl"
ELF = Path("/home/nickgregory/d1c/rpcs3-config/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.ca.elf")
CONSUMED = 0x60000019D757B330
GRANTED = 0x60000019D757B331
CHARACTER = 0x2000000011F35EC8


def digest(data):
    return hashlib.sha256(data).hexdigest()


def matching_paths(value, target, path=""):
    if isinstance(value, dict):
        return [p for key, child in value.items()
                for p in matching_paths(child, target, path + "/" + key)]
    if isinstance(value, list):
        return [p for index, child in enumerate(value)
                for p in matching_paths(child, target, path + "/" + str(index))]
    return [path] if value == target else []


def main():
    raw = TRACE.read_bytes()
    assert digest(raw) == "261559334062ab7613ce65307bad33bdaffee81ff349f5d3c478ee0d4bbbc6d7"
    assert digest(ELF.read_bytes()) == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    rows = [json.loads(line) for line in raw.splitlines()]
    request = next(row for row in rows if row.get("frame_order") == 464)
    completion = next(row for row in rows if row.get("frame_order") == 466)
    assert request["direction"] == "client_to_server" and request["id"] == 10
    assert request["context"] == completion["context"] == 93
    assert request["payload_hex"] == "0385918071800000003561636900"
    assert completion["direction"] == "server_to_client" and completion["id"] == 11
    assert completion["payload_hex"] == "00c803851800000000"
    Reader.u = Reader.uint
    native = NativeSchemaReader(ElfImageClient(ELF, 0x10000))
    output = BASE / "native-originals"
    output.mkdir()
    extracted = []
    tombstones = []
    for row in rows:
        if row.get("frame_order") not in (19, 465):
            continue
        assert row["id"] == 123 and row["direction"] == "server_to_client"
        for parent, parent_key, sequence, flags, token, key, body in children(bytes.fromhex(row["payload_hex"])):
            if key not in (CONSUMED, GRANTED, CHARACTER):
                continue
            if token not in (0x0EB6AC38, 0xEB4B8439):
                continue
            entry = {"frame_order": row["frame_order"], "context": row["context"],
                     "parent": parent, "parent_key": f"{parent_key:016x}",
                     "sequence": sequence, "flags": flags, "token": f"{token:08x}",
                     "key": f"{key:016x}", "bytes": len(body), "sha256": digest(body)}
            if not body:
                assert row["frame_order"] == 465 and key == CONSUMED
                tombstones.append(entry)
                continue
            schema = 0x80801732 if token == 0x0EB6AC38 else 0x80801743
            reader = Reader(body)
            fields = native.read(reader, schema)
            bits = reader.position
            padding = len(body) * 8 - bits
            assert 0 <= padding < 8 and reader.uint(padding) == 0
            entry.update(schema=f"{schema:08x}", native_bits=bits,
                         consumed_key_paths=matching_paths(fields, CONSUMED),
                         granted_key_paths=matching_paths(fields, GRANTED))
            stem = str(row["frame_order"]) + "-" + f"{token:08x}-{key:016x}"
            (output / (stem + ".body.bin")).write_bytes(body)
            (output / (stem + ".native.json")).write_text(json.dumps(fields, indent=2) + "\n")
            extracted.append(entry)
    assert len(tombstones) == 1
    assert len(extracted) == 4, extracted
    result = {"trace_sha256": digest(raw), "trace_bytes": len(raw),
              "request": request, "completion": completion,
              "native_originals": extracted, "consumed_tombstone": tombstones,
              "limit": "Original packet/native identity evidence only. Original visual frames and historical DB/provenance are separately qualified; no current-runtime or isolated selector causality is inferred."}
    with (BASE / "native-transaction-receipt.json").open("x") as stream:
        json.dump(result, stream, indent=2)
        stream.write("\n")
    print(json.dumps(result, indent=2))


if __name__ == "__main__":
    main()
