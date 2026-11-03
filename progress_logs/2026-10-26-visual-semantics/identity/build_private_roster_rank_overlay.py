#!/usr/bin/env python3
"""Combine two recorded private probes without changing ordinary source."""

import difflib
import hashlib
import importlib.util
import json
from pathlib import Path


BASE = Path("/tmp/d1-visual-semantics-20261026/helmet-check-source")
OUTPUT = Path("/tmp/d1-visual-semantics-20261026/identity-roster-rank-overlay")


def main():
    spec = importlib.util.spec_from_file_location(
        "roster_probe", "/tmp/d1-visual-semantics-20261026/identity-roster-probe-builder.py")
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    module.OUTPUT = OUTPUT
    before = 'character.Race != "human"'
    assert module.HELPER.count(before) == 1
    module.HELPER = module.HELPER.replace(before, '(character.Race != "human" && character.Race != "exo")')
    module.main()
    relative = "v2/internal/bap/character_effective_rank.go"
    source = BASE / relative
    previous = Path("/tmp/d1-visual-semantics-20261026/identity-rank-overlay/character_effective_rank.go")
    destination = OUTPUT / previous.name
    original, changed = source.read_text(), previous.read_text()
    destination.write_text(changed)
    overlay = OUTPUT / "overlay.json"
    replacements = json.loads(overlay.read_text())
    replacements["Replace"][str(source)] = str(destination)
    overlay.write_text(json.dumps(replacements, indent=2) + "\n")
    receipt_path = OUTPUT / "source-receipt.json"
    receipts = json.loads(receipt_path.read_text())
    receipts.append({"source": relative, "base_sha256": hashlib.sha256(original.encode()).hexdigest(),
                     "private_sha256": hashlib.sha256(changed.encode()).hexdigest(),
                     "diff": "".join(difflib.unified_diff(original.splitlines(True), changed.splitlines(True), fromfile=relative, tofile="PRIVATE/" + relative))})
    receipt_path.write_text(json.dumps(receipts, indent=2) + "\n")


if __name__ == "__main__":
    main()
