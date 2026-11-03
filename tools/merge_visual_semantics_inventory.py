#!/usr/bin/env python3
"""Index explicit domain cases, source dispositions and open handoffs.

This does not certify gameplay. Source review, preflight, aliases and repeated
syntax occurrences never promote a case to a visual result. Only an explicit
case result using a supported status and evidence can carry a positive status.
"""
from __future__ import annotations

import argparse
import collections
import copy
import datetime
import hashlib
import json
from pathlib import Path


LANES = ("identity", "equipment", "environment", "actors", "presentation")
STATUSES = {
    "verified-causal", "verified-observational", "existing-qualified-visual-evidence",
    "misnamed", "inconclusive", "not-run",
}
POSITIVE = STATUSES - {"inconclusive", "not-run"}
REVIEW_FILES = {
    "identity": ("ast-reconciliation.jsonl",),
    "equipment": ("candidate-routing.jsonl", "tail-routing.jsonl", "incoming-handoff-routing.jsonl", "remaining-handoff-review.jsonl"),
    "environment": ("ast-coverage.jsonl", "transferred-review.jsonl", "tail-review.jsonl", "incoming-player-review.jsonl", "incoming-availability-review.jsonl"),
    "actors": ("ast-scope.jsonl", "tail-review.jsonl", "incoming-policy-review.jsonl", "incoming-201-review.jsonl"),
    "presentation": ("source-review.jsonl", "tail-review.jsonl", "handoff-review.jsonl", "container-consumer-links-001.jsonl"),
    "infrastructure": ("tail-review.jsonl", "incoming-review.jsonl"),
}
CASE_ARRAYS = {
    "identity": ("rows",),
    "equipment": ("declarations", "supplement"),
    "environment": ("production_fields", "declared_enum_values", "diagnostic_tool_keys",
                    "diagnostic_camera_modes", "route_pose_aliases", "native_re_fields_not_served"),
    "actors": ("fields", "enums"),
    "presentation": ("fields", "enum_values", "statistic_slots"),
}
CASE_DEFINITION_FILES = {
    "actors": ("loot-pickup-source-case-definitions.json", "source-gap-case-definitions-reviewed-001.json"),
    "environment": ("wire-source-case-definitions.json",),
    "equipment": ("history-source-case-definitions.json", "historical-semantic-cases.json",
                  "generated-response-dispatch-case-definitions.json"),
    "presentation": ("mission-common-policy-cases-001.json",),
}
SOURCE_REVISION_FILES = {
    "identity": ("helmet-source-revision-provenance.json",),
    "equipment": ("0192-rename-provenance.json", "vault-selector-rename-provenance.json"),
    "environment": ("spawn-group-source-revision-provenance.json",),
    "presentation": ("source-revision-provenance.json",),
}
CONSUMER_GROUP_FILES = {"environment": ("container-case-proposals.json",)}
NONVISUAL_LABELS = {
    "nonvisual", "excluded", "codec_structure", "structural_type", "structural_type_or_policy",
    "structural_type_or_source_policy", "runtime_publication_lifecycle", "runtime_or_transport_bookkeeping",
    "connection_identity_metadata", "storage_or_export_container", "storage_or_auth_metadata",
    "provider_or_auth_provenance", "api_only", "supporting-no-independent-visual-parameter",
    "supporting-wire-ownership", "nonvisual-wire-representation", "supporting-publication-guard",
    "no-native-visible-consumer", "nonvisual-content-loading-metadata", "nonvisual-service-configuration",
    "supporting-event-identity", "supporting-roster-policy", "supporting-state", "supporting-wire-ownership-clock",
    "supporting-typed-observation", "server_receipt_lifecycle_or_local_binding", "typed_controller_observation_container",
    "nonvisual_transport_trace_codec_or_metrics", "nonvisual_account_api_envelope_or_guard",
    "nonvisual_producer_graph_context", "supporting_transport_identity_no_independent_display_claim",
    "nonvisual_excluded", "protocol_selector_excluded",
    "excluded_nonvisual", "server_bookkeeping_or_local_structure", "server_bookkeeping_or_transport",
    "server_bookkeeping", "structural_wire_sequence", "server_publication_receipt",
    "server_lifecycle_proof_alias", "public_population_source_or_receipt", "structural_capacity_or_locator",
}
UNKNOWN_LABELS = {
    "unknown", "unknown_no_semantic_claim", "opaque_request_tail", "no-semantic-name",
    "excluded_unresolved_numeric_name", "excluded-no-semantic-name",
    "raw_enum_unresolved",
    "unknown_semantics_exclusion",
}
CONTENT_LABELS = {
    "content_catalog_structure", "content-metadata-alias", "schema-or-content-key",
    "authored_content_binding_or_reconstruction_policy", "content_identity_or_implementation_bound",
    "individual_content_selector_pending_scope", "content_selector_pending_scope",
    "content_binding_pending_scope", "content_identity_or_protocol_bound",
}
OFFLINE_LABELS = {"offline", "offline_only", "diagnostic-camera-dispatch", "diagnostic-native-pose",
                  "diagnostic-alias", "diagnostic-route-alias"}
NUMERIC_DOMAIN_KINDS = {
    "encoded_domain", "generic_mask_bits_requires_controller_declared_choices",
    "flag_bits_unknown_bits_not_named", "native_enum_domain_named_none_removed_others_unknown",
    "shared_numeric_domain_contexts_PlayerSensorState_ActivityScoreboardTeam_ActivityScoreboardEntry",
}


def json_lines(path):
    return [json.loads(line) for line in path.read_text().splitlines() if line.strip()]


def strings(value):
    if isinstance(value, str):
        yield value
    elif isinstance(value, dict):
        for child in value.values():
            yield from strings(child)
    elif isinstance(value, list):
        for child in value:
            yield from strings(child)


def ast_ids(value):
    return sorted({item for item in strings(value) if item.startswith("sym_") and len(item) == 28})


def evidence_paths(row):
    evidence = []
    for key in ("evidence", "evidence_paths", "current_evidence", "current_run", "result"):
        value = row.get(key)
        if key in {"current_run", "result"} and isinstance(value, dict):
            value = value.get("evidence", value.get("evidence_paths", []))
        if isinstance(value, str):
            evidence.append(value)
        elif isinstance(value, list):
            for item in value:
                if isinstance(item, str):
                    evidence.append(item)
                elif isinstance(item, dict) and isinstance(item.get("path"), str):
                    evidence.append(item["path"])
    return sorted(set(evidence))


def accepted_scope_record(review, status):
    record = {
        "root_review": review["source"],
        "review_id": review.get("review_id"),
        "status": status,
        "covered_source_ids": review.get("covered_ast_ids", review.get("covered_source_ids", [])),
        "accepted_scope": review.get("scope", review.get("acceptance_scope", {})),
        "evidence": evidence_paths(review),
        "remaining_witnesses": review.get("remaining_witnesses", []),
        "not_claimed": review.get("not_claimed", []),
    }
    if "case_target_correction" in review:
        record["case_target_correction"] = copy.deepcopy(review["case_target_correction"])
    return record


def is_accepted_root_review(row):
    return row.get("decision") == "accepted" or (
        row.get("reviewer") == "root" and row.get("status") in STATUSES
        and row.get("decision") not in {"rejected", "needs-more-evidence"}
    )


def root_review_case_keys(row, cases):
    ids = row.get("semantic_case_ids", row.get("case_ids", [row.get("case_id")]))
    keys = []
    for value in ids:
        key = value if value in cases else str(row.get("lane")) + "::" + str(value)
        if key in cases:
            keys.append(key)
    return keys


def correction_ids(value, label):
    if (not isinstance(value, list) or not value
            or any(not isinstance(item, str) or not item for item in value)
            or len(value) != len(set(value))):
        raise ValueError(label + " must be a nonempty list of unique IDs")
    return set(value)


def correction_review_targets(row):
    targets = []
    for key in ("semantic_case_ids", "case_ids", "case_id"):
        if key in row:
            value = [row[key]] if key == "case_id" else row[key]
            targets.append(correction_ids(value, key))
    if not targets or any(value != targets[0] for value in targets[1:]):
        raise ValueError("Case-target correction requires unambiguous original case IDs")
    return targets[0]


