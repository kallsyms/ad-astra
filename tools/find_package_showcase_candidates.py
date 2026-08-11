#!/usr/bin/env python3
"""Find runtime-active D1 item/quest definitions worth manual showcase review.

This joins the final public DestinyInventoryItemDefinition table to the active
1.24 investment-manager kind table (0x80a5f241).  The labels emitted here are
deliberately descriptive, not release-status claims: an active row named
"Template" or carrying a PLACEHOLDER description is interesting evidence, but
does not by itself prove that players could never obtain it.
"""

from __future__ import annotations

import argparse
import json
import sqlite3
import struct
from pathlib import Path
from typing import Any


KIND_TABLE_HEADER_SIZE = 0x20
KIND_TABLE_ENTRY_SIZE = 12


def parse_active_kind_table(path: Path) -> list[dict[str, int]]:
    data = path.read_bytes()
    if len(data) < KIND_TABLE_HEADER_SIZE:
        raise ValueError(f"{path}: active kind table is shorter than its header")
    count = struct.unpack_from(">I", data, 4)[0]
    required = KIND_TABLE_HEADER_SIZE + count * KIND_TABLE_ENTRY_SIZE
    if len(data) < required:
        raise ValueError(
            f"{path}: count {count} requires {required} bytes, found {len(data)}"
        )

    rows: list[dict[str, int]] = []
    for decoded_index in range(count):
        offset = KIND_TABLE_HEADER_SIZE + decoded_index * KIND_TABLE_ENTRY_SIZE
        public_hash, reserved, definition_tag = struct.unpack_from(">III", data, offset)
        rows.append(
            {
                "decoded_index": decoded_index,
                "raw_bap_kind": decoded_index | 0x8000,
                "public_hash": public_hash,
                "reserved": reserved,
                "definition_tag": definition_tag,
            }
        )
    return rows


def load_inventory_definitions(path: Path) -> dict[int, dict[str, Any]]:
    connection = sqlite3.connect(f"file:{path}?mode=ro", uri=True)
    try:
        rows = connection.execute("SELECT id, json FROM DestinyInventoryItemDefinition")
        definitions: dict[int, dict[str, Any]] = {}
        for signed_id, raw_json in rows:
            public_hash = int(signed_id) & 0xFFFFFFFF
            parsed = json.loads(raw_json)
            definitions[public_hash] = parsed
        return definitions
    finally:
        connection.close()


def candidate_reasons(definition: dict[str, Any]) -> list[str]:
    name = str(definition.get("itemName") or "").strip()
    description = str(definition.get("itemDescription") or "").strip()
    reasons: list[str] = []
    if name.casefold() == "bank test" and description.casefold() == "this is just a test":
        reasons.append("explicit_internal_test")
    if description == "PLACEHOLDER":
        reasons.append("placeholder_description")
    if name.casefold().endswith("template"):
        reasons.append("template_name")
    return reasons


def make_report(
    kind_rows: list[dict[str, int]], definitions: dict[int, dict[str, Any]]
) -> dict[str, Any]:
    candidates: list[dict[str, Any]] = []
    manifest_missing: list[dict[str, Any]] = []
    joined_count = 0
    classified_count = 0

    for row in kind_rows:
        definition = definitions.get(row["public_hash"])
        identity = {
            "public_hash": f"0x{row['public_hash']:08x}",
            "raw_bap_kind": f"0x{row['raw_bap_kind']:04x}",
            "definition_tag": f"0x{row['definition_tag']:08x}",
        }
        if definition is None:
            manifest_missing.append(identity)
            continue
        joined_count += 1
        if str(definition.get("itemName") or "").strip() == "Classified":
            classified_count += 1
        reasons = candidate_reasons(definition)
        if not reasons:
            continue
        candidates.append(
            {
                **identity,
                "name": definition.get("itemName") or "",
                "description": definition.get("itemDescription") or "",
                "item_type": definition.get("itemTypeName") or "",
                "tier": definition.get("tierTypeName") or "",
                "bucket_hash": definition.get("bucketTypeHash"),
                "reasons": reasons,
            }
        )

    return {
        "authority": {
            "kind_table": "active investment manager table 0x80a5f241",
            "release_status_caveat": (
                "Candidate labels are package facts, not proof that content was unreleased."
            ),
        },
        "counts": {
            "active_kind_rows": len(kind_rows),
            "joined_final_manifest": joined_count,
            "active_missing_final_manifest": len(manifest_missing),
            "active_named_classified": classified_count,
            "review_candidates": len(candidates),
        },
        "candidates": candidates,
        "active_missing_final_manifest": manifest_missing,
    }


def print_human(report: dict[str, Any]) -> None:
    counts = report["counts"]
    for key, value in counts.items():
        print(f"{key}={value}")
    print("release_status_caveat=" + report["authority"]["release_status_caveat"])

    print("\nreview candidates:")
    for row in report["candidates"]:
        reasons = ",".join(row["reasons"])
        print(
            f"  {row['raw_bap_kind']} {row['public_hash']} {row['definition_tag']} "
            f"[{reasons}] {row['name']!r} type={row['item_type']!r} "
            f"description={row['description']!r}"
        )

    print("\nactive definitions missing from the final public manifest:")
    for row in report["active_missing_final_manifest"]:
        print(
            f"  {row['raw_bap_kind']} {row['public_hash']} {row['definition_tag']}"
        )


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--manifest", type=Path, required=True)
    parser.add_argument("--kind-table-row", type=Path, required=True)
    parser.add_argument("--json", action="store_true", help="emit the complete report as JSON")
    args = parser.parse_args()

    report = make_report(
        parse_active_kind_table(args.kind_table_row),
        load_inventory_definitions(args.manifest),
    )
    if args.json:
        print(json.dumps(report, indent=2, sort_keys=True))
    else:
        print_human(report)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
