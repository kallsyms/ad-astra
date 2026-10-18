"""Create finite story audit reports from the shared independent exporter.

Usage: python3 review.py --rosters FILE --runtime FILE --comparison FILE
The comparison is tools/population_roster_audit.py compare's groups.json.
Neither this review nor the builder probes establish natural reachability.
"""

import argparse
from collections import Counter
import csv
import hashlib
import json
from pathlib import Path


def identity(row):
    return row.get("key", row.get("registry")), row.get("variant", row.get("family")), row["index"]


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--rosters", type=Path, required=True)
    parser.add_argument("--runtime", type=Path, required=True)
    parser.add_argument("--comparison", type=Path, required=True)
    args = parser.parse_args()
    output = Path(__file__).resolve().parent
    repo = output.parents[2]
    rosters = json.loads(args.rosters.read_text())
    runtime = json.loads(args.runtime.read_text())
    followup_path = output / "restoration-builder-followup.json"
    if followup_path.exists():
        followup = json.loads(followup_path.read_text())
        runtime["positive_commands"].extend(followup["positive_commands"])
    compared = json.loads(args.comparison.read_text())
    guides = json.loads((output / "guide-evidence.json").read_text())
    node = {"guardian": 161, "restoration": 163, "dark-within": 165, "warmind": 167,
            "last-array": 169, "moon": 171, "worlds-grave": 173, "sword-crota": 175,
            "chamber-night": 177, "shrine-oryx": 179, "fist-of-crota": 204,
            "siege-warmind": 206, "the-wakening": 208}
    source_pins = {}
    summary = []
    all_rows = []
    for catalog, source in rosters.items():
        world = "patrol_world" if catalog in {"guardian", "restoration", "dark-within", "warmind", "last-array", "fist-of-crota", "siege-warmind"} else "moon_world"
        content = repo / "v2/internal/bap/content"
        catalog_scenes = json.loads((content / f"{catalog}_sensor_catalog.json").read_text())["scenario"]["scenes"]
        world_scenes = json.loads((content / f"{world}_sensor_catalog.json").read_text())["scenario"]["scenes"]

        def registered(scenes):
            return {(s["map_bubble"], s["state_index"], *identity(r)) for s in scenes for r in s["sensors"]}

        own, shared = registered(catalog_scenes), registered(world_scenes)
        compare_rows = {(r["map_bubble"], r["state_index"], *identity(r)): r for r in compared if r["catalog"] == catalog}
        descriptors = {(r["map_bubble"], r["state_index"], *identity(r)): r for r in source["descriptors"]}
        fixed = {(r["map_bubble"], r["state_index"], *identity(r)): r for r in source["fixed_actor_bindings"]}
        candidates = {(s["map_bubble"], s["state_index"], r["key"], 1, r["index"]): r
                      for s in source["candidates"]["scenes"] for r in s["squads"]}
        positive = {}
        for command in runtime["positive_commands"]:
            if command["activity_catalog"] == catalog:
                positive.setdefault((command["catalog"], *identity(command)), []).append(command)
        rows = []
        pins = {"scenario": source["scenario_tag"], "scenario_sha256": source["scenario_sha256"],
                "source_complete": source["source_complete"], "sources": {}}
        for scene in source["scenes"]:
            for sensor in scene["sensors"]:
                key = scene["map_bubble"], scene["state_index"], *identity(sensor)
                descriptor = descriptors.get(key, {})
                candidate = candidates.get(key, {})
                parent = fixed.get(key, {})
                groups = sensor["resource_groups"]
                scope = "groups_0_2" if any(g in (0, 2) for g in groups) else "group1_public" if scene["public"] else "group1_private"
                comparison = compare_rows.get(key, {})
                observations = comparison.get("activation_observations", [])
                active = comparison.get("classification") == "activated"
                activation = comparison.get("existing_activation", "unobserved")
                if sensor["variant"] == 2 or not active:
                    # A mission's explicit Role2 effect can address a source
                    # group1 row through its separate world catalog. Do not
                    # confuse that with an unmeasured ambient constructor.
                    direct_observations = []
                    for owner in (catalog, world):
                        for command in positive.get((owner, *identity(sensor)), []):
                            indices = command.get("scene_indices", [])
                            if command.get("scene_index") == scene["map_bubble"] * 8 + scene["state_index"] or len(indices) == 1 and indices[0] == scene["map_bubble"] * 8 + scene["state_index"]:
                                direct_observations.append(command)
                    if direct_observations:
                        observations = direct_observations
                        active = True
                        activation = "enabled_fixed_actor" if sensor["variant"] == 2 else "squad_demand"
                if sensor["variant"] == 2 and not active:
                    observations = []
                classification = "activated" if active else "unknown"
                decision = "retain existing finite builder policy; event reachability remains separate" if active else "retain inactive; original activation/variant membership is not recovered"
                if scope == "group1_public" and not active:
                    decision = "public-world policy review belongs to shared ambient audit"
                parent_reference = ""
                if parent:
                    packed = int(parent["squad_packed"], 16)
                    parent_reference = f"{parent['squad_key']}:{packed >> 24}:{packed & 0xffff}"
                evidence = ["independent complete raw scene roster", guides[catalog]["url"]]
                if active:
                    evidence.append("production builder capability only")
                row = dict(activity=guides[catalog]["activity"], catalog=catalog, node=node[catalog],
                           scenario=source["scenario_tag"], map_bubble=scene["map_bubble"],
                           state_index=scene["state_index"], state_hash=scene["state_hash"], scene_public=scene["public"],
                           key=sensor["key"], family=sensor["variant"], index=sensor["index"], name=sensor["name"],
                           resource_group=json.dumps(groups), scope=scope, existing_activation=activation,
                           classification=classification, prerequisites="; ".join(sorted({r["effect"] for r in observations})) or "original activation prerequisite unrecovered",
                           evidence="; ".join(evidence), decision=decision,
                           config_tag=descriptor.get("config_tag", ""), descriptor_offset=descriptor.get("descriptor_offset", ""),
                           config_sha256=descriptor.get("config_sha256", ""), parent_squad=parent_reference,
                           candidate_definition=candidate.get("definition_tag", ""), candidate_sha256=candidate.get("definition_sha256", ""),
                           candidate_categories=json.dumps(candidate.get("members", []), separators=(",", ":")),
                           mission_catalog_registered=key in own, world_catalog_registered=key in shared,
                           source_complete=source["source_complete"])
                if catalog == "restoration" and sensor["key"] == "b41e2f1d" and 4 <= sensor["index"] <= 9:
                    row["prerequisites"] += "; current positive Riksis BODY10/6 earns at most two optional refills; all current support slots clear before each release"
                    row["decision"] = "preserve initial required clears; two finite optional fixed-actor refills with new generations and durable individual retirement"
                    row["evidence"] += "; restoration-reinforcement-hardware.json native4107/4514/4518/4884/4898; restoration-followup.md"
                rows.append(row)
                if descriptor.get("config_tag"):
                    pins["sources"][descriptor["config_tag"]] = descriptor["config_sha256"]
                if candidate.get("definition_tag"):
                    pins["sources"][candidate["definition_tag"]] = candidate["definition_sha256"]
        all_rows.extend(rows)
        scope_counts = {scope: {"family1": sum(r["family"] == 1 for r in rows if r["scope"] == scope),
                                "family2": sum(r["family"] == 2 for r in rows if r["scope"] == scope),
                                "builder_activated_family1": sum(r["family"] == 1 and r["classification"] == "activated" for r in rows if r["scope"] == scope),
                                "builder_activated_family2": sum(r["family"] == 2 and r["classification"] == "activated" for r in rows if r["scope"] == scope)}
                        for scope in ("groups_0_2", "group1_private", "group1_public")}
        absent_private = [r for r in rows if r["scope"] != "group1_public" and not r["mission_catalog_registered"]]
        changes = []
        native = []
        if catalog == "last-array":
            changes = ["Seven optional Lunar upper controllers/eight normal categories, staged on first fresh search-phase admission; finite clears survive reentry."]
            native = ["Changed Lunar upper allocation, source-owned faction geometry and real movement/combat; prior required mission completion is retained."]
        if catalog == "shrine-oryx":
            changes = ["Four existing optional minion groups split into initial plus two current-BODY reinforcement rounds; finite clear tracking, core cleanup and conservative legacy restoration."]
            native = ["Changed Sardok reinforcement publication/allocation at actual damage crossings; no full replay of unchanged objectives."]
        if catalog == "restoration":
            changes = ["Two optional fixed-Vandal refills earned from qualified current Riksis BODY10/6; free-slot queue, new generations, individual clear retirement and conservative legacy suppression preserve initial required progression."]
            native = ["Changed Riksis BODY crossings, fixed Vandal refill allocation and cleared-actor replacement snapshot; prior required mission completion carries forward."]
        report = dict(activity=guides[catalog]["activity"], node=node[catalog], catalog=catalog,
                      scenario=source["scenario_tag"], source_complete=source["source_complete"],
                      roster_complete=source["roster_complete"], candidates_complete=source["candidates_complete"],
                      roster_counts=scope_counts, groups_file="full-roster.csv", group_filter={"catalog": catalog},
                      classification_counts=dict(Counter(r["classification"] for r in rows)),
                      guide_url=guides[catalog]["url"], guide_evidence_file="guide-evidence.json", changes=changes,
                      checks=["Independent raw all-state/resource roster with fixed-actor parent joins and all candidate definitions.",
                              "Positive normal production builders inventoried; custom legacy pure builders inventoried separately.",
                              "No activation from catalog presence, candidate multiplicity, name filters or absent source."],
                      native_needed=native,
                      unresolved=["Unobserved source controllers retain unknown original activation/variant membership; every row is explicit in full-roster.csv.",
                                  "Builder capability is not natural event reachability or a retail completeness percentage."],
                      omitted_private_catalog_rows=len(absent_private),
                      runtime_probe_unresolved=[r for r in runtime["unresolved"] if r["catalog"] == catalog])
        if absent_private:
            report["unresolved"].append("Source group1/private side-area rows are concretely absent from the selected mission catalog. PrimaryHostsPrivateAreas/privateResourceDefinitions makes these primary-owned; world metadata presence does not serve them. Side-area availability and activation timing remain unknown, so no blanket population enable follows.")
        if catalog == "shrine-oryx":
            report["unresolved"].append("Existing adapter has no full-wipe checkpoint policy; no new full-wipe restoration claim. Prior optional clear history was unobserved and cannot be reconstructed.")
        if catalog == "restoration":
            report["checks"].append("Independent32-packet hardware fixture pins Riksis generation1 and BODY10/6 before both refill commands, with support clears; current adapter/generation/snapshot/game regressions pass offline.")
            report["checks"].append("Actual initial constructor/effects plus complete original C06 3664..4391 pass with omitted parent generation. Distinct real Sessions with retained generation/current reset original/optional observations; cleanup2 negative and fresh low-sequence4→2 positive pass.")
            report["unresolved"].append("Free-slot queuing and two optional rounds reconstruct guide/native ordering rather than recover the full retail scheduler. Legacy optional history cannot be reconstructed; no new full-wipe checkpoint policy.")
            report["unresolved"].append("Only the exact three never-restarted original fixed parents use initial-constructor scope/freshness rather than a received generation proof. Underlying nil-generation core highwater poisoning by a future-generation report is not hardened or claimed covered; native same-session reentry remains unverified.")
            report["followup_evidence"] = "restoration-followup.md"
        (output / f"{catalog}.json").write_text(json.dumps(report, indent=2) + "\n")
        summary.append({k: report[k] for k in ("activity", "node", "catalog", "source_complete", "roster_counts", "changes", "native_needed", "omitted_private_catalog_rows")})
        source_pins[catalog] = pins
    with (output / "full-roster.csv").open("w", newline="") as handle:
        writer = csv.DictWriter(handle, fieldnames=list(all_rows[0]))
        writer.writeheader()
        writer.writerows(all_rows)
    (output / "summary.json").write_text(json.dumps(summary, indent=2) + "\n")
    (output / "source-pins.json").write_text(json.dumps(dict(
        rosters_sha256=hashlib.sha256(args.rosters.read_bytes()).hexdigest(),
        runtime_sha256=hashlib.sha256(args.runtime.read_bytes()).hexdigest(),
        restoration_followup_runtime_sha256=hashlib.sha256(followup_path.read_bytes()).hexdigest() if followup_path.exists() else None,
        scenarios=source_pins), indent=2) + "\n")
    print(f"Reviewed {len(rosters)} scenarios; {len(all_rows)} explicit F1/F2 source rows.")


if __name__ == "__main__":
    main()
