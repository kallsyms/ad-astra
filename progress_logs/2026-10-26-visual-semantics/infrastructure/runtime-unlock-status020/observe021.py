"""Qualify actual authenticated cold Crota resources without live requests."""

import argparse
import hashlib
import json
from pathlib import Path
import struct
import sys

HERE = Path(__file__).resolve().parent
REPO = HERE.parents[3]
sys.path.insert(0, str(REPO / "tools"))
from analyze_bap7b_capture import parse_bap7b_payload
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient
from verify_bubble_roundtrip import Bits
from decode020 import field, value


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--trace", type=Path, required=True)
    parser.add_argument("--identity", type=Path, required=True)
    parser.add_argument("--phase", choices=["A", "B", "A2"], required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    identity = json.loads(args.identity.read_text())
    assert identity["identity_preflight_passed"]
    role = identity["roles"][0]
    assert role["account"] == "generated-destination"
    assert role["character_key"] == "2000000011f35ec8"
    connection = role["connection_index"]
    raw_trace = args.trace.read_bytes()
    prefix = raw_trace[:raw_trace.rfind(b"\n") + 1]
    frames = [json.loads(line) for line in prefix.splitlines()]
    frames = [row for row in frames if row.get("kind") == "bap_frame"
              and row.get("direction") == "server_to_client"
              and row.get("conn_index") == connection]
    elf = REPO / ".d1/ps3-capture/EBOOT.1.24.ca.elf"
    elf_sha = hashlib.sha256(elf.read_bytes()).hexdigest()
    assert elf_sha == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    native = NativeSchemaReader(ElfImageClient(elf, 0x10000))
    records = []

    def decode(raw, schema, row, label, generated=False, envelope=None):
        body = raw[4:] if generated else raw
        bits = Bits(body)
        parsed = native.read(bits, schema)
        consumed = bits.pos
        padding = len(body) * 8 - consumed
        assert 0 <= padding <= (8 if generated else 7)
        assert bits.u(padding) == 0
        record = {"label": label, "schema": f"{schema:08x}",
                  "frame_order": row["frame_order"], "context": row["context"],
                  "frame_ts": row["frame_ts"], "conn_index": connection,
                  "body_hex": raw.hex(), "sha256": hashlib.sha256(raw).hexdigest(),
                  "native_bits": consumed, "zero_padding_bits": padding}
        if envelope is not None:
            record["resource_envelope"] = envelope
        records.append(record)
        return parsed

    expected_status = 1 if args.phase == "B" else 2
    generated = []
    for token, schema, offset, label in [
        (0xCD, 0x80801827, "8", "summary"),
        (0x1F7, 0x80801825, "18", "profile"),
    ]:
        matches = [row for row in frames if row["id"] == 0x0B
                   and row["payload_hex"].startswith("00c8" + f"{token:04x}")]
        assert matches, label
        row = matches[0]
        parsed = decode(bytes.fromhex(row["payload_hex"]), schema, row, label, True)
        state = value(parsed, offset)
        flags = value(value(state, "3c"), "4")
        native_flags = []
        for flag in flags:
            entry = value(flag, "4")
            native_flags.append([value(entry, "0") - 0x8000, value(entry, "2") - 1])
        assert len(native_flags) == len(dict(native_flags))
        assert dict(native_flags) == {0xE9: expected_status, 0xEB: 2, 3407: 2}
        generated.append({"label": label, "native_flags": native_flags,
                          "ServerTime": value(state, "8")})

    candidates = {"selected": [], "world": []}
    for row in frames:
        if row["id"] != 0x7B:
            continue
        for parent in parse_bap7b_payload(row, bytes.fromhex(row["payload_hex"])):
            if parent.parent_key != 0x400000000ABAD13F:
                continue
            for child in parent.children:
                if child.key != 0x2000000011F35EC8:
                    continue
                if parent.parent_type == 4 and child.token == 0xEB4B8439:
                    candidates["selected"].append((row, child))
                if parent.parent_type == 0 and child.token == 0x30D274D2:
                    candidates["world"].append((row, child))
    parsed_resources = {}
    for label, schema in [("selected", 0x80801714), ("world", 0x808017FD)]:
        assert candidates[label], label
        row, child = max(candidates[label], key=lambda pair: len(pair[1].payload))
        envelope = {"parent_type": child.parent_type,
                    "parent_key": f"{child.parent_key:016x}",
                    "child_key": f"{child.key:016x}", "token": f"{child.token:08x}",
                    "sequence": child.sequence, "flags": child.flags}
        parsed_resources[label] = decode(child.payload, schema, row, label,
                                         envelope=envelope)
    selected = parsed_resources["selected"]
    assert not field(selected, "6a10")["present"]
    history = value(selected, "5000")
    assert len(history) == 2048
    assert value(history[296], "1") == 3
    false_slots = [106, 107, 477, 478, 479, 480, 481, 482]
    assert all(value(history[index], "1") == 1 for index in false_slots)
    metadata = value(selected, "6da4")
    assert value(metadata, "0") - 0x80000000 == 40
    assert value(metadata, "4") - 0x80000000 == 300
    metrics = value(parsed_resources["world"], "30")
    assert value(metrics, "0") - 0x80000000 == 40
    floating = {offset: struct.unpack(">f", value(metrics, offset).to_bytes(4, "big"))[0]
                for offset in ("4", "8", "c")}
    assert floating == {"4": 40.0, "8": 50.0, "c": 300.0}
    result = {"id": "actual-Crota-cold-resources021", "phase": args.phase,
              "status": "PASS", "trace_prefix_bytes": len(prefix),
              "trace_prefix_sha256": hashlib.sha256(prefix).hexdigest(),
              "identity_sha256": hashlib.sha256(args.identity.read_bytes()).hexdigest(),
              "canonical_ELF_sha256": elf_sha, "records": records,
              "generated": generated, "source0_owner_absent": True,
              "history296_encoded3_native2": True,
              "held_false_history_encoded1_native0": false_slots,
              "level": 40, "Light": 300, "world_metrics": floating,
              "limits": "Actual emitted complete resources only; no direct client effective-map read, UI or whole enum-domain claim."}
    with args.output.open("x") as stream:
        json.dump(result, stream, indent=2)
        stream.write("\n")
    print(json.dumps({"phase": args.phase, "status": "PASS", "records": len(records),
                      "native_e9": expected_status,
                      "sha256": hashlib.sha256(args.output.read_bytes()).hexdigest()}))


if __name__ == "__main__":
    main()