def correction_review_sources(row):
    sources = [correction_ids(row[key], key)
               for key in ("covered_ast_ids", "covered_source_ids") if key in row]
    if not sources or any(value != sources[0] for value in sources[1:]):
        raise ValueError("Case-target correction requires unambiguous covered source IDs")
    return sources[0]


def apply_root_case_scope_adjudications(records, cases, ambiguous_case_ids=()):
    """Apply explicit case-only scope without changing source or result reviews.

    Each record covers one exact case's complete frozen AST set. A scope cannot
    create a case, make it dynamically eligible, or transfer a sibling's result.
    Validate the entire input before changing any case.
    """
    required = {"review_id", "reviewer", "decision", "case_id", "covered_source_ids",
                "proposed_classification", "reason", "evidence", "no_status_transfer"}
    result_fields = {"status", "accepted_status", "runtime_status", "case_ids", "semantic_case_ids"}
    review_ids, case_ids = set(), set()
    validated = []
    for record in records:
        if (not isinstance(record, dict) or not required <= record.keys()
                or result_fields & record.keys()):
            raise ValueError("Case scope requires an explicit scope-only root record")
        review_id, case_id = record["review_id"], record["case_id"]
        if (not isinstance(review_id, str) or not review_id.strip()
                or review_id in review_ids):
            raise ValueError("Case scope requires a unique nonempty review_id")
        if (not isinstance(case_id, str) or case_id not in cases
                or case_id in ambiguous_case_ids or case_id in case_ids):
            raise ValueError("Case scope requires one unambiguous existing case_id")
        if (record["reviewer"] != "root" or record["decision"] != "accepted"
                or record["no_status_transfer"] is not True):
            raise ValueError("Case scope requires accepted root review and no_status_transfer")
        source_ids = record["covered_source_ids"]
        if (not isinstance(source_ids, list)
                or any(not isinstance(item, str) or not item for item in source_ids)
                or len(source_ids) != len(set(source_ids))):
            raise ValueError("Case scope covered_source_ids must be a list of unique nonempty IDs")
        covered = set(source_ids)
        if covered != set(cases[case_id]["ast_ids"]):
            raise ValueError("Case scope sources must equal the case's complete frozen AST set")
        if not covered and cases[case_id].get("unresolved_source_ids"):
            raise ValueError("Case scope cannot treat unresolved source IDs as an empty AST set")
        classification = record["proposed_classification"]
        if (not isinstance(classification, str)
                or not (classification in {"unknown", "nonvisual", "offline_only", "content_id",
                                           "external_domain", "static_only"}
                        or (classification.startswith("supporting-")
                            and classification.removeprefix("supporting-")))):
            raise ValueError("Case scope must use an explicit non-promoting classification")
        if (not isinstance(record["reason"], str) or not record["reason"].strip()
                or not isinstance(record["evidence"], list) or not record["evidence"]
                or any(not isinstance(path, str) or not path.strip() for path in record["evidence"])):
            raise ValueError("Case scope requires a reason and evidence paths")
        review_ids.add(review_id)
        case_ids.add(case_id)
        validated.append((case_id, record))

    for case_id, record in validated:
        case = cases[case_id]
        case["prior_case_scope"] = {key: copy.deepcopy(case[key]) for key in (
            "classification", "dynamic_eligible_candidate", "dynamic_eligibility_reason"
        )}
        case["case_scope_adjudication"] = copy.deepcopy(record)
        case["classification"] = record["proposed_classification"]
        case["dynamic_eligible_candidate"] = False
        case["dynamic_eligibility_reason"] = "Exact root case-only scope: " + record["reason"]


def correct_root_review_case_targets(records, cases):
    """Retarget an absent historical case only by explicit root correction.

    The append-only inputs remain intact. The corrected copy then passes through
    the ordinary supersession checks; this adapter cannot create cases or change
    result status, covered sources, or accepted scope.
    """
    corrected = copy.deepcopy(records)
    by_id = collections.defaultdict(list)
    for index, record in enumerate(corrected):
        if record.get("review_id"):
            by_id[record["review_id"]].append((index, record))
    corrected_sources = set()
    fields = {"review_id", "from_case_ids", "to_case_ids", "covered_source_ids"}
    for index, record in enumerate(corrected):
        if "case_target_corrections" not in record:
            continue
        mappings = record["case_target_corrections"]
        if not isinstance(mappings, list) or not mappings:
            raise ValueError("case_target_corrections must be a nonempty list")
        if (record.get("reviewer") != "root" or not is_accepted_root_review(record)
                or record.get("accepted_status", record.get("status")) not in STATUSES
                or len(by_id[record.get("review_id")]) != 1):
            raise ValueError("Case-target correction requires a unique, accepted root replacement")
        reason = record.get("correction_reason")
        if not isinstance(reason, str) or not reason.strip():
            raise ValueError("Case-target correction requires a correction reason")
        replacement_targets = correction_review_targets(record)
        for mapping in mappings:
            if not isinstance(mapping, dict) or set(mapping) != fields:
                raise ValueError("Case-target correction must name review, from/to cases and covered sources")
            target = mapping["review_id"]
            if not isinstance(target, str) or not target:
                raise ValueError("Case-target correction requires a nonempty review ID")
            matches = by_id[target]
            if len(matches) != 1 or matches[0][0] >= index:
                raise ValueError("Case-target correction target must be one unique earlier review: " + target)
            prior = matches[0][1]
            if prior["source"] in corrected_sources:
                raise ValueError("Review case target already corrected: " + target)
            supersedes = record.get("supersedes_review_ids", [])
            if not isinstance(supersedes, list) or target not in supersedes:
                raise ValueError("Case-target correction must explicitly supersede the earlier review")
            if prior.get("reviewer") != "root" or not is_accepted_root_review(prior):
                raise ValueError("Case-target correction target must be an accepted root review")
            from_ids = correction_ids(mapping["from_case_ids"], "from_case_ids")
            to_ids = correction_ids(mapping["to_case_ids"], "to_case_ids")
            if from_ids != correction_review_targets(prior):
                raise ValueError("Case-target correction from IDs must exactly match the earlier review")
            lane_prefix = str(record.get("lane")) + "::"
            if (record.get("lane") not in LANES or prior.get("lane") != record.get("lane")
                    or any(not key.startswith(lane_prefix) or key == lane_prefix for key in from_ids | to_ids)):
                raise ValueError("Case-target correction requires canonical case IDs in the same lane")
            if from_ids.intersection(cases):
                raise ValueError("Case-target correction cannot remove an existing live case")
            if not to_ids.issubset(cases) or not to_ids.issubset(replacement_targets):
                raise ValueError("Case-target correction destination must exist and be targeted by the replacement")
            covered = correction_ids(mapping["covered_source_ids"], "covered_source_ids")
            if covered != correction_review_sources(prior) or covered != correction_review_sources(record):
                raise ValueError("Case-target correction must preserve the exact covered source IDs")
            destination_sources = set()
            for key in to_ids:
                case_sources = set(cases[key]["ast_ids"])
                if not covered.intersection(case_sources):
                    raise ValueError("Case-target correction destination has unrelated source IDs")
                destination_sources.update(case_sources)
            if not covered.issubset(destination_sources):
                raise ValueError("Case-target correction destination must cover all reported source IDs")
            if (prior.get("accepted_status", prior.get("status")) != record.get("accepted_status", record.get("status"))
                    or prior.get("scope", prior.get("acceptance_scope", {}))
                    != record.get("scope", record.get("acceptance_scope", {}))):
                raise ValueError("Case-target correction must preserve result status and accepted scope")
            original_target = {key: prior[key] for key in ("lane", "semantic_case_ids", "case_ids", "case_id") if key in prior}
            for key in ("semantic_case_ids", "case_ids", "case_id"):
                prior.pop(key, None)
            prior["case_ids"] = list(mapping["to_case_ids"])
            prior["case_target_correction"] = {
                "original_target": original_target,
                "corrected_case_ids": list(mapping["to_case_ids"]),
                "covered_source_ids": list(mapping["covered_source_ids"]),
                "corrected_by": record["source"],
                "corrected_by_review_id": record["review_id"],
                "reason": reason,
            }
            corrected_sources.add(prior["source"])
    return corrected


