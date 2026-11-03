"""Re-decode retained interaction revision feedback from original envelopes."""
import hashlib
import json
from pathlib import Path
import struct
import sys

HERE = Path(__file__).resolve().parent
REPO = HERE.parents[3]
ACTORS = HERE.parent
sys.path.insert(0, str(REPO / "tools"))
from analyze_story_sensors import sensor_records
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient
from verify_bubble_roundtrip import Bits


def digest(raw):
    return hashlib.sha256(raw).hexdigest()


def field(rows, offset):
    selected = [row for row in rows if row["offset"] == offset]
    assert len(selected) == 1 and selected[0]["present"]
    return selected[0]["value"]


def dynamic(rows, handle):
    found = []

    def visit(value):
        if isinstance(value, dict):
            if value.get("handle") == handle:
                assert value["selector_present"]
                found.append(value["fields"])
            for item in value.values():
                visit(item)
        elif isinstance(value, list):
            for item in value:
                visit(item)

    visit(rows)
    assert len(found) == 1
    return found[0]


def envelope(frame, packet_id, kind):
    raw = bytes.fromhex(frame["payload_hex"])
    assert frame["id"] == packet_id and frame["conn_index"] == 1
    assert int.from_bytes(raw[9:13], "big") == kind
    header_bytes = 21 if packet_id == 8 else 17
    assert len(raw) == header_bytes + int.from_bytes(raw[13:17], "big")
    return raw


def padding(bits, raw):
    count = len(raw) * 8 - bits.pos
    assert 0 <= count < 8 and bits.u(count) == 0
    return count


def source_spans(raw, proof):
    assert raw[:6] == b"\x7fELF\x02\x02"
    phoff = struct.unpack_from(">Q", raw, 32)[0]
    size, count = struct.unpack_from(">HH", raw, 54)
    headers = [struct.unpack_from(">IIQQQQQQ", raw, phoff + i * size)
               for i in range(count)]
    output = []
    for span in proof["source_windows"]:
        start, end = (int(span[key], 16) for key in ("start", "end_exclusive"))
        matches = [(i, h) for i, h in enumerate(headers)
                   if h[0] == 1 and h[1] & 1 and h[3] <= start < end <= h[3] + h[5]]
        assert len(matches) == 1
        index, header = matches[0]
        offset = header[2] + start - header[3]
        selected = raw[offset:offset + end - start]
        assert selected.hex() == span["raw_hex"] and digest(selected) == span["sha256"]
        output.append(dict(start=span["start"], end_exclusive=span["end_exclusive"],
                           PT_LOAD=index, file_offset=offset, sha256=digest(selected)))
    return output


