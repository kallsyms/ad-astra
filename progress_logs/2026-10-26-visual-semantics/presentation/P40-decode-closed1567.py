#!/usr/bin/env python3
"""Verify the two closed XP-policy requests and selected numeric publications."""

import argparse
import hashlib
import json
from pathlib import Path
import struct
import sys


BASE = Path(__file__).resolve().parent
REPO = BASE.parents[2]
sys.path.insert(0, str(REPO / "tools"))
from analyze_collection_trial import incident
from audit_combat_checkpoint import combat_identity, read_complete
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--selected", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    selected_raw = args.selected.read_bytes()
    assert sha(selected_raw) == "2272594f6707ea798feee9eb8cb79338655aef676e30dd1a0924b1b2033dae3e"
    selected = json.loads(selected_raw)
    elf = REPO / ".d1/ps3-capture/EBOOT.1.24.ca.elf"
    assert sha(elf.read_bytes()) == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    native = NativeSchemaReader(ElfImageClient(elf, 0x10000))
    phases = []
    for leg in selected["legs"]:
        request = leg["kill_request"]
        event = incident(bytes.fromhex(request["body_hex"]))
        payload = bytes.fromhex(event["payload_hex"])
        fields, bits = read_complete(native, payload, 0x80803021)
        identity = combat_identity(fields)
        assert identity["subject"] == "200000000ef35ec8"
        assert identity["actors"][0]["player_key"] == identity["subject"]
        assert identity["actors"][1]["unknown04"] == "7f0881b5"
        assert identity["actors"][1]["player_key"] == "0000000000000000"
        assert 2942 in event["events"]
        assert not set(event["events"]) & {1286, 2547, 2633, 1899, 2620}
        try:
            read_complete(native, payload, 0x80803023)
        except (ValueError, IndexError) as error:
            alternate = str(error)
        else:
            raise AssertionError("second compatible combat schema")
        records = []
        for row in leg["selected_world_records"]:
            schema = {"eb4b8439": 0x80801714, "30d274d2": 0x808017fd}[row["token"]]
            raw = bytes.fromhex(row["body_hex"])
            tree, used = read_complete(native, raw, schema)
            record = {key: value for key, value in row.items() if key != "body_hex"}
            record.update(schema=f"{schema:08x}", bytes=len(raw), consumed_bits=used,
                          zero_padding_bits=len(raw) * 8 - used)
            if schema == 0x80801714 and tree[8]["present"]:
                entries = tree[8]["value"][1]["value"]
                record["progressions"] = []
                for slot in (3, 5):
                    entry = entries[slot][0]["value"]
                    values = [item["value"] - 0x80000000 for item in entry[:3]]
                    phase = "before" if row["frame_order"] < request["frame_order"] else "after"
                    expected = next(item["values"] for item in
                                    next(p["rows"] for p in leg["counters"] if p["phase"] == phase)
                                    if item["slot"] == slot)
                    assert values == expected
                    record["progressions"].append({"slot": slot, "values": values,
                                                   "raw_definition_index": entry[3]["value"]})
            if schema == 0x808017fd and tree[3]["present"]:
                build = tree[3]["value"]
                record["world_build"] = {"integer_level": build[0]["value"] - 0x80000000,
                    "fractional_level": struct.unpack(">f", struct.pack(">I", build[1]["value"]))[0],
                    "path": "808017fd.root3/80801855.fields0,1"}
            records.append(record)
        assert len([x for x in leg["combat"] if x["data"]["kind"] == "kill"]) == 1
        phases.append({"leg": leg["leg"], "policy": leg["policy"],
            "kill": {key: value for key, value in request.items() if key != "body_hex"},
            "incident": {"events": event["events"], "arguments": event["arguments"],
                         "schema": "80803021", "consumed_bits": bits,
                         "zero_padding_bits": len(payload) * 8 - bits, "identity": identity,
                         "alternate_schema_80803023_refusal": alternate},
            "levels": leg["levels"], "counters": leg["counters"], "combat": leg["combat"],
            "new_awards": leg["new_awards"], "records": records, "pins": leg["pins"]})
    assert phases[0]["levels"] == [39, 40] and len(phases[0]["new_awards"]) == 1
    assert phases[1]["levels"] == [39, 39] and phases[1]["new_awards"] == []
    result = {"id": "P40-whole-kill-native-progression1567", "status": "pass",
              "baseline_equal_except_policy_label": selected["baseline_equal_except_policy_label"],
              "selected_original": {"remote": "a3950x:/mnt/nas/srv/tmp/d1-visual-semantics-20261026/presentation/combat-xp1417/evidence/closed-selected1566.json",
                                    "bytes": len(selected_raw), "sha256": sha(selected_raw)},
              "canonical_ELF_sha256": sha(elf.read_bytes()), "legs": phases,
              "limits": ["Full combat and selected/world child bodies consumed with only zero padding.",
                         "Whole parent framing parsed remotely; unrelated child bodies are not decoded here.",
                         "B has no later World level update; its held rank is independently visible and persisted.",
                         "Precision, assistance, setup deaths and ordinary quest companions differ and are retained."]}
    assert not args.output.exists()
    args.output.write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps({"path": str(args.output), "sha256": sha(args.output.read_bytes())}))


if __name__ == "__main__":
    main()
