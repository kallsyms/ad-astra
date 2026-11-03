"""Whole F4 authority decode using original native descriptors, not Go output."""
import hashlib
import json
from pathlib import Path
import struct


def dynamic_fields(value):
    found = []
    if isinstance(value, dict):
        if value.get("handle") == "8080279a":
            found.append(value)
        for child in value.values():
            found.extend(dynamic_fields(child))
    elif isinstance(value, list):
        for child in value:
            found.extend(dynamic_fields(child))
    return found


class RecordDecoder:
    def __init__(self, path):
        from offline_schema_record import NativeSchemaReader
        from resolve_bap7b_descriptors import ElfImageClient
        path = Path(path)
        if hashlib.sha256(path.read_bytes()).hexdigest() != (
                "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"):
            raise RuntimeError("canonical decoder ELF changed")
        self.native = NativeSchemaReader(ElfImageClient(path, 0x10000))
        fixture = json.loads(Path(__file__).with_name("native-decoder-fixture009.json").read_text())
        for row in fixture["records"]:
            if self.authority(row["record"])["channels"] != row["channels"]:
                raise RuntimeError("retained actual F4 native decoder fixture differs")

    def authority(self, record):
        from verify_bubble_roundtrip import Bits
        payload = bytes.fromhex(record["payload_hex"])
        bits = Bits(payload)
        if bits.u(1) != 0 or bits.u(1) != 1:
            raise RuntimeError("existing F4 authority without restart required")
        fields = self.native.read(bits, 0x808007D9)
        if bits.u(1) or bits.pos != record["bits"]:
            raise RuntimeError("unexpected sensed body or incomplete F4 decode")
        padding = len(payload) * 8 - bits.pos
        if not 0 <= padding < 8 or bits.u(padding):
            raise RuntimeError("F4 padding differs")
        arguments = dynamic_fields(fields)
        if len(arguments) != 1:
            raise RuntimeError("exactly one source-qualified device argument required")
        raw = arguments[0]["fields"]
        if len(raw) != 9 or not all(row["present"] for row in raw):
            raise RuntimeError("device argument scalar presence/shape differs")
        values = [row["value"] for row in raw]
        channels = [dict(revision=values[i] - 0x80000000,
                         immediate_revision=values[i + 1] - 0x80000000,
                         target=struct.unpack(">f", values[i + 2].to_bytes(4, "big"))[0])
                    for i in (0, 3, 6)]
        return dict(channels=channels, authority=fields, consumed_bits=record["bits"])

    def decode(self, record):
        if (record["key"], record["variant"], record["index"]) != ("9d6d5f70", 4, 46):
            raise RuntimeError("written F4 is not the exact held car-b top door")
        return self.authority(record)
