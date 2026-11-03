#!/usr/bin/env python3
"""Retain the non-Go source review backlog without inventing visual cases.

Run against the pinned remote inventories. Repeated syntax bindings are review
groups only; an exact case/source link never certifies the other occurrences.
"""
from __future__ import annotations

import argparse
import collections
import datetime
import hashlib
import json
from pathlib import Path
import re


PYTHON_NAMED_KINDS = {"binding", "attribute_reference", "dictionary_key", "property_reference"}


def lines(path):
    with path.open() as stream:
        for line in stream:
            if line.strip():
                yield json.loads(line)


def pointer_pattern(pointer):
    # The existing presentation review uses * for arrays and exact content keys.
    # Match the census's explicit array/content syntax; retain original review.
    parts = pointer.split("/")
    return "/".join("[*]" if part == "*" else "{content_id}" if re.fullmatch(r"(?:0x)?[0-9a-fA-F]{6,}|-?\d+", part) else part
                    for part in parts)


def source_links(source_ids, index):
    return [{"source_id": source_id, "case_id": case_id,
             "scope": "Exact source association only; no result propagation to this group or its other occurrences."}
            for source_id in sorted(set(source_ids)) for case_id in index.get(source_id, [])]


def javascript_candidate(row, manual, case_index):
    labels = {row.get("name")} | {value for value in row.get("values", []) if isinstance(value, str)}
    refs = []
    for occurrence in row["occurrences"]:
        for label in labels:
            refs.extend(manual.get((row["file"], occurrence["line"], label), []))
    ids = [source_id for occurrence in row["occurrences"] for source_id in occurrence.get("lexical_ids", [])]
    return {
        "id": row["id"], "namespace": "javascript_acorn_binding_candidate", "file": row["file"],
        "kind": row["kind"], "binding": row["binding"], "name": row.get("name"),
        "dynamic": row.get("dynamic", False), "value_count": len(row.get("values", [])),
        "source_occurrence_ids": [item["id"] for item in row["occurrences"]],
        "source_reference_ids": sorted(set(ids)), "occurrences": len(row["occurrences"]),
        "classification": "pending_consumer_semantic_review", "review_owner": "presentation" if refs else "root",
        "owner_basis": "Exact existing pending manual source/line/name record" if refs else "Coordinator triage; domain ownership unresolved",
        "existing_pending_review_refs": sorted(set(refs)), "scoped_case_source_links": source_links(ids, case_index),
        "limit": "Syntax grouping and matching names are not proven serializer/consumer equivalence or independent live cases.",
    }


def json_candidate(row, reviews, case_index):
    refs = reviews.get((row["location"]["file"], row["json_pointer_pattern"]), [])
    dispositions = {review["reader_disposition"] for review in refs}
    classification = "pending_consumer_semantic_review"
    if dispositions == {"source_export_metadata_not_read_by_runtime_struct"}:
        classification = "owner_reviewed_export_metadata_nonvisual"
    elif refs:
        classification = "owner_reviewed_reader_role_semantic_claim_pending"
    if row["kind"] == "content_identity_key":
        classification = "content_key_shape_separate_scope" if not refs else classification
    return {
        "id": row["id"], "namespace": "json_property_pattern", "file": row["location"]["file"],
        "kind": row["kind"], "binding": row["json_pointer_pattern"], "name": row["name"],
        "occurrences": row["occurrences"], "value_count": row.get("scalar_value_count", 0),
        "classification": classification, "review_owner": "presentation" if refs else "root",
        "owner_basis": "Explicit existing JSON reader review" if refs else "Coordinator triage; domain ownership unresolved",
        "existing_reader_reviews": refs, "scoped_case_source_links": source_links([row["id"]], case_index),
        "limit": "Full scalar domains/content identities remain remote; observed values are not automatically named enums or live cases.",
    }


