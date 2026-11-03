#!/usr/bin/env python3
"""Assemble owner consumer triage without inventing cases or merging semantics."""

import collections
import hashlib
import json
from pathlib import Path
import re

from current_obligation_relations import (
    historical_or_unlabelled_link, linked_obligations, load_current_obligation_relations,
)


ROOT = Path("progress_logs/2026-10-26-visual-semantics")
FILES = {
    "identity": "identity/remaining-consumer-priority.json",
    "equipment": "equipment/remaining-native-consumers.json",
    "actors": "actors/remaining-native-consumers-001.json",
    "presentation": "presentation/remaining-native-consumers-20261027.json",
    "environment": "environment/remaining-native-consumer-followup.json",
}
POSITIVE = {"verified-causal", "verified-observational", "existing-qualified-visual-evidence"}
EXACT_REVIEWED_LABELS = {
    "P03-STATS-012-slot20-reentry013-002": "presentation::ActivityScoreboardPlayer.Statistics[20]",
    "P03-STATS-012-slot10-reentry013-003": "presentation::ActivityScoreboardPlayer.Statistics[10]",
    "P03-STATS-012-slot11-reentry013-003": "presentation::ActivityScoreboardPlayer.Statistics[11]",
}


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def collect(row, keys):
    output = []
    if isinstance(row, dict):
        for key, value in row.items():
            if key in keys:
                output.extend(value if isinstance(value, list) else [value])
            if isinstance(value, (dict, list)):
                output.extend(collect(value, keys))
    elif isinstance(row, list):
        for value in row:
            output.extend(collect(value, keys))
    return [item for item in output if isinstance(item, str)]


def actionable_summary_lines(rows, cases):
    """Describe current exact cases without treating owner prose as a result."""
    lines = ["", "Current priorities among the indexed planning entries:", "",
             "These counts cover only case IDs linked by owner planning entries, not the",
             "entire master queue. Full eligible totals are in [the remaining trial summary](remaining-trial-summary.json).",
             "The table counts owner planning entries. The summaries below use current",
             "case statuses and eligibility; reviewed scopes and explicit follow-ups remain",
             "separate. Prerequisites are examples from the linked owner entries, not new",
             "trial authorization.", ""]
    for owner in FILES:
        entries = [row for row in rows if row["owner"] == owner]
        identifiers = {case_id for row in entries for case_id in row["case_ids"]}
        pending = {case_id for case_id in identifiers
                   if cases[case_id].get("dynamic_eligible_candidate") is True
                   and cases[case_id]["status"] not in POSITIVE}
        reviewed = {case_id for case_id in identifiers
                    if cases[case_id]["status"] in POSITIVE and cases[case_id].get("root_review")}
        followups = {case_id for case_id in reviewed if cases[case_id].get("remaining_witnesses")}
        noneligible = {case_id for case_id in identifiers
                       if cases[case_id].get("dynamic_eligible_candidate") is not True
                       and cases[case_id]["status"] not in POSITIVE}
        noun = "case" if len(pending) == 1 else "cases"
        text = f"- {owner.capitalize()}: {len(pending)} eligible unresolved {noun}"
        if pending:
            counts = collections.Counter(cases[case_id]["status"] for case_id in pending)
            text += " (" + ", ".join(f"{count} {status}" for status, count in sorted(counts.items())) + ")"
        text += "."
        if reviewed:
            counts = collections.Counter(cases[case_id]["status"] for case_id in reviewed)
            text += " Reviewed scopes available for reuse: "
            text += ", ".join(f"{count} {status}" for status, count in sorted(counts.items())) + "."
        if followups:
            noun = "case" if len(followups) == 1 else "cases"
            text += f" Explicit follow-up scopes remain on {len(followups)} reviewed {noun}."
        if noneligible:
            text += f" Other cases outside live eligibility: {len(noneligible)}."
        links = {link["case_id"]: link for row in entries
                 for link in row.get("current_obligation_relations", [])}
        if links:
            text += (f" Reviewed current-obligation links retained for {len(links)} cases; "
                     "historical statuses remain unchanged and do not request repeat trials.")
        historical = {case_id for case_id, link in links.items()
                      if historical_or_unlabelled_link(link)}

        # A stale owner entry may still call an already accepted case pending.
        # Include its prerequisite only while a linked eligible case is pending.
        candidates = [row for row in entries
                      if (pending - historical).intersection(row["case_ids"])]
        candidates.sort(key=lambda row: row["category"] != "grounded_executable_contrast")
        for row in candidates:
            prerequisite = row.get("next_step") or row.get("prerequisites")
            if not prerequisite:
                continue
            if isinstance(prerequisite, str):
                detail = " ".join(prerequisite.split())
            else:
                detail = "See the linked JSON for the structured prerequisites."
            text += f" Example prerequisite for `{row['mechanism_id']}`: {detail}"
            break
        lines.append(text)
    return lines


