#!/usr/bin/env python3
"""Join the pinned AST roster to the equipment lane's semantic contract.

This creates an inventory, never a gameplay pass. Run only against the
coordinator's source snapshot. The supplement deliberately distinguishes a
schema property, a named enum value and a content identity.
"""

import argparse
import collections
import hashlib
import json
import re
from pathlib import Path


ROOT = Path(__file__).resolve().parents[3]
OUT = Path(__file__).resolve().parent

DB_NAMES = {
    "store.go", "api.go", "equip_eligibility.go", "import.go", "import_talents.go",
    "reference_order.go", "stack_awards.go", "subclass_xp.go", "bounties.go",
    "activity_awards.go", "debug_inventory_mutation.go", "relic_talents.go",
    "relic_turn_ins.go", "relic_activity_rewards.go", "item_dismantles.go",
    "vendor_purchases.go", "mission_item.go",
    "import_references.go", "import_progressions.go", "progression_baseline.go",
    "pending_stack_awards.go", "mission_quests.go", "account_weekly_awards.go",
    "weekly_awards.go", "heroic_strike_awards.go", "relic_drops.go",
    "relic_warsats.go", "strike_quest_credit.go", "warmind_sparrow.go",
    "talent_upgrades.go",
}
BAP_NAMES = {
    "equipment_record.go", "equipment_projection.go", "equipment_dyes.go",
    "roster_equipment.go", "stored_inventory.go", "item_state.go",
    "selected_reference.go", "resource_state.go", "stored_metadata.go",
    "inventory_actions.go", "inventory_mutation.go", "api_inventory.go",
    "import_account.go", "talent_upgrade.go", "item_received.go", "generated.go",
    "bounties.go", "vendor_purchase.go", "item_dismantles.go", "mission_rewards.go",
    "demo_inventory_export.go", "character_progressions.go",
}
IDENTITY_OWNERS = {
    "Inventory", "Bucket", "Dye", "Item", "TalentNode", "ItemObjective",
    "Progression", "Currency", "AccountSnapshot",
}
STORE_OWNERS = {
    "ItemDye", "Item", "ItemPlug", "SelectedItemReference", "GrantItemInput",
    "GrantPlugInput", "SelectedItemReferenceInput", "starterLoadoutTemplate",
    "showcaseSeedItem",
}


def in_scope(row):
    file = row["location"]["file"]
    path = Path(file)
    owner = row.get("owner", "").split(".")[0]
    name = row.get("name", "")
    if file.startswith("v2/internal/investment/"):
        return True
    if file.startswith("v2/internal/db/"):
        if path.name == "store.go":
            return owner in STORE_OWNERS or name in STORE_OWNERS
        return path.name in DB_NAMES or path.name.startswith("quest_")
    if file.startswith("v2/internal/bap/"):
        return path.name in BAP_NAMES or path.name.startswith("quest_")
    if file == "internal/bapwire/generated.go":
        return owner in {"EquipItemRequest", "VaultTransferRequest"} or name in {
            "EquipItemRequest", "VaultTransferRequest", "GeneratedTokenEquipItem",
            "GeneratedTokenVaultTransfer",
        }
    if file == "v2/internal/identity/client.go":
        return owner in IDENTITY_OWNERS or name in IDENTITY_OWNERS
    if file == "v2/internal/debugapi/requests.go":
        return owner in {"equipItemRequest", "moveItemRequest", "bountyRemovalRequest"}
    if file == "v2/internal/debugapi/server.go":
        return owner in {"itemReceivedRequest", "characterUnlockFlagRequest", "unlockFlagDefinitionView", "characterUnlockFlagView", "questProgressionRequest", "questDebugRequest", "debugUint16Param", "debugUint32Param", "questDebugDefinition", "questDebugRecord", "preparedQuestDebugMutation"} or name in {"itemReceivedRequest", "characterUnlockFlagRequest", "unlockFlagDefinitionView", "characterUnlockFlagView", "questProgressionRequest", "questDebugRequest", "debugUint16Param", "debugUint32Param", "questDebugDefinition", "questDebugRecord", "preparedQuestDebugMutation"}
    if file.startswith("v2/internal/destinyapi/"):
        return path.name in {"projection.go", "item_state.go", "definitions.go", "server.go"}
    return False


GROUPS = {
    "membership": {
        "claim": "Owned item membership, location, selected slot, stack/order or lock state",
        "producer": ["db.grantItemTx", "db.APIMutate", "db.rebuildCharacterReferencesTx"],
        "consumer": ["bap.storedReferenceEntries", "bap.buildStoredAccountReferences", "bap.CharacterInvestmentState.Marshal", "destinyapi.itemView"],
        "fixture": "Owned character with two same-bucket items, a stackable material, spare bucket capacity and a vault item; retain exact DB snapshot",
        "experiment": "Change only this member through its supported operation; inspect item grid/details, perform the affected native action and reconnect",
        "negative": "Same operation without the changed precondition, foreign/missing identity where relevant, duplicate request, and unchanged sibling item",
        "restore": "Reverse equip/transfer/lock where supported; otherwise restore the disposable baseline and reconnect",
        "visible": "The intended item alone appears, moves, stacks, locks, orders or becomes usable in the qualified screen/action",
    },
    "eligibility": {
        "claim": "Definition or stored prerequisite authorizes equip, transfer, stack or a unique-exotic loadout",
        "producer": ["investment.APIItemDefinition", "db.itemEquipEligibility", "db.exoticEquipEligibility"],
        "consumer": ["db.aPIMutateAttempt", "destinyapi.storedItemView", "bap.handleInventoryAction"],
        "fixture": "Level/class-qualified character, supported ordinary and exotic items, same-bucket control and exact required-level talent baseline",
        "experiment": "Isolate this prerequisite with an ordinary native/API equip or transfer; observe both success and rejection while preserving other eligibility",
        "negative": "Just below required level, wrong playable class, second exotic in the same weapon/armor group, or nontransferable/equipped source as appropriate",
        "restore": "Reequip baseline and restore item/character fixture in a disposable DB",
        "visible": "Client details/action availability and actual resulting equipment agree with persisted eligibility; API-only reason bits require external-display qualification",
    },
    "visual": {
        "claim": "Native equipment model, weapon pattern, art arrangement, dye channel/palette or equipped cosmetic",
        "producer": ["investment.ItemVisualDefinition", "bap.equipmentRecordForItem", "bap.resolvedEquipmentDyes"],
        "consumer": ["bap.equipmentRecord.write", "bap.writeRosterEquipment", "bap.buildGameplayEquipmentBody", "bap.writeEquipmentDyes"],
        "fixture": "Two source-qualified visuals, compatible class, inspectable character preview and in-world view with stable camera/lighting",
        "experiment": "One member/index or one supported cosmetic equip at a time; retain roster, selected-equipment and world-facing resource bodies separately",
        "negative": "Unequipped item, another class arrangement, shader channel absent from defaults or locked dye override as applicable",
        "restore": "Restore original equipped identity/indices/dyes; verify baseline screenshots and resource bodies return",
        "visible": "Expected model/material/action changes in both its qualified preview and gameplay context; no color claim from lighting or a whole unrelated item swap",
    },
    "weapon": {
        "claim": "Raw signed native weapon stat index/value or Attack input; display bars and native gameplay units are distinct",
        "producer": ["investment.BaseWeaponStats", "investment.NativeStat", "tools/generate_gameplay_weapon_stats.py"],
        "consumer": ["bap.projectStoredWorldMetadata world808017fd.3.13/.14/.15"],
        "fixture": "Fixed weapon/talents, exact raw stat vector, controlled firing range/enemy, full and empty magazine witnesses",
        "experiment": "In an isolated diagnostic fixture vary one stat value at fixed index/definition; measure magazine/ammo/reload/firing/aim/hit response appropriate to the hypothesis",
        "negative": "Unchanged vector, absent/-1 index, restored value and an unchanged weapon slot",
        "restore": "Restore exact vector/source fixture and restart/reload if the client caches it",
        "visible": "Repeated bounded firing/reload/aim observations differ only in the proposed effect; unknown units remain unresolved until measured",
    },
    "talent": {
        "claim": "Owned talent grid, acquired native steps, random property rolls, XP or active ability/passive-perk build",
        "producer": ["db.importTalents", "db.UpgradeItemTalent", "investment.InitialTalentState", "investment.ActiveAbilityPatterns", "investment.ActivePassivePerks"],
        "consumer": ["bap.RuntimeItemState.write", "bap.projectStoredWorldMetadata", "destinyapi.storedItemView"],
        "fixture": "Qualified installed grid, owned complete talent state, XP around the exact threshold, enough item ownership and required nodes",
        "experiment": "Use a real node purchase/switch or disclosed single-field fixture change; observe node UI and invoke the resulting ability/perk with bounded controller actions",
        "negative": "XP below threshold, missing required node, wrong grid/item, inactive node, excluded alternative and unchanged ability slot",
        "restore": "Revert node through supported switch where possible, otherwise restore disposable baseline and reconnect",
        "visible": "Correct node/XP/roll display and independently observed ability/perk behavior; acquired, available and selected are separate assertions",
    },
    "quest": {
        "claim": "Owned objective selector/value, progress, tracking, successor or exact scoped native eligibility predicate",
        "producer": ["db.ApplyQuestProgress", "db.ReconcileQuestConditions", "db.ReconcileQuestTransitions", "investment.QuestEligibility"],
        "consumer": ["bap.loadRuntimeItemStates", "bap.BuildQuestInventoryUpdate", "db.questEligibilityTx", "destinyapi.itemView"],
        "fixture": "One unambiguous active quest parent/step with exact objectives, source scopes and trusted complete native-value/history baseline",
        "experiment": "Prepare one predicate/counter boundary, perform the actual qualifying interaction/equip/kill/purchase, and inspect quest details plus native vendor availability",
        "negative": "Below target, wrong selector/scope, absent quest, already claimed step, alternate branch and repeated request",
        "restore": "Use fresh disposable copies for monotonic claims; restore native arrays as a whole and reconnect",
        "visible": "Only the matching objective/step/vendor availability changes; generic mission success does not establish this field",
    },
    "vendor": {
        "claim": "Exact installed vendor/event/action/sale context, eligibility, acquisition, reward choice, cost or once-only receipt",
        "producer": ["investment.QuestVendorBinding", "db.ApplyQuestVendorActionRequest", "db.ApplyQuestVendorPurchase", "db.ClaimQuestReward", "db.PurchaseEngram"],
        "consumer": ["bap.ParseQuestVendorRequest", "bap.ParseVendorPurchaseRequest", "bap.BuildQuestInventoryUpdate"],
        "fixture": "Actual native vendor with owned eligible step/item, exact tuple, priced currency/material stacks and a fresh request/claim context",
        "experiment": "Alter one required member or condition and perform the real native purchase/hand-in/choice; record before/after UI, wire tuple and atomic persisted changes",
        "negative": "Wrong tuple, insufficient cost, incomplete objective, missing required history and duplicate/reconnected claim",
        "restore": "Fresh disposable baseline per one-time claim; reverse only explicitly reversible native actions",
        "visible": "Correct offered/claimed successor/item/currency with exact costs and no repeated reward; receipts alone do not establish appearance",
    },
    "progression": {
        "claim": "Currency balance, item/character XP counter, threshold/rank or declared reward quantity",
        "producer": ["db.grantStacksTx", "db.awardEquippedSubclassXPTx", "db.ClaimQuestReward", "investment.ProgressionDefinition.Rank"],
        "consumer": ["bap.buildStoredAccountReferences", "bap.CharacterInvestmentState.Marshal", "bap.RuntimeItemState.write", "destinyapi.progressionsView"],
        "fixture": "Balances near zero/cap and progression just below a qualified threshold; all prerequisites disclosed",
        "experiment": "Earn/spend one authorized amount through a real redeem/purchase/consume and inspect balance or XP/rank before and after",
        "negative": "Zero/no qualifying source, insufficient balance, cap boundary, wrong progression namespace and repeated receipt",
        "restore": "Fresh baseline per monotonic award; reverse only ordinary reversible transactions",
        "visible": "Correct named currency/XP/rank/quantity in its actual client screen; daily/weekly windows stay unresolved without an independent visible consumer",
    },
    "unresolved_native": {
        "claim": "Native serialized value with no established visual meaning or no variable serving-state producer",
        "producer": ["bap.RuntimeItemState.write", "bap.equipmentRecord.write"],
        "consumer": ["Installed native schema; visual consumer unresolved"],
        "fixture": "Exact known-good item/schema baseline and isolated private diagnostic source, never a production flag",
        "experiment": "One guarded bounded value perturbation at a time, with fixed item identity and complete framing; record all screens/actions examined",
        "negative": "Known baseline and exact restoration, plus unchanged sibling fields",
        "restore": "Discard diagnostic source/DB and prove baseline restoration before another trial",
        "visible": "A qualified effect can establish a hypothesis; no observed effect remains inconclusive with preconditions and inspected contexts recorded",
    },
    "external": {
        "claim": "Public API/provider/website display property; no direct named native producer established",
        "producer": ["destinyapi.itemView", "destinyapi.storedItemView", "identity.Item"],
        "consumer": ["Public API/website/import path; native alias must be established separately"],
        "fixture": "Exact fresh/imported API source plus corresponding owned item and native definition",
        "experiment": "Compare API property and authoritative DB projection; if a native alias exists, use its named controlled experiment",
        "negative": "Fresh item without provider metadata, stale imported metadata and identity conflict",
        "restore": "Restore exact provider source and local fixture",
        "visible": "External display may be checked independently; no native gameplay verification is claimed from API presence or a raw-kind swap",
    },
}

