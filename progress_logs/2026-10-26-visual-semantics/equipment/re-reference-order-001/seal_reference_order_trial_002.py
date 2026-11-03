#!/usr/bin/env python3
"""Build the compact original-evidence review bundle after owned restoration."""

import hashlib
import json
import shutil
from pathlib import Path


ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/equipment")
CASE = ROOT / "evidence/cases/eq-reference-item-order-002"
PRIOR = ROOT / "evidence/cases/eq-reference-item-order-001"
OUT = CASE / "review-bundle"


def copy_new(source, target):
    target.parent.mkdir(parents=True, exist_ok=True)
    with target.open("xb") as stream:
        stream.write(source.read_bytes())
    shutil.copystat(source, target)


def copy_phase(source, target):
    for path in source.rglob("*"):
        if not path.is_file():
            continue
        relative = path.relative_to(source)
        if "traces" in relative.parts or path.suffix in (".sqlite", ".yml"):
            continue
        allowed = path.suffix in (".json", ".png", ".sh") or path.name in (
            "decrypted_bap.frozen.jsonl", "stop-tool-receipt.txt")
        if allowed:
            copy_new(path, target / relative)


def main():
    restoration = json.loads((CASE / "restoration-receipt.json").read_text())
    if restoration["last_phase"] != "A2" or any(value["Running"] for value in restoration["containers"].values()):
        raise RuntimeError("all phases must close and owned setup must be restored")
    OUT.mkdir()
    for name in ("setup-receipt.json", "restoration-receipt.json", "independent-order-evidence.json",
                 "background-publication-qualification.json", "result.json"):
        copy_new(CASE / name, OUT / name)
    for phase in ("A", "B", "A2"):
        folder = CASE / ("phase-" + phase)
        closure = json.loads((folder / "closure.json").read_text())
        if not closure["native_reference_qualified"] or not closure["qualified_pair_readable"]:
            raise RuntimeError("actual phase gates must qualify before packaging")
        copy_phase(folder, OUT / ("phase-" + phase))
    initial = OUT / "initial-unqualified-001"
    for name in ("setup-result.json", "setup-receipt.json", "restoration-receipt.json"):
        copy_new(PRIOR / name, initial / name)
    copy_phase(PRIOR / "phase-A", initial / "phase-A")
    setup = json.loads((PRIOR / "setup-receipt.json").read_text())
    unused = {}
    for phase in ("B", "A2"):
        folder = PRIOR / ("phase-" + phase)
        actual = hashlib.sha256((folder / "server.sqlite").read_bytes()).hexdigest()
        if actual != setup["phases"][phase]["database_sha256"] or (folder / "activation-receipt.json").exists() or (folder / "traces").exists():
            raise RuntimeError("initial unused phase was activated or changed")
        unused[phase] = {"database_sha256": actual, "never_activated": True}
    (initial / "unused-phase-hashes.json").write_text(json.dumps(unused, indent=2) + "\n")
    for folder in (ROOT / "evidence/client").iterdir():
        if not folder.is_dir():
            continue
        initial_action = "-order-A-" in folder.name
        recovery_action = "-order2-" in folder.name
        if not initial_action and not recovery_action:
            continue
        destination = initial / "client" / folder.name if initial_action else OUT / "client" / folder.name
        for path in folder.iterdir():
            if path.is_file() and path.suffix in (".json", ".png"):
                copy_new(path, destination / path.name)
    for path in (ROOT / "evidence/reference-order-review-source-002").iterdir():
        if path.is_file():
            copy_new(path, OUT / "source" / path.name)
    files = [{"path": str(path.relative_to(OUT)), "bytes": path.stat().st_size,
              "sha256": hashlib.sha256(path.read_bytes()).hexdigest()}
             for path in sorted(OUT.rglob("*")) if path.is_file()]
    manifest = {"case_id": "eq-reference-item-order-002", "files": files, "file_count": len(files),
                "total_bytes": sum(row["bytes"] for row in files),
                "original_png_count": sum(row["path"].endswith(".png") for row in files),
                "excluded": "Databases, credentials/profile state, serving/game/emulator binaries, full runtime logs and SQLite sidecars remain private on the owned host. No local media is written."}
    (OUT / "manifest.json").write_text(json.dumps(manifest, indent=2) + "\n")
    print(json.dumps({key: value for key, value in manifest.items() if key != "files"}, indent=2))


if __name__ == "__main__":
    main()
