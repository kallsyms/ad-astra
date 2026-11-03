#!/usr/bin/env python3
"""Join four accepted Python cache aliases to their original syntax namespaces."""

import ast
import hashlib
import json
from pathlib import Path


ROOT = Path("progress_logs/2026-10-26-visual-semantics")


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def main():
    groups_path = ROOT / "presentation/tool-supplement-reviewed-groups.json"
    groups = {row["id"]: row for row in json.loads(groups_path.read_text())}
    ledger = ROOT / "inventory/root-supplement-adjudications.jsonl"
    rows = [json.loads(line) for line in ledger.read_text().splitlines()]
    accepted = [row for row in rows if row.get("source_file") == "tools/rpcs3_vitals.py"
                and row["proposed_classification"] == "source_alias"]
    assert len(accepted) == 4
    source = Path("tools/rpcs3_vitals.py")
    nodes = {(node.lineno, node.col_offset + 1, node.id) for node in ast.walk(ast.parse(source.read_text()))
             if isinstance(node, ast.Name) and isinstance(node.ctx, ast.Store)}
    records = {}
    for review in accepted:
        assert review["review_status"] == "accepted-source-only" and review["reviewer"] == "root"
        assert sha(source) == review["source_sha256"][str(source)]
        for identifier in review["source_ids"]:
            group = groups[identifier]
            assert group["file"] == str(source) and group["kind"] == "binding"
            assert group["binding"] == "snapshot." + group["name"]
            records[identifier] = {**group, "source_file_sha256": sha(source), "source_review": review,
                                   "inventory_file": str(groups_path.relative_to(ROOT)),
                                   "policy": "Exact accepted source alias only; no visual status or authoritative-vitality claim."}
            for occurrence in group["source_occurrences"]:
                assert (occurrence["line"], occurrence["column"], group["name"]) in nodes
                records[occurrence["id"]] = {
                    "id": occurrence["id"], "namespace": "python-source-supplement",
                    "kind": "binding", "owner": "snapshot", "name": group["name"],
                    "location": {"file": str(source), "line": occurrence["line"], "column": occurrence["column"]},
                    "source_file_sha256": sha(source), "group_id": identifier,
                    "source_review": review, "inventory_file": str(groups_path.relative_to(ROOT)),
                    "policy": "Original syntax occurrence ID, independently checked against current AST and unchanged file hash; no Go declaration or visual result.",
                }
    assert len(records) == 8
    output = ROOT / "inventory/tool-source-reference-index.json"
    output.write_text(json.dumps({"records": records, "groups": str(groups_path.relative_to(ROOT)),
                                  "groups_sha256": sha(groups_path), "root_ledger_sha256": sha(ledger),
                                  "visual_status_change": False}, indent=2) + "\n")
    print(json.dumps({"records": len(records), "visual_status_change": False}))


if __name__ == "__main__":
    main()
