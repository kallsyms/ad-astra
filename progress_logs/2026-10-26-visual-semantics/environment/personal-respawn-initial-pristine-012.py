"""Validate original/prepared initial S01s with the pristine native schema."""

import argparse
import copy
import hashlib
import json
from pathlib import Path
import re
import struct
import sys

sys.path.insert(0, "/tmp/d1-visual-semantics-20261026/source/tools")
from audit_guardian_dispatch import differences
from decode_bap_schema_bits import BitReader
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient


class Reader(BitReader):
    def __init__(self, body):
        super().__init__(body)
        self.spans64 = []

    def u(self, width):
        start = self.nbit
        value = self.read_uint(width)
        if width == 64:
            self.spans64.append({"start": start, "width": width, "value": value})
        return value


def field(fields, offset):
    matches = [row for row in fields if row["offset"] == offset]
    assert len(matches) == 1, (offset, len(matches))
    return matches[0]


def variables(fields):
    wrapper = field(field(fields, "60")["value"], "4")["value"]
    return field(wrapper, "0"), field(wrapper, "4")


def normalized_fields(fields):
    result = copy.deepcopy(fields)
    field(field(result, "60")["value"], "4c0")["value"] = 0
    return result


def read_body(native, body):
    reader = Reader(body)
    fields = native.read(reader, 0x80800B8F)
    consumed = reader.nbit
    padding = len(body) * 8 - consumed
    assert 0 <= padding < 8 and all(reader.u(1) == 0 for _ in range(padding))
    timestamp = field(field(fields, "60")["value"], "4c0")["value"]
    spans = [span for span in reader.spans64 if span["value"] == timestamp]
    assert len(spans) == 1
    normalized = bytearray(body)
    for bit in range(spans[0]["start"], spans[0]["start"] + 64):
        normalized[bit // 8] &= ~(1 << (7 - bit % 8))
    return {"body_hex": body.hex(), "body_sha256": hashlib.sha256(body).hexdigest(),
            "consumed_bits": consumed, "zero_padding_bits": padding,
            "timestamp": timestamp, "timestamp_span": spans[0],
            "time_zeroed_hex": normalized.hex(), "native_fields": fields}


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--log", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    elf = Path("/mnt/srv/tmp/d1-visual-semantics-20261026/infrastructure/re-source/EBOOT.1.24.ca.elf")
    elf_sha = hashlib.sha256(elf.read_bytes()).hexdigest()
    assert elf_sha == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    native = NativeSchemaReader(ElfImageClient(elf, 0x10000))
    rows = []
    # go test -json splits a long output line into1024-byte Output chunks.
    # Reassemble the stream before matching complete native body lines.
    stream = "".join(json.loads(line).get("Output", "") for line in args.log.read_text().splitlines())
    for output in stream.splitlines():
        match = re.search(r"cold initial-writer (\S+) original=([0-9a-f]+) prepared=([0-9a-f]+)", output)
        if match is None:
            continue
        label, original_hex, prepared_hex = match.groups()
        original = read_body(native, bytes.fromhex(original_hex))
        prepared = read_body(native, bytes.fromhex(prepared_hex))
        original_count, original_entries = variables(original["native_fields"])
        count, entries = variables(prepared["native_fields"])
        assert original_count["value"] == len(original_entries["value"]) == 6
        assert count["value"] == len(entries["value"]) == 7
        last = field(entries["value"][-1], "18")["value"]
        assert field(last, "0")["value"] == 0x1F8692DE
        value = field(last, "4")["value"]
        assert value["selector_present"] and value["handle"] == "8080000f"
        seconds = 7.0 if label.endswith("-B7") else 3.0
        assert field(value["fields"], "0")["value"] == struct.unpack(">I", struct.pack(">f", seconds))[0]
        recovered = copy.deepcopy(prepared["native_fields"])
        recovered_count, recovered_entries = variables(recovered)
        recovered_count["value"] = 6
        recovered_entries["value"] = recovered_entries["value"][:6]
        assert recovered == original["native_fields"], "initial setup changed original fields"
        normalized_original = bytes.fromhex(original["time_zeroed_hex"])
        assert hashlib.sha256(normalized_original).hexdigest() == "fdaaca4398bb74f19143655018c3dbce3588c5422b7643d452e346d0f4539536"
        rows.append({"case_id": label, "original": original, "prepared": prepared})

    assert [row["case_id"] for row in rows] == [
        "ENV-NORMAL-RESPAWN-COLD012-A1", "ENV-NORMAL-RESPAWN-COLD012-B7", "ENV-NORMAL-RESPAWN-COLD012-A2"]
    assert len({row["original"]["time_zeroed_hex"] for row in rows}) == 1
    assert rows[0]["prepared"]["time_zeroed_hex"] == rows[2]["prepared"]["time_zeroed_hex"]
    delta = differences(normalized_fields(rows[0]["prepared"]["native_fields"]),
                        normalized_fields(rows[1]["prepared"]["native_fields"]))
    assert len(delta) == 1 and delta[0]["reference"] == 0x40400000 and delta[0]["generated"] == 0x40E00000
    a, b = [bytes.fromhex(row["prepared"]["time_zeroed_hex"]) for row in rows[:2]]
    changed = [bit for bit in range(len(a) * 8) if (a[bit // 8] ^ b[bit // 8]) & (1 << (7 - bit % 8))]
    assert len(changed) == 2
    result = {"status": "prerequisite-only actual queued-writer/native decode PASS; no live consumer result",
              "elf": str(elf), "elf_sha256": elf_sha,
              "log": str(args.log), "log_sha256": hashlib.sha256(args.log.read_bytes()).hexdigest(),
              "rows": rows, "sole_time_normalized_native_delta": delta, "changed_time_normalized_body_bits": changed,
              "limits": ["Initial setup appends one typed entry/count; original timestamp is retained within each case.",
                         "Fresh runtime lifetimes must independently qualify current mirror/effective map and actual death/UI.",
                         "No hot-application, unused union padding equality, or final live default restoration claim."]}
    with args.output.open("x") as output:
        json.dump(result, output, indent=2)
        output.write("\n")
    print(json.dumps({"output": str(args.output), "sha256": hashlib.sha256(args.output.read_bytes()).hexdigest(),
                      "sole_native_delta": delta, "changed_bits": changed}))


if __name__ == "__main__":
    main()
