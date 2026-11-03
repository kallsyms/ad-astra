"""Independently decode complete typed World/item outputs before deployment."""

import argparse
import hashlib
import json
from pathlib import Path

from inspect_equip_trace import Reader
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient


ELF = Path("/home/nickgregory/d1c/rpcs3-config/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.ca.elf")
EXPECTED = {
    "A": "9fb7649c6dcda3df7a51d27c8e7ae83a93af43b9d1d8791bc3dc00607128d4a9",
    "B": "6ed46dfd6b38c001d3941a7dfb56180be6b04c4b912d62b920354ff7a0424b78",
    "A2": "9fb7649c6dcda3df7a51d27c8e7ae83a93af43b9d1d8791bc3dc00607128d4a9",
}


def plain(value):
    if isinstance(value, dict) and "present" in value:
        return plain(value.get("value")) if value["present"] else None
    if isinstance(value, list):
        return [plain(child) for child in value]
    return value


def differences(a, b, path=""):
    if type(a) is not type(b):
        return [{"path": path, "before": a, "after": b}]
    if isinstance(a, list) and len(a) == len(b):
        return [row for i, (left, right) in enumerate(zip(a, b))
                for row in differences(left, right, path + "/" + str(i))]
    return [] if a == b else [{"path": path, "before": a, "after": b}]


def decode(native, body, schema):
    reader = Reader(body)
    fields = native.read(reader, schema)
    bits = reader.position
    padding = len(body)*8 - bits
    assert 0 <= padding < 8 and reader.uint(padding) == 0
    return {"schema": f"{schema:08x}", "bytes": len(body), "native_bits": bits,
            "sha256": hashlib.sha256(body).hexdigest(), "native_fields": fields,
            "plain": plain(fields)}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("directory", type=Path)
    args = parser.parse_args()
    assert hashlib.sha256(ELF.read_bytes()).hexdigest() == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    Reader.u = Reader.uint
    native = NativeSchemaReader(ElfImageClient(ELF, 0x10000))
    phases = {}
    for leg, expected in EXPECTED.items():
        world = decode(native, (args.directory / (leg + ".world.bin")).read_bytes(), 0x808017FD)
        item = decode(native, (args.directory / (leg + ".item.bin")).read_bytes(), 0x80801732)
        assert world["sha256"] == expected and world["bytes"] == 1616 and world["native_bits"] == 12927
        assert item["bytes"] == 155 and item["native_bits"] == 1238
        assert item["plain"][0] == 0x60000019D4484597
        phases[leg] = {"world": world, "item": item}
        (args.directory / (leg + ".native.json")).write_text(json.dumps(phases[leg], indent=2) + "\n")
    a, b, a2 = (phases[leg] for leg in EXPECTED)
    delta = differences(a["world"]["plain"], b["world"]["plain"])
    assert delta == [{"path": "/3/6/6/0/2", "before": 32773, "after": 32776}], delta
    assert a["world"] == a2["world"] and a["item"] == b["item"] == a2["item"]
    result = {"status": "Complete native World sole pattern5/8/5 with exact restoration; complete item body held.",
              "pristine_elf_sha256": hashlib.sha256(ELF.read_bytes()).hexdigest(),
              "native_delta": delta, "phases": phases,
              "limit": "Offline typed construction only; no delivery, application or firing result."}
    with (args.directory / "independent-output-receipt.json").open("x") as stream:
        json.dump(result, stream, indent=2)
        stream.write("\n")
    print(json.dumps({"status": result["status"], "native_delta": delta,
                      "item_sha256": a["item"]["sha256"]}, indent=2))


if __name__ == "__main__":
    main()
