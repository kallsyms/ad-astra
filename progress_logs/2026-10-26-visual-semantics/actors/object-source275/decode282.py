"""Independently decode the admitted Source70 whole-writer controls."""
from pathlib import Path
import argparse
import hashlib
import json
import sys

HERE = Path(__file__).resolve().parent
REPO = HERE.parents[3]
sys.path.insert(0, str(REPO / "tools"))
from analyze_story_sensors import sensor_records
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient
from verify_bubble_roundtrip import Bits


def field(rows, offset):
    row, = [row for row in rows if row["offset"] == offset]
    assert row["present"]
    return row["value"]


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--input", type=Path, default=HERE / "retained/focused280-whole.json")
    parser.add_argument("--output", type=Path, default=HERE / "whole-writer282.json")
    args = parser.parse_args()
    elf = REPO / ".d1/ps3-capture/EBOOT.1.24.ca.elf"
    assert hashlib.sha256(elf.read_bytes()).hexdigest() == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    native = NativeSchemaReader(ElfImageClient(elf, 0x10000))
    original = args.input
    results = []
    for step, row in enumerate(json.loads(original.read_text()), 1):
        assert row["step"] == step
        body = bytes.fromhex(row["whole_s05_hex"])
        stream = sensor_records(body, True)
        target, = [record for record in stream["records"]
                   if (record["key"], record["variant"], record["index"]) == ("cbf226c5", 4, 1)]
        clock, = [record for record in stream["records"] if record["variant"] == 15]
        assert len(stream["records"]) == 2 and clock["bits"] == 41
        payload = bytes.fromhex(target["payload_hex"])
        bits = Bits(payload)
        assert bits.u(1) == 0 and bits.u(1) == 1
        fields = native.read(bits, 0x808007D9)
        assert bits.u(1) == 0 and bits.pos == target["bits"] == 93
        remaining = len(payload) * 8 - bits.pos
        assert 0 <= remaining < 8 and bits.u(remaining) == 0
        assert field(fields, "0") - 0x80000000 == step + 1
        assert field(fields, "4") == 1
        source = field(fields, "8")
        expected = [0xCBF226C5, 5, 32768] if step == 2 else [0x811C9DC5, 0, 32767]
        assert [field(source, offset) for offset in ("0", "4", "6")] == expected
        arguments = field(fields, "10")
        assert field(arguments, "0") == 0 and field(arguments, "10") == []
        results.append(dict(step=step, complete_S05_records=len(stream["records"]),
                            body_sha256=hashlib.sha256(body).hexdigest(), target_bits=target["bits"],
                            fields=fields, normal_F15_record=clock))
    assert len(results) == 3
    for before, after in zip(results, results[1:]):
        changed = [a["offset"] for a, b in zip(before["fields"], after["fields"]) if a != b]
        assert changed == ["0", "8"]
    output = dict(status="PASS", whole_bodies=results,
                  input_sha256=hashlib.sha256(original.read_bytes()).hexdigest(),
                  scope="Offline actual normal-admission/projector/serialized-writer controls. Native descriptors independently verify only Generation companion and Source change; Enabled and arguments held.",
                  limits=["This is neither live native application nor a rendered chalice result.",
                          "Reference fields preserve wire bias: family4 encodes5; canonicalNULL encodes family0/index32767.",
                          "Normal F15 clock is framed and retained, not interpreted as a creation input or frozen sibling."])
    path = args.output
    path.write_text(json.dumps(output, indent=2) + "\n")
    print(json.dumps(dict(status="PASS", whole_S05=3, native_F4=3,
                          sha256=hashlib.sha256(path.read_bytes()).hexdigest())))


if __name__ == "__main__":
    main()
