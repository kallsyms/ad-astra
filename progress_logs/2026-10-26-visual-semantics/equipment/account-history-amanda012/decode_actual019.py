#!/usr/bin/env python3
"""Consume the three complete cold account and selected-character records."""
import hashlib
import json
from pathlib import Path
import sys

REPO = Path(__file__).resolve().parents[4]
sys.path.insert(0, str(REPO / "tools"))
from decode_bap_schema_bits import BitReader
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient


class Reader(BitReader):
    def u(self, width):
        return self.read_uint(width)


base = Path(__file__).resolve().parent
original = base / "actual-records-and-closure018.json"
records = json.loads(original.read_text())
elf = REPO / ".d1/ps3-capture/EBOOT.1.24.ca.elf"
elf_hash = hashlib.sha256(elf.read_bytes()).hexdigest()
assert elf_hash == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
native = NativeSchemaReader(ElfImageClient(elf, 0x10000))
account_trees, account_bodies, selected_bodies, phases = [], [], [], []
for phase in records:
    decoded = {}
    for name, schema in (("account", 0x808018c7), ("selected", 0x80801714)):
        record = phase[name]
        body = bytes.fromhex(record["body_hex"])
        reader = Reader(body)
        tree = native.read(reader, schema)
        consumed = reader.nbit
        padding = reader.remaining()
        assert 0 <= padding < 8 and reader.u(padding) == 0
        decoded[name] = tree
        decoded[name + "_record"] = {
            "frame": record["frame"], "context": record["context"],
            "conn_index": record["conn_index"], "schema": f"{schema:08x}",
            "bytes": len(body), "sha256": hashlib.sha256(body).hexdigest(),
            "consumed_bits": consumed, "zero_padding_bits": padding,
        }
        if name == "account":
            account_trees.append(tree)
            account_bodies.append(body)
        else:
            selected_bodies.append(body)
    account, selected = decoded["account"], decoded["selected"]
    assert account[0]["value"] == 0x400000001abad13f
    assert account[3]["value"] == 0  # complete account arrives before selection
    assert selected[0]["value"] == 0x2000000021f35ec8
    history = [entry[0]["value"] for entry in account[10]["value"]]
    expected = 3 if phase["phase"] == "B" else 1
    assert len(history) == 2560 and history[705] == expected
    layout = selected[8]["value"]
    progressions = {}
    for slot, definition, values in ((5, 117, [348500, 2500, 2500]),
                                     (18, 131, [6000, 0, 0])):
        entry = layout[1]["value"][slot][0]["value"]
        actual_values = [entry[i]["value"] - 0x80000000 for i in range(3)]
        actual_definition = entry[3]["value"] - 32768
        assert actual_values == values and actual_definition == definition
        progressions[str(slot)] = {"definition": actual_definition,
                                   "values": actual_values}
    char_history = selected[11]["value"]
    assert char_history[1570][0]["value"] == 1
    values = [entry[0]["value"] - 0x80000000 for entry in selected[12]["value"]]
    assert len(values) == 1024 and values[57] == -1 and values[65] == 0
    phases.append({
        "phase": phase["phase"], "native_lifetime": phase["native_lifetime"],
        "account": decoded["account_record"], "selected": decoded["selected_record"],
        "history705_raw": expected, "history705_native_decoded": expected - 1,
        "account_history_count": len(history), "held_progressions": progressions,
        "held_character_history1570_raw": 1, "held_values57_65": [-1, 0],
        "zero_claim_requests": not phase["actual_vendor_claim_requests"],
        "no_Jolly_item_acquired": phase["no_Jolly_item_acquired"],
        "final_DB_sha256": phase["final_DB_sha256"],
    })

assert account_bodies[0] == account_bodies[2]
assert selected_bodies[0] == selected_bodies[1] == selected_bodies[2]
differences = []


def compare(left, right, path=()):
    assert type(left) is type(right)
    if isinstance(left, dict):
        assert left.keys() == right.keys()
        for key in left:
            compare(left[key], right[key], path + (key,))
    elif isinstance(left, list):
        assert len(left) == len(right)
        for index, (a, b) in enumerate(zip(left, right)):
            compare(a, b, path + (index,))
    elif left != right:
        differences.append(path)


compare(account_trees[0], account_trees[1])
assert differences == [(10, "value", 705, 0, "value")]
bit_differences = [
    bit for bit in range(len(account_bodies[0]) * 8)
    if ((account_bodies[0][bit // 8] ^ account_bodies[1][bit // 8])
        >> (7 - bit % 8)) & 1
]
assert bit_differences == [70113]
result = {
    "status": "all_six_complete_native_bodies_consumed",
    "original_records_sha256": hashlib.sha256(original.read_bytes()).hexdigest(),
    "canonical_ELF_sha256": elf_hash, "decoder_address_delta": 0x10000,
    "phases": phases, "account_A_equals_A2": True,
    "all_three_selected_bodies_byte_identical": True,
    "sole_A_B_native_tree_difference": differences,
    "sole_A_B_account_body_bit_difference": bit_differences,
    "limits": [
        "Three distinct process lifetimes; not an in-place ABA.",
        "Synthetic access preparation; no earned reputation/intro or quest acceptance.",
        "Only source705/runtime1167 and the observed Amanda Jolly Holliday availability are associated.",
        "The cold complete account has SelectedCharacter0; ordinary later selection binds the same target character.",
        "No direct in-memory account snapshot was needed or claimed.",
    ],
}
out = base / "native-proof019.json"
out.write_text(json.dumps(result, indent=2) + "\n")
print(json.dumps({"output": str(out.relative_to(REPO)),
                  "sha256": hashlib.sha256(out.read_bytes()).hexdigest(),
                  "bodies": 6, "sole_bit": bit_differences}))
