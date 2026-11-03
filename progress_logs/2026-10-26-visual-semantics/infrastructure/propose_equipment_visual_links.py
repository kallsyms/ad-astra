#!/usr/bin/env python3
"""Associate named equipment visual inputs with their real native writers."""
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
    visual_file = "v2/internal/investment/api_items.go"
    provider_file = "v2/internal/identity/client.go"
    pattern = "equipment::sym_d5e36cea6038c1c93e440a7a"
    arrangement = "equipment::sym_a9644bc9023f9397f446d986"
    channel = "equipment::sym_641f471225a8d6e8d370a0e0"
    color = "equipment::sym_bea630da444096034d651957"
    specs = [
        (visual_file, "ItemVisualDefinition", "DefaultDyes", "lane", [channel, color],
         "Definition defaults seed the resolved channel/palette map. This is the first composition source for the same final native dye pairs, not another native array. Keep the default/fallback role as a separate policy witness; no field-wide visual pass is inferred.",
         ["v2/internal/bap/equipment_dyes.go:13-33"]),
        (visual_file, "ItemVisualDefinition", "CustomDyes", "lane", [channel, color],
         "Custom dyes are read from the currently equipped shader owned by the same character; they replace only channels already present in the item's defaults. Preserve that shader ownership/existing-channel predicate and later override precedence; the final native pairs use the shared writer.",
         ["v2/internal/bap/equipment_dyes.go:15-27,34-42"]),
        (visual_file, "ItemVisualDefinition", "LockedDyes", "lane", [channel, color],
         "Locked definition dyes apply after shader and instance overrides with onlyExisting=false, so they replace existing colors and may add a mapped channel. It is a real final-precedence policy, not merely another spelling for DefaultDyes. Native locked-palette precedence remains unverified.",
         ["v2/internal/bap/equipment_dyes.go:43-49"]),
        (visual_file, "ItemVisualDefinition", "WeaponPattern", "lane", [pattern],
         "Ordinary definitions feed equipmentRecord.pattern directly; that record writes the same biased16-bit field in roster and gameplay bodies. The independently mapped installed Ghost cases override this value and enforce a separate142-entry namespace; public-manifest Ghost indices are not universally equivalent.",
         ["v2/internal/bap/equipment_record.go:23-35,45-49", "v2/internal/bap/roster_equipment.go:25-32", "v2/internal/investment/installed_ghost_patterns.go:3-34"]),
        (visual_file, "ItemVisualDefinition", "ArtArrangement", "lane", [arrangement],
         "Scalar fallback returned only after ArrangementForClass finds neither an exact class-hash entry nor a class-zero entry. The chosen value feeds equipmentRecord.arrangement and its common native writer. Keep fallback versus class-specific selection and each distinct publication route as obligations.",
         ["v2/internal/investment/api_items.go:52-65", "v2/internal/bap/equipment_record.go:25,45-49"]),
        (visual_file, "ItemVisualDefinition", "Arrangements", "supporting-container", [arrangement],
         "Typed ItemArtArrangement rows searched for exact class, then class-zero fallback, before ArtArrangement scalar fallback. The vector is supporting structure; the Index native selector and ClassHash/fallback policy remain required, not certified by excluding a container.",
         ["v2/internal/investment/api_items.go:47-65"]),
        (visual_file, "DefinitionDye", "ChannelHash", "lane", [channel],
         "Definition channel hashes map through DyeChannelIndex to the native channel index. Unknown hashes are skipped in definition composition. This is a content-to-index mapping, not equality of hash and index; six native entry positions are not six new channel meanings.",
         ["v2/internal/bap/equipment_dyes.go:17-20", "v2/internal/investment/customization.go:18-29,46"]),
        (visual_file, "DefinitionDye", "DyeHash", "lane", [color],
         "Definition dye hashes map through CustomizationIndex(...,false) to palette indices; empty FNV maps to -1 and unknown definition hashes are skipped. Palette content identities remain separate; actual native color effect and precedence are still open.",
         ["v2/internal/bap/equipment_dyes.go:21-24", "v2/internal/investment/customization.go:32-44"]),
        (visual_file, "ItemArtArrangement", "ClassHash", "lane", [arrangement],
         "ClassHash selects the arrangement row using ParseClass(class).Hash(), with a separate class-zero fallback. It is a class/content selector for the native arrangement child, not a new visible hash scalar. Compatibility and class-specific rendered selection remain pending.",
         ["v2/internal/investment/api_items.go:52-65"]),
        (visual_file, "ItemArtArrangement", "Index", "lane", [arrangement],
         "The selected row's Index is returned without a numeric conversion to equipmentRecord.arrangement, then encoded as biased16. Exact-class and class-zero origins share this writer, while selection policy and route-specific visual delivery are not promoted.",
         ["v2/internal/investment/api_items.go:55-63", "v2/internal/bap/equipment_record.go:25,45-49"]),
        (provider_file, "Dye", "ChannelHash", "lane", [channel],
         "Provider dye channel hashes use the same DyeChannelIndex mapping before being persisted as db.ItemDye.Channel. Unlike definition composition, import rejects unknown or duplicate channels and more than six entries. Preserve that ingress validation; do not duplicate the native channel control solely for the DTO spelling.",
         ["v2/internal/db/import_dyes.go:10-26", "v2/internal/bap/equipment_dyes.go:43-45"]),
        (provider_file, "Dye", "DyeHash", "lane", [color],
         "Provider dye hashes use CustomizationIndex(...,false), then persist as db.ItemDye.Color and join the same final native dye pairs. Unknown imported colors are rejected instead of silently skipped. Import materialization and its validation remain distinct from visible palette meaning.",
         ["v2/internal/db/import_dyes.go:17-25", "v2/internal/bap/equipment_dyes.go:43-45"]),
    ]
    files = [visual_file, provider_file, "v2/internal/bap/equipment_record.go",
             "v2/internal/bap/equipment_dyes.go", "v2/internal/bap/roster_equipment.go",
             "v2/internal/bap/equipment_projection.go", "v2/internal/db/import_dyes.go",
             "v2/internal/investment/customization.go", "v2/internal/investment/installed_ghost_patterns.go"]
    hashes = {file: hashlib.sha256(Path(file).read_bytes()).hexdigest() for file in files}
    frozen = {row["path"]: row["sha256"] for row in json.loads((inventory / "go-file-coverage.json").read_text())}
    assert all(frozen[file] == digest for file, digest in hashes.items())
    destination = inventory / "case-definition-gaps/infrastructure-proposed-links.jsonl"
    existing = [json.loads(line) for line in destination.read_text().splitlines()]
    previous = {row["source_id"]: row for row in existing}
    rows = []
    for file, owner, name, classification, case_ids, reason, evidence in specs:
        symbol = sources[(file, owner, name)]
        row = {
            "proposal_id": "infra-equipment-source-" + symbol["id"].removeprefix("sym_"),
            "source_id": symbol["id"], "location": symbol["location"], "symbol": owner + "." + name,
            "proposed_classification": classification, "proposal_kind": "exact-visual-producer-to-native-child",
            "semantic_case_ids": case_ids, "reason": reason, "source_evidence": evidence + [
                "v2/internal/bap/roster_equipment.go:49-57 roster uses equipmentRecordForItem then common write",
                "v2/internal/bap/equipment_projection.go:188-231 gameplay uses the same record builder/write",
                "v2/internal/bap/roster_equipment.go:63-81 six biased channel/palette pairs"],
            "source_sha256": hashes, "review_status": "pending-root-or-owner-acceptance",
            "evidence_kind": "source-review-only", "dynamic_status": None, "batch": 11,
            "limits": ["No native visual promotion or consumer-route completion.",
                       "Composition/selection policies are not equivalent merely because their results share a serializer.",
                       "Content hashes and pattern/palette entries remain separately inventoried; representative compatible assets qualify selectors."],
        }
        if symbol["id"] in previous:
            assert previous[symbol["id"]] == row, "refuse to rewrite an older proposal"
        else:
            rows.append(row)
    with destination.open("a") as stream:
        for row in rows:
            stream.write(json.dumps(row, separators=(",", ":")) + "\n")
    all_rows = existing + rows
    accepted = {row.get("proposal_id") for row in map(json.loads, (inventory / "root-scope-adjudications.jsonl").read_text().splitlines())}
    batch_rows = [row for row in all_rows if row.get("batch") == 11]
    summary = {"generated_utc": datetime.datetime.now(datetime.timezone.utc).isoformat(),
               "proposed_source_ids": len(all_rows), "accepted_source_ids": sum(row["proposal_id"] in accepted for row in all_rows),
               "pending_source_ids": sum(row["proposal_id"] not in accepted for row in all_rows),
               "latest_batch": 11, "latest_batch_source_ids": len(batch_rows),
               "line_start": len(all_rows) - len(batch_rows) + 1, "line_end": len(all_rows),
               "latest_batch_classifications": dict(collections.Counter(row["proposed_classification"] for row in batch_rows)),
               "scope": "Actual shared visual writers, explicit hash/index mappings, class fallback and ordered dye composition; policies remain separate."}
    (destination.parent / "infrastructure-proposed-links-summary.json").write_text(json.dumps(summary, indent=2) + "\n")
    print(json.dumps(summary))


if __name__ == "__main__":
    main()
