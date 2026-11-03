#!/usr/bin/env python3
"""Minimize actual General transfers and the disclosed temporary notice join."""
import hashlib
import json
from pathlib import Path
import importlib.util
import sys

OWN = Path(__file__).resolve().parent
REPO = OWN.parents[3]
sys.path.insert(0, str(REPO / "tools"))
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient

spec = importlib.util.spec_from_file_location("privacy", OWN.parent / "privacy-review001/decode_retained_privacy.py")
privacy = importlib.util.module_from_spec(spec)
spec.loader.exec_module(privacy)


def sha(data):
    return hashlib.sha256(data).hexdigest()


def main():
    trace = REPO / ".d1/runlogs/publicslots001/session006/transfers006.jsonl"
    rows = [json.loads(line) for line in trace.read_text().splitlines()]
    elf = ElfImageClient(REPO / ".d1/ps3-capture/EBOOT.1.24.ca.elf", 0x10000)
    assert sha(elf.data) == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    decoder = NativeSchemaReader(elf)
    plans = {0xeb4b8439: (0x80801714, 3, 320, [0, 103, 209]),
             0xb5df2907: (0x808018c7, 6, 326, [128]),
             0x0eb6ac38: (0x80801732, None, None, None)}
    records = []
    for row in rows:
        if row.get("conn_index") != 0 or row.get("id") != 0x7b or row.get("frame_order") not in (424, 502):
            continue
        for parent in privacy.parse_bap7b_payload(row, bytes.fromhex(row["payload_hex"])):
            assert parent.parent_type == 4 and parent.parent_key == 0x4000000007bad13f
            for child in parent.children:
                if child.token not in plans or not child.payload:
                    continue
                if child.token == 0x0eb6ac38 and child.key not in (0x6000001ad457b332, 0x6000001ad457b333, 0x6000001ad457b334):
                    continue
                schema, field, length, indices = plans[child.token]
                reader = privacy.Reader(child.payload)
                fields = decoder.read(reader, schema)
                bits = reader.nbit
                padding = len(child.payload) * 8 - bits
                assert 0 <= padding <= 7 and reader.read_uint(padding) == 0
                record = {"frame": row["frame_order"], "time": row["frame_ts"], "context": row["context"],
                          "parent_type": parent.parent_type, "parent_key": f"{parent.parent_key:016x}",
                          "sequence": parent.sequence, "parent_flags": parent.flags,
                          "token": f"{child.token:08x}", "key": f"{child.key:016x}", "schema": f"{schema:08x}",
                          "bytes": len(child.payload), "sha256": sha(child.payload),
                          "consumed_bits": bits, "zero_padding_bits": padding}
                if field is None:
                    assert fields[0]["value"] == child.key
                    record.update(runtime_key=f"{fields[0]['value']:016x}", raw_kind=fields[3]["value"], count=fields[1]["value"][1]["value"])
                else:
                    if not fields[field]["present"] or not fields[field]["value"][1]["present"]:
                        continue
                    table = fields[field]["value"][1]["value"]
                    assert len(table) == length
                    record.update(array_length=length, references={str(i): [x["value"] for x in table[i][0]["value"]] for i in indices})
                records.append(record)

    def record(frame, token, key=None):
        matches = [r for r in records if r["frame"] == frame and r["token"] == token and (key is None or r["key"] == key)]
        assert len(matches) == 1
        return matches[0]

    empty = [32767, 0, 0x80000000, 0x80000000, 0x80000000]
    assert record(424, "eb4b8439")["references"]["0"] == empty
    assert record(424, "b5df2907")["references"]["128"][:3] == [34372, 0x6000001ad457b332, 0x80000001]
    assert record(502, "eb4b8439")["references"]["0"][:3] == [34372, 0x6000001ad457b332, 0x80000001]
    assert record(502, "b5df2907")["references"]["128"] == empty
    temporary = record(424, "0eb6ac38", "6000001ad457b333")
    assert temporary["raw_kind"] == 37367 and temporary["count"] == 1
    assert record(424, "eb4b8439")["references"]["209"][:3] == [37367, 0x6000001ad457b333, 0x80000001]
    assert record(424, "eb4b8439")["references"]["209"] == record(502, "eb4b8439")["references"]["209"]
    assert record(502, "eb4b8439")["references"]["103"][:3] == [34786, 0x6000001ad457b334, 0x80000001]
    actions = []
    for name, request_frame, response_frame, selector, publication in [("General Store", 422, 425, "9a85", 424), ("General Take", 500, 503, "9a97", 502)]:
        request = next(r for r in rows if r.get("conn_index") == 0 and r.get("frame_order") == request_frame)
        response = next(r for r in rows if r.get("conn_index") == 0 and r.get("frame_order") == response_frame)
        assert request["payload_hex"] == "0195" + selector + "6000001ad457b33286448000000100"
        assert request["context"] == response["context"] and request["id"] == 10 and response["id"] == 11
        reader = privacy.Reader(bytes.fromhex(response["payload_hex"]))
        status, token, result, sequence, pad = [reader.u(n) for n in [16, 16, 4, 32, 4]]
        assert (status, token, result, pad) == (200, 405, 1, 0)
        actions.append({"name": name, "request_frame": request_frame, "response_frame": response_frame,
                        "context": request["context"], "request": request["payload_hex"], "success": response["payload_hex"],
                        "application_result": result - 1, "generated_status_sequence": sequence - 0x80000000,
                        "complete_membership_publication_before_success": publication})
    result = {"id": "general-roundtrip-and-temporary-notice006", "status": "root_review_requested",
              "native_pid": 61, "main_connection": 0, "source": "server-build006.json", "actions": actions,
              "complete_native_records": records, "temporary": {"bucket_hash": 2422292810, "slot": 209,
                  "runtime_key": "6000001ad457b333", "raw_kind": 37367, "public_hash": 2315904936,
                  "visible_notice": "Ionized Shell Harmonics", "original": "094-server006-store-notice.png",
                  "source_prerequisites": "infrastructure/temporary-bucket-source-prerequisites001.json",
                  "setup": "temporary-grant006.json: one disclosed Store.GrantItem, prior24 items/progression byte-exact",
                  "scope": "Hidden temporary FIFO membership and ordinary producer delivery associated with an exact-name acquisition notice; no literal on-screen Temporary category label.",
                  "limits": ["Not earned; no core/history/normal reward eligibility claim", "No native acknowledgement, expiry or replacement-lifecycle observation", "No ordinary inventory widget asserted"]},
              "setup_cochanges": "Temporary37367 was added before Store; Special34786 before Take. Each disclosed new item had an acquisition notice, not an earned-reward claim.",
              "visual_scope": "General Store removed carried Weapon Parts; fresh Vault showed1/72 and Take; Take removed the vault tile and returned the carried stack. Immediate counters/tooltips could remain cached.",
              "trace": {"path": str(trace.relative_to(REPO)), "bytes": trace.stat().st_size, "sha256": sha(trace.read_bytes())}}
    out = OWN / "general-and-temporary-native-proof006.json"
    out.write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps({"path": str(out.relative_to(REPO)), "sha256": sha(out.read_bytes()), "records": len(records)}))


if __name__ == "__main__":
    main()
