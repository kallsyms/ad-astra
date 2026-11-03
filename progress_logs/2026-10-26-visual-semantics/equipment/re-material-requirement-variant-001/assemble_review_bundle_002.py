#!/usr/bin/env python3
"""Copy closed, non-secret review evidence into a new task-owned bundle."""

import hashlib
import json
import shutil
from pathlib import Path


ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/equipment")
CASE = ROOT / "evidence/cases/eq-material-input-recovery-002"
BUNDLE = CASE / "review-bundle"


def main():
    BUNDLE.mkdir()
    case_out = BUNDLE / "case"
    case_out.mkdir()
    for path in sorted(CASE.iterdir()):
        if path.is_file() and (path.suffix in (".json", ".jsonl", ".py")
                               or path.name.endswith("-flow.log") or path.name == "observer-tests-final.log"):
            shutil.copy2(path, case_out / path.name)
    shutil.copytree(CASE / "audit-tools", case_out / "audit-tools",
                    ignore=shutil.ignore_patterns("__pycache__"))
    shutil.copytree(CASE / "start-pulse-flow", case_out / "start-pulse-flow")
    for name in ("experimental-warning.png", "pre-pulse.png", "title-ready.png", "roster-ready.png"):
        shutil.copy2(CASE / name, case_out / name)
    client_out = BUNDLE / "client"
    client_out.mkdir()
    for folder in sorted((ROOT / "evidence/client").iterdir()):
        prefix = folder.name.split("-", 1)[0]
        if prefix.isdigit() and 888 <= int(prefix) <= 908 and folder.is_dir():
            shutil.copytree(folder, client_out / folder.name)
    (BUNDLE / "source").mkdir()
    print(json.dumps({"bundle": str(BUNDLE), "files_before_source": sum(p.is_file() for p in BUNDLE.rglob("*")),
                      "original_pngs": sum(p.suffix == ".png" for p in BUNDLE.rglob("*"))}))


if __name__ == "__main__":
    main()
