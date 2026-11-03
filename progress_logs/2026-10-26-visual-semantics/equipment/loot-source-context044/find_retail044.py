"""Inspect complete F35 records in the retained canonical retail captures."""
from collections import Counter
import hashlib
import json
from pathlib import Path
import sys


REPO = Path(__file__).resolve().parents[4]
sys.path.insert(0, str(REPO / "tools"))
from analyze_story_sensors import sensor_records
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient
from verify_bubble_roundtrip import Bits


def digest(value):
    return hashlib.sha256(value).hexdigest()


def main():
    elf = REPO / ".d1/ps3-capture/EBOOT.1.24.ca.elf"
    elf_sha256 = digest(elf.read_bytes())
    assert elf_sha256 == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    native = NativeSchemaReader(ElfImageClient(elf, 0x10000))
    paths = sorted((REPO / "captures/ps3/traffic").glob(
        "*/decrypted/decrypted_bap.jsonl"))
    inputs, selected, failures = [], [], []
    totals = Counter()
    totals["F35_nonnull_sources"] = 0
    for path in paths:
        inputs.append({"path": str(path.relative_to(REPO)),
                       "bytes": path.stat().st_size,
                       "sha256": digest(path.read_bytes())})
        connection = -1
        for line in path.read_text().splitlines():
            row = json.loads(line)
            if row.get("kind") == "bap_connection":
                connection += 1
            if (row.get("kind") != "bap_frame" or row.get("id") != 9
                    or row.get("direction") != "server_to_client"):
                continue
            payload = bytes.fromhex(row["payload_hex"])
            if len(payload) < 17 or int.from_bytes(payload[9:13], "big") != 5:
                continue
            totals["S05_frames"] += 1
            try:
                if len(payload) != 17 + int.from_bytes(payload[13:17], "big"):
                    raise ValueError("complete envelope length mismatch")
                frame = sensor_records(payload[17:], include_payload=True)
            except (ValueError, IndexError) as error:
                failures.append({"path": inputs[-1]["path"],
                                 "frame": row["frame_order"],
                                 "stage": "whole_S05", "error": str(error)})
                continue
            totals["S05_complete"] += 1
            for record in frame["records"]:
                if record["variant"] != 35:
                    continue
                totals["F35_records"] += 1
                reader = Bits(bytes.fromhex(record["payload_hex"]))
                reset, present = bool(reader.u(1)), bool(reader.u(1))
                fields = native.read(reader, 0x80802317) if present else None
                if reader.pos != record["bits"]:
                    raise ValueError("F35 full native consumption mismatch")
                source = None
                enabled = None
                if fields is not None:
                    enabled = bool(fields[0]["value"])
                    values = fields[1]["value"]
                    source = {"registry": f'{values[0]["value"]:08x}',
                              "family": values[1]["value"] - 1,
                              "index": values[2]["value"] - 32768}
                    totals["F35_authorities"] += 1
                    if source["family"] != -1 and source["index"] != -1:
                        totals["F35_nonnull_sources"] += 1
                selected.append({"capture": inputs[-1]["path"],
                                 "connection": row.get("conn_index", connection),
                                 "frame": row["frame_order"],
                                 "frame_ts": row["frame_ts"],
                                 "frame_payload_sha256": digest(payload),
                                 "epoch": frame["epoch"],
                                 "sequence": frame["sequence"],
                                 "key": record["key"],
                                 "family": 35, "index": record["index"],
                                 "bits": record["bits"], "reset": reset,
                                 "authority_present": present,
                                 "enabled": enabled, "source": source,
                                 "native_fields": fields,
                                 "record_payload_hex": record["payload_hex"],
                                 "record_payload_sha256": record["payload_sha256"]})
    result = {"scope": "Canonical decrypted retail JSONL paths only; complete "
                       "S05 framing and full native80802317 body. No byte-offset "
                       "search, guessed state, alternate-rerun coverage or "
                       "all-retail absence claim.",
              "native_elf_sha256": elf_sha256,
              "inputs": inputs, "totals": dict(totals),
              "whole_S05_failures": failures, "F35_records": selected}
    output = Path(sys.argv[1])
    output.write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps({"totals": dict(totals), "failures": len(failures),
                      "output_bytes": output.stat().st_size,
                      "output_sha256": digest(output.read_bytes())}))
    for item in selected:
        source = item["source"]
        if source and source["family"] != -1 and source["index"] != -1:
            print(json.dumps({key: item[key] for key in
                              ("capture", "frame", "key", "index",
                               "enabled", "source")}))


if __name__ == "__main__":
    main()
