"""Materialize only the private Patrol97 source over immutable pure566."""
import hashlib
import json
from pathlib import Path
import shutil
import subprocess
import tarfile

ROOT = Path("/tmp/d1-patrol-reference303")
PURE = Path("/tmp/d1-public-profile-icons566/source566")
MANIFEST = Path("/tmp/d1-public-profile-icons566/evidence/source566.json")
SOURCE = ROOT / "source304"


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def main():
    if SOURCE.exists() or sha(MANIFEST) != "e42087403e637daeb56d9a8308fe21064df183f20f84b2171dbf1ba22e55663d":
        raise RuntimeError("fresh source and exact immutable pure566 required")
    with tarfile.open(ROOT / "input303.tar") as archive:
        archive.extractall(ROOT, filter="data")
    inputs = json.loads(MANIFEST.read_text())["files"]
    for row in inputs:
        source = PURE / row["path"]
        if sha(source) != row["sha256"] or source.stat().st_size != row["bytes"]:
            raise RuntimeError("pure input drift: " + row["path"])
        output = SOURCE / row["path"]
        output.parent.mkdir(parents=True, exist_ok=True)
        shutil.copy2(source, output)
    private = {
        "visual_patrol_reference.go": "private_patrol303.go.txt",
        "visual_semantics_probe_fixture.go": "private_probe303.go.txt",
        "visual_patrol_reference_test.go": "private_patrol303_test.go.txt",
        "visual_patrol_admission_test.go": "private_admission303_test.go.txt",
    }
    for output, source in private.items():
        shutil.copy2(ROOT / source, SOURCE / "v2/internal/bap" / output)
    server = SOURCE / "v2/internal/bap/server.go"
    text = server.read_text()
    old = """func NewRegistry() *Registry {
	return &Registry{
		sessions:  make(map[string]*Session),
		startedAt: time.Now(),
	}
}"""
    new = old.replace("return &Registry{", "registry := &Registry{")[:-1] + "\tstartVisualSemanticsProbe(registry)\n\treturn registry\n}"
    if text.count(old) != 1:
        raise RuntimeError("exact ordinary NewRegistry hook changed")
    server.write_text(text.replace(old, new))
    paths = [SOURCE / "v2/internal/bap" / name for name in private] + [server]
    subprocess.run(["gofmt", "-w", *map(str, paths)], check=True)

    def files():
        return [dict(path=str(path.relative_to(SOURCE)), bytes=path.stat().st_size, sha256=sha(path))
                for path in sorted(SOURCE.rglob("*")) if path.is_file()]

    material = json.dumps(files(), sort_keys=True, separators=(",", ":")).encode()
    digest = hashlib.sha256(material).hexdigest()
    probe = SOURCE / "v2/internal/bap/visual_semantics_probe_fixture.go"
    text = probe.read_text()
    if text.count("PRIVATE_SOURCE_DIGEST") != 1:
        raise RuntimeError("one private digest placeholder required")
    probe.write_text(text.replace("PRIVATE_SOURCE_DIGEST", digest))
    manifest = dict(source=str(SOURCE), pure_base=str(PURE), pure_manifest_sha256=sha(MANIFEST),
                    source_digest=digest, digest_rule="sorted compact canonical path/bytes/hash with sole SourceDigest placeholder before substitution",
                    private_paths=[str(path.relative_to(SOURCE)) for path in paths], files=files())
    (ROOT / "source304.json").write_text(json.dumps(manifest, indent=2) + "\n")
    print(json.dumps(dict(status="materialized", source=str(SOURCE), source_digest=digest,
                          manifest_sha256=sha(ROOT / "source304.json"))))


if __name__ == "__main__":
    main()
