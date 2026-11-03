#!/usr/bin/env python3
"""Inspect two exact child inputs in the existing executed358 witness."""

import hashlib
import json
from pathlib import Path

ROOT = Path(__file__).resolve().parents[4]
HERE = Path(__file__).resolve().parent


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def write_new(name, value):
    path = HERE / name
    if path.exists():
        raise RuntimeError(f"refusing to replace {path}")
    path.write_text(json.dumps(value, indent=2) + "\n")
    return {"path": name, "sha256": sha(path)}


def main():
    original_join = json.loads((HERE / "source-role-join001.json").read_text())
    sources = []
    for row in original_join["executed_current_sources"]:
        current = sha(ROOT / row["path"])
        if current != row["sha256"]:
            raise RuntimeError(f"executed/current source drift: {row['path']}")
        sources.append({"path": row["path"], "sha256": current,
                        "executed358_equals_current": True})

    cases = [
        (948, "sym_73ff66d30875a3ed246df13c", "Hash", "uint32", '`json:"objectiveHash"`'),
        (949, "sym_c8eea2ac3ed0e27a27f54aca", "Progress", "*int32", '`json:"progress"`'),
    ]
    frozen = {}
    for raw in (ROOT / "progress_logs/2026-10-26-visual-semantics/inventory/go-symbols.jsonl").read_bytes().splitlines():
        row = json.loads(raw)
        if row.get("id") in {c[1] for c in cases}:
            frozen[row["id"]] = {"record": row, "raw_record_sha256": hashlib.sha256(raw).hexdigest()}
    fields = []
    source_text = (ROOT / "v2/internal/identity/client.go").read_text()
    for index, symbol, name, kind, tag in cases:
        row = frozen[symbol]["record"]
        assert (row["package"], row["owner"], row["name"], row["type"], row["tag"]) == (
            "identity", "ItemObjective", name, kind, tag)
        matching = [line.strip() for line in source_text.splitlines()
                    if line.strip().startswith(name + " ") and kind in line and tag in line]
        assert len(matching) == 1
        fields.append({"case_id": "equipment::" + symbol, "source_id": symbol,
                       "owner_pointer": f"equipment/inventory.json#/declarations/{index}",
                       "current_declaration": matching[0], **frozen[symbol]})

    importer = (ROOT / "v2/internal/db/import_quests.go").read_text()
    assignments = [
        "byHash[o.Hash] = o",
        "o, ok := byHash[d.Hash]",
        "values[n] = min(*o.Progress, d.Target)",
    ]
    for assignment in assignments:
        assert assignment in importer

    records = json.loads((HERE / "producer-records001.json").read_text())
    decode = json.loads((HERE / "native-decode001.json").read_text())
    results = []
    by_case = {}
    for record in records:
        objectives = json.loads(record["provider_json"])["inventory"]["buckets"]["Item"][0]["items"][0]["objectives"]
        assert all(o["isComplete"] is False for o in objectives)
        item = {"case": record["case"], "provider_order": objectives,
                "completion_field_held_false": True}
        if record["case"] == "missing-counter-refused":
            assert record["import_result"]["importedItems"] == 0
            assert record["db_progress"] == []
            item["missing_record_item_skipped_without_fabricated_counter"] = True
        else:
            definition = record["quest_definition"]
            by_hash = {o["objectiveHash"]: o["progress"] for o in objectives}
            ordered = [by_hash[o["hash"]] for o in definition["objectives"]] + [0] * 6
            native = decode["summaries"][record["case"]]
            assert ordered == record["db_progress"][0]["values"] == native["root6_values"]
            child = next(c for c in record["children"] if c["token"] == "0eb6ac38" and c["key"] == record["target_key"])
            body = bytes.fromhex(child["body_hex"])
            assert len(body) == 155 and hashlib.sha256(body).hexdigest() == native["target_complete_body_sha256"]
            item.update({"ordered_DB_and_native_root6": ordered,
                         "target_full_body_sha256": native["target_complete_body_sha256"],
                         "retry_idempotent": record["retry_idempotent"],
                         "restart_full_publication_equal": record["restart_full_publication_equal"]})
            by_case[record["case"]] = item
        results.append(item)
    assert by_case["B-reversed"]["target_full_body_sha256"] == by_case["B-canonical"]["target_full_body_sha256"]
    assert all(join["same_root6_256bits"] for join in decode["exact_root6_joins"])

    evidence_names = ["proposal001.json", "source-role-join001.json", "native-decode001.json",
                      "producer-records001.json", "execution001.json", "producer_witness001_test.go.txt"]
    evidence = [{"path": name, "sha256": sha(HERE / name)} for name in evidence_names]
    proof = write_new("child-input-role-proof002.json", {
        "id": "provider-objective-child-input-roles002",
        "date": "2026-11-01",
        "status": "existing_execution_independent_child_assignment_join_passed",
        "new_execution_or_UI": False,
        "exact_frozen_current_fields": fields,
        "executed_current_sources": sources,
        "independent_assignments": assignments,
        "hash_role": "Public objective identity selects the matching installed definition row via byHash[o.Hash] and lookup by d.Hash; provider array position does not select native counter position. Hash is consumed before serialization, not encoded as the root6 counter or claimed equal to native selectors447/448.",
        "progress_role": "The present signed numeric provider amount is assigned into that matched definition row's ordered counter. These executed values are below the installed targets, so the min-clamp boundary itself is not newly tested.",
        "actual_existing_cases": results,
        "reversed_and_canonical_B_complete155B_target_equal": True,
        "historical_exact_256bit_joins": decode["exact_root6_joins"],
        "historical_endpoint": original_join["exact_definition"],
        "historical_review": "root-equipment-quest-counter-historical001",
        "original358_evidence": evidence,
        "limits": [
            "No new native/UI trial or causal claim: current producer is offline and the visible endpoint is the separately accepted historical136 pair.",
            "Only Hash948 selector identity and Progress949 numeric input are reviewed; Complete950 and every other parent child are excluded.",
            "All valid executed records keep isComplete=false and supply progress. Nil-progress/Complete-only/negative/clamp/foreign-hash domains are not newly executed here.",
            "The missing-counter control removes an entire record; it is not relabelled a wrong-hash-only intervention.",
            "Historical136 reused deltas1294/1411/3735 are fully consumed; its malformed initial155B baseline remains excluded.",
            "Historical paired-counter/raw-projection, no final reset image and no fullABA limitations remain; no current native imported-item UI is claimed.",
            "No earned progress, completion/reward policy, root5 ValueSelectors, arbitrary objectives or frozen/current fullitem equivalence is inferred."
        ],
        "production_changes": [], "runtime_actions": [], "owner_changes": []
    })
    proposal = write_new("child-input-role-proposal002.json", {
        "date": "2026-11-01", "status": "exact_two_child_roles_for_root_review",
        "proposed_status": "verified-observational",
        "targets": [{"case_id": f["case_id"], "source_ids": [f["source_id"]],
                     "owner_pointer": f["owner_pointer"],
                     "name": "identity.ItemObjective." + f["record"]["name"],
                     "scope": ("Public objective hash matches the installed Essential Elements row independently of provider array order, selecting the corresponding ordered root6 counter and its previously accepted historical label." if f["record"]["name"] == "Hash" else
                               "Present provider numeric objective progress supplies the matched Essential Elements row's ordered native root6 counter; exact1/0 and2/50 vectors join the previously accepted historical Materials/Arc display endpoint.")}
                    for f in fields],
        "proof": proof,
        "existing_parent_review": "root358/root-provider-objectives001 remains unchanged; these are separate exact child assignments, not inherited parent acceptance.",
        "existing_visible_endpoint": "root136/root-equipment-quest-counter-historical001: Materials1/10→2/10 and Arc0%→10%, exact256root6 bits at1294/1411/3735.",
        "limits": ["Observational input roles only, no newC/UI/earned/completion promotion.",
                   "Hash is a public matching identity, not a native root6 hash payload or selector-number alias.",
                   "Progress amount is per matched objective; no whole quest completion/reward or general scale/clamp claim.",
                   "Complete950 and all other rows, fields and aliases remain unchanged.",
                   "All exact original358/historical136 limits are preserved in the proof."],
        "new_Go_suite": False, "new_UI": False, "runtime_actions": [],
        "owner_inventory_ledger_master_changed": False
    })
    print(json.dumps({"proof": proof, "proposal": proposal}))


if __name__ == "__main__":
    main()
