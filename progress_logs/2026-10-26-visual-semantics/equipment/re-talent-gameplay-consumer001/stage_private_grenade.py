"""Stage the reviewed, narrow grenade control in the clean owned source copy."""

from pathlib import Path
import difflib
import hashlib
import json
import shutil
import subprocess


ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/equipment")
SOURCE = ROOT / "talent-grenade-source"
STAGING = ROOT / "evidence/grenade-probe-staging-001"
BASELINE = ROOT / "evidence/talent-grenade-source-baseline-001/baseline-manifest.json"
REUSED = ROOT / "material-requirement-source/v2/internal/bap"
PINNED_MANIFEST = "a6c52112a6d1f97cce767adb287ec0b5f8e60fb0ca2d3f8be9867149290f3985"
PINNED_PROBE = "c58ecb6f8bf590c36b419f825b626d6ae26cb8fec732bbbef00a1faf1b6b7404"
PINNED_PROBE_TEST = "913c529717481fb20767d3ebaa22e923c578fb4fb3633fa0bd9fd98c98296df4"


def sha256(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def main():
    if sha256(BASELINE) != PINNED_MANIFEST or SOURCE.resolve() != SOURCE:
        raise RuntimeError("frozen source manifest or exact independent destination differs")
    files = json.loads(BASELINE.read_text())["files"]
    original = {row["path"]: row for row in files}
    actual = {str(path.relative_to(SOURCE)) for path in SOURCE.rglob("*") if path.is_file()}
    if actual != original.keys():
        raise RuntimeError("source has missing or extra files before staging")
    for name, row in original.items():
        path = SOURCE / name
        if path.is_symlink() or path.stat().st_nlink != 1 or sha256(path) != row["sha256"]:
            raise RuntimeError(f"baseline source differs: {name}")
    formatter = shutil.which("gofmt")
    if formatter is None:
        raise RuntimeError("native formatter missing before source mutation")
    package = SOURCE / "v2/internal/bap"
    server = package / "server.go"
    before = server.read_text()
    anchor = """func NewRegistry() *Registry {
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
    if before.count(anchor) != 1:
        raise RuntimeError("standard reviewed registry hook is not unique")
    probe = REUSED / "visual_semantics_probe_fixture.go"
    probe_test = REUSED / "visual_semantics_probe_fixture_test.go"
    if sha256(probe) != PINNED_PROBE or sha256(probe_test) != PINNED_PROBE_TEST:
        raise RuntimeError("qualified reused ticker or guard tests changed")
    old_request = '"/run/server/visual-probe/equipment-lock-request.json"'
    old_receipt = '"/run/server/visual-probe/equipment-lock-receipts.jsonl"'
    new_request = '"/run/evidence/cases/eq-selected-grenade-001/request.json"'
    new_receipt = '"/run/evidence/cases/eq-selected-grenade-001/probe-receipts.jsonl"'
    text = probe.read_text()
    if text.count(old_request) != 1 or text.count(old_receipt) != 1:
        raise RuntimeError("reused ticker paths differ from the reviewed constants")
    rendered = text.replace(old_request, new_request).replace(old_receipt, new_receipt)
    targets = {
        "visual_semantics_probe_fixture.go": rendered.encode(),
        "visual_semantics_probe_fixture_test.go": probe_test.read_bytes(),
        "visual_semantics_grenade_fixture.go": (STAGING / "private-grenade-fixture.go.txt").read_bytes(),
        "visual_semantics_grenade_fixture_test.go": (STAGING / "private-grenade-fixture-test.go.txt").read_bytes(),
    }
    if any((package / name).exists() for name in targets) or (STAGING / "stage-receipt.json").exists():
        raise RuntimeError("refuse existing private outputs")
    (STAGING / "server.before.go.txt").write_text(before)
    server.write_text(before.replace(anchor, replacement))
    for name, data in targets.items():
        with (package / name).open("xb") as output:
            output.write(data)
    paths = [server, *(package / name for name in targets)]
    subprocess.run([formatter, "-w", *(str(path) for path in paths)], check=True)
    delta = "".join(difflib.unified_diff(before.splitlines(True), server.read_text().splitlines(True),
        fromfile="baseline/v2/internal/bap/server.go", tofile="private/v2/internal/bap/server.go"))
    for name in targets:
        delta += "".join(difflib.unified_diff([], (package / name).read_text().splitlines(True),
            fromfile="/dev/null", tofile="private/v2/internal/bap/" + name))
    (STAGING / "private-overlay.diff").write_text(delta)
    changed = []
    for name, row in original.items():
        if sha256(SOURCE / name) != row["sha256"]:
            changed.append(name)
    if changed != ["v2/internal/bap/server.go"]:
        raise RuntimeError(f"unexpected baseline source changes: {changed}")
    receipt = {
        "status": "staged only; no tests/build/runtime yet",
        "source": str(SOURCE),
        "baseline_source_digest": "c3faedefcc58f0a0f5ae0cef5f372ff08af4d67a7598bc02b76adf0d3bbd1659",
        "baseline_manifest_sha256": PINNED_MANIFEST,
        "baseline_changed_files": changed,
        "files": [{"path": str(path.relative_to(SOURCE)), "bytes": path.stat().st_size,
                   "sha256": sha256(path)} for path in paths],
        "private_overlay_sha256": sha256(STAGING / "private-overlay.diff"),
        "reused_probe_sha256": PINNED_PROBE,
        "reused_probe_test_sha256": PINNED_PROBE_TEST,
        "scope": "Standard existing private ticker plus one exact selected-grenade item/World adapter. "
                 "No stored producer, DB policy, gameplay routing, production option or shared checkout edit.",
    }
    (STAGING / "stage-receipt.json").write_text(json.dumps(receipt, indent=2) + "\n")
    print(json.dumps(receipt, indent=2))


if __name__ == "__main__":
    main()
