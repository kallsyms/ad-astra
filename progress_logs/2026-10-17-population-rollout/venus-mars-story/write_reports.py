#!/usr/bin/env python3
"""Materialize the reviewed lane judgments over independently extracted rows.

The source/compare outputs are inputs, never reconstructed from serving catalogs.
Positive rows record builder capabilities, not an execution or native percentage.
"""
import argparse
from collections import Counter
import copy
import gzip
import hashlib
import json
from pathlib import Path

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[2]
JUDGMENTS = {
    "a-strangers-call": {
        "verdict": "Keep the existing terminal sequence and three Academy defenses. No additional ordinary controller has a sufficiently qualified stage and AI route in this review.",
        "unused": "The 18 unused Academy squads include anchors, ledge combat, clouds, march groups and dummies. Their normal versus difficulty/cinematic/helper membership and defense assignment are not recovered. Tier2 or cloud names alone are not classification evidence.",
        "timing": "First-outpost guards are present before Ghost. The existing sensor_1 demand overlaps the ordinary shared outpost and is not a new post-hack wave; no shared ambient suppression is justified.",
        "gap": "Recover normal Academy approach/defense controller assignment, and template behavior for the helper-shaped candidates, before adding quotas.",
    },
    "ishtar-collective": {
        "verdict": "Preserve the current Cliffs encounter and three analysis defenses. The large unused wave roster cannot be enabled as four simultaneous ordinary waves.",
        "unused": "37 unused private squads include six additional Campus Fallen, ships, clouds and many wave alternatives. Prima explicitly adds two squads to every Heroic/Epic wave and further final Minotaurs; exact source membership remains unqualified. Six wave4 rows are not proof of a fourth normal wave.",
        "timing": "Cyclops/core collection precedes Campus traversal. Ghost analysis starts the ordered defense. Guide Cliffs reinforcements occur during combat, but no exact kill threshold or clock has been recovered.",
        "gap": "Map ordinary versus Heroic/Epic defense selection and the Cliffs reinforcement recurrence/cancellation; current one-shot support does not claim retail recurrence.",
    },
    "the-archive": {
        "verdict": "39 of 45 private squad rows have source-scoped builder capability, including fixed-parent joins. Preserve the existing Hall clear and conduit-driven four defenses.",
        "unused": "The six unused rows are sq_follow_f1 through sq_follow_f6 in map26. Guides place additional squads in Heroic/Epic, but do not map these six to normal defense stages or prove their difficulty membership.",
        "timing": "Hall combat precedes vault access; extraction starts the first attack; conduit interruptions and repairs separate later defenses.",
        "gap": "Recover activation and normal-mode membership for the six follow controllers. Their omission is bounded and explicit, rather than an assumed missing final wave.",
    },
    "scourge-of-winter": {
        "verdict": "Add two finite optional lower-lair cohorts on the current source pt_bottom entry during the Kell Guard stage. Preserve the three fixed Guard deaths as the sole mandatory lair quota.",
        "unused": "28 other private squads remain unresolved across lair, dock and ship. sq_caldera_ent01 is not assumed to be initial entry: its available AI area is high near the exit. Other ledges, dock/bridge/bay extras and ship control-room adds lack qualified source activation conditions.",
        "timing": "Source trigger 993ee7f8:F29:22 owns F58:44 and the full lower-room bounds. Guide entry combat precedes the Guard clear; exact assignment of these two squads to pt_bottom and finite quantities are reconstructed policy.",
        "gap": "Native-check current pt_bottom ownership, allocation and AI movement for the two added actors; recover separate dock/ship controller clocks before adding them.",
    },
    "eye-of-a-gate-lord": {
        "verdict": "Add two optional ascent cohorts, independently earned by source mid-stairs and top-hill volumes. Keep them through the summit objective transition, then retire them at actual boss summon.",
        "unused": "44 private rows remain unresolved, covering Campus gate/approach groups, alternate hill support and boss reinforcements. Proposed mid_hill01/02 policies contain unresolved external firing-area components; the selected mid sniper and top group have fully local source routes.",
        "timing": "Guides describe more Vex ahead during the ascent and standing in the summit ring to summon Zydron. Prima also describes periodic gate support until gates die and faster Heroic/Epic adds; exact controller clocks are not recovered. Overlapping ascent volumes are latched independently, including top-before-mid delivery.",
        "gap": "Native-check ordinary ascent volume crossings and the two owned allocations; gate recurrence and boss threshold-to-controller assignments remain unresolved.",
    },
    "exclusion-zone": {
        "verdict": "Retain the vacant pre-hack bunker and two ordered assault waves. Do not add backup squads at scene admission.",
        "unused": "Nine private rows remain unused: four checkpoint road groups, three ship controllers and two bunker backup Legionary groups. Ground-route timing and transport lifecycle are not independently mapped; a ship-like name is not enough to claim a transport exclusion.",
        "timing": "The bunker is empty until hacking opens the doors. First assault and reinforced second assault precede travel; Bracus/key combat is later.",
        "gap": "Recover current source triggers/kill thresholds for road groups and backup Legionaries, plus typed transport behavior for the ship candidates.",
    },
    "buried-city": {
        "verdict": "All 39 source-private squad rows are represented by positive builder demand or a positive fixed actor joined to its parent. No obvious additional private ground cohort remains in this source roster.",
        "unused": "No unobserved private F1 row remains after the independent exact-source comparison. This is accounting of capabilities, not proof that every event is reachable or that authored candidate counts equal retail enemy counts.",
        "timing": "Preserve signal-room interaction, building crossfire, upper guards and the ordered top-floor reinforcement clear before the final machine scan.",
        "gap": "No new code/native boundary introduced. Prior full mission acceptance stands; retail timing/count parity outside that acceptance is not newly measured.",
    },
    "gardens-spire": {
        "verdict": "All 32 private ground-parent rows are represented. The three remaining private F1 rows are independently typed dropship/pilot cohorts and remain outside mandatory ground kills.",
        "unused": "f305afe6:F1:31/33/35 join pilot F2:32/34/36. Existing source fixture resolves member6dcfb1b9, combatant802da5c4, entity80d0bf36 and AI component/interface80d1a82f/80d1a832 in all tiers. Their transport lifecycle remains inactive.",
        "timing": "Gate approach starts three ordered Iron Line waves; opening exposes exit Phalanxes; bridge stages precede activation and the final defense. Heroic/Epic additions stay separate.",
        "gap": "No obvious ground omission. Native ship movement/passenger lifecycle is not implemented or claimed by these counts.",
    },
    "rising-tide": {
        "verdict": "Retain 47 represented private squad rows, including the five fixed gate parents and Cyclops. Leave unqualified recurrent support and cloud controllers inactive.",
        "unused": "Eleven unused rows comprise six clouds and five support_infinite squads. The independent fixture types the platform cloud as memberf4ade490/combatant3dd6a2d6 rather than an ordinary Vex soldier. Other cloud behavior remains unqualified; names do not prove it. The guide supports continuing gate support but supplies no exact period or cancellation contract.",
        "timing": "Conflux guards precede scan; underground south/north rooms precede the Junction; five gates are destroyed before final cleanup and investigation.",
        "gap": "Recover actual recurrence period, per-gate stop condition and source cohort mapping. Do not enable all infinite groups once or attach their deaths to gate completion.",
    },
    "black-garden": {
        "verdict": "Preserve the source-scoped ordinary encounters and sequential three Progeny. The eight unobserved rows resolve to five independently typed cloud helpers and three separate cinematic-state parents.",
        "unused": "Five clouds have source fixed member6dcfb1b9/combatant3dd6a2d6 in black-garden-source-contract.json. Three f937a69b rows belong to map13 state1/global0 and the phase_lowergarden_cinematic prefab, separate from live ordinary Progeny. Neither set is added as normal soldier quotas.",
        "timing": "Scan both clusters before the conflux; clear arena Vex before sequential Progeny. Each boss death retires its own minions. Prima's Hydra50-percent Hobgoblins are explicitly Heroic/Epic.",
        "gap": "Helper/cinematic allocation and transport presentation are not claimed. No new ordinary ground omission is established by this roster.",
    },
    "a-kell-rising": {
        "verdict": "Retain the accepted mandatory Walker, pursuit, Skolas and three-defense progression, but flag population as thin: only20 of63 private squad rows have measured builder capability.",
        "unused": "43 private rows remain, including pool-wave, tunnel, cliff and pit support. The guide confirms ordinary route resistance, so this is a real population reconstruction backlog, not a claim all unused squads are alternatives. Exact assignment, trigger/kill clocks, AI interfaces and count policy are insufficient for an obvious safe staged addition.",
        "timing": "Walker precedes deck Servitor, then Skolas reveal, pursuit support, two Silent Fang, and Guard/Scorch-Cannon defenses. The guide's five-to-ten-minute duration is not a spawn timer.",
        "gap": "Recover finite route stages for pool/tunnel/cliff/pit support. Shared group1 has298F1/46F2 in exact source; the embedded36F1/1F2 subset must not be used as its denominator.",
    },
    "the-silent-fang": {
        "verdict": "Retain the accepted corridor/bridge progression and three staged outdoor attacks. Extra intro/bounce cohorts lack qualified ordinary activation and must not become mandatory wave quotas.",
        "unused": "20 private squads remain, including corridor/landing choices, outdoor intro groups, drop_b extras, bounce and ship controllers. Existing source fixture explicitly leaves transport pilots, optional named choices lacking AI identities and bounce populations outside required kill quotas. wanted_main_squad is not classified as a quest from its name.",
        "timing": "Travel encounters precede outdoor wave1; its clear enables dropship wave2; later Servitor/stealth wave3 ends on full clear. The similarly named Prima Grottos bounty is a different activity and is rejected for story timing.",
        "gap": "Qualify source AI identities and normal stage assignments for corridor/intro/bounce support; preserve optional versus required distinctions.",
    },
    "ruling-house": {
        "verdict": "Preserve accepted Servitor and three-Baron gates, with Barons killable in any order. Report the unimplemented route/support population rather than declaring parity.",
        "unused": "46 private rows remain across Grottos/Refinery crossfire and final adds, including tier2-shaped alternatives. Guides confirm support belongs here, but do not recover normal tier membership, source clocks or exact AI routing. The existing typed fixture qualifies only the selected19 parent cohorts; unused cohort AI interfaces remain a concrete gap.",
        "timing": "Two interference Servitor stages precede Rocket Yard and Kings' Watch room travel, followed by the three Barons with support. Support deaths are not additional Baron gates.",
        "gap": "Recover route volumes and ordinary add membership. Name-only t2 exclusion or activating every crossfire row on load would both be unsupported.",
    },
    "wolves-gambit": {
        "verdict": "Retain the opening clear, timed six-Oracle window and three final fixed Wolf Guard parents. Dynamic intro demand and its authored fixed actor are alternative allocation paths, not two enemies.",
        "unused": "12 private F1 rows remain: initial captain/Dregs, alternate final captain parents, and six map28 door/Vex/skiff controllers. Fresh verified candidates resolve the old missing-six extraction gap; activation timing remains unknown. Final alternate captain rows are not enabled beside existing fixed bosses.",
        "timing": "Entrance combat precedes Oracles; Fallen attack during the timed Oracle window; all six Oracles precede the final Guard fight. Continuous guide support does not establish an exact controller period or reset policy.",
        "gap": "Recover Oracle-window recurrence and normal choice mapping for unused parents. Six old candidate-source omissions are now source-complete, never treated as zero.",
    },
    "queens-ransom": {
        "verdict": "Preserve the accepted lower clear, lift, timed-platform traversal, upper Captain/Servitors and nonlethal Skolas capture. Do not convert capture to a boss death or load all upper adds together.",
        "unused": "34 private rows remain across lower reinforcements, upper support, ships, boss adds/tier2 alternatives, clouds and gate prefabs. The exact verified roster/candidates do not include full entity/template closure: sq_cloud entity80ffaabd is unavailable in that closure, so its non-AI helper claim is not upgraded to proof here.",
        "timing": "Lower combat precedes the lift console; upper travel and retreating Captain precede two portal Servitors; sufficient damage captures Skolas alive. Boss reinforcement HP/timer mappings are not recovered.",
        "gap": "Recover source boss thresholds, ordinary add choice and template behavior for helper candidates. Current10 of44 parent capabilities is bounded acceptance, not a population-completeness claim.",
    },
}


