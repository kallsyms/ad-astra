"""Decode the complete selected F1 record with the canonical native schema."""
import hashlib
import json
from pathlib import Path


def present(fields, offset):
    matches = [field for field in fields if field["offset"] == offset]
    if len(matches) != 1 or not matches[0]["present"]:
        raise RuntimeError("required native F1 field absent: " + offset)
    return matches[0]["value"]


class RecordDecoder:
    def __init__(self, elf):
        from offline_schema_record import NativeSchemaReader
        from resolve_bap7b_descriptors import ElfImageClient
        elf = Path(elf)
        if hashlib.sha256(elf.read_bytes()).hexdigest() != (
                "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"):
            raise RuntimeError("canonical native decoder ELF changed")
        self.native = NativeSchemaReader(ElfImageClient(elf, 0x10000))
        fixture = json.loads(Path(__file__).with_name("native-decoder-fixture005.json").read_text())
        for row in fixture["records"]:
            decoded = self.decode(row["record"])
            if decoded["attachment"] != row["attachment"] or decoded["selector"] != 6:
                raise RuntimeError("retained original F1 decoder control differs")

    def decode(self, record):
        from verify_bubble_roundtrip import Bits
        if (record["key"], record["variant"], record["index"]) != ("4c63792c", 1, 24):
            raise RuntimeError("written record differs from the exact held squad")
        payload = bytes.fromhex(record["payload_hex"])
        bits = Bits(payload)
        if bits.u(1) or bits.u(1) != 1:
            raise RuntimeError("existing F1 authority without restart required")
        fields = self.native.read(bits, 0x8080071E)
        if bits.u(1) or bits.pos != record["bits"]:
            raise RuntimeError("unexpected sensed body or incomplete F1 decode")
        padding = len(payload) * 8 - bits.pos
        if not 0 <= padding < 8 or bits.u(padding):
            raise RuntimeError("F1 padding differs")
        reference = present(fields, "0")
        return dict(authority=fields, consumed_bits=record["bits"],
                    AIObjective=dict(Registry=present(reference, "0"),
                                     Family=present(reference, "4") - 1,
                                     Index=present(reference, "6") - 0x8000),
                    generation=present(fields, "44"), seed=present(fields, "48"),
                    selector=present(fields, "68") - 1,
                    attachment=present(fields, "6c") - 1)
