#!/usr/bin/env python3
"""Define physical loot consumers and exact DB forwarding, without results."""

import datetime
import hashlib
import json
from pathlib import Path


ROOT = Path("progress_logs/2026-10-26-visual-semantics")
BAP = "v2/internal/bap/loot_pickup.go"
DB = "v2/internal/db/quest_loot.go"
POLICY = "v2/internal/investment/quest_loot.go"
PUBLICATION = "v2/internal/bap/quest_loot.go"


def main():
    inventory = ROOT / "inventory"
    symbols = [json.loads(line) for line in (inventory / "go-symbols.jsonl").read_text().splitlines()]
    source = {(row["location"]["file"], row.get("owner"), row["name"]): row for row in symbols}
    files = [BAP, DB, POLICY, PUBLICATION, "v2/internal/investment/quest_objectives.go"]
    hashes = {file: hashlib.sha256(Path(file).read_bytes()).hexdigest() for file in files}
    frozen = {row["path"]: row["sha256"] for row in json.loads((inventory / "go-file-coverage.json").read_text())}
    assert all(hashes[file] == frozen[file] for file in files), "Review source delta first"
    known = {row["case_id"] for row in map(json.loads, (inventory / "master-cases.jsonl").read_text().splitlines())}

    def sid(file, owner, name):
        return source[(file, owner, name)]["id"]

    kind = "actors::native.loot_allocation.kind"
    quantity = "actors::native.loot_allocation.quantity"
    category = "actors::native.loot_allocation.category"
    completion = "actors::native.loot_pickup.completion_result"
    historical = "equipment::equipment.native.quest_loot.native4.shiplink_historical"
    assert historical in known
    definitions = []
    evidence = [
        BAP + ":46-56 native request parser;79-151 selected field10 encoder;154-190 inverse decoder",
        PUBLICATION + ":79-107 exact DB projection;114-153 owned request conversion/outcomes",
        DB + ":153-242 allocation;276-328 original-bound objective credit;330-429 pickup",
    ]

    def define(key, ids, claim, contract, controls, limits, values=None):
        row = {
            "case_id": key.removeprefix("actors::"), "canonical_owner": "actors",
            "kind": "consumer_qualified_case_definition", "source_ids": ids,
            "claimed_meaning": claim, "wire_contract": contract, "dynamic_status": "not-run",
            "producer_consumer": evidence,
            "scenario": {"controls": controls,
                         "observations": "Actual qualified native world/completion consumer, original wire and owned state. Packets alone are not visual proof."},
            "limits": limits + ["Definition only; no native result promotion.",
                               "Historical Shiplink is a separate joint Slot/RawKind/Quantity observation."],
        }
        if values:
            row["values"] = values
        definitions.append(row)

    define(kind, [sid(BAP, "lootAllocation", "RawKind")],
           "Installed biased16 compact kind selects a physical descriptor; -1 encodes0x7fff to disable its slot. Distinct from an inventory item grant.",
           "Selected root.field10 /80801701.field1[slot] /81829.field0, uint16.",
           "Known representative installed kind versus disabled slot, same owned context.",
           ["No per-content-ID trial. Current ownership/dedup behavior is not established by the historical witness."])
    define(quantity, [sid(BAP, "lootAllocation", "Quantity")],
           "Physical allocation signed quantity. Current pickup also increments the original bound quest objective by that persisted quantity, without an inventory grant.",
           "81829.field1: signed32 via sign-bit XOR; live>0, disabled0.",
           "Representative quantity contrast at qualified physical/objective consumer; hold kind/context.",
           ["Historical4/100 is joint pickup/quantity evidence, not individual quantity causality."])
    define(category, [sid(BAP, "lootAllocation", "Category"), sid(BAP, "LootPickupRequest", "Category")],
           "Biased four-bit allocation category echoed by native pickup. Source accepts only5, observed as generic-drop; other encoded values have no claimed names.",
           "81829.field2 and80801757 request prefix: uint4=value+1.",
           "Qualify category5 association; establish a real consumer before an independent contrast.",
           ["No expansion into15 named enum cases or generic pickup permission."])
    define(completion, [sid(BAP, "", "lootPickupSucceeded"), sid(BAP, "", "lootPickupRejected")],
           "Generated pickup completion result: successful0 is captured; rejected1 is reconstructed generic non-success, with exact retail error name unresolved.",
           "Go uint8 encoded in native4-bit generated completion result; completion's source nonce is zero, not an item key.",
           "Identify actual native completion/error feedback before claiming a visible effect.",
           ["No captured retail-specific rejection enum name or native error UI."],
           [{"symbol": "lootPickupSucceeded", "value": 0, "claim": "Observed successful completion; current visual effect pending."},
            {"symbol": "lootPickupRejected", "value": 1, "claim": "Reconstructed non-success policy; retail-specific name unqualified."}])

    rows = []

    def add(file, owner, name, classification, cases, reason, targets=None):
        symbol = source[(file, owner, name)]
        rows.append({
            "proposal_id": "infra-loot-source-" + symbol["id"].removeprefix("sym_"),
            "source_id": symbol["id"], "location": symbol["location"],
            "symbol": (owner + "." if owner else "") + name,
            "review_owner": "actors" if file == BAP else "equipment",
            "proposed_classification": classification, "semantic_case_ids": cases,
            "consumer_source_ids": targets or [], "proposal_kind": "exact-physical-loot-consumer",
            "reason": reason, "source_evidence": evidence, "source_sha256": hashes,
            "review_status": "pending-root-acceptance", "evidence_kind": "source-review-only",
            "dynamic_status": None,
            "limits": ["No current native promotion or blanket historical coverage.",
                       "Transaction/policy caveats are limitations, not tests of every branch."],
        })

    for field, target in [("RawKind", kind), ("Quantity", quantity), ("Category", category)]:
        add(BAP, "lootAllocation", field, "lane", [target],
            "Actual native leaf uses the proposed physical-world consumer definition, independently of inventory item publication.")
        add(DB, "QuestLootAllocation", field, "lane", [target],
            "appendCurrentQuestLoot copies this exact persisted member to lootAllocation." + field +
            ". Quantity also feeds original-bound applyQuestProgressTx after the nonce match; no additional native knob.",
            [sid(BAP, "lootAllocation", field)])
    for file, owner in [(BAP, "lootAllocation"), (DB, "QuestLootAllocation")]:
        add(file, owner, "Slot", "supporting-container", [kind, quantity, category],
            "Index of one sparse64-element array entry; writer rejects duplicates/out-of-range values. DB retains latest per slot and sorts output. The child descriptor location is not another display parameter.")
    nonce = {
        "SourceSerial": "Signed32 originating combat serial, encoded inside808018ff, echoed by pickup and matched to the stored allocation.",
        "SourceCharacter": "Full uint64 originating character key; retained as64bits, bound to selected owned character and matched to allocation. Not a player registry/index.",
        "AllocationID": "Positive signed32 server allocation identity; retained counter advances and DB matches the echoed ID. Not item key or rendered quantity.",
    }
    for field, reason in nonce.items():
        for file, owner in [(BAP, "lootAllocation"), (BAP, "LootPickupRequest"),
                            (DB, "QuestLootAllocation"), (DB, "QuestLootPickupRequest")]:
            add(file, owner, field, "nonvisual", [], reason +
                " Source/echo/ownership bookkeeping supports the physical operation; source claims no independent visible scalar effect.",
                [sid(BAP, "lootAllocation", field), sid(BAP, "LootPickupRequest", field)])
    for file, owner in [(BAP, "LootPickupRequest"), (DB, "QuestLootPickupRequest")]:
        add(file, owner, "Category", "lane", [category],
            "Same category+1 bias as allocation, copied unchanged to DB pickup request, then compared with persisted allocation. No broad category enum meaning.",
            [sid(BAP, "lootAllocation", "Category")])
    add(BAP, "lootAllocation", "HasExtras", "unknown", [],
        "Decoder retains81829 optional field4 presence; writer rejects true and emits absence. No decoded extra payload/named visible meaning is claimed. Unsupported branch remains explicit.")
    for file, owner in [(BAP, "lootAllocationDelta"), (DB, "QuestLootState")]:
        add(file, owner, "Counter", "nonvisual", [],
            "Next allocation identity projects to optional80801701.field0 signed32. Starts at1, advances per allocation, never reuses retired nonce. Identity bookkeeping; no named quantity/time/display effect. Requalify if a distinct native effect is established.")
        add(file, owner, "Slots", "supporting-container", [kind, quantity, category],
            "Collection of the same sparse per-slot descriptor children, copied into the single64-element writer. No wrapper experiment.")
    for name in ["lootPickupSucceeded", "lootPickupRejected"]:
        add(BAP, "", name, "lane", [completion],
            "Named enum shares generated completion-result consumer. Captured0 and reconstructed1 remain distinct; no retail-specific rejection name or UI proof.")
    quest_kind = "equipment::" + sid("v2/internal/investment/quest_objectives.go", "QuestDefinition", "RawKind")
    objective = "equipment::" + sid("v2/internal/investment/quest_objectives.go", "QuestObjective", "Hash")
    assert quest_kind in known and objective in known
    policy = [
        ("ID", "nonvisual", [], "Uniqueness/persisted policy-version identity, not native item or text selector."),
        ("CombatBindings", "supporting-container", [kind, quantity], "Destination/victim/activity predicates gate an earned physical child drop; not a new descriptor or trial per content selector."),
        ("RawKind", "lane", [quest_kind], "Existing original carried quest kind, distinct from Item.RawKind's physical descriptor. Allocation/credit compare this same quest identity; no automatic acquisition."),
        ("ObjectiveHash", "lane", [objective], "Unfinished objective content selector of that exact quest; stored hash is credited by allocation quantity. Not a new native counter field."),
        ("Item", "supporting-container", [kind, quantity], "Validated RawKind/Quantity construct physical allocation; pickup credits bound objective/disables bauble without inventory grant."),
        ("DropRule", "supporting-container", [kind, quantity], "Loader only accepts every-qualified-kill; allocator always attempts allocation after qualification. Fixed policy descriptor, not a variable runtime string branch or separate native control."),
        ("PickupRule", "supporting-container", [quantity], "Loader only accepts quest-progress-only; implementation increments original objective and retires bauble without inventory grant. Fixed policy descriptor for child effects, not another native enum publication."),
    ]
    for name, classification, targets, reason in policy:
        add(POLICY, "QuestLootDropPolicy", name, classification, targets, reason)
    assert len(rows) == 36 and len({row["source_id"] for row in rows}) == 36
    definitions_path = inventory / "loot-pickup-source-case-proposals.json"
    definitions_path.write_text(json.dumps({
        "generated_utc": datetime.datetime.now(datetime.timezone.utc).isoformat(),
        "status": "pending-root-and-actor-source-review", "source_sha256": hashes,
        "frozen_hashes_match": True, "cases": definitions,
        "preserved_historical_case": historical,
    }, indent=2) + "\n")
    proposal_path = inventory / "case-definition-gaps/loot-pickup-source-proposals.jsonl"
    proposal_path.write_text("".join(json.dumps(row, separators=(",", ":")) + "\n" for row in rows))
    print(json.dumps({"case_definitions": 4, "exact_source_rows": len(rows),
                      "definitions": str(definitions_path), "proposals": str(proposal_path),
                      "dynamic_status_change": False}))


if __name__ == "__main__":
    main()
