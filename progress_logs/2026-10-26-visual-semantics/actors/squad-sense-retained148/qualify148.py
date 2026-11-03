"""Read complete retained native C06 bodies; preserve omission separately from zero."""

import hashlib
import json
from pathlib import Path
import struct
import sys


HERE = Path(__file__).resolve().parent
REPO = HERE.parents[3]
sys.path.insert(0, str(REPO / "tools"))
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient
from verify_bubble_roundtrip import Bits


def pin(path):
    return dict(path=str(path.relative_to(REPO)), bytes=path.stat().st_size,
                sha256=hashlib.sha256(path.read_bytes()).hexdigest())


def field(fields, offset):
    return next(row for row in fields if row["offset"] == offset)


def scalar(fields, offset):
    row = field(fields, offset)
    return row["value"] if row["present"] else None


def quota(fields):
    row = field(fields, "1c")
    if not row["present"]:
        return None
    count = scalar(row["value"], "0")
    values = scalar(row["value"], "4")
    assert count == len(values) and 0 <= count <= 8
    result = [scalar(entry, "4") - 0x80000000 for entry in values]
    assert all(value >= 0 for value in result)
    return result


def schema_catalog(path):
    schemas = {}
    for scene in json.loads(path.read_text())["scenario"]["scenes"]:
        for entry in scene["sensors"]:
            if entry["sense_schema"]:
                schema = int(entry["sense_schema"], 16)
                assert schemas.setdefault(entry["variant"], schema) == schema
    return schemas