# Precise contracts for the wire and mutable-state spine. Other declarations
# stay source-review pending until an individual contract is added.
CONTRACTS = {}


def describe(owner, group, meanings, wire=None, limits=None):
    for field, meaning in meanings.items():
        CONTRACTS[(owner, field)] = {
            "group": group, "claimed_meaning": meaning,
            "wire": (wire or {}).get(field, "No wire width inferred from Go storage; follow listed serializer"),
            "limits": (limits or {}).get(field, "Current-run visual effect unverified"),
        }


describe("Item", "membership", {
    "Dyes": "Per-instance native dye overrides, resolved between shader/default and locked definition palettes",
    "ID": "Persistence identity used to join talent/visual state; not a native visible label",
    "OwnerAccountID": "Account ownership gate on item reads/mutations and roster filtering",
    "CharacterID": "Owning carried/equipped character; vault ownership has no character",
    "RuntimeKeyHex": "Full64 runtime item resource identity, referenced by membership and equipped tables",
    "PublicHash": "Public/API definition identity; present hash takes priority over raw-kind fallback in API resolution",
    "RawBAPKind": "Compact installed item-definition selector; not a public item hash, Attack or a plug hash",
    "Name": "Stored API/admin label; native item name resolves from installed compact definition",
    "Bucket": "Named inventory bucket and equipped slot eligibility/grouping",
    "Container": "Carried/equipped/vault/postmaster location policy",
    "PowerLevel": "Stored Attack/Defense input and equipped Light contribution; distinct from talent base/quality/required levels",
    "StackCount": "Owned stack quantity, projected through selected/shared reference Meta0",
    "Locked": "Lock bit0 in reference Meta2 and API state; protects supported dismantles",
    "CreatedAt": "Persistence timestamp; no native item-timestamp consumer in the reviewed projection",
    "UpdatedAt": "Persistence timestamp; no native item-timestamp consumer in the reviewed projection",
})
describe("ItemDye", "visual", {
    "Channel": "Native material/dye channel selector, distinct from public channel hash",
    "Color": "Native color-palette selector, distinct from public dye hash",
}, {"Channel": "optional biased signed8; up to6 pairs", "Color": "optional biased signed16; up to6 pairs"})
describe("CharacterDisplay", "visual", {
    "Emblem": "Equipped emblem definition used by character display caches. The stored logical value is the compact item kind XOR 0x8000; world, broad selected and compact display routes remain distinct consumers.",
}, {"Emblem": "Optional signed 16-bit scalar biased by 0x8000. Logical values 826 and 829 encode as compact kinds 33594 and 33597; -1 is a separate sentinel."}, {
    "Emblem": "Native emblem selection establishes a world-display association. It does not independently manipulate this scalar or qualify every broad/compact display route.",
})
describe("ParticipationMember", "visual", {
    "Emblem": "Equipped emblem definition for the member's account in the participation roster, independently published from the character display cache.",
}, {"Emblem": "Optional signed 16-bit scalar biased by 0x8000 in each of 20 native member records."}, {
    "Emblem": "The owned self-member route has a separate native publication witness. Other members, peer admission and independent scalar causality require separate evidence.",
})
describe("RuntimeItemState", "unresolved_native", {
    "Key": "Runtime item identity referenced by inventory and equipment tables",
    "Metadata": "Native metadata u64; no established visible meaning; serving loader initializes zero",
    "MetadataState": "Native two-bit metadata value; serving loader initializes1; enum labels unresolved",
    "RawKind": "Installed compact item-definition selector",
    "Talents": "Materialized native80801846 talent state",
    "MaterialVariant": "Native byte field named MaterialVariant in server; variable serving producer and visual semantics unestablished",
    "ObjectiveSelectors": "Eight signed16 installed objective-definition selectors; absent entries use-1",
    "Objectives": "Eight signed32 values matching the objective selector order",
}, {"Key": "optional u64", "Metadata": "u64 inside present metadata record", "MetadataState": "u2", "RawKind": "optional u16", "MaterialVariant": "optional u8", "ObjectiveSelectors": "fixed8 biased signed16", "Objectives": "fixed8 biased signed32"})
for field, group in {"Key": "membership", "RawKind": "eligibility", "Talents": "talent", "ObjectiveSelectors": "quest", "Objectives": "quest"}.items():
    CONTRACTS[("RuntimeItemState", field)]["group"] = group
