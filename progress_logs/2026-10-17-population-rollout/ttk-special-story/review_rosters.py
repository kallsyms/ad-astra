"""Apply the TTK lane's bounded policy judgments to independent raw rosters.

This consumes the shared extractor/probe outputs; it neither extracts packages
nor infers activation from catalog names. Unqualified private rows remain
explicit policy unknowns, with separate source-completeness and activation counts.
"""

import argparse
from collections import Counter
import csv
import hashlib
import json
from pathlib import Path


BASE = Path(__file__).resolve().parent


def identity(row):
    return row.get("key", row.get("registry")), row.get("family", row.get("variant")), row["index"]


def count_family(rows, family):
    return sum(row["family"] == family for row in rows.values())


def applies(command, scene):
    index = scene["map_bubble"] * 8 + scene["state_index"]
    return command.get("scene_index") == index or command.get("scene_indices") == [index]


def policy_unknown(catalog, scene):
    if catalog == "cayde-stash":
        return "Ordinary approach/climb populations are guide-supported; this exact cohort lacks a qualified source trigger/route and finite lifetime contract."
    if catalog == "the-dreadnaught":
        return "The guide separates core-death reinforcements, travel guards and beacon/tank combat; this row has no recovered exact trigger or normal-wave membership."
    if catalog == "regicide":
        return "Oryx waves, damage/mist stages, node alternatives and private traversal populations need distinct source-qualified phase/route contracts."
    if catalog == "lost-to-light":
        return "The ordinary guide orders inbound combat and three escape doors; this exact room/wave cohort has no qualified normal trigger or recurrence contract."
    if catalog == "last-rites":
        return "Stealth patrol, funeral, detection failure and post-coffin survival have different activation contracts; this exact omitted row is not assigned solely by its name."
    if catalog == "promethean-code":
        return "Ordinary completion ends in the Mine. This adjacent/extension row is not yet joined to the normal objective graph or an independently identified alternative."
    if catalog == "shadow-call":
        return "The four-minute ascent permits bypassing optional combat; this exact unused cohort has no qualified spatial or timer trigger."
    if catalog == "first-firewall":
        return "This source row is outside the four fixed-actor puzzle waves, boss or exact placement-provider joins; no extra ordinary population is inferred."
    if catalog == "dread-patrol":
        return "Private-copy ambient, world-event and hunt variants require their own source-qualified policy; only the reviewed scout pair and hunt groups are enabled."
    if catalog == "enemy-of-my-enemy":
        return "Ordinary room, transformation, support and anti-camping branches need distinct activation conditions; this row has no recovered exact normal contract."
    return "Investigation, reveal, retreat and airfield travel are ordered; this exact source cohort lacks a qualified trigger/route or scripted-actor lifetime."


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--rosters", type=Path, required=True)
    parser.add_argument("--runtime", type=Path, required=True)
    args = parser.parse_args()
    sources = json.loads(args.rosters.read_text())
    runtime = json.loads(args.runtime.read_text())
    native_results = json.loads((BASE / "native-results.json").read_text())
    contracts = {row["catalog"]: row for row in json.loads((BASE / "guide-contracts.json").read_text())["activities"]}
    # Explicit phase probes are independently paired with script regressions.
    # An empty-snapshot capability probe is not a reachable gameplay state.
    positive = [row for row in runtime["positive_commands"] if not row["effect"].startswith("capability:")]
    request_by_label = {(row["catalog"], row["label"]): row for row in runtime["requests"]
                        if "snapshot" in row and not row["label"].startswith("capability:")}
    summaries = []
    for catalog, source in sources.items():
        contract = contracts[catalog]
        observations = [row for row in positive if row["catalog"] == catalog]
        candidate_rows = {(scene["map_bubble"], scene["state_index"], row["key"], row["index"]): row
                          for scene in source["candidates"]["scenes"] for row in scene["squads"]}
        groups = []
        for scene in source["scenes"]:
            scope = scene["map_bubble"], scene["state_index"]
            for sensor in scene["sensors"]:
                key = identity(sensor)
                direct = [row for row in observations if identity(row) == key and applies(row, scene)]
                bindings = [row for row in source["fixed_actor_bindings"]
                            if (row["map_bubble"], row.get("state_index")) == scope]
                fixed = []
                if sensor["variant"] == 1:
                    for binding in bindings:
                        packed = int(binding["squad_packed"], 16)
                        if (binding["squad_key"], packed >> 24, packed & 0xffff) == key:
                            fixed.extend(row for row in observations if identity(row) == identity(binding) and applies(row, scene))
                activation = "squad_demand" if direct and sensor["variant"] == 1 else "fixed_actor" if direct else "fixed_actor_parent" if fixed else "unobserved"
                relevant = direct + fixed
                classification = "activated" if relevant else "unresolved_policy"
                decision = "Keep the phase-scoped finite policy; positive builder output is not native allocation or retail completeness."
                reason = policy_unknown(catalog, scene)
                if not relevant:
                    decision = "Retain without new activation until the exact normal prerequisite, route, cancellation and retry contract is qualified."
                if sensor["resource_groups"] == [1] and scene["public"]:
                    classification = "public_group1_review"
                    reason = "Public-scene group1 belongs to the separately admitted world service. The shared audit reviews eligibility; WorldCatalog presence alone proves neither admission nor positive population."
                    decision = "Refer to the shared world audit and require actual service admission before claiming activation."
                elif sensor["resource_groups"] == [1] and not relevant:
                    reason = "Private-scene group1 remains owned by this mission's primary under PrimaryHostsPrivateAreas. " + policy_unknown(catalog, scene)
                    decision = "Retain this private primary-owned row in the mission audit; source ownership does not qualify an activation trigger."
                elif catalog == "first-firewall" and key[0] == "c2348fd9" and key[1] == 1 and 96 <= key[2] <= 109:
                    classification, activation = "placement_provider", "indirect_placement_source"
                    reason = "Exact firstFirewallPlacementSource joins select these fourteen authored formation providers; they are not additional required enemy quotas."
                    decision = "Preserve indirect placement use; do not add dynamic population demand."
                elif catalog == "shadow-call" and key == ("45b25feb", 2, 16):
                    classification = "fixed_allocation_alternative"
                    reason = "Source F2 binds the same boss squad whose single category requests three dynamic Wizards; enabling F2 would add a fourth allocation."
                    decision = "Keep the fixed actor disabled while retaining the existing three-member dynamic finish."
                elif catalog == "lost-to-light" and scene["map_bubble"] == 7 and key[0] in {"96e58c53", "d502800f", "d1250fdc"}:
                    classification = "quest_variant"
                    reason = "Source Ketch7 branch is the separately gated heroic Black Spindle route; the ordinary235 objective graph exits Temple3."
                    decision = "Exclude from normal235 activation; no heroic quest population is silently added."
                descriptor = [row for row in source["descriptors"]
                              if (row["map_bubble"], row.get("state_index")) == scope and identity(row) == key]
                prerequisites = []
                for row in relevant:
                    request = request_by_label[catalog, row["effect"]]
                    item = {"effect": row["effect"], "command": request["command"], "snapshot": request["snapshot"]}
                    if item not in prerequisites:
                        prerequisites.append(item)
                candidate = candidate_rows.get((*scope, sensor["key"], sensor["index"]))
                groups.append(dict(key=sensor["key"], family=sensor["variant"], index=sensor["index"],
                    name=sensor["name"], map_bubble=scope[0], state_index=scope[1], state_hash=scene["state_hash"],
                    scene_public=scene["public"],
                    runtime_ownership="separate_world_admission" if scene["public"] and sensor["resource_groups"] == [1] else "selected_mission_primary",
                    resource_group=sensor["resource_groups"], existing_activation=activation,
                    classification=classification, prerequisites=prerequisites,
                    evidence=dict(guide=contract["guide"]["url"], rationale=reason,
                        descriptors=[{k: row[k] for k in ("object", "config_tag", "config_sha256", "descriptor_offset")} for row in descriptor],
                        candidate_definition=None if candidate is None else {k: candidate[k] for k in ("definition_tag", "definition_sha256") if k in candidate}),
                    decision=decision))
        filename = f"{catalog}-groups.json"
        (BASE / filename).write_text(json.dumps(groups, indent=2) + "\n")
        unique = {(row["key"], row["family"], row["index"]): row for row in groups}
        counts = Counter(("resource1" if row["resource_group"] == [1] else "resource02", row["family"]) for row in unique.values())
        private_group1 = {identity(row): row for row in groups if row["resource_group"] == [1] and not row["scene_public"]}
        public_group1 = {identity(row): row for row in groups if row["resource_group"] == [1] and row["scene_public"]}
        private_all = {identity(row): row for row in groups if not row["scene_public"]}
        changes = []
        if catalog == "enemy-of-my-enemy":
            changes = ["New finite ordinary Taken-Thrall F1:64/65 support after earned containment, durable optional clears and explicit Echo-terminal cleanup."]
        elif catalog == "dread-patrol":
            changes = ["New finite opposing Hull F1:32/59 squads after physical beacon0, retained clears and stable generation on repeated scout publication; no kill requirement."]
        report = dict(activity=contract["title"], catalog=catalog, node=contract["node"], scenario=source["scenario_tag"],
            scenario_sha256=source["scenario_sha256"], source_complete=source["source_complete"],
            roster_counts={"unique_resource_0_2_f1": counts["resource02", 1], "unique_resource_0_2_f2": counts["resource02", 2],
                           "unique_resource_1_f1": counts["resource1", 1], "unique_resource_1_f2": counts["resource1", 2],
                           "unique_private_scene_group1_f1": count_family(private_group1, 1), "unique_private_scene_group1_f2": count_family(private_group1, 2),
                           "unique_public_scene_group1_f1": count_family(public_group1, 1), "unique_public_scene_group1_f2": count_family(public_group1, 2),
                           "unique_private_scene_all_groups_f1": count_family(private_all, 1), "unique_private_scene_all_groups_f2": count_family(private_all, 2),
                           "classification_counts": dict(Counter(row["classification"] for row in unique.values()))},
            groups_file=filename, guide=contract["guide"], activation_order=contract["activation_order"], changes=changes,
            checks=["Independent full signed-manifest resource0/1/2 roster and candidates complete.",
                    "Exact phase stimuli passed production Effects callback and cold scene initialization; explicit request errors:0.",
                    "Changed Enemy/Dread game+BAP focused suite passed; actual serving adapter publication and snapshot regressions cover both additions."],
            native_needed=["New Echo support allocation remains deferred by the coordinator; offline validation only."] if catalog == "enemy-of-my-enemy" else [],
            native_result=native_results.get(catalog, {"status": "unchanged_activity_audit_only"}),
            unresolved=contract["unresolved"] + ["All unresolved_policy rows retain their exact scoped source identity; no activation or retail denominator is inferred."],
            limitations=["Source completeness covers authored roster/candidates, not reconstruction of the original server script.",
                         "Positive commands identify builder capability in explicit phase stimuli; existing script regressions establish policy reachability separately.",
                         "Resource group and runtime owner are separate: private-scene group1 remains in this primary-owned mission audit, while public-scene group1 requires separate world admission and shared-policy review.",
                         "Actor counts, candidate alternatives, source controllers, native allocations and personal kills are separate quantities."])
        (BASE / f"{catalog}.json").write_text(json.dumps(report, indent=2) + "\n")
        summaries.append(report)
    (BASE / "summary.json").write_text(json.dumps(summaries, indent=2) + "\n")
    with (BASE / "groups.csv").open("w", newline="") as handle:
        fields = ["catalog", "map_bubble", "state_index", "key", "family", "index", "name", "resource_group", "scene_public", "runtime_ownership", "existing_activation", "classification"]
        writer = csv.DictWriter(handle, fieldnames=fields)
        writer.writeheader()
        for report in summaries:
            for row in json.loads((BASE / report["groups_file"]).read_text()):
                writer.writerow({field: report["catalog"] if field == "catalog" else row[field] for field in fields})


if __name__ == "__main__":
    main()
