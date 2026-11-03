#!/usr/bin/env python3
"""Review one coherent family of typed item ingress/publication aliases."""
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
    case_ids = {row["case_id"] for row in map(json.loads, (inventory / "master-cases.jsonl").read_text().splitlines())}

    def case(file, owner, name):
        identifier = "equipment::" + sources[(file, owner, name)]["id"]
        assert identifier in case_ids
        return identifier

    api_file = "v2/internal/db/api.go"
    store = "v2/internal/db/store.go"
    front = "v2/internal/destinyapi/server.go"
    requests = "v2/internal/debugapi/requests.go"
    debug = "v2/internal/debugapi/server.go"
    mutation = "v2/internal/bap/inventory_mutation.go"
    api = {name: case(api_file, "APIMutation", name) for name in [
        "CharacterID", "ItemKey", "ItemKeys", "ItemHash", "Amount", "ToVault", "State"]}
    item = {name: case(store, "Item", name) for name in ["RuntimeKeyHex", "CharacterID", "Container"]}
    selected = [case(store, "SelectedItemReferenceInput", name) for name in ["Slot", "Meta0", "ItemOrder", "Meta2"]]
    specs = []

    def add(file, owner, name, classification, links, reason, evidence):
        specs.append((file, owner, name, classification, links, reason, evidence))

    front_evidence = [front + ":312-384 typed input -> owned scoped APIMutate -> account sync",
                      front + ":43-49 decimal instance ID -> padded hexadecimal key",
                      api_file + ":33-236 existing operation-qualified transaction fields"]
    owner = "*Server.mutate.in"
    add(front, owner, "MembershipType", "nonvisual", [],
        "Input-domain guard requires MembershipPlayStation=2 before an owned character is resolved. This is an actual request check, not a response property, but publishes no native platform scalar; do not equate it with PublicJoin platform fields.", front_evidence)
    add(front, owner, "CharacterID", "lane", [api["CharacterID"]],
        "The public decimal character key resolves a stored Character by RuntimeKeyHex; its internal owned c.ID becomes APIMutation.CharacterID. Keep that conversion and mutation destination context, not an independent displayed number.", front_evidence + [front + ":109-120"])
    add(front, owner, "ItemID", "lane", [api["ItemKey"]],
        "Scalar actions convert the decimal instance ID through key() into the same padded hexadecimal APIMutation.ItemKey. Reuse the owned target-selector meaning; native-only input evidence does not automatically prove HTTP delivery.", front_evidence)
    add(front, owner, "ItemIDs", "supporting-container", [api["ItemKeys"]],
        "EquipItems converts each decimal ID with the same key() helper and fills APIMutation.ItemKeys. This vector adds no new native field per element; batch/capacity caveats remain separate from the shared target leaf.", front_evidence)
    add(front, owner, "ItemReferenceHash", "nonvisual", [api["ItemHash"]],
        "Optional redundant definition-consistency check forwarded to APIMutation.ItemHash. It is compared with the owned runtime item, not used as a new granted-definition selector or native text producer.", front_evidence + [api_file + ":65-67"])
    add(front, owner, "StackSize", "lane", [api["Amount"]],
        "Forwarded to APIMutation.Amount. Active meaning is the TransferItem whole/split quantity; other operations do not gain a stack-setting meaning because this input exists.", front_evidence)
    add(front, owner, "TransferToVault", "lane", [api["ToVault"]],
        "Directly supplies TransferItem's ToVault direction: true and false choose opposite destinations. Preserve recipient context and distinguish this input from the stored Container label.", front_evidence)
    add(front, owner, "State", "lane", [api["State"]],
        "Directly supplies State. SetLockState reaches native selected-reference metadata; SetQuestTrackedState currently has only an external API reader. Keep the named operation and visible surface distinct.", front_evidence)

    debug_evidence = [requests + ":81-164 typed decode and account/character/runtime-key validation",
                      debug + ":2294-2357 common APIMutate equip/transfer adapters",
                      "infrastructure/item-ingress-source-revision.json exact frozen/current function hashes"]
    add(requests, "equipItemRequest", "CharacterID", "lane", [api["CharacterID"]],
        "Explicit character or selected-character fallback becomes APIMutation.CharacterID for EquipItem. It is the same owned mutation context, not another rendered character number.", debug_evidence)
    add(requests, "equipItemRequest", "RuntimeKeyHex", "lane", [api["ItemKey"]],
        "The same runtime key loads the owned item, becomes APIMutation.ItemKey and reads the committed item back. This DTO introduces no separate native key namespace or serializer.", debug_evidence)
    add(requests, "equipItemRequest", "Bucket", "nonvisual", [],
        "Optional expected-bucket guard adopts the item's stored bucket when absent and rejects a different supplied value. This adapter does not set an arbitrary native equipment slot.", debug_evidence)
    add(requests, "moveItemRequest", "RuntimeKeyHex", "lane", [api["ItemKey"]],
        "Loads the owned item and forwards its runtime identity to TransferItem. The target meaning is shared; diagnostic ingress is retained as a path limitation.", debug_evidence)
    add(requests, "moveItemRequest", "Container", "lane", [api["ToVault"], item["Container"]],
        "Only vault/backpack are accepted. Equality with vault becomes ToVault, and the full stored StackCount is transferred. It does not set postmaster/lost-items or add an arbitrary container vocabulary.", debug_evidence)
    bounty_evidence = ["v2/internal/debugapi/bounties.go:47-84 owned deletion and ordinary api_inventory_sync",
                       requests + ":140-141 typed ownership validation"]
    add(requests, "bountyRemovalRequest", "Action", "lane", [item["RuntimeKeyHex"]],
        "delete and remove are equivalent sandbox deletion spellings. The handler deletes an owned bounty and syncs membership; it does not redeem a bounty, award rewards or establish native UseItem semantics.", bounty_evidence)
    add(requests, "bountyRemovalRequest", "CharacterID", "lane", [item["CharacterID"]],
        "Selects the owned character and requires the bounty to belong to it before deletion. This is operation context, not another independently displayed character key.", bounty_evidence)
    add(requests, "bountyRemovalRequest", "RuntimeKeyHex", "lane", [item["RuntimeKeyHex"]],
        "Targets the existing owned bounty row for DeleteItemByRuntimeKey, then current membership is republished. Preserve deletion versus reward-claim semantics and delivery limits.", bounty_evidence)

    mutation_evidence = [mutation + ":24-104 current committed state and explicit old-item tombstone",
                         mutation + ":107-141 selected-character guard and investment-stream delivery"]
    add(mutation, "InventoryMutation", "CharacterID", "lane", [api["CharacterID"]],
        "Identifies the selected owned character whose committed state is projected. The event carries no second inventory snapshot; account/character state is loaded from Store.", mutation_evidence)
    add(mutation, "InventoryMutation", "ParentKeyHex", "nonvisual", [],
        "Optional consistency check requires the parsed parent to equal the stored account parent. Outgoing resource parent identity is loaded from owned state; this member cannot select a foreign parent or a new visible number.", mutation_evidence + [mutation + ":36-43"])
    add(mutation, "InventoryMutation", "OldRuntimeKeyHex", "lane", [item["RuntimeKeyHex"]],
        "An explicit deleted runtime identity becomes a zero-length item resource only after absence from current inventory is checked. Associate it with typed retirement, not an additional visible numeric control.", mutation_evidence + [mutation + ":70-89"])
    add(mutation, "InventoryMutation", "RuntimeKeyHex", "nonvisual", [],
        "Optional created-item assertion checks current committed membership. It does not create or select the outgoing item body: projection independently loads current owned items.", mutation_evidence + [mutation + ":59-69"])
    add(mutation, "InventoryMutation", "RawBAPKind", "nonvisual", [],
        "Optional companion check with RuntimeKeyHex validates the committed item's kind. It is not the writer of the outgoing definition field, which is read from persisted state.", mutation_evidence + [mutation + ":59-69"])
    add(mutation, "InventoryMutation", "Sequence", "nonvisual", [],
        "Resource delivery sequence; zero allocates the live next sequence, otherwise the value is forwarded to ResourceList. Retain freshness invariants without a separate visible scalar claim.", mutation_evidence + [mutation + ":125-129"])
    add(mutation, "InventoryMutation", "SelectedReferenceMode", "nonvisual", [],
        "Compatibility validation accepts only normalized current/owned/empty and rejects historical/sparse modes. Current owned references are always projected, so this is not an alternate native reference-layout control.", mutation_evidence + ["v2/internal/bap/item_received.go:20-30"])

    grant_evidence = [store + ":1060-1073 explicit reference ownership and preview reservation",
                      store + ":1140-1201 retained plugs, explicit references and new-item talent initialization"]
    add(store, "GrantItemInput", "RuntimeKeyIsPreview", "nonvisual", [],
        "Internal json:- reservation guard compares the earlier preview inside the write transaction. It is not a native item property or another visible key-generation flag; actual committed identity remains its named child selector.", grant_evidence)
    add(store, "GrantItemInput", "Plugs", "nonvisual", [],
        "Storage-only list retained in item_plugs. Production references are schema/copy plus grant writes; native/inventory projection has no reader for plug_hash/socket/enabled. Preserve the storage role without inventing Destiny1 socket visuals.", grant_evidence + ["Production census of item_plugs, GrantPlugInput and .Plugs under v2/internal and internal"])
    add(store, "GrantItemInput", "SelectedRef", "supporting-container", selected,
        "Typed input reaches upsertSelectedItemReferenceTx after identity defaults. Meta0 is replaced by granted StackCount; ordering can retain a prior value. Keep the named Slot/Meta/ItemOrder children and actual overrides, not a pointer-level experiment.", grant_evidence)
    add(store, "Item", "ID", "nonvisual", [],
        "Private SQL row identity used for item/talent/equipment joins. Current grants initialize it from RuntimeKeyHex, but native equipment/item writers independently publish RuntimeKeyHex, not ID. No universal equality for legacy rows or separate rendered database-ID value is claimed.", [store + ":1098-1125 private row insertion", store + ":1140-1197 foreign-key child records", "v2/internal/bap/equipment_record.go:18-23 native runtime key reader"])

    for name in ["MembershipType", "MembershipID", "CharacterID"]:
        add("v2/internal/db/import.go", "BungieImportSource", name, "external_domain", [],
            "Import-status output DTO scanned from retained bungie_imports history and returned by importStatus. It does not authorize or materialize imports: authoritative snapshot inputs and the once-import query are distinct paths. Retain external display/audit scope without an RPCS3 trial.",
            ["v2/internal/db/import.go:353-378", "v2/internal/destinyapi/import_status.go:17-46", "v2/internal/db/import.go:41-54 distinct authoritative query"])

    assert len(specs) == 30
    files = [front, api_file, requests, debug, mutation, store, "v2/internal/debugapi/bounties.go",
             "v2/internal/db/import.go", "v2/internal/destinyapi/import_status.go"]
    frozen = {row["path"]: row["sha256"] for row in json.loads((inventory / "go-file-coverage.json").read_text())}
    current = {file: hashlib.sha256(Path(file).read_bytes()).hexdigest() for file in files}
    revision = json.loads((ROOT / "infrastructure/item-ingress-source-revision.json").read_text())
    for file in files:
        if file != debug:
            assert frozen[file] == current[file], file
    assert frozen[debug] == revision["frozen_sha256"] and current[debug] == revision["current_sha256"]
    destination = inventory / "case-definition-gaps/infrastructure-proposed-links.jsonl"
    existing = [json.loads(line) for line in destination.read_text().splitlines()]
    previous = {row["source_id"]: row for row in existing}
    rows = []
    for file, owner, name, classification, links, reason, evidence in specs:
        symbol = sources[(file, owner, name)]
        row = {"proposal_id": "infra-equipment-source-" + symbol["id"].removeprefix("sym_"),
               "source_id": symbol["id"], "location": symbol["location"], "symbol": owner + "." + name,
               "proposed_classification": classification, "proposal_kind": "typed-authoritative-item-ingress-and-publication",
               "semantic_case_ids": links, "reason": reason, "source_evidence": evidence,
               "source_sha256": {file: frozen[file] for file in files}, "reviewed_current_source_sha256": current,
               "source_revision_receipt": "infrastructure/item-ingress-source-revision.json",
               "review_status": "pending-root-or-owner-acceptance", "evidence_kind": "source-review-only",
               "dynamic_status": None, "batch": 13,
               "limits": ["No native visual promotion or HTTP-path delivery pass.",
                          "Policy/transaction caveats are limits, not exhaustive branch prerequisites for a scoped named child witness.",
                          "Mutation inputs are not blanket external-only; actual targets and operation-qualified meanings are retained."]}
        if symbol["id"] in previous:
            assert previous[symbol["id"]] == row, "refuse to rewrite an earlier proposal"
        else:
            rows.append(row)
    with destination.open("a") as stream:
        for row in rows:
            stream.write(json.dumps(row, separators=(",", ":")) + "\n")
    all_rows = existing + rows
    accepted = {row.get("proposal_id") for row in map(json.loads, (inventory / "root-scope-adjudications.jsonl").read_text().splitlines())}
    batch_rows = [row for row in all_rows if row.get("batch") == 13]
    summary = {"generated_utc": datetime.datetime.now(datetime.timezone.utc).isoformat(),
               "proposed_source_ids": len(all_rows), "accepted_source_ids": sum(row["proposal_id"] in accepted for row in all_rows),
               "pending_source_ids": sum(row["proposal_id"] not in accepted for row in all_rows),
               "latest_batch": 13, "latest_batch_source_ids": len(batch_rows),
               "line_start": len(all_rows) - len(batch_rows) + 1, "line_end": len(all_rows),
               "latest_batch_classifications": dict(collections.Counter(row["proposed_classification"] for row in batch_rows)),
               "scope": "Typed item ingress/current publication: authoritative leaves, exact guards, output-only import status and private storage roles."}
    (destination.parent / "infrastructure-proposed-links-summary.json").write_text(json.dumps(summary, indent=2) + "\n")
    print(json.dumps(summary))


if __name__ == "__main__":
    main()
