"""Check all three complete generated S01 bodies against pristine descriptors."""

import argparse
import hashlib
import json
from pathlib import Path
import sys

REPO = Path(__file__).resolve().parents[4]
sys.path.insert(0, str(REPO / "tools"))
from decode_bap_schema_bits import BitReader
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient


class Bits(BitReader):
    def u(self, width):
        return self.read_uint(width)


def differences(left, right, path=()):
    assert type(left) is type(right)
    if isinstance(left, dict):
        assert left.keys() == right.keys()
        return [p for k in left for p in differences(left[k], right[k], path + (k,))]
    if isinstance(left, list):
        assert len(left) == len(right)
        return [p for i, (a, b) in enumerate(zip(left, right)) for p in differences(a, b, path + (i,))]
    return [path] if left != right else []


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("inputs", type=Path)
    parser.add_argument("output", type=Path)
    args = parser.parse_args()
    elf = REPO / ".d1/ps3-capture/EBOOT.1.24.ca.elf"
    elf_hash = hashlib.sha256(elf.read_bytes()).hexdigest()
    assert elf_hash == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    native = NativeSchemaReader(ElfImageClient(elf, 0x10000))
    decoded, bodies, phases = [], [], []
    originals = []
    for phase in ("A", "B", "A2"):
        source = args.inputs / (phase + ".json")
        row = json.loads(source.read_text())
        assert row["phase"] == phase
        original_bits = Bits(bytes.fromhex(row["S01_hex"]))
        original = native.read(original_bits, 0x80800B8F)
        original_padding = original_bits.remaining()
        assert original_padding < 8 and original_bits.u(original_padding) == 0
        assert original[9]["value"][4]["offset"] == "4c0"
        assert original[9]["value"][4]["value"] == row["WorldServerTime"]
        originals.append(original)
        body = bytes.fromhex(row["normalized_hex"])
        bits = Bits(body)
        fields = native.read(bits, 0x80800B8F)
        consumed, padding = bits.nbit, bits.remaining()
        clock_path = (9, "value", 4, "value")
        assert differences(original, fields) in ([], [clock_path])
        assert fields[9]["value"][4]["value"] == originals[0][9]["value"][4]["value"]
        assert padding < 8 and bits.u(padding) == 0
        # Native +60 wrapper -> variable-map container -> full 24-byte entries.
        entries = fields[9]["value"][1]["value"][1]["value"]
        matches = [(i, entry[0]["value"]) for i, entry in enumerate(entries)
                   if entry[0]["value"][0]["value"] == 0x6FE14F01]
        assert len(matches) == 1
        index, variable = matches[0]
        value = variable[1]["value"]
        assert value["selector_present"] and value["handle"] == "80800004"
        assert value["fields"][0]["present"]
        assert value["fields"][0]["value"] == int(phase == "B")
        decoded.append(fields)
        bodies.append(body)
        phases.append({"phase": phase, "source_sha256": hashlib.sha256(source.read_bytes()).hexdigest(),
                       "bytes": len(body), "original_sha256": hashlib.sha256(bytes.fromhex(row["S01_hex"])).hexdigest(), "WorldServerTime": row["WorldServerTime"], "consumed_bits": consumed, "zero_padding_bits": padding,
                       "target_entry": index, "Boolean": phase == "B"})
    target_path = (9, "value", 1, "value", 1, "value", phases[0]["target_entry"],
                   0, "value", 1, "value", "fields", 0, "value")
    assert differences(decoded[0], decoded[1]) == [target_path]
    assert decoded[0] == decoded[2] and bodies[0] == bodies[2]
    changed = [i for i in range(len(bodies[0]) * 8)
               if (bodies[0][i // 8] ^ bodies[1][i // 8]) & (1 << (7 - i % 8))]
    assert len(changed) == 1
    result = {"status": "PASS generated complete native S01 isolation", "ELF_sha256": elf_hash,
              "phases": phases, "sole_native_leaf": target_path, "sole_wire_bit": changed,
              "A_equals_A2": True, "clock_normalization": "Only WorldServerTime from independently admitted generated lifetimes",
              "limits": ["Private producer/generated whole-writer controls only; no gameplay, callback-execution or S01 runtime origin claim.",
                         "Actual cold S01, final effective-map last match, empty F16 parameters, higher override isolation, real death and owned lifetime/source guards remain live prerequisites."]}
    assert not args.output.exists()
    args.output.write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps({"sha256": hashlib.sha256(args.output.read_bytes()).hexdigest(), "wire_bit": changed}))


if __name__ == "__main__":
    main()
