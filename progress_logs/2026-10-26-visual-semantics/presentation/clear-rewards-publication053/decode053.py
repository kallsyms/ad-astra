"""Decode the exact current-codec hint alternatives using pristine native schemas."""

import argparse
import copy
import hashlib
import json
from pathlib import Path
import sys


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--repo", required=True, type=Path)
    parser.add_argument("--directory", required=True, type=Path)
    args = parser.parse_args()
    sys.path.insert(0, str(args.repo / "tools"))
    from offline_schema_record import NativeSchemaReader
    from resolve_bap7b_descriptors import ElfImageClient
    from verify_bubble_roundtrip import Bits

    native = NativeSchemaReader(ElfImageClient(
        args.repo / ".d1/ps3-capture/EBOOT.1.24.ca.elf", 0x10000))
    originals = json.loads((args.directory / "selected-original-payloads001.json").read_text())
    outputs = json.loads((args.directory / "actual-codec-output001.json").read_text())
    unique, cases, original_fields = {}, [], {}

    def decode(row):
        body = bytes.fromhex(row["payload_hex"])
        digest = hashlib.sha256(body).hexdigest()
        bits = Bits(body)
        assert bits.u(1) == 0 and bits.u(1) == 1
        fields = native.read(bits, 0x808008D0)
        assert bits.pos == row["bits"]
        padding = len(body) * 8 - bits.pos
        assert 0 <= padding <= 7 and bits.u(padding) == 0
        player_list = fields[0]["value"]
        assert player_list[0]["value"] == 1
        player = player_list[1]["value"][0][0]["value"]
        assert len(player) == 4
        reward = player[3]
        count = reward["value"][0]["value"] if reward["present"] else None
        control = copy.deepcopy(fields)
        control[0]["value"][1]["value"][0][0]["value"][3] = "REWARDS_OPTIONAL_VECTOR"
        unique.setdefault(digest, dict(bits=row["bits"], zero_padding_bits=padding,
                                       complete_native_fields=fields))
        return digest, control, reward["present"], count

    for row in originals["rows"]:
        digest, control, present, count = decode(row)
        assert digest == row["payload_left_aligned_sha256"]
        assert present and count == (0 if row["frame"] == 1930 else 2)
        original_fields[row["frame"]] = (digest, control)

    for row in outputs:
        digest, control, present, count = decode(row)
        expected_digest, expected_control = original_fields[row["original_frame"]]
        assert control == expected_control
        if row["name"] == "nil_false_omits":
            assert not present and count is None and digest != expected_digest
        else:
            assert present and count == (0 if row["original_frame"] == 1930 else 2)
            assert digest == expected_digest
        cases.append(dict(name=row["name"], original_frame=row["original_frame"],
                          payload_sha256=digest, bits=row["bits"],
                          native_rewards_present=present, native_reward_count=count,
                          all_other_native_fields_presence_held=True,
                          byte_identical_to_original=digest == expected_digest))

    result = dict(status="all eight current-codec alternatives completely decoded",
                  canonical_ELF_sha256="c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8",
                  decoder_sha256=hashlib.sha256(Path(__file__).read_bytes()).hexdigest(),
                  cases=cases, unique_complete_native_records=unique,
                  limits=["Source publication contract only; no native ClearRewards Boolean exists.",
                          "The original P04 intervention supplied a nonnil empty Rewards vector with the hint false; no live hint intervention is inherited.",
                          "No visual status, quantity, item kind, award policy or sibling source is promoted."])
    output = args.directory / "complete-native-decode001.json"
    output.write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps(dict(status=result["status"], cases=len(cases),
                          unique_records=len(unique), output=str(output))))


if __name__ == "__main__":
    main()
