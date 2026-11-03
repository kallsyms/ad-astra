#!/usr/bin/env python3
"""Pin the direct named-map derivative and its two exact authored candidates."""

import copy
import hashlib
import json
from pathlib import Path

from inspect_cui_program import Program
from resolve_bap7b_descriptors import ElfImageClient


def main():
    own = Path(__file__).resolve().parent
    root = own.parents[4]
    prior = own / "preview-root-source005.json"
    result = copy.deepcopy(json.loads(prior.read_bytes()))
    result["prior_contract_sha256"] = hashlib.sha256(prior.read_bytes()).hexdigest()
    result["scope"] = "Direct typed screen named-map lookup; full authored local signature required before provider follow."
    result["prior_snapshot"] = "preview-read-result017.json: finite tree refused; no absence finding."
    client = ElfImageClient(root / ".d1/ps3-capture/EBOOT.1.24.ca.elf", 0x10000)
    for name, address, size in [("named_collection_lookup", 0x00E948EC, 0x90),
                                ("screen_metadata_uid", 0x018E62B8, 8)]:
        raw = b"".join(client.read("read32", a).to_bytes(4, "big")
                       for a in range(address, address + size, 4))
        result["raw_spans"].append({"name": name, "start": f"{address:08x}",
                                    "bytes": size, "hex": raw.hex(),
                                    "sha256": hashlib.sha256(raw).hexdigest()})
    programs = []
    for tag, expected_sha in [("80822083", "f135abceb96599fd3ba70b9649c13a3a9819e6e4599239cc7a5a23086929f937"),
                               ("8082200f", "36ce70c6b8ea567cb80d3dc366634c9e944a0f1610ddb330535070a42a2fdbd5")]:
        path = root / f".d1/visual-audit-working/account-offers009/{tag}_ref-80802dd5_type-10_subtype-00.bin"
        raw = path.read_bytes()
        assert hashlib.sha256(raw).hexdigest() == expected_sha
        decoded = Program(raw).inspect()
        base = max(child["start"] + child["count"] for child in decoded["children"])
        preview = next(item for item in decoded["widgets"]
                       if item["class_uid"] == "5c3d6b4e5b48dce2")
        # Component0 is the source screen/context. The compiled component IDs
        # for declared widgets follow the child ranges and this implicit root.
        target = base + preview["local_index"] + 1
        inputs = [binding for binding in decoded["bindings"]
                  if binding["source_component"] == 0
                  and binding["destination_component"] == target]
        assert len(inputs) == 1
        binding = inputs[0]
        assert [(p["code"], p["argument"]) for p in binding["source_path"]["pairs"]] == [(0x60B, 0)]
        assert [(p["code"], p["argument"]) for p in binding["destination_path"]["pairs"]] == [(1, 0)]
        programs.append({"tag": tag, "sha256": expected_sha,
                         "local_component_count": len(decoded["widgets"]),
                         "preview_local_index": preview["local_index"],
                         "preview_binding_component_id": target,
                         "components": [{"name_hash": int(item["instance_name_hash"], 16),
                                         "uid": item["class_uid"]} for item in decoded["widgets"]],
                         "source0_preview_binding": binding,
                         "source0_preview_binding_raw32": raw[binding["offset"]:binding["offset"] + 32].hex()})
    result["authored_programs"] = programs
    result["named_collection_edge"] = {
        "screen_vtable": "013ef568", "screen_metadata": "018e62b0",
        "collection_pointer_offset": "34", "array_offset": "4c", "count_offset": "54",
        "parent_offset": "8", "component_name_offset": "14", "preview_name": "2dbb28ac",
        "prior_source": "../re-character-progression-values-001/widget-native-exposure009-member-addendum001.json",
        "prior_actual_root": "../re-character-progression-values-001/rahool-context-runtime001-result.json",
        "qualification": "Only the exact c_screen type; named resolver00e948ec and same prior qualified collection edge. No collection-order/component-index equivalence."
    }
    result["read_contract"].update(maximum_screens=16, maximum_collection_parents_per_screen=4,
                                   maximum_entries_per_collection=512, maximum_total_named_visits=2048,
                                   child_tree_traversal=False,
                                   authored_guard="One unique complete local name/UID multiset before provider follow; map supersets allowed. This is a structural authored match, not a live compiled-program pointer/hash.")
    result["limits"] = [
        "No new runtime or absence/non-use finding. Source0 packed060b/property1 meaning and actual invocation remain unqualified.",
        "A full named-component signature supports the authored match; it is not a sampled compiled-program pointer/revision or final selected-armor receiver attribution.",
        "Widget+B8 and payload+44 remain opaque. No embedded follows, guest calls/writes, controller input or heap scan.",
        "Prefer one read by presentation's sole controller at an ordinary Character preview after its primary test; no new boot solely for this reader."
    ]
    output = own / "preview-named-source006.json"
    with output.open("x") as stream:
        stream.write(json.dumps(result, indent=2) + "\n")
    print(output, hashlib.sha256(output.read_bytes()).hexdigest())


if __name__ == "__main__":
    main()