describe("TalentState", "talent", {
    "ItemLevel": "Native base/creation-level input; same Khvostov1/2/1 derives displayedAttack5/10/5 at fixed storedPower1. Serving fallback uses PowerLevel until materialized owned talent state replaces it; not a universal Attack/Light value",
    "RequiredLevel": "Required character level for item equip; same Khvostov1/3/1 at characterLevel2 controls red requirement/action availability and actual rejection/success; API equipRequiredLevel is an import/export alias",
    "QualityLevel": "Native quality input; same Khvostov0/5/0 derives displayedAttack5/7/5 at fixed base/required1. Distinct from TierType rarity; global formula remains unresolved",
    "Grid": "Native compact talent-grid index; -1 absent",
    "Progression": "Native compact item progression index; -1 absent",
    "XP": "Three signed item XP counters exported as current/daily/weekly; resets/modifiers remain unqualified",
    "Nodes": "36 unsigned acquired-step bytes;0 inactive, native step+1 acquired; not API flattened stepIndex",
    "Rolls": "Eight unsigned random-property bytes; package variable/limit and modular property selection apply",
    "Abilities": "Five selected ability triples of native node index, step index, ability index; -1 absent",
}, {"ItemLevel": "optional biased signed32", "RequiredLevel": "optional biased signed32", "QualityLevel": "optional biased signed16", "Grid": "optional biased signed16", "Progression": "optional biased signed16", "XP": "3 optional biased signed32", "Nodes": "fixed36 u8", "Rolls": "fixed8 u8", "Abilities": "fixed5x3 biased signed8"})
describe("SelectedReferenceEntry", "membership", {
    "Slot": "Position in fixed320 selected reference table; not serialized inside element",
    "Kind": "Optional u16 compact kind;0x7fff clears empty membership",
    "Key": "Optional full64 runtime identity;zero clears empty membership",
    "Meta": "Three optional signed32 values:0 stack/count,1 reorderable item order,2 flags with locked bit0; other flag meanings unresolved",
}, {"Kind": "optional u16", "Key": "optional u64", "Meta": "3 optional biased signed32"})
describe("SelectedItemReference", "membership", {
    "CharacterID": "Owning character for membership",
    "RuntimeKeyHex": "Full64 runtime identity",
    "RawBAPKind": "Compact installed kind",
    "Slot": "Fixed320 membership position constrained by bucket start/capacity",
    "NextItemOrder": "Independent inventory-wide next-order counter; legacy JSON selected_count; not live item count/capacity",
    "Meta0": "Reference stack/count scalar",
    "ItemOrder": "Reorderable native entry order; legacy JSON meta1; not immutable acquisition timestamp",
    "Meta2": "Reference flags; bit0 lock owned by Locked state, remaining flags preserved",
    "Source": "Import/reconstruction provenance, not native visible value",
    "CreatedAt": "Persistence timestamp, no named native visible consumer",
    "UpdatedAt": "Persistence timestamp, no named native visible consumer",
})
describe("equipmentRecord", "visual", {
    "key": "Runtime identity corresponding to equipped item;zero for some default previews/empty entries",
    "kind": "Compact installed item kind;empty0x7fff",
    "pattern": "Signed native weapon sandbox pattern; -1 absent; separate from item kind/public hash",
    "arrangement": "Signed native gear art arrangement selected for class; -1 absent",
    "dyes": "Resolved default/shader/instance/locked material palettes, not only instance overrides",
}, {"key": "optional u64", "kind": "optional u16", "pattern": "optional biased signed16", "arrangement": "optional biased signed16", "dyes": "optional six(channel signed8,color signed16) pairs"})
describe("APIItemDefinition", "eligibility", {
    "Hash": "Public item hash joined to installed compact kind",
    "Name": "Public manifest display name; native lookup is independent",
    "Icon": "External manifest icon path; no named native gameplay producer",
    "TypeName": "Public manifest type-name string; native lookup is independent",
    "BucketHash": "Public inventory-bucket identity used by ownership/slot/stack policies",
    "ClassType": "Item eligibility Class enum; ClassAny3 permits each playable class",
    "Equippable": "Definition permits an equip request",
    "NonTransferable": "Definition prohibits transfer; historical JSON spelling nonTransferrable retained",
    "MaxStack": "Definition stack-size limit for grants, splitting and salvage qualification",
    "TierType": "Public item rarity tier used by exotic restriction, decrypt/salvage policies and external color display",
    "ItemType": "Definition item category used by armor/weapon/exotic/stat/decrypt policies",
    "ItemSubType": "Public definition metadata; no reviewed mutable native producer",
    "TalentGridHash": "Public talent-grid identity joined to native grid/index",
    "ObjectiveHashes": "Ordered public objective identities; not native selectors or progress values",
    "QuestlineHash": "Public parent quest identity for conflict, successor and eligibility checks",
    "RawKind": "Compact installed runtime definition selector",
    "Visual": "EquippingBlock-derived native model/pattern/palette definition",
})
for field in {"Name", "Icon", "TypeName", "ItemSubType"}:
    CONTRACTS[("APIItemDefinition", field)]["group"] = "external"
