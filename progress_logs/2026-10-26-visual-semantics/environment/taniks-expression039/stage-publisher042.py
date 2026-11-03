"""Freeze the four-path Taniks adapter over already materialized pure024."""

import argparse
import hashlib
import json
import os
from pathlib import Path
import shutil
import subprocess


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def atomic_text(path, text):
    temporary = path.with_name(path.name + ".new042")
    temporary.write_text(text)
    temporary.replace(path)  # Never modify an inherited hardlinked inode.


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--base", type=Path, required=True)
    parser.add_argument("--base-manifest", type=Path, required=True)
    parser.add_argument("--input", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    if args.output.exists():
        raise RuntimeError("preserve an earlier materialized source")
    base = json.loads(args.base_manifest.read_text())
    if digest(args.base_manifest) != "d757a16760b85320764ff28a42f2e1938223fddebc37b0039b3b58dd0be4163f":
        raise RuntimeError("pure024 manifest differs")
    for row in base["files"]:
        path = args.base / row["path"]
        if path.stat().st_size != row["bytes"] or digest(path) != row["sha256"]:
            raise RuntimeError("base source changed: " + row["path"])
    inputs = []
    for name in ["visual_semantics_probe.go.tmpl", "visual_semantics_probe_test.go.tmpl",
                 "taniks-publisher042.go.txt", "taniks-tests042.go.txt"]:
        path = args.input / name
        inputs.append(dict(path=name, sha256=digest(path), bytes=path.stat().st_size))
    source_digest = hashlib.sha256(json.dumps(dict(base=digest(args.base_manifest), inputs=inputs),
                                             sort_keys=True).encode()).hexdigest()
    shutil.copytree(args.base, args.output, copy_function=os.link, symlinks=True)
    package = args.output / "v2/internal/bap"
    server = package / "server.go"
    original = """func NewRegistry() *Registry {
	return &Registry{
		sessions:  make(map[string]*Session),
		startedAt: time.Now(),
	}
}"""
    replacement = """func NewRegistry() *Registry {
	registry := &Registry{
		sessions:  make(map[string]*Session),
		startedAt: time.Now(),
	}
	startVisualSemanticsProbe(registry)
	return registry
}"""
    text = server.read_text()
    if text.count(original) != 1:
        raise RuntimeError("registry insertion point differs")
    atomic_text(server, text.replace(original, replacement, 1))
    fixture = (args.input / "visual_semantics_probe.go.tmpl").read_text()
    for marker, value in [("REQUEST_PATH_LITERAL", "/run/probe/request.json"),
                          ("RECEIPT_PATH_LITERAL", "/run/probe/receipts.jsonl"),
                          ("SOURCE_DIGEST_LITERAL", source_digest)]:
        if fixture.count(marker) != 1:
            raise RuntimeError("canonical render marker differs")
        fixture = fixture.replace(marker, json.dumps(value), 1)
    extra_field = "\tTaniksBaselines map[string]taniksArgumentBaseline\n"
    anchor = "type visualProbeFixture struct {\n"
    if fixture.count(anchor) != 1:
        raise RuntimeError("canonical fixture struct differs")
    fixture = fixture.replace(anchor, anchor + extra_field, 1)
    anchor = '\tcontextRecord := map[string]any{"session_id": session.id, "catalog": core.Catalog, "activity": activity.id,'
    if fixture.count(anchor) != 1:
        raise RuntimeError("canonical locked activity insertion point differs")
    fixture = fixture.replace(anchor, '\tif request.Domain == "taniks_argument" {\n'
                              '\t\treturn fixture.applyTaniksArgumentLocked(request, activity, session)\n\t}\n' + anchor, 1)
    files = {
        "visual_semantics_probe_fixture.go": fixture,
        "visual_semantics_probe_fixture_test.go": (args.input / "visual_semantics_probe_test.go.tmpl").read_text()
            + "\n" + (args.input / "taniks-tests042.go.txt").read_text(),
        "visual_taniks_argument042.go": (args.input / "taniks-publisher042.go.txt").read_text(),
    }
    for name, text in files.items():
        atomic_text(package / name, text)
    changed = ["v2/internal/bap/server.go"] + ["v2/internal/bap/" + name for name in files]
    subprocess.run(["gofmt", "-w"] + [str(args.output / path) for path in changed], check=True)
    paths = sorted({row["path"] for row in base["files"]} | set(changed))
    rows = [dict(path=name, bytes=(args.output / name).stat().st_size, sha256=digest(args.output / name)) for name in paths]
    by_path = {row["path"]: row for row in base["files"]}
    delta = [row["path"] for row in rows if by_path.get(row["path"]) != row]
    if sorted(delta) != sorted(changed):
        raise RuntimeError("unexpected materialized source delta")
    manifest = dict(id="Taniks-typed-input-private-source042", source=str(args.output),
                    base_manifest=str(args.base_manifest), base_manifest_sha256=digest(args.base_manifest),
                    source_digest=source_digest, input_files=inputs, exact_delta=delta,
                    file_count=len(rows), files=rows,
                    external_fixtures=[dict(path=str(path), target=str(path.readlink()))
                                       for path in args.output.iterdir() if path.is_symlink()],
                    dormant="Absent request path adds only the canonical ticker; no mission, DB, progress or initial-state change.")
    receipt = args.output.parent / "source042.json"
    receipt.write_text(json.dumps(manifest, indent=2) + "\n")
    print(json.dumps({key: value for key, value in manifest.items() if key != "files"}, indent=2))


if __name__ == "__main__":
    main()
