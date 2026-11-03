#!/usr/bin/env python3
"""Decode actual dispatcher outputs using the pristine native descriptors."""

import argparse
import dataclasses
import hashlib
import json
from pathlib import Path
import sys


def field(fields, offset):
    matches = [item for item in fields if item["offset"] == offset]
    assert len(matches) == 1 and matches[0]["present"]
    return matches[0]["value"]


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    for name in ("input", "tools", "elf", "output"):
        parser.add_argument("--" + name, type=Path, required=True)
    args = parser.parse_args()
    sys.path.insert(0, str(args.tools))
    from decode_bap_schema_bits import read_fields
    from offline_schema_record import NativeSchemaReader
    from resolve_bap7b_descriptors import ElfImageClient
    from verify_bubble_roundtrip import Bits

    sha = lambda path: hashlib.sha256(path.read_bytes()).hexdigest()
    assert sha(args.elf) == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    source = json.loads(args.input.read_text())
    assert source["characters_after"] == 0
    rows = source["rows"]
    assert [row["token"] for row in rows] == [0x00CD, 0x01F7, 0x00CD, 0x01F7]
    client = ElfImageClient(args.elf, 0x10000)
    native = NativeSchemaReader(client)
    decoded, profile_sequences = [], []
    descriptor_rows = []
    for handle in (0x80801827, 0x80801825, 0x80801796, 0x80801941):
        _, root = client.schema_root_for_handle(handle)
        descriptor_rows.append({"handle": f"{handle:08x}", "root": f"{root:08x}",
                                "fields": [dataclasses.asdict(item) for item in read_fields(client, root)]})
    for row in rows:
        token = row["token"]
        raw = bytes.fromhex(row["response_hex"])
        assert bytes.fromhex(row["request_hex"]) == token.to_bytes(2, "big")
        assert row["response_id"] == 0x0B
        assert row["request_context"] == row["response_context"]
        assert int.from_bytes(raw[:2], "big") == 200
        assert int.from_bytes(raw[2:4], "big") == token
        handle = 0x80801827 if token == 0x00CD else 0x80801825
        bits = Bits(raw[4:])
        record = native.read(bits, handle)
        consumed = bits.pos
        padding = len(raw[4:]) * 8 - consumed
        assert 1 <= padding <= 8 and bits.u(padding) == 0
        if token == 0x00CD:
            assert field(record, "0") == 1  # Native application result bias1.
            summary = field(record, "8")
            account_key, sequence = None, None
        else:
            completion = field(record, "0")
            assert field(completion, "0") == 1
            sequence = field(completion, "4") - 0x80000000
            profile_sequences.append(sequence)
            account_key = field(record, "8")
            assert account_key == int(source["account_key_hex"], 16)
            summary = field(record, "18")
        server_time = field(summary, "8")
        assert row["started_unix"] <= server_time <= row["finished_unix"]
        decoded.append({"token": f"{token:04x}", "schema": f"{handle:08x}",
                        "context": row["response_context"], "account_key": account_key,
                        "sequence": sequence, "server_time": server_time,
                        "body_bits": consumed, "zero_padding_bits": padding,
                        "native_record": record})
    assert profile_sequences == [0x123, 0x124]
    assert source["next_generated_sequence"] == 0x1250
    result = {"status": "four_actual_dispatcher_outputs_native_decoded",
              "input_sha256": sha(args.input), "elf_sha256": sha(args.elf),
              "descriptor_roots": descriptor_rows, "decoded": decoded,
              "limits": ["Two-byte requests exercise discriminator routing only.",
                         "No client or visual behavior was exercised.",
                         "Summary UnlockFlags semantics, policy values and native visible context remain unqualified."]}
    args.output.write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps({"status": result["status"], "outputs": len(decoded), "output": str(args.output)}))


if __name__ == "__main__":
    main()
