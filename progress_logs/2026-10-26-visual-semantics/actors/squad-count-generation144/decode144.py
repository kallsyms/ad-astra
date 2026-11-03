"""Recheck retained full S05 bodies and native F1 count/generation descriptors."""

import argparse
import hashlib
import json
from pathlib import Path
import sys


HERE = Path(__file__).resolve().parent
REPO = HERE.parents[3]
sys.path.insert(0, str(REPO / "tools"))
from analyze_story_sensors import sensor_records
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient
from verify_bubble_roundtrip import Bits


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def value(fields, offset):
    row = next(row for row in fields if row["offset"] == offset)
    assert row["present"], offset
    return row["value"]


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--elf", type=Path, default=REPO / ".d1/ps3-capture/EBOOT.1.24.ca.elf")
    args = parser.parse_args()
    assert sha(args.elf) == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    native = NativeSchemaReader(ElfImageClient(args.elf, 0x10000))
    output = dict(status="whole_original_S05_native_count_generation_verified", inputs=[], groups={})
    for name in ("core", "reallocation"):
        path = HERE / "retained" / (name + "-joined.json")
        joined = json.loads(path.read_text())
        rows, fields_by_case = [], []
        for item in joined:
            original, receipt = item["original"], item["receipt"]
            raw = bytes.fromhex(original["raw_packet_hex"])
            assert raw[0] == 1 and int.from_bytes(raw[9:13], "big") == 5
            assert len(raw) == 17 + int.from_bytes(raw[13:17], "big")
            frame = sensor_records(raw[17:], include_payload=True)
            selected = [row for row in frame["records"]
                        if (row["key"], row["variant"], row["index"]) == ("4c63792c", 1, 24)]
            assert len(selected) == 1
            record = selected[0]
            assert all(record[key] == original["record"][key]
                       for key in ("key", "variant", "index", "bits", "payload_hex"))
            payload = bytes.fromhex(record["payload_hex"])
            bits = Bits(payload)
            assert bits.u(1) == 0 and bits.u(1) == 1
            fields = native.read(bits, 0x8080071E)
            assert bits.u(1) == 0 and bits.pos == record["bits"]
            padding = len(payload) * 8 - bits.pos
            assert 0 <= padding < 8 and bits.u(padding) == 0
            demand = value(fields, "2c")
            counts = [value(entry, "2") - 0x8000 for entry in value(demand, "4")]
            assert value(demand, "0") == len(counts)
            generation = value(fields, "44")
            result = receipt["result"]
            assert receipt["status"] == "written"
            assert result["committed_record_hex"] == record["payload_hex"]
            assert result["committed_record_bits"] == record["bits"]
            assert result["committed"]["DesiredMemberCounts"] == counts
            assert result["committed"]["Generation"] == generation
            fields_by_case.append({row["offset"]: row for row in fields})
            rows.append(dict(case_id=item["case_id"],
                             frame=original.get("frame", original.get("original_frame", {}).get("frame_order")),
                             epoch=frame["epoch"], sequence=frame["sequence"],
                             counts=counts, generation=generation, bits=record["bits"],
                             complete_authority_fields=len(fields),
                             packet_sha256=hashlib.sha256(raw).hexdigest(),
                             record_sha256=hashlib.sha256(payload).hexdigest()))
        differences = []
        for index in range(1, len(fields_by_case)):
            before, after = fields_by_case[index - 1:index + 1]
            differences.append([key for key in before if before[key] != after[key]])
        if name == "core":
            assert [row["counts"] for row in rows] == [[0, 0], [1, 0], [4, 0], [5, 0], [0, 0], [0, 0]]
            assert [row["generation"] for row in rows] == [2, 2, 2, 2, 2, 3]
            assert differences == [["2c"], ["2c"], ["2c"], ["2c"], ["44"]]
        else:
            assert [row["counts"] for row in rows] == [[0, 0], [5, 0]]
            assert [row["generation"] for row in rows] == [2, 3]
            assert differences == [["2c", "44"]]
        output["inputs"].append(dict(path=path.relative_to(HERE).as_posix(), sha256=sha(path)))
        output["groups"][name] = dict(records=rows, consecutive_changed_native_offsets=differences)
    result_path = HERE / "native144.json"
    result_path.write_text(json.dumps(output, indent=2) + "\n")
    print(json.dumps(dict(path=str(result_path), sha256=sha(result_path), records=8)))


if __name__ == "__main__":
    main()