def main():
    elf = REPO / ".d1/ps3-capture/EBOOT.1.24.ca.elf"
    blob = elf.read_bytes()
    assert hashlib.sha256(blob).hexdigest() == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    phoff = struct.unpack_from(">Q", blob, 32)[0]
    size, count = struct.unpack_from(">HH", blob, 54)
    loads = [struct.unpack_from(">IIQQQQQQ", blob, phoff + index * size) for index in range(count)]
    loads = [row for row in loads if row[0] == 1 and row[5]]
    assert all(row[3] - row[2] == 0x10000 for row in loads)
    native = NativeSchemaReader(ElfImageClient(elf, 0x10000))
    crota_catalog = REPO / "v2/internal/bap/content/crotas-end_sensor_catalog.json"
    lair_catalog = REPO / "v2/internal/bap/content/devils-lair_sensor_catalog.json"
    schema_fields, _ = native.layout(0x80800357)
    assert schema_fields[3].object_offset == 0xC and schema_fields[3].has_presence
    assert schema_fields[3].bit_width == 6
    assert schema_fields[10].object_offset == 0x1C and schema_fields[10].has_presence
    assert schema_fields[10].nested_handle == 0x80804252
    fixture = REPO / "captures/rpcs3/analysis/20261007-crota-review"
    cases = [
        ("wizard", fixture / "wizard-kill-without-state-transition.json", "94b164df", 44,
         {203, 947, 999, 1081}, crota_catalog),
        ("thrall", fixture / "thrall-quota-without-filtered-count.json", "94b164df", 33,
         {563, 918, 1027}, crota_catalog),
        ("lair", HERE / "lair-predicate-count-original150.json", "4c63792c", 24,
         {2975, 3924, 4063, 4072, 4100, 4228, 4446}, lair_catalog),
    ]
    reports, inputs = [], [pin(crota_catalog), pin(lair_catalog)]
    for label, path, key_hex, index, wanted, catalog_path in cases:
        schemas = schema_catalog(catalog_path)
        source = json.loads(path.read_text())
        inputs.append(pin(path))
        selected = []
        for frame in source["frames"]:
            if frame["frame_order"] not in wanted:
                continue
            packet = bytes.fromhex(frame["payload_hex"])
            assert int.from_bytes(packet[9:13], "big") == 6
            assert len(packet) == 21 + int.from_bytes(packet[13:17], "big")
            assert packet[17:21] == bytes(4)
            body = packet[21:]
            bits = Bits(body)
            prefix = bits.u(10)
            records = []
            while bits.u(1):
                key, family, ordinal = bits.u(32), bits.u(7) - 1, bits.u(16) - 32768
                present = bool(bits.u(1))
                values = native.read(bits, schemas[family]) if present else None
                sequence = bits.u(32)
                records.append(dict(key=f"{key:08x}", family=family, index=ordinal,
                                    present=present, fields=values, sequence=sequence))
            consumed = bits.pos
            padding = len(body) * 8 - consumed
            assert 0 <= padding <= 7 and bits.u(padding) == 0
            target = [record for record in records
                      if (record["key"], record["family"], record["index"]) == (key_hex, 1, index)]
            assert len(target) == 1 and target[0]["present"]
            fields = target[0]["fields"]
            selected.append(dict(label=label, frame=frame["frame_order"],
                                 frame_ts=frame.get("frame_ts"), connection=frame.get("conn_index"),
                                 key=key_hex, family=1, index=index, prefix=prefix,
                                 sequence=target[0]["sequence"], generation=scalar(fields, "0"),
                                 reference_matched_member_count=scalar(fields, "c"),
                                 consumed_by_template=quota(fields), alert_wire=scalar(fields, "19"),
                                 body_hex=body.hex(), packet_sha256=hashlib.sha256(packet).hexdigest(),
                                 complete_bits=consumed, zero_padding_bits=padding,
                                 companion_records=len(records) - 1, native_fields=fields))
        assert len(selected) == len(wanted)
        reports.extend(selected)
    wizard = [row for row in reports if row["label"] == "wizard"]
    assert [row["reference_matched_member_count"] for row in wizard] == [None, None, 1, 0]
    assert [row["consumed_by_template"] for row in wizard] == [[0], None, None, [1]]
    assert [row["alert_wire"] for row in wizard] == [1, 1, 1, 1]
    lair = [row for row in reports if row["label"] == "lair"]
    assert [row["reference_matched_member_count"] for row in lair] == [None, 1, 2, 3, 4, 5, 0]
    spans = []
    for role, start, end in [
        ("predicate_count_producer", 0x20D668, 0x20D700),
        ("actor_reference_predicate", 0x21C20C, 0x21C2C4),
        ("quota_deficit_arithmetic", 0x20C344, 0x20C3A0),
        ("quota_retirement_increment", 0x20D84C, 0x20D874),
        ("quota_unsuccessful_result_increment", 0x20C450, 0x20C49C),
        ("retirement_dispatch", 0x248400, 0x2484C0),
    ]:
        mapped = [row for row in loads if row[3] <= start and end <= row[3] + row[5]]
        assert len(mapped) == 1 and mapped[0][1] & 1
        segment = mapped[0]
        offset = segment[2] + start - segment[3]
        raw = blob[offset:offset + end - start]
        spans.append(dict(role=role, start_va=f"{start:08x}", end_va_exclusive=f"{end:08x}",
                          PT_LOAD_va=f"{segment[3]:08x}", file_offset=offset,
                          bytes=len(raw), hex=raw.hex(), sha256=hashlib.sha256(raw).hexdigest()))
    result = dict(status="complete_retained_native_squad_feedback_decoded", reports=reports,
                  inputs=inputs, canonical_elf_sha256=hashlib.sha256(blob).hexdigest(),
                  source_spans=spans, live_access=False,
                  limits=["Actual sparse reports only; absent generation/count/vector remain null, never invented zero or merged across cohorts.",
                          "Selected frame ordering is not independent kill attribution, a full cohort transcript, or a new pixel observation.",
                          "Thrall fixture lacks timestamps/connection metadata for its selected original bodies; no timing or cross-session identity is invented."])
    path = HERE / "native148.json"
    path.write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps(dict(path=str(path), sha256=hashlib.sha256(path.read_bytes()).hexdigest(), reports=len(reports))))


if __name__ == "__main__":
    main()
