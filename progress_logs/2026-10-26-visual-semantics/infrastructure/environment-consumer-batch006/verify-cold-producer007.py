"""Independently decode the generated cold Tower S01 whole-writer outputs."""

import copy
import hashlib
import json
from pathlib import Path
import sys

REPO = Path(__file__).resolve().parents[4]
HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(REPO / "tools"))

from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient
from verify_bubble_roundtrip import Bits


def field(fields, offset):
    result = next(item for item in fields if item["offset"] == offset)
    assert result["present"]
    return result


def main():
    elf = REPO / ".d1/ps3-capture/EBOOT.1.24.ca.elf"
    elf_hash = hashlib.sha256(elf.read_bytes()).hexdigest()
    assert elf_hash == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    native = NativeSchemaReader(ElfImageClient(elf, 0x10000))
    scalar = native.layout(0x80804050)[0][0]
    assert (scalar.type_id, scalar.bit_width, scalar.aux0) == (3, 8, 128)
    rows = []
    controls = []
    bodies = []
    for phase in ("A", "B", "A2"):
        source = HERE / f"cold-producer-{phase}007.json"
        data = json.loads(source.read_bytes())
        body = bytes.fromhex(data["S01_hex"])
        normalized = bytes.fromhex(data["normalized_hex"])
        bits = Bits(body)
        decoded = native.read(bits, 0x80800B8F)
        consumed = bits.pos
        padding = len(body) * 8 - consumed
        assert 0 <= padding < 8 and bits.u(padding) == 0
        states = [field(entry, "1")["value"] - 128 for entry in field(decoded, "14")["value"]]
        want = [0] * 5 + [-1] * 59
        if phase == "B":
            want[2] = -1
        assert states == want
        assert field(decoded, "10")["value"] - 0x80000000 == 5
        assert field(decoded, "54")["value"] - 1 == 24
        assert field(decoded, "5c")["value"] == 0xDF967705
        tail = field(decoded, "60")["value"]
        assert field(tail, "5c8")["value"] - 0x8000 == 1
        assert field(tail, "4c0")["value"] == data["WorldServerTime"]
        # The only source clock normalization is independently checked against
        # the fully decoded original; every other field remains compared.
        norm_bits = Bits(normalized)
        norm = native.read(norm_bits, 0x80800B8F)
        expected = copy.deepcopy(decoded)
        field(field(expected, "60")["value"], "4c0")["value"] = (
            data["WorldServerTime"] if phase == "A" else rows[0]["WorldServerTime"])
        assert norm == expected
        held = copy.deepcopy(norm)
        field(field(held, "14")["value"][2], "1")["value"] = 128
        controls.append(held)
        bodies.append(normalized)
        rows.append({"phase": phase, "source": source.name,
                     "source_sha256": hashlib.sha256(source.read_bytes()).hexdigest(),
                     "actual_body_sha256": hashlib.sha256(body).hexdigest(),
                     "native_consumed_bits": consumed, "zero_padding_bits": padding,
                     "WorldServerTime": data["WorldServerTime"], "BubbleStates": states})
    assert controls[0] == controls[1] == controls[2]
    assert bodies[0] == bodies[2]
    changed = [i for i in range(len(bodies[0]) * 8)
               if (bodies[0][i // 8] ^ bodies[1][i // 8]) & (1 << (7 - i % 8))]
    assert changed == list(range(115, 123))
    result = {"id": "cold-tower-normal-writer-independent007", "status": "PASS",
              "canonical_ELF_sha256": elf_hash, "schema": "80800b8f",
              "records": rows, "changed_native_bits": changed,
              "all_native_companions_equal_after_only_clock_normalization": True,
              "A2_exact_A_after_only_clock_normalization": True,
              "limits": "Generated model native-profile C03, normal admission and queued encrypted writer. This is producer feasibility and byte isolation, not hardware provenance, native client application, map-selection execution or a visible acceptance. No runtime or server build occurred."}
    output = HERE / "cold-producer-native007.json"
    with output.open("x") as stream:
        json.dump(result, stream, indent=2)
        stream.write("\n")
    print(json.dumps({"status": "PASS", "whole_records": len(rows), "changed_bits": changed}))


if __name__ == "__main__":
    main()
