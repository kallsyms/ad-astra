#!/usr/bin/env python3
"""Trace reward catalog fields to active writers or exact nonvisual roles."""
import collections
import datetime
import hashlib
import json
from pathlib import Path


ROOT = Path("progress_logs/2026-10-26-visual-semantics")


def main():
    inventory = ROOT / "inventory"
    symbols = [json.loads(line) for line in (inventory / "go-symbols.jsonl").read_text().splitlines()]
    sources = {(row["location"]["file"], row.get("owner"), row["name"]): row for row in symbols}
    known = {row["case_id"] for row in map(json.loads, (inventory / "master-cases.jsonl").read_text().splitlines())}

    def case(file, owner, name):
        key = "equipment::" + sources[(file, owner, name)]["id"]
        assert key in known
        return key

    store = "v2/internal/db/store.go"
    item_kind = case(store, "Item", "RawBAPKind")
    item_key = case(store, "Item", "RuntimeKeyHex")
    grant_kind = case(store, "GrantItemInput", "RawBAPKind")
    stack_file = "v2/internal/db/stack_awards.go"
    stack_hash = case(stack_file, "StackAward", "ItemHash")
    stack_quantity = case(stack_file, "StackAward", "Quantity")
    progression_file = "v2/internal/db/bounties.go"
    progression_slot = case(progression_file, "RewardProgression", "Slot")
    progression_values = case(progression_file, "RewardProgression", "Values")
    quest_kind = case("v2/internal/investment/quest_objectives.go", "QuestDefinition", "RawKind")
    quest_objective = case("v2/internal/investment/quest_objectives.go", "QuestObjective", "Hash")
    api_file = "v2/internal/investment/api_items.go"
    api_kind = case(api_file, "APIItemDefinition", "RawKind")
    api_hash = case(api_file, "APIItemDefinition", "Hash")
    history = "equipment::equipment.history.native_values"
    assert history in known
    specs = []

    def add(file, owner, field, classification, links, reason, evidence):
        specs.append((file, owner, field, classification, links, reason, evidence))

    relic = "v2/internal/investment/relic_activity_rewards.go"
    relic_reader = [relic + ":19-37 closed policy constructor",
                    "v2/internal/db/relic_activity_rewards.go:67-128 actual field readers and component early return",
                    "v2/internal/db/relic_components.go:13-93 distinct Archive component path"]
    for field in ["ActivityKind", "ActivityHash"]:
        add(relic, "RelicActivityReward", field, "nonvisual", [],
            "Returned context mirror has no production member read. Activity matching occurs in RelicActivityRewardFor's arguments/switch before construction. The ActivityHash zero-difficulty comment describes that selector branch, not a runtime test of this member; retain this annotation/implementation distinction.", relic_reader)
    add(relic, "RelicActivityReward", "RequiredItem", "lane", [item_kind],
        "Compact-kind prerequisite indexes the currently owned carried relic map and requires exactly one instance. It is a content selector/predicate for the shared item membership consumer, not a new native kind publication. Archive uses the separate early component path.", relic_reader)
    add(relic, "RelicActivityReward", "ConsumeItem", "lane", [item_key],
        "True deletes the qualified prerequisite runtime item and appends its exact key to retired membership before the ordinary grant. This source association identifies the consume effect; per-mission transaction branches are caveats, not additional field-completion gates.", relic_reader)
    for field, expectation in [("RequiredFlags", "true"), ("BlockedFlags", "false")]:
        add(relic, "RelicActivityReward", field, "supporting-container", [history],
            "Typed content-ID list resolves installed character_history descriptors. The common loop requires an available native value whose (value ==3) test is " + expectation + ". Keep the character-history domain distinct from schedule/availability enums; list entries are content, not new enum meanings.", relic_reader)
    add(relic, "RelicActivityReward", "ExcludedItems", "supporting-container", [item_kind],
        "Typed compact-kind prerequisite list rejects a reward while any listed carried relic exists. It shares the owned relic map/identity meaning; this is an eligibility list, not another native inventory vector or a trial per kind.", relic_reader)
    add(relic, "RelicActivityReward", "AwardKind", "lane", [grant_kind],
        "Selects either the special37367 component path or an ordinary grantQuestRelicTx definition. The normal path copies this compact kind into GrantItemInput.RawBAPKind. Preserve the distinct component/FIFO origin without treating the value as a loot proxy.", relic_reader)
    add(relic, "RelicActivityReward", "CompletionFlag", "nonvisual", [],
        "Closed current constructor sets this only for Archive/AwardKind37367, which returns through applyRelicComponentRewardTx before the generic CompletionFlag branch. That helper chooses5094 independently. The generic member read is unreachable with a nonzero current policy; no separate native flag effect is attributed to this field.", relic_reader)

    story = "v2/internal/investment/story_rewards.go"
    story_reader = [story + ":124-193 loader validation and declarative queries",
                    "v2/internal/investment/quest_chains.go:23-25 exact story-step conversion",
                    "v2/internal/db/mission_quests.go:114-121 current step identity check"]
    for field, target in [("Hash", "PublicHash"), ("RawKind", "RawKind")]:
        add(story, "StoryRewardItem", field, "lane", [case("v2/internal/investment/reward_policies.go", "QuestChainStep", target)],
            "Story chain conversion copies this exact identity into the common QuestChainStep child (Hash ->PublicHash, RawKind ->RawKind). Current successor/mission lookups consume that merged catalog. This is a shared content-selector association, not automatic reward permission or per-item visual acceptance.", story_reader)
    add(story, "StoryRewardItem", "Name", "nonvisual", [],
        "Copied into QuestChainStep.Name as declaration/report metadata; current production chain consumers use kind/hash/successor and do not read that Name for native text. The separate KnownQuestKindByName sandbox table is a different structure and is not aliased here.", story_reader)
    add(story, "StoryRewardItem", "Class", "nonvisual", [],
        "Loader checks Class <=ClassAny. StoryVendorOffers filters this declaration in a query helper with no current in-repo production caller; it does not authorize or grant native rewards. Preserve schema/query semantics separately from APIItemDefinition.ClassType's active equip policy.", story_reader + [story + ":217-234", "Production StoryVendorOffers call census: definition only"])
    for field in ["ItemType", "BucketHash", "TierType"]:
        add(story, "StoryRewardItem", field, "nonvisual", [],
            "Decoded declaration metadata has no current production member reader. Active reward materialization resolves APIItemDefinition separately; this declaration field is not the source of its native type/bucket/tier. Do not collapse the similarly named authoritative API catalog fields.", story_reader)

    collectible = "v2/internal/investment/collectible_rewards.go"
    collectible_reader = [collectible + ":20-40 exact definition consistency validation",
                          "v2/internal/bap/collectible_awards.go:100-115 Hash/Quantity ->StackAward",
                          "v2/internal/bap/crotas_end_rewards.go:54-69 same weekly stack materialization"]
    add(collectible, "CollectibleRewardItem", "Name", "nonvisual", [],
        "Expected name is checked against APIItemDefinition.Name for gold-chest source consistency, and Crota fills it from that definition. Neither active award handler uses it as native tooltip text. This is validation/report metadata, unlike the actual Hash/Quantity inputs.", collectible_reader)
    add(collectible, "CollectibleRewardItem", "RawKind", "nonvisual", [],
        "Gold-chest loader requires it to match the definition selected by Hash; Crota fills the same redundant identity. Both active grant handlers select by Hash rather than this member. Retain the exact source-consistency guard, not an independent native kind setter.", collectible_reader)
    add(collectible, "CollectibleRewardItem", "Hash", "lane", [stack_hash],
        "Gold-chest and Crota award handlers resolve this item definition and copy Hash into StackAward.ItemHash. The shared ordinary materializer owns the native item identity. Reward-content selection and character-level creation defaults are retained as origin caveats.", collectible_reader)
    add(collectible, "CollectibleRewardItem", "Quantity", "lane", [stack_quantity],
        "Both handlers copy Quantity into StackAward.Quantity before the common merge/new-stack writer. It is the same granted-unit amount, not a second counter or per-source array-position control.", collectible_reader)

    reward = "v2/internal/investment/reward_policies.go"
    reward_reader = [reward + ":87-102,138-151 hash/kind lookup and typed copies",
                     "v2/internal/db/activity_awards.go:185-216 admitted activity validation and XP amount",
                     "v2/internal/investment/mission_quest_policy.go:11-17 typed objective binding"]
    add(reward, "MissionRewardPolicy", "QuestObjective", "supporting-container", [quest_kind, quest_objective],
        "Optional typed MissionQuestObjective is copied and returned by SupportedMissionQuestObjective. Its existing raw-kind/objective-hash children select the mission quest counter; the pointer adds no extra visual scalar or general retail predicate engine.", reward_reader)
    add(reward, "MissionRewardPolicy", "Kind", "lane", [progression_values],
        "Selects the source completion policy by mission kind and must match the admitted instance before an XP bonus is applied. This is selection/validation context for the named progression consumer, not numeric equivalence to its values or Director display text.", reward_reader)
    add(reward, "MissionRewardPolicy", "ActivityHash", "lane", [progression_values],
        "Exact activity-variant selector owns completion XP across retries; a shared script name does not inherit another variant's bonus. Associate this source selector with its progression effect without creating a new native trial for each activity content ID.", reward_reader)
    add(reward, "MissionRewardPolicy", "XP", "lane", [progression_values],
        "Positive completion amount is copied into both CharacterXPProgressions slots as ActivityProgressionAward.Amount, then increments stored progression windows. This is the current declared preservation bonus; no recovered retail distribution or calendar reset meaning is implied.", reward_reader + ["v2/internal/db/activity_awards.go:203-216,232-247", "v2/internal/db/progression_baseline.go:131-151"])
    for field in ["Name", "Basis", "Sources"]:
        add(reward, "MissionRewardPolicy", field, "nonvisual", [],
            "Human/source annotation is returned with policy records (Sources is defensively copied) but no active completion/grant consumer reads it for native rendering or eligibility. Kind/ActivityHash/XP are the distinct active inputs.", reward_reader)

    award = "v2/internal/db/activity_awards.go"
    for field, target in [("Slot", progression_slot), ("Amount", progression_values)]:
        add(award, "ActivityProgressionAward", field, "lane", [target],
            "The award loop passes Slot/Amount directly to addRewardProgressionTx, which selects that persisted slot and adds the amount to its three stored windows. Reuse the existing progression child meaning; slot content and whole completion transaction policies are separate caveats.",
            [award + ":232-247", "v2/internal/db/progression_baseline.go:131-151", "v2/internal/bap/character_progressions.go:14-41 shared projection reader"])

    cryptarch = "v2/internal/investment/cryptarch.go"
    for field, children in [("Sales", [case(cryptarch, "CryptarchSale", name) for name in ["Vendor", "Sale", "CostKind"]]),
                            ("Pool", [api_kind, api_hash])]:
        add(cryptarch, "cryptarchPolicyData", field, "supporting-container", children,
            "Typed decoded collection already source-reviewed in the exact JSON supplement. Sales feeds ordinal/cost lookup; Pool feeds definition validation and same-rarity/bucket/class selection. Keep those child meanings and selection context rather than another vector-level trial.", [cryptarch + ":23-38,41-75", "inventory/root-supplement-adjudications.jsonl Cryptarch families"])
    for field, target in [("Kind", api_kind), ("Hash", api_hash)]:
        add(cryptarch, "cryptarchPoolItem", field, "lane", [target],
            "Kind selects APIItemByRawKind and Hash must equal that definition before filtering/selection; the selected definition reaches the ordinary backpack grant. Source identity association does not equate the cost or unused reward proxy with the granted item.", [cryptarch + ":61-75", "v2/internal/db/vendor_purchases.go:90-110", store + ":1045-1048"])

    assert len(specs) == 33
    files = [relic, story, collectible, reward, award, cryptarch, store,
             "v2/internal/db/relic_activity_rewards.go", "v2/internal/db/relic_components.go",
             "v2/internal/investment/quest_chains.go", "v2/internal/db/mission_quests.go",
             "v2/internal/bap/collectible_awards.go", "v2/internal/bap/crotas_end_rewards.go",
             "v2/internal/db/progression_baseline.go", "v2/internal/db/vendor_purchases.go"]
    frozen = {row["path"]: row["sha256"] for row in json.loads((inventory / "go-file-coverage.json").read_text())}
    hashes = {file: hashlib.sha256(Path(file).read_bytes()).hexdigest() for file in files}
    assert all(hashes[file] == frozen[file] for file in files)
    destination = inventory / "case-definition-gaps/infrastructure-proposed-links.jsonl"
    existing = [json.loads(line) for line in destination.read_text().splitlines()]
    previous = {row["source_id"]: row for row in existing}
    rows = []
    for file, owner, name, classification, links, reason, evidence in specs:
        symbol = sources[(file, owner, name)]
        row = {"proposal_id": "infra-equipment-source-" + symbol["id"].removeprefix("sym_"),
               "source_id": symbol["id"], "location": symbol["location"], "symbol": owner + "." + name,
               "proposed_classification": classification, "review_owner": "equipment",
               "proposal_kind": "reward-source-and-visible-child-context", "semantic_case_ids": links,
               "reason": reason, "source_evidence": evidence, "source_sha256": hashes,
               "review_status": "pending-root-or-owner-acceptance", "evidence_kind": "source-review-only",
               "dynamic_status": None, "batch": 14,
               "limits": ["Source association only; no native status promotion.",
                          "Named visible child meaning is separate from full reward-policy/transaction verification.",
                          "Content selectors retain exact identities without requiring one visual trial per catalog entry."]}
        if symbol["id"] in previous:
            assert previous[symbol["id"]] == row
        else:
            rows.append(row)
    with destination.open("a") as stream:
        for row in rows:
            stream.write(json.dumps(row, separators=(",", ":")) + "\n")
    all_rows = existing + rows
    accepted = {row.get("proposal_id") for row in map(json.loads, (inventory / "root-scope-adjudications.jsonl").read_text().splitlines())}
    batch_rows = [row for row in all_rows if row.get("batch") == 14]
    summary = {"generated_utc": datetime.datetime.now(datetime.timezone.utc).isoformat(),
               "proposed_source_ids": len(all_rows), "accepted_source_ids": sum(row["proposal_id"] in accepted for row in all_rows),
               "pending_source_ids": sum(row["proposal_id"] not in accepted for row in all_rows),
               "latest_batch": 14, "latest_batch_source_ids": len(batch_rows),
               "line_start": len(all_rows) - len(batch_rows) + 1, "line_end": len(all_rows),
               "latest_batch_classifications": dict(collections.Counter(row["proposed_classification"] for row in batch_rows)),
               "scope": "Active reward selection/materialization versus declaration metadata, redundant identity validation and unreachable current fields."}
    (destination.parent / "infrastructure-proposed-links-summary.json").write_text(json.dumps(summary, indent=2) + "\n")
    print(json.dumps(summary))


if __name__ == "__main__":
    main()