def main():
    path = ACTORS / "saber-interaction-historical-native-join.json"
    original = path.read_bytes()
    assert digest(original) == "328ac234874e1c9af2cf5cc19c9e28768ba5289442e33d0aeb49a6dc73487f3e"
    retained = json.loads(original)
    elf = REPO / ".d1/ps3-capture/EBOOT.1.24.ca.elf"
    raw_elf = elf.read_bytes()
    assert digest(raw_elf) == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    proof = json.loads((ACTORS / "interaction-revision056/source-proof001.json").read_text())
    spans = source_spans(raw_elf, proof)
    native = NativeSchemaReader(ElfImageClient(elf, 0x10000))
    catalog = json.loads((REPO / "v2/internal/bap/content/fallen-saber_sensor_catalog.json").read_text())
    schemas = {}
    for scene in catalog["scenario"]["scenes"]:
        for sensor in scene["sensors"]:
            if sensor.get("sense_schema"):
                schema = int(sensor["sense_schema"], 16)
                assert schemas.setdefault(sensor["variant"], schema) == schema
    authority = []
    for item in retained["s05"]:
        frame = item["original_frame"]
        raw = envelope(frame, 9, 5)
        body = sensor_records(raw[17:], True)
        selected = [r for r in body["records"]
                    if (r["key"], r["variant"], r["index"]) == ("31978f1d", 4, 111)]
        assert len(selected) == 1
        record = selected[0]
        bits = Bits(bytes.fromhex(record["payload_hex"]))
        reset = bool(bits.u(1))
        assert bits.u(1) == 1
        fields = native.read(bits, 0x808007D9)
        assert bits.u(1) == 0 and bits.pos == record["bits"]
        padding(bits, bytes.fromhex(record["payload_hex"]))
        argument = dynamic(fields, "80802140")
        revision = field(argument, "c") - 0x80000000
        active = bool(field(argument, "10"))
        assert revision == item["interaction_revision"] and not active
        authority.append(dict(frame=frame["frame_order"], time=frame["frame_ts"],
                              packet_sha256=digest(raw), reset=reset,
                              complete_S05_records=len(body["records"]),
                              target_bits=record["bits"], generation=field(fields, "0") - 0x80000000,
                              enabled=bool(field(fields, "4")), revision=revision,
                              active=active, sensed_initialization_present=False))
    feedback = []
    for item in retained["c06"]:
        frame = item["original_frame"]
        raw = envelope(frame, 8, 6)
        assert raw[17:21] == bytes(4)
        body = raw[21:]
        assert digest(body) == item["body_sha256"]
        bits = Bits(body)
        prefix = bits.u(10)
        records, selected = [], []
        while bits.u(1):
            key, family, index = f"{bits.u(32):08x}", bits.u(7) - 1, bits.u(16) - 32768
            present = bool(bits.u(1))
            fields = native.read(bits, schemas[family]) if present else None
            sequence = bits.u(32)
            records.append(dict(key=key, family=family, index=index, present=present,
                                sequence=sequence, fields=fields))
            if (key, family, index) == ("31978f1d", 4, 111):
                assert present
                state = dynamic(fields, "80802021")
                selected.append(dict(revision=field(state, "4") - 0x80000000,
                                     active=bool(field(state, "0")),
                                     generation=field(fields, "0") - 0x80000000,
                                     has_live_entity=bool(field(fields, "4"))))
        tail = padding(bits, body)
        assert len(selected) == 1
        feedback.append(dict(frame=frame["frame_order"], time=frame["frame_ts"],
                             packet_sha256=digest(raw), body_sha256=digest(body),
                             prefix=prefix, padding_bits=tail, records=records, **selected[0]))
    assert [(r["frame"], r["revision"], r["active"]) for r in feedback] == [
        (1754, 2, False), (2725, 2, True), (2729, 3, False)]
    assert all(r["generation"] == 1 and r["has_live_entity"] for r in feedback)
    assert [r["revision"] for r in authority] == [1, 1, 1, 1, 1, 2, 1, 3, 3]
    assert authority[5]["time"] < feedback[0]["time"] < feedback[1]["time"]
    assert feedback[1]["time"] < authority[6]["time"] < authority[7]["time"] < feedback[2]["time"]
    source = (REPO / "v2/internal/bap/object_sense_state.go").read_text()
    declaration = source[source.index("type ObjectInteractionSenseState struct {"):source.index("// Interaction distinguishes")]
    assert "Revision int32" in declaration
    assert "Revision: value.Integers[0]" in source
    result = dict(status="PASS", retained_original_join_sha256=digest(original),
                  authority=authority, complete_C06=feedback, native_source_spans=spans,
                  current_declaration_sha256=digest(declaration.encode()),
                  limits=["Whole S05 framing and selected target authority are decoded; unrelated authorities are not semantically interpreted.",
                          "All records of each selected C06 and padding are consumed through pristine native descriptors.",
                          "Revision 2 holds during the real interaction. Revision 3 follows cochanged cleanup, not an isolated comparator trial.",
                          "No C06 isolates the intervening stale authority1; no stale/equal/wrap/source-bank-origin or visual effect result."])
    output = HERE / "native274.json"
    output.write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps(dict(status="PASS", whole_S05=len(authority), whole_C06=len(feedback),
                          C06_records=sum(len(r["records"]) for r in feedback),
                          pristine_spans=len(spans), output_sha256=digest(output.read_bytes()))))


if __name__ == "__main__":
    main()