def resolve_root_review_supersessions(records, cases):
    """Withdraw only explicitly named earlier reviews; retain their history."""
    by_id = collections.defaultdict(list)
    for index, record in enumerate(records):
        if record.get("review_id"):
            by_id[record["review_id"]].append((index, record))
    superseded = {}
    for index, record in enumerate(records):
        targets = record.get("supersedes_review_ids", [])
        if not isinstance(targets, list) or any(not isinstance(target, str) or not target for target in targets):
            raise ValueError("supersedes_review_ids must be a list of nonempty review IDs")
        if not targets:
            continue
        if len(targets) != len(set(targets)):
            raise ValueError("Duplicate supersedes_review_ids target: " + record["source"])
        if (record.get("reviewer") != "root" or not is_accepted_root_review(record)
                or record.get("accepted_status", record.get("status")) not in STATUSES
                or len(by_id[record.get("review_id")]) != 1):
            raise ValueError("Review supersession requires a unique, explicit root replacement result")
        reason = record.get("correction_reason", record.get("supersession_reason", record.get("reason")))
        if not isinstance(reason, str) or not reason.strip():
            raise ValueError("Review supersession requires a correction reason")
        replacement_cases = set(root_review_case_keys(record, cases))
        for target in targets:
            matches = by_id[target]
            if len(matches) != 1 or matches[0][0] >= index:
                raise ValueError("Supersession target must be one unique earlier review: " + target)
            prior = matches[0][1]
            prior_cases = set(root_review_case_keys(prior, cases))
            if (prior.get("reviewer") != "root" or not is_accepted_root_review(prior)
                    or not prior_cases or not prior_cases.issubset(replacement_cases)):
                raise ValueError("Replacement must cover every case of the targeted root review: " + target)
            if prior["source"] in superseded:
                raise ValueError("Review already superseded: " + target)
            superseded[prior["source"]] = {"review": record, "reason": reason}
    return superseded


def explicit_status(row):
    observed = []
    for key in ("status", "dynamic_status", "dynamic_result", "native_visual_status", "runtime_status"):
        value = row.get(key)
        if isinstance(value, str):
            observed.append(value)
    if isinstance(row.get("current_run"), dict):
        observed.append(row["current_run"].get("status", ""))
    supported = [value.replace("_", "-") for value in observed if value.replace("_", "-") in STATUSES]
    status = supported[0] if supported else "not-run"
    warning = None
    if status in POSITIVE and not evidence_paths(row):
        warning = "Explicit positive status has no attached result evidence; kept not-run."
        status = "not-run"
    return status, observed, warning


def disposition(label):
    if label in {"supporting-container", "external_domain", "static_only"}:
        return label
    if label in {"supporting_container", "supporting_container_or_content_binding", "supporting_typed_container", "owned_container",
                 "structural-type-no-independent-visual-parameter"}:
        return "supporting-container"
    if label in NONVISUAL_LABELS:
        return "nonvisual"
    if label in UNKNOWN_LABELS:
        return "unknown"
    if label in CONTENT_LABELS:
        return "content_id"
    if label in OFFLINE_LABELS:
        return "offline_only"
    if label in {"transferred", "cross_owner"} or label.startswith("transferred_"):
        return "transferred"
    if label in {"unreviewed", "pending_owner_review", "unresolved_ownership", "<none>"}:
        return "unresolved_ownership"
    return "lane"


def target_owner(row, label):
    for key in ("target_lane", "target_owner", "semantic_owner", "cross_owner", "transfer_to", "target"):
        value = row.get(key)
        if isinstance(value, str):
            return value.removeprefix("visual_semantics_")
    if label.startswith("transferred_"):
        return label.removeprefix("transferred_")
    if label == "cross_owner" and isinstance(row.get("review_owner"), str):
        return row["review_owner"].removeprefix("visual_semantics_")
    return None


def unnamed_numeric_candidate(row, array):
    claim = row.get("claimed_meaning", row.get("claim", row.get("meaning")))
    if row.get("observed_meaning"):
        return False
    if array == "statistic_slots" and claim == "unrecovered statistic meaning":
        return True
    if (row.get("kind") == "enum_value"
            and claim == "Observed public catalog enum code; no unsourced name inferred; native/UI preconditions require individual review"):
        return True
    if row.get("kind") == "boolean_alternatives_unknown_semantics":
        return True
    if row.get("kind") in NUMERIC_DOMAIN_KINDS and claim in {
        "unknown; codec admits value", "native sentinel; meaning unknown",
    }:
        return True
    label = str(row.get("label", ""))
    return array == "enums" and not claim and label.startswith(("unclassified_", "authored_candidate_array_"))


def case_scope(row, array):
    """Use explicit scope statements, never the spelling of an unknown field."""
    label = row.get("classification", row.get("disposition", ""))
    runtime = row.get("runtime_status", "")
    if row.get("kind") in {"type_definition", "type_alias"}:
        return "supporting-container", "Named type container; member claims are reviewed separately."
    if label in UNKNOWN_LABELS or runtime in UNKNOWN_LABELS or row.get("meaning_status") in UNKNOWN_LABELS or row.get("exclusion"):
        return "unknown", "Inventory explicitly leaves this value without a qualified semantic claim."
    if array.startswith("diagnostic_") or array == "route_pose_aliases":
        return "offline_only", "Diagnostic tool or pose control; separate from a served gameplay field."
    if array == "native_re_fields_not_served":
        return "unknown", "Native reverse-engineered field is not served by the current implementation."
    if unnamed_numeric_candidate(row, array):
        return "unknown", "Automatically expanded encodable value/bit without a named semantic claim; retained as a raw domain candidate, not a required live experiment."
    claim = str(row.get("claimed_meaning", row.get("claim", row.get("meaning", ""))))
    if "no visual semantic assigned" in claim.lower():
        return "unknown", "Owner's explicit no-claim statement: " + claim
    if "not separate gameplay state" in claim.lower():
        return "supporting-container", "Owner identifies overlapping raw representation: " + claim
    classification = disposition(label) if label else "lane"
    return classification, "Inventory scope label: " + (label or "domain candidate pending semantic verification")


def case_classification(row, array):
    return case_scope(row, array)[0]


def candidate_cases(lane, document):
    for array in CASE_ARRAYS[lane] + ("supporting_cases",):
        for index, original in enumerate(document.get(array, [])):
            if lane == "equipment" and array == "declarations" and original.get("source_review") != "explicit_contract":
                continue
            if lane == "actors" and array == "enums":
                for value_index, value in enumerate(original.get("values", [])):
                    row = {**original, **value}
                    row["id"] = value.get("case_id", original["id"] + "." + str(value.get("value", value_index)))
                    row.pop("values", None)
                    yield array, index, row
            elif array == "supporting_cases":
                # A cross-domain result has one stable case ID. Its canonical
                # field owner is metadata, not a second copy of the experiment.
                yield array, index, {
                    **original, "kind": "supporting_subcase",
                    "claimed_meaning": original.get("scope", ""),
                    "ast_ids": original.get("source_ast_ids", []),
                    "evidence": [lane + "/" + original["receipt"]] if original.get("receipt") else [],
                }
            else:
                yield array, index, original


