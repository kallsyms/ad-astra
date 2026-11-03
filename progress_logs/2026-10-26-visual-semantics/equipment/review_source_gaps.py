#!/usr/bin/env python3
"""Record explicit source contracts without manufacturing new native passes."""

import collections
import hashlib
import json
from pathlib import Path


ROOT = Path(__file__).resolve().parents[3]
DIRECTORY = Path(__file__).resolve().parent
GAPS = DIRECTORY.parent / "inventory/case-definition-gaps/equipment.json"
CONTRACTS = {}


def group(file, scope, classification, consumer, meanings, children=(), limits=""):
    CONTRACTS[("v2/internal/" + file, scope)] = {
        "classification": classification,
        "producer_consumer": consumer,
        "meanings": meanings,
        "typed_children": list(children),
        "limits": limits,
    }


def main():
    group("db/activity_awards.go", "ActivityAward", "server-policy",
          "applyActivityAwardAttempt validates the owned instance, stores an immutable receipt, and calls checkpoint/history, grant, wallet and delivery helpers.", {
              "CompleteGuardianIntro": "Trusted intro-completion decision; only owned guardian-intro mission-complete may clear history 673/guardian_intro and mark first_run_cinematics_played. It is not a native one-bit render flag.",
              "ActivityHash": "Optional unsigned public activity identity. Nonzero values are compared when both award and admitted instance supply one; mission completion prefers the original instance hash for policy selection.",
              "CompletedHistory": "List of native character-history source-slot indices to mark complete through completeNativeHistoryTx, distinct from global schedule status.",
              "DeferItemsUntilReturn": "Stages item grants in pending inventory and activity_pending_rewards until normal delivery; it does not alter item quantity semantics.",
              "EquipEmptyBucketsOnDelivery": "During pending delivery, equip the granted item only if its bucket has no current equipment reference.",
              "CompletedAtUnixMilli": "Positive UTC Unix milliseconds for weekly/checkpoint period decisions; not a client display timer.",
              "QueueStacksOnOverflow": "Permit inventory-capacity failure to retain the original stack award for later delivery via a savepoint; other errors still reject.",
              "Glimmer": "Nonnegative additive account Glimmer award, bounded by the local 25000 cap and recorded through the shared wallet.",
          }, ("GrantItemInput", "StackAward", "investment.StoredCharacterHistory", "account_currencies.value"),
          "Existing native item/count/wallet/history witnesses apply only to their exact leaf consumers. This source review does not prove every award, earning, queue, cap or intro-completion branch.")
    group("db/activity_awards.go", "DiscoveryAward", "server-policy",
          "applyActivityAwardAttempt reads StoredCharacterHistory, counts completed Group members, chooses Rewards[completed], and appends Slot to CompletedHistory.", {
              "Slot": "The particular native character-history source-slot index for this discovery; it must occur once in Group.",
              "Group": "Distinct valid native history indices whose completed count selects the reward-sequence position.",
              "Rewards": "Per-position StackAward sequences; the outer length must equal Group length. This is authored reward policy, not a new native reward widget.",
          }, ("StackAward", "ActivityAward.CompletedHistory"))
    group("db/activity_awards.go", "*Store.applyActivityAwardAttempt", "server-policy",
          "The Glimmer branch of applyActivityAwardAttempt validates the additive amount and caps the shared account balance.", {
              "glimmerHash": "Public Glimmer currency identity 3159615086; same installed shared balance route as the accepted Glimmer case.",
              "glimmerCap": "Local preservation cap25000 used for award validation and saturated addition; no native cap scalar is serialized.",
          }, ("account_currencies.public_hash", "account_currencies.value"))
    group("db/account_weekly_awards.go", "AccountWeeklyAward", "server-policy",
          "claimAccountWeeklyAwardsTx uses DestinyWeeklyReset, account_weekly_award_counts and grantCappedAccountCurrencyTx.", {
              "PolicySlot": "Versioned account-scoped allowance identity, not a native progression/table slot.",
              "Limit": "Positive maximum claims per account/reset period; SQL increments only below this limit.",
              "Currency": "Unsigned public item hash of a validated Currency definition, selecting the account wallet row.",
              "Quantity": "Positive proposed amount per eligible claim; the credited amount can be reduced by Cap.",
              "Cap": "Positive absolute balance cap used to compute min(Quantity,max(0,Cap-before)).",
          }, ("identity.Currency.Hash", "identity.Currency.Value"), "No independent weekly-limit/cap/transaction matrix or earned claim is certified.")
    group("db/weekly_awards.go", "WeeklyAward", "server-policy",
          "claimWeeklyAwardsTx gates one character/policy-slot/reset-period SQL claim, then appends typed stacks/progressions to ActivityAward.", {
              "PolicySlot": "Versioned character-scoped weekly allowance identity; distinct from account-wide claim counters.",
              "Stacks": "Typed StackAward payload appended only when this period's claim is newly accepted.",
              "Progressions": "Typed progression slot/amount payload appended only for a newly accepted claim.",
          }, ("StackAward", "ActivityProgressionAward"))
    group("investment/heroic_strike_rewards.go", "<package constants>", "server-policy",
          "db.addHeroicStrikeCompletionAwards selects these policy identities/amounts after an exact installed Heroic activity completion.", {
              "HeroicStrikeMarksSlot": "Account allowance key ttk-heroic/marks/v1; a policy version string, not a native table index.",
              "HeroicStrikeEngramSlot": "Character weekly allowance key ttk-heroic/engram/v1.",
              "HeroicStrikeMarks": "Authored 10 Legendary Marks per eligible account claim; delivered through the ordinary currency amount field.",
              "HeroicStrikeMarksLimit": "Authored maximum 3 account claims per weekly period.",
              "HeroicStrikeEngramHash": "Public item hash 197430987 selecting an owned primary engram. Its specific choice is documented preservation policy, not recovered retail RNG.",
          }, ("AccountWeeklyAward", "WeeklyAward", "StackAward"))
    group("investment/nightfall_strike_rewards.go", "<package constants>", "server-policy",
          "db.addNightfallStrikeCompletionAwards supplies a typed WeeklyAward/ActivityProgressionAward for exact Nightfall activities.", {
              "NightfallVanguardReputationSlot": "Character weekly allowance key ttk-nightfall/vanguard-reputation/v1.",
              "NightfallVanguardReputationAmount": "Signed int32 positive 500 progression units for the selected Vanguard reputation progression; no new reputation wire member.",
          }, ("WeeklyAward", "ActivityProgressionAward"))
    group("db/quest_rewards.go", "<package constants>", "server-policy",
          "claimQuestStepTx and grantCappedAccountCurrencyTx select the wallet identity and saturated reward ceiling.", {
              "legendaryMarksHash": "Exact alias of investment.LegendaryMarksHash, selecting the shared Legendary Marks wallet row.",
              "legendaryMarksCap": "Exact alias of investment.LegendaryMarksCap 200, used as an absolute wallet ceiling.",
              "questGlimmerHash": "Public Glimmer identity 3159615086, distinct from the balance quantity.",
              "questGlimmerCap": "Authored Glimmer ceiling 25000; no standalone native field is emitted.",
          }, ("identity.Currency.Hash", "identity.Currency.Value"))
    group("investment/account_currencies.go", "<package constants>", "server-policy",
          "Heroic and quest reward code uses these shared wallet identity/cap constants.", {
              "LegendaryMarksHash": "Public Legendary Marks item hash2534352370; installed balance/type association is separately native-observed.",
              "LegendaryMarksCap": "Account balance policy ceiling 200, distinct from any per-claim amount.",
          }, ("identity.Currency.Hash", "identity.Currency.Value"))
    group("db/activity_checkpoints.go", "<package constants>", "server-policy-enum",
          "applyCheckpointMutationTx switches on these exact strings; saved policy flags later feed projectActivityCheckpoints and Director history.", {
              "CheckpointAdmit": "admit: validates a fresh launch epoch and optionally an already earned ordinal, then assigns that instance as checkpoint writer.",
              "CheckpointAdvance": "advance: requires nonnegative ordinal and the current saved instance, then keeps max(saved,requested).",
              "CheckpointComplete": "complete: requires the current saved instance, clears ordinal to -1 and closes the instance epoch.",
          }, ("CheckpointMutation", "ActivityCheckpointPolicy"),
          "These are server decision enums, not native operation bytes. Environment descriptor/checkpoint witnesses do not prove all admission, ordering, completion or weekly branches.")
    group("db/activity_checkpoints.go", "CheckpointMutation", "server-policy",
          "applyCheckpointMutationTx validates the operation/ordinal and checkpointHistoryJSON writes the corresponding native/legacy character-history flags.", {
              "Operation": "One of admit/advance/complete server-policy decisions, with distinct SQL epoch rules.",
              "Ordinal": "Signed checkpoint position in the selected policy; -1 means no saved checkpoint, valid nonnegative values index HistorySlots.",
          }, ("environment::ENV.FIELD.ActivityDescriptor.CheckpointOrdinal",), "Director ordinal source association is distinct from proof of the saved checkpoint policy.")
    group("db/activity_checkpoints.go", "activityCheckpoint", "nonvisual-row",
          "readActivityCheckpoint scans the durable row; checkpointPeriod and applyCheckpointMutationTx compare these values before projection.", {
              "Period": "Unix seconds of the Tuesday09:00 UTC weekly reset, or0 for nonweekly policy; a persisted period identity, not remaining time.",
              "Ordinal": "Saved signed policy index, initialized to -1 when no row exists; copied into history only for the current policy period.",
          }, ("CheckpointMutation.Ordinal",))
    group("investment/activity_checkpoints.go", "ActivityCheckpointPolicy", "server-policy",
          "CheckpointPolicy selects an activity-specific ordered source-slot list. checkpointHistoryJSON/projectActivityCheckpoints encode exactly one selected flag or clear all.", {
              "Activity": "Server activity name selecting a distinct Normal/Hard saved checkpoint namespace.",
              "HistorySlots": "Ordered native character-history source slots; the ordinal addresses this list rather than a scene index or spawn coordinate.",
              "Weekly": "Choose weekly reset period identity/expiry rather than period 0; it does not serialize a native Boolean.",
          }, ("environment::ENV.FIELD.ActivityDescriptor.CheckpointOrdinal", "investment.StoredCharacterHistory"), "No universal saved-checkpoint or weekly-policy dynamic acceptance.")
    group("bap/quest_update.go", "QuestKindDefinition", "diagnostic-catalog",
          "KnownQuestKindByRawKind/PublicHash/Name and KnownQuestKinds are read by debugapi legacy inspection/request resolution. Current native quest inventory uses stored item/objective definitions separately.", {
              "RawBAPKind": "Legacy diagnostic lookup's unsigned16 installed item kind.",
              "PublicHash": "Legacy diagnostic lookup's unsigned32 public quest-step item hash.",
              "Name": "Diagnostic lookup/search label normalized for debug requests; it is not sent as native quest text.",
              "TailSelector": "Retained legacy unsigned16 tail selector metadata; do not confuse it with current RuntimeItemState.ObjectiveSelectors without its own writer.",
              "SelectedSlot": "Legacy suggested selected-reference address used by diagnostic construction, not a distinct visible order scalar.",
          }, (), "No current native producer proven for this diagnostic metadata; API/legacy construction is not promoted from the ordinary native item cases.")
    group("bap/quest_progression.go", "<package constants>", "unused-label",
          "Production Go references are the declarations only; BuildQuestProgressionResources projects persisted current state without interpreting these labels.", {
              "QuestProgressionInitial975BTo98B4": "Unused legacy label initial_975b_to_98b4; no active native transition is selected by this constant.",
              "QuestProgressionZavalaRestoration": "Unused legacy label zavala_restoration; no active native transition is selected by this constant.",
          })
    group("investment/quest_progression_policy.go", "<package constants>", "server-policy-enum",
          "QuestStepTransitionByKind derives trigger from VendorTurnIn; db quest transition/vendor/acquisition helpers switch on the explicit strings.", {
              "QuestTransitionAutomatic": "automatic: completion/reconciliation may advance the source-qualified owned quest without an explicit vendor tuple.",
              "QuestTransitionVendor": "vendor: advancement requires the exact installed vendor/event/action/sale binding and eligibility.",
              "QuestReacquireNever": "never: a prior acquisition receipt rejects reacquisition, even after the active item is absent.",
              "QuestReacquireAbandoned": "abandoned: requires native request identity, no active/completed parent, and a separate prior initial acquisition under a different policy ID.",
          }, ("QuestStepTransition", "QuestAcquisitionPolicy"), "No native wire enum exists for these strings. No per-quest transaction/reacquisition/precedence matrix is claimed or added as a new live gate.")
    group("investment/strike_quest_policy.go", "StrikeQuestCredit", "server-policy",
          "StrikeQuestCreditByName returns a finite source-qualified binding; AllowsActivity requires exact activity string plus membership in ActivityHashes before applying objective credit.", {
              "Activity": "Required server activity kind for a supported authored quest event.",
              "ActivityHashes": "Allowed public activity hashes; same mission script/name alone does not qualify another variant.",
              "RawKind": "Installed uint16 active quest item kind receiving credit.",
              "Objectives": "Public objective hashes to update through ordinary QuestObjectiveChange, not native selector values.",
              "RequiresCompletion": "Require the trusted completed-activity path rather than an intermediate authenticated event for this binding.",
          }, ("QuestObjectiveChange", "QuestDefinition"))
    group("investment/mission_quest_policy.go", "MissionQuestObjective", "supporting-container",
          "SupportedMissionQuestObjective copies MissionRewardPolicy.QuestObjective; applyMissionQuestProgressAttempt resolves the exact item/objective catalog before mutation.", {
              "RawKind": "The supported active quest step's installed uint16 item kind.",
              "ObjectiveHash": "Public uint32 objective identity, resolved to the ordered native objective counter by QuestDefinition.",
          }, ("QuestDefinition", "QuestObjective.Hash"))
    group("investment/quest_chains.go", "questChainEntry", "supporting-container",
          "questChainsByKind merges story/reward/progression catalogs with duplicate checks; QuestChainStepByKind returns Step and Parent.", {
              "Step": "Typed QuestChainStep retained for this installed raw kind.",
              "Parent": "Public uint32 parent quest hash, checked for chain consistency.",
              "Story": "Optional typed StoryQuestStep provenance for entries originating in the story catalog.",
          }, ("QuestChainStep", "StoryQuestStep"))
    for scope in ("rewardPolicies.func@59", "rewardPolicies.func@59.c"):
        group("investment/reward_policies.go", scope, "supporting-container",
              "The anonymous catalog return/local value is JSON-unmarshaled, validated and queried by MissionRewardByActivity/QuestRewardByKind/QuestChainStepByKind.", {
                  "Activities": "Typed MissionRewardPolicy collection; wrapper introduces no extra native activity field.",
                  "Steps": "Typed QuestRewardPolicy collection; exact child values retain their independent policy/delivery limits.",
                  "Chains": "Typed QuestChain collection for successor/parent resolution.",
              }, ("MissionRewardPolicy", "QuestRewardPolicy", "QuestChain"))
    group("db/quest_transitions.go", "questCharacter", "nonvisual-row",
          "questCharacterTx scans locked character columns and checks account ownership; questEligibilityTx reads this transaction-local snapshot.", {
              "Class": "Saved playable class string used by eligibility, not a new native class code.",
              "Level": "Saved character integer level used by minimum-level predicates.",
              "ProgressionJSON": "Exact saved progression/history JSON used by eligibility readers; it is not itself serialized as a native JSON object.",
          }, ("db.Character.Class", "db.Character.Level", "db.Character.ProgressionJSON"))
    group("db/quest_vendor_actions.go", "*Store.applyQuestVendorActionAttempt.candidate", "supporting-container",
          "MatchingQuestVendorBinding and eligibility select one supported transition/acquisition candidate before an immutable decision.", {
              "transition": "Optional pointer to the matching typed QuestStepTransition.",
              "acquisition": "Optional pointer to the matching typed QuestAcquisitionPolicy.",
              "binding": "Exact typed QuestVendorBinding whose native tuple matched the request.",
          }, ("QuestStepTransition", "QuestAcquisitionPolicy", "QuestVendorBinding"))
    group("db/quest_eligibility.go", "questPredicate", "nonvisual-algorithm",
          "questEligibilityTx combines known/matches through AllOf/AnyOf/Not; unknown inputs do not become authority after negation.", {
              "known": "Whether the prerequisite has an authoritative baseline; false preserves uncertainty.",
              "matches": "Whether an authoritative prerequisite matches; a known false sibling can reject independently of unknown siblings.",
          }, (), "Internal predicate evaluation, not a visible eligibility bit or new client wire field.")
    for file, scope in (("db/quest_eligibility.go", "questCompletedTx.history"), ("db/mission_quests.go", "*Store.applyMissionQuestProgressAttempt.history"), ("db/quest_rewards.go", "claimQuestStepTx.history")):
        group(file, scope, "nonvisual-row", "The imported_quest_history source_json is decoded to guard completion/reward replay for the exact parent.",
              {"Completed": "Imported public completion Boolean; distinct from native two-bit character history and from newly earned completion."}, ("imported_quest_history.source_json",))
    group("db/quest_parent_conflicts.go", "QuestParentConflict", "diagnostic-output",
          "questParentConflicts groups active kinds by public parent; ListQuestParentConflicts is diagnostic-only and never selects/retire a winner.", {
              "ParentHash": "Unsigned public parent quest identity with more than one active owned step.",
              "Items": "Typed conflict-item identities retained for explicit migration diagnostics.",
          }, ("QuestParentConflictItem",))
    group("db/quest_parent_conflicts.go", "QuestParentConflictItem", "diagnostic-output",
          "questParentConflicts copies each conflicting questActiveItem identity into diagnostic output.", {
              "RuntimeKey": "Exact existing item's runtime-key hex string.",
              "RawKind": "Exact existing installed uint16 item kind; no new kind is allocated.",
          }, ("db.Item.RuntimeKeyHex", "db.Item.RawBAPKind"))
    group("db/quest_parent_conflicts.go", "questParentConflictError", "nonvisual-error",
          "requireUnambiguousQuestParentTx returns this error; Error formats only its diagnostic message.",
          {"parent": "Public parent quest hash included in an explicit-migration-required error."})
    group("db/quest_progress.go", "*QuestObjectiveChange.UnmarshalJSON.input", "supporting-codec",
          "Strict JSON decode rejects unknown/missing fields and copies explicit pointers into the typed QuestObjectiveChange.", {
              "Hash": "Required presence-aware uint32 pointer for the public objective hash; zero/missing are not silently interchangeable.",
              "Value": "Required presence-aware signed int32 pointer for the objective value, including explicit zero.",
          }, ("QuestObjectiveChange.Hash", "QuestObjectiveChange.Value"))
    group("db/quest_progress.go", "<package constants>", "nonvisual-sql",
          "scanQuestProgress consumes the selected SQL columns in this exact order.",
          {"questProgressColumns": "SQL column-order text, not gameplay state or native data."})
    group("db/quest_purchases.go", "questPurchaseDecision", "nonvisual-receipt",
          "The purchase helper persists/replays this immutable decision and typed result; it does not publish the decision JSON to the game.", {
              "PolicyID": "Versioned purchase policy identity retained with a committed decision.",
              "CurrencyCosts": "Typed QuestCurrencyCost records for wallet debits; their shared count/hash meanings remain separate from this receipt wrapper.",
          }, ("QuestCurrencyCost",))
    group("db/quest_rewards.go", "consumeQuestCostTx.stack", "nonvisual-row",
          "SQL selects owned matching carried stacks; consumeQuestCostTx spends each bounded count, deleting only a fully consumed key.", {
              "k": "Existing runtime-key hex string scanned from items.runtime_key_hex.",
              "n": "Current integer stack_count scanned from that exact item row, before bounded subtraction.",
          }, ("db.Item.RuntimeKeyHex", "db.Item.StackCount"))
    group("db/stack_awards.go", "grantStacksTx.stack", "nonvisual-row",
          "SQL selects compatible nonpending stacks; grantStacksTx fills each up to the installed MaxStack before allocating new keys.", {
              "key": "Existing runtime-key hex string scanned from items.runtime_key_hex.",
              "count": "Current integer stack_count scanned for bounded merging, not the total proposed award.",
          }, ("db.Item.RuntimeKeyHex", "db.Item.StackCount"))
    group("db/import_talents.go", "importTalents.constraint", "nonvisual-algorithm",
          "importTalents accumulates modular constraints from exported installed step/property pairs and solves the eight output Roll bytes.", {
              "modulus": "Positive PropertyCount or sequential StepCount modulus imposed on a candidate Roll byte.",
              "value": "Required property/step remainder for that modulus; it is not the acquired-node byte.",
          }, ("investment.TalentState.Rolls",), "The accepted native Roll0 sight effect does not prove public import delivery or every modular-solver case.")
    group("db/quest_native_results.go", "NativeActivityResultRequest", "nonvisual-identity",
          "nativeResultInstanceTx binds authenticated account/character participation and exact admitted activity to a retained result producer.", {
              "AccountID": "Authenticated account identity for the result owner/participant.",
              "CharacterID": "Owned character identity, not a character appearance field.",
              "InstanceID": "Persisted admitted game-instance identity for native result provenance and deduplication.",
              "ActivityHash": "Exact public activity hash checked against the admitted snapshot before preparing quest credit.",
          })
    group("db/quest_native_results.go", "preparedNativeQuest", "supporting-container",
          "PrepareNativeActivityResult freezes the original owned quest set without applying credit; committed publication later reuses this exact decision.", {
              "Key": "Original owned quest item's runtime-key hex string.",
              "Definition": "Typed installed QuestDefinition frozen before native whole-write completion.",
              "Objectives": "Typed public objective-hash/target changes prepared for that original quest only.",
          }, ("QuestDefinition", "QuestObjectiveChange"))
    for scope in ("questCombatRequestFromEvent.source", "*Store.ApplyQuestCombatFact.func@239.event"):
        group("db/quest_combat_facts.go", scope, "supporting-codec",
              "The authenticated/persisted combat.report envelope is decoded losslessly; only kill plus exact participant/evidence identities may produce/replay a quest combat decision.", {
                  "ID": "Persisted event_id string used for exact source/deduplication identity.",
                  "Type": "Event type string required to equal combat.report; it is not a combatant type enum.",
                  "Data": "Raw JSON evidence map, preserving uint64 character keys without float64 rounding; typed quest_combat_fact is decoded separately.",
              }, ("QuestCombatEvidence", "QuestCombatFactRequest"))
    group("db/quest_combat_facts.go", "*Store.ApplyQuestCombatFact.func@239.snapshot", "nonvisual-row",
          "Legacy untagged persisted combat events use the original snapshot owner; later guests cannot reinterpret personal credit.",
          {"Owner": "Original account/character owner identity string from persisted game-instance state."})
    group("db/mission_quests.go", "*Store.applyMissionQuestProgressAttempt.instance", "nonvisual-row",
          "ApplyMissionQuestProgress validates a persisted completion award and original instance participant before resolving the quest event binding.", {
              "Owner": "Original account/character owner identity for participation validation.",
              "Activity": "Server activity name selecting SupportedMissionQuestObjective; not a native scene/ordinal.",
          })
    group("db/mission_quests.go", "<package constants>", "nonvisual-receipt",
          "ApplyMissionQuestProgress uses this event label to read/store a once-per-instance/character decision.",
          {"missionQuestEvent": "Receipt identity mission-quest-progress, not an on-screen objective string."})
    group("db/pending_stack_awards.go", "*Store.DeliverPendingStackAwards.identity", "nonvisual-row",
          "DeliverPendingStackAwards scans queue identities and retries the same retained award rather than rolling fresh loot.", {
              "instance": "Persisted activity_pending_stack_awards.instance_id queue key.",
              "event": "Persisted event_id paired with instance/character for the original receipt.",
          })
    group("db/relic_warsats.go", "RelicWarsatCompletionRequest", "server-policy-input",
          "Authenticated patrol event completion validates original game snapshot/participant, event time and prior core ownership before selecting a typed component grant.", {
              "AccountID": "Authenticated account identity of the qualified patrol participant.",
              "CharacterID": "Owned participant character identity.",
              "InstanceID": "Exact owned patrol instance identity, bound to the planet-specific activity.",
              "Planet": "Supported source-world key earth/moon/mars selecting the authored component; not a free-form native destination wire field.",
              "CompletedAtUnixMilli": "Trusted terminal event UTC Unix milliseconds; compared with core creation time so delayed delivery cannot make a later core retroactively eligible.",
          }, ("QuestVendorActionResult", "GrantItemInput"))
    group("db/relic_turn_ins.go", "relicTurnInReceipt", "nonvisual-receipt",
          "relicTurnInReceiptTx reads an immutable quest_fact_receipts decision; relicCoreReadyTx uses its availability clock rather than claiming elapsed session time.", {
              "RawKind": "The uint16 relic definition used to bind this once-only receipt.",
              "Result": "Typed committed QuestVendorActionResult, replayed without repeating the item/history/reputation mutation.",
              "ClaimedAtUnixMilli": "Positive UTC Unix milliseconds of the original accepted turn-in.",
              "AvailableAtUnixMilli": "Optional UTC Unix milliseconds of the next daily reset, for a retained core waiting period.",
          }, ("QuestVendorActionResult",), "Clocks/receipt fields are not a native countdown or independent vendor widget.")
    group("db/relic_activity_rewards.go", "applyRelicActivityRewardTx.literal@79", "nonvisual-algorithm",
          "The temporary pair iterates RequiredFlags and BlockedFlags through the same authoritative native-history reader.", {
              "ids": "Runtime history-definition IDs from the selected policy's required or blocked flag list.",
              "required": "Expected truth for this list: true for RequiredFlags and false for BlockedFlags.",
          }, ("RelicActivityReward",))
    group("db/relic_drops.go", "applyDvalinDropTx.literal@51", "nonvisual-receipt",
          "The Dvalin source decision records the exact granted kind/key in quest_fact_receipts, including an empty decision.", {
              "RawKind": "Chosen uint16 granted relic kind, or0 for no grant.",
              "RuntimeKey": "Allocated existing grant runtime-key hex, omitted for an empty decision.",
          }, ("db.Item.RawBAPKind", "db.Item.RuntimeKeyHex"))
    group("db/relic_drops.go", "<package constants>", "server-policy",
          "applyDvalinDropTx normalizes a native kill source, hashes it and requires uint64(digest[:8]) modulo this denominator to equal0.",
          {"dvalinDropDenominator": "Authored denominator 100, a deterministic one-percent preservation roll; the original retail probability is not recovered."}, (), "No native RNG rate, statistical frequency or per-asset sweep is claimed.")
    group("db/warmind_sparrow.go", "*Store.grantWarmindSparrowAttempt.instance", "nonvisual-row",
          "GrantWarmindSparrow requires the exact persisted Warmind instance and qualified participant before any grant/history receipt.", {
              "Owner": "Original account/character owner identity for participant validation.",
              "Activity": "Required server activity name warmind, not generic mission completion authority.",
          })
    group("investment/warmind_link_policy.go", "<package constants>", "content-identity",
          "GrantWarmindSparrow and WarmindSparrowLinkHistory resolve the active API item and its vehicle discovery binding.",
          {"WarmindSparrowItemHash": "Public item identity 1614459137 for installed Sparrow S-10/raw36297. This content identity is separately associated with the accepted vehicle selection, not proof of its earning policy."}, ("equipment.native.vehicle.equipped_key",))
    group("investment/activity_completion_flags.go", "<package constants>", "content-identity",
          "ImportedActivityAccessFlag recognizes Tower canLead and maps the intro access gate through ActivityCompletionFlag; it does not award retrospective mission rewards.", {
              "ActivityTower": "Unsigned public activity hash 2330516073 selecting Tower access metadata in the compatibility import rule.",
              "ActivityGuardianRises": "Unsigned public activity hash 1856964953 whose completion-flag identity supplies that narrow imported access gate.",
          }, ("ActivityCompletionFlag",), "Content selectors and import compatibility, not proof of native mission earning or all activity flags.")
    group("investment/activity_completion_flags.go", "activityCompletionFlags.func@11.catalog", "supporting-container",
          "The embedded activity_completion_flags.json is unmarshaled and its typed mapping rows are validated against the installed history-definition catalog.",
          {"Mappings": "Collection of explicit activity-public-hash to completion-flag-public-hash rows."}, ("UnlockFlagDefinition",))
    group("investment/activity_completion_flags.go", "activityCompletionFlags.func@11.catalog.Mappings", "source-binding",
          "ActivityCompletionFlag uses the activity hash as lookup key and resolves the selected completion public hash to an exact native history definition.", {
              "ActivityHash": "Unsigned public activity identity used as the lookup key.",
              "CompletionFlagHash": "Unsigned public flag identity resolved by DefinitionByPublicHash; not a source slot or runtime definition ID.",
          }, ("UnlockFlagDefinition",))
    group("investment/bounty_rewards.go", "loadBountyRewardDefinitions.catalog", "supporting-container",
          "loadBountyRewardDefinitions strictly validates schema/typed item rows before building a map keyed by installed raw kind.", {
              "Schema": "Source catalog schema marker 80801908, checked as an identity string rather than emitted as gameplay state.",
              "Bounties": "Typed BountyRewardDeclaration collection, preserving declared zero/unfamiliar rewards as source data.",
          }, ("BountyRewardDeclaration",))
    for scope in ("weaponDismantleCatalog.func@51", "weaponDismantleCatalog.func@51.literal@88"):
        group("investment/item_dismantle.go", scope, "supporting-container",
              "Validated source arrays are indexed by raw kind and retained for WeaponDismantlePolicy; no new native scalar is introduced by this map wrapper.", {
                  "permissions": "Map of exact typed weaponDismantlePermission entries keyed by installed raw kind.",
                  "exoticXP": "Map of typed source-qualified Exotic grid/progression/XP thresholds keyed by installed raw kind.",
              }, ("weaponDismantlePermission", "weaponDismantleExoticXP"), "The accepted uncommon dismantle does not prove Exotic XP thresholds or arbitrary yield policy.")
    group("investment/item_dismantle.go", "weaponDismantleCatalog.func@51.catalog", "supporting-container",
          "JSON unmarshal/validation binds exact installed definitions before populating the permission and Exotic-XP maps.", {
              "Permissions": "Typed weaponDismantlePermission array from the source catalog.",
              "ExoticXP": "Typed weaponDismantleExoticXP array from the source catalog.",
          }, ("weaponDismantlePermission", "weaponDismantleExoticXP"))
    group("investment/collectible_rewards.go", "goldChestRewardCatalog.func@20.catalog", "supporting-container",
          "GoldChestRewards selects one of five ordered steps and playable-class columns from validated embedded preservation policy.",
          {"Worlds": "Map from world key to five steps, each containing three typed CollectibleRewardItem choices by class."}, ("CollectibleRewardItem",), "No chest earning, all-world loot distribution or per-item dynamic promotion.")
    group("investment/quest_objectives.go", "questDefinitions.func@25.catalog", "supporting-container",
          "Embedded quest_objectives.json is unmarshaled and validated for unique kinds and at most eight ordered objectives; QuestByRawKind returns the typed child.",
          {"Quests": "Typed QuestDefinition array; wrapper has no independent native field."}, ("QuestDefinition",))
    group("investment/light.go", "<package constants>", "server-policy",
          "EquippedLight clamps each contributing saved power to0..335 before the weighted mean; ContributesToLight chooses applicable slots.",
          {"MaxLightTakenKing": "Named PS3/Xbox360 Taken King cap 335, used as a server calculation clamp. It is distinct from creation level, tooltip Attack and character level."},
          ("identity.light",), "Source clamp and previously observed 335 display association are not an independent above-cap native contrast.")
    group("investment/talent_upgrades.go", "<package constants>", "nonvisual-sentinel",
          "Talent upgrade policy validation requires the no-required-set marker exactly when RequiredAnyNodes is empty.",
          {"NoRequiredTalentNodeSet": "Unsigned32 empty-set sentinel 0x811c9dc5; not a selected/acquired node value or native ability enum."})
    group("bap/quest_persistence.go", "*Session.pushPersistedQuestProgress.request", "nonvisual-envelope",
          "pushPersistedQuestProgress extracts the target character then pushPersistedQuestMutation checks it against the current main session before publishing saved state.",
          {"CharacterID": "Owned internal character identity selecting an already persisted quest refresh; no new progress is created by this envelope."})
    group("db/quest_acquisition.go", "QuestAcquisitionReceipt", "nonvisual-receipt",
          "acquireQuestTx freezes the acquired chain step/public identity and retains the once-only receipt for later eligibility checks.",
          {"StepHash": "Public hash of the acquired initial QuestChainStep, not a runtime key or native objective selector."}, ("QuestChainStep.PublicHash",))
    group("destinyapi/projection.go", "*Server.inventory.bucket", "external-display",
          "Server.inventory groups stored itemView outputs under public bucketHash in the HTTP JSON response; native BAP inventory has a separate producer.", {
              "Items": "External/API item-view list for this grouped inventory bucket.",
              "Hash": "Unsigned public bucket hash; VaultBucketHash is used for a vault response, with explicit postmaster handling.",
          }, (), "External JSON/display only. Native Vault membership does not certify HTTP delivery or this wrapper.")
    group("debugapi/server.go", "characterUnlockFlagRequest", "diagnostic-input",
          "The diagnostic unlock handler validates optional Value for set versus clear/delete and stores the legacy character-unlock override; it is not a current native producer.",
          {"Value": "Presence-aware optional integer0..7 in the legacy three-bit override domain. Native history uses raw>>1 projection; it is not a native Boolean or global unlock status."},
          (), "Do not promote the whole diagnostic API from the private direct-fixture history contrasts.")
    group("debugapi/server.go", "itemReceivedRequest", "diagnostic-input",
          "The diagnostic item-received adapter copies this integer into db.GrantItemInput.PowerLevel; ordinary typed item publication uses saved talents and projected stats separately.",
          {"PowerLevel": "Diagnostic grant scalar forwarded to the existing mixed-origin DB PowerLevel contract. It is not proven synonymous with native creation level or tooltip Attack."},
          ("db.GrantItemInput.PowerLevel",), "Source-only diagnostic transport association; native base/quality tests do not establish this external route or resolve mixed Power origins.")

    gaps = json.loads(GAPS.read_text())
    prior = {row["source_id"]: row for row in (json.loads(line) for line in
             (DIRECTORY / "source-gap-proposals-20261027.jsonl").read_text().splitlines())}
    rows, new_proposals, used = [], [], set()
    for declaring in gaps["groups"]:
        key = (declaring["file"], declaring["declaring_struct_or_scope"])
        for field in declaring["fields_or_constants"]:
            source_id = field["id"]
            if source_id in prior:
                proposal = prior[source_id]
                row = {"source_id": source_id, "name": field["name"], "location": field["location"],
                       "declared_type": field.get("type"), "value": field.get("value"),
                       "classification": proposal["proposed_classification"], "meaning": proposal["reason"],
                       "source_evidence": proposal["source_evidence"], "typed_children": proposal.get("typed_children", []),
                       "prior_proposal": proposal["proposal_id"], "native_claim_status": "source-association-only"}
            else:
                if key not in CONTRACTS or field["name"] not in CONTRACTS[key]["meanings"]:
                    raise SystemExit(f"unreviewed exact source field: {key} {field['name']}")
                contract = CONTRACTS[key]
                used.add(key)
                row = {"source_id": source_id, "name": field["name"], "location": field["location"],
                       "declared_type": field.get("type"), "value": field.get("value"),
                       "classification": contract["classification"], "meaning": contract["meanings"][field["name"]],
                       "producer_consumer": contract["producer_consumer"], "child_or_consumer_refs": contract["typed_children"],
                       "source_evidence": [field["location"], declaring["file"] + ": " + contract["producer_consumer"]],
                       "limits": contract["limits"], "native_claim_status": "source-review-only-no-new-dynamic-promotion"}
                new_proposals.append(row)
            row["scope"] = declaring["declaring_struct_or_scope"]
            row["storage_wire_boundary"] = "Declared Go storage/type is recorded; policy/receipt/container fields are not additional native scalars. Any native width/scale belongs to the exact typed child and its existing contract."
            row["review_status"] = "pending-root-source-review"
            rows.append(row)
    if len(rows) != 202 or len({row["source_id"] for row in rows}) != 202:
        raise SystemExit("exact202 source IDs required")
    files = sorted({row["location"]["file"] for row in rows})
    manifest = {file: hashlib.sha256((ROOT / file).read_bytes()).hexdigest() for file in files}
    for name, values in (("source-gap-contracts-20261027.jsonl", rows),
                         ("source-gap-proposals-20261027-batch2.jsonl", new_proposals)):
        (DIRECTORY / name).write_text("".join(json.dumps(row, separators=(",", ":")) + "\n" for row in values))
    summary = {"source": str(GAPS.relative_to(ROOT)), "source_ids": len(rows),
               "prior_reviewed_proposals": len(rows) - len(new_proposals), "new_exact_field_contracts": len(new_proposals),
               "groups": len(gaps["groups"]), "current_source_sha256": manifest,
               "classification_counts": dict(collections.Counter(row["classification"] for row in rows)),
               "policy": "Explicit source contracts/classification only. No additional native visual acceptance, blanket typed alias promotion, business-policy matrix or per-asset trial is implied.",
               "remaining_native_consumers": "remaining-native-consumers.json retains actual unresolved named native effects; no new gameplay launch is authorized by this file."}
    (DIRECTORY / "source-gap-contracts-20261027-summary.json").write_text(json.dumps(summary, indent=2) + "\n")
    print(json.dumps({key: value for key, value in summary.items() if key != "current_source_sha256"}, indent=2))


if __name__ == "__main__":
    main()
