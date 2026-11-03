#!/usr/bin/env python3
"""Decode the captured Special roundtrip without inferring a new selector."""
import json
from pathlib import Path

import decode_transfers006 as common


def main():
    trace = common.REPO / ".d1/runlogs/publicslots001/session006/special007.jsonl"
    rows = [json.loads(line) for line in trace.read_text().splitlines()]
    elf = common.ElfImageClient(common.REPO / ".d1/ps3-capture/EBOOT.1.24.ca.elf", 0x10000)
    assert common.sha(elf.data) == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    decoder = common.NativeSchemaReader(elf)
    plans = {0xeb4b8439: (0x80801714, 3, 320, 103), 0xb5df2907: (0x808018c7, 6, 326, 200)}
    records, tables = [], {}
    for row in rows:
        frame = row.get("frame_order")
        if row.get("conn_index") != 0 or row.get("id") != 0x7b or frame not in (1418, 1944, 2118):
            continue
        for parent in common.privacy.parse_bap7b_payload(row, bytes.fromhex(row["payload_hex"])):
            assert parent.parent_type == 4 and parent.parent_key == 0x4000000007bad13f
            for child in parent.children:
                if child.token not in plans or not child.payload:
                    continue
                schema, field, length, index = plans[child.token]
                reader = common.privacy.Reader(child.payload)
                fields = decoder.read(reader, schema)
                consumed = reader.nbit
                padding = len(child.payload) * 8 - consumed
                assert 0 <= padding <= 7 and reader.u(padding) == 0
                if not fields[field]["present"] or not fields[field]["value"][1]["present"]:
                    continue
                table = fields[field]["value"][1]["value"]
                assert len(table) == length
                tables[frame, child.token] = table
                records.append({"frame": frame, "time": row["frame_ts"], "context": row["context"],
                                "parent_type": parent.parent_type, "parent_key": f"{parent.parent_key:016x}",
                                "sequence": parent.sequence, "parent_flags": parent.flags,
                                "token": f"{child.token:08x}", "key": f"{child.key:016x}", "schema": f"{schema:08x}",
                                "body_bytes": len(child.payload), "sha256": common.sha(child.payload),
                                "consumed_bits": consumed, "zero_padding_bits": padding,
                                "reference_array_length": length, "index": index,
                                "five_fields": [x["value"] for x in table[index][0]["value"]]})
    def values(frame, token):
        matches = [x for x in records if x["frame"] == frame and x["token"] == token]
        assert len(matches) == 1
        return matches[0]["five_fields"]
    empty = [32767, 0, 0x80000000, 0x80000000, 0x80000000]
    held = [34786, 0x6000001ad457b334, 0x80000001]
    assert values(1418, "eb4b8439")[:3] == values(2118, "eb4b8439")[:3] == held
    assert values(1944, "eb4b8439") == empty and values(1944, "b5df2907")[:3] == held
    assert values(2118, "b5df2907") == empty
    selected_changes = [i for i in range(320) if tables[1944, 0xeb4b8439][i] != tables[2118, 0xeb4b8439][i]]
    account_changes = [i for i in range(326) if tables[1944, 0xb5df2907][i] != tables[2118, 0xb5df2907][i]]
    assert selected_changes == [103] and account_changes == [200]
    actions = []
    for name, request_frame, publication, response_frame, selector in [("Special Store", 1942, 1944, 1945, "9a83"), ("Special Take", 2116, 2118, 2119, "9a98")]:
        request = next(x for x in rows if x.get("conn_index") == 0 and x.get("frame_order") == request_frame)
        response = next(x for x in rows if x.get("conn_index") == 0 and x.get("frame_order") == response_frame)
        assert request["context"] == response["context"]
        assert request["payload_hex"] == "0195" + selector + "6000001ad457b33487e28000000100"
        reader = common.privacy.Reader(bytes.fromhex(response["payload_hex"]))
        status, token, result, sequence, pad = [reader.u(n) for n in [16, 16, 4, 32, 4]]
        assert (status, token, result, pad) == (200, 405, 1, 0)
        actions.append({"name": name, "request_frame": request_frame, "response_frame": response_frame,
                        "request": request["payload_hex"], "success": response["payload_hex"],
                        "context": request["context"], "result": result - 1,
                        "generated_status_sequence": sequence - 0x80000000,
                        "membership_publication_before_success": publication})
    result = {"id": "special-vault-roundtrip007", "status": "root_review_requested", "native_pid": 61,
              "main_connection": 0, "actions": actions, "complete_native_records": records,
              "selected_reference_changes": selected_changes, "account_reference_changes": account_changes,
              "restoration": "Same key/kind/count returns carried; normal ItemOrder changes, not complete-body equality.",
              "originals": json.loads((common.OWN / "special-originals007.json").read_text()),
              "setup": ["special-grant007.json: one disclosed legal Preacher34786, not earned", "Source-qualified616 typed override supplied Special drawer; all other2047 history entries equal, level2/Light8 held", "special-discovery616-restore006.json: previous nil override restored after both actions; fresh native projection pending next owned lifetime"],
              "limits": ["Special lower action before Store is obscured by tutorial banner; exact observed9a83 request independently retained", "Immediate stale tooltip/counter does not establish refreshed count", "No equip, earned discovery or other weapon subtype claim", "Take reused existing9a98; no new selector mapping or frozen census case"],
              "source": "server-build006.json", "trace": {"path": str(trace.relative_to(common.REPO)), "sha256": common.sha(trace.read_bytes())}}
    output = common.OWN / "special-vault-native-proof007.json"
    output.write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps({"path": str(output.relative_to(common.REPO)), "sha256": common.sha(output.read_bytes()), "records": len(records)}))


if __name__ == "__main__":
    main()
