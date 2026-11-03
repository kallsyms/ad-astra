"""Read reviewed planning links without changing any case or result status."""

import copy
import hashlib
import json


METADATA_FILES = {
    "presentation/inventory.json": ("fields", "enum_values"),
    "presentation/runtime-semantic-cases.json": ("cases",),
    "actors/inventory.json": ("fields",),
    "actors/runtime-semantic-cases.json": ("cases",),
    "equipment/runtime-semantic-cases.json": ("cases",),
    "environment/runtime-semantic-cases.json": ("cases",),
}


def load_current_obligation_relations(root, cases):
    links = {}
    inputs = []

    def read_current_row(row, source, pointer):
        if "current_obligation_relation" not in row:
            return
        relation = row["current_obligation_relation"]
        assert relation["no_status_transfer"] is True
        case_id = relation["case_id"]
        canonical = relation["canonical_case"]
        assert case_id in cases and canonical in cases
        assert case_id not in links, f"duplicate obligation metadata: {case_id}"
        link = copy.deepcopy(relation)
        link["metadata_source"] = source + "#" + pointer
        for label, identifier in (("current_master_case", case_id),
                                  ("canonical_master_case", canonical)):
            case = cases[identifier]
            link[label] = {
                "case_id": identifier, "status": case["status"],
                "root_review": case.get("root_review"),
                "accepted_scope": case.get("accepted_scope"),
                "remaining_witnesses": copy.deepcopy(case.get("remaining_witnesses", [])),
                "limits": copy.deepcopy(case.get("runtime_limits")),
            }
        links[case_id] = link

    for relative, collections in METADATA_FILES.items():
        raw = (root / relative).read_bytes()
        inputs.append({"path": relative, "sha256": hashlib.sha256(raw).hexdigest()})
        document = json.loads(raw)
        for collection in collections:
            rows = document[collection]
            assert isinstance(rows, list)
            for index, row in enumerate(rows):
                assert isinstance(row, dict)
                # Prior assessments/results may retain a complete old row.
                # Only this live row's own relation is current metadata.
                read_current_row(row, relative, f"/{collection}/{index}")
    return links, inputs


def annotate_case_view(view, case_id, links):
    """Attach a separate planning view; never replace the original status."""
    if case_id not in links:
        return view
    result = dict(view)
    result["current_obligation_relation"] = copy.deepcopy(links[case_id])
    return result


def linked_obligations(case_ids, links):
    return [copy.deepcopy(links[case_id]) for case_id in sorted(set(case_ids))
            if case_id in links]


def historical_or_unlabelled_link(link):
    """Only choose a current prerequisite, without excluding the old case."""
    relation = link["relation"]
    reviewed = link["canonical_master_case"]["status"] in {
        "verified-causal", "verified-observational", "existing-qualified-visual-evidence"}
    return reviewed and (relation.startswith("historical_")
                         or relation == "unlabelled_or_source_policy_domain_outside_accepted_role")