def make_case(lane, array, index, row):
    original_id = str(row.get("id", row.get("case_id", row.get("name", f"{array}[{index}]"))))
    status, reported, warning = explicit_status(row)
    classification, scope_reason = case_scope(row, array)
    refs = ast_ids({key: value for key, value in row.items() if key in {
        "id", "ast_id", "ast_ids", "source_ids", "inherited_field_ast_id", "path_witnesses", "source_evidence"
    }})
    result = {
        "case_id": original_id if original_id.startswith(lane + "::") else lane + "::" + original_id,
        "lane": lane,
        "canonical_owner": row.get("canonical_owner", lane),
        "case_role": "supporting_subcase" if array == "supporting_cases" else "semantic_case",
        "visual_scope": row.get("visual_scope"),
        "source_location": row.get("location"),
        "source_review": row.get("source_review"),
        "inventory_id": original_id,
        "inventory_location": f"{lane}/inventory.json#/{array}/{index}",
        "kind": row.get("kind", "enum_value" if "enum" in array else "field"),
        "classification": classification,
        "dynamic_eligibility_reason": scope_reason,
        "status": status,
        "reported_statuses": reported,
        "ast_ids": refs,
        "source_reference_ids": sorted(set(row.get("source_ids", []) + row.get("supplement_source_ids", []))),
        "supplement_ids": list(row.get("supplement_ids", [])),
        "claim": row.get("claimed_meaning", row.get("claim", row.get("meaning", ""))),
        "source_comment": row.get("source_comment"),
        "meaning_status": row.get("meaning_status"),
        "observed_meaning": row.get("observed_meaning"),
        "unnamed_numeric_candidate": unnamed_numeric_candidate(row, array),
        "consumer_hypothesis": row.get("producer_consumer_ref", row.get("units")),
        "symbol": row.get("symbol", row.get("field", row.get("name", original_id))),
        "declared_field_reference": row.get("field") if "enum" in array else None,
        "type": row.get("go_type", row.get("type")),
        "value": row.get("value"),
        "value_claims": row.get("values"),
        "consumer_context": row.get("consumer_context"),
        "producer_consumer": row.get("producer_consumer"),
        "wire_contract": row.get("wire_contract"),
        "scenario": row.get("scenario", row.get("experiment", row.get("controlled_experiment", row.get("contract")))),
        "source": row.get("source", row.get("source_locations", row.get("source_evidence"))),
        "evidence": evidence_paths(row),
        "limits": row.get("limits", row.get("limit", row.get("reason", ""))),
        "result_policy": "No promotion from source names, aliases, preflight, prior mission completion or equal serializers.",
    }
    if row.get("meaning_status") == "native_consumer_claimed_pending_visual" and result["claim"] == "unresolved native offset/property":
        result["claim_annotation_conflict"] = {
            "placeholder_claim": result["claim"],
            "consumer_hypothesis": result["consumer_hypothesis"],
            "policy": "Keep the concrete consumer hypothesis open despite the placeholder description; neither proves native behavior.",
        }
    if warning:
        result["status_warning"] = warning
    return result


def resolve_case_reference(value, owner, cases):
    """Resolve exact IDs across a handoff; never infer a case from its name."""
    if value in cases:
        return value
    preferred = owner + "::" + str(value)
    if preferred in cases:
        return preferred
    matches = [key for key, case in cases.items() if case["inventory_id"] == value]
    return matches[0] if len(matches) == 1 else None


