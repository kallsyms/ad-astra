"""Independently decode the retained fixture projection with native descriptors."""

import copy
import hashlib
import json
from pathlib import Path
import struct
import sys

REPO = Path(__file__).resolve().parents[4]
sys.path.insert(0, str(REPO / "tools"))
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient
from verify_bubble_roundtrip import Bits


def field(fields, offset):
    return next(item for item in fields if item["offset"] == offset)


def value(fields, offset):
    item = field(fields, offset)
    assert item["present"]
    return item["value"]


def main():
    here = Path(__file__).resolve().parent
    source = here / "projection020.json"
    data = json.loads(source.read_text())
    elf = REPO / ".d1/ps3-capture/EBOOT.1.24.ca.elf"
    elf_sha = hashlib.sha256(elf.read_bytes()).hexdigest()
    assert elf_sha == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    native = NativeSchemaReader(ElfImageClient(elf, 0x10000))
    records = []

    def decode(raw, handle, label, generated=False):
        body = raw[4:] if generated else raw
        bits = Bits(body)
        result = native.read(bits, handle)
        consumed = bits.pos
        padding = len(body) * 8 - consumed
        assert 0 <= padding <= (8 if generated else 7)
        assert bits.u(padding) == 0
        records.append({"label": label, "schema": f"{handle:08x}",
                        "bytes": len(raw), "native_bits": consumed,
                        "zero_padding_bits": padding,
                        "sha256": hashlib.sha256(raw).hexdigest()})
        return result

    selected = decode(bytes.fromhex(data["selected_hex"]), 0x80801714, "selected")
    assert not field(selected, "6a10")["present"]
    history = value(selected, "5000")
    assert value(history[296], "1") == 3
    false_slots = [106, 107, 477, 478, 479, 480, 481, 482]
    assert all(value(history[index], "1") == 1 for index in false_slots)
    metadata = value(selected, "6da4")
    assert value(metadata, "0") - 0x80000000 == 40
    assert value(metadata, "4") - 0x80000000 == 300
    world = decode(bytes.fromhex(data["world_hex"]), 0x808017FD, "world")
    metrics = value(world, "30")
    floating = {offset: struct.unpack(">f", value(metrics, offset).to_bytes(4, "big"))[0]
                for offset in ("4", "8", "c")}
    assert value(metrics, "0") - 0x80000000 == 40
    assert floating == {"4": 40.0, "8": 50.0, "c": 300.0}
    level = next(row for row in data["progressions"] if row["DefinitionIndex"] == 117)
    assert level["Values"] == [346000, 0, 0]
    controls = {"summary_hex": [], "profile_hex": []}
    bodies = {key: [] for key in controls}
    for leg in data["legs"]:
        expected = 1 if leg["phase"] == "B" else 2
        for key, handle, offset, token in [
            ("summary_hex", 0x80801827, "8", 0x00CD),
            ("profile_hex", 0x80801825, "18", 0x01F7),
        ]:
            raw = bytes.fromhex(leg[key])
            assert raw[:4] == bytes.fromhex("00c8") + token.to_bytes(2, "big")
            parsed = decode(raw, handle, leg["phase"] + ":" + key, generated=True)
            state = value(parsed, offset)
            assert value(state, "8") == 1793556000
            flags = value(value(state, "3c"), "4")
            decoded_flags = []
            for row in flags:
                entry = value(row, "4")
                decoded_flags.append((value(entry, "0") - 0x8000, value(entry, "2") - 1))
            assert dict(decoded_flags) == {0xE9: expected, 0xEB: 2, 3407: 2}
            normalized = copy.deepcopy(parsed)
            normal_flags = value(value(value(normalized, offset), "3c"), "4")
            for row in normal_flags:
                entry = value(row, "4")
                if value(entry, "0") - 0x8000 == 0xE9:
                    field(entry, "2")["value"] = 3
            controls[key].append(normalized)
            bodies[key].append(raw)
    differences = {}
    for key, rows in controls.items():
        assert rows[0] == rows[1] == rows[2]
        assert bodies[key][0] == bodies[key][2]
        changed = [index for index in range(len(bodies[key][0]) * 8)
                   if (bodies[key][0][index // 8] ^ bodies[key][1][index // 8])
                   & (1 << (7 - index % 8))]
        assert len(changed) == 1
        differences[key] = changed
    result = {
        "id": "RuntimeUnlockFlag-Status-full-native020", "status": "PASS",
        "source_sha256": hashlib.sha256(source.read_bytes()).hexdigest(),
        "canonical_ELF_sha256": elf_sha, "complete_native_records": records,
        "source0_projection": "Selected field15/native+6a10 absent; nested+84 would own the flag vector counted at+6a94. No source0 flag override is emitted in this fresh fixture projection.",
        "discovery296": 3, "held_false_completion_checkpoint_slots": false_slots,
        "cached_level": 40, "fractional_level": 40.0, "LevelMetric": 50.0,
        "Light": 300.0, "progression117_values": level["Values"],
        "summary_and_profile_companions_held": True, "sole_flag": "0x00e9",
        "native_statuses": [2, 1, 2], "changed_bits_in_complete_generated_bodies": differences,
        "limits": "Offline retained-fixture qualification only. Generated server records are not retail captures or a live effective-state read. Actual authenticated initial resources and the other Director gates still require the normal runtime preflight; no visible or enum-domain result is claimed.",
    }
    output = here / "projection-native020.json"
    with output.open("x") as stream:
        json.dump(result, stream, indent=2)
        stream.write("\n")
    print(json.dumps({"status": "PASS", "native_records": len(records),
                      "changed_bits": differences,
                      "sha256": hashlib.sha256(output.read_bytes()).hexdigest()}))


if __name__ == "__main__":
    main()
