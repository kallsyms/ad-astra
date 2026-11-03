"""Build an isolated task6 probe over immutable normal566, never the checkout."""
import argparse
import hashlib
import json
from pathlib import Path
import shutil
import subprocess


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--root", type=Path, required=True)
    args = parser.parse_args()
    inputs = Path(__file__).resolve().parent
    root = args.root.resolve()
    source = root / "source577"
    if root.exists():
        raise RuntimeError("new isolated root required")
    base_manifest = Path("/tmp/d1-public-profile-icons566/evidence/source566.json")
    if digest(base_manifest) != "e42087403e637daeb56d9a8308fe21064df183f20f84b2171dbf1ba22e55663d":
        raise RuntimeError("normal566 manifest changed")
    base = json.loads(base_manifest.read_text())
    before = {entry["path"]: entry for entry in base["files"]}
    root.mkdir(parents=True)
    source.mkdir()
    for entry in base["files"]:
        original, target = Path(base["source"]) / entry["path"], source / entry["path"]
        if original.stat().st_size != entry["bytes"] or digest(original) != entry["sha256"]:
            raise RuntimeError("physical normal566 input changed: " + entry["path"])
        target.parent.mkdir(parents=True, exist_ok=True)
        shutil.copy2(original, target)
    # Test-only fixture access uses the already-pinned retained fixture root.
    # No old071 production file is copied into this current normal source.
    old_manifest = Path("/tmp/d1-route-parameter071/evidence/source071b.json")
    if digest(old_manifest) != "79d12fbca0fdcac89e9edbeb20b5c7431c319e2845a6e8e7a59d1ec1d56fa872":
        raise RuntimeError("retained071 provenance changed")
    old = json.loads(old_manifest.read_text())
    fixture_links = {}
    for name in ("captures", "progress_logs", "testdata"):
        retained = Path(old["source"]) / name
        if not retained.is_symlink() or not retained.exists():
            raise RuntimeError("retained test fixture link absent: " + name)
        target = retained.resolve()
        (source / name).symlink_to(target, target_is_directory=True)
        fixture_links[name] = str(target)
    input_names = ("visual_semantics_probe.py", "visual_semantics_probe.go.tmpl",
                   "visual_semantics_probe_test.go.tmpl", "private_performance577.go.txt",
                   "private_performance577_test.go.txt", "deployment_canary577_test.go.txt", "native_source577.json")
    provenance = dict(normal_base_sha256=digest(base_manifest),
                      retained_private_template_source_sha256=digest(old_manifest),
                      input_hashes={name: digest(inputs / name) for name in input_names})
    source_digest = hashlib.sha256(json.dumps(provenance, sort_keys=True).encode()).hexdigest()
    (root / "evidence").mkdir()
    subprocess.run(["python3", str(inputs / "visual_semantics_probe.py"),
                    "--source-root", str(source), "--source-digest", source_digest,
                    "--request-path", "/run/probe577/request.json",
                    "--receipt-path", "/run/probe577/receipt.jsonl",
                    "--manifest", str(root / "evidence/template577.json")], check=True)
    package = source / "v2/internal/bap"
    fixture = package / "visual_semantics_probe_fixture.go"
    text = fixture.read_text()
    anchor = "\tcommand := storySensorCommand{Role: 1, Registry: request.Registry, Name: request.SensorName, Family: request.Family}\n"
    if text.count(anchor) != 1:
        raise RuntimeError("canonical private domain insertion point changed")
    hook = ("\tif request.Domain == performance577Domain {\n"
            "\t\treturn fixture.applyPerformance577Locked(request, activity, session, core, contextRecord)\n"
            "\t}\n")
    fixture.write_text(text.replace(anchor, hook + anchor))
    added = []
    for original, target in (("private_performance577.go.txt", "visual_performance577.go"),
                             ("private_performance577_test.go.txt", "visual_performance577_test.go"),
                             ("deployment_canary577_test.go.txt", "visual_performance577_deployment_test.go")):
        shutil.copy2(inputs / original, package / target)
        added.append(package / target)
    subprocess.run(["gofmt", "-w", str(fixture), *(str(path) for path in added)], check=True)
    files = []
    for path in sorted(source.rglob("*")):
        if path.is_file() and not path.is_symlink():
            files.append(dict(path=str(path.relative_to(source)), bytes=path.stat().st_size,
                              sha256=digest(path)))
    changed = [entry["path"] for entry in files if before.get(entry["path"]) != entry]
    expected = ["v2/internal/bap/server.go", "v2/internal/bap/visual_performance577.go",
                "v2/internal/bap/visual_performance577_test.go",
                "v2/internal/bap/visual_performance577_deployment_test.go",
                "v2/internal/bap/visual_semantics_probe_fixture.go",
                "v2/internal/bap/visual_semantics_probe_fixture_test.go"]
    if sorted(changed) != sorted(expected) or len(files) != len(before) + 5:
        raise RuntimeError("unexpected private source delta: " + repr(changed))
    result = dict(source=str(source), base_manifest=str(base_manifest),
                  base_manifest_sha256=digest(base_manifest), source_digest=source_digest,
                  input_provenance=provenance, files=files, exact_delta=changed,
                  test_fixture_links=fixture_links, normal566_inputs_retained=True,
                  production_checkout_edited=False, runtime_started=False)
    output = root / "evidence/source577.json"
    output.write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps(dict(source=str(source), manifest_sha256=digest(output), exact_delta=changed)))


if __name__ == "__main__":
    main()