def main():
    inventory = ROOT / "inventory"
    cases = {row["case_id"]: row for row in map(json.loads, (inventory / "master-cases.jsonl").read_text().splitlines())}
    obligation_links, obligation_inputs = load_current_obligation_relations(ROOT, cases)
    declarations = {row["id"] for row in map(json.loads, (inventory / "go-symbols.jsonl").read_text().splitlines())}
    extra = json.loads((inventory / "supplement-id-index.json").read_text()).get("records", {})
    native = json.loads((inventory / "native-resource-claim-index.json").read_text())
    extra.update(native["records"])
    tool_index = inventory / "tool-source-reference-index.json"
    if tool_index.exists():
        extra.update(json.loads(tool_index.read_text())["records"])
    documents = {owner: json.loads((ROOT / file).read_text()) for owner, file in FILES.items()}
    review_path = inventory / "root-result-reviews.jsonl"
    root_results = [{**json.loads(line), "source": f"inventory/root-result-reviews.jsonl:{number}"}
                    for number, line in enumerate(review_path.read_text().splitlines(), 1) if line.strip()]
    overrides_path = inventory / "native-consumer-review-overrides.json"
    overrides = {(row["owner"], row["mechanism_id"]): row
                 for row in json.loads(overrides_path.read_text())} if overrides_path.exists() else {}
    planned_path = inventory / "planned-native-probes.json"
    planned = json.loads(planned_path.read_text()) if planned_path.exists() else []
    for probe in planned:
        assert set(probe["case_ids"]) <= cases.keys()
        assert all(identifier in declarations or identifier in extra for identifier in probe["source_ids"])
    identity_summary_path = ROOT / "identity/remaining-sensitive-contrast-summary.json"
    identity_summary = json.loads(identity_summary_path.read_text()) if identity_summary_path.exists() else None
    rows, additional_native, unresolved = [], [], []

    def resolve(label, owner):
        if label in EXACT_REVIEWED_LABELS:
            target = EXACT_REVIEWED_LABELS[label]
            assert target in cases and cases[target].get("root_review")
            return target
        if label in cases:
            return label
        if owner + "::" + label in cases:
            return owner + "::" + label
        matches = [key for key, case in cases.items() if case["inventory_id"] == label]
        return matches[0] if len(matches) == 1 else None

    def add(owner, category, original, index):
        case_labels = collect(original, {"case_ids", "case_id", "canonical_case_ids", "semantic_case_ids"})
        resolved, absent = set(), set()
        for label in case_labels:
            match = resolve(label, owner)
            (resolved if match else absent).add(match or label)
        source_ids = sorted(set(collect(original, {"source_ids", "source_id", "ast_ids", "ast_id"})))
        missing_ids = [identifier for identifier in source_ids if identifier not in declarations and identifier not in extra]
        key = original.get("mechanism_id", original.get("id", owner + ".consumer." + str(index)))
        if absent or missing_ids:
            unresolved.append({"owner": owner, "mechanism": key, "case_labels": sorted(absent),
                               "source_ids": missing_ids})
        scope = [
            {"case_id": key, "status": cases[key]["status"], "review": cases[key]["root_review"],
             "scope": cases[key].get("accepted_scope"), "limits": cases[key].get("runtime_limits"),
             "remaining_witnesses": cases[key].get("remaining_witnesses", [])}
            for key in sorted(resolved) if cases[key]["status"] in POSITIVE and cases[key].get("root_review")
        ]
        title = original.get("claim", original.get("note", original.get("native_consumer", original.get("finding", ""))))
        next_step = original.get("contrast_or_next_check", original.get("next_required",
                    original.get("next_requirement", original.get("next_step",
                    original.get("next_definition_work", original.get("proposed_control"))))))
        row = {
            "owner": owner, "mechanism_id": key, "category": category,
            "owner_category": original.get("category"), "source_report": FILES[owner],
            "source_report_entry": index, "claim_or_consumer": title,
            "controls": original.get("controls", []), "case_ids": sorted(resolved),
            "current_obligation_relations": linked_obligations(resolved, obligation_links),
            "runtime_executor_assignments": {case_id: cases[case_id]["runtime_executor"]
                                              for case_id in sorted(resolved) if cases[case_id].get("runtime_executor")},
            "source_ids": source_ids, "next_step": next_step,
            "prerequisites": original.get("prerequisite", original.get("grounded_candidate",
                             original.get("qualified_route"))),
            "limits": original.get("limits", original.get("evidence_reuse_limits",
                      original.get("scope", original.get("existing_evidence")))),
            "qualified_scopes_to_reuse": scope,
            "reviewed_case_assessments": [
                {"case_id": case_id, "status": cases[case_id]["status"],
                 "review": cases[case_id]["root_review"],
                 "scope": cases[case_id].get("accepted_scope"),
                 "limits": cases[case_id].get("runtime_limits")}
                for case_id in sorted(resolved) if cases[case_id].get("root_review")
            ],
            "root_scoped_result_history": [
                {"review_id": review["review_id"], "source": review["source"],
                 "case_ids": sorted(resolved & set(review.get("case_ids", review.get("semantic_case_ids", [])))),
                 "status": review["status"],
                 "scope": review.get("acceptance_scope", review.get("scope")),
                 "covered_source_ids": review.get("covered_source_ids", review.get("covered_ast_ids", [])),
                 "limits": review.get("limits", review.get("not_claimed", [])),
                 "remaining_witnesses": review.get("remaining_witnesses", [])}
                for review in root_results
                if resolved & set(review.get("case_ids", review.get("semantic_case_ids", [])))
            ],
            "new_trial_authorized_by_report": False,
            "unresolved_case_labels": sorted(absent), "unresolved_source_ids": missing_ids,
            "explicit_reviewed_label_associations": {label: EXACT_REVIEWED_LABELS[label]
                                                       for label in case_labels if label in EXACT_REVIEWED_LABELS},
        }
        override = overrides.get((owner, key))
        if override:
            assert set(override["case_ids"]) == resolved
            assert sha(ROOT / override["source_review"]) == override["source_review_sha256"]
            row["owner_category_before_source_followup"] = row["category"]
            row["category"] = override["category"]
            row["next_step"] = override["next_step"]
            row["source_followup"] = override
        if owner == "actors" and str(key).startswith("native-resource-"):
            native_records = [native["records"][identifier] for identifier in source_ids if identifier in native["records"]]
            reviewed = bool(native_records) and all(record.get("source_review") for record in native_records)
            row["category"] = "source_reviewed_native_claim_family_context" if reviewed else "additional_native_claim_role_and_consumer_review"
            row["accepted_source_role_counts"] = dict(collections.Counter(record["role_review"] for record in native_records if record.get("source_review")))
            row["planning_limit"] = "Owner scenario hints do not establish independent native mechanisms. Exact accepted source roles/aliases are retained in the native index; actual visible-effect obligations and unknown meanings stay separate. No automatic family or occurrence trial."
            additional_native.append(row)
        else:
            rows.append(row)

    for category, entries in documents["identity"]["categories"].items():
        for index, entry in enumerate(entries):
            add("identity", category, entry, category + "/" + str(index))
    for category, key in [
        ("grounded_executable_contrast", "grounded_executable_contrasts"),
        ("needs_native_consumer_re", "needs_native_consumer_re"),
        ("no_visible_claim_or_unsupported", "no_separate_visible_scalar_claim_or_source_reuse"),
    ]:
        for index, entry in enumerate(documents["equipment"][key]):
            add("equipment", category, entry, key + "/" + str(index))
    for index, entry in enumerate(documents["actors"]["groups"]):
        category = entry["category"].lower()
        add("actors", category, entry, "groups/" + str(index))
    for category, key in [
        ("grounded_executable_contrast", "grounded_executable_contrast"),
        ("needs_native_consumer_re", "needs_native_consumer_re_or_reader_qualification"),
        ("no_visible_claim_or_unsupported", "no_visible_claim_or_unsupported"),
    ]:
        for index, entry in enumerate(documents["presentation"][key]):
            add("presentation", category, entry, key + "/" + str(index))
    for index, entry in enumerate(documents["environment"]["rows"]):
        original = entry["category"]
        if original == "verified-causal-in-scoped-context":
            category = "qualified_scoped_evidence_to_reuse"
        elif original == "grounded-executable-contrast-running":
            category = "grounded_executable_contrast"
        elif original in {"distinct-stream-clock-no-isolated-visual-claim", "service-clock-no-visible-scalar-claim",
                           "transferred-infrastructure-no-environment-consumer"}:
            category = "no_visible_claim_or_unsupported"
        else:
            category = "needs_native_consumer_re"
        add("environment", category, entry, "rows/" + str(index))
    summary = {owner: dict(collections.Counter(row["category"] for row in rows if row["owner"] == owner))
               for owner in FILES}
    report = {
        "purpose": "Compact owner-defined native consumer priorities after reviewed aliases/scopes; planning entries are not experiment counts or a declaration finish line.",
        "source_inputs": [{"path": file, "sha256": sha(ROOT / file)} for file in FILES.values()],
        "current_obligation_metadata_inputs": obligation_inputs,
        "current_obligation_relations": obligation_links,
        "source_followup_overrides": {"path": str(overrides_path.relative_to(ROOT)),
                                      "sha256": sha(overrides_path)} if overrides_path.exists() else None,
        "scope": ["Keep exact source/case identity and limits; do not merge fields from matching names or type spelling.",
                  "Grounded means a concrete candidate with listed prerequisites, not permission or readiness to launch.",
                  "Existing scoped witnesses are retained and do not request repeated experiments for generic pending parents.",
                  "No business-policy/per-asset/raw numeric-domain expansion; Tier/aggression are type-consumer gaps, not eight named enum trials.",
                  "This is owner triage. Unlisted master declarations/cases remain visible; this report does not silently exclude or certify them."],
        "by_owner": summary, "consumers": rows,
        "specific_planned_probes": {"source": str(planned_path.relative_to(ROOT)),
                                    "sha256": sha(planned_path) if planned_path.exists() else None,
                                    "probes": planned,
                                    "policy": "Specific root-approved plans anchored to existing fields. No new field/case, result promotion or experiment count inferred."},
        "identity_sensitive_contrast_summary": {
            "source": str(identity_summary_path.relative_to(ROOT)), "sha256": sha(identity_summary_path),
            "status": identity_summary["status"],
            "practical_sensitive_UI_contrasts_ready": identity_summary["practical_sensitive_UI_contrasts_ready"],
            "policy": "Owner's stopped/source-only follow-up summary; no new field/case or canonical status inferred."
        } if identity_summary is not None else None,
        "additional_native_claims": {"index": "inventory/native-resource-claim-index.json",
            "named_field_occurrences": 105, "named_enum_values": 22, "owner_scenario_hints": additional_native,
            "identity_review_assignment": "inventory/native-resource-review-identity-001.json",
            "source_review_status": native["source_review"],
            "policy": "Not-served alone cannot exclude a named retail gameplay meaning. Actual native fields versus computed/export metadata require source/consumer evidence; no automatic105-trial expansion."},
        "unresolved_joins": unresolved,
    }
    output = inventory / "remaining-native-consumers.json"
    output.write_text(json.dumps(report, indent=2) + "\n")
    lines = ["# Remaining named native consumers", "",
             "Owner triage after source associations and scoped results. These are planning",
             "families, not a count of required experiments. Exact fields, source IDs, cases,",
             "prerequisites and reuse limits are in [the JSON index](remaining-native-consumers.json).",
             "Grounded candidates still require their listed fixture/reader guards.", "",
             "| Lane | Grounded candidates | Reader / native RE | Source-only or no additional display control |",
             "| --- | --- | --- | --- |"]
    for owner in FILES:
        count = summary[owner]
        lines.append(f"| {owner} | {count.get('grounded_executable_contrast',0)} | {count.get('needs_native_consumer_re',0)} | {count.get('no_visible_claim_or_unsupported',0)} |")
    lines.extend(actionable_summary_lines(rows, cases))
    lines += ["",
              "Accepted lifecycle, fractions, native enum associations, core timers/counts,",
              "Title/Body, item levels/XP, stack/currency, art, equipped selection and discovery",
              "scopes remain evidence to reuse. Generic parent obligations do not by themselves",
              "request repeat trials. Field-specific limits remain in the linked owner reports.",
              "",
              "The separately indexed 105 native export occurrences and 22 named values retain",
              "real retail claims even when server code does not publish them. Their 29 owner",
              "scenario hints remain context labels, not 29 proven independent mechanisms.",
              f"Source reviews now cover {native['source_review']['accepted_source_ids']} exact native IDs. Remaining source-review IDs: {len(native['source_review']['pending_source_ids'])}. All 22 enum values retain individual source associations, with native visuals still not-run.",
              "Computed geometry/export bookkeeping and unknown raw labels stay distinct.",
              "",
              f"Unresolved exact joins: {len(unresolved)} (retained in the JSON; no synthetic IDs).", ""]
    (inventory / "remaining-native-consumers.md").write_text("\n".join(lines))
    print(json.dumps({"by_owner": summary, "additional_native_scenario_hints": len(additional_native),
                      "unresolved_joins": unresolved, "json_bytes": output.stat().st_size}))


if __name__ == "__main__":
    main()
