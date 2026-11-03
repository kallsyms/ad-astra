#!/usr/bin/env python3
"""Index named native exports separately from Go fields and runtime cases."""

import collections
import hashlib
import json
from pathlib import Path


ROOT = Path("progress_logs/2026-10-26-visual-semantics")
CLAIM_LABELS = {"native_named_claim_requires_causal_trial", "unresolved_named_native_claim"}
IDENTITY_SCENARIOS = {
    "native_status_cadence", "native_damage_impulse", "native_damage_response",
    "native_damage_rules", "native_restoration", "native_restoration_unresolved",
    "native_death_request", "native_section_reduction", "native_damage_capacity",
    "native_shield_priority",
}


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def reviewed_source_versions(hashes):
    ledger_path = ROOT / "inventory/root-native-resource-adjudications.jsonl"
    ledger = [json.loads(line) for line in ledger_path.read_text().splitlines() if line.strip()]
    assert all(row["review_status"] == "accepted-source-only" and row["reviewer"] == "root" for row in ledger)
    receipt_path = ROOT / "identity/conditional-operator-byte-source-review.json"
    receipt = json.loads(receipt_path.read_text())
    versions = {}
    for file, expected in hashes.items():
        current = digest(Path(file))
        version = {"frozen_sha256": expected, "current_sha256": current, "changed": current != expected}
        if current != expected:
            assert file == "tools/package_encounter_graph.py"
            assert expected == receipt["frozen_source_sha256"]
            assert current == receipt["current_source_sha256"][file]
            approvals = [row for row in ledger if row.get("source_sha256", {}).get(file) == expected
                         and "identity/conditional-operator-byte-source-review.json" in row.get("evidence", [])]
            assert approvals, "Current decoder revision needs explicit accepted root evidence"
            version["source_revision_receipt"] = str(receipt_path.relative_to(ROOT))
            version["source_revision_receipt_sha256"] = digest(receipt_path)
            version["root_accepted_proposal_ids"] = [row["proposal_id"] for row in approvals]
        versions[file] = version
    return ledger_path, ledger, versions