describe("ItemVisualDefinition", "visual", {
    "DefaultDyes": "Definition default material palettes applied first",
    "LockedDyes": "Definition palettes applied last, overriding shader/instance channels",
    "CustomDyes": "Shader palettes applied only to channels present on the target definition",
    "WeaponPattern": "Compact native weapon sandbox model/pattern index",
    "ArtArrangement": "Fallback native gear art arrangement",
    "Arrangements": "Class-qualified arrangement alternatives; class0 fallback handled separately",
})
describe("DefinitionDye", "visual", {"ChannelHash": "Public channel hash resolved to signed8 native channel index", "DyeHash": "Public dye hash resolved to signed16 native palette index"})
describe("ItemArtArrangement", "visual", {"ClassHash": "Public class hash selecting a model arrangement;zero fallback", "Index": "Native gear art arrangement index"})
describe("NativeStat", "weapon", {"Index": "Native stat code, distinct from public stat hash and display interpolation", "Value": "Raw signed gameplay input; units/scale depend on native index and talent definition"}, {"Index": "optional biased signed8; -1 empty", "Value": "optional biased signed32;16 pairs per weapon slot"})
describe("InventoryBucketLayout", "membership", {"Hash": "Public bucket identity", "Index": "Installed native bucket index", "Start": "First reference-table slot", "Capacity": "Number of reference slots, not stack maximum", "Shared": "Selects account shared table instead of selected-character table"})
describe("VaultBucket", "membership", {"Hash": "Public vault category identity", "Name": "Internal category name; clients own labels"})
describe("EquipEligibility", "eligibility", {"Reason": "Bitmask of public EquipFailureReason values;zero allowed", "RequiredLevel": "Stored item's required character level", "message": "First server rejection text; not native failure enum label"})
describe("Currency", "progression", {"Hash": "Public currency item hash joined to installed shared singleton bucket", "Value": "Account balance; int64 storage is narrowed to native signed32 reference Meta0"})
describe("CharacterProgression", "progression", {"Values": "Three signed32 accumulation windows, independently retained", "DefinitionIndex": "Signed16 native progression definition index"}, {"Values": "3 optional biased signed32", "DefinitionIndex": "optional biased signed16; outer count7bits"})
describe("ProgressionDefinition", "progression", {"Hash": "Public progression identity, distinct from reward hash", "Slot": "Sparse native/storage slot", "Runtime": "Native compact definition index", "Name": "Catalog display label", "Repeat": "Rank curve repeats final positive threshold", "Steps": "Per-rank cost thresholds; not cumulative totals"})
describe("QuestObjective", "quest", {"Hash": "Public objective identity", "Target": "Positive completion threshold in native objective units", "Selector": "Installed signed16 objective-definition selector"})
describe("QuestDefinition", "quest", {"RawKind": "Compact owned quest-step item kind", "PublicHash": "Public owned quest-step item identity", "Name": "Catalog display label", "Objectives": "Ordered maximum8 objectives matching runtime selector/value vectors"})
describe("QuestNativeValue", "quest", {"RuntimeID": "Native scalar definition identity", "SourceSlot": "Selected character-values array slot;not runtime ID/public hash", "Value": "Exact signed32 scalar predicate/write value", "Comparison": "Exact comparison operation;empty aliases equal"})
describe("QuestNativeFlag", "quest", {"RuntimeID": "Native flag definition identity", "Scope": "Exact character_history/account_history/account_offer source", "SourceSlot": "Slot within the named source scope", "Value": "Exact native two-bit value;not legacy three-bit unlock override"})
describe("TalentStep", "talent", {"InitiallyUnlocked": "Definition-declared automatic zero-XP native step", "Step": "Native step index before acquisition+1 encoding", "Property": "Native randomized property index represented by this flattened API step", "PropertyCount": "Number of possible properties for modular roll selection", "Abilities": "Pairs of active ability slot and ability index", "PassivePerks": "Compact signed16 sandbox-perk indices, not public perk hashes", "AbilityPatterns": "Compact signed8 sandbox ability-pattern indices"})
describe("TalentNode", "talent", {"Hash": "Public talent node identity", "Variable": "Random-property variable slot into eight Rolls;negative means deterministic", "StepCount": "Native sequential/random step count", "Steps": "Flattened native step/property definitions"})
describe("TalentGrid", "talent", {"Hash": "Public grid identity", "Index": "Native compact grid index", "Progression": "Native compact item-XP progression index", "ProgressionHash": "Public item-XP progression identity", "Limits": "Maximum allowed byte value per random-variable slot", "Nodes": "Ordered maximum36 native node definitions"})
describe("TalentNodeUpgradePolicy", "talent", {"GridHash": "Exact installed public grid identity", "NodeIndex": "Native node slot", "NativeStep": "Qualified acquired native step index; current policies only deterministic first step0", "XPIndex": "One of three item XP counters used for availability", "MinimumXP": "Earned item-XP threshold", "RequiredNodes": "All prerequisite native nodes must be acquired", "RequiredNodeSetHash": "Installed prerequisite-set identity;empty FNV means no set", "RequiredAnyNodes": "At least one acquired prerequisite-set member", "DefinitionVersion": "Retained policy revision for receipt identity", "Sources": "Independent package/capture source references"})
describe("RelicTalentNodePolicy", "talent", {"Index": "Native relic node slot", "ExclusiveNodes": "Mutually excluded acquired alternatives", "RequiredNodes": "All nodes required before selection/successor", "HistoryFlags": "Exact character-history definitions enabling repair/selection", "SuccessorKind": "Compact item kind replacing puzzle after earned completion"})
describe("RelicTalentPolicy", "talent", {"RawKind": "Exact owned puzzle item kind", "GridHash": "Exact installed talent grid", "SourceTag": "Installed source row provenance", "SourceSHA256": "Installed source row hash", "Nodes": "All source-qualified node rules"})
describe("QuestEligibility", "quest", {"UnresolvedRuntimeFlags": "Fail-closed unresolved prerequisites;not invented true values", "NotBeforeUnixSeconds": "Earliest real Unix second for scheduled acquisition/transition", "Progressions": "Conjunctive minimum progression ranks", "Talents": "Acquired native step prerequisites", "AvailableTalents": "Earned item-XP availability independent of purchase", "MinLevel": "Minimum character level", "Class": "Playable character-class eligibility predicate", "CompletedSteps": "Previously earned exact step reward claims", "CompletedQuests": "Previously earned quest completion/history", "NativeValues": "Conjunctive exact scoped scalar comparisons", "NativeFlags": "Conjunctive scoped two-bit flag predicates", "History": "Native runtime-history-definition exact value prerequisites", "AllOf": "All nested predicates required", "Not": "Negated nested known predicate", "AnyOf": "At least one matching nested branch"})
describe("QuestHistoryRequirement", "quest", {"RuntimeID": "Native character flag definition,not public hash or source slot", "Value": "Exact requested native history value"})
describe("QuestProgressionRequirement", "quest", {"Hash": "Public progression identity", "MinRank": "Inclusive minimum earned rank"})
describe("QuestTalentRequirement", "quest", {"GridHash": "Exact public talent grid", "NodeIndex": "Native node slot", "MinAcquiredStep": "Inclusive acquired-step byte threshold;1 means first acquired native step"})
describe("QuestTalentAvailabilityRequirement", "quest", {"GridHash": "Exact qualified free-node grid", "NodeIndex": "Native node whose earned-XP availability is checked without buying it"})
describe("QuestVendorBinding", "vendor", {"Eligibility": "Optional extra predicate for this exact native action tuple", "VendorIndex": "Signed native vendor-table index,not public vendor hash", "EventIndex": "Signed native vendor event-array index", "ActionIndex": "Signed native event action-array index", "SaleIndex": "Native sale row; -1 dialog hand-in,not API sales position", "ChoiceHash": "Public choice item identity selected by exact native tuple", "CompletionFlag": "Runtime flag written on qualified hand-in", "PackageTag": "Exact installed native vendor row provenance", "PackageSHA256": "Exact installed vendor row SHA256 provenance"})
describe("QuestObjectiveEventBinding", "quest", {"RawKind": "Exact active quest-step kind", "ObjectiveHash": "Public objective credited by this fact", "EventKind": "Whitelisted factual event type", "Threshold": "Level condition threshold;not arbitrary objective quantity", "ActivityKind": "Required canonical activity kind", "ActivityHash": "Required registered public activity identity", "ItemHash": "Required equipped/delivered public item identity", "PriorStepHash": "Required immutable prior reward source for tutorial equip credit", "VendorIndex": "Required native vendor-visit identity", "SubclassHash": "Required equipped subclass public identity", "VendorBindings": "Exact source-qualified hand-in tuples", "Sources": "Source references"})
describe("QuestStepTransition", "quest", {"RawKind": "Exact current owned step compact kind", "StepHash": "Exact public step identity", "QuestHash": "Parent quest identity", "SuccessorHash": "Next public step identity;zero terminal", "Eligibility": "Additional persisted condition predicates", "Trigger": "Automatic objective completion versus explicit vendor event", "DefinitionVersion": "Immutable policy version retained in state/receipt", "VendorBindings": "Exact authorized native action tuples", "CompletionFlags": "Exact character completion definitions", "NativeValues": "Qualified scoped scalar writes", "NativeFlags": "Qualified scoped flag writes", "Acquisitions": "Named trusted acquisition policies executed with this transition", "Reward": "Optional executable reward/cost policy", "Sources": "Source references"})
describe("QuestAcquisitionPolicy", "quest", {"Basis": "Source/reconstruction policy provenance", "CombatBindings": "Required personal source-qualified victim/activity contexts", "ConditionTriggered": "Acquire from current persisted condition boundary", "ActivityBindings": "Required canonical activity-start contexts", "ID": "Named trusted acquisition policy identity", "QuestHash": "Parent quest identity", "StartKind": "First owned step compact kind", "DefinitionVersion": "Receipt policy revision", "VendorBindings": "Exact native vendor acquisition tuples", "Eligibility": "Current persisted prerequisite predicates", "CompletionFlags": "Completion definitions written atomically", "NativeValues": "Qualified scalar writes", "NativeFlags": "Qualified flag writes", "Reacquire": "Never versus after abandonment;retained reward claims still prevent farming", "Sources": "Source references"})
describe("QuestActivityBinding", "quest", {"Kind": "Canonical admitted activity kind;empty unconstrained only when hash fixed", "ActivityHash": "Registered activity hash;zero unconstrained only when kind fixed"})
describe("QuestCombatBinding", "quest", {"Destination": "Required destination context", "ActivityBindings": "Independent exact admitted activity contexts", "CombatantHashes": "Required source-qualified victim identities"})
describe("QuestRewardItem", "vendor", {"RequiredLevel": "Optional created item's required character level", "QualityLevel": "Optional created native quality-level scalar", "ItemLevel": "Created item's native base/item level", "Hash": "Public granted/cost item identity", "RawKind": "Matching compact installed kind", "Quantity": "Positive exact granted/cost quantity", "Costs": "Nested exact cost descriptors;not automatic quantity inference"})
describe("QuestRewardPolicy", "vendor", {"Basis": "Preservation/source provenance", "SaleItemHash": "Public source sale identity", "SaleRawKind": "Matching compact source sale kind", "VendorBindings": "Installed authorized action tuples", "StepHash": "Exact public step rewarded", "RawKind": "Exact current compact step kind", "QuestHash": "Parent quest identity", "Name": "Policy display label", "VendorTurnIn": "Reward requires native hand-in trigger", "VendorHash": "Public vendor identity;not native vendor index", "Glimmer": "Account Glimmer delta", "Marks": "Account Legendary Marks delta", "Items": "Guaranteed item descriptors", "Choices": "Alternative user-selected reward descriptors", "Sources": "Source references"})
describe("QuestVendorRequest", "vendor", {"Vendor": "Native vendor index", "Event": "Native event index", "Action": "Native action index", "Sale": "Native sale index;-1 for dialog path"}, {"Vendor": "biased signed8", "Event": "biased signed16", "Action": "biased signed16", "Sale": "biased signed32; request token0388"})
describe("VendorPurchaseRequest", "vendor", {"Vendor": "Native vendor index", "Sale": "Native sale index", "HasTimestamp": "Presence of optional client timestamp", "Timestamp": "Client u64 timestamp;not a unique purchase identity"}, {"Vendor": "biased signed8", "Sale": "biased signed16", "HasTimestamp": "presence bit", "Timestamp": "optional u64; request token0385"})
describe("EquipItemRequest", "membership", {"ItemKey": "Exact runtime item to equip", "Tail": "Retained final request byte;no visual semantic assigned"}, {"ItemKey": "u64 big-endian after token0193", "Tail": "u8"})
describe("VaultTransferRequest", "membership", {"Operation": "Exact directional definition action selector", "ItemKey": "Runtime item transfer source", "Tail": "Rawkind u16 +biased signed32 amount+reserved zero byte"}, {"Operation": "u16", "ItemKey": "u64", "Tail": "7bytes after token0195"})
describe("UseRewardPackageRequest", "vendor", {"HasKey": "Presence-tagged runtime key", "RawKind": "Exact definition distinguishes bounty-use from weapon dismantle", "Count": "Requested exact signed stack quantity", "PackageKey": "Exact owned runtime item identity", "Tail": "Retained overlapping raw request bytes;not separate gameplay state"}, {"HasKey": "bit16", "PackageKey": "u64 atbit17", "RawKind": "u16 atbit81", "Count": "biased signed32 atbit97", "Tail": "raw bytes10..end;7zero padding bits required"})
describe("APIMutation", "membership", {"Action": "Whitelisted mutation operation", "CharacterID": "Owned source/destination character context", "ItemKey": "Single source runtime identity", "ItemHash": "Optional public identity consistency guard", "Amount": "Positive transfer split/whole-stack quantity", "ToVault": "Explicit transfer direction;retry never toggles", "State": "Requested lock/tracked boolean", "ItemKeys": "Atomic equip-items set;no duplicate bucket or key"})
describe("QuestProgress", "quest", {"CharacterID": "Owned character", "RuntimeKeyHex": "Exact active quest instance", "Definition": "Persisted exact source objective definition", "Values": "Eight signed32 counters in definition order", "Revision": "Monotonic concurrency revision", "UpdatedAt": "Persistence time", "DefinitionVersion": "Persisted source/policy revision", "ObjectivesComplete": "All declared objective values meet targets;derived,not a completion event"})
describe("QuestProgressMutation", "quest", {"CharacterID": "Owned character", "RuntimeKeyHex": "Exact currently owned quest instance", "EventID": "Retained immutable once-event identity", "Mode": "Set versus increment;unspecified counters preserved", "Objectives": "Exact public objective identities and explicit values", "ExpectedRevision": "Optional optimistic-concurrency guard"})
describe("QuestObjectiveChange", "quest", {"Hash": "Exact public objective identity", "Value": "Explicit signed32 absolute value/increment;zero must be present"})
describe("QuestCurrencyCost", "vendor", {"Hash": "Exact public account currency identity", "Quantity": "Positive exact atomic debit quantity"})
describe("StackAward", "progression", {"ItemHash": "Exact public stackable item identity", "Quantity": "Positive earned quantity;merge before new key allocation", "PowerLevel": "Exact created stack power qualifier;compatible stacks only"})
describe("RewardProgression", "progression", {"EntryCount": "Projection/layout cardinality;not XP amount", "Slot": "Sparse native progression slot", "Values": "Three independent signed32 accumulation windows"})
describe("SubclassXPAward", "talent", {"ItemKey": "Exact equipped owned subclass selected at award time", "Amount": "Positive authorized base XP1:1 preservation delta", "Before": "Three original owned item-XP counters", "After": "Three atomically advanced item-XP counters", "DefinitionVersion": "Named award policy version;modifiers/reset semantics unresolved"})
describe("InventoryMutation", "membership", {"CharacterID": "Owned selected character to publish", "ParentKeyHex": "Optional guard must match owning account parent", "OldRuntimeKeyHex": "Retired runtime item identity;cannot tombstone an item still owned", "RuntimeKeyHex": "New runtime item identity validated in committed character inventory", "RawBAPKind": "Optional consistency guard on new committed item's compact kind", "Sequence": "Resource sequence;zero requests fresh server allocation", "Marker": "Retained unused debug label;not consumed by current publication", "SelectedReferenceMode": "Current owned-state projection only;historical/sparse modes rejected"})
describe("CharacterInvestmentState", "membership", {"Character": "Current owned character identity/cache inputs;identity lane owns visible level/body outputs", "Items": "Complete current owned item instances,not capture replay", "References": "Complete fixed320 membership references", "NextItemOrder": "Inventory-wide next-order header,independent of membership cardinality", "Progressions": "Current native progression values/index records;maximum127", "History": "Complete2048 native two-bit character-history entries", "NativeValues": "Trusted optional complete1024 signed32 character scalar entries", "Appearance": "Optional canonical native appearance;identity lane owns fields", "InitializeParticipation": "Explicit admission-only participant initialization;omitted from ordinary inventory mutations"})
describe("AccountInvestmentState", "membership", {"Key": "Owned account resource key", "CharacterKeys": "Current roster of full64 character keys;wirecount4bits", "CharacterCapacity": "Account roster capacity;storage policy3,wireu32", "SelectedCharacter": "Full64 currently selected character key", "Preferences": "Presence-aware native account settings owned by identity/preferences path", "Items": "Current owned shared/vault instances", "Currencies": "Current account currency balances resolved to shared singleton references", "History": "Complete2560 native two-bit account-history entries", "Offers": "Optional complete256 raw two-bit account-offer entries;alone does not authorize platform entitlements"})
describe("WorldCharacterState", "visual", {"Investment": "Same owned identity/item/progression snapshot used by investment serializer", "Talents": "Owned materialized talent states for equipped build projection"})
describe("ItemTalentState", "talent", {"RuntimeKeyHex": "Exact item identity to which stored native talent state belongs", "State": "Complete materialized80801846 talent state"})
describe("QuestNativeSourceDefinition", "quest", {"RuntimeID": "Native flag/scalar definition identity", "Scope": "Exact source namespace;not inferred from ID magnitude", "SourceSlot": "Array slot within that exact scope", "PublicHash": "Public definition identity joined to native source map"})
describe("QuestStepStage", "quest", {"RawKind": "Exact newly owned quest-step compact kind", "NativeValue": "Installed stage scalar written only with trusted complete baseline"})
describe("QuestChainStep", "quest", {"PublicHash": "Public step identity", "Name": "Catalog display label", "RawKind": "Installed compact step kind", "SuccessorHash": "Exact next public step identity;zero terminal"})
describe("QuestChain", "quest", {"PublicHash": "Public quest parent identity", "Steps": "Ordered source-declared chain of steps"})
describe("QuestPurchaseObjective", "quest", {"RawKind": "Exact owned quest step credited by purchase", "ObjectiveHash": "Exact public objective identity credited"})
describe("QuestVendorPurchasePolicy", "vendor", {"ID": "Named source-qualified purchase policy", "VendorIndex": "Exact native vendor index", "SaleIndex": "Exact native sale row", "DefinitionVersion": "Policy receipt revision", "Eligibility": "Current owned prerequisites", "Item": "Purchased descriptor and costs", "Objectives": "Factual purchase credit for exact active objectives", "Sources": "Source references"})
describe("CryptarchSale", "vendor", {"Vendor": "Exact installed native vendor index", "Sale": "Exact installed sale row", "CostKind": "Owned consumed engram compact kind", "RewardProxyKind": "Installed loot proxy kind;not granted equipment kind"})
describe("QuestVendorActionRequest", "vendor", {"AccountID": "Owned account context", "CharacterID": "Owned selected character", "RequestID": "Native session/context occurrence identity;not client timestamp", "Vendor": "Exact native vendor index", "Event": "Exact event-array index", "Action": "Exact event action-array index", "Sale": "Exact sale row or-1 for dialog"})
describe("TalentNodeUpgradeRequest", "talent", {"AccountID": "Owned account context where DB request has this member", "CharacterID": "Owned selected character where DB request has this member", "RequestID": "Once native request occurrence identity", "ItemKey": "Exact owned item runtime identity", "NodeIndex": "Native node slot;requestsigned8,valid0..35 subject to grid", "SwitchOnly": "Token0322 path;qualified only for supported relic switching"})
describe("ItemDismantleRequest", "vendor", {"AccountID": "Owned account", "CharacterID": "Owned character", "RequestID": "Retained native request identity", "ItemKey": "Exact owned carried unequipped unlocked weapon", "RawKind": "Matching compact weapon definition", "Count": "Exact individual quantity1;not bulk delete"})
describe("WeaponDismantleReward", "vendor", {"Version": "Named preservation-minimum salvage policy", "Glimmer": "Explicit current policy Glimmer amount;unrecovered yields omitted", "Marks": "Explicit current policy Marks amount;unrecovered yields omitted", "Items": "Qualified nonzero salvage material descriptors"})
describe("weaponDismantlePermission", "vendor", {"RawKind": "Exact installed weapon kind with enabled deleting Dismantle action", "Hash": "Matching public item identity"})
describe("weaponDismantleExoticXP", "talent", {"RawKind": "Exact supported exotic weapon kind", "GridHash": "Exact public talent grid", "GridIndex": "Matching compact native grid", "ProgressionIndex": "Matching compact item-XP progression", "MinimumGridRank": "Source-qualified full earned grid rank", "MinimumXP": "Positive earned-XP threshold for two instead of one Exotic Shard"})
describe("RelicTurnInPolicy", "vendor", {"RawKind": "Exact owned relic/core compact kind", "Event": "Native Gunsmith event index", "Sale": "Native Gunsmith sale index", "CompletionFlag": "Exact character-history runtime definition written", "GunsmithReputation": "Qualified public Gunsmith progression delta", "WaitForDailyReset": "Follow-up waits until next09:00UTC D1 reset;not D2 reset"})
describe("ItemReceivedBundleInput", "membership", {"ParentKeyHex": "Diagnostic API event alias of owning account parent guard", "Sequence": "Diagnostic API event alias of resource sequence", "RuntimeKeyHex": "Diagnostic API event alias of committed new item identity", "RawBAPKind": "Diagnostic API event alias of committed item compact-kind guard", "Marker": "Diagnostic API response/event label;current inventory serializer does not use it", "SelectedReferenceMode": "Diagnostic event alias of current-owned-state-only publication gate", "NextItemOrder": "Diagnostic plan/event copy;current publisher reloads persisted independent next-order state", "SelectedReferenceSlot": "Diagnostic plan/event copy;current publisher reloads committed selected references"})
describe("QuestUpdateBundleInput", "quest", {"ParentKeyHex": "Diagnostic API event alias of owning account parent guard", "Sequence": "Diagnostic API event alias of resource sequence", "OldRuntimeKeyHex": "Diagnostic API event alias of retired resource identity", "RuntimeKeyHex": "Diagnostic API event alias of committed new resource identity", "RawBAPKind": "Diagnostic API event alias of new compact-kind guard", "TailSelector": "Retained historical diagnostic event metadata;current serializer reloads definition selectors and override requests reject", "NextItemOrder": "Diagnostic plan/event copy;current publisher reloads committed order header", "SelectedSlot": "Diagnostic plan/event copy;current publisher reloads committed selected references", "SelectedMeta": "Diagnostic plan/event copy;current publisher reloads current persisted reference values", "IncludeSelectedReference": "Retained plan/event flag;current publisher includes authoritative current membership"})
describe("QuestVendorActionResult", "vendor", {"CharacterID": "Owned character whose committed state must be published", "Outcome": "Server decision/result label;not a native enum", "RetiredKeys": "Exact committed deleted item identities for tombstones", "GrantedKeys": "Exact newly committed owned item identities", "Claim": "Compatibility view of exactly one reward receipt", "AcquiredKey": "Exact newly acquired quest instance", "Claims": "All retained completed-step reward receipts", "Acquisitions": "All retained new-quest acquisition receipts", "NativeValuesUpdated": "Qualified trusted character scalar publication required by this committed mutation", "LootUpdated": "Current physical quest-loot state requires its ordinary publication path"})
describe("QuestVendorActionEligibility", "vendor", {"PolicyID": "Named exact acquisition/transition policy", "Kind": "Server operation classification;not item kind", "QuestHash": "Parent public quest identity", "StepHash": "Public step identity", "RawKind": "Compact step kind", "Vendor": "Native vendor index", "Event": "Native event index", "Action": "Native action index", "Sale": "Native sale index", "Eligible": "Exact shared current transaction predicate result", "Reason": "Server eligibility/rejection text;not a native failure enum"})
describe("QuestRewardClaim", "vendor", {"CompletedProgress": "Retained pre-retirement exact completed objective state", "CompletionRequest": "Retained originating native request identity", "CharacterID": "Owned recipient character", "RuntimeKeyHex": "Exact retired/redeemed quest-step identity", "StepHash": "Exact public rewarded step identity", "ChoiceHash": "Exact user-selected reward public identity", "SuccessorKey": "Exact newly created successor-step runtime identity", "GrantedItems": "Exact newly created reward item runtime identities", "RetiredKeys": "Exact retired quest/cost-stack identities", "Marks": "Committed Legendary Marks amount in original decision", "Glimmer": "Committed Glimmer amount in original decision", "ClaimedAt": "Receipt timestamp;not native item acquire-time field", "DefinitionVersion": "Immutable source/policy revision", "Acquisitions": "Atomic successor/additional quest acquisitions", "NativeValuesUpdated": "Qualified scalar publication flag retained across retries", "ProgressRequests": "Retained once-progress request identities", "CurrencyCosts": "Original exact atomic debits", "SubclassXP": "Chosen equipped-subclass XP decision retained for retry"})
describe("QuestAcquisitionReceipt", "quest", {"CharacterID": "Owned character", "PolicyID": "Trusted source acquisition policy identity", "QuestHash": "Parent public quest identity", "RuntimeKeyHex": "Exact acquired quest-step identity", "RawKind": "Exact compact starting step kind", "RequestID": "Native occurrence/deduplication identity", "AcquiredAt": "Persistence timestamp", "DefinitionVersion": "Source/policy revision", "NativeValuesUpdated": "Qualified scalar publication needed on retry"})
describe("QuestVendorPurchaseRequest", "vendor", {"AccountID": "Owned account", "CharacterID": "Owned character", "RequestID": "Native session/context purchase identity", "Vendor": "Exact native vendor index", "Sale": "Exact native sale index", "HasTimestamp": "Presence-tagged client request timestamp retained for original decision", "Timestamp": "Client timestamp;not unique purchase identity"})
describe("BountyClaim", "vendor", {"CharacterID": "Owned recipient character", "RuntimeKeyHex": "Exact retired/redeemed bounty identity", "Slot": "Original selected-reference slot", "NextItemOrder": "Inventory-wide shared order header retained with original receipt", "Definition": "Exact source-supported bounty reward/history declaration", "ClaimedAt": "Receipt persistence timestamp", "QuestChanges": "Atomic factual bounty-claim objective/quest consequences", "SubclassXP": "Original equipped-subclass XP decision retained across retries"})
describe("BountyReward", "progression", {"Hash": "Public reward identity;distinct from mapped progression hash", "Amount": "Positive source-declared reward amount", "ProgressionSlot": "Separately validated sparse native progression target"})
describe("BountyDefinition", "vendor", {"RawKind": "Exact source-supported bounty compact kind", "HistoryIndex": "Separately qualified character claim-history source slot", "Rewards": "All supported mapped reward amounts;unknown mappings reject whole claim"})
describe("PackageReward", "external", {"RawKind": "Compact package reward declaration kind", "Hash": "Public declared reward identity", "Amount": "Raw declared amount;zero unresolved,not implicit quantity one"})
describe("BountyRewardDeclaration", "external", {"RawKind": "Source bounty kind", "PublicHash": "Matching public bounty item identity", "Name": "Source display name", "DefinitionTag": "Exact installed source row", "RowSHA256": "Source row provenance", "Rewards": "Package reward declarations;not standalone grant permission"})


