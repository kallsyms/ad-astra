#!/usr/bin/env python3
"""Compare the complete original selected admissions of the closed order trial."""

import hashlib
import json
import sys
from pathlib import Path

from close_reference_order_trial_002 import CASE, PAIR, ROOT

sys.path.insert(0, str(ROOT / "evidence/cases/eq-native-dye-channel-roster-001/audit-tools"))
from collect_scalar_case import differences


def main():
    phases = {}
    for phase in ("A", "B", "A2"):
        folder = CASE / ("phase-" + phase)
        closure = json.loads((folder / "closure.json").read_text())
        evidence = json.loads((folder / "native-evidence.json").read_text())
        if not closure["native_reference_qualified"] or not closure["qualified_pair_readable"]:
            raise RuntimeError("original native/reference and visual pair gates must qualify")
        original = evidence["full_admissions"][0]
        if any(row["body_sha256"] != original["body_sha256"] for row in evidence["full_admissions"]):
            raise RuntimeError("full selected body changed within a phase")
        phases[phase] = {"closure": closure, "selected": original,
                         "all_resource_children": evidence["all_resource_children"],
                         "configuration_lines": evidence["configuration_lines"]}
    a = phases["A"]["selected"]
    b = phases["B"]["selected"]
    a2 = phases["A2"]["selected"]
    expected = [
        {"path": "/3/value/1/value/93/0/value/3/value", "before": 0x80000000 + 57, "after": 0x80000000 + 40},
        {"path": "/3/value/1/value/95/0/value/3/value", "before": 0x80000000 + 40, "after": 0x80000000 + 57},
    ]
    changes = differences(a["native_fields"], b["native_fields"])
    if changes != expected:
        raise RuntimeError("unexpected full selected differences: " + json.dumps(changes))
    if a["body_hex"] != a2["body_hex"]:
        raise RuntimeError("full original selected A2 body did not restore")
    old_body, new_body = bytes.fromhex(a["body_hex"]), bytes.fromhex(b["body_hex"])
    if len(old_body) != len(new_body):
        raise RuntimeError("selected body lengths differ")
    bits = [bit for bit in range(len(old_body) * 8)
            if ((old_body[bit // 8] ^ new_body[bit // 8]) >> (7 - bit % 8)) & 1]
    ordinary_signatures = {}
    for phase, value in phases.items():
        ordinary_signatures[phase] = sorted([
            (row["parent_type"], row["parent_key"], row["token"], row["key"], row["body_bytes"], row["body_sha256"])
            for row in value["all_resource_children"]
            if not (row["token"] == "eb4b8439" and row["body_sha256"] == value["selected"]["body_sha256"])
        ])
    other_children_held = ordinary_signatures["A"] == ordinary_signatures["B"] == ordinary_signatures["A2"]
    record = {
        "method": "Original complete native selected admissions decoded independently from the exact ELF, plus original visual receipts and closed SQLite comparisons.",
        "phases": phases, "full_selected_A_to_B": changes,
        "full_selected_changed_bits": bits, "full_selected_A_equals_A2": True,
        "all_remaining_S7b_child_signature_multisets_equal": other_children_held,
        "remaining_S7b_child_signatures": ordinary_signatures,
        "visual_cells": {phase: value["closure"]["visual_observation"].get("item_cells") for phase, value in phases.items()},
        "header": {"value": 59, "held": True, "independent_visible_meaning_claimed": False},
        "pair": {key: {"slot": row[0], "kind": row[1], "A": row[2], "B": row[3], "A2": row[2]} for key, row in PAIR.items()},
        "limits": [
            "Exact actual tooltip/grid observations decide a visible ordering result; publication alone is not visual proof.",
            "A's target corrections were separate standard calls after its initial continuous flow. B/A2 place the same physical inputs in one continuous standard flow; timing differs and no input-mode or stall-cause claim is made.",
            "NextItemOrder stays59. Its allocation/eviction source role does not gain a separate visual pass from this per-entry control.",
        ],
    }
    path = CASE / "independent-order-evidence.json"
    with path.open("x") as stream:
        stream.write(json.dumps(record, indent=2) + "\n")
    print(json.dumps({"full_selected_A_to_B": changes, "changed_bits": bits,
                      "full_A2_restored": True, "other_S7b_children_held": other_children_held,
                      "visual_cells": record["visual_cells"],
                      "selected": {phase: {key: value["selected"][key] for key in ("frame_order", "body_bytes", "body_sha256")}
                                   for phase, value in phases.items()},
                      "evidence_sha256": hashlib.sha256(path.read_bytes()).hexdigest()}, indent=2))


if __name__ == "__main__":
    main()