def build(inventory, review_input, output):
    output.mkdir(parents=True, exist_ok=True)
    inputs = json.loads(review_input.read_text())
    case_index = inputs.get("case_source_index", {})
    manual = collections.defaultdict(list)
    for index, row in enumerate(inputs.get("presentation_script_alias_candidates", [])):
        for line in row["lines"]:
            manual[(row["source"], line, row["name"])].append(f"presentation/inventory.json#/script_alias_candidates/{index}")
    json_reviews = collections.defaultdict(list)
    for index, row in enumerate(inputs.get("presentation_json_reader_reviews", [])):
        json_reviews[(row["source"], pointer_pattern(row["json_pointer_pattern"]))].append({
            "source": f"presentation/json-schema-review.json#/{index}",
            "original_pointer": row["json_pointer_pattern"], "reader_disposition": row["reader_disposition"],
        })
    counts, file_counts = collections.Counter(), collections.defaultdict(collections.Counter)
    exact_link_ids, pending_manual_refs, matched_json_refs = set(), set(), set()
    python_groups = {}
    omitted_literals = collections.Counter()
    source_manifest = []
    scope_by_id, scope_by_file = {}, {}
    applied_scope_reviews, scope_hash_mismatches = set(), set()
    frozen_hashes = {}

    def receipt(path):
        data = path.read_bytes()
        source_manifest.append({"path": str(path), "bytes": len(data), "sha256": hashlib.sha256(data).hexdigest()})

    receipt(review_input)
    for name in ("script-schema-file-coverage.json", "javascript-acorn-file-coverage.json"):
        path = inventory / name
        if path.exists():
            receipt(path)
            for row in json.loads(path.read_text()):
                frozen_hashes[row.get("file", row.get("path"))] = row["sha256"]
    for decision in inputs.get("root_scope_adjudications", []):
        if decision.get("reviewer") != "root" or decision.get("review_status") != "accepted-source-only":
            continue
        for source_id in decision.get("source_ids", []):
            scope_by_id[(decision["namespace"], source_id)] = decision
        # A file path can identify provenance for a bounded ID selection.
        # Only an explicit file-wide role (without IDs) covers the rest.
        if decision.get("source_file") and not decision.get("source_ids"):
            scope_by_file[(decision["namespace"], decision["source_file"])] = decision
    queue = output / "supplement-review-queue.jsonl"
    with queue.open("w") as stream:
        def emit(row):
            decision = scope_by_id.get((row["namespace"], row["id"]),
                                       scope_by_file.get((row["namespace"], row["file"])))
            if decision:
                expected = decision.get("source_sha256", {}).get(row["file"])
                if expected is None or frozen_hashes.get(row["file"]) != expected:
                    scope_hash_mismatches.add((decision["proposal_id"], row["file"]))
                else:
                    row["pre_root_scope_classification"] = row["classification"]
                    row["classification"] = decision["proposed_classification"]
                    row["review_owner"] = decision["review_owner"]
                    row["owner_basis"] = "Accepted coordinator source review against the exact frozen file hash"
                    row["root_source_review"] = decision["proposal_id"]
                    row["go_source_aliases"] = decision.get("go_source_ids", [])
                    row["semantic_case_ids"] = decision.get("semantic_case_ids", [])
                    row["source_review_limits"] = decision.get("limits", [])
                    row["source_review_policy"] = "Source disposition/association only; no visual result or independent case creation."
                    applied_scope_reviews.add(decision["proposal_id"])
            counts[(row["namespace"], row["classification"])] += 1
            file_counts[(row["file"], row["namespace"])][row["classification"]] += 1
            for link in row["scoped_case_source_links"]:
                exact_link_ids.add(link["source_id"])
            pending_manual_refs.update(row.get("existing_pending_review_refs", []))
            matched_json_refs.update(item["source"] for item in row.get("existing_reader_reviews", []))
            stream.write(json.dumps(row, separators=(",", ":"), ensure_ascii=False) + "\n")

        path = inventory / "javascript-acorn-candidates.jsonl"
        receipt(path)
        for row in lines(path):
            emit(javascript_candidate(row, manual, case_index))
        path = inventory / "json-expanded/script-schema-symbols.jsonl"
        receipt(path)
        for row in lines(path):
            emit(json_candidate(row, json_reviews, case_index))
        path = inventory / "script-schema-symbols.jsonl"
        receipt(path)
        for row in lines(path):
            if row["language"] != "python":
                continue
            if row["kind"] not in PYTHON_NAMED_KINDS:
                omitted_literals[row["kind"]] += 1
                continue
            key = (row["location"]["file"], row["owner"], row["kind"], row["name"])
            group = python_groups.setdefault(key, [])
            group.append({"id": row["id"], "line": row["location"]["line"], "column": row["location"]["column"]})
        for key, occurrences in sorted(python_groups.items()):
            file, owner, kind, name = key
            digest = hashlib.sha256(json.dumps(key, separators=(",", ":")).encode()).hexdigest()[:24]
            emit({"id": "pyc_" + digest, "namespace": "python_named_syntax_review_group", "file": file,
                  "kind": kind, "binding": owner + "." + name, "name": name, "occurrences": len(occurrences),
                  "source_occurrences": occurrences, "classification": "pending_tool_scope_and_consumer_review",
                  "review_owner": "root", "owner_basis": "Coordinator triage; runtime diagnostic vs offline tool scope unresolved",
                  "scoped_case_source_links": source_links([row["id"] for row in occurrences], case_index),
                  "limit": "Repeated syntax in one function is a review group, not a proven shared semantic field or a live experiment."})
    coverage = [{"file": file, "namespace": namespace, "review_groups": sum(groups.values()),
                 "classifications": dict(groups)} for (file, namespace), groups in sorted(file_counts.items())]
    (output / "supplement-review-file-coverage.json").write_text(json.dumps(coverage, indent=2) + "\n")
    summary = {
        "generated_utc": datetime.datetime.now(datetime.timezone.utc).isoformat(),
        "review_groups_by_namespace_and_classification": [
            {"namespace": namespace, "classification": classification, "rows": count}
            for (namespace, classification), count in sorted(counts.items())],
        "file_namespace_groups": len(coverage), "unique_source_files": len({row["file"] for row in coverage}),
        "javascript_manual_pending_records_matched": len(pending_manual_refs),
        "javascript_manual_pending_records_total": len(inputs.get("presentation_script_alias_candidates", [])),
        "json_reader_records_matched": len(matched_json_refs),
        "json_reader_records_total": len(inputs.get("presentation_json_reader_reviews", [])),
        "direct_case_source_ids_matched": len(exact_link_ids),
        "root_source_review_families_applied": len(applied_scope_reviews),
        "root_source_review_hash_mismatches": [{"proposal_id": identifier, "file": file}
                                                for identifier, file in sorted(scope_hash_mismatches)],
        "python_literal_rows_retained_in_original_census_not_independent_named_groups": dict(omitted_literals),
        "status": "Supplement syntax coverage exists; broad consumer/semantic ownership review is incomplete.",
        "limits": ["No automatic dynamic case creation or visual status promotion.",
                   "Root assignment means unresolved coordinator triage, not completed domain review.",
                   "Pending manual aliases and consumed-reader labels are not proven semantic equivalence.",
                   "Numeric/hex content keys and observed scalar values stay separate from named semantic claims.",
                   "Tests remain in the original separate test census; this queue uses production inputs."],
    }
    for name in ("supplement-review-queue.jsonl", "supplement-review-file-coverage.json"):
        receipt(output / name)
    (output / "supplement-review-summary.json").write_text(json.dumps(summary, indent=2) + "\n")
    (output / "supplement-review-input-manifest.json").write_text(json.dumps(source_manifest, indent=2) + "\n")
    return summary


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--inventory-dir", type=Path, required=True)
    parser.add_argument("--review-input", type=Path, required=True)
    parser.add_argument("--output-dir", type=Path, required=True)
    args = parser.parse_args()
    print(json.dumps(build(args.inventory_dir, args.review_input, args.output_dir), indent=2))


if __name__ == "__main__":
    main()