def lookup_contract(row):
    owner = row.get("owner", "")
    # Anonymous wrappers must not inherit a similarly named top-level record.
    exact = CONTRACTS.get((owner, row["name"]))
    file = row["location"]["file"]
    if file == "v2/internal/identity/client.go":
        aliases = {
            "Item": {"Hash": ("eligibility", "Public item definition identity"), "ID": ("membership", "Public decimal runtime item instance identity;converted to full64hex on import"), "Equipped": ("membership", "Imported equipped membership flag"), "Stack": ("membership", "Imported owned stack quantity"), "Locked": ("membership", "Imported explicit lock boolean"), "State": ("external", "Provider item-state flags;Locked andTracked bits are mapped independently"), "Dyes": ("visual", "Public dye hashes resolved to native indices on import"), "Nodes": ("talent", "Provider flattened node selections resolved against complete PS3 grid"), "Objectives": ("quest", "Provider objective progress;not automatic completion event"), "TalentGridHash": ("talent", "Public grid identity;must match installed item"), "Progression": ("talent", "Provider current/daily/weekly item-XP baseline"), "ItemLevel": ("talent", "Imported item base level"), "QualityLevel": ("talent", "Imported quality scalar,not rarity"), "EquipRequiredLevel": ("eligibility", "Imported required character level"), "PrimaryStat": ("external", "Provider item Attack/Defense value wrapper"), "Raw": ("external", "Original provider JSON retained as provenance;mutable local fields overlay it")},
            "TalentNode": {"Hash": ("talent", "Public node identity"), "Step": ("talent", "Flattened public step index;not acquired native byte"), "Activated": ("talent", "Provider acquired/activated state"), "State": ("external", "Provider node-state metadata;not read by importTalents"), "Hidden": ("external", "Provider hidden metadata;not read by importTalents")},
        }
        if owner in aliases and row["name"] in aliases[owner]:
            group, meaning = aliases[owner][row["name"]]
            return {"group": group, "claimed_meaning": meaning, "wire": "Public JSON type;native alias requires explicit import/serializer path", "limits": "Provider presence alone does not establish a native visual effect"}
        if owner == "Item.PrimaryStat" and row["name"] == "Value":
            return {"group": "external", "claimed_meaning": "Provider primary Attack/Defense value imported into stored PowerLevel", "wire": "Public JSON integer ->native stat policy", "limits": "Must distinguish imported primary stat from native TalentState.ItemLevel"}
        if owner in {"Dye", "Inventory", "Bucket", "ItemObjective", "Progression", "AccountSnapshot"}:
            meanings = {
                "Dye": {"ChannelHash": ("visual", "Public channel hash imported to native channel index"), "DyeHash": ("visual", "Public palette/dye hash imported to native color index")},
                "Inventory": {"Buckets": ("membership", "Provider public bucket groups of owned instances"), "Currencies": ("progression", "Provider account currency balances")},
                "Bucket": {"Hash": ("membership", "Public carried/vault bucket identity"), "Items": ("membership", "Complete provider instances in this bucket")},
                "ItemObjective": {"Hash": ("quest", "Public objective identity matched to exact installed selector"), "Progress": ("quest", "Explicit optional signed32 counter baseline;absence not zero"), "Complete": ("external", "Provider complete display flag;actual complete condition derives explicit progress and installed target")},
                "Progression": {"Hash": ("progression", "Public progression identity"), "Current": ("progression", "Signed32 current XP accumulation"), "Daily": ("progression", "Signed32 provider daily accumulation;native reset semantics not established"), "Weekly": ("progression", "Signed32 provider weekly accumulation;native reset semantics not established")},
                "AccountSnapshot": {"Inventory": ("membership", "Explicit exported account/shared inventory"), "Vault": ("membership", "Explicit exported vault bucket instances"), "Raw": ("external", "Retained full provider source JSON"), "Advisors": ("external", "Provider advisor facts;not general native entitlement"), "Triumphs": ("external", "Provider triumph source metadata;no direct equipment gameplay consumer")},
            }
            if row["name"] in meanings[owner]:
                group, meaning = meanings[owner][row["name"]]
                return {"group": group, "claimed_meaning": meaning, "wire": "Public JSON property;native import path establishes its individual conversion", "limits": "Provider metadata alone is not current native proof"}
            return None
    aliases = {"GrantItemInput": "Item", "starterLoadoutTemplate": "Item", "showcaseSeedItem": "Item", "SelectedItemReferenceInput": "SelectedItemReference"}
    if exact is None and owner in aliases:
        exact = CONTRACTS.get((aliases[owner], row["name"]))
    return exact


