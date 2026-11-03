"""Derive an independent offline arrangement oracle from pristine descriptors."""

import hashlib
import json
from pathlib import Path

from inspect_equip_trace import Reader
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient


ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/equipment")
STAGE = ROOT / "evidence/roster-arrangement-stage001"
ELF = Path("/home/nickgregory/d1c/rpcs3-config/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.ca.elf")
TARGET = 0x60000019D457A789


def plain(value):
    if isinstance(value, dict) and "present" in value:
        return plain(value.get("value")) if value["present"] else None
    if isinstance(value, list):
        return [plain(child) for child in value]
    return value


class ArrangementReader(NativeSchemaReader):
    def __init__(self, client):
        super().__init__(client)
        self.targets = []

    def read(self, reader, handle, count=None, depth=0):
        start = reader.position
        decoded = super().read(reader, handle, count, depth)
        if handle == 0x8080183C and plain(decoded)[0] == TARGET:
            fields, array = self.layout(handle)
            assert array is None
            assert [field.bit_width for field in fields[:4]] == [64, 16, 16, 16]
            assert all(field.has_presence for field in fields[:4])
            offset = start + sum(1 + field.bit_width for field in fields[:3]) + 1
            self.targets.append({"record_start": start, "arrangement_bit_offset": offset,
                                 "plain_record": plain(decoded)})
        return decoded


def main():
    assert hashlib.sha256(ELF.read_bytes()).hexdigest() == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    original = json.loads((STAGE / "original-card.json").read_text())
    body = bytes.fromhex(original["body_hex"])
    assert len(body) == 950
    assert hashlib.sha256(body).hexdigest() == "90c0f56aa9317ec2d7c1df2749c25fd1d7e1d58fd963ce917b04667af8b56fab"
    Reader.u = Reader.uint
    native = ArrangementReader(ElfImageClient(ELF, 0x10000))
    reader = Reader(body)
    baseline = native.read(reader, 0x80801954)
    padding = len(body) * 8 - reader.position
    assert 0 <= padding < 8 and reader.uint(padding) == 0
    assert len(native.targets) == 1
    target = native.targets[0]
    assert target["plain_record"][1:4] == [32979, 32767, 32768 + 197]
    treatment = bytearray(body)
    for offset in range(16):
        bit = target["arrangement_bit_offset"] + offset
        mask = 1 << (7 - bit % 8)
        treatment[bit // 8] &= ~mask
        if (32768 + 780) & (1 << (15 - offset)):
            treatment[bit // 8] |= mask
    # This is an independent prospective test oracle. Live bytes are always
    # constructed by the typed writer, never modified at this bit offset.
    checked = ArrangementReader(ElfImageClient(ELF, 0x10000))
    reader = Reader(treatment)
    alternate = checked.read(reader, 0x80801954)
    assert len(treatment) * 8 - reader.position == padding and reader.uint(padding) == 0
    assert len(checked.targets) == 1
    assert checked.targets[0]["plain_record"][3] == 32768 + 780
    a, b = plain(baseline), plain(alternate)
    assert a[4][6][3][0][3] == 32768 + 197
    assert b[4][6][3][0][3] == 32768 + 780
    a[4][6][3][0][3] = b[4][6][3][0][3]
    assert a == b, "more than one native field changed"
    changed = [bit for bit in range(len(body) * 8)
               if (body[bit // 8] ^ treatment[bit // 8]) & (1 << (7 - bit % 8))]
    result = {"purpose": "Independent offline native oracle; not a live byte patch.",
              "schema": "80801954", "native_bits": len(body) * 8 - padding,
              "pristine_elf_sha256": hashlib.sha256(ELF.read_bytes()).hexdigest(),
              "target": target, "changed_bits": changed,
              "field_path": "/4/6/3/0/3",
              "A": {"value": 197, "body_hex": body.hex(), "sha256": hashlib.sha256(body).hexdigest()},
              "B": {"value": 780, "body_hex": treatment.hex(), "sha256": hashlib.sha256(treatment).hexdigest()},
              "A2": {"value": 197, "body_hex": body.hex(), "sha256": hashlib.sha256(body).hexdigest()}}
    for name, decoded in (("A", baseline), ("B", alternate)):
        (STAGE / ("oracle-" + name + ".native.json")).write_text(json.dumps(decoded, indent=2) + "\n")
    (STAGE / "native-oracle.json").write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps({key: value for key, value in result.items() if key not in ("A", "B", "A2")}, indent=2))
    print("B SHA", result["B"]["sha256"])


if __name__ == "__main__":
    main()
