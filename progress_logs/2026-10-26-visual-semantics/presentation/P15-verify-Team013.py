#!/usr/bin/env python3
"""Verify the retained Team013 publications, full target records and native controls."""
import hashlib
import json
from pathlib import Path
import struct
import sys

sys.path.insert(0, "/tmp/d1-visual-semantics-20261026/source/tools")
from analyze_story_sensors import frames, sensor_records
from decode_bap_schema_bits import ElfImageClient
from offline_schema_record import NativeSchemaReader
from verify_bubble_roundtrip import Bits

BASE = Path("/mnt/nas/srv/tmp/d1-visual-semantics-20261026/presentation/results-team001/runtime007")
OUT = BASE / "preflight/Team013-wire-native-proof001.json"
ELF = Path("/mnt/nas/srv/tmp/d1-visual-semantics-20261026/infrastructure/re-source/EBOOT.1.24.ca.elf")
BINARY = "c026bde4f79b4ff69aebca4f875c8c7172cc3d590bd647cd5ddbd70aab68a909"

def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()

def decoded(reader, payload, length, schema):
    bits = Bits(payload)
    flags = [bits.u(1), bits.u(1)]
    fields = reader.read(bits, schema)
    assert bits.pos == length, (schema, bits.pos, length)
    return {"flags": flags, "fields": fields}

def at(fields, offset):
    value, = [row for row in fields if row["offset"] == offset]
    assert value["present"]
    return value["value"]

def teams(fields):
    wrapper = at(fields, "4210")
    count = at(wrapper, "0")
    data = at(wrapper, "4")
    assert len(data) == count
    result = []
    for item in data:
        row = at(item, "38")
        identifier = at(row, "0") - 3
        vector = at(row, "4")
        size, values = at(vector, "0"), at(vector, "4")
        assert len(values) == size
        floats = [struct.unpack(">f", struct.pack(">I", at(x, "4")))[0] for x in values]
        result.append({"Team": identifier, "Statistics": floats})
    return result

assert not OUT.exists()
assert sha(ELF) == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
reader = NativeSchemaReader(ElfImageClient(ELF, 0x10000))
events = [json.loads(x) for x in (BASE / "probe/host-batch.jsonl").read_text().splitlines()]
end = max(x["capture_finished_unix"] for x in events if x["kind"] == "capture" and x["label"] == "cleanup-Playing")
raw = (BASE / "server/trace013/decrypted_bap.jsonl").read_bytes()
prefix_lines = []
for line in raw.splitlines(keepends=True):
    row = json.loads(line)
    if row.get("kind") == "bap_frame" and row["frame_ts"] > end:
        break
    prefix_lines.append(line)
prefix = BASE / "server/Team013-through-cleanup.jsonl"
if prefix.exists():
    assert prefix.read_bytes() == b"".join(prefix_lines)
else:
    with prefix.open("xb") as stream:
        stream.write(b"".join(prefix_lines))

records = []
for connection, frame in frames(prefix):
    packet = bytes.fromhex(frame["payload_hex"])
    if connection != 1 or frame["id"] != 9 or len(packet) < 17 or int.from_bytes(packet[9:13], "big") != 5:
        continue
    assert len(packet) == 17 + int.from_bytes(packet[13:17], "big")
    envelope = sensor_records(packet[17:], include_payload=True)
    for record in envelope["records"]:
        schema = {15: 0x808008D0, 16: 0x808008A3, 17: 0x80800725}.get(record["variant"])
        expected_index = {15: 1, 16: 3, 17: 2}.get(record["variant"])
        if record["key"] != "c2dacaf7" or record["index"] != expected_index or schema is None:
            continue
        item = dict(connection=connection, frame=frame["frame_order"], context=frame["context"],
                    time_unix=frame["frame_ts"], sequence=envelope["sequence"],
                    epoch=envelope["epoch"], record=record)
        if record["variant"] in (15, 16, 17):
            item["decoded"] = decoded(reader, bytes.fromhex(record["payload_hex"]), record["bits"], schema)
        records.append(item)