def family(row):
    file, owner, name = row["location"]["file"], row.get("owner", ""), row["name"]
    if name in {"MembershipXbox", "MembershipPlayStation"}:
        return "external"
    if any(x in owner for x in ("Talent", "talent", "RelicTalent")):
        return "talent"
    if "vendor" in file or any(x in owner for x in ("Vendor", "Cryptarch", "RewardClaim", "Purchase")):
        return "vendor"
    if "quest" in file or "Quest" in owner or "Unlock" in owner:
        return "quest"
    if any(x in file for x in ("progression", "currenc", "bount", "reward", "stack_award", "subclass_xp")):
        return "progression"
    if "visual" in file or "equipment" in file or "Dye" in owner or "customization" in file:
        return "visual"
    if "weapon_stat" in file:
        return "weapon"
    if name in {"ClassTitan", "ClassHunter", "ClassWarlock", "ClassAny"}:
        return "eligibility"
    if file.startswith("v2/internal/destinyapi/") or file.startswith("v2/internal/identity/"):
        return "external"
    return "membership"


def nonvisual_reason(row):
    owner, name = row.get("owner", ""), row["name"]
    if name in {"MembershipXbox", "MembershipPlayStation"}:
        return "External Bungie import/public Destiny API membership domain only (Xbox1/PlayStation2); reviewed consumers are accountservice.fetchSnapshot and destinyapi membership projections/validation. No native BAP consumer or connection to PublicJoinState.Unknown08 is established"
    if row["kind"] in {"type_alias", "type_definition"}:
        return "Type/alias declaration retained for source coverage; its fields and enum values carry separate acceptance entries"
    if "Schema" in name and "CREATE TABLE" in row.get("expression", ""):
        return "SQL persistence schema definition, not a client field"
    if name in {"CreatedAt", "UpdatedAt", "ClaimedAt", "RequestID", "EventID", "Revision", "ExpectedRevision", "Source", "Sources", "Basis", "Note", "Annotation", "Evidence", "DefinitionVersion", "PolicyVersion", "Version", "FormatVersion", "SourceSHA256", "RowSHA256", "PackageSHA256", "SHA256", "PayloadSHA256", "ReferenceSHA256", "KindTableSHA256", "ManifestSHA256", "Warnings"} or name.endswith("SHA256"):
        return "Persistence/provenance/deduplication/version metadata; no direct native visible value. Behavioral receipt invariants are recorded separately"
    if owner.split(".")[0] in {"ItemPlug", "GrantPlugInput"}:
        return "Persisted plug/socket representation is write-only in reviewed serving code; native gameplay builds use TalentState instead"
    ignored_bundle_members = {"ItemReceivedBundleInput": {"Marker", "NextItemOrder", "SelectedReferenceSlot"}, "QuestUpdateBundleInput": {"TailSelector", "NextItemOrder", "SelectedSlot", "SelectedMeta", "IncludeSelectedReference"}}
    if name in ignored_bundle_members.get(owner, set()):
        return "Diagnostic plan/event metadata member is retained by debugapi but ignored by current InventoryMutation deserialization/publication;actual item/reference state is loaded from committed DB"
    if (owner, name) == ("InventoryMutation", "Marker") or name == "ItemReceivedSterling954B":
        return "Historical debug marker/normalizer label;not a current native item identity or visible serving-state producer"
    if name in {"Outcome", "Rejection", "Claim", "Claims", "ProgressRequests", "ClaimedAt", "AcquiredAt", "CompletionRequest"} or name == "Acquisitions" and owner in {"QuestRewardClaim", "QuestVendorActionResult"}:
        return "Server decision/receipt wrapper,identity or timestamp has no independent native visible scalar;its item/currency/progression results retain separate controls"
    if (owner.split(".")[0], name) == ("Item", "Name") and row["location"]["file"].startswith("v2/internal/db/"):
        return "Stored label has no reviewed native item-name producer; native name comes from compact installed definition"
    if owner.split(".")[0] in {"StoryRewardDeclaration", "StoryPackageSource", "StoryQuestStep", "StoryQuestChain", "StoryActivityRewards", "StoryRewardCost", "StoryVendorOffer", "StoryVendorRewardGroup", "DocumentedStoryReward", "StoryRewardCatalog"}:
        return "Retained source/display reward declaration, not executable permission or quantity; actual reward policy fields have separate entries"
    return None


