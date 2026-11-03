"""Create finite resource6 fixtures and check the pristine native descriptors."""

import argparse
import hashlib
import json
from pathlib import Path
import sys


class Bits:
    def __init__(self, data, limit):
        self.data, self.limit, self.pos = data, limit, 0

    def u(self, width):
        if self.pos + width > self.limit:
            raise EOFError("fixture bit limit")
        value = 0
        for index in range(self.pos, self.pos + width):
            value = (value << 1) | ((self.data[index // 8] >> (7 - index % 8)) & 1)
        self.pos += width
        return value


def scalar(value, width):
    return format(value, f"0{width}b")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--tools", type=Path, required=True)
    parser.add_argument("--elf", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    if args.output.exists():
        raise FileExistsError(args.output)
    sys.path.insert(0, str(args.tools))
    from decode_bap_schema_bits import ElfImageClient
    from offline_schema_record import NativeSchemaReader

    native = NativeSchemaReader(ElfImageClient(args.elf, 0x10000))
    key = 0x4000000007BAD13F
    high = 0xF0123456789ABCDE
    units = [ord("A"), 0x03A9, 0xD83D, 0xDE80] + [0] * 13
    name = "".join(scalar(unit ^ 0x8000, 16) for unit in units)
    member = "1" + scalar(key, 64) + "1" + scalar(0x8001, 16) + "1" + name + "0"
    roster = "1" + member + "0000" * 19 + "000000"
    fixtures = [
        ("link-absent-zero", 0x808018DC, None, 0, False, "0" + "0" * 64),
        ("link-present-account", 0x808018DC, key, key, False, "1" + scalar(key, 64) + scalar(key, 64)),
        ("link-high-bits", 0x808018DC, high, 0xFFFFFFFFFFFFFFFF, False,
         "1" + scalar(high, 64) + "1" * 64),
        ("details-absent", 0x8080188A, None, None, False, "00"),
        ("details-identity", 0x8080188A, high, None, False, "1" + scalar(high, 64) + "0"),
        ("details-empty-roster", 0x8080188A, key, None, True, "1" + scalar(key, 64) + "1" + "0" * 7),
        ("details-member", 0x8080188A, key, None, True, "1" + scalar(key, 64) + "1" + roster),
    ]
    results = []
    for label, handle, unknown, target, has_roster, bits in fixtures:
        padding = (-len(bits)) % 8
        body = int(bits + "0" * padding, 2).to_bytes((len(bits) + padding) // 8, "big")
        reader = Bits(body, len(bits))
        state = native.read(reader, handle)
        assert reader.pos == len(bits)
        assert state[0]["present"] == (unknown is not None)
        if unknown is not None:
            assert state[0]["value"] == unknown
        if handle == 0x808018DC:
            assert state[1]["present"] and state[1]["value"] == target
        else:
            assert state[1]["present"] == has_roster
        if label == "details-member":
            members = state[1]["value"][0]["value"]
            assert len(members) == 20
            row = members[0][0]["value"]
            assert row[0]["value"] == key and row[1]["value"] == 0x8001
            assert [item[0]["value"] ^ 0x8000 for item in row[2]["value"]] == units
            assert all(not field["present"] for item in members[1:] for field in item[0]["value"])
        try:
            native.read(Bits(body, len(bits) - 1), handle)
        except EOFError:
            pass
        else:
            raise AssertionError((label, "truncation accepted"))
        results.append({
            "name": label, "schema": f"{handle:08x}", "unknown00": unknown,
            "target_key": target, "has_roster": has_roster,
            "has_member": label == "details-member", "member_key": key,
            "member_emblem": 1, "member_units": units,
            "bits": len(bits), "hex": body.hex(), "zero_padding_bits": padding,
            "native_complete_and_truncation_checks": True,
        })
    output = {
        "id": "P27-resource6-native-fixtures033",
        "elf_sha256": hashlib.sha256(args.elf.read_bytes()).hexdigest(),
        "fixture_generator_sha256": hashlib.sha256(Path(__file__).read_bytes()).hexdigest(),
        "fixtures": results,
        "limits": ["Synthetic structural fixtures; no hardware defaults, privacy policy, Unicode policy or visible result."],
    }
    args.output.write_text(json.dumps(output, indent=2) + "\n")
    print(json.dumps({"fixtures": len(results), "sha256": hashlib.sha256(args.output.read_bytes()).hexdigest()}))


if __name__ == "__main__":
    main()
