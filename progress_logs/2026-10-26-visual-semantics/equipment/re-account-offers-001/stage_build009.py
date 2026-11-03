#!/usr/bin/env python3
"""Stage an approved source copy plus fixed offer publisher on the build host."""

import hashlib
import json
from pathlib import Path
import shutil


OWN = Path("/tmp/d1-account-offers009")
BASE = Path("/home/nickgregory/d1-env-cinematic-revision048-migration")
ACCEPTED = Path("/tmp/d1-participation-byte006/overlay006.json")


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def main():
    destination = OWN / "source"
    destination.mkdir(exist_ok=False)
    manifest_path = OWN / "migration-final-source048.json"
    manifest = json.loads(manifest_path.read_bytes())
    assert manifest["root"] == str(BASE) and manifest["file_count"] == 2546
    production = {}
    for row in manifest["files"]:
        relative = Path(row["path"])
        assert not relative.is_absolute() and ".." not in relative.parts
        assert not any(part.startswith("._") for part in relative.parts)
        source = BASE / relative
        assert source.stat().st_size == row["bytes"] and digest(source) == row["sha256"]
        target = destination / relative
        target.parent.mkdir(parents=True, exist_ok=True)
        shutil.copy2(source, target)
        production[str(relative)] = dict(path=str(relative), sha256=digest(target), bytes=target.stat().st_size)
    overlay = json.loads(ACCEPTED.read_bytes())["Replace"]
    assert len(overlay) == 36
    overlay_inputs = []
    for virtual, physical in overlay.items():
        relative = Path(virtual).relative_to(BASE)
        assert physical and not any(part.startswith("._") for part in relative.parts)
        source = Path(physical)
        target = destination / relative
        target.parent.mkdir(parents=True, exist_ok=True)
        shutil.copy2(source, target)
        row = dict(path=str(relative), sha256=digest(target), bytes=target.stat().st_size)
        production[str(relative)] = row
        overlay_inputs.append(dict(**row, approved_source=physical))
    production_rows = [production[name] for name in sorted(production)]
    production_json = json.dumps(production_rows, separators=(",", ":"), sort_keys=True).encode()
    (OWN / "production-input009.json").write_text(json.dumps({
        "base_manifest_sha256": digest(manifest_path), "base_source_hash": manifest["source_hash"],
        "accepted_overlay_sha256": digest(ACCEPTED), "accepted_overlay_inputs": overlay_inputs,
        "files": production_rows, "file_count": len(production_rows),
        "source_hash_algorithm": "sha256 of compact sorted-key JSON files array, sorted by path",
        "source_hash": hashlib.sha256(production_json).hexdigest(),
        "unreviewed_ENV055_included": False,
    }, indent=2) + "\n")

    server = destination / "v2/internal/bap/server.go"
    before = server.read_text()
    old = """func NewRegistry() *Registry {
	return &Registry{
		sessions:  make(map[string]*Session),
		startedAt: time.Now(),
	}
}"""
    new = """func NewRegistry() *Registry {
	registry := &Registry{
		sessions:  make(map[string]*Session),
		startedAt: time.Now(),
	}
	startOffer248Fixture(registry)
	return registry
}"""
    assert before.count(old) == 1
    server.write_text(before.replace(old, new))
    private_files = [dict(path="v2/internal/bap/server.go", original_sha256=hashlib.sha256(before.encode()).hexdigest(),
                          sha256=digest(server), bytes=server.stat().st_size)]
    for source_name, target_name in [
        ("offer248_fixture009.go.txt", "v2/internal/bap/visual_offer248_fixture009.go"),
        ("offer248_fixture009_test.go.txt", "v2/internal/bap/visual_offer248_fixture009_test.go"),
        ("prepare_character009.go.txt", "v2/cmd/private-offer248-prepare/main.go"),
    ]:
        source = OWN / source_name
        target = destination / target_name
        assert not target.exists()
        target.parent.mkdir(parents=True, exist_ok=True)
        shutil.copy2(source, target)
        private_files.append(dict(path=target_name, sha256=digest(target), bytes=target.stat().st_size))
    receipt = dict(status="staged_not_built_or_run", root=str(destination),
                   production_input_manifest_sha256=digest(OWN / "production-input009.json"),
                   production_file_count=len(production_rows), private_files=private_files,
                   all_2546_base_inputs_verified=True, accepted_overlay_files=36,
                   AppleDouble_files=0, no_original_source_mutations=True)
    (OWN / "stage009.json").write_text(json.dumps(receipt, indent=2) + "\n")
    print(json.dumps({key: receipt[key] for key in ("status", "root", "production_file_count", "accepted_overlay_files", "AppleDouble_files")}))


if __name__ == "__main__":
    main()