def build_index(root):
    sources, warnings = [], []

    def read(path, lines=False):
        if not path.exists():
            warnings.append("Missing input: " + str(path.relative_to(root)))
            return [] if lines else {}
        data = path.read_bytes()
        sources.append({"path": str(path.relative_to(root)), "sha256": hashlib.sha256(data).hexdigest(), "bytes": len(data)})
        return [json.loads(line) for line in data.splitlines() if line.strip()] if lines else json.loads(data)

    raw = read(root / "inventory/go-symbols.jsonl", True)
    supplement_scope = {}
    for name in ("script-schema-summary.json", "javascript-acorn-summary.json", "json-expanded-summary.json",
                 "supplement-review-summary.json", "native-resource-claims-summary.json"):
        path = root / "inventory" / name
        if path.exists():
            supplement_scope[name] = read(path)
    for name in ("ctx-emit-typed-consumer-review-001.json", "ctx-emit-source-bindings-001.json"):
        path = root / "presentation" / name
        if path.exists():
            read(path)  # Exact typed-reader review/binding provenance, not another case universe.
    declarations = {row["id"]: row for row in raw}
    revision_aliases = collections.defaultdict(list)
    revision_index = {}
    for lane, names in SOURCE_REVISION_FILES.items():
        for name in names:
            path = root / lane / name
            if not path.exists():
                continue
            for item in read(path).get("source_id_mapping", []):
                old_id, new_id = item["old_id"], item["new_id"]
                if old_id not in declarations:
                    warnings.append("Revision alias has no frozen source declaration: " + old_id)
                    continue
                if new_id in declarations and new_id != old_id:
                    warnings.append("Revision alias collides with another frozen declaration: " + new_id)
                    continue
                record = {**item, "source": f"{lane}/{name}",
                          "policy": "Explicit source revision/name association; frozen census and historical result scope remain unchanged."}
                revision_index[new_id] = record
                revision_aliases[old_id].append(record)

    def frozen_source_id(source_id):
        return revision_index.get(source_id, {}).get("old_id", source_id)

    cases, reviews = {}, collections.defaultdict(list)
    ambiguous_case_ids = set()
    inventory_supplements = {}
    for lane in LANES:
        document = read(root / lane / "inventory.json")
        for array, index, row in candidate_cases(lane, document):
            case = make_case(lane, array, index, row)
            if case["case_id"] in cases:
                warnings.append("Duplicate case ID: " + case["case_id"])
                ambiguous_case_ids.add(case["case_id"])
            cases[case["case_id"]] = case
            if array == "supplement":
                inventory_supplements[case["inventory_id"]] = {
                    "id": case["inventory_id"], "namespace": lane + "-inventory-supplement",
                    "inventory_location": case["inventory_location"], "source": case["source"],
                    "value": case["value"], "symbol": case["symbol"],
                }
        for name in ("runtime-semantic-cases.json",) + CASE_DEFINITION_FILES.get(lane, ()):
            case_path = root / lane / name
            if case_path.exists():
                for index, row in enumerate(read(case_path).get("cases", [])):
                    case = make_case(lane, "supplemental_case_definitions", index, row)
                    case["inventory_location"] = f"{lane}/{name}#/cases/{index}"
                    if case["case_id"] in cases:
                        warnings.append("Supplemental case replaces duplicate case ID: " + case["case_id"])
                        ambiguous_case_ids.add(case["case_id"])
                    cases[case["case_id"]] = case
    named_scope_path = root / "equipment/supplement-named-scope.json"
    if named_scope_path.exists():
        for scope in read(named_scope_path).get("rows", []):
            key = "equipment::" + scope["id"]
            if key not in cases:
                warnings.append("Named supplementary scope references absent case: " + key)
                continue
            case = cases[key]
            case["source_enum_scope_review"] = scope
            if scope.get("declared_name") is False:
                case["classification"] = "unknown"
                case["unnamed_numeric_candidate"] = True
                case["dynamic_eligibility_reason"] = "Owner explicitly identifies an unnamed raw numeric code; preserve coverage without another named-enum trial."
            elif scope.get("dimension") == "TierType":
                case["classification"] = "external_domain"
                case["dynamic_eligibility_reason"] = "Explicit rarityNames label belongs to the external inventory model; native definition associations and authoritative tier policies stay separate."
            else:
                identifiers = scope.get("named_go_source_ids", [])
                if not all(identifier in declarations and declarations[identifier]["kind"] == "constant"
                           and int(declarations[identifier]["value"], 0) == scope["value"] for identifier in identifiers):
                    warnings.append("Named enum scope does not match frozen constant/value: " + key)
                    continue
                case["ast_ids"] = sorted(set(case["ast_ids"] + identifiers))

    # Boolean/value rows explicitly identify their owning field. Reuse that
    # exact field binding, retaining each value/context as its own claim.
    for case in cases.values():
        reference = case.get("declared_field_reference")
        parent_id = case["lane"] + "::" + str(reference)
        if not reference or parent_id not in cases or parent_id == case["case_id"]:
            continue
        parent = cases[parent_id]
        case["parent_field_case_id"] = parent_id
        case["ast_ids"] = sorted(set(case["ast_ids"] + parent["ast_ids"]))
        if case["scenario"] is None:
            case["scenario"] = parent["scenario"]
        case["field_binding_policy"] = "Explicit owner field reference; no inheritance of result status or enum meaning."
    executor_path = root / "inventory/runtime-executor-assignments.jsonl"
    if executor_path.exists():
        for line, assignment in enumerate(read(executor_path, True), 1):
            case = cases.get(assignment["case_id"])
            if case is None or case["canonical_owner"] != assignment["canonical_owner"]:
                raise ValueError("Runtime executor assignment must retain an existing canonical case/owner")
            record = {**assignment, "source": f"inventory/runtime-executor-assignments.jsonl:{line}",
                      "policy": "Execution ownership only; canonical ID/owner, case status and native acceptance scope remain unchanged."}
            case.setdefault("runtime_executor_history", []).append(record)
            case["runtime_executor"] = record
    supplement_index = {}
    supplement_path = root / "inventory/supplement-id-index.json"
    if supplement_path.exists():
        supplement_index = read(supplement_path).get("records", {})
    native_claim_path = root / "inventory/native-resource-claim-index.json"
    if native_claim_path.exists():
        supplement_index.update(read(native_claim_path).get("records", {}))
    tool_reference_path = root / "inventory/tool-source-reference-index.json"
    if tool_reference_path.exists():
        supplement_index.update(read(tool_reference_path).get("records", {}))
    supplement_index.update(inventory_supplements)
    for case in cases.values():
        original_ids = sorted(set(case["ast_ids"] + case["source_reference_ids"]))
        case["source_revision_links"] = [revision_index[source_id] for source_id in original_ids if source_id in revision_index]
        case["ast_ids"] = sorted({frozen_source_id(source_id) for source_id in original_ids
                                  if frozen_source_id(source_id) in declarations})
        case["supplement_links"] = [supplement_index[source_id] for source_id in original_ids if source_id in supplement_index]
        case["supplement_ids"] = sorted(set(case["supplement_ids"] + [row["id"] for row in case["supplement_links"]]))
        case["unresolved_source_ids"] = [source_id for source_id in original_ids
                                         if frozen_source_id(source_id) not in declarations and source_id not in supplement_index]
        for source_id in case["unresolved_source_ids"]:
            warnings.append("Source reference is absent from loaded namespaces: " + source_id)
    external_scope_path = root / "inventory/external-display-source-boundary.jsonl"
    if external_scope_path.exists():
        frozen_files = {row["path"]: row["sha256"] for row in read(root / "inventory/go-file-coverage.json")}
        for boundary in read(external_scope_path, True):
            case = cases.get(boundary["case_id"])
            location = boundary["location"]
            if (case is None or case["kind"] != "json_property_occurrence"
                    or case["visual_scope"] != "external_display"
                    or case["source_location"] != location
                    or frozen_files.get(location["file"]) != boundary["source_sha256"]):
                warnings.append("External output boundary does not match frozen case/source: " + boundary["case_id"])
                continue
            case["classification"] = "external_domain"
            case["external_consumer_boundary"] = boundary
            case["dynamic_eligibility_reason"] = "Exact reviewed HTTP/API output-property occurrence; outside native RPCS3 trials. Native aliases and authoritative mutation inputs remain separate."
    for lane, paths in REVIEW_FILES.items():
        for name in paths:
            path = root / lane / name
            if not path.exists():
                continue
            for line, row in enumerate(read(path, True), 1):
                source_id = frozen_source_id(row.get("ast_id", row.get("id")))
                if source_id not in declarations:
                    continue
                label = str(row.get("classification", row.get("disposition", row.get("status", "<none>"))))
                reviews[source_id].append({
                    "owner": lane, "classification": disposition(label), "label": label,
                    "target": target_owner(row, label), "reason": row.get("reason", row.get("review_reason", "")),
                    "semantic_case_ids": row.get("semantic_case_ids", row.get("semantic_ids", row.get("typed_children", []))),
                    "source": f"{lane}/{name}:{line}",
                })
    # The ordered review files progress from the initial roster to its explicit
    # incoming/closure review. Retain all records, but use the receiving owner's
    # latest statement for classification instead of manufacturing a conflict
    # between that owner's preliminary and refined decisions.
    for source_reviews in reviews.values():
        latest = {review["owner"]: review for review in source_reviews}
        for review in source_reviews:
            review["effective"] = review is latest[review["owner"]]

    adjudications = {}
    adjudication_path = root / "inventory/root-scope-adjudications.jsonl"
    if adjudication_path.exists():
        for line, row in enumerate(read(adjudication_path, True), 1):
            source_id = frozen_source_id(row.get("source_id", row.get("ast_id")))
            if source_id in declarations:
                record = {**row, "source": f"inventory/root-scope-adjudications.jsonl:{line}"}
                if not record.get("review_owner"):
                    record["review_owner"] = record.get("owner") or "root"
                    record["review_owner_basis"] = "Explicit owner alias or coordinator root review; no semantic lane inferred."
                adjudications[source_id] = record

    routes = {}
    route_path = root / "inventory/root-handoff-routes.jsonl"
    if route_path.exists():
        for line, row in enumerate(read(route_path, True), 1):
            routes[(row["ast_id"], row["from"], str(row.get("original_to")))] = {
                **row, "source": f"inventory/root-handoff-routes.jsonl:{line}"
            }

    # Case eligibility follows the explicit source review of its own lane.
    # Merely including a struct/type in a domain roster never makes it live.
    for case in cases.values():
        decisions = [adjudications[source_id] for source_id in case["ast_ids"] if source_id in adjudications]
        if decisions and all(item["proposed_classification"] != "lane" for item in decisions):
            if len(decisions) == len(case["ast_ids"]):
                kinds = {item["proposed_classification"] for item in decisions}
                case["classification"] = "unknown" if "unknown" in kinds else sorted(kinds)[0]
                case["scope_adjudications"] = [item["source"] for item in decisions]
                case["dynamic_eligibility_reason"] = "All directly referenced source declarations have root scope adjudications: " + ", ".join(sorted(kinds))
        elif (not case["unnamed_numeric_candidate"]
              and any(item["proposed_classification"] == "lane" for item in decisions)):
            case["classification"] = "lane"
            case["scope_adjudications"] = [item["source"] for item in decisions]
            case["dynamic_eligibility_reason"] = "Root retains at least one concrete source semantic claim; accepted result scopes remain separate."
        if not decisions and case["classification"] == "lane" and case["ast_ids"]:
            own = [review for source_id in case["ast_ids"] for review in reviews[source_id]
                   if review["effective"] and review["owner"] == case["lane"] and review["classification"] != "transferred"]
            classes = {review["classification"] for review in own}
            if classes and "lane" not in classes:
                case["classification"] = "unknown" if "unknown" in classes else sorted(classes)[0]
                case["scope_review_refs"] = [review["source"] for review in own]
                case["dynamic_eligibility_reason"] = "Receiving owner source review excludes an independent live claim: " + ", ".join(sorted(classes))
        case["dynamic_eligible_candidate"] = case["classification"] == "lane"
        case["scope_limit"] = "Eligibility is a reviewed domain candidate, not a fixed acceptance denominator or visual proof."

    # Grouping is source context, not another experiment or a status shortcut.
    # Keep its exact member IDs and the owner's unresolved child obligations.
    consumer_groups = {}
    consumer_groups_by_source = collections.defaultdict(list)
    for lane, names in CONSUMER_GROUP_FILES.items():
        for name in names:
            path = root / lane / name
            if not path.exists():
                continue
            document = read(path)
            for index, group in enumerate(document.get("case_definitions", [])):
                field_cases = [resolve_case_reference(field["semantic_id"], lane, cases)
                               for field in group.get("fields", [])]
                record = {
                    "group_id": group["case_definition"], "source": f"{lane}/{name}#/case_definitions/{index}",
                    "review_scope": document.get("root_review", {}).get("scope", document.get("status")),
                    "related_case_ids": sorted({key for key in field_cases if key is not None}),
                    "remaining_gap": group.get("gap", ""),
                    "policy": "Source consumer/container association only; member classifications, native results and named child obligations remain independent.",
                }
                consumer_groups[record["group_id"]] = record
                for field, key in zip(group.get("fields", []), field_cases):
                    source_id = frozen_source_id(field["ast_id"])
                    if source_id not in declarations:
                        warnings.append("Consumer group references absent source ID: " + source_id)
                    else:
                        consumer_groups_by_source[source_id].append(record)
                    if key is None:
                        warnings.append("Consumer group references absent semantic case: " + field["semantic_id"])
                    else:
                        cases[key].setdefault("source_consumer_groups", []).append(record)

    unlinked_results = []
    for lane in LANES:
        path = root / lane / "case-results.jsonl"
        if not path.exists():
            continue
        for row in read(path, True):
            source_ids = row.get("semantic_case_ids", [row.get("case_id", row.get("inventory_id", row.get("id")))])
            matched = []
            for source_id in source_ids:
                key = source_id if source_id in cases else lane + "::" + str(source_id)
                if key in cases:
                    matched.append(key)
                    status, reported, warning = explicit_status(row)
                    cases[key].update({"status": status, "reported_statuses": reported, "evidence": evidence_paths(row),
                                       "runtime_result": str(path.relative_to(root)), "runtime_limits": row.get("limits", "")})
                    if warning:
                        cases[key]["status_warning"] = warning
            if not matched:
                unlinked_results.append({"lane": lane, "record": row})

    root_result_reviews = collections.defaultdict(list)
    root_review_path = root / "inventory/root-result-reviews.jsonl"
    if root_review_path.exists():
        records = [{**row, "source": f"inventory/root-result-reviews.jsonl:{line}"}
                   for line, row in enumerate(read(root_review_path, True), 1)]
        records = correct_root_review_case_targets(records, cases)
        superseded = resolve_root_review_supersessions(records, cases)
        for record in records:
            row = record
            matched = root_review_case_keys(row, cases)
            for key in matched:
                if record["source"] in superseded:
                    replacement = superseded[record["source"]]
                    historical = accepted_scope_record(record, row.get("accepted_status", row.get("status")))
                    historical.update({"superseded_by": replacement["review"]["source"],
                                       "superseded_by_review_id": replacement["review"]["review_id"],
                                       "correction_reason": replacement["reason"]})
                    cases[key].setdefault("superseded_root_reviews", []).append(historical)
                    continue
                root_result_reviews[key].append(record)
                if is_accepted_root_review(row):
                    normalized = {**row, "status": row.get("accepted_status", row.get("status", "not-run"))}
                    status, reported, warning = explicit_status(normalized)
                    if (status == "verified-observational"
                            and cases[key]["status"] == "verified-causal"
                            and cases[key].get("root_review")
                            and row.get("supersedes_prior_result") is not True):
                        # A later forwarding/recipient association adds its own
                        # scope; it does not revoke an earlier causal endpoint.
                        # Source-ID reviews below retain this review's original
                        # observational strength and exact covered IDs.
                        cases[key].setdefault("additional_accepted_scopes", []).append(
                            accepted_scope_record(record, status))
                        continue
                    if (status == cases[key]["status"] == "verified-causal"
                            and cases[key].get("root_review")
                            and row.get("supersedes_prior_result") is not True
                            and cases[key].get("accepted_scope") != row.get("scope", row.get("acceptance_scope", {}))):
                        # A new causal recipient may become the canonical result
                        # without discarding the earlier recipient's scope.
                        prior = next(review for review in root_result_reviews[key]
                                     if review["source"] == cases[key]["root_review"])
                        cases[key].setdefault("additional_accepted_scopes", []).append(
                            accepted_scope_record(prior, "verified-causal"))
                    cases[key].update({"status": status, "reported_statuses": reported,
                                       "evidence": evidence_paths(row), "root_review": record["source"],
                                       "accepted_claim": row.get("accepted_claim", row.get("acceptance_scope", "")),
                                       "accepted_scope": row.get("scope", row.get("acceptance_scope", {})),
                                       "remaining_witnesses": row.get("remaining_witnesses", []),
                                       "not_claimed": row.get("not_claimed", []),
                                       "naming_followup": row.get("naming_followup"),
                                       "runtime_limits": row.get("limits", "")})
                    if warning:
                        cases[key]["status_warning"] = warning
                    elif status in POSITIVE and cases[key]["unnamed_numeric_candidate"]:
                        cases[key]["classification"] = "lane"
                        cases[key]["dynamic_eligibility_reason"] = "Root accepted a concrete scoped effect for this raw value; other unnamed encodable values remain outside the named-enum queue."
            if not matched:
                unlinked_results.append({"lane": row.get("lane"), "root_review": row})

    case_scope_path = root / "inventory/root-case-scope-adjudications.jsonl"
    if case_scope_path.exists():
        records = [{**row, "source": f"inventory/root-case-scope-adjudications.jsonl:{line}"}
                   for line, row in enumerate(read(case_scope_path, True), 1)]
        apply_root_case_scope_adjudications(records, cases, ambiguous_case_ids)

    for case in cases.values():
        case["dynamic_eligible_candidate"] = case["classification"] == "lane"

    by_ast = collections.defaultdict(list)
    for case in cases.values():
        for source_id in case["ast_ids"]:
            if source_id in declarations:
                by_ast[source_id].append(case)
            else:
                warnings.append("Case references absent AST ID: " + source_id)
    alias_links = collections.defaultdict(list)
    unresolved_alias_links = []
    for source_id in sorted(set(reviews) | set(adjudications)):
        source_reviews = reviews[source_id]
        associations = list(source_reviews)
        decision = adjudications.get(source_id)
        if decision and decision.get("semantic_case_ids"):
            associations.append({"owner": decision["review_owner"], "effective": True,
                                 "semantic_case_ids": decision["semantic_case_ids"], "source": decision["source"]})
        for review in associations:
            if not review["effective"]:
                continue
            values = review["semantic_case_ids"]
            if isinstance(values, str):
                values = [values]
            for value in values:
                key = resolve_case_reference(value, review["owner"], cases)
                link = {"source_id": source_id, "case_reference": value, "review": review["source"],
                        "policy": "Source-owner association only; this does not extend the result's accepted consumer/scene scope."}
                if key is None:
                    unresolved_alias_links.append(link)
                    continue
                link["case_id"] = key
                alias_links[source_id].append(link)
                cases[key].setdefault("source_review_aliases", []).append(link)
                if cases[key] not in by_ast[source_id]:
                    by_ast[source_id].append(cases[key])
    handoffs, indexed = [], []
    for source_id, row in declarations.items():
        effective = [review for review in reviews[source_id] if review["effective"]]
        active = [review for review in effective if review["classification"] != "transferred"]
        linked = by_ast[source_id]
        direct_linked = [case for case in linked if source_id in case["ast_ids"]]
        owners = sorted({case["lane"] for case in direct_linked if case["classification"] == "lane"}
                        | {review["owner"] for review in active if review["classification"] == "lane"})
        review_classes = {review["classification"] for review in active}
        classes = review_classes | {case["classification"] for case in direct_linked}
        if owners:
            classification = "lane"
        elif "unknown" in classes or any(case["classification"] == "unknown" for case in direct_linked):
            classification = "unknown"
        elif "content_id" in classes:
            classification = "content_id"
        elif "offline_only" in classes:
            classification = "offline_only"
        elif "nonvisual" in classes:
            classification = "nonvisual"
        elif "external_domain" in classes:
            classification = "external_domain"
        elif "static_only" in classes:
            classification = "static_only"
        elif "supporting-container" in classes:
            classification = "supporting-container"
        else:
            classification = "unresolved_ownership"
        if source_id in adjudications:
            decision = adjudications[source_id]
            classification = decision["proposed_classification"]
            owners = [decision["review_owner"]] if classification == "lane" else []
        elif row["kind"] in {"type_definition", "type_alias"}:
            classification = "supporting-container"
        source_handoffs = {}
        for review in effective:
            if review["classification"] != "transferred":
                continue
            target = review["target"]
            route = routes.get((source_id, review["owner"], str(target)))
            if route is None:
                alternatives = [value for key, value in routes.items() if key[:2] == (source_id, review["owner"])]
                if len(alternatives) == 1:
                    route = alternatives[0]
            if route is not None:
                target = route["to"]
            terminal = [other for other in active if other["owner"] == target]
            target_cases = [case["case_id"] for case in linked if case["lane"] == target]
            if target is None:
                terminal = [other for other in active if other["owner"] != review["owner"]]
            closed = bool(target and (terminal or target_cases))
            if target is None and terminal:
                closed = True
            if target == "root" and source_id in adjudications:
                closed = True
            forwarded = [other for other in effective
                         if other["owner"] == target and other["classification"] == "transferred"]
            status = "closed_source_review" if closed else "forwarded_source_review" if forwarded else "open"
            handoff = {"ast_id": source_id, "from": review["owner"], "to": target,
                             "status": status, "source": review["source"],
                             "target_reviews": [other["source"] for other in terminal], "target_cases": target_cases,
                             "reason": review["reason"], "limit": "Source handoff closure does not verify gameplay."}
            if forwarded and not closed:
                handoff["forwarding_reviews"] = [other["source"] for other in forwarded]
                handoff["closure_basis"] = "Receiving owner reviewed and explicitly forwarded this exact source ID; final receiver review remains required."
            if route is not None:
                handoff["root_route"] = route["source"]
                handoff["route_policy"] = "Ownership assignment only; actual receiving review required for closure."
            if target is None and terminal:
                handoff["closure_basis"] = "Sender omitted target; exact AST ID has explicit receiving-owner source review."
                handoff["receiver_owners"] = sorted({other["owner"] for other in terminal})
            identity = (review["owner"], target, review["reason"])
            if identity in source_handoffs:
                source_handoffs[identity].setdefault("duplicate_sources", []).append(review["source"])
            else:
                source_handoffs[identity] = handoff
        handoffs.extend(source_handoffs.values())
        reviewers = {review["owner"] for review in active}
        conflict = len(reviewers) > 1 and bool("lane" in review_classes and review_classes.intersection({"nonvisual", "unknown", "offline_only"}))
        if row["kind"] in {"type_definition", "type_alias"}:
            conflict = False
        if source_id in adjudications:
            conflict = False
        covered_reviews = [review for case in linked for review in root_result_reviews[case["case_id"]]
                           if source_id in review.get("covered_ast_ids", review.get("covered_source_ids", []))]
        direct_reviews = [review["source"] for review in covered_reviews]
        indexed.append({
            "id": source_id, "location": row["location"], "kind": row["kind"], "owner": row["owner"], "name": row["name"],
            "classification": classification, "lane_owners": owners,
            "semantic_case_ids": sorted(case["case_id"] for case in linked),
            "direct_inventory_case_ids": sorted(case["case_id"] for case in direct_linked),
            "source_review_aliases": alias_links[source_id],
            "source_consumer_groups": consumer_groups_by_source[source_id],
            "source_revision_aliases": revision_aliases.get(source_id, []),
            "linked_case_statuses": dict(collections.Counter(case["status"] for case in linked)),
            "direct_result_reviews": direct_reviews,
            "qualified_subcase_scopes": [{
                "review": review["source"], "scope": review.get("acceptance_scope", review.get("scope", "")),
                "remaining_witnesses": review.get("remaining_witnesses", []),
                "source_coverage_limit": review.get("source_coverage_limit", ""),
                "not_claimed": review.get("not_claimed", []),
            } for review in covered_reviews],
            "reviews": [{key: value for key, value in review.items() if key != "reason"} for review in reviews[source_id]],
            "needs_case_definition": bool(owners and not linked and row["kind"] in {"struct_field", "constant"}),
            "review_conflict": conflict,
            "root_scope_adjudication": adjudications.get(source_id),
        })
    forwarding_by_source = collections.defaultdict(dict)
    for handoff in handoffs:
        if handoff["status"] == "forwarded_source_review":
            forwarding_by_source[handoff["ast_id"]][handoff["from"]] = handoff
    for forwarding in forwarding_by_source.values():
        for start, handoff in forwarding.items():
            seen, owner = [], start
            while owner in forwarding and owner not in seen:
                seen.append(owner)
                owner = forwarding[owner]["to"]
            if owner in seen:
                handoff["status"] = "open"
                handoff["ownership_cycle"] = seen + [owner]
                handoff["closure_basis"] = "Source ID was forwarded in a cycle; an explicit receiving disposition is still required."
    # Preserve obsolete pending labels when the final source review explicitly
    # excludes an independent live claim, without fabricating a semantic case.
    indexed_by_id = {row["id"]: row for row in indexed}
    owner_label_resolutions = {}
    for lane in LANES:
        path = root / lane / "legacy-case-link-resolution-20261027.jsonl"
        if not path.exists():
            continue
        for line, row in enumerate(read(path, True), 1):
            key = (row["source_id"], row["historical_case_reference"])
            if key in owner_label_resolutions or row["source_id"] not in indexed_by_id:
                raise ValueError("Duplicate or absent source for explicit owner case-label resolution: " + str(key))
            if not all(identifier in cases for identifier in row["case_ids"]):
                raise ValueError("Explicit owner case-label resolution has an absent target: " + str(key))
            if not row["case_ids"] and row["resolution"] != "no_independent_visible_token_claim":
                raise ValueError("Empty owner case-label resolution needs an explicit no-scalar contract: " + str(key))
            owner_label_resolutions[key] = {**row, "source": f"{lane}/{path.name}:{line}"}
    remaining_alias_links, scope_resolved_alias_links, exact_source_alias_links, owner_resolved_alias_links = [], [], [], []
    for link in unresolved_alias_links:
        declaration = indexed_by_id[link["source_id"]]
        explicit = owner_label_resolutions.get((link["source_id"], link["case_reference"]))
        if explicit:
            resolution = {**link, "resolution": explicit["resolution"], "case_ids": explicit["case_ids"],
                          "owner_resolution": explicit,
                          "policy": "Exact receiving-owner source/label resolution only. Case status, source classification, direct result coverage and consumer limits are unchanged."}
            declaration.setdefault("source_case_label_resolutions", []).append(resolution)
            owner_resolved_alias_links.append(resolution)
            for case_id in explicit["case_ids"]:
                alias = {**resolution, "case_id": case_id}
                declaration["source_review_aliases"].append(alias)
                cases[case_id].setdefault("source_review_aliases", []).append(alias)
            declaration["semantic_case_ids"] = sorted(set(declaration["semantic_case_ids"] + explicit["case_ids"]))
            declaration["linked_case_statuses"] = dict(collections.Counter(cases[key]["status"] for key in declaration["semantic_case_ids"]))
            continue
        if declaration["classification"] in {"nonvisual", "supporting-container", "offline_only",
                                             "external_domain", "content_id", "static_only", "unknown"}:
            decision = declaration.get("root_scope_adjudication")
            resolution = {**link, "resolution": "reviewed_source_scope_no_independent_case",
                          "source_classification": declaration["classification"],
                          "scope_review_refs": [decision["source"]] if decision else [
                              review["source"] for review in declaration["reviews"] if review["effective"]],
                          "policy": "Historical pending label retained; reviewed source scope creates no independent live obligation or visual result. Named child claims remain separate."}
            declaration.setdefault("source_case_label_resolutions", []).append(resolution)
            scope_resolved_alias_links.append(resolution)
        else:
            # An old label can identify an already defined case through this
            # exact frozen declaration. Do not choose among multiple consumers
            # or reinterpret a label that already names ambiguous real cases.
            reference = str(link["case_reference"])
            label_exists = any(reference in {case["case_id"], case["inventory_id"]}
                               for case in cases.values())
            candidates = declaration["semantic_case_ids"]
            if len(candidates) != 1 or label_exists:
                remaining_alias_links.append(link)
                continue
            key = candidates[0]
            resolution = {**link, "resolution": "unique_case_association_for_exact_source_id",
                          "case_id": key,
                          "association_basis": "The exact frozen source ID already has one concrete case association; no name-based or consumer-equivalence inference.",
                          "policy": "Historical label/provenance retained. This resolves only the source/case join; case status, consumer/route limits and missing definition obligations are unchanged."}
            declaration.setdefault("source_case_label_resolutions", []).append(resolution)
            declaration["source_review_aliases"].append(resolution)
            cases[key].setdefault("source_review_aliases", []).append(resolution)
            exact_source_alias_links.append(resolution)
    unresolved_alias_links = remaining_alias_links

    summary = {
        "generated_utc": datetime.datetime.now(datetime.timezone.utc).isoformat(),
        "production_go_declarations": len(indexed),
        "declaration_classifications": dict(collections.Counter(row["classification"] for row in indexed)),
        "explicit_domain_cases": len(cases),
        "case_statuses": dict(collections.Counter(case["status"] for case in cases.values())),
        "candidate_live_case_statuses": dict(collections.Counter(case["status"] for case in cases.values() if case["dynamic_eligible_candidate"])),
        "case_classifications": dict(collections.Counter(case["classification"] for case in cases.values())),
        "case_counts_by_lane": dict(collections.Counter(case["lane"] for case in cases.values())),
        "case_source_namespace_links": {
            "go_ast_unique_ids": len({source_id for case in cases.values() for source_id in case["ast_ids"]}),
            "supplement_unique_ids": len({link["id"] for case in cases.values() for link in case["supplement_links"]}),
            "unresolved_unique_ids": len({source_id for case in cases.values() for source_id in case["unresolved_source_ids"]}),
        },
        "source_revision_aliases": {"mapped_declarations": len(revision_aliases),
                                    "current_id_aliases": len(revision_index),
                                    "policy": "Naming/location provenance only; no additional frozen census rows or visual results."},
        "declarations_without_case_definition": sum(row["needs_case_definition"] for row in indexed),
        "source_review_case_links": {
            "resolved": sum(len(links) for links in alias_links.values()),
            "unresolved_references": len(unresolved_alias_links),
            "unresolved_unique_references": len({str(link["case_reference"]) for link in unresolved_alias_links}),
            "reviewed_scope_resolutions": len(scope_resolved_alias_links),
            "exact_source_case_resolutions": len(exact_source_alias_links),
            "explicit_owner_case_resolutions": len(owner_resolved_alias_links),
            "policy": "Unresolved references retain the owner's exact contract/experiment label; no synthetic semantic case is invented.",
        },
        "source_consumer_groups": {"groups": len(consumer_groups),
                                   "source_ids": sum(bool(groups) for groups in consumer_groups_by_source.values()),
                                   "policy": "Source grouping metadata creates no additional runtime cases or result promotion."},
        "review_conflicts": sum(row["review_conflict"] for row in indexed),
        "handoffs": dict(collections.Counter(row["status"] for row in handoffs)),
        "open_handoff_unique_source_ids": len({row["ast_id"] for row in handoffs if row["status"] == "open"}),
        "ownership_cycle_unique_source_ids": len({row["ast_id"] for row in handoffs if row.get("ownership_cycle")}),
        "open_handoff_targets": {target: len({row["ast_id"] for row in handoffs if row["status"] == "open" and str(row["to"]) == target})
                                 for target in sorted({str(row["to"]) for row in handoffs if row["status"] == "open"})},
        "unlinked_runtime_results": len(unlinked_results), "warnings": sorted(set(warnings)),
        "scope_limits": [
            "Domain cases, source declarations and repeated syntax/content occurrences are different counts.",
            "A case may reference several source aliases; this does not prove shared semantic behavior.",
            "Lane ownership is a source-review disposition, not visual verification.",
            "Only explicit supported result statuses with attached evidence can carry a positive status; cross-review remains the coordinator's responsibility.",
            "Acorn/JSON/Python inventories remain supplementary candidate universes until domain cases explicitly link them.",
        ],
        "supplement_scope": {
            "status": "syntax/content census retained; broad semantic candidate classification remains incomplete",
            "reports": supplement_scope,
        },
    }
    return indexed, list(cases.values()), handoffs, unlinked_results, summary, sources, unresolved_alias_links


