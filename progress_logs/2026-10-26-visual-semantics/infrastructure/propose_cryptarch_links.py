#!/usr/bin/env python3
"""Record exact Cryptarch JSON readers and their separate policy boundaries."""
import collections
import datetime
import hashlib
import json
from pathlib import Path


ROOT = Path("progress_logs/2026-10-26-visual-semantics")
JSON_FILE = "v2/internal/investment/cryptarch_policy.json"
GO_FILE = "v2/internal/investment/cryptarch.go"


def main():
    inventory = ROOT / "inventory"
    symbols = [json.loads(line) for line in (inventory / "go-symbols.jsonl").read_text().splitlines()]
    fields = {(row.get("owner"), row["name"]): row for row in symbols if row["location"]["file"] == GO_FILE}
    identifiers = {
        "/policy": "sym_3c1b165cebdbc5b112a65242",
        "/vendorRows": "sym_efa459453c587d3172b27558",
        "/vendorRows/[*]/vendor": "sym_69965a7345b00f135aadfbaa",
        "/vendorRows/[*]/hash": "sym_72b695c68e1096f1d978b26e",
        "/vendorRows/[*]/tag": "sym_cdac771b164e8c0a8ad60de2",
        "/vendorRows/[*]/sha256": "sym_640369467f1eabff32da5474",
        "/sales": "sym_9f4eca9f647ece51c76792c7",
        "/sales/[*]/vendor": "sym_7f9a5693b04b05cfbf0c72db",
        "/sales/[*]/sale": "sym_f4d69b50300a606cb961149a",
        "/sales/[*]/costKind": "sym_de8797969bc37990e4da1fe0",
        "/sales/[*]/rewardProxyKind": "sym_f507ca561609091956f746b2",
        "/pool": "sym_872cec9ac0cd0ecb96a6cda4",
        "/pool/[*]/kind": "sym_f7a9a8c1253b5816aa7f4856",
        "/pool/[*]/hash": "sym_5e37493b2e6c17572222826d",
        "/pool/[*]/name": "sym_5705a2e7610cdfda2611236a",
        "/pool/[*]/sources": "sym_1cc28acf41cdca5f1b3e4928",
        "/pool/[*]/policy": "sym_5dc7e5e1fcd03cb4f48caa71",
    }
    reviewed = [JSON_FILE, GO_FILE, "v2/internal/db/vendor_purchases.go",
                "v2/internal/bap/vendor_purchase.go", "v2/internal/investment/heroic_strike_rewards.go"]
    hashes = {file: hashlib.sha256(Path(file).read_bytes()).hexdigest() for file in reviewed}
    frozen = {row["path"]: row["sha256"] for row in json.loads((inventory / "go-file-coverage.json").read_text())}
    assert all(frozen[file] == digest for file, digest in hashes.items() if file.endswith(".go"))
    data = json.loads(Path(JSON_FILE).read_text())
    assert set(data) == {"policy", "vendorRows", "sales", "pool"}
    assert {key for row in data["sales"] for key in row} == {"vendor", "sale", "costKind", "rewardProxyKind"}
    assert {key for row in data["pool"] for key in row} == {"kind", "hash", "name", "sources", "policy"}
    source_evidence = [GO_FILE + ":13-38 exact typed JSON schema and standard Unmarshal (unknown keys ignored)",
                       GO_FILE + ":41-46 exact vendor/sale lookup",
                       GO_FILE + ":54-75 class/rarity/bucket-qualified deterministic reward selection",
                       "v2/internal/db/vendor_purchases.go:82-90 owned unlocked single engram selection",
                       "v2/internal/db/vendor_purchases.go:94-121 atomic consume and ordinary backpack grant",
                       "v2/internal/bap/vendor_purchase.go:58-74 current-state publication and exact consumed-key tombstone"]
    policy_limit = "Preservation policy is not a recovered retail roll table. Stable consumed-key variation, eligibility, capacity, atomicity and native consume/grant delivery remain open, separate from shared item field meanings. No per-catalog-row trial is implied."
    specs = [
        ("export-provenance", [key for key in identifiers if key == "/policy" or key.startswith("/vendorRows")],
         "nonvisual_export_metadata", [], [],
         "Root policy label and vendorRows provenance are absent from cryptarchPolicyData. Runtime decoding reads only Sales/Pool; these keys are retained export/source metadata, not runtime version validation or native vendor fields."),
        ("pool-provenance", ["/pool/[*]/name", "/pool/[*]/sources", "/pool/[*]/policy"],
         "nonvisual_export_metadata", [], [],
         "cryptarchPoolItem decodes Kind/Hash only. Its JSON name/sources/policy annotations do not supply native tooltip text or an executable per-entry policy."),
        ("sale-container", ["/sales"], "supporting_container", [("cryptarchPolicyData", "Sales")], [],
         "Repeated typed CryptarchSale rows consumed by the exact vendor/sale lookup and Heroic-strike source consistency check. Child ordinals, cost selector and actual reward-selection policy remain separate."),
        ("pool-container", ["/pool"], "supporting_container", [("cryptarchPolicyData", "Pool")], [],
         "Repeated typed candidate definitions passed to the same rarity/bucket/class filter and consumed-key hash selection. Each content candidate is not another native wire field."),
        ("vendor-ordinal", ["/sales/[*]/vendor"], "source_alias", [("CryptarchSale", "Vendor")],
         ["equipment::sym_b91fa87ba7883555edf1fd8b"],
         "Exact JSON tag fills CryptarchSale.Vendor; CryptarchSaleByIndex compares it to the signed native request vendor ordinal. It is not a public vendor hash or the vendorRows annotation."),
        ("sale-ordinal", ["/sales/[*]/sale"], "source_alias", [("CryptarchSale", "Sale")],
         ["equipment::sym_129cd493293bf18737f904cc"],
         "Exact JSON tag fills CryptarchSale.Sale; CryptarchSaleByIndex compares it to the signed native request sale ordinal. Keep actual vendor purchase policy/native path qualification."),
        ("cost-selector", ["/sales/[*]/costKind"], "source_alias", [("CryptarchSale", "CostKind")],
         ["equipment::sym_967cbcf7243300f96c253c11"],
         "Exact typed CostKind selects the consumed API item definition and the owned/unlocked one-item SQL match; its rarity/bucket constrain reward candidates. It is a policy content selector, not the granted equipment or loot proxy."),
        ("unused-reward-proxy", ["/sales/[*]/rewardProxyKind"], "nonvisual_export_metadata", [("CryptarchSale", "RewardProxyKind")], [],
         "This key is decoded into the typed RewardProxyKind but no production identifier read consumes that member. CryptarchReward grants the separately selected ordinary Pool definition. Preserve the package-proxy provenance without inventing a granted-item or native publication control."),
        ("pool-kind", ["/pool/[*]/kind"], "go_source_alias_semantic_case_pending", [("cryptarchPoolItem", "Kind")], [],
         "Exact typed entry.Kind selects APIItemByRawKind before class/rarity/bucket eligibility and stable selection. Shared API/native item-kind identity is a child association; candidate-selection policy remains unqualified."),
        ("pool-hash", ["/pool/[*]/hash"], "go_source_alias_semantic_case_pending", [("cryptarchPoolItem", "Hash")], [],
         "Exact typed entry.Hash must equal the definition's Hash before it can enter the reward pool. It validates content identity, not a second native tooltip string or independent native hash publication."),
    ]
    destination = inventory / "supplement-scope-proposals.jsonl"
    existing = [json.loads(line) for line in destination.read_text().splitlines()]
    previous = {row["proposal_id"]: row for row in existing}
    proposals = []
    for label, pointers, classification, bindings, cases, reason in specs:
        row = {
            "proposal_id": "infra-supplement-cryptarch-" + label, "namespace": "json_property_pattern",
            "source_ids": [identifiers[pointer] for pointer in pointers], "source_file": None,
            "source_pointer_patterns": pointers, "proposed_classification": classification,
            "review_owner": "infrastructure", "reason": reason,
            "go_source_ids": [fields[binding]["id"] for binding in bindings], "semantic_case_ids": cases,
            "source_evidence": source_evidence, "source_sha256": hashes,
            "evidence_kind": "source-review-only", "dynamic_status": None,
            "review_status": "pending-root-or-owner-acceptance", "limits": [policy_limit, "No native visual promotion."],
            "batch": 5,
        }
        if row["proposal_id"] in previous:
            assert previous[row["proposal_id"]] == row
        else:
            proposals.append(row)
    with destination.open("a") as stream:
        for row in proposals:
            stream.write(json.dumps(row, separators=(",", ":")) + "\n")
    print(json.dumps({"source_families": len(specs), "exact_json_ids": len(identifiers),
                      "line_start": len(existing) + 1, "line_end": len(existing) + len(proposals),
                      "sales_content_rows": len(data["sales"]), "pool_content_rows": len(data["pool"])}))


if __name__ == "__main__":
    main()
