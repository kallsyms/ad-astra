#!/usr/bin/env python3
"""Prepare a compact review bundle after exact owned baseline restoration."""

import hashlib
import json
import shutil
from pathlib import Path


ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/equipment")
CASE = ROOT / "evidence/cases/eq-native-dye-channel-roster-002"
OUT = CASE / "review-bundle"


def copy_new(source, destination):
    destination.parent.mkdir(parents=True, exist_ok=True)
    with destination.open("xb") as stream:
        stream.write(source.read_bytes())
    shutil.copystat(source, destination)


def main():
    restoration = json.loads((CASE / "restoration-receipt.json").read_text())
    if not restoration["candidate_request_and_journal_removed_after_sealing"]:
        raise RuntimeError("private request and journal were not removed")
    if any(value["Running"] for value in restoration["containers"].values()):
        raise RuntimeError("owned containers must be stopped")
    OUT.mkdir()
    for name in ("setup-receipt.json", "private-request.closed.json", "private-journal.closed.jsonl",
                 "restoration-receipt.json", "native-independent-evidence.json", "result.json"):
        copy_new(CASE / name, OUT / name)
    phase_names = ("A", "B", "A2")
    for phase in phase_names:
        folder = CASE / ("phase-" + phase)
        closure = json.loads((folder / "closure.json").read_text())
        if not closure["native_response_qualified"]:
            raise RuntimeError("phase response is not qualified")
        for source in folder.rglob("*"):
            if not source.is_file():
                continue
            relative = source.relative_to(folder)
            if "traces" in relative.parts or source.suffix in (".sqlite", ".yml"):
                continue
            allowed = source.suffix in (".json", ".png", ".sh") or source.name in (
                "decrypted_bap.frozen.jsonl", "fixture-journal.closed-prefix.jsonl", "stop-tool-receipt.txt")
            if allowed:
                copy_new(source, OUT / ("phase-" + phase) / relative)
    for label in ("912-channel2-A-title-cross", "913-channel2-A-not-now", "914-channel2-A-Titan-hover",
                  "915-channel2-B-title-cross", "916-channel2-B-not-now", "917-channel2-B-Titan-hover",
                  "918-channel2-A2-title-cross", "919-channel2-A2-not-now", "920-channel2-A2-Titan-hover"):
        source = ROOT / "evidence/client" / label
        for path in source.iterdir():
            if path.is_file() and path.suffix in (".json", ".png"):
                copy_new(path, OUT / "client" / label / path.name)
    source = ROOT / "evidence/channel-roster-white-review-source-002"
    for path in source.iterdir():
        if path.is_file():
            copy_new(path, OUT / "source" / path.name)
    files = [{"path": str(path.relative_to(OUT)), "bytes": path.stat().st_size,
              "sha256": hashlib.sha256(path.read_bytes()).hexdigest()}
             for path in sorted(OUT.rglob("*")) if path.is_file()]
    manifest = {"case_id": "eq-native-dye-channel-roster-002", "files": files,
                "file_count": len(files), "total_bytes": sum(row["bytes"] for row in files),
                "original_png_count": sum(row["path"].endswith(".png") for row in files),
                "excluded": "SQLite databases, credentials/profiles, serving/game/emulator binaries and full native/server logs remain private on the owned host. Native configuration excerpts, hashes and original decoded game traces are included."}
    (OUT / "manifest.json").write_text(json.dumps(manifest, indent=2) + "\n")
    print(json.dumps({key: value for key, value in manifest.items() if key != "files"}, indent=2))


if __name__ == "__main__":
    main()
