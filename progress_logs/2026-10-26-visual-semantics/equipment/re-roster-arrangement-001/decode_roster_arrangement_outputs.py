"""Independently decode complete emitted roster envelopes with native schemas."""

import argparse
import hashlib
import json
from pathlib import Path

from inspect_equip_trace import Reader, children
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient


ELF = Path("/home/nickgregory/d1c/rpcs3-config/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.ca.elf")
TARGET = 0x200000000EF35EC8
EXPECTED = {"A": "90c0f56aa9317ec2d7c1df2749c25fd1d7e1d58fd963ce917b04667af8b56fab",
            "B": "061fab0a5b1e298c05df45469ea92896a3ef69035bdfd7bf12044d33864080fd",
            "A2": "90c0f56aa9317ec2d7c1df2749c25fd1d7e1d58fd963ce917b04667af8b56fab"}


def differences(left, right, path=""):
    if type(left) is not type(right):
        return [{"path": path, "before": left, "after": right}]
    if isinstance(left, dict):
        return [row for key in sorted(left.keys() | right.keys())
                for row in differences(left.get(key), right.get(key), path + "/" + key)]
    if isinstance(left, list) and len(left) == len(right):
        return [row for index, (a, b) in enumerate(zip(left, right))
                for row in differences(a, b, path + "/" + str(index))]
    return [] if left == right else [{"path": path, "before": left, "after": right}]


def generated_resource(payload):
    reader = Reader(payload)
    assert reader.uint(16) == 200 and reader.uint(16) == 0xCE and reader.uint(5) == 3
    count = reader.uint(16)
    resource = bytes(reader.uint(8) for _ in range(count))
    assert reader.uint(3) == 0 and reader.position == len(payload) * 8
    return resource


def decode(payload, native):
    records = []
    for parent, parent_key, sequence, flags, token, key, body in children(generated_resource(payload)):
        schema = {0x7D473C17: 0x80801954, 0xA2AC2C74: 0x80801951}[token]
        reader = Reader(body)
        fields = native.read(reader, schema)
        bits = reader.position
        padding = len(body) * 8 - bits
        assert 0 <= padding < 8 and reader.uint(padding) == 0
        records.append({"parent_type": parent, "parent_key": f"{parent_key:016x}",
                        "sequence": sequence, "flags": flags, "token": f"{token:08x}",
                        "key": f"{key:016x}", "bytes": len(body), "native_bits": bits,
                        "sha256": hashlib.sha256(body).hexdigest(), "body_hex": body.hex(),
                        "native_fields": fields})
    return records


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("directory", type=Path)
    args = parser.parse_args()
    assert hashlib.sha256(ELF.read_bytes()).hexdigest() == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    Reader.u = Reader.uint
    native = NativeSchemaReader(ElfImageClient(ELF, 0x10000))
    phases = {}
    for phase in EXPECTED:
        payload = (args.directory / (phase + ".payload.bin")).read_bytes()
        records = decode(payload, native)
        card = next(row for row in records if int(row["key"], 16) == TARGET)
        assert card["sha256"] == EXPECTED[phase] and card["bytes"] == 950 and card["native_bits"] == 7595
        phases[phase] = {"payload_sha256": hashlib.sha256(payload).hexdigest(), "records": records}
        (args.directory / (phase + ".native.json")).write_text(json.dumps(records, indent=2) + "\n")
    a, b, a2 = (phases[phase]["records"] for phase in EXPECTED)
    assert len(a) == len(b) == len(a2) and a == a2
    delta = differences(a, b)
    field_changes = [row for row in delta if "/native_fields/" in row["path"]]
    assert field_changes == [{"path": "/1/native_fields/4/value/6/value/3/0/value/3/value",
                              "before": 32768 + 197, "after": 32768 + 780}], field_changes
    assert a[0] == b[0], "non-target account card changed"
    result = {"status": "Complete typed envelopes independently decoded; sole chest arrangement changes and all A2 records exactly restore.",
              "pristine_elf_sha256": hashlib.sha256(ELF.read_bytes()).hexdigest(),
              "field_changes": field_changes, "phases": phases,
              "limit": "Offline writer validation only; no client application or visible effect yet."}
    with (args.directory / "independent-output-receipt.json").open("x") as stream:
        json.dump(result, stream, indent=2)
        stream.write("\n")
    print(json.dumps({"status": result["status"], "field_changes": field_changes}, indent=2))


if __name__ == "__main__":
    main()
