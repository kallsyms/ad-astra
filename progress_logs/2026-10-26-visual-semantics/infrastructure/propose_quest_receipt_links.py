#!/usr/bin/env python3
"""Append a bounded source-only review of the quest reward receipt fields."""
import collections
import datetime
import hashlib
import json
from pathlib import Path


ROOT = Path("progress_logs/2026-10-26-visual-semantics")


def main():
    inventory = ROOT / "inventory"
    symbols = [json.loads(line) for line in (inventory / "go-symbols.jsonl").read_text().splitlines()]
    source = {(row["location"]["file"], row.get("owner"), row["name"]): row for row in symbols}
    cases = [json.loads(line) for line in (inventory / "master-cases.jsonl").read_text().splitlines()]
    cases_by_source = collections.defaultdict(list)
    for case in cases:
        for identifier in case["ast_ids"]:
            if case["lane"] == "equipment":
                cases_by_source[identifier].append(case["case_id"])

    def child(file, owner, name):
        row = source[(file, owner, name)]
        assert cases_by_source[row["id"]], (owner, name)
        return cases_by_source[row["id"]]

    progress = child("v2/internal/db/quest_progress.go", "QuestProgress", "Values")
    definition = child("v2/internal/db/quest_progress.go", "QuestProgress", "Definition")
    complete = child("v2/internal/db/quest_progress.go", "QuestProgress", "ObjectivesComplete")
    membership = child("v2/internal/db/store.go", "Item", "RuntimeKeyHex")
    native_values = child("v2/internal/bap/resource_state.go", "CharacterInvestmentState", "NativeValues")
    prior_step = child("v2/internal/investment/quest_objective_events.go", "QuestObjectiveEventBinding", "PriorStepHash")
    choice = child("v2/internal/investment/reward_policies.go", "QuestVendorBinding", "ChoiceHash")
    step = child("v2/internal/investment/quest_progression_policy.go", "QuestStepTransition", "StepHash")
    xp = child("v2/internal/investment/talents.go", "TalentState", "XP")
    acquisition = child("v2/internal/db/quest_acquisition.go", "QuestAcquisitionReceipt", "RuntimeKeyHex")
    common = ["v2/internal/db/quest_rewards.go:82-119 trigger/definition validation and exact retained-claim retry",
              "v2/internal/db/quest_rewards.go:203-297 receipt creation after transactional costs/grants/native effects",
              "v2/internal/db/quest_vendor_actions.go:63-82 appendClaim derives current mutation identities",
              "v2/internal/bap/quest_inventory.go:16-134 current-state projection, typed tombstones and optional native vector"]
    entries = [
        ("CompletedProgress", "supporting-container", progress + definition + complete + native_values,
         "Retained typed QuestProgress, not another independent progression vector. It returns the exact completed result for an identical retired-step retry and is re-evaluated against the terminal definition before rebuilding native scalar effects. Keep definition/evaluation/version policy and scalar child obligations.",
         ["v2/internal/db/quest_progress.go:174-186 completed-event replay", "v2/internal/db/quest_native_values.go:150-175 terminal receipt qualification and native-value repair"]),
        ("CompletionRequest", "nonvisual", [],
         "Serialized exact final request for idempotent retry equality after step retirement. It is compared with the current normalized request, not rendered or interpreted as objective text. The once-award/retry policy remains an operation obligation.",
         ["v2/internal/db/quest_progress.go:183,284", "v2/internal/db/mission_quests.go:219"]),
        ("CharacterID", "nonvisual", [],
         "Receipt mirror of the transaction's already owned character ID. Current readers select receipts by the SQL character scope; no production reader uses this member as a new numeric display control. Account/character ownership predicates remain in the authoritative request/store path.",
         ["v2/internal/db/quest_rewards.go:208,374-392", "v2/internal/db/quest_facts.go:328-353 scoped receipt queries"]),
        ("RuntimeKeyHex", "lane", membership,
         "Exact retired quest-instance identity, reused for retry equality, legacy tombstone fallback and runtime allocator collision avoidance. Associate it with owned runtime membership/retirement; do not create an unrelated visible-number experiment. Key lifetime, ownership and receipt-scoped retirement remain required.",
         ["v2/internal/db/quest_rewards.go:112", "v2/internal/db/quest_vendor_actions.go:65-69", "v2/internal/bap/quest_inventory.go:134-142", "v2/internal/db/runtime_keys.go:135-140"]),
        ("StepHash", "lane", step + native_values,
         "Content-bound completed-step selector used to validate a terminal receipt against its current transition and to address the retained receipt. It is not a second native hash field; retain the source-policy/terminal-repair association and separate content identity inventory.",
         ["v2/internal/db/quest_native_values.go:151-164", "v2/internal/db/quest_rewards.go:274-296"]),
        ("ChoiceHash", "lane", choice,
         "Retained choice identity for exact retry equality and vendor choice eligibility. The actual item choice is resolved from policy before grant. Associate with the same choice predicate; do not infer native tooltip control or certify reward delivery from equality alone.",
         ["v2/internal/db/quest_rewards.go:112,169-183", "v2/internal/db/quest_vendor_actions.go:231-238,353-359"]),
        ("SuccessorKey", "lane", membership,
         "Allocated successor instance identity forwarded into granted membership and allocator seeding. Actual successor insertion is controlled by the source chain before the receipt field is assigned. Preserve chain eligibility and native successor delivery as distinct obligations.",
         ["v2/internal/db/quest_rewards.go:244-257", "v2/internal/db/quest_vendor_actions.go:71-73", "v2/internal/db/runtime_keys.go:135-140"]),
        ("GrantedItems", "supporting-container", membership + prior_step,
         "Typed vector of actual committed reward identities. appendClaim forwards them as granted membership, legacy allocator seeding reserves them, and questEquipmentConditionTx requires the currently equipped key to belong to this prior reward. Keep that tutorial/prior-step predicate as a separate policy; the list itself adds no new numeric display field.",
         ["v2/internal/db/quest_rewards.go:228-242", "v2/internal/db/quest_vendor_actions.go:70", "v2/internal/db/quest_facts.go:341-371", "v2/internal/db/runtime_keys.go:135-140"]),
        ("RetiredKeys", "supporting-container", membership,
         "Typed vector of the current mutation's deleted quest/cost-stack identities, forwarded into validated resource tombstones. Current-state recovery deliberately does not replay unrelated historical deletions. Preserve retirement/delivery/ownership semantics; no independent visible number is claimed for each key.",
         ["v2/internal/db/quest_rewards.go:185-202,224-226", "v2/internal/db/quest_vendor_actions.go:65-69", "v2/internal/bap/quest_conditions.go:76-88", "v2/internal/bap/quest_inventory.go:36-53,134-142"]),
        ("Marks", "nonvisual", [],
         "Post-credit delta returned by grantCappedAccountCurrencyTx and retained as receipt audit. Native quest inventory rebuilds the actual persisted account currency state, without reading claim.Marks. The declared marks award/cap and balance-display consumers remain separately open.",
         ["v2/internal/db/quest_rewards.go:218-221", "v2/internal/bap/quest_inventory.go:16-17"]),
        ("Glimmer", "nonvisual", [],
         "Post-credit delta returned by grantCappedAccountCurrencyTx and retained as receipt audit. Native projection reads persisted balances, not this receipt delta. Actual policy amount/cap and currency display are not excluded or qualified by this association.",
         ["v2/internal/db/quest_rewards.go:209-216", "v2/internal/bap/quest_inventory.go:16-17"]),
        ("ClaimedAt", "nonvisual", [],
         "UTC RFC3339Nano audit timestamp stored with the committed receipt. No production consumer compares it for cooldown/expiry or renders it; do not invent a gameplay-time meaning.",
         ["v2/internal/db/quest_rewards.go:207-208,274-297,374-392"]),
        ("DefinitionVersion", "nonvisual", [],
         "Schema/policy identity guard prevents later source policy from reinterpreting a completed receipt's scalar effects. It has an actual validation consumer, but no independent native text/scalar rendering meaning. Retain the guarded terminal-repair policy.",
         ["v2/internal/db/quest_rewards.go:208", "v2/internal/db/quest_native_values.go:160-165"]),
        ("Acquisitions", "supporting-container", acquisition + native_values,
         "Typed child receipts created by explicitly named cross-parent acquisition policies. Their actual runtime keys and native-values flags are forwarded by appendClaim/strike credit. Keep acquisition eligibility and granted/native child effects; no separate experiment for the parent slice spelling.",
         ["v2/internal/db/quest_rewards.go:279-297", "v2/internal/db/quest_vendor_actions.go:74-77", "v2/internal/db/strike_quest_credit.go:141-145"]),
        ("NativeValuesUpdated", "lane", native_values,
         "Publication selector: ORs committed/current qualified stage effects into QuestVendorActionResult; BuildQuestInventoryUpdate emits the persisted selected native vector only when qualified. It is not a second stored native scalar vector. The repair/retry/publication condition remains an actual route obligation.",
         ["v2/internal/db/quest_rewards.go:260-271", "v2/internal/db/quest_vendor_actions.go:77", "v2/internal/bap/quest_conditions.go:83-103", "v2/internal/bap/quest_inventory.go:104-129"]),
        ("ProgressRequests", "nonvisual", [],
         "Event-ID to serialized-request retry journal copied before quest deletion. Retired-step retries compare exact request equality; keys are event identities, not a new progress enum or native map. Preserve idempotency policy without duplicate rendering trials.",
         ["v2/internal/db/quest_rewards.go:203,423-442", "v2/internal/db/quest_progress.go:174-186"]),
        ("CurrencyCosts", "supporting-container", [],
         "Typed post-consumption currency-cost journal. Actual currency subtraction and material-stack retirement happen before the receipt is created; production native builders do not consume the receipt's Hash/Quantity elements. Keep authoritative QuestRewardItem.Costs and persisted currency/stack effects separate.",
         ["v2/internal/db/quest_rewards.go:186-201,208,301-370", "v2/internal/db/quest_purchases.go:149-158"]),
        ("SubclassXP", "supporting-container", xp,
         "Typed post-award receipt attached by the authorized mission-completion path after awardEquippedSubclassXPTx updates item_talent_state. Projection reads that persisted TalentState.XP, not this pointer. Retain the contextual500XP policy, three-counter mirroring and actual native XP effects as separate obligations.",
         ["v2/internal/db/mission_quests.go:219-229", "v2/internal/db/subclass_xp.go:24-91"]),
    ]
    entries.extend((name, "nonvisual", [],
                    "Typed currency-cost receipt element copied only after consumeQuestCostTx applies the authoritative cost. No production reader uses this receipt member to debit balances or publish native state; actual QuestRewardItem cost identity/quantity and balance/stack consumers remain open.",
                    ["v2/internal/db/quest_rewards.go:186-201,301-370", "v2/internal/db/quest_purchases.go:149-158"])
                   for name in ("Hash", "Quantity"))
    reviewed_files = ["v2/internal/db/quest_rewards.go", "v2/internal/db/quest_progress.go",
                      "v2/internal/db/quest_native_values.go", "v2/internal/db/quest_vendor_actions.go",
                      "v2/internal/db/quest_facts.go", "v2/internal/db/mission_quests.go",
                      "v2/internal/db/strike_quest_credit.go", "v2/internal/db/runtime_keys.go",
                      "v2/internal/db/subclass_xp.go", "v2/internal/db/quest_purchases.go",
                      "v2/internal/bap/quest_inventory.go", "v2/internal/bap/quest_conditions.go"]
    frozen = {row["path"]: row["sha256"] for row in json.loads((inventory / "go-file-coverage.json").read_text())}
    hashes = {file: hashlib.sha256(Path(file).read_bytes()).hexdigest() for file in reviewed_files}
    assert all(frozen[file] == digest for file, digest in hashes.items()), "reviewed source differs from frozen census"
    destination = inventory / "case-definition-gaps/infrastructure-proposed-links.jsonl"
    existing = [json.loads(line) for line in destination.read_text().splitlines()]
    previous_by_id = {row["source_id"]: row for row in existing}
    rows = []
    for index, (name, classification, links, reason, evidence) in enumerate(entries):
        owner = "QuestRewardClaim" if index < 18 else "QuestCurrencyCost"
        symbol = source[("v2/internal/db/quest_rewards.go", owner, name)]
        proposal = {
            "proposal_id": "infra-equipment-source-" + symbol["id"].removeprefix("sym_"),
            "source_id": symbol["id"], "location": symbol["location"], "symbol": owner + "." + name,
            "proposed_classification": classification, "proposal_kind": "reader-qualified-quest-receipt-association",
            "semantic_case_ids": sorted(set(links)), "reason": reason,
            "source_evidence": common + evidence, "source_sha256": hashes,
            "review_status": "pending-root-or-owner-acceptance", "evidence_kind": "source-review-only",
            "dynamic_status": None, "limits": ["No native visual promotion.", "Receipt forwarding, policy eligibility, durable commit and native delivery remain separate claims."],
            "batch": 10,
        }
        if symbol["id"] in previous_by_id:
            # Accepted associations can add further cases to the live index.
            # Keep the original proposed case list as historical provenance.
            previous = previous_by_id[symbol["id"]]
            stable = ["source_id", "location", "symbol", "reason", "proposed_classification",
                      "source_sha256", "source_evidence"]
            assert all(previous[key] == proposal[key] for key in stable), "refuse to rewrite an earlier proposal"
        else:
            rows.append(proposal)
    with destination.open("a") as stream:
        for row in rows:
            stream.write(json.dumps(row, separators=(",", ":")) + "\n")
    accepted = {row.get("proposal_id", row.get("source_proposal_id")) for row in map(json.loads, (inventory / "root-scope-adjudications.jsonl").read_text().splitlines()) if row.get("reviewer") == "root"}
    all_rows = existing + rows
    batch_rows = [row for row in all_rows if row.get("batch") == 10]
    summary = {"generated_utc": datetime.datetime.now(datetime.timezone.utc).isoformat(),
               "proposed_source_ids": len(all_rows),
               "accepted_source_ids": sum(row["proposal_id"] in accepted for row in all_rows),
               "pending_source_ids": sum(row["proposal_id"] not in accepted for row in all_rows),
               "latest_batch": 10, "latest_batch_source_ids": len(batch_rows),
               "line_start": len(all_rows) - len(batch_rows) + 1, "line_end": len(all_rows),
               "latest_batch_classifications": dict(collections.Counter(row["proposed_classification"] for row in batch_rows)),
               "scope": "Actual receipt readers distinguish retry journals, native repair selectors, ownership/retirement identities, prior reward prerequisites and committed reward children."}
    (destination.parent / "infrastructure-proposed-links-summary.json").write_text(json.dumps(summary, indent=2) + "\n")
    print(json.dumps(summary))


if __name__ == "__main__":
    main()
