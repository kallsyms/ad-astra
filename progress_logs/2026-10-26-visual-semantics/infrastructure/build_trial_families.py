#!/usr/bin/env python3
"""Index pending controls by existing owner scenarios and actual Go type scopes.

Planning groups share setup/source context, not acceptance or causal meaning.
Every pending case remains listed once. Unresolved bindings remain review work.
"""
import collections
import hashlib
import json
from pathlib import Path

from current_obligation_relations import annotate_case_view, load_current_obligation_relations


ROOT = Path("progress_logs/2026-10-26-visual-semantics")


def read_lines(path):
    return [json.loads(line) for line in path.read_text().splitlines() if line.strip()]


def scenario_reference(case):
    scenario = case.get("scenario")
    if isinstance(scenario, str):
        return scenario
    if isinstance(scenario, dict):
        return str(scenario.get("group_ref", "")).removeprefix("groups.")
    return ""


def main():
    cases = read_lines(ROOT / "inventory/master-cases.jsonl")
    obligation_links, obligation_inputs = load_current_obligation_relations(
        ROOT, {case["case_id"]: case for case in cases})
    source = {row["id"]: row for row in read_lines(ROOT / "inventory/go-symbols.jsonl")}
    declarations = {row["id"]: row for row in read_lines(ROOT / "inventory/master-declarations.jsonl")}
    named_types = {(row["location"]["file"], row["name"]) for row in source.values()
                   if row["kind"] in {"type_definition", "type_alias"}}
    owner_plans = {}
    for lane in ["identity", "equipment", "environment", "actors", "presentation"]:
        inventory = json.loads((ROOT / lane / "inventory.json").read_text())
        plans = inventory.get("scenarios", inventory.get("groups", {}))
        if isinstance(plans, list):
            plans = {plan["id"]: plan for plan in plans}
        owner_plans[lane] = plans

    pending = [case for case in cases if case["dynamic_eligible_candidate"]
               and case["status"] in {"not-run", "inconclusive"}]
    families = {}
    for case in pending:
        ref = scenario_reference(case)
        plan = owner_plans[case["lane"]].get(ref)
        models = set()
        enum_types = set()
        for identifier in case["ast_ids"]:
            declaration = source[identifier]
            owner = declaration.get("owner", "").split(".")[0]
            if declaration["kind"] == "struct_field" and (declaration["location"]["file"], owner) in named_types:
                models.add((declaration["location"]["file"], owner))
            enum_type = declaration.get("type", "").rsplit(".", 1)[-1]
            if (declaration["kind"] == "constant"
                    and (declaration["location"]["file"], enum_type) in named_types):
                enum_types.add((declaration["location"]["file"], enum_type))
        context = json.dumps(case.get("consumer_context"), sort_keys=True)
        accepted_groups = case.get("source_consumer_groups", [])
        if accepted_groups:
            basis = "accepted_source_consumer_group"
            scope = tuple(sorted(group["group_id"] for group in accepted_groups))
        elif models:
            basis = "declaring_type_with_owner_plan" if plan else "declaring_type_consumer_definition_pending"
            scope = tuple(sorted(models))
        elif enum_types:
            basis = "declared_named_enum_type"
            scope = tuple(sorted(enum_types))
        elif plan and case["lane"] == "actors":
            basis = "explicit_owner_scenario"
            scope = ref
        else:
            # A name, filename or numeric value cannot establish equivalence.
            basis = "individual_binding_definition_pending"
            scope = case["case_id"]
        key = (case["lane"], basis, str(scope), ref, context)
        identifier = "family_" + hashlib.sha256(json.dumps(key).encode()).hexdigest()[:16]
        family = families.setdefault(identifier, {
            "id": identifier, "owner": case["lane"], "basis": basis,
            "source_type_scopes": [{"file": file, "type": owner} for file, owner in sorted(models)],
            "named_enum_types": [{"file": file, "type": owner} for file, owner in sorted(enum_types)],
            "owner_scenario_id": ref or None, "owner_scenario": plan,
            "consumer_context": case.get("consumer_context"), "pending_cases": [],
            "existing_scoped_reviews": {},
            "policy": "Setup/source family only. Every field/value/route control remains separate; no automatic equivalence, result propagation or fixed trial denominator.",
        })
        qualified = {}
        for source_id in case["ast_ids"]:
            for receipt in declarations[source_id]["qualified_subcase_scopes"]:
                qualified[receipt["review"]] = receipt
        family["existing_scoped_reviews"].update(qualified)
        scenario = case.get("scenario")
        generic = isinstance(scenario, dict) and set(scenario).issubset({"group_ref", "manipulated_symbol"})
        family["pending_cases"].append(annotate_case_view({
            "case_id": case["case_id"], "symbol": case["symbol"], "claim": case["claim"],
            "kind": case["kind"], "status": case["status"], "source_ids": case["ast_ids"],
            "supplement_ids": case["supplement_ids"], "value": case.get("value"),
            "consumer_hypothesis": case.get("consumer_hypothesis"),
            "source_consumer_groups": [group["group_id"] for group in accepted_groups],
            "definition_level": "generic_field_placeholder" if generic else "explicit_inventory_case",
            "existing_scoped_evidence_requires_route_review": sorted(qualified),
            "inventory_location": case["inventory_location"],
        }, case["case_id"], obligation_links))
    ordered = sorted(families.values(), key=lambda family: (family["owner"], family["basis"], family["id"]))
    for family in ordered:
        family["existing_scoped_reviews"] = list(family["existing_scoped_reviews"].values())
    flattened = [case["case_id"] for family in ordered for case in family["pending_cases"]]
    assert len(flattened) == len(set(flattened)) == len(pending)
    assert set(flattened) == {case["case_id"] for case in pending}
    summary = {
        "pending_case_rows": len(pending),
        "case_statuses": dict(collections.Counter(case["status"] for case in pending)),
        "planning_families": len(ordered),
        "family_basis": dict(collections.Counter(family["basis"] for family in ordered)),
        "by_owner": {},
        "separate_source_definition_gaps": json.loads((ROOT / "inventory/case-definition-gaps/summary.json").read_text()),
        "content_scope": "Mission-specific objective IDs, squad/content selectors and script phase vocabularies remain separate content/policy inventories. Shared typed fields and named enum meanings remain obligations; no per-label or per-asset trial creation.",
        "limits": ["Planning families are not a count of independent required trials or verified fields.",
                   "Named type context alone does not prove a common native consumer; unresolved families require source/RE definition first.",
                   "Existing scoped results can avoid duplicate setup after route/source review; they do not promote a parent or all aliases.",
                   "Positive cases with explicit remaining witnesses remain in the master queue; this report focuses not-run/inconclusive controls."],
    }
    for lane in owner_plans:
        lane_cases = [case for case in pending if case["lane"] == lane]
        lane_families = [family for family in ordered if family["owner"] == lane]
        summary["by_owner"][lane] = {
            "pending_case_rows": len(lane_cases), "planning_families": len(lane_families),
            "owner_scenario_definitions": len(owner_plans[lane]),
            "generic_field_placeholders": sum(case["definition_level"] == "generic_field_placeholder"
                                               for family in lane_families for case in family["pending_cases"]),
            "families_with_existing_scoped_evidence": sum(bool(family["existing_scoped_reviews"]) for family in lane_families),
        }
    payload = {"summary": summary, "families": ordered,
               "current_obligation_metadata_inputs": obligation_inputs,
               "current_obligation_relations": obligation_links,
               "owner_consumer_plan_links": {"equipment": "equipment/consumer-trial-groups.json",
                                             "actors": "actors/inventory.json#/trial_grouping",
                                             "environment": "environment/container-case-proposals.json",
                                             "presentation": "presentation/container-consumer-links-001.jsonl"}}
    destination = ROOT / "inventory/remaining-trial-families.json"
    destination.write_text(json.dumps(payload, separators=(",", ":")) + "\n")
    (ROOT / "inventory/remaining-trial-summary.json").write_text(json.dumps(summary, indent=2) + "\n")
    print(json.dumps(summary, indent=2))


if __name__ == "__main__":
    main()