def write_case_gap_reports(root, declarations):
    """Group source-association work without proposing one trial per wrapper."""
    raw = {row["id"]: row for row in json_lines(root / "inventory/go-symbols.jsonl")}
    output = root / "inventory/case-definition-gaps"
    output.mkdir(exist_ok=True)
    counts = {}
    overview = [
        "# Source-to-case definition review", "",
        "These are reviewed source declarations without a resolved individual case or alias association.",
        "They are not a count of new experiments or proven independent semantic gaps.",
        "Review the actual consumer first: reuse a demonstrated existing typed case, classify a supporting",
        "wrapper/content/unknown, or add a distinct case only for an independently meaningful input.", "",
        "The JSON reports retain every exact source ID. Groups share a declaring file/struct; this",
        "grouping does not prove semantic equivalence. Consumer/semantic-group hints are owner-supplied",
        "review aids, not recovered native consumer evidence.", "",
    ]
    for lane in LANES:
        hints = {}
        inventory_path = root / lane / "inventory.json"
        if inventory_path.exists():
            document = json.loads(inventory_path.read_text())
            for values in document.values():
                if not isinstance(values, list):
                    continue
                for row in values:
                    if not isinstance(row, dict):
                        continue
                    source_id = row.get("ast_id", row.get("id"))
                    if source_id in raw:
                        hints[source_id] = {key: row[key] for key in (
                            "producer_consumer_ref", "semantic_group", "source_review", "contract", "group"
                        ) if key in row}
        groups = collections.defaultdict(list)
        for row in declarations:
            if not row["needs_case_definition"] or lane not in row["lane_owners"]:
                continue
            source = raw[row["id"]]
            groups[(row["location"]["file"], row["owner"] or "<package constants>")].append({
                "id": row["id"], "name": row["name"], "kind": row["kind"],
                "location": row["location"], "type": source.get("type"), "value": source.get("value"),
                "owner_review_refs": [review["source"] for review in row["reviews"]
                                      if review["effective"] and review["owner"] == lane],
                "owner_review_labels": sorted({review["label"] for review in row["reviews"]
                                               if review["effective"] and review["owner"] == lane}),
                "review_hints": hints.get(row["id"], {}),
            })
        ordered = sorted(groups.items(), key=lambda item: (-len(item[1]), item[0]))
        report = {"lane": lane, "source_declarations": sum(len(rows) for rows in groups.values()),
                  "declaring_groups": len(groups), "status": "source-association review required; no new trial implied",
                  "groups": [{"file": key[0], "declaring_struct_or_scope": key[1], "fields_or_constants": rows}
                             for key, rows in ordered]}
        (output / (lane + ".json")).write_text(json.dumps(report, separators=(",", ":")) + "\n")
        counts[lane] = {key: report[key] for key in ("source_declarations", "declaring_groups")}
        overview.extend([f"## {lane}", "", f"{report['source_declarations']} source declarations in {len(groups)} declaring groups.", ""])
        for (file, owner), rows in ordered[:12]:
            overview.append(f"- {len(rows)}: `{owner}` in `{file}`")
        overview.append("")
    unique = sum(row["needs_case_definition"] for row in declarations)
    (output / "summary.json").write_text(json.dumps({"unique_source_ids": unique, "by_lane": counts,
        "limit": "Shared owner assignments can count one source ID in multiple lane reports; source association gaps are not new dynamic case counts."}, indent=2) + "\n")
    (output / "README.md").write_text("\n".join(overview) + "\n")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--root", type=Path, default=Path("progress_logs/2026-10-26-visual-semantics"))
    args = parser.parse_args()
    declarations, cases, handoffs, unmatched, summary, sources, unresolved_aliases = build_index(args.root)
    out = args.root / "inventory"
    for name, rows in (("master-declarations.jsonl", declarations), ("master-cases.jsonl", cases),
                       ("master-handoffs.jsonl", handoffs), ("master-unlinked-results.jsonl", unmatched),
                       ("master-unresolved-case-links.jsonl", unresolved_aliases),
                       ("master-scope-resolved-case-labels.jsonl", [link for row in declarations for link in row.get("source_case_label_resolutions", [])]),
                       ("remaining-review-conflicts.jsonl", [row for row in declarations if row["review_conflict"]]),
                       ("remaining-unresolved-ownership.jsonl", [row for row in declarations if row["classification"] == "unresolved_ownership"])):
        temporary = out / (name + ".tmp")
        temporary.write_text("".join(json.dumps(row, separators=(",", ":"), ensure_ascii=False) + "\n" for row in rows))
        temporary.replace(out / name)
    (out / "master-summary.json").write_text(json.dumps(summary, indent=2) + "\n")
    (out / "master-input-manifest.json").write_text(json.dumps(sources, indent=2) + "\n")
    write_case_gap_reports(args.root, declarations)
    print(json.dumps({key: value for key, value in summary.items() if key not in {"warnings", "scope_limits", "supplement_scope"}}, indent=2))


if __name__ == "__main__":
    main()
