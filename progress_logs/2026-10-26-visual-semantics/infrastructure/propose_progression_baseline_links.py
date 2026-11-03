#!/usr/bin/env python3
"""Trace typed progression/baseline wrappers to actual live or retained readers."""

import datetime
import hashlib
import json
from pathlib import Path


ROOT = Path("progress_logs/2026-10-26-visual-semantics")


def main():
    inventory = ROOT / "inventory"
    symbols = [json.loads(line) for line in (inventory / "go-symbols.jsonl").read_text().splitlines()]
    source = {(r["location"]["file"], r.get("owner"), r["name"]): r for r in symbols}
    known = {r["case_id"] for r in map(json.loads, (inventory / "master-cases.jsonl").read_text().splitlines())}

    def case(file, owner, name):
        key = "equipment::" + source[(file, owner, name)]["id"]
        assert key in known, key
        return key

    resource = "v2/internal/bap/resource_state.go"
    progression = case("v2/internal/db/bounties.go", "RewardProgression", "Values")
    native_values = case(resource, "CharacterInvestmentState", "NativeValues")
    history = "equipment::equipment.history.native_values"
    account_history = case(resource, "AccountInvestmentState", "History")
    offers = case(resource, "AccountInvestmentState", "Offers")
    provider = "v2/internal/identity/client.go"
    current = case(provider, "Progression", "Current")
    provider_children = [case(provider, "Progression", field) for field in ["Hash", "Current", "Daily", "Weekly"]]
    requirements = "v2/internal/investment/quest_progression_policy.go"
    completed = case(requirements, "QuestEligibility", "CompletedQuests")
    specs = []

    def add(file, owner, field, disposition, targets, reason, evidence):
        specs.append((file, owner, field, disposition, targets, reason, evidence))

    progression_evidence = [
        "v2/internal/bap/character_progressions.go:14-37 baseline copied, then earned RewardProgression.Values override exact slot",
        resource + ":96-109 triple signed32 progression writer;271-278 slot projection",
        "v2/internal/db/progression_baseline.go:17-59 missing-counter baseline;62-85 character-level cache synchronization",
    ]
    add("v2/internal/bap/character_progressions.go", "loadCharacterProgressions.profile", "Initial",
        "supporting-container", [progression],
        "JSON initial_progressions is the persisted per-slot triple baseline. loadCharacterProgressions copies it into the same127-slot vector before exact earned Values override. The wrapper is not another XP field or another trial per array element.", progression_evidence)
    add("v2/internal/db/import_progressions.go", "*Store.ProgressionView.profile", "Initial",
        "external_domain", [progression],
        "This occurrence only seeds the HTTP/API ProgressionView output overlay, then current DB counters override it. It does not write native state. Authoritative importProgressionsTx inputs and the separate native loader remain in scope.", progression_evidence + ["v2/internal/db/import_progressions.go:145-228 full read-only external projection"])
    for file, owner in [
        ("v2/internal/db/progression_baseline.go", "initializeMissingRewardProgressionTx.p"),
        ("v2/internal/db/quest_eligibility.go", "questProgressionRankTx.profile"),
    ]:
        add(file, owner, "Initial", "supporting-container", [progression],
            "Reads the exact stored initial_progressions slot triple when no earned row exists. Initialization persists all3 values; eligibility reads element0 and applies the same ProgressionDefinition.Rank. Origin/fallback rules are limitations, not new native numeric controls.", progression_evidence + ["v2/internal/db/quest_eligibility.go:244-277 rank fallback"])
        add(file, owner, "CreatedBy", "nonvisual", [],
            "Provenance string distinguishes explicit native-created zero from missing imported XP. It gates unknown-baseline handling; it is not a rendered rank, level or label.", progression_evidence + ["v2/internal/db/quest_eligibility.go:244-277"])

    values_file = "v2/internal/investment/native_values.go"
    values_evidence = [
        values_file + ":15-57 typed native_values reader and explicit demo clone",
        "v2/internal/db/demo_baseline.go:15-31 absent-key-only seed",
        resource + ":123-131 exact optional1024 signed32 writer;287 typed baseline load",
    ]
    for owner in ["CharacterNativeValues.p", "parseDemoNativeValues.seeds"]:
        add(values_file, owner, "Values", "supporting-container", [native_values],
            "Typed signed32 array is returned/cloned unchanged into the same selected-character field12 baseline. Explicit nil remains unknown; demo data seeds only a missing key and is not a runtime fallback. Source-slot content and named scalar actions remain separate.", values_evidence)
    add(values_file, "", "NativeValueEntryCount", "supporting-container", [native_values],
        "Fixed1024-entry selected field12 cardinality used by validation and bounds checks; not1024 distinct named scalar claims or a tunable visible count.", values_evidence)
    add(values_file, "", "NativeValuesProgressionKey", "nonvisual", [],
        "Literal native_values is a JSON storage/reader key. It selects the persisted array without itself being a native enum value or visible scalar.", values_evidence)
    add("v2/internal/investment/character_history.go", "StoredCharacterHistory.profile", "History",
        "supporting-container", [history],
        "Typed native_history array seeds the2048-entry character-history composition; explicit legacy overrides are projected with NativeHistoryFromLegacyProbe. Keep character history distinct from account history, offers and schedule statuses.",
        ["v2/internal/investment/character_history.go:57-81 composition", "v2/internal/bap/character_history.go:14-31 claim overlay", resource + ":112-121 native two-bit writer"])
    for file, count_name, owner, field, target, writer, capacity in [
        ("v2/internal/investment/account_history.go", "AccountHistoryEntryCount", "parseDemoAccountHistory.seeds", "History", account_history, "v2/internal/bap/account_history.go", 2560),
        ("v2/internal/investment/account_offers.go", "AccountOfferEntryCount", "parseDemoAccountOffers.seeds", "Offers", offers, "v2/internal/bap/account_offers.go", 256),
    ]:
        proof = [file + ":complete typed decoder/clone", "v2/internal/db/demo_baseline.go:36-41 insert-on-absence", writer + ":complete exact native two-bit array writer"]
        add(file, "", count_name, "supporting-container", [target],
            f"Fixed{capacity}-entry account array cardinality, distinct from selected character2048 history. It validates the same array writer; not a new visible scalar or per-entry named enum.", proof)
        add(file, owner, field, "supporting-container", [target],
            "Explicit demo hex bytes decode to raw0..3 entries, seed only absent account rows and then use the same stored account writer. Raw2 is retained; no Boolean normalization or platform entitlement inference.", proof)
    demo = "v2/internal/investment/demo_inventory.go"
    add(demo, "DemoInventorySeed", "UnlockFlags", "nonvisual", [],
        "Field is decoded and cloned, but current production seed materialization never reads seed.UnlockFlags; store.go deliberately writes an empty explicit override map while copying seed.History. No native flag effect is assigned to this unused catalog member.",
        [demo + ":13-22 declaration;53-61 clone", "v2/internal/db/store.go:359-369 actual seed profile writes"])
    grant = "v2/internal/db/store.go"
    item_children = [case(grant, "GrantItemInput", field) for field in ["RuntimeKeyHex", "RawBAPKind", "StackCount"]]
    add(demo, "DemoInventorySeed", "Items", "supporting-container", item_children,
        "Explicit initial item list loops through ordinary GrantItemInput, selected references/equipment and stored TalentState. This is a typed input collection, not a runtime inventory-restoration fallback or additional grant field.",
        [demo + ":22-34 typed child declarations;53-61 clone", grant + ":333-356 exact item/ref/talent seed conversion"])
    for name in ["ProgressionCharacterLevel", "ProgressionDisplayXP", "ProgressionVanguardReputation"]:
        add("v2/internal/investment/progressions.go", "", name, "content_id", [],
            "Named public progression hash resolves a package catalog row through ProgressionByHash. It is a separately inventoried content selector, not another native enum value or XP scalar.",
            ["v2/internal/investment/progressions.go:9-13 constants;42-49 hash lookup;58-72 XP selection"])

    imported = "v2/internal/db/import_progressions.go"
    import_proof = [imported + ":12-84 exact provider ingestion and owned slot writes",
                    "v2/internal/identity/client.go:188-193 typed provider Progression",
                    "v2/internal/db/import_history.go:61-85 actual activity completion/access repair",
                    "v2/internal/db/quest_eligibility.go:18-33 imported parent completion reader"]
    for field in ["Progressions", "Level"]:
        add(imported, "importProgressionsTx.source", field, "supporting-container", provider_children,
            "Both JSON collections feed the same typed identity.Progression decoder and hash/slot mapping. A non-null levelProgression appends one entry; known mappings persist Current/Daily/Weekly unchanged. Unknown hashes retain source provenance without an invented native slot.", import_proof)
    add(imported, "importProgressionsTx.counter", "Current", "lane", [current],
        "Pointer re-decode requires explicit currentProgress presence for the character-level XP baseline. Numeric value is the same provider Progression.Current, checked against rank and snapshot level; pointer presence is not another XP scalar.", import_proof)
    add(imported, "importProgressionsTx.activities", "Available", "supporting-container", [history],
        "Raw activity records are retained, then repairImportedHistoryTx reads their explicit isCompleted/canLead predicates to map supported character-history slots. Also exposed by external API; do not blanket-classify this mutation input as external-only or infer completion from availability.", import_proof)
    add(imported, "importProgressionsTx.a", "Hash", "content_id", [],
        "Public activity content key validates/indexes the retained whole record. The later real completion/access reader uses the same key plus explicit predicates; it is not a distinct native displayed scalar.", import_proof)
    add(imported, "importProgressionsTx.advisors", "Quests", "supporting-container", [completed],
        "Raw advisor map supplies explicit completed parent-quest facts. Current import preserves only completed records; questCompletedTx reads the retained completed Boolean for existing eligibility. No native history array is synthesized from generic advisor availability.", import_proof)
    add(imported, "importProgressionsTx.q", "Hash", "content_id", [],
        "Public parent-quest key indexes the retained completed record and later eligibility lookup; separate content identity, not a native quest-item compact kind or history slot.", import_proof)
    add(imported, "importProgressionsTx.q", "Completed", "lane", [completed],
        "The exact exported completed Boolean gates persisted import facts, and questCompletedTx independently re-reads it for the same parent completion predicate. Shares the existing CompletedQuests policy meaning; no broader native quest-completion or reward witness.", import_proof)

    flags = "v2/internal/investment/quest_progression_flags.go"
    for owner, field in [
        ("questProgressionFlags.func@11.catalog", "Progressions"),
        ("questProgressionFlags.func@11.catalog.Progressions", "Hash"),
        ("questProgressionFlags.func@11.catalog.Progressions", "Rules"),
        ("questProgressionFlags.func@11.catalog.Progressions.Rules", "RuntimeID"),
        ("questProgressionFlags.func@11.catalog.Progressions.Rules", "MinRank"),
    ]:
        add(flags, owner, field, "nonvisual", [],
            "Loader validates/builds a runtime-ID-to-QuestProgressionRequirement map, but its only accessor QuestComputedFlagProgressions has no production caller (complete identifier search). Retain parsed Hash/MinRank and source8 enabling interpretation as dormant query metadata, not an active native publication or an alias that certifies live QuestEligibility.Progressions.",
            [flags + ":11-46 complete loader/accessor", "All production Go references to QuestComputedFlagProgressions: declaration only"])
    assert len(specs) == 33, len(specs)
    files = {file for file, *_ in specs} | {
        resource, "v2/internal/db/bounties.go", provider, "v2/internal/db/demo_baseline.go",
        "v2/internal/db/import_history.go", grant, requirements,
        "v2/internal/bap/account_history.go", "v2/internal/bap/account_offers.go",
        "v2/internal/bap/character_history.go",
    }
    hashes = {file: hashlib.sha256(Path(file).read_bytes()).hexdigest() for file in sorted(files)}
    frozen = {row["path"]: row["sha256"] for row in json.loads((inventory / "go-file-coverage.json").read_text())}
    assert all(hashes[file] == frozen[file] for file in files), "Review source delta before proposing"
    output = inventory / "case-definition-gaps/progression-baseline-source-proposals.jsonl"
    rows = []
    for file, owner, name, classification, targets, reason, evidence in specs:
        symbol = source[(file, owner, name)]
        rows.append({
            "proposal_id": "infra-progression-source-" + symbol["id"].removeprefix("sym_"),
            "source_id": symbol["id"], "location": symbol["location"],
            "symbol": (owner + "." if owner else "") + name, "review_owner": "equipment",
            "proposed_classification": classification, "semantic_case_ids": targets,
            "proposal_kind": "exact-progression-baseline-reader",
            "reason": reason, "source_evidence": evidence, "source_sha256": hashes,
            "review_status": "pending-root-acceptance", "dynamic_status": None,
            "limits": ["Source-only disposition/association; no native promotion or new case per wrapper.",
                       "Distinct character/account arrays, raw numeric domains and content keys remain explicit.",
                       "No requirement to test all precedence/transaction/policy branches."],
        })
    assert len({row["source_id"] for row in rows}) == len(rows)
    output.write_text("".join(json.dumps(row, separators=(",", ":")) + "\n" for row in rows))
    summary = {"generated_utc": datetime.datetime.now(datetime.timezone.utc).isoformat(),
               "source_rows": len(rows), "files_hash_checked": len(files),
               "all_frozen_hashes_match": True, "proposals": str(output), "dynamic_status_change": False}
    (ROOT / "infrastructure/progression-baseline-source-review-summary.json").write_text(json.dumps(summary, indent=2) + "\n")
    print(json.dumps(summary))


if __name__ == "__main__":
    main()
