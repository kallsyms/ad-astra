"""Complete native Source70 authority decoder and original whole-writer join."""
import hashlib
from pathlib import Path

from analyze_story_sensors import sensor_records
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient
from verify_bubble_roundtrip import Bits
from call_support009 import json_lines


def field(rows, offset):
    row, = [row for row in rows if row["offset"] == offset and row["present"]]
    return row["value"]


class RecordDecoder:
    def __init__(self, elf):
        elf = Path(elf)
        if hashlib.sha256(elf.read_bytes()).hexdigest() != "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8":
            raise RuntimeError("exact canonical native ELF required")
        self.native = NativeSchemaReader(ElfImageClient(elf, 0x10000))

    def decode(self, record, step):
        if (record["key"], record["variant"], record["index"]) != ("cbf226c5", 4, 1):
            raise RuntimeError("whole writer selected another resource")
        payload = bytes.fromhex(record["payload_hex"])
        bits = Bits(payload)
        if bits.u(1) != 0 or bits.u(1) != 1:
            raise RuntimeError("authority wrapper must have no sensed initialization")
        fields = self.native.read(bits, 0x808007D9)
        if bits.u(1) != 0 or bits.pos != record["bits"] or bits.pos != 93:
            raise RuntimeError("complete authority extent differs")
        remaining = len(payload) * 8 - bits.pos
        if not 0 <= remaining < 8 or bits.u(remaining) != 0:
            raise RuntimeError("nonzero native record padding")
        source = field(fields, "8")
        actual = [field(source, offset) for offset in ("0", "4", "6")]
        expected = [0xCBF226C5, 5, 32768] if step == 2 else [0x811C9DC5, 0, 32767]
        arguments = field(fields, "10")
        if (field(fields, "0") - 0x80000000 != step + 1 or field(fields, "4") != 1
                or actual != expected or field(arguments, "0") != 0 or field(arguments, "10") != []):
            raise RuntimeError("native authority differs from the exact declared fresh-creation step")
        return dict(generation=step + 1, enabled=True, source_native_fields=actual, fields=fields)


def written_frame(proof, receipt):
    expected = receipt["result"]
    found = []
    for row in json_lines(Path(proof["trace_path"])):
        if (row.get("kind") != "bap_frame" or row.get("direction") != "server_to_client"
                or row.get("conn_index") != proof["activity_connection"] or row.get("id") != 9):
            continue
        payload = bytes.fromhex(row.get("payload_hex", ""))
        if len(payload) < 17 or int.from_bytes(payload[9:13], "big") != 5:
            continue
        if len(payload) != 17 + int.from_bytes(payload[13:17], "big"):
            raise RuntimeError("incomplete original whole S05 envelope")
        state = sensor_records(payload[17:], include_payload=True)
        if state["epoch"] != expected["epoch"] or state["sequence"] != expected["sensor_sequence_after"]:
            continue
        target, = [record for record in state["records"]
                   if (record["key"], record["variant"], record["index"]) == ("cbf226c5", 4, 1)]
        found.append(dict(frame_order=row["frame_order"], frame_ts=row["frame_ts"],
                          epoch=state["epoch"], sequence=state["sequence"], record=target,
                          records=state["records"], whole_envelope_hex=payload.hex(),
                          body_sha256=hashlib.sha256(payload[17:]).hexdigest()))
    if len(found) != 1:
        raise RuntimeError("exactly one original Source70 whole-writer record required")
    return found[0]
