"""Reuse the accepted096 pristine-metadata F2 decoder before and during a run."""
import hashlib
import json
from pathlib import Path


def field(fields, offset):
    result = next(row for row in fields if row["offset"] == offset)
    if not result["present"]:
        raise RuntimeError("required F2 field is absent: " + offset)
    return result["value"]


class RecordDecoder:
    def __init__(self, elf):
        from offline_schema_record import NativeSchemaReader
        from resolve_bap7b_descriptors import ElfImageClient
        path = Path(elf)
        if hashlib.sha256(path.read_bytes()).hexdigest() != (
                "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"):
            raise RuntimeError("pristine native decoder ELF differs")
        self.native = NativeSchemaReader(ElfImageClient(path, 0x10000))
        # Resolve and validate all used descriptors before capture. The
        # queued delta may omit Generation even though re-encoding the
        # retained committed state includes it; whole-record equality is wrong.
        fixture = json.loads(Path(__file__).with_name("native-decoder-fixture118.json").read_text())
        for row in fixture["records"]:
            decoded = self.decode(row["record"])
            if decoded["marker"] != row["marker"] or decoded["vector_words"] != row["vector_words"]:
                raise RuntimeError("retained native decoder fixture differs")

    def decode(self, record):
        from verify_bubble_roundtrip import Bits
        if (record.get("key"), record.get("variant"), record.get("index")) != ("d420fc29", 2, 56):
            raise RuntimeError("written record is not the exact held F2 controller")
        payload = bytes.fromhex(record["payload_hex"])
        bits = Bits(payload)
        if bits.u(1) != 0 or bits.u(1) != 1:
            raise RuntimeError("expected held F2 authority without restart")
        authority = self.native.read(bits, 0x80800868)
        if bits.u(1) != 0 or bits.pos != record["bits"]:
            raise RuntimeError("F2 sense or native payload boundary differs")
        padding = len(payload) * 8 - bits.pos
        if not 0 <= padding < 8 or bits.u(padding) != 0:
            raise RuntimeError("F2 payload padding differs")
        route = field(authority, "2c")
        marker = field(route, "0")
        arguments = field(route, "30")
        if field(arguments, "0") != 1:
            raise RuntimeError("expected the sole named actor argument")
        argument = field(field(arguments, "4")[0], "14")
        if field(argument, "0") != 0xED8750E2:
            raise RuntimeError("written argument name differs")
        vector = [field(word, "4") for word in field(argument, "4")]
        if not 0 < marker <= 0x7FFFFFFF or len(vector) != 4:
            raise RuntimeError("written route marker/vector shape differs")
        return dict(marker=marker, vector_words=vector, native_authority=authority)
