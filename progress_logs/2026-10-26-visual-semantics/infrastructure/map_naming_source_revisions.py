#!/usr/bin/env python3
"""Associate exact declaration revisions after reviewed name-only source changes."""

import collections
import hashlib
import json
from pathlib import Path
import subprocess


ROOT = Path("progress_logs/2026-10-26-visual-semantics")
REMOTE = "/mnt/srv/tmp/d1-visual-semantics-20261026/infrastructure/spawn-group-naming-check-001"


def sha(data):
    return hashlib.sha256(data).hexdigest()


def read_remote(name):
    return subprocess.check_output(["ssh", "-o", "BatchMode=yes", "epyc2", "cat", REMOTE + "/" + name])


def main():
    data = read_remote("current-ast/go-symbols.jsonl")
    current = [json.loads(line) for line in data.splitlines()]
    receipt_bytes = read_remote("receipt.json")
    receipt = json.loads(receipt_bytes)
    assert receipt["status"] == "passed" and receipt["source_unchanged_during_checks"]
    old = [json.loads(line) for line in (ROOT / "inventory/go-symbols.jsonl").read_text().splitlines()]
    rename = json.loads((ROOT / "environment/spawn-group-rename-files.json").read_text())
    files = {row["path"] for row in rename["files"] if row["path"].endswith(".go")}
    for row in receipt["overlay"]["files"]:
        if row["path"] in files or row["path"] == "v2/internal/investment/character.go":
            assert sha(Path(row["path"]).read_bytes()) == row["sha256"]

    def key(row):
        values = []
        for name in ("kind", "owner", "name", "type", "expression", "value", "embedded", "alias", "tag"):
            value = row.get(name, False if name in {"embedded", "alias"} else "")
            if isinstance(value, str):
                value = value.replace("SpawnPointName", "SpawnGroupName")
                if name == "tag" and row["name"] in {"SpawnPointName", "SpawnGroupName"}:
                    assert value in {"", '`json:"SpawnGroupName"`'}
                    value = "legacy-default-json-name-preserved"
            values.append(value)
        return row["location"]["file"], tuple(values)

    by_key = collections.defaultdict(list)
    for row in current:
        by_key[key(row)].append(row)
    mapping, unchanged, unmatched, member_container_matches = [], [], [], []
    for row in old:
        if row["location"]["file"] not in files:
            continue
        matches = by_key[key(row)]
        if not matches and row["kind"] == "type_definition" and row["type"].startswith("struct {"):
            candidates = [item for item in current if item["location"]["file"] == row["location"]["file"]
                          and item["kind"] == row["kind"] and item["name"] == row["name"]]
            old_members = [key(item) for item in old if item["location"]["file"] == row["location"]["file"]
                           and item["kind"] == "struct_field" and item["owner"] == row["name"]]
            new_members = [key(item) for item in current if item["location"]["file"] == row["location"]["file"]
                           and item["kind"] == "struct_field" and item["owner"] == row["name"]]
            if len(candidates) == 1 and old_members and old_members == new_members:
                matches = candidates
                member_container_matches.append({"old_id": row["id"], "new_id": candidates[0]["id"],
                                                 "ordered_members_compared": len(old_members),
                                                 "reason": "Exact ordered member identities/types after reviewed rename and preserved JSON-key normalization; struct text also contains reviewed comments/tags."})
        if len(matches) != 1:
            unmatched.append({"old_id": row["id"], "location": row["location"], "kind": row["kind"],
                              "owner": row["owner"], "name": row["name"], "matches": len(matches)})
            continue
        match = matches[0]
        if row["id"] == match["id"]:
            unchanged.append(row["id"])
            continue
        mapping.append({"old_id": row["id"], "new_id": match["id"], "old_name": row["name"],
                        "new_name": match["name"], "kind": row["kind"], "owner": row["owner"],
                        "old_location": row["location"], "new_location": match["location"],
                        "value": row.get("value"),
                        "change": "Reviewed SpawnGroupName spelling or comment/format location shift; declaration identity/type/value retained and default JSON key preserved."})
    document = {
        "method": "Same Go AST collector and stable-ID algorithm as frozen census. Exact file/kind/owner/name/type/expression/value/embedded/alias/tag matching after only reviewed SpawnPointName-to-SpawnGroupName normalization and explicit preserved legacy JSON tags. Struct containers with changed comment/tag text additionally require exact ordered normalized member identities/types. Ambiguous/unmatched declarations remain separate.",
        "source": "environment/spawn-group-rename.patch", "patch_sha256": receipt["overlay"]["rename_patch_sha256"],
        "frozen_source_digest": receipt["overlay"]["baseline_digest"],
        "current_ast": "epyc2:" + REMOTE + "/current-ast/go-symbols.jsonl", "current_ast_sha256": sha(data),
        "check_receipt": "epyc2:" + REMOTE + "/receipt.json", "check_receipt_sha256": sha(receipt_bytes),
        "source_files": rename["files"], "source_id_mapping": mapping,
        "unchanged_ids": unchanged, "unmatched_old_ids": unmatched,
        "member_qualified_container_associations": member_container_matches,
        "policy": "Source revision provenance only. Frozen census, historical case IDs, accepted native scope and all child obligations stay unchanged.",
    }
    (ROOT / "environment/spawn-group-source-revision-provenance.json").write_text(json.dumps(document, indent=2) + "\n")
    frozen = next(row for row in old if row["id"] == "sym_a1eebf44e56dd71aed024155")
    candidates = [row for row in current if row["location"]["file"] == frozen["location"]["file"]
                  and row["name"] == "HelmetOffInNonCombat" and row["kind"] == frozen["kind"]]
    assert len(candidates) == 1
    target = candidates[0]
    assert target["owner"] == frozen["owner"] and target["type"] == frozen["type"]
    assert target["expression"] == frozen["expression"] and target["value"] == frozen["value"] == "1"
    helmet = {"source": "identity/helmet-rename-provenance.json", "current_ast": document["current_ast"],
              "current_ast_sha256": sha(data), "method": "Exact original/current AST constant identity, type, expression and value; approved neutral name revision.",
              "source_id_mapping": [{"old_id": frozen["id"], "new_id": target["id"],
                                     "old_name": frozen["name"], "new_name": target["name"],
                                     "kind": frozen["kind"], "old_location": frozen["location"],
                                     "new_location": target["location"], "value": "1"}],
              "policy": document["policy"]}
    (ROOT / "identity/helmet-source-revision-provenance.json").write_text(json.dumps(helmet, indent=2) + "\n")
    compact = {key: value for key, value in receipt.items() if key != "overlay"}
    compact["overlay"] = {"current_go_file_count": len(receipt["overlay"]["files"]),
                          "baseline_digest": receipt["overlay"]["baseline_digest"],
                          "rename_patch_sha256": receipt["overlay"]["rename_patch_sha256"]}
    compact.update(full_receipt="epyc2:" + REMOTE + "/receipt.json", full_receipt_sha256=sha(receipt_bytes),
                   preparation_limits=["Initial remote Python argument quoting failed before overlay transfer; baseline was reverified before resuming.",
                                       "Rename manifest includes one docs path; only34 Go files are compiled and scanned. That path was hash-checked locally and omitted from the Go overlay."],
                   current_ast=document["current_ast"], current_ast_sha256=sha(data))
    (ROOT / "infrastructure/spawn-group-naming-check-receipt.json").write_text(json.dumps(compact, indent=2) + "\n")
    print(json.dumps({"environment_changed_ids": len(mapping), "unchanged_ids": len(unchanged),
                      "unmatched_old_ids": unmatched, "helmet_mapping": helmet["source_id_mapping"]}))


if __name__ == "__main__":
    main()
