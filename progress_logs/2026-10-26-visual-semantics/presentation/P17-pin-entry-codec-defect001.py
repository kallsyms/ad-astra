#!/usr/bin/env python3
"""Pin the failed A wire/native key and independently derive native fixtures."""
import dataclasses
import hashlib
import json
from pathlib import Path
import sys

sys.path.insert(0, "/tmp/d1-visual-semantics-20261026/source/tools")
from analyze_story_sensors import frames, sensor_records
from decode_bap_schema_bits import ElfImageClient
from offline_schema_record import NativeSchemaReader
from verify_bubble_roundtrip import Bits

BASE = Path("/mnt/nas/srv/tmp/d1-visual-semantics-20261026/presentation/entry-team001/runtime001")
ELF = Path("/mnt/nas/srv/tmp/d1-visual-semantics-20261026/infrastructure/re-source/EBOOT.1.24.ca.elf")
assert hashlib.sha256(ELF.read_bytes()).hexdigest() == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
client = ElfImageClient(ELF, 0x10000)
native = NativeSchemaReader(client)


def at(fields, offset):
    value, = [row for row in fields if row["offset"] == offset]
    assert value["present"]
    return value["value"]


def decode(blob, length):
    bits = Bits(blob)
    flags = [bits.u(1), bits.u(1)]
    fields = native.read(bits, 0x808008D0)
    assert bits.pos == length
    return {"flags": flags, "fields": fields}


schemas = []
handle = 0x808008D0
fields, array = native.layout(handle)
field, = [field for field in fields if field.object_offset == 0x4438]
handle = field.nested_handle
while True:
    fields, array = native.layout(handle)
    _, root = client.schema_root_for_handle(handle)
    schemas.append({"handle": f"{handle:08x}", "descriptor_address": root,
                    "raw_prefix_hex": b"".join(client.read("read32", root + i).to_bytes(4, "big") for i in range(0, 64 + 48*len(fields), 4)).hex(),
                    "fields": [dataclasses.asdict(field) for field in fields],
                    "array": None if array is None else dataclasses.asdict(array)})
    children = [field for field in fields if field.type_id == 1]
    if not children:
        break
    assert len(children) == 1
    handle = children[0].nested_handle
key, = [field for field in fields if field.object_offset == 0]
assert key.type_id == 9 and key.bit_width == 32 and key.aux0 == 0 and key.has_presence

cases = []
for value in (0, 0x1333F055, 0x80000000, 0xFFFFFFFF):
    # Literal native layout: two control flags, absent Players/Teams/Totals,
    # present Entries with count1, raw key, zero character, biased Team16,
    # and absent DefinitionHash/ClockReference. No Go codec is used here.
    bits = "01" + "000" + "1" + "01" + "1" + f"{value:032b}" + "1" + "0"*64 + "1" + f"{19:06b}" + "00"
    length = len(bits)
    padded = bits + "0"*((-length) % 8)
    blob = int(padded, 2).to_bytes(len(padded)//8, "big")
    decoded = decode(blob, length)
    wrapper = at(decoded["fields"], "4438")
    assert at(wrapper, "0") == 1
    elements = at(wrapper, "4")
    assert len(elements) == 1
    member = elements[0][0]["value"]
    assert at(member, "0") == value
    cases.append({"raw_key": value, "raw_key_hex": f"{value:08x}", "bits": length, "record_hex": blob.hex(), "native_decoded": decoded})

events = [json.loads(line) for line in (BASE / "probe/host-batch.jsonl").read_text().splitlines()]
end = max(row["capture_finished_unix"] for row in events if row["kind"] == "capture" and row["label"] == "cleanup-explicit-clear001")
lines = []
for line in (BASE / "server/trace001/decrypted_bap.jsonl").read_bytes().splitlines(keepends=True):
    row = json.loads(line)
    if row.get("kind") == "bap_frame" and row["frame_ts"] > end:
        break
    lines.append(line)
prefix = BASE / "server/failed-A-through-clear001.jsonl"
prefix.open("xb").write(b"".join(lines))
receipts = [json.loads(line) for line in (BASE / "probe/receipts.jsonl").read_text().splitlines()]
writes = [row for row in receipts if row["status"] == "written"]
assert len(writes) == 2
records = []
for connection, frame in frames(prefix):
    packet = bytes.fromhex(frame["payload_hex"])
    if connection != 1 or frame["id"] != 9 or len(packet) < 17 or int.from_bytes(packet[9:13], "big") != 5:
        continue
    envelope = sensor_records(packet[17:], include_payload=True)
    for record in envelope["records"]:
        if (record["key"], record["variant"], record["index"]) == ("c2dacaf7", 15, 1):
            records.append({"connection": connection, "frame": frame["frame_order"], "context": frame["context"],
                            "time_unix": frame["frame_ts"], "sequence": envelope["sequence"], "epoch": envelope["epoch"],
                            "record": record, "decoded": decode(bytes.fromhex(record["payload_hex"]), record["bits"])})
joined = []
for receipt in writes:
    result = receipt["result"]
    actual, = [row for row in records if row["context"] == result["response_context_after"] and row["sequence"] == result["sensor_sequence_after"]]
    assert actual["decoded"] == decode(bytes.fromhex(result["committed_record_hex"]), result["committed_record_bits"])
    joined.append({"case_id": receipt["case_id"], "receipt": receipt, "whole_wire_record": actual})

observed = []
for name in ("A-01.json", "cleanup-explicit-clear001-01.json"):
    path = BASE / "native" / name
    row = json.loads(path.read_text())
    observed.append({"path": str(path), "sha256": hashlib.sha256(path.read_bytes()).hexdigest(),
                     **{key: row[key] for key in ("pid", "process_start_ticks", "entries", "hud_bonus_rows", "F15_native_hex", "configuration", "actual_local_metadata_Team")}})
assert observed[0]["entries"] == [{"Unknown00": -1825312683, "Unknown08": 0, "Team": 16}]
assert observed[1]["entries"] == []
output = {"id": "P17-entry-codec-defect001", "elf_sha256": hashlib.sha256(ELF.read_bytes()).hexdigest(),
          "native_schema_chain": schemas, "key_type": "type9 raw32, presence, aux0=0; no signed bias",
          "actual_failure": "Go requested1333f055; full actual wire and native contain9333f055; authored lookup1333f055 fails",
          "full_writes": joined, "native": observed, "fixtures": cases,
          "prefix": str(prefix), "prefix_sha256": hashlib.sha256(prefix.read_bytes()).hexdigest(),
          "status": "codec_defect_source_wire_native; no B/A2 or visible Team result", "cleanup": "original explicit empty Entries restored natively"}
(BASE / "preflight/entry-codec-defect001.json").open("x").write(json.dumps(output, indent=2) + "\n")
fixture = {"provenance": "P17-entry-codec-defect001 native type9/raw32/aux0=0; independently constructed and decoded without Go", "elf_sha256": output["elf_sha256"], "schema": "808008d0", "cases": [{k: row[k] for k in ("raw_key", "raw_key_hex", "bits", "record_hex")} for row in cases]}
(BASE / "preflight/activity-scoreboard-entry-native.json").open("x").write(json.dumps(fixture, indent=2) + "\n")
print(json.dumps({"status": output["status"], "schema_chain": [row["handle"] for row in schemas], "fixture_cases": len(cases)}))
