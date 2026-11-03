#!/usr/bin/env python3
"""Stage a small private World-only Emblem overlay on the frozen source tree."""

import argparse
import difflib
import hashlib
import json
import subprocess
from pathlib import Path


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--base", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    parser.add_argument("--templates", type=Path, default=Path(__file__).parent)
    args = parser.parse_args()
    source = args.base / "v2/internal/bap/stored_metadata.go"
    expected = "4c8e6a4cc78f82ef0452ede52db6384d174d7264ba465fb3d8ed89068a0c0dd1"
    if digest(source) != expected:
        raise ValueError("frozen World writer source hash mismatch")
    before = source.read_text()
    anchor = "\twriteStoredDisplay(&w, c, progress, items)\n"
    if before.count(anchor) != 1:
        raise ValueError("expected one exact World-only write site")
    replacement = (
        "\tdisplay, err := privateIdentityEmblemDisplay(c, progress, items)\n"
        "\tif err != nil {\n\t\treturn nil, err\n\t}\n"
        "\tw.WriteBit(true)\n\tdisplay.WriteTo(&w)\n"
    )
    after = before.replace(anchor, replacement)
    # The guard error is already in scope after the new local display call.
    if after.count("\tvar err error\n") != 1:
        raise ValueError("expected one original projection error declaration")
    after = after.replace("\tvar err error\n", "", 1)
    args.output.mkdir(parents=True, exist_ok=False)
    private = args.output / "stored_metadata.go"
    private.write_text(after)
    replacements = {str(source): str(private)}
    for suffix in [".go", "_test.go"]:
        name = "emblem-display-private" + ("-test" if suffix.startswith("_") else "") + ".go.tmpl"
        target = args.output / ("visual_identity_emblem" + suffix)
        target.write_bytes((args.templates / name).read_bytes())
        replacements[str(args.base / "v2/internal/bap" / target.name)] = str(target)
    subprocess.run(["gofmt", "-w", *replacements.values()], check=True)
    (args.output / "overlay.json").write_text(json.dumps({"Replace": replacements}, indent=2) + "\n")
    files = []
    for original, changed in replacements.items():
        original_path, changed_path = Path(original), Path(changed)
        old = original_path.read_text() if original_path.exists() else ""
        files.append({
            "path": str(original_path.relative_to(args.base)),
            "baseline_sha256": digest(original_path) if original_path.exists() else None,
            "private_sha256": digest(changed_path),
            "diff": "".join(difflib.unified_diff(old.splitlines(True), changed_path.read_text().splitlines(True), fromfile=original, tofile=changed)),
        })
    receipt = {"base": str(args.base), "overlay": str(args.output), "files": files,
               "scope": "Only World808017fd/4/2 typed826 or829; shared producer and selected/compact/participation unchanged",
               "inherited_private_overlays": [], "source_base_untouched": digest(source) == expected}
    (args.output / "source-receipt.json").write_text(json.dumps(receipt, indent=2) + "\n")


if __name__ == "__main__":
    main()
