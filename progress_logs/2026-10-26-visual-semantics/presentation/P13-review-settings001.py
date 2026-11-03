#!/usr/bin/env python3
"""Offline native-schema audit of P13 settings writes; no game process."""
import hashlib
import json
from pathlib import Path
import sys

SOURCE = Path("/tmp/d1-visual-semantics-20261026/presentation-rewards-v3-source")
sys.path.insert(0, str(SOURCE / "tools"))
from analyze_story_sensors import frames
from decode_bap_schema_bits import ElfImageClient
from offline_schema_record import NativeSchemaReader
from verify_bubble_roundtrip import Bits

BASE = Path("/mnt/srv/tmp/d1-visual-semantics-20261026/presentation/trial-001/server/closed-nux-qual001")
TRACE = BASE / "decrypted_bap.jsonl"
ELF = Path("/mnt/srv/tmp/d1-visual-semantics-20261026/infrastructure/re-source/EBOOT.1.24.ca.elf")
OUTPUT = BASE / "settings-native-review001.json"


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def leaves(value, path=()):
    found = []
    if isinstance(value, list):
        for index, child in enumerate(value):
            found.extend(leaves(child, path + (index,)))
    elif isinstance(value, dict) and "present" in value:
        if isinstance(value["value"], list):
            found.extend(leaves(value["value"], path))
        elif value["present"]:
            found.append({"path": list(path), "offset": value["offset"], "value": value["value"]})
    return found


def main():
    assert digest(TRACE) == "a4c47fc6aecb8b16ead51ca7c5841d8435d480cce3731d23e5cf711b30574a16"
    assert digest(ELF) == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    native = NativeSchemaReader(ElfImageClient(ELF, 0x10000))
    rows = []
    for connection, frame in frames(TRACE):
        payload = bytes.fromhex(frame["payload_hex"])
        if frame["id"] != 10 or payload[:2] != bytes.fromhex("02bd"):
            continue
        reader = Bits(payload[2:])
        fields = native.read(reader, 0x80801716)
        consumed = reader.pos
        remaining = (len(payload)-2)*8-consumed
        assert 0 <= remaining <= 7 and reader.u(remaining) == 0
        rows.append({"connection": connection, "frame": frame["frame_order"],
                     "time_unix": frame["frame_ts"], "payload_bytes": len(payload),
                     "payload_sha256": hashlib.sha256(payload).hexdigest(),
                     "native_fields": fields, "present_leaves": leaves(fields),
                     "native_bits": consumed, "padding_bits": remaining})
    result = {"trace": {"path": str(TRACE), "sha256": digest(TRACE)},
              "elf_sha256": digest(ELF), "schema": "80801716", "settings_writes": rows,
              "limit": "Raw present native settings leaves only; no tutorial/banner meaning inferred."}
    assert not OUTPUT.exists()
    OUTPUT.write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps({"output": str(OUTPUT), "sha256": digest(OUTPUT),
                      "writes": [{key: row[key] for key in ["frame", "time_unix", "payload_bytes", "present_leaves"]} for row in rows]}))


if __name__ == "__main__":
    main()
