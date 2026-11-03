"""Derive an offline roster stat0 oracle from pristine native descriptors."""

import hashlib
import json
from pathlib import Path

from inspect_equip_trace import Reader
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient


ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/equipment")
STAGE = ROOT / "evidence/roster-light-stage001"
ELF = Path("/home/nickgregory/d1c/rpcs3-config/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.ca.elf")


def plain(value):
    if isinstance(value, dict) and "present" in value:
        return plain(value.get("value")) if value["present"] else None
    if isinstance(value, list):
        return [plain(child) for child in value]
    return value


class StatReader(NativeSchemaReader):
    def __init__(self, client):
        super().__init__(client)
        self.stat_values = []

    def read(self, reader, handle, count=None, depth=0):
        start = reader.position
        decoded = super().read(reader, handle, count, depth)
        if handle == 0x808017E3:
            fields, array = self.layout(handle)
            assert array is None and len(fields) == 2
            assert fields[0].bit_width == 8 and fields[1].bit_width == 32
            assert fields[0].has_presence and fields[1].has_presence
            value = plain(decoded)
            self.stat_values.append({"index_encoded": value[0], "value_encoded": value[1],
                                     "value_bit_offset": start + 1 + 8 + 1})
        return decoded


def main():
    assert hashlib.sha256(ELF.read_bytes()).hexdigest() == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    original = json.loads((STAGE / "original-card.json").read_text())
    body = bytes.fromhex(original["body_hex"])
    assert len(body) == 950 and hashlib.sha256(body).hexdigest() == "90c0f56aa9317ec2d7c1df2749c25fd1d7e1d58fd963ce917b04667af8b56fab"
    Reader.u = Reader.uint
    native = StatReader(ElfImageClient(ELF, 0x10000))
    reader = Reader(body)
    baseline = native.read(reader, 0x80801954)
    padding = len(body) * 8 - reader.position
    assert 0 <= padding < 8 and reader.uint(padding) == 0
    targets = [row for row in native.stat_values if row["index_encoded"] == 128]
    assert len(targets) == 1 and targets[0]["value_encoded"] == 0x80000001
    target = targets[0]
    treatment = bytearray(body)
    for offset in range(32):
        bit = target["value_bit_offset"] + offset
        mask = 1 << (7 - bit % 8)
        treatment[bit // 8] &= ~mask
        if 0x8000002A & (1 << (31 - offset)):
            treatment[bit // 8] |= mask
    # This edit constructs only an independent offline oracle. The private
    # response must be constructed by the ordinary typed writer and match it.
    checked = StatReader(ElfImageClient(ELF, 0x10000))
    reader = Reader(treatment)
    alternate = checked.read(reader, 0x80801954)
    assert len(treatment) * 8 - reader.position == padding and reader.uint(padding) == 0
    assert [row["value_encoded"] for row in checked.stat_values if row["index_encoded"] == 128] == [0x8000002A]
    result = {"purpose": "Offline independent native oracle; never a runtime byte patch.",
              "source_card_sha256": hashlib.sha256(body).hexdigest(),
              "pristine_elf_sha256": hashlib.sha256(ELF.read_bytes()).hexdigest(),
              "schema": "80801954", "native_bits": len(body) * 8 - padding,
              "target": target, "stat_records": native.stat_values,
              "A": {"value": 1, "body_hex": body.hex(), "sha256": hashlib.sha256(body).hexdigest()},
              "B": {"value": 42, "body_hex": treatment.hex(), "sha256": hashlib.sha256(treatment).hexdigest()},
              "A2": {"value": 1, "body_hex": body.hex(), "sha256": hashlib.sha256(body).hexdigest()}}
    for name, decoded in (("A", baseline), ("B", alternate)):
        (STAGE / ("oracle-" + name + ".native.json")).write_text(json.dumps(decoded, indent=2) + "\n")
    (STAGE / "native-oracle.json").write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps({key: value for key, value in result.items() if key not in ("A", "B", "A2", "stat_records")}, indent=2))
    print("B SHA", result["B"]["sha256"])


if __name__ == "__main__":
    main()
