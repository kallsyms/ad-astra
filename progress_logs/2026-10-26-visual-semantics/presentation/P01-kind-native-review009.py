#!/usr/bin/env python3
"""Independently decode original Kind trial S05 and exact C03 ownership."""
import copy
import hashlib
import json
from pathlib import Path
import sys

SOURCE = Path("/tmp/d1-visual-semantics-20261026/presentation-rewards-v3-source")
sys.path.insert(0, str(SOURCE / "tools"))
from analyze_story_sensors import frames, sensor_records
from decode_bap_schema_bits import ElfImageClient
from offline_schema_record import NativeSchemaReader
from verify_bubble_roundtrip import Bits

BASE = Path("/mnt/srv/tmp/d1-visual-semantics-20261026/presentation/trial-001/server/closed-waypoint-kind-009")
TRACE = BASE / "decrypted_bap.jsonl"
ELF = Path("/mnt/srv/tmp/d1-visual-semantics-20261026/infrastructure/re-source/EBOOT.1.24.ca.elf")
OUTPUT = BASE / "native-kind-review009.json"


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def differences(a, b, path=()):
    if isinstance(a, dict) and isinstance(b, dict):
        assert a.keys() == b.keys()
        return sum((differences(a[k], b[k], path + (k,)) for k in a), [])
    if isinstance(a, list) and isinstance(b, list):
        assert len(a) == len(b)
        return sum((differences(x, y, path + (i,)) for i, (x, y) in enumerate(zip(a, b))), [])
    return [] if a == b else [{"path":list(path),"before":a,"after":b}]


def main():
    assert digest(TRACE) == "708acada43025dede1f11c0a013af9a4444d5d6a58139bfaf2a16c0a83046a48"
    assert digest(ELF) == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    native = NativeSchemaReader(ElfImageClient(ELF, 0x10000))
    messages = list(frames(TRACE))
    joins = []
    for connection, frame in messages:
        packet = bytes.fromhex(frame["payload_hex"])
        if frame["id"] == 8 and len(packet) >= 21 and int.from_bytes(packet[9:13],"big") == 3:
            reader = Bits(packet[21:])
            decoded = native.read(reader, 0x80800E98)
            key = decoded[2]["value"][3]["value"]
            assert key == 0x2000000011F35EC8
            joins.append({"connection":connection,"frame":frame["frame_order"],"character_key_hex":f"{key:016x}"})
    owned = {r["connection"] for r in joins}
    assert owned
    records = []
    retained_by_connection = {}
    for connection, frame in messages:
        packet = bytes.fromhex(frame["payload_hex"])
        if connection not in owned or frame["id"] != 9 or len(packet) < 21 or int.from_bytes(packet[9:13],"big") != 5:
            continue
        for record in sensor_records(packet[17:], True)["records"]:
            if (record["key"],record["variant"],record["index"]) != ("1200a031",32,1):
                continue
            raw = bytes.fromhex(record["payload_hex"])
            reader = Bits(raw)
            reset, present = reader.u(1), reader.u(1)
            values = native.read(reader,0x80802A1B) if present else None
            assert reader.pos == record["bits"]
            if reset or connection not in retained_by_connection:
                retained_by_connection[connection] = [None]*16
            retained = retained_by_connection[connection]
            if values:
                for index, field in enumerate(values):
                    if field["present"]:
                        retained[index] = copy.deepcopy(field["value"])
            records.append({"connection":connection,"frame":frame["frame_order"],"time_unix":frame["frame_ts"],
                            "context":frame["context"],"reset":reset,"authority_present":present,
                            "bits":record["bits"],"consumed_bits":reader.pos,"payload_hex":record["payload_hex"],
                            "sha256_left_aligned_bytes":hashlib.sha256(raw).hexdigest(),
                            "native_fields":values,"retained_native_values":copy.deepcopy(retained)})
    receipts = [json.loads(line) for line in (BASE / "preparation/receipts.jsonl").read_text().splitlines()]
    measured = []
    for suffix in ["B-kind3","A2-captured-kind9"]:
        case = "P01-KIND-009-"+suffix
        receipt = next(r for r in receipts if r.get("case_id")==case and r.get("status")=="written")
        result = receipt["result"]
        matches = [r for r in records if r["bits"]==result["committed_record_bits"] and r["payload_hex"]==result["committed_record_hex"] and r["context"]==result["response_context_after"]]
        assert len(matches)==1, (case, len(matches))
        record = matches[0]
        measured.append({"case_id":case,"writer_finished_unix_milli":receipt["finished_unix_milli"],
                         "request_sha256":receipt["request_sha256"],"original_native_record":record})
    B, A2 = [r["original_native_record"] for r in measured]
    A = [r for r in records if r["connection"]==B["connection"] and r["time_unix"]<measured[0]["writer_finished_unix_milli"]/1000][-1]
    # The original baseline record must precede the write, not be B itself.
    if A["frame"] == B["frame"]:
        A = [r for r in records if r["connection"]==B["connection"] and r["frame"]<B["frame"]][-1]
    delta = differences(A["retained_native_values"],B["retained_native_values"])
    assert len(delta)==1 and delta[0]["path"]==[8,0,0,"value",0,"value"] and delta[0]["before"]==10 and delta[0]["after"]==4, delta
    assert A2["retained_native_values"]==A["retained_native_values"]
    native_delta = differences(B["native_fields"],A2["native_fields"])
    assert len(native_delta)==1 and native_delta[0]["path"]==[8,"value",0,0,"value",0,"value"] and native_delta[0]["before"]==4 and native_delta[0]["after"]==10
    result = {"trace":{"path":str(TRACE),"bytes":TRACE.stat().st_size,"sha256":digest(TRACE)},
              "elf_sha256":digest(ELF),"ownership_C03":joins,"all_F32_records":records,
              "A_original_record_frame":A["frame"],"measured_writes":measured,
              "retained_A_to_B_differences":delta,"actual_B_to_A2_differences":native_delta,
              "A2_retained_native_state_exact_restore":True,
              "A2_payload_matches_original_A":A2["payload_hex"]==A["payload_hex"],
              "hash_convention":"SHA256(bytes.fromhex(payload_hex)): left-aligned bytes with zero padding; analyzer right-aligned integer hash is separate.",
              "numeric_precision":"Exact Python integer decoding; consume large native scalar/vector codes without JS Number conversion.",
              "scope":"First Restoration opening Kind9/3/9 only. Other authority fields and retained values held; native UI reviewed separately."}
    assert not OUTPUT.exists()
    OUTPUT.write_text(json.dumps(result,indent=2)+"\n")
    print(json.dumps({"output":str(OUTPUT),"bytes":OUTPUT.stat().st_size,"sha256":digest(OUTPUT),
                      "all_F32_records":len(records),"A_frame":A["frame"],"B_frame":B["frame"],"A2_frame":A2["frame"],
                      "A2_payload_matches_original_A":result["A2_payload_matches_original_A"],"differences":delta}))


if __name__ == "__main__":
    main()
