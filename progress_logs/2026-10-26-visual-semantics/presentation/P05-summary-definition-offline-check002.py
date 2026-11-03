#!/usr/bin/env python3
"""One-off readonly metadata guards and selector invariance check."""

import copy
import hashlib
import importlib.util
import json
from pathlib import Path
import struct


HERE = Path(__file__).resolve().parent
SOURCE = HERE / "P05-read-summary-definition002.py"
spec = importlib.util.spec_from_file_location("summary_definition", SOURCE)
reader = importlib.util.module_from_spec(spec)
spec.loader.exec_module(reader)
CHARACTER = "2000000011f35ec8"


class Memory:
    def __init__(self):
        self.words = {0x01896D50: 0x100000, 0x100000: 0x200000,
                      0x200010: 0x400000, 0x200030: 0x1000, 0x200034: 0,
                      0x300104: 1, 0x310104: 2, 0x401008: 0, 0x402008: 0, 0x403008: 0,
                      0x300110: 1, 0x300120: int(CHARACTER[:8], 16),
                      0x300124: int(CHARACTER[8:], 16), 0x30012C: 23,
                      0x304580: 3, 0x3105CC: 0, 0x403028: 23, 0x40302C: 0xC4}
        self.bytes = {}
        self.reads = []
        self.drift = False
        self.seed_reads = 0
        for index in range(23):
            self.words[0x300130 + 4 * index] = 0
            row = 0x403100 + 20 * index
            for offset in (0, 4, 8):
                self.words[row + offset] = 0x1000 + index + offset
            self.bytes[row + 12] = 0
            # Synthetic groups only; these do not establish authored membership.
            self.bytes[row + 13] = 1 if index in (4, 10) else 2 if index in (17, 21) else 0
        for offset in range(0, 0x30, 4):
            self.words.setdefault(0x403000 + offset, 0)

    def read(self, operation, address):
        self.reads.append((operation, address))
        if address == 0x3105CC:
            self.seed_reads += 1
            if self.drift and self.seed_reads > 1:
                return 1
        return (self.bytes if operation == "read8" else self.words)[address]


CATALOG = {"sensors": [
    {"key": reader.COMMON, "variant": 15, "index": 0, "auth_schema": "808008d0",
     "resource_address": 0x300000, "sensor_address": 0x401000},
    {"key": reader.COMMON, "variant": 16, "index": 3, "auth_schema": "808008a3",
     "resource_address": 0x310000, "sensor_address": 0x402000}]}
passed = []
memory = Memory()
assert reader.resolve(memory, 3) == 0x403000
negative = 0x80AA3D87
negative_table = 0x200000 + 0x551 * 64
negative_slot = 0x500000 + (negative & 0x1FFF) * 0x1000
memory.words.update({negative_table + 0x10: 0x500000,
                     negative_table + 0x30: 0x1000, negative_table + 0x34: 0,
                     negative_slot + 8: 0})
assert reader.resolve(memory, negative) == negative_slot
assert ("read32", 0x200000 + 0x151 * 64 + 0x10) not in memory.reads
# Independent exact values from the refused live asset-slot snapshot, before
# its wrapped target was dereferenced. Native clrldi32 yields72053060.
memory.words.update({negative_table + 0x10: 0x40729180,
                     negative_table + 0x30: 16, negative_table + 0x34: 0xFFFFFFFF,
                     0x407469F8: 0xCE6F3990})
assert reader.resolve(memory, negative) == 0x72053060
try:
    reader.resolve(memory, 0xFFFFFFFF)
except ValueError:
    passed.append("native positive3/negative80aa3d87 bank indices and absent sentinel")
else:
    raise AssertionError("absent handle accepted")
snapshot = reader.definition_snapshot(memory, CATALOG, CHARACTER)
assert snapshot["descriptor_count"] == 23 and snapshot["seed_signed"] == 0
assert snapshot["rows"][10]["group_raw"] == 1
passed.append("exact typed F15/F16, character, bounded definition and stable seed")

for name, change in [
    ("wrong selected character", lambda m: m.words.__setitem__(0x300124, 123)),
    ("absent definition handle", lambda m: m.words.__setitem__(0x304580, 0xFFFFFFFF)),
    ("oversized descriptor vector", lambda m: m.words.__setitem__(0x403028, 65)),
    ("seed drift during read", lambda m: setattr(m, "drift", True)),
    ("invalid relative pointer", lambda m: m.words.__setitem__(0x40302C, 0x80000000))]:
    memory = Memory()
    change(memory)
    try:
        reader.definition_snapshot(memory, CATALOG, CHARACTER)
    except ValueError:
        passed.append(name + " refused")
    else:
        raise AssertionError(name + " accepted")

duplicate = copy.deepcopy(CATALOG)
duplicate["sensors"].append(copy.deepcopy(duplicate["sensors"][0]))
try:
    reader.definition_snapshot(Memory(), duplicate, CHARACTER)
except ValueError:
    passed.append("duplicate typed controller refused")
else:
    raise AssertionError("duplicate controller accepted")

vector = [0.0] * 23
vector[10] = 6
a = reader.selected_indices(snapshot["rows"], 0, vector)
vector[10] = 3
b = reader.selected_indices(snapshot["rows"], 0, vector)
assert a == b and a["1"]["index"] == 10
vector[4] = .25
assert reader.selected_indices(snapshot["rows"], 0, vector)["1"]["index"] == 4
passed.append("synthetic6/3 invariant weights; independent nonzero competitor changes selection")
print(json.dumps({"status": "passed", "source_sha256": hashlib.sha256(SOURCE.read_bytes()).hexdigest(),
                  "checks": passed, "limit": "Synthetic readonly memory/descriptor fixtures and static algorithm only; no current row groups, category or render acceptance."}, indent=2))
