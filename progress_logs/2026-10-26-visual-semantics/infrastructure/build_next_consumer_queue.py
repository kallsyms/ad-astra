#!/usr/bin/env python3
"""Make a bounded next-control index without changing scope or result status."""
import collections
import datetime
import hashlib
import json
from pathlib import Path

from current_obligation_relations import annotate_case_view, load_current_obligation_relations


ROOT = Path("progress_logs/2026-10-26-visual-semantics")


def control(owner, key, stage, fields, criterion, limits):
    return dict(owner=owner, id=key, next_step=stage, exact_controls=fields,
                required_observation=criterion, limits=limits)


def main():
    inventory = ROOT / "inventory"
    cases = [json.loads(line) for line in (inventory / "master-cases.jsonl").read_text().splitlines()]
    source = [json.loads(line) for line in (inventory / "go-symbols.jsonl").read_text().splitlines()]
    declarations = {row["id"]: row for row in map(json.loads, (inventory / "master-declarations.jsonl").read_text().splitlines())}
    cases_by_id = {row["case_id"]: row for row in cases}
    obligation_links, obligation_inputs = load_current_obligation_relations(ROOT, cases_by_id)
    # These are deliberately selected next controls, not another source universe.
    groups = [
        control("identity", "fraction-consumers", "native_control",
                ["CharacterDisplay.LevelFraction", "PlayerSensorState.Level"],
                "Hold integer rank, effective rank and Light fixed; contrast the selected display cache separately from world-build fractional level and sensed level.",
                "The accepted effective-rank difficulty result does not qualify these other floats. Identity owns the current display-cache trial."),
        control("identity", "remaining-appearance-channels", "consumer_definition_first",
                ["Appearance.FeatureIndex", "Appearance.HairColor", "Appearance.FeatureColor", "Appearance.Personality"],
                "Identify a legitimate UI-generated selector and its exact native setter before contrasting an individual unresolved channel or personality effect.",
                "Human skin/hair/decal/face witnesses and the Exo creator endpoint are scoped results. Extra array channels and personality remain open; rendering artifacts limit palette interpretation."),
        control("identity", "selection-and-ownership", "native_route_witness",
                ["Account.SelectedCharacterID", "Account.ParentKeyHex", "Character.RuntimeKeyHex"],
                "Join the selected owned character and account to the correct roster and independently observed remote participant; distinguish equal names with separate keys.",
                "Keys are identity selectors, not independent visible numbers. Existing request/DB forwarding associations may supply source proof, while distinct routes retain their own witnesses."),
        control("identity", "compact-and-import-paths", "source_and_ingress_witness",
                ["CompactCharacterActivity.Class", "CharacterBase.ClassType", "CharacterBase.RaceHash", "CharacterBase.GenderType"],
                "Trace exact import normalization or compact-P2 publication into the already defined identity consumer; reuse qualified enum evidence only for that proven route.",
                "Do not repeat native creation solely for every import alias or treat public API output as an RPCS3 field."),
        control("equipment", "item-level-and-xp", "native_control",
                ["TalentState.ItemLevel", "TalentState.RequiredLevel", "TalentState.QualityLevel", "TalentState.XP", "Item.PowerLevel"],
                "Separate native item base/quality/requirement/XP controls and their menu or equip-gate effects; hold the definition and all other fields fixed.",
                "PowerLevel has origin-dependent materialization. Attack, character Light and effective rank are separate consumers; existing scalar and label observations do not qualify the policy chain."),
        control("equipment", "equipment-art", "native_control",
                ["equipmentRecord.arrangement", "equipmentRecord.pattern", "equipmentRecord.dyes", "ItemDye.Channel", "ItemDye.Color"],
                "Use a compatible equipped definition and qualified native render consumer for one arrangement/pattern/dye channel at a time, with exact restoration.",
                "Dye attempts were inconclusive. Public Name/Icon/ItemSubType output is not the native art producer. Emblem selector/member/world routes retain their scoped accepted evidence."),
        control("equipment", "talent-state-and-purchase", "native_control_and_policy",
                ["TalentState.Nodes", "TalentState.Rolls", "TalentState.Abilities", "TalentNodeUpgradeRequest.NodeIndex"],
                "Separate native acquired/selected node menu state from actual ability behavior, XP eligibility, exclusivity and the request-to-commit path.",
                "Historical joint node/ability acquisition is observational. A wrapper or API request alias does not establish each policy or combat ability."),
        control("equipment", "quantities-currencies-and-membership", "native_control_and_policy",
                ["Item.StackCount", "Currency.Value", "APIMutation.Amount", "APIMutation.ToVault", "SelectedItemReference.Slot"],
                "Qualify stack/currency displays and actual directional transfer/equip operations, with quantity, source/recipient membership and capacity independently recorded.",
                "APIMutation.Amount has whole/split transfer semantics; it is not a universal StackCount alias. Native carried/equipped/lock/Meta2 bit0 results remain limited to their reviewed subcases."),
        control("equipment", "quest-and-history", "native_control_and_policy",
                ["QuestObjectiveChange.Value", "QuestProgress.Values", "RuntimeItemState.Objectives", "RuntimeItemState.ObjectiveSelectors", "QuestEligibility.MinLevel", "QuestEligibility.History"],
                "Join actual counter/progression publication and named native/legacy history meanings to a qualified quest or access consumer; keep prerequisites separate from the displayed counter.",
                "Native HistoryUnknown/False/True and legacy encoding are separate definitions. Content hashes and source slots stay in the separate content inventory; a single history witness cannot certify every policy."),
        control("environment", "clock-consumers", "consumer_definition_first",
                ["GlobalActivityState.WorldServerTime", "ActivityGlobalDefinition.GameplayClockInitiallyPaused", "SelectedActivityDelta.WallTime"],
                "Resolve initial versus retained clock copies and the actual native consumer before another bounded initial/hot contrast.",
                "Clock names do not establish daylight. Existing untouched time series and hot-copy attempts retain their limits; WallTime application semantics remain unresolved."),
        control("environment", "cinematic-lifetime", "native_control_and_policy",
                ["CinematicSensorState.Phase", "CinematicSensorState.Source", "CinematicSensorState.Team", "ActivityLifetimeState.Phase", "ActivityLifetimeState.PhaseIndex", "ActivityLifetimeState.PhaseHash"],
                "Observe an actual source-qualified playback, stop/retirement and activity lifetime transition, distinguishing cinematic phase from activity lifetime enum values.",
                "Guardian phase observations are joint path witnesses, not independent enum causality. Film selectors are separate content; lost Guardian002 wire evidence supplies no acceptance."),
        control("environment", "performance-controller", "consumer_definition_first",
                ["PerformanceCommand.Task", "PerformanceCommand.State", "PerformanceCommand.Generation", "PerformanceSensorState.Arguments"],
                "Bind the authored performance controller to the rendered target and observe a controlled task/state or generation effect.",
                "Tower Cryptarch attempts are inconclusive. Command/initial-state forwarding can share source association, but target identity and native effect remain open."),
        control("environment", "load-and-spawn", "native_route_witness",
                ["GlobalActivityState.InsertionPoint", "GlobalActivityState.SpawnHash", "ActivityLifetimeState.MapBubble", "ActivityLifetimeState.SpawnOverrideSlice", "ActivityLifetimeState.SpawnPointName"],
                "Observe the intended scene/spawn through a qualified admission and boundary route with identity/epoch and fresh post-window transitions.",
                "BubbleStates/Parameters are containers. Checksums, transport keys and readiness scaffolding do not each require an independent rendering experiment."),
        control("actors", "warm-fixed-actor", "native_control",
                ["ActorSensorState.Enabled", "ActorSensorState.Generation", "ActorInitialState.Enabled", "ActorInitialState.Generation"],
                "Use the source-authored warm encounter; contrast actual allocation/withdrawal and a fresh generation with native bound identity and visible actor liveness.",
                "Enabled does not alone mean AI-active, vulnerable or dead. Initial/retained serializer paths need source association, not duplicate experiments merely for wrapper spelling."),
        control("actors", "squad-selection-and-routing", "native_control",
                ["SquadMemberSelection.CandidateSet", "SquadSensorState.SpawnSeed", "SquadSensorState.AIObjective", "SquadSensorState.PlacementSource", "SquadSensorState.ObjectiveAttachment"],
                "Use a known authored warm cohort to distinguish candidate choice, scorer seed, placement and AI objective attachment from requested population.",
                "F1 demand/generation/quota results apply only to their reviewed categories and cohort. Authored squad selectors remain content, not new numeric enum names."),
        control("actors", "retained-commands", "consumer_definition_first",
                ["ActorCommandChanges.Revision", "ActorCommandChanges.StartingCursor", "ActorRouteArgument.Name", "ActorRouteArgument.Values", "ActorToggleCommand.Enabled"],
                "Bind a legitimate named argument/command to its actual actor consumer, then contrast revision/cursor, the named input or its exact value with restoration.",
                "Commands/Entries/Arguments are supporting vectors. Float4 units depend on the authored name; no universal four independent visual controls are implied."),
        control("actors", "device-motion-and-vitality", "native_control",
                ["ObjectArgumentFields.Channel0Target", "ObjectArgumentFields.Channel0Revision", "ObjectArgumentFields.Channel0ImmediateRevision", "PlayerSensorState.Adjustments"],
                "Keep device current/target/revision and body/shield or adjustment consumers separate, with a qualified target and time-resolved observation.",
                "A shifting scan grid or historical combat image alone does not isolate motion/vitality. Team affiliation belongs to the separately qualified social/actor consumer work."),
        control("presentation", "remote-name-and-team", "native_control",
                ["ParticipationMember.DisplayName", "JoiningPlayer.Name", "PeerAdmission.PeerName", "PlayerSensorState.Team"],
                "Use the shared two-account Tower trial to contrast the subject's actual published name and Team while an independent observer records native effects.",
                "The self RPCN label, account source and remote member label are distinct. Team change detection is statically anchored; affinity/nameplate meaning remains unproven."),
        control("presentation", "objective-waypoint", "consumer_definition_first",
                ["PlayerObjectiveState.ProgressSource", "PlayerObjectiveState.ObjectiveCount", "ObjectiveWaypoint.Kind", "ObjectiveWaypoint.Source", "ObjectiveWaypoint.Target", "ObjectiveWaypoint.MapBubble", "ObjectiveWaypoint.Position"],
                "First obtain a visible source-qualified waypoint with legitimate Kind and Target, then contrast one routing/position coordinate or counter source.",
                "Kind3 with null Target was invisible; X/Y/Z/Map remain inconclusive. Timer/Waypoints vectors are supporting containers. Phase0/3 and marker0/9 evidence do not certify every phase or kind."),
        control("presentation", "wipe-and-results", "native_control",
                ["HardWipeState.RespawnRestricted", "ActivityScoreboardPlayer.CharacterKey", "ActivityScoreboardPlayer.ClearRewards", "ActivityScoreboardTeam.Team"],
                "Observe respawn restriction and an actual result screen with correct participant/stat/reward associations; contrast named child fields rather than the whole scoreboard.",
                "Only seven recovered statistic meanings are named obligations. Fifty-seven unrecovered slots remain unknown coverage, not trials; Players/Teams/Statistics wrappers are not independent visible knobs."),
        control("presentation", "authored-audio-and-template", "consumer_definition_first",
                ["AnnouncementStatus.Template", "MusicSensorState.Arguments"],
                "Identify a legitimate template or F5/F11 cue consumer and contrast the actual named selector/control in its owned scene.",
                "Title/Body and timer rate/clamp results retain their accepted scopes. Mission music enable policy, authored cue content and F11 versus F5 playback are separate; local audio configuration is not proof."),
    ]
    source_lookup = collections.defaultdict(list)
    for row in source:
        source_lookup[f"{row.get('owner', '')}.{row['name']}"].append(row)
    case_lookup = collections.defaultdict(list)
    for case in cases:
        for identifier in case["ast_ids"]:
            case_lookup[identifier].append(case)
    completed_groups = []
    for group in groups:
        if group["next_step"] == "native_control_and_policy":
            group["next_step"] = "native_control"
        group["completion_scope"] = "Qualify the named field/enum meaning in its scoped visible consumer. Business-policy caveats are limitations, not a requirement to test every transaction, eligibility branch, precedence combination or atomicity condition."
        group["source_bindings"] = []
        group["qualified_or_source_associated_controls"] = []
        group["scoped_witnesses_with_parent_scope_review"] = []
        for field in group["exact_controls"]:
            matches = source_lookup[field]
            binding = {
                "control": field,
                "source_ids": [row["id"] for row in matches],
                "locations": [row["location"] for row in matches],
                "case_refs": [annotate_case_view({"id": case["case_id"], "status": case["status"],
                               "classification": case["classification"],
                               "remaining_witnesses": case.get("remaining_witnesses", []),
                               "root_review": case.get("root_review")}, case["case_id"], obligation_links)
                              for row in matches for case in case_lookup[row["id"]]
                              if case["lane"] == group["owner"]],
                "binding_limit": "Exact declaration identity only; same spelling across packages is retained separately, not semantic equivalence.",
            }
            pending = [ref for ref in binding["case_refs"] if ref["classification"] == "lane"
                       and ref["status"] in {"not-run", "inconclusive"}]
            aliases = []
            for row in matches:
                decision = declarations[row["id"]].get("root_scope_adjudication") or {}
                # This exact coordinator-reviewed transform identifies both
                # the old ingress case and the already qualified native leaf.
                # Do not generalize it to arbitrary source aliases or policies.
                if decision.get("proposal_kind") != "exact-provider-transform-to-qualified-native-meaning":
                    continue
                original = decision.get("original_owner_case_id")
                targets = [cases_by_id[key] for key in decision.get("semantic_case_ids", []) if key in cases_by_id]
                if not targets or not all(case["status"] in {"verified-causal", "verified-observational",
                                                            "existing-qualified-visual-evidence"} for case in targets):
                    continue
                aliases.append({"source_id": row["id"], "original_case_id": original,
                                "qualified_native_case_ids": [case["case_id"] for case in targets],
                                "source_review": decision.get("source"), "limits": decision.get("limits", []),
                                "policy": "Source association reuses native meaning for planning; original case status and ingress-functionality limits are unchanged."})
                pending = [ref for ref in pending if ref["id"] != original]
            binding["pending_case_refs"] = pending
            binding["reviewed_native_leaf_associations"] = aliases
            binding["qualified_case_refs"] = [ref for ref in binding["case_refs"] if ref["status"] in {
                "verified-causal", "verified-observational", "existing-qualified-visual-evidence"}]
            binding["accepted_native_witnesses"] = [
                {"case_id": ref["id"], "status": ref["status"], "review": ref["root_review"],
                 "accepted_claim": cases_by_id[ref["id"]].get("accepted_claim"),
                 "accepted_scope": cases_by_id[ref["id"]].get("accepted_scope"),
                 "remaining_witnesses": cases_by_id[ref["id"]].get("remaining_witnesses", []),
                 "not_claimed": cases_by_id[ref["id"]].get("not_claimed", []),
                 "limits": cases_by_id[ref["id"]].get("runtime_limits")}
                for ref in binding["qualified_case_refs"] if ref["root_review"]
            ]
            binding["repeat_native_trial_requested"] = False
            if pending and binding["accepted_native_witnesses"]:
                binding["planning_status"] = "scoped_witness_exists_review_remaining_consumer"
                binding["next_action"] = (
                    "Read the accepted scope and source association before proposing another trial. "
                    "Pending generic parent cases do not require repeating this qualified consumer; "
                    "retain only a distinct named visible consumer as an additional obligation."
                )
                group["scoped_witnesses_with_parent_scope_review"].append(binding)
            elif pending or not binding["case_refs"]:
                binding["planning_status"] = "remaining_named_consumer" if pending else "source_definition_required"
                group["source_bindings"].append(binding)
            else:
                binding["planning_status"] = "scoped_witness_or_reviewed_source_association_retained"
                group["qualified_or_source_associated_controls"].append(binding)
        group["exact_controls"] = [binding["control"] for binding in group["source_bindings"]]
        group["explicit_case_controls"] = []
        if group["id"] == "fraction-consumers":
            group["required_observation"] = "Keep the remaining sensed-level and positional world-build fractional-level consumers separate from the qualified world display-fraction effect. Establish an actual named native consumer before a contrast."
            group["limits"] = "CharacterDisplay.LevelFraction world XP-bar effect is qualified; selected-route non-effect remains a scoped limit. It is not queued for another blanket completion trial."
            key = "identity::identity.display.fractional_level"
            case = cases_by_id[key]
            if case["status"] in {"not-run", "inconclusive"}:
                group["explicit_case_controls"].append({"case_id": key, "symbol": case["symbol"],
                                                       "status": case["status"], "claim": case["claim"],
                                                       "limit": "Positional wire field has no invented Go declaration binding."})
        if (not group["source_bindings"] and not group["explicit_case_controls"]
                and group["scoped_witnesses_with_parent_scope_review"]):
            group["next_step"] = "source_consumer_scope_review"
            group["required_observation"] = (
                "Compare accepted scoped witnesses with the generic pending parents. "
                "Do not repeat native contrasts unless a distinct named visible consumer remains."
            )
        if (not group["source_bindings"] and not group["explicit_case_controls"]
                and not group["scoped_witnesses_with_parent_scope_review"]):
            completed_groups.append(group)
    groups = [group for group in groups if group not in completed_groups]
    result = {
        "generated_utc": datetime.datetime.now(datetime.timezone.utc).isoformat(),
        "purpose": "Bounded practical next-consumer queue; no new scope, alias acceptance or dynamic result changes.",
        "planning_policy": "Controls with an accepted native witness move to source/remaining-consumer review. This does not alter pending parent statuses or request repeat experiments. Per-asset coverage and general business-policy caveats are not new named-field trials.",
        "current_obligation_metadata_inputs": obligation_inputs,
        "current_obligation_relations": obligation_links,
        "source_inputs": [{"path": str(path.relative_to(ROOT)), "sha256": hashlib.sha256(path.read_bytes()).hexdigest()}
                          for path in [inventory / "master-cases.jsonl", inventory / "master-declarations.jsonl", inventory / "root-result-reviews.jsonl",
                                       inventory / "root-scope-adjudications.jsonl", inventory / "root-supplement-adjudications.jsonl"]],
        "groups": groups,
        "retained_completed_scope_groups": completed_groups,
        "uncovered_declaration_index": "master-declarations.jsonl (every production Go declaration retained); case-definition-gaps/* for missing definitions",
        "full_pending_case_index": "remaining-trial-families.json (every pending eligible case retained once)",
        "separate_work": {
            "source_review": "DTOs, receipt wrappers and proven forwarding aliases require actual reader/writer review before another native experiment.",
            "policy": "Business-policy caveats are retained separately; complete branch/transaction/precedence verification is not a prerequisite to finishing a scoped named field/enum visual witness. Only distinct named visible effects create additional trial obligations.",
            "external": "Exact142 public response properties and external API labels stay outside RPCS3 trial totals; mutation inputs retain authoritative gameplay links.",
            "unknown": "Offset-only no-claim bytes and unnamed raw encodable values are retained unknowns. Concrete semantic comments remain open even when the field is named Unknown.",
            "content": "Assets, objective/squad IDs and mission phase vocabularies remain separately inventoried; representative assets qualify selectors without per-asset trials.",
        },
    }
    output = inventory / "next-consumer-queue.json"
    output.write_text(json.dumps(result, indent=2) + "\n")
    missing = [(group["id"], binding["control"]) for group in groups for binding in group["source_bindings"] if not binding["source_ids"]]
    print(json.dumps({"groups": len(groups), "bytes": output.stat().st_size, "unbound_controls": missing}))


if __name__ == "__main__":
    main()