receipts = [json.loads(x) for x in (BASE / "probe/receipts.jsonl").read_text().splitlines()]
writes = [x for x in receipts if x["status"] == "written"]
assert len(writes) == 10
proof = []
for receipt in writes:
    assert receipt["binary_sha256"] == BINARY
    result = receipt["result"]
    assert result["session_id"] == json.loads((BASE / "probe/initial-context.json").read_text())["session_id"]
    assert result["catalog"] == "pvp_anomaly" and result["character_key"] == "2000000021f35ec8"
    assert result["generation"] == 1 and result["epoch"] == 0 and result["occurrence"] == 1
    family = 15 if receipt["request"]["domain"] == "scoreboard" else 16
    matches = [x for x in records if x["context"] == result["response_context_after"]
               and x["sequence"] == result["sensor_sequence_after"] and x["record"]["variant"] == family]
    actual, = matches
    expected = decoded(reader, bytes.fromhex(result["committed_record_hex"]),
                       result["committed_record_bits"], {15: 0x808008D0, 16: 0x808008A3}[family])
    assert actual["decoded"]["fields"] == expected["fields"], receipt["case_id"]
    if family == 15:
        assert actual["decoded"]["flags"] == expected["flags"]
    assert actual["time_unix"] >= receipt["started_unix_milli"] / 1000 - .001
    assert actual["time_unix"] <= receipt["finished_unix_milli"] / 1000 + .002
    row = {"case_id": receipt["case_id"], "domain": receipt["request"]["domain"],
           "action": receipt["request"]["action"], "field": receipt["request"]["field"],
           "receipt_started_unix_milli": receipt["started_unix_milli"],
           "receipt_finished_unix_milli": receipt["finished_unix_milli"],
           "wire": actual, "complete_authority_fields_match_reencoded_cache": True,
           "actual_wire_control_flags":actual["decoded"]["flags"], "reencoded_cache_flags":expected["flags"]}
    if family == 15:
        row["Teams"] = teams(actual["decoded"]["fields"])
        row["committed"] = result["committed"]
    proof.append(row)

native_names = ["ui-pre-setup-playing-01.json", "ui-A-visible-01.json",
                "ui-stat-B-Score600-visible-01.json", "ui-stat-A2-Score1200-visible-01.json",
                "ui-cleanup-playing-01.json"]
native = [json.loads((BASE / "native" / name).read_text()) for name in native_names]
identity_keys = ("pid", "process_start_ticks", "character_key", "registry", "board", "lifetime",
                 "primary_player", "configuration", "registered_Team_definitions",
                 "F12_native_hex", "player_metadata")
assert len({json.dumps({k:r[k] for k in identity_keys}, sort_keys=True) for r in native}) == 1
assert [x["Team"] for x in native[1]["registered_Team_definitions"]["rows"]] == list(range(16, 22))
differences = []
for left, right in ((1, 2), (1, 3), (0, 4)):
    a = bytes.fromhex(native[left]["F15_native_hex"])
    b = bytes.fromhex(native[right]["F15_native_hex"])
    assert len(a) == len(b) == 0x447C
    changed = [i for i,(x,y) in enumerate(zip(a,b)) if x != y]
    if left == 1:
        allowed = set(range(0x4468,0x446C)) | (set(range(0x4224,0x4228)) if right == 2 else set())
        assert set(changed) <= allowed
    differences.append({"before":native_names[left], "after":native_names[right],
                        "changed_offsets":[hex(x) for x in changed]})
assert native[0]["teams"] == native[4]["teams"] == [{"Team":0,"Statistics":[]}]
images = []
for label, expected in (("A-Score1200-Team16",1200), ("stat-B-Score600",600), ("stat-A2-Score1200",1200)):
    event, = [x for x in events if x["kind"]=="capture" and x["label"]==label]
    path = Path(event["path"]);assert sha(path)==event["sha256"]
    images.append({"label":label, "expected_Alpha":expected,"Bravo":300,**event})
out = {"id":"P15-Team013-wire-native-proof001","status":"PASS technical joins; root visual review remains",
       "prefix":str(prefix),"prefix_sha256":sha(prefix),"source_elf_sha256":sha(ELF),
       "receipt_sha256":sha(BASE/"probe/receipts.jsonl"),"writes":proof,
       "complete_target_records":records,"native_identity_held":True,
       "native":[{"path":str(BASE/"native"/name),"sha256":sha(BASE/"native"/name),
                  "phase":r["phase"],"Teams":r["teams"]} for name,r in zip(native_names,native)],
       "native_byte_differences":differences,"native_ABA_only_score_and_ticks":True,
       "cleanup_active_vectors_restored":True,
       "cleanup_inactive_native_slots":"Count shrink retains unused row/stat bytes; no byte-identical tail claim.",
       "images":images,"limits":["Non-atomic native samples and bracketed screenshot timing.", "F16 actual restart flag is1 while retained re-encode is0; complete authority fields match. Actual flags remain retained.",
       "F15/F16/F17 full target records independently decoded; F17schema80800725 pinned by retained native catalog.",
       "Synthetic Results through cold Restoration entry, not normal Clash matchmaking or earned win/rewards."]}
with OUT.open("x") as stream:json.dump(out,stream,indent=2)
print(json.dumps({"path":str(OUT),"sha256":sha(OUT),"writes":len(proof),"target_records":len(records),
                  "native_ABA_byte_differences":differences[:2]}))