def assess(row):
    result = dict(row)
    if row["kind"] == "type_definition" and row.get("type", "").startswith("struct"):
        result["type"] = "struct (full declaration in authoritative global AST roster)"
    owner = row.get("owner", "")
    contract = lookup_contract(row) if row["kind"] == "struct_field" else None
    group = contract["group"] if contract else family(row)
    exclusion = nonvisual_reason(row)
    source = row["location"]
    result.update({
        "lane": "equipment", "semantic_group": group,
        "assessment_status": "out_of_scope" if exclusion else "unverified",
        "visual_scope": "excluded_nonvisual" if exclusion else "external_display" if group == "external" else "candidate_native_or_indirect",
        "claimed_meaning": contract["claimed_meaning"] if contract else row.get("comment") or "Declaration enumerated; individual source-consumer semantic review pending",
        "source_review": "explicit_contract" if contract else "enumerated_pending_individual_contract",
        "type_value": {"go_type": result.get("type"), "constant_value": row.get("value"), "expression": row.get("expression")},
        "wire_width_scale_units": contract["wire"] if contract else "Unresolved; Go storage is not wire width or gameplay units",
        "producer_consumer_ref": "groups." + group,
        "source_evidence": [f"{source['file']}:{source['line']}"],
        "controlled_experiment": {"manipulated_symbol": row["id"], "group_ref": "groups." + group},
        "required_current_evidence": ["exact source/fixture manifest", "before screenshot", "changed-variable wire or DB evidence", "actual native action and result screenshot", "negative/control screenshot and state", "restoration screenshot and state"],
        "current_run": {"status": "not_started", "evidence": []},
        "limits": [exclusion] if exclusion else [contract["limits"] if contract else "Semantic review and observable hypothesis remain incomplete; do not treat a group assignment as proof"],
    })
    identity_names = {"ClassTitan", "ClassHunter", "ClassWarlock", "RaceHuman", "RaceAwoken", "RaceExo", "GenderMasculine", "GenderFeminine", "HelmetHideInSocial", "HelmetAlwaysOn", "Class", "Race", "Gender", "MaxLightTakenKing"}
    if row["location"]["file"] == "v2/internal/investment/character.go" and row["name"] in identity_names:
        result["ownership"] = {"status": "transferred", "lane": "identity", "reason": "Playable identity/helmet presentation;equipment uses same enum only in item-eligibility contexts"}
    elif row["name"] == "ClassAny":
        result["ownership"] = {"status": "shared", "lane": "equipment", "crosslink": "identity.enum.ClassAny", "reason": "Only item eligibility on each playable class,never a playable Any character"}
    else:
        result["ownership"] = {"status": "accepted", "lane": "equipment"}
    return result


def candidate_routing(candidates, accepted):
    by_id = {row["id"]: row for row in accepted}
    out = []
    for row in candidates:
        if row["id"] in by_id:
            assessed = by_id[row["id"]]
            ownership = assessed["ownership"]
            status = ownership["status"] if ownership["status"] != "accepted" else "nonvisual" if assessed["assessment_status"] == "out_of_scope" else "accepted"
            target = ownership["lane"]
            reason = ownership.get("reason") or (assessed["limits"][0] if status == "nonvisual" else "Individual equipment inventory assessment retained")
        else:
            file, owner = row["location"]["file"], row.get("owner", "")
            if file.startswith("v2/internal/accountservice/"):
                status, target, reason = "nonvisual", "equipment", "Account/OAuth/provider linking/web-service setup has no direct native gameplay field;external source retained in authoritative AST roster"
            elif any(x in file for x in ["appearance", "account_identity"]):
                status, target, reason = "transferred", "identity", "Character/account appearance or identity projection"
            elif file.endswith(("/demo_baseline.go", "/demo_inventory.go", "/starter_bucket_repair.go", "/import_history.go")):
                status, target, reason = "offline", "equipment", "One-time migration/import/seed repair;retained aliases and resulting live state are inventoried separately,not a mutable native producer"
            elif file.endswith("/store.go") and (owner.split(".")[0] in {"Character", "Account", "CreateCharacterInput", "CreatedCharacter"} or row["name"] in {"MaxCharactersPerAccount", "Character", "Account", "CreateCharacterInput", "CreatedCharacter"}):
                status, target, reason = "transferred", "identity", "Character/account identity or roster-creation fields"
            elif any(x in file for x in ["checkpoints", "game_participants", "/game.go"]) or owner.startswith(("ActivitySession", "ActivitySessionInput")) or row["name"] in {"ActivitySession", "ActivitySessionInput"}:
                status, target, reason = "transferred", "root", "Activity/session/checkpoint/participant lifecycle requires its owning lane's source and visual contract"
            elif any(x in file for x in ["/dialect.go", "/migrations.go", "/runtime_keys.go", "/sandbox.go", "account_enum_state"]) or owner.split(".")[0] in {"Store", "DebugEvent", "AccountAccess", "Server"} or row["name"] in {"Store", "DebugEvent", "rowQuery"}:
                status, target, reason = "nonvisual", "equipment", "Persistence/client-service handle,authentication,diagnostic dispatch or allocator plumbing;no direct native visible scalar"
            elif file.endswith("/store.go") and owner.startswith(("*Store.seedDefaultAttempt", "*Store.createCharacterTx")):
                status, target, reason = "offline", "equipment", "Default/starter seed construction aliases;materialized Item/GrantItemInput state and native consumers retained separately"
            else:
                status, target, reason = "unknown", "root", "Candidate retained outside manually expanded equipment scope;explicit routing/consumer review still required"
        out.append({"id": row["id"], "location": row["location"], "owner": row.get("owner"), "name": row["name"], "classification": status, "target_lane": target, "reason": reason})
    return out


def enum_row(dimension, name, value, group, source, claim, native=True):
    identity = f"equipment-enum|{dimension}|{name}|{value}"
    return {"id": "eqenum_" + hashlib.sha256(identity.encode()).hexdigest()[:20], "kind": "enum_value", "dimension": dimension,
            "name": name, "value": value, "lane": "equipment", "semantic_group": group,
            "source_evidence": source, "claimed_meaning": claim,
            "visual_scope": "candidate_native_or_indirect" if native else "external_display",
            "assessment_status": "unverified", "current_run": {"status": "not_started", "evidence": []},
            "controlled_experiment": {"manipulated_value": value, "group_ref": "groups." + group},
            "limits": ["Each value has a separate pending result; catalog membership is not native visual proof"]}


