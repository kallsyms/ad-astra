#!/usr/bin/env python3
"""Join ten exact held categories to native membership and viewed originals."""
import hashlib
import importlib.util
import json
from pathlib import Path
import sys

REPO = Path(__file__).resolve().parents[4]
OWN = Path(__file__).resolve().parent
AUDIT = OWN.parents[1]
sys.path.insert(0, str(REPO / "tools"))
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient

spec = importlib.util.spec_from_file_location(
    "privacy", AUDIT / "equipment/privacy-review001/decode_retained_privacy.py")
privacy = importlib.util.module_from_spec(spec)
spec.loader.exec_module(privacy)


def digest(data):
    return hashlib.sha256(data).hexdigest()


def load(path):
    return json.loads(path.read_text())


def main():
    trace = REPO / ".d1/runlogs/publicslots001/session004/category-trace002.jsonl"
    rows = [json.loads(line) for line in trace.read_text().splitlines()]
    elf = ElfImageClient(REPO / ".d1/ps3-capture/EBOOT.1.24.ca.elf", 0x10000)
    assert digest(elf.data) == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    decoder = NativeSchemaReader(elf)
    plans = load(AUDIT / "infrastructure/remaining-required-categories-after268001.json")["plans"]
    items_path = REPO / "v2/internal/investment/api_items.json"
    definitions = {row["rawBAPKind"]: row for row in load(items_path)["items"]}
    originals = {Path(row["path"]).name: row for row in load(OWN / "originals001.json")}
    records = []

    def publication(connection, order, token, schema):
        row = next(row for row in rows if row.get("conn_index") == connection and row.get("frame_order") == order)
        assert row["id"] == 0x7b and row["direction"] == "server_to_client"
        parents = privacy.parse_bap7b_payload(row, bytes.fromhex(row["payload_hex"]))
        matches = [(parent, child) for parent in parents for child in parent.children if child.token == token]
        assert len(matches) == 1
        parent, child = matches[0]
        assert parent.parent_type == 4 and parent.parent_key == 0x4000000007bad13f
        reader = privacy.Reader(child.payload)
        fields = decoder.read(reader, schema)
        consumed = reader.nbit
        padding = len(child.payload) * 8 - consumed
        assert 0 <= padding <= 7 and reader.read_uint(padding) == 0
        record = {
            "connection": connection, "frame_order": order, "frame_ts": row["frame_ts"],
            "context": row["context"], "parent_type": parent.parent_type,
            "parent_key": f"{parent.parent_key:016x}", "sequence": parent.sequence, "parent_flags": parent.flags,
            "token": f"{token:08x}", "child_key": f"{child.key:016x}",
            "schema": f"{schema:08x}", "bytes": len(child.payload),
            "sha256": digest(child.payload), "consumed_bits": consumed,
            "zero_padding_bits": padding,
        }
        records.append(record)
        return fields, record

    before, before_record = publication(0, 103, 0xeb4b8439, 0x80801714)
    after, after_record = publication(3, 3940, 0xeb4b8439, 0x80801714)
    account, account_record = publication(3, 3926, 0xb5df2907, 0x808018c7)
    assert before_record["child_key"] == after_record["child_key"] == "200000000ef35ec8"
    before_refs = before[3]["value"][1]["value"]
    after_refs = after[3]["value"][1]["value"]
    account_refs = account[6]["value"][1]["value"]
    assert len(before_refs) == len(after_refs) == 320 and len(account_refs) == 326
    for slot in [40, 94, 278]:
        assert before_refs[slot] == after_refs[slot]

    def category(name, kind, slot, key, table, record, image, visible):
        plan = next(plan for plan in plans if plan["name"] == name)
        definition = definitions[kind]
        if plan["dimension"] == "BucketHash":
            assert definition["bucketTypeHash"] == plan["value"]
        assert plan["layout"]["start"] <= slot < plan["layout"]["start"] + plan["layout"]["capacity"]
        fields = table[slot][0]["value"]
        assert all(field["present"] for field in fields)
        values = [field["value"] for field in fields]
        assert values[0] == kind and values[1] == int(key, 16) and values[2] == 0x80000001
        return {
            "case_id": plan["case_id"], "owner_pointer": plan["owner_pointer"],
            "dimension": plan["dimension"], "name": name, "value": plan["value"],
            "proposed_status": "verified-observational", "layout": plan["layout"],
            "definition": {key: definition.get(key) for key in ["rawBAPKind", "itemHash", "itemName", "itemTypeName", "bucketTypeHash"]},
            "native": {"record_frame": record["frame_order"], "slot": slot,
                       "runtime_key": key, "complete_five_reference_fields": values},
            "original": originals[image], "observed": visible,
            "limit": "Held category-to-native-slot and visible-category association; no isolated hash intervention or general item behavior claim.",
        }

    cases = [
        category("primary", 36375, 94, "60000019d4484597", before_refs, before_record,
                 "016-category-primary.png", "PRIMARY WEAPONS drawer; MARSHAL-A / Auto Rifle tooltip"),
        category("subclass", 33478, 40, "60000019d42416a9", before_refs, before_record,
                 "015-category-subclass.png", "SUBCLASS drawer; STRIKER / Titan Subclass tooltip"),
        category("quest", 38747, 278, "60000019d45798ec", before_refs, before_record,
                 "012-category-current.png", "QUESTS 2/32; RETRIEVE YOUR SHIP / Quest Step tooltip, incomplete"),
        category("consumable", 33482, 20, "6000001ad457b32f", after_refs, after_record,
                 "035-category-consumable-hover.png", "CONSUMABLES 1/20; HEAVY AMMO SYNTHESIS / Consumable tooltip; no use"),
        category("mission", 34377, 133, "6000001ad457b331", after_refs, after_record,
                 "036-category-mission-hover.png", "MISSION 1/10; WYVERN CASING tooltip; no progress claim"),
        category("bounty", 38439, 250, "6000001ad457b330", after_refs, after_record,
                 "039-category-bounty-tooltip.png", "BOUNTIES 1/16; TAKE THE WANTED / Taken Bounty tooltip with incomplete objective; no redemption"),
        category("general", 34372, 128, "6000001ad457b332", account_refs, account_record,
                 "046-category-vault-general-tooltip.png", "VAULTS GENERAL 1/72; WEAPON PARTS / Material tooltip, Take visible; no native transfer selected"),
    ]

    material = load(AUDIT / "equipment/eq-material-count-001-result.json")
    plan = next(plan for plan in plans if plan["name"] == "material")
    definition = definitions[34372]
    assert definition["bucketTypeHash"] == plan["value"]
    assert material["native_baseline"]["target_reference"]["0"] == 34372
    cases.append({"case_id": plan["case_id"], "owner_pointer": plan["owner_pointer"],
                  "dimension": plan["dimension"], "name": "material", "value": plan["value"],
                  "layout": plan["layout"], "proposed_status": "verified-observational",
                  "definition": {key: definition.get(key) for key in ["rawBAPKind", "itemHash", "itemName", "itemTypeName", "bucketTypeHash"]}, "native": material["native_baseline"],
                  "original": {"path": material["nas_snapshot"] + material["screenshots"][0]["path"],
                               "sha256": material["screenshots"][0]["sha256"]},
                  "observed": "MATERIALS 1/20; WEAPON PARTS / Material tooltip and stack2; original viewed",
                  "prior_acceptance": "root26 logical-count contract; this adds held material-category association only"})
    vault = load(AUDIT / "equipment/eq-vault-roundtrip-001-result.json")
    for name, action_name, slot, kind, image, image_hash in [
        ("weapons", "primary_store", 200, 36366, "841-vault-Khv-Take/002-wait.png", "baed235bc6b1ede2c7f10b272abaa24cfceadd45e6407743460a7643a9e25f8f"),
        ("armor", "chest_store", 20, 32968, "851-vault-Lightmail-Take-correct/002-wait.png", "c32cc7d52c4222f0d517536074eb70d9733e3b7ec1265a696a47efad6f178d39"),
    ]:
        plan = next(plan for plan in plans if plan["name"] == name)
        action = next(action for action in vault["actions"] if action["name"] == action_name)
        assert action["raw_kind"] == kind
        changes = action["table_changes"]["account_references"]
        assert changes[0]["path"] == f"/{slot}/0/0" and changes[0]["after"] == kind
        cases.append({"case_id": plan["case_id"], "owner_pointer": plan["owner_pointer"],
                      "dimension": plan["dimension"], "name": name, "value": plan["value"],
                      "layout": plan["layout"], "proposed_status": "verified-observational",
                      "definition": {key: definitions[kind].get(key) for key in ["rawBAPKind", "itemHash", "itemName", "itemTypeName", "bucketTypeHash"]}, "native": action,
                      "original": {"path": vault["evidence"]["NAS"] + "/client/" + image, "sha256": image_hash},
                      "observed": f"VAULTS {name.upper()} 1/108; exact item tooltip and Take visible; original viewed",
                      "prior_acceptance": "root130–134 exact native action/membership contract; this adds held VaultBucket category association only"})

    result = {
        "id": "ten-required-category-observations001", "status": "root_review_requested",
        "cases": cases, "native_records": records,
        "source_inputs": {str(path.relative_to(REPO)): digest(path.read_bytes()) for path in [items_path, REPO / "v2/internal/investment/import_buckets.json"]},
        "source_chain": ["BucketHashes / VaultBucketHash", "installed API item definition", "InventoryLayout", "stored selected/account references", "native ordinary category menu"],
        "trace_snapshot": {"path": str(trace.relative_to(REPO)), "bytes": trace.stat().st_size, "sha256": digest(trace.read_bytes())},
        "fixture_setup": "grants001.json: fixed four disclosed Store.GrantItem prerequisites; Weapon Parts moved by Store.APIMutate to General Vault; not earned and no native-transfer claim",
        "travel": "Unchanged known tower_vault.json guarded hop, ordinary movement/Square; categories001/vault-route002 onNAS passed. Initial missing journal-directory refusal was pre-write and retained separately.",
        "refresh": "SamePID61 title recovery after separately retained Change Character pony; fresh subject main connection3 with original account/character/level2/Light8",
        "remaining": ["artifact434908299: actual consumer/level gate prerequisite under source investigation", "temporary2422292810: slot209 auxiliary award/notice consumer prerequisite under source investigation"],
        "limits": ["No isolated category-hash causality", "No reward, bounty claim, consumable use, quest advancement or native General transfer claim", "No alias or other category promotion", "RuntimeItem bodies are not decoded here; no complete item-stat-body claim", "NPC/player render artifact remains separate"],
    }
    assert len(cases) == 10 and len({case["case_id"] for case in cases}) == 10
    output = OWN / "ten-category-review001.json"
    output.write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps({"path": str(output.relative_to(REPO)), "sha256": digest(output.read_bytes()), "cases": len(cases)}))


if __name__ == "__main__":
    main()
