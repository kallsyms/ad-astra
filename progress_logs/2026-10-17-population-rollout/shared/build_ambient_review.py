"""Produce compact shared-world source/activation rows without name inference."""

import argparse
from collections import Counter
import gzip
import hashlib
import json
from pathlib import Path


parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument("--rosters", type=Path, required=True)
parser.add_argument("--runtime", type=Path, required=True)
parser.add_argument("--content", type=Path, required=True)
parser.add_argument("--output-dir", type=Path, required=True)
args = parser.parse_args()
source = json.loads(args.rosters.read_text())
runtime = json.loads(args.runtime.read_text())
observations = {(row["catalog"], row["map"], row["state"], row["registry"], row["index"]): row
                for row in runtime["ambient"]}
catalogs = ("patrol_world", "moon_world", "venus_world", "mars_world", "dreadnaught_world")
rows, summaries = [], []
for catalog in catalogs:
    authored = source[catalog]
    serving_path = args.content / f"{catalog}_sensor_catalog.json"
    serving = json.loads(serving_path.read_text())
    retained = {(scene["map_bubble"], scene["state_index"], sensor["key"], sensor["variant"], sensor["index"])
                for scene in serving["scenario"]["scenes"] for sensor in scene["sensors"]}
    definitions = {(scene["map_bubble"], scene["state_index"], squad["key"], squad["index"]): squad
                   for scene in authored["candidates"]["scenes"] for squad in scene["squads"]}
    for scene in authored["scenes"]:
        for sensor in scene["sensors"]:
            if 1 not in sensor["resource_groups"]:
                continue
            observation = observations.get((catalog, scene["map_bubble"], scene["state_index"], sensor["key"], sensor["index"])) if sensor["variant"] == 1 else None
            counts = observation.get("default_seed_counts") if observation else None
            positive = any(counts or [])
            reviewed = bool(observation and observation["reviewed_eligible"])
            legacy = bool(observation and observation["legacy_name_eligible"])
            definition = definitions.get((scene["map_bubble"], scene["state_index"], sensor["key"], sensor["index"])) if sensor["variant"] == 1 else None
            classification = "unknown_activation_condition"
            reason = "No recovered normal-mode activation predicate; authored presence does not establish ambient eligibility."
            if not scene["public"]:
                classification = "private_scene_requires_activity_ownership_review"
                reason = "Resource-group1 in a private scene can be primary-owned; a world constructor or catalog match is not serving admission."
            elif positive:
                classification = "activated_builder_capability"
                reason = "Actual public-scene constructor emitted positive desired demand at seed1/budget16; native reachability is separate."
            elif reviewed or legacy:
                classification = "eligible_local_policy_budget_zero"
                reason = "Eligible under existing local policy, but this seed/budget emitted no positive demand."
            elif sensor["variant"] == 2:
                reason = "No enabled fixed-actor ambient command observed; fixed placement alone does not establish a live actor or timing."
            row = dict(
                activity="shared-world", catalog=catalog, scenario=authored["scenario_tag"],
                map_bubble=scene["map_bubble"], state_index=scene["state_index"], state_hash=scene["state_hash"],
                source_scene_public=scene["public"], key=sensor["key"], family=sensor["variant"],
                index=sensor["index"], name=sensor["name"], resource_group=sensor["resource_groups"],
                retained_in_runtime_catalog=(scene["map_bubble"], scene["state_index"], sensor["key"], sensor["variant"], sensor["index"]) in retained,
                existing_activation="positive_dynamic_demand" if positive else "zero_at_seed_budget" if counts is not None else "no_ambient_command_observed",
                counts=counts, classification=classification, prerequisites=["owned admitted world scene", "existing eligibility policy", "retained fresh-scene budget"],
                evidence=["source-verification.json", "actual production newPublicScene seed1/budget16"],
                decision="preserve_existing_policy", unresolved=reason,
                reviewed_policy=reviewed, historical_name_policy=legacy,
                definition_tag=definition["definition_tag"] if definition else None,
                definition_sha256=definition["definition_sha256"] if definition else None,
                objective_config_sha256=definition.get("ai_objective", {}).get("config_sha256") if definition else None,
                authored_policy_count=len(definition.get("ai_objective", {}).get("policies", [])) if definition else None,
                member_category_count=len(definition["members"]) if definition else None,
            )
            rows.append(row)
    own = [row for row in rows if row["catalog"] == catalog]
    public = [row for row in own if row["source_scene_public"]]
    summaries.append(dict(
        activity="shared-world", catalog=catalog, scenario=authored["scenario_tag"],
        scenario_sha256=authored["scenario_sha256"], source_complete=authored["source_complete"],
        source_complete_scope="Supported scenario/resource/F1/F2 roster and squad candidate definitions; entity/template/script closure is separate.",
        roster_counts={"all_group1_by_family": dict(Counter(row["family"] for row in own)),
                       "public_group1_by_family": dict(Counter(row["family"] for row in public)),
                       "private_scene_group1_by_family": dict(Counter(row["family"] for row in own if not row["source_scene_public"]))},
        positive_ambient_builder_squads=sum(row["existing_activation"] == "positive_dynamic_demand" for row in own),
        positive_public_scene_squads=sum(row["existing_activation"] == "positive_dynamic_demand" for row in public),
        actor_demand_seed1_budget16=sum(sum(row["counts"] or []) for row in own),
        reviewed_eligible_controllers=sum(row["reviewed_policy"] for row in own),
        historical_eligible_controllers=sum(row["historical_name_policy"] for row in own),
        missing_from_serving_catalog=sum(not row["retained_in_runtime_catalog"] for row in own),
        classifications=dict(Counter(row["classification"] for row in own)),
        changes=[], checks=["62-catalog manifest/block verified independent source extraction", "actual production constructors", "exact scene/controller/source joins"],
        native_needed=[],
        unresolved=["Local cold ambient admission is explicit reconstruction, not recovered retail scheduling or respawn parity.",
                    "Historical prefix eligibility has potential timing/transport/private-scene issues that need typed activation and admission evidence.",
                    "Unobserved controllers remain unknown; names are not used to infer variant, event, quest, or transport membership."],
        serving_catalog_sha256=hashlib.sha256(serving_path.read_bytes()).hexdigest(),
    ))
args.output_dir.mkdir(parents=True, exist_ok=True)
with gzip.open(args.output_dir / "ambient-groups.json.gz", "wt") as handle:
    json.dump(rows, handle, separators=(",", ":"))
(args.output_dir / "ambient-summary.json").write_text(json.dumps(summaries, indent=2) + "\n")