def supplement():
    rows = []
    def add(dimension, pairs, group, source, claim, native=True):
        for name, value in pairs:
            rows.append(enum_row(dimension, name, value, group, source, claim, native))
    add("EquipFailureReason", [("Unequippable", 1), ("UniqueRestricted", 2), ("FailedUnlock", 4), ("FailedLevel", 8), ("NotOnCharacter", 16), ("NotLoaded", 32)], "eligibility", ["v2/internal/db/equip_eligibility.go:16"], "Public API equip failure bit; isolate exact predicate, not arbitrary rejection", False)
    add("InventoryAction", [("DepositWeapon", 0x9a82), ("DepositArmor", 0x9a89), ("WithdrawArmor", 0x9a96), ("WithdrawWeapon", 0x9a98)], "membership", ["v2/internal/bap/inventory_actions.go:18"], "Native action selector chooses directional vault transfer;retry is never a toggle")
    add("APIMutation.Action", [(x, x) for x in ["EquipItem", "EquipItems", "TransferItem", "SetLockState", "SetQuestTrackedState"]], "membership", ["v2/internal/db/api.go:67"], "Supported public operation; must independently observe native push and persisted state")
    add("Container", [(x, x) for x in ["inventory", "backpack", "equipped", "vault", "postmaster", "lost_items"]], "membership", ["v2/internal/db/api.go", "v2/internal/destinyapi/projection.go:145"], "Persisted item location string; inventory/backpack and postmaster/lost_items are aliases only in specified consumers")
    add("ItemLocation", [("Unknown", 0), ("Inventory", 1), ("Vault", 2), ("Vendor", 3), ("Postmaster", 4)], "membership", ["v2/internal/investment/character.go:138"], "Public location enum; Unknown/Vendor have no local itemView producer", False)
    add("ItemState", [("Locked", 1), ("Tracked", 2)], "membership", ["v2/internal/investment/character.go:132"], "Public bitflag; lock also has a native reference flag, tracked native projection is separately unresolved")
    add("TierType", list(zip(["Unknown", "Basic", "Common", "Uncommon", "Rare", "Legendary", "Exotic"], range(7))), "eligibility", ["v2/internal/accountservice/web/inventory-model.mjs:1", "v2/internal/investment/api_items.json"], "Public rarity classification; native appearance derives compact definition, policies use exact tier")
    catalog = json.loads((ROOT / "v2/internal/investment/api_items.json").read_text())["items"]
    for dimension in ["itemType", "itemSubType"]:
        values = sorted({item[dimension] for item in catalog})
        add(dimension, [(f"raw_{x}", x) for x in values], "eligibility", ["v2/internal/investment/api_items.go:23", "v2/internal/investment/api_items.json"], "Observed public catalog enum code; no unsourced name inferred; native/UI preconditions require individual review", dimension == "itemType")
    add("ClassType.itemEligibility", [("Titan", 0), ("Hunter", 1), ("Warlock", 2), ("Any", 3)], "eligibility", ["v2/internal/investment/character.go:7", "v2/internal/db/equip_eligibility.go:79"], "Item eligibility only; Any must equip on each of the three playable classes, never serialize as a playable character")
    source = (ROOT / "v2/internal/investment/api_items.go").read_text()
    block = source.split("var BucketHashes = map[string]uint32{", 1)[1].split("\n}", 1)[0]
    buckets = [(name, int(value)) for name, value in re.findall(r'"([a-z_]+)":\s*(\d+)', block)]
    add("BucketHash", buckets, "membership", ["v2/internal/investment/api_items.go:103"], "Individually named public bucket identity; namespace differs from native layout index and equipped slot")
    add("BucketAlias", [("materials", "material"), ("consumables", "consumable"), ("class_ability", "subclass")], "membership", ["v2/internal/investment/api_items.go:123", "v2/internal/db/api.go:76"], "Legacy bucket spelling resolves only in documented consumer; class_ability is not a second active subclass slot")
    roster = (ROOT / "v2/internal/bap/roster_equipment.go").read_text().split("var rosterEquipmentSlots = map[string]int{", 1)[1].split("\n}", 1)[0]
    slots = [(name, int(value)) for name, value in re.findall(r'"([a-z_]+)":\s*(\d+)', roster)]
    add("EquippedSlot", slots, "visual", ["v2/internal/bap/roster_equipment.go:13"], "Individually named equipped slot shared by key and world-facing model tables;20 total slots,16 named")
    add("VaultBucket", [("weapons", 4046403665), ("armor", 3003523923), ("general", 138197802)], "membership", ["v2/internal/investment/import_buckets.go:42"], "Public vault category, distinct from carried buckets and native reference start")
    stats = json.loads((ROOT / "v2/internal/investment/weapon_stats.json").read_text())["weapons"]
    add("NativeStat.Index", [("Light" if value == 0 else "Attack" if value == 11 else f"raw_{value}", value) for value in sorted({stat["index"] for weapon in stats for stat in weapon["stats"]})], "weapon", ["v2/internal/investment/weapon_stats.go:9", "v2/internal/investment/weapon_stats.json"], "Native gameplay stat code; index0 removed from weapon vectors,11 replaced by stored Attack; other names/scales unestablished")
    add("QuestTransitionTrigger", [("Automatic", "automatic"), ("Vendor", "vendor")], "quest", ["v2/internal/investment/quest_progression_policy.go:14"], "Automatic objective completion and explicit vendor action are separate triggers")
    add("QuestReacquirePolicy", [("Never", "never"), ("Abandoned", "abandoned")], "quest", ["v2/internal/investment/quest_progression_policy.go:103"], "Reacquisition gate after abandonment, still requiring native request identity and once-reward receipts")
    add("QuestNativeFlag.Scope", [(x, x) for x in ["character_history", "account_history", "account_offer"]], "quest", ["v2/internal/investment/quest_progression_policy.go:338"], "Exact source scope; equal slot number in another scope is not equivalent")
    add("QuestNativeValue.Comparison", [(x or "empty_equal_alias", x) for x in ["", "equal", "not-equal", "less", "less-or-equal", "greater", "greater-or-equal"]], "quest", ["v2/internal/investment/quest_progression_policy.go:320"], "Scalar predicate comparison, qualify both sides of its boundary")
    add("QuestObjectiveEventBinding.EventKind", [(x, x) for x in ["character-level", "item-equipped", "bounty-claimed", "vendor-visited", "activity-completed", "patrol-completed"]], "quest", ["v2/internal/investment/quest_objective_events.go:56"], "Factual event kind; display text alone is not event authority")
    add("NativeHistoryValue", [("Unknown" if x == 0 else "False" if x == 1 else "True" if x == 3 else "raw_2", x) for x in range(4)], "quest", ["v2/internal/investment/character_history.go:10", "v2/internal/investment/account_history.go:10", "v2/internal/bap/resource_state.go:117"], "Raw two-bit native history value; selected-character knownFalse1/knownTrue3,uninitialized0;account/offer values retain exact scope")
    add("LegacyUnlockOverride", [("LegacyFalse" if x == 3 else "LegacyTrue" if x == 7 else f"raw_{x}", x) for x in range(8)], "quest", ["v2/internal/investment/character_history.go:18", "v2/internal/investment/unlock_flags.go:122", "notes/investment-policy.md:15"], "Persisted legacy three-bit probe value converts through value>>1 to native history; paired values share projection,not storage")
    add("QuestProgressMutation.Mode", [(x, x) for x in ["set", "increment"]], "quest", ["v2/internal/db/quest_progress.go:43"], "Trusted server/admin objective mutation mode;current state is still published through ordinary native selectors/values")
    add("SelectedReferenceMode", [("empty_current_alias", ""), ("current", "current"), ("owned_current_alias", "owned")], "membership", ["v2/internal/bap/item_received.go:20", "v2/internal/bap/inventory_mutation.go:122"], "Accepted current-owned-state publication spelling;historical capture/sparse variants reject")
    add("QuestLootDropPolicy.DropRule", [("every_qualified_kill", "every-qualified-kill")], "quest", ["v2/internal/investment/quest_loot.go:33"], "Explicit preservation scheduling rule;requires original unfinished quest and source-qualified personal kill")
    add("QuestLootDropPolicy.PickupRule", [("quest_progress_only", "quest-progress-only")], "quest", ["v2/internal/investment/quest_loot.go:33"], "Physical bound pickup advances its original quest;not an automatic inventory grant")
    return rows


def api_properties():
    rows = []
    for name in ["projection.go", "item_state.go", "definitions.go"]:
        relative = "v2/internal/destinyapi/" + name
        for line_number, line in enumerate((ROOT / relative).read_text().splitlines(), 1):
            keys = re.findall(r'"([A-Za-z][A-Za-z0-9_]*)"\s*:', line)
            keys += re.findall(r'view\["([A-Za-z][A-Za-z0-9_]*)"\]', line)
            for key in dict.fromkeys(keys):
                identity = f"{relative}:{line_number}:{key}"
                rows.append({"id": "eqapi_" + hashlib.sha256(identity.encode()).hexdigest()[:20], "kind": "json_property_occurrence", "name": key,
                             "location": {"file": relative, "line": line_number}, "source_text": line.strip(),
                             "lane": "equipment", "visual_scope": "external_display", "assessment_status": "unverified",
                             "claimed_meaning": "Literal API property occurrence; exact object path/type and any native alias require individual review",
                             "source_review": "enumerated_pending_individual_contract", "current_run": {"status": "not_started", "evidence": []},
                             "controlled_experiment": {"group_ref": "groups.external"}, "limits": ["Dynamic object paths and nested grouping are not inferred by this literal scan; global script/JSON inventory supplies additional coverage"]})
    return rows


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--roster", type=Path, required=True)
    parser.add_argument("--candidates", type=Path)
    args = parser.parse_args()
    incoming_path = OUT / "remaining-handoff-review.jsonl"
    incoming = [json.loads(line) for line in incoming_path.read_text().splitlines()] if incoming_path.exists() else []
    incoming_ids = {row["id"] for row in incoming if row["classification"] == "accepted"}
    scoped = [row for line in args.roster.read_text().splitlines() if (row := json.loads(line)) and (in_scope(row) or row["id"] in incoming_ids)]
    rows = [assess(row) for row in scoped]
    extras = supplement() + api_properties()
    runtime_path = OUT / "runtime-semantic-cases.json"
    runtime_cases = json.loads(runtime_path.read_text())["cases"] if runtime_path.exists() else []
    for row in rows + extras:
        linked = [case for case in runtime_cases if row["id"] in case["source_ids"]]
        if linked:
            row["semantic_case_ids"] = [case["id"] for case in linked]
            qualified = [case for case in linked if case["result"].startswith("qualified")]
            status = "qualified_context_only" if qualified else "attempted_unresolved"
            if qualified and len(qualified) != len(linked):
                status = "qualified_context_with_unresolved_attempts"
            row["current_run"] = {"status": status, "evidence": [case["evidence"] for case in linked],
                                  "cases": [{"id": case["id"], "result": case["result"], "limit": case["limit"]} for case in linked]}
    file_counts = collections.Counter(row["location"]["file"] for row in scoped)
    files = []
    for file, count in sorted(file_counts.items()):
        path = ROOT / file
        files.append({"file": file, "sha256": hashlib.sha256(path.read_bytes()).hexdigest(), "declarations": count,
                      "review_status": "spine_reviewed; individual pending statuses retained", "bulk_source": "coordinator source snapshot"})
    document = {"version": 1, "lane": "equipment", "baseline": "coordinator source snapshot;global source manifest authoritative", "global_roster": str(args.roster),
                "status": "inventory_in_progress_qualified_cases_separate", "counts": {"source_files": len(files), "declarations": len(rows), "supplement": len(extras), "declaration_kinds": dict(collections.Counter(row["kind"] for row in rows)), "assessment": dict(collections.Counter(row["assessment_status"] for row in rows + extras)), "source_review": dict(collections.Counter(row.get("source_review", "enum_dimension_reviewed") for row in rows + extras))},
                "groups": GROUPS, "declarations": rows, "supplement": extras, "semantic_cases": runtime_cases}
    (OUT / "inventory.json").write_text(json.dumps(document, separators=(",", ":")) + "\n")
    (OUT / "source-review.json").write_text(json.dumps({"version": 1, "files": files,
        "reviewed_spine": ["v2/internal/db/store.go:53", "v2/internal/db/api.go", "v2/internal/db/equip_eligibility.go", "v2/internal/bap/item_state.go", "v2/internal/bap/selected_reference.go", "v2/internal/bap/resource_state.go", "v2/internal/bap/stored_metadata.go", "v2/internal/bap/equipment_record.go", "v2/internal/bap/equipment_dyes.go", "v2/internal/investment/api_items.go", "v2/internal/investment/talents.go", "v2/internal/investment/weapon_stats.go", "v2/internal/investment/quest_progression_policy.go", "v2/internal/destinyapi/projection.go", "v2/internal/destinyapi/item_state.go"],
        "limits": ["File presence and hash are coverage, not individual semantic review; every row retains its own status", "No build/test/emulator executed by this inventory helper"]}, indent=2) + "\n")
    if args.candidates:
        routing = candidate_routing([json.loads(line) for line in args.candidates.read_text().splitlines()], rows)
        (OUT / "candidate-routing.jsonl").write_text("".join(json.dumps(row, separators=(",", ":")) + "\n" for row in routing))
        print("candidate routing", json.dumps(dict(collections.Counter(row["classification"] for row in routing))))
    print(json.dumps(document["counts"], indent=2))


if __name__ == "__main__":
    main()
