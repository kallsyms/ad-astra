#!/usr/bin/env python3
"""Consume complete offline Roster records through the pinned native schema."""
import hashlib
import json
from pathlib import Path
import sys

REPO = Path(__file__).resolve().parents[4]
sys.path.insert(0, str(REPO / "tools"))
from analyze_bap7b_capture import parse_bap7b_payload
from decode_bap_schema_bits import BitReader
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient


class Reader(BitReader):
    def u(self, width):
        return self.read_uint(width)


def digest(data):
    return hashlib.sha256(data).hexdigest()


base = Path(__file__).resolve().parent
source = base / "producer002.json"
producer = json.loads(source.read_text())
elf = REPO / ".d1/ps3-capture/EBOOT.1.24.ca.elf"
assert digest(elf.read_bytes()) == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
native = NativeSchemaReader(ElfImageClient(elf, 0x10000))
rows = []
for observation in producer:
    payload = bytes.fromhex(observation["roster_hex"])
    envelope = Reader(payload)
    assert envelope.u(16) == 200 and envelope.u(16) == 0xce
    assert envelope.u(5) == 3
    body = bytes(envelope.u(8) for _ in range(envelope.u(16)))
    padding = envelope.remaining()
    assert 0 <= padding < 8 and envelope.u(padding) == 0
    parents = parse_bap7b_payload({}, body)
    assert len(parents) == 1 and parents[0].parent_type == 3
    cards = [c for c in parents[0].children
             if c.token == 0x7d473c17 and c.key == int(observation["character_key"], 16)]
    assert len(cards) == 1
    card = cards[0]
    reader = Reader(card.payload)
    tree = native.read(reader, 0x80801954)
    consumed = reader.nbit
    padding = reader.remaining()
    assert 0 <= padding < 8 and reader.u(padding) == 0
    chest = tree[4]["value"][6]["value"][3][0]["value"]
    pairs = [[entry[0]["value"][0]["value"] - 128,
              entry[0]["value"][1]["value"] - 32768]
             for entry in chest[5]["value"]]
    expected = [[d["channel"], d["color"]] for d in observation["resolved"]]
    assert pairs == expected + [[-1, -1]] * 3
    assert chest[0]["value"] == int(observation["item_key"], 16)
    assert chest[1]["value"] == 0x80d3
    assert chest[2]["value"] - 32768 == -1
    assert chest[3]["value"] - 32768 == 197
    rows.append(dict(name=observation["name"], parent=3, token="7d473c17", schema="80801954",
                     path="4.6[3].0.5", card_bytes=len(card.payload),
                     card_sha256=digest(card.payload), consumed_bits=consumed,
                     padding_bits=padding, pairs=pairs,
                     input=observation["input"], stored=observation["stored"],
                     warnings=observation["warnings"]))

assert rows[0]["pairs"] == rows[1]["pairs"]
historical = json.loads((base.parent / "re-item-dye-channel-001/material-consumer004/actual-wire-native027.json").read_text())
assert rows[0]["pairs"] == historical["phases"][0]["pairs"]
# Production canonicalizes unique lookup slots. The historical B card kept
# input row order; compare the explicit lookup map, not byte equality.
assert dict(rows[2]["pairs"][:3]) == dict(historical["phases"][1]["pairs"][:3])
out = dict(status="six_complete_offline_native_roster_cards_decoded", producer_sha256=digest(source.read_bytes()),
           canonical_ELF_sha256=digest(elf.read_bytes()), decoder_address_delta=0x10000,
           cards=rows, historical_A_exact_six_palette_pairs=True,
           historical_B_same_three_unique_lookup_assignments=True,
           historical_B_record_order_and_instance_identity_not_equal=True,
           limits=["Fresh synthetic imported instance and character; no new native UI observation.",
                   "Historical027 supplies an independently qualified palette recipient, not an observation of this provider input.",
                   "Unknown/duplicate dye inputs warn and keep definition defaults; the whole item import is not rejected.",
                   "Import fidelity/customization warnings are retained separately from dye-validation warnings."])
path = base / "native-proof001.json"
path.write_text(json.dumps(out, indent=2) + "\n")
print(json.dumps(dict(output=str(path.relative_to(REPO)), sha256=digest(path.read_bytes()), cards=len(rows))))
