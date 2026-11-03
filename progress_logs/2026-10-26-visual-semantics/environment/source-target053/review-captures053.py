"""Search only the five retained retail captures for configured F16 targets."""

import argparse
from collections import Counter
import hashlib
import json
from pathlib import Path
import sys

REPO = Path(__file__).resolve().parents[4]
sys.path.insert(0, str(REPO / "tools"))
from analyze_story_sensors import sensor_records
from decode_bap_schema_bits import ElfImageClient
from diff_bap_capture import load_frames
from offline_schema_record import NativeSchemaReader
from verify_bubble_roundtrip import Bits


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--elf", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    elf_sha = hashlib.sha256(args.elf.read_bytes()).hexdigest()
    assert elf_sha == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    survey = "captures/ps3/analysis/peer-parity-20260929/startup-lifetime-retention-survey.json"
    sources = json.loads((REPO / survey).read_text())["sources"]
    native = NativeSchemaReader(ElfImageClient(args.elf, 0x10000))
    counts, by_source, nondefault = Counter(), [], []
    for source in sources:
        path = REPO / source["path"]
        assert hashlib.sha256(path.read_bytes()).hexdigest() == source["sha256"]
        source_count = 0
        for frame in load_frames(path):
            if frame.id != 9 or int.from_bytes(frame.payload[9:13], "big") != 5:
                continue
            for record in sensor_records(frame.payload[17:], True)["records"]:
                if record["variant"] != 16:
                    continue
                bits = Bits(bytes.fromhex(record["payload_hex"]))
                reset, present = bits.u(1), bits.u(1)
                assert present == 1
                fields = native.read(bits, 0x808008A3)
                assert bits.pos == record["bits"]
                values = {field["offset"]: field["value"] for field in fields}
                target = values["4d8"] - 0x80000000
                reference = [field["value"] for field in values["4dc"]]
                reference[1] -= 1
                reference[2] -= 0x8000
                key = values["4e4"]
                counts["F16_records"] += 1
                counts["complete_authorities"] += 1
                source_count += 1
                if target == -1:
                    counts["target_-1"] += 1
                if (target, reference, key) != (-1, [0x811C9DC5, -1, -1], 0x811C9DC5):
                    nondefault.append(dict(source=source["path"], frame=frame.frame_index,
                                           reset=reset, target=target, source_reference=reference, key=key))
        by_source.append(dict(source=source["path"], F16_records=source_count))
    result = dict(scope="exact five original capture files from existing retention survey; configured F16 transition-target search only",
                  source_receipt=survey, sources=sources, counts=dict(counts), by_source=by_source,
                  nondefault_records=nondefault, errors=[], no_runtime_or_mutation=True,
                  negative_not_global_absence=True)
    with args.output.open("x") as output:
        json.dump(result, output, indent=2)
        output.write("\n")
    print(json.dumps(dict(counts=counts, nondefault_records=len(nondefault))))


if __name__ == "__main__":
    main()