def main():
    path = ROOT / "actors/native-export-inventory.json"
    document = json.loads(path.read_text())
    hashes = {row["path"]: row["sha256"] for row in document["sources"]}
    ledger_path, ledger, source_versions = reviewed_source_versions(hashes)
    claims = [row for row in document["fields"] if row["classification"] in CLAIM_LABELS]
    assert len(claims) == 105
    records = {}
    for row in claims:
        records[row["id"]] = {
            "id": row["id"], "namespace": "native-resource-export-claim",
            "kind": "native_export_field", "source": row["source"],
            "source_sha256": hashes[row["source"]["path"]],
            "inventory_location": "actors/native-export-inventory.json#/fields/" + str(document["fields"].index(row)),
            "function": row["function"], "name": row["key"],
            "claim": row["claimed_meaning"], "units": row.get("units"),
            "owner_scenario_hint": row.get("scenario"),
            "original_classification": row["classification"],
            "role_review": "Named native claim retained for actual reader/consumer review. An offline exporter is not itself a rendered field; not-served alone is not an exclusion.",
            "visual_status": "not-run", "existing_semantic_case_links": [],
            "policy": "Separate native source namespace, not a Go AST ID, new canonical runtime case or mandatory independent causal trial.",
        }
    enum_values = []
    for group_index, group in enumerate(document["enums"]):
        file, line = group["source"].rsplit(":", 1)
        for value_index, value in enumerate(group["values"]):
            record = {
                "id": value["case_id"], "namespace": "native-resource-export-enum",
                "kind": "native_enum_value", "source": {"path": file, "line": int(line)},
                "source_sha256": hashes[file], "enum_group": group["id"],
                "name": value["label"], "value": value["value"],
                "owner_scenario_hint": group["scenario"],
                "inventory_location": f"actors/native-export-inventory.json#/enums/{group_index}/values/{value_index}",
                "role_review": "Preserve exact named value and native binding review; offset-context labels may still have unknown semantic roles.",
                "visual_status": "not-run", "existing_semantic_case_links": [],
                "policy": "No Go census entry, automatic case creation or visual status promotion.",
            }
            records[record["id"]] = record
            enum_values.append(record)
    assert len(enum_values) == 22 and len(records) == 127
    current_map_path = ROOT / "identity/native-resource-fixture-evidence-002.json"
    current_map = json.loads(current_map_path.read_text())["current_occurrences"]
    for item in current_map:
        assert item["id"] in records and item["expression_unchanged"]
        assert item["frozen_source"] == records[item["id"]]["source"]
        records[item["id"]]["current_source"] = item["current_source"]
        records[item["id"]]["current_occurrence_evidence"] = str(current_map_path.relative_to(ROOT))
    reviewed = set()
    for row in ledger:
        for identifier in row["source_ids"]:
            assert identifier in records, "Unknown native source ID: " + identifier
            record = records[identifier]
            assert row["namespace"] == record["namespace"]
            assert identifier not in reviewed, "Duplicate accepted native source disposition"
            reviewed.add(identifier)
            record["source_review"] = row
            record["existing_semantic_case_links"] = row.get("semantic_case_ids", [])
            record["role_review"] = row["proposed_classification"]
            record["visual_status"] = "not-run"
    for record in records.values():
        version = source_versions[record["source"]["path"]]
        record["source_version"] = version
        if not version["changed"]:
            record["current_source"] = record["source"]
    consumer_definitions = {}
    for reference in sorted({path for row in ledger for path in row.get("definition_refs", [])}):
        definition_path = ROOT / reference
        definition_file = json.loads(definition_path.read_text())
        for definition in definition_file["cases"]:
            owner = definition.get("canonical_owner", definition_file["owner"])
            identifier = owner + "::" + definition["case_id"]
            assert identifier not in consumer_definitions
            assert set(definition["source_ids"]) <= records.keys()
            consumer_definitions[identifier] = {
                "namespace": "native-resource-source-consumer-definition",
                "source": reference, "source_sha256": digest(definition_path),
                "original_definition": definition,
                "policy": "Existing source-consumer definition only; not a master runtime case, automatic trial or visual promotion.",
            }
    definition_links = {link for row in ledger for link in row.get("semantic_case_ids", [])}
    runtime_reviews_path = ROOT / "inventory/root-result-reviews.jsonl"
    runtime_reviews = [json.loads(line) for line in runtime_reviews_path.read_text().splitlines() if line.strip()]
    runtime_cases = {identifier for row in runtime_reviews for identifier in row.get("case_ids", [])}
    family_context = {"squad_routing (existing family; no per-occurrence runtime alias invented)"}
    unresolved_links = sorted(definition_links - consumer_definitions.keys() - runtime_cases - family_context)
    for record in records.values():
        record["typed_consumer_links"] = []
        for link in record["existing_semantic_case_links"]:
            if link in consumer_definitions:
                namespace = "native-resource-source-consumer-definition"
            elif link in runtime_cases:
                namespace = "existing-scoped-runtime-case"
            elif link in family_context:
                assert record["owner_scenario_hint"] == "squad_routing"
                namespace = "source-family-context-no-canonical-case"
            else:
                namespace = "unresolved-consumer-label"
            record["typed_consumer_links"].append({"label": link, "namespace": namespace,
                                                   "visual_status_change": False})
    provenance = {"path": str(path.relative_to(ROOT)), "sha256": digest(path),
                  "source_files": hashes, "source_versions": source_versions,
                  "unapproved_source_hash_mismatches": [],
                  "source_review_ledger": str(ledger_path.relative_to(ROOT)),
                  "source_review_ledger_sha256": digest(ledger_path)}
    index = {"source": provenance, "records": records,
             "source_consumer_definitions": consumer_definitions,
             "scope": "105 named native export occurrences and22 named enum values; all658 original export roles remain in the source inventory.",
             "source_review": {"accepted_source_ids": len(reviewed), "pending_source_ids": sorted(set(records) - reviewed),
                               "visual_status_change": False},
             "limits": ["Named native claims remain obligations even when server code does not publish them.",
                        "Source/provenance/computed geometry bookkeeping stays distinct from a native gameplay field.",
                        "Existing package/consumer evidence must be joined by exact binding, never matching names alone.",
                        "No claim of127 independent experiments or visual verification."]}
    output = ROOT / "inventory/native-resource-claim-index.json"
    output.write_text(json.dumps(index, indent=2) + "\n")
    summary = {"index": str(output.relative_to(ROOT)), "index_sha256": digest(output),
               "native_named_field_occurrences": 105, "native_named_enum_values": 22,
               "original_export_occurrences_all_roles": len(document["fields"]),
               "field_claims_by_owner_scenario_hint": dict(collections.Counter(row["scenario"] for row in claims)),
               "source": provenance, "accepted_source_review_ids": len(reviewed),
               "pending_field_occurrences": sum(row["kind"] == "native_export_field" and row["id"] not in reviewed for row in records.values()),
               "pending_enum_values": sum(row["kind"] == "native_enum_value" and row["id"] not in reviewed for row in records.values()),
               "reviewed_roles": dict(collections.Counter(records[identifier]["role_review"] for identifier in reviewed)),
               "source_consumer_definitions": len(consumer_definitions),
               "unresolved_source_definition_links": unresolved_links,
               "existing_scoped_runtime_crosslinks": sorted(definition_links & runtime_cases),
               "source_family_context_labels": sorted(definition_links & family_context),
               "status": "Accepted source-role/consumer review is distinct from visual evidence; all native visual statuses remain not-run."}
    (ROOT / "inventory/native-resource-claims-summary.json").write_text(json.dumps(summary, indent=2) + "\n")
    assigned_fields = [row for row in claims if row["source"]["path"] == "tools/package_encounter_graph.py"
                       and row["scenario"] in IDENTITY_SCENARIOS]
    assigned_enums = [row for row in enum_values if row["enum_group"] in {
        "nativeenum.damage_crossing_mode", "nativeenum.restoration_mode"}]
    assignment = {"owner": "identity", "source": provenance,
                  "scope": "Coherent status/damage/restoration claims from package_encounter_graph.py, plus its2 named enum domains.",
                  "field_source_ids": [row["id"] for row in assigned_fields],
                  "enum_source_ids": [row["id"] for row in assigned_enums],
                  "records": assigned_fields, "enum_records": assigned_enums,
                  "review_requirements": [
                      "Read exact decoding and available package/native consumer evidence; distinguish actual native parameters from computed geometry/export bookkeeping.",
                      "Unknown result_flag4/8 names or raw offsets stay explicit unknowns unless a semantic consumer is established.",
                      "Retain actual named retail meaning even if the server does not publish the field.",
                      "Source associations/definitions only; no runtime, visual promotion or trial per source occurrence.",
                  ]}
    assignment_path = ROOT / "inventory/native-resource-review-identity-001.json"
    if assignment_path.exists():
        previous = json.loads(assignment_path.read_text())
        assert previous["field_source_ids"] == assignment["field_source_ids"]
        assert previous["enum_source_ids"] == assignment["enum_source_ids"]
    else:
        assignment_path.write_text(json.dumps(assignment, indent=2) + "\n")
    print(json.dumps({"records": len(records), "field_claims": len(claims), "enum_values": len(enum_values),
                      "identity_fields": len(assigned_fields), "identity_enum_values": len(assigned_enums),
                      "accepted_source_reviews": len(reviewed), "pending_fields": summary["pending_field_occurrences"]}))


if __name__ == "__main__":
    main()