def read_json(path):
    return json.loads(Path(path).read_text())


def compressed_json(path, value):
    encoded = (json.dumps(value, sort_keys=True, separators=(",", ":")) + "\n").encode()
    path.write_bytes(gzip.compress(encoded, mtime=0))


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--rosters", type=Path, required=True)
    parser.add_argument("--comparison", type=Path, required=True)
    args = parser.parse_args()
    rosters = read_json(args.rosters)
    compared = read_json(args.comparison)
    guides = read_json(HERE / "guide-timing.json")
    commands = read_json(HERE / "scoped-positive-commands.json")["positive_commands"]
    source_summary = read_json(HERE.parent / "shared/rosters-summary.json")
    all_rows = []
    summaries = []
    for activity, source in rosters.items():
        judgment = JUDGMENTS[activity]
        rows = copy.deepcopy([row for row in compared if row["activity"] == activity])
        normal_node = rows[0]["node"]
        for row in rows:
            row["scope"] = "shared" if row["resource_groups"] == [1] else "private"
            row["evidence"] = ["../shared/verified-source-receipt.json", "../shared/rosters-summary.json", "guide-timing.json#" + activity]
            if row["existing_activation"] != "unobserved":
                row["classification"] = "activated"
                row["decision"] = "retain source-scoped builder capability; event reachability and native allocation are separate"
                row["prerequisites"] = sorted({obs["effect"] for obs in row["activation_observations"]})
                row["evidence"].append("scoped-positive-commands.json")
            elif row["scope"] == "shared":
                row["classification"] = "unknown"
                row["decision"] = "shared group1 accounting only; generalized ambient worker owns activation review; unrequested shared capability is not a mission omission"
                row["prerequisites"] = ["shared destination scene and its own controller policy; not mission load"]
            else:
                row["classification"] = "unknown"
                row["decision"] = judgment["unused"]
                row["prerequisites"] = [judgment["gap"]]
            if activity == "gardens-spire" and row["key"] == "f305afe6" and row["index"] in [31, 33, 35]:
                row["classification"] = "transport"
                row["evidence"].append("../../../v2/internal/bap/testdata/gardens-spire-source-contract.json#fixed_actors")
            if activity == "black-garden" and row["existing_activation"] == "unobserved" and row["scope"] == "private":
                row["classification"] = "alternative" if row["state_index"] == 1 else "transport_or_helper"
                row["evidence"].append("../../../v2/internal/bap/testdata/black-garden-source-contract.json#fixed_actors")
            if activity == "rising-tide" and row["key"] == "c38f3243" and row["index"] == 8:
                row["classification"] = "transport_or_helper"
                row["evidence"].append("../../../v2/internal/bap/testdata/rising-tide-source-contract.json#fixed_actors")
            if (activity == "scourge-of-winter" and row["key"] == "993ee7f8" and row["index"] in [5, 14]) or (activity == "eye-of-a-gate-lord" and row["key"] == "e2e79d8e" and row["index"] in [34, 35]):
                row["classification"] = "activated_optional"
                row["decision"] = judgment["verdict"]
                row["prerequisites"] = [judgment["timing"]]
                row["reconstruction"] = "exact source identities and local AI routes; trigger-to-cohort assignment and finite count are reconstructed policy"
        # Preserve every F2 source sensor and its exact raw parent binding. A
        # dynamic F1 parent need not allocate its fixed actor concurrently.
        for scene in source["scenes"]:
            for sensor in scene["sensors"]:
                if sensor["variant"] != 2:
                    continue
                scope = "shared" if sensor["resource_groups"] == [1] else "private"
                bindings = [binding for binding in source["fixed_actor_bindings"]
                            if binding["key"] == sensor["key"] and binding["index"] == sensor["index"]
                            and binding["map_bubble"] == scene["map_bubble"]
                            and binding["state_index"] == scene["state_index"]]
                parent_ids = {(binding["squad_key"], int(binding["squad_packed"], 16) & 0xFFFFFF) for binding in bindings}
                parent_rows = [row for row in rows if row["family"] == 1 and (row["key"], row["index"]) in parent_ids
                               and row["map_bubble"] == scene["map_bubble"] and row["state_index"] == scene["state_index"]]
                observations = [command for command in commands if command["catalog"] == activity and command["registry"] == sensor["key"]
                                and command["family"] == 2 and command["index"] == sensor["index"]
                                and len(command.get("scene_indices", [])) == 1 and command["scene_indices"][0] // 8 == scene["map_bubble"]
                                and command["scene_indices"][0] % 8 == scene["state_index"]]
                classification = "activated" if observations else "unknown"
                decision = "positive fixed actor command; parent joined independently" if observations else "no positive fixed actor command measured; not zero source and not automatically missing alongside dynamic parent"
                if not observations and any(parent["classification"] in ["transport", "transport_or_helper", "alternative"] for parent in parent_rows):
                    classification = next(parent["classification"] for parent in parent_rows if parent["classification"] in ["transport", "transport_or_helper", "alternative"])
                    decision = "inherits independently reviewed source parent classification; fixed allocation remains unmeasured"
                if not observations and any(parent["existing_activation"] == "squad_demand" for parent in parent_rows):
                    decision = "dynamic parent already has a positive path; source fixed actor is retained as distinct allocation capability, not counted as an extra required enemy"
                    if activity == "wolves-gambit" and any(parent["name"] == "sq_intro_cap" for parent in parent_rows):
                        classification = "alternative"
                        decision = "production wolves_gambit_population.go explicitly uses dynamic intro candidate and never binds this fixed actor beside it"
                fixed = {"activity": activity, "catalog": activity, "node": normal_node, "scenario": source["scenario_tag"],
                         "map_bubble": scene["map_bubble"], "state_index": scene["state_index"], "state_hash": scene["state_hash"],
                         "key": sensor["key"], "family": 2, "index": sensor["index"], "name": sensor["name"],
                         "resource_groups": sensor["resource_groups"], "scope": scope, "source_complete": source["source_complete"],
                         "source_parent_bindings": bindings, "parent_squad_rows": [{"key": key, "family": 1, "index": index} for key, index in sorted(parent_ids)],
                         "existing_activation": "fixed_actor" if observations else "unobserved", "activation_observations": observations,
                         "classification": classification, "decision": decision,
                         "prerequisites": sorted({obs["effect"] for obs in observations}) if observations else ["parent/controller-specific allocation policy not proven by a zero dynamic demand"],
                         "evidence": ["../shared/verified-source-receipt.json", "../shared/rosters-summary.json", "scoped-positive-commands.json"]}
                rows.append(fixed)
        all_rows.extend(rows)
        private = [row for row in rows if row["scope"] == "private"]
        counts = {}
        for scope in ["private", "shared"]:
            counts[scope] = {"F1": sum(row["scope"] == scope and row["family"] == 1 for row in rows),
                             "F2": sum(row["scope"] == scope and row["family"] == 2 for row in rows),
                             "F1_classifications": dict(Counter(row["classification"] for row in rows if row["scope"] == scope and row["family"] == 1))}
        changed = activity in ["scourge-of-winter", "eye-of-a-gate-lord"]
        report = {"format_version": 1, "activity": activity, "catalog": activity, "normal_node": normal_node,
                  "scenario": source["scenario_tag"], "scenario_sha256": source["scenario_sha256"],
                  "source_complete": source["source_complete"], "roster_complete": source["roster_complete"], "candidates_complete": source["candidates_complete"],
                  "source_complete_scope": "supported F1/F2 rosters, exact fixed-parent bindings and candidate definitions; not complete entity/AI/template/script closure",
                  "consumed_source_receipt": source_summary.get(activity), "roster_counts": counts,
                  "verdict": judgment["verdict"], "when": judgment["timing"], "unused_review": judgment["unused"],
                  "guide_sources": guides["activities"][activity],
                  "groups": [{key: row[key] for key in ["key", "family", "index", "resource_groups", "map_bubble", "state_index", "name", "existing_activation", "classification", "prerequisites", "evidence", "decision"]} for row in private],
                  "all_source_rows": "full-reviewed-rows.json.gz (filter activity; includes group1 and fixed-parent proof)",
                  "changes": [judgment["verdict"]] if changed else [],
                  "checks": ["direct ordinary builder capability export for this catalog and all serving scene initializers; canonical normal node only, no alias/event reachability claim"] + (["focused BAP/game source, cold-snapshot, lifecycle and negative tests passed; focused-checks.log"] if changed else ["source/guide review; existing whole-mission acceptance retained; no new production behavior"]),
                  "native_needed": [judgment["gap"]] if changed else [],
                  "unresolved": [judgment["gap"]],
                  "limits": ["Scene occurrences, authored candidate alternatives and positive builder capabilities are different denominators; none is a retail completeness percentage.",
                             "Group1 is retained separately and is owned by the shared ambient review. No unrequested shared builder capability is labeled a private omission.",
                             "No native claim follows from these offline rows. Statically valid aliases have not been replayed by this finite canonical-node probe."]}
        native_receipts = {
            "scourge-of-winter": "native-scourge/receipt.json",
            "eye-of-a-gate-lord": "native-gate-lord/receipt.json",
        }
        receipt_path = native_receipts.get(activity)
        if receipt_path and (HERE / receipt_path).exists():
            native = json.loads((HERE / receipt_path).read_text())
            report["native_validation"] = {
                "receipt": receipt_path,
                "status": native["status"],
                "result": native["result"],
                "gaps": native["native_gaps"],
            }
            report["native_needed"] = native["native_gaps"]
            source_backlog = (
                "Recover separate dock/ship controller clocks before adding their unresolved groups."
                if activity == "scourge-of-winter"
                else "Gate recurrence and boss threshold-to-controller assignments remain unresolved."
            )
            report["unresolved"] = native["native_gaps"] + [source_backlog]
        (HERE / (activity + ".json")).write_text(json.dumps(report, indent=2) + "\n")
        summaries.append({"activity": activity, "node": normal_node, "source_complete": source["source_complete"], "roster_counts": counts, "verdict": judgment["verdict"], "changed": changed, "report": activity + ".json"})
    compressed_json(HERE / "full-reviewed-rows.json.gz", all_rows)
    compressed_json(HERE / "source-parent-proof.json.gz", {activity: {key: source[key] for key in ["scenario_tag", "scenario_sha256", "fixed_actor_bindings"]} for activity, source in rosters.items()})
    result = {"format_version": 1, "activities": summaries, "full_rows": len(all_rows),
              "private_F1": sum(row["scope"] == "private" and row["family"] == 1 for row in all_rows),
              "private_activated_F1": sum(row["scope"] == "private" and row["family"] == 1 and row["classification"].startswith("activated") for row in all_rows),
              "rosters_input_sha256": hashlib.sha256(args.rosters.read_bytes()).hexdigest(),
              "comparison_input_sha256": hashlib.sha256(args.comparison.read_bytes()).hexdigest()}
    (HERE / "summary.json").write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps({key: value for key, value in result.items() if key != "activities"}))


if __name__ == "__main__":
    main()
