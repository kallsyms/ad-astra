#!/usr/bin/env python3
"""Re-extract four exact Crota shield-source tags from manifest-registered package revisions."""

import hashlib
import importlib.util
import json
import os
from pathlib import Path
import struct
import subprocess
import sys


ROOT = Path("progress_logs/2026-10-26-visual-semantics")
TAGS = ["8108e2d9", "8108e353", "8108e476", "8108e4b8"]
NATIVE = Path("/tmp/d1-visual-semantics-20261026/crota-shield-package-view-001")
OUTPUT = Path("/mnt/nas/srv/tmp/d1-visual-semantics-20261026/infrastructure/actors-crota-shield-source-001")
ASSETS = Path("/home/nickgregory/d1-shared-runtime/current-ps3-1.24/config-lower/dev_hdd0/game/NPUB31202/USRDIR/a0000001/packages")
TOOL = Path("/home/nickgregory/d1-destination-core-20260926/tool")


def sha(path):
    with path.open("rb") as stream:
        return hashlib.file_digest(stream, "sha256").hexdigest()


def remote():
    request = json.load(sys.stdin)
    assert not NATIVE.exists() and not OUTPUT.exists()
    NATIVE.mkdir(mode=0o700)
    OUTPUT.mkdir(mode=0o700)
    packages = []
    for row in request["registrations"]:
        source = ASSETS / row["name"]
        with source.open("rb") as stream:
            header = stream.read(0x24)
        assert struct.unpack_from(">H", header, 4)[0] == row["id"]
        assert struct.unpack_from(">Q", header, 8)[0] == row["header_id"]
        (NATIVE / source.name).symlink_to(source)
        packages.append({"source": str(source), "registration": row,
                         "bytes": source.stat().st_size, "sha256": sha(source)})
    (NATIVE / "oo2core_3_win64.dll").symlink_to(TOOL / "oo2core_3_win64.dll")
    verifier = Path("/tmp/d1-visual-semantics-20261026/source/tools/verify_package_tag_blocks.py")
    spec = importlib.util.spec_from_file_location("verify_tag_blocks", verifier)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    integrity = module.verify(NATIVE, TAGS)
    assert not integrity["issues"], integrity
    command = [str(TOOL / "target/debug/examples/tag_meta"), str(NATIVE), *TAGS,
               "-v", "d1_ttk", "-p", "ps3", "--extract-dir", str(OUTPUT)]
    log = OUTPUT / "extract.log"
    with log.open("w") as stream:
        result = subprocess.run(command, cwd=NATIVE,
                                env=dict(os.environ, LD_LIBRARY_PATH=str(TOOL)),
                                stdout=stream, stderr=subprocess.STDOUT)
    assert result.returncode == 0, "Extraction failed; original diagnostics preserved"
    files = []
    for tag in TAGS:
        matches = list(OUTPUT.glob(tag + "_*.bin"))
        assert len(matches) == 1
        path = matches[0]
        actual = sha(path)
        assert actual == request["expected_tag_hashes"][tag], "Registered extraction differs from the exact retained source"
        files.append({"tag": tag, "path": str(path), "bytes": path.stat().st_size, "sha256": actual})
    assert sum(row["bytes"] for row in files) < 1_000_000
    assert all(sha(Path(row["source"])) == row["sha256"] for row in packages)
    receipt = {"scope": "Exact four-tag registered-source/block/extraction qualification only; no runtime, field treatment or visual claim.",
               "manifest_source": "internal/manifest/content/ps3-51273.json",
               "manifest_sha256": request["manifest_sha256"], "packages": packages,
               "excluded_unregistered_revisions": ["0447_4", "0458_2", "0458_3"],
               "native_readonly_symlink_view": str(NATIVE), "block_integrity": integrity,
               "block_verifier_sha256": sha(verifier), "command": command, "exit": result.returncode,
               "log": str(log), "log_sha256": sha(log), "files": files,
               "matches_retained_source_hashes": True, "source_packages_unchanged": True}
    (OUTPUT / "receipt.json").write_text(json.dumps(receipt, indent=2) + "\n")
    print(json.dumps(receipt))


def local():
    manifest = Path("internal/manifest/content/ps3-51273.json")
    data = json.loads(manifest.read_text())
    registrations = [row for row in data["content"]["packages"] if row["id"] in {0x447, 0x458}]
    assert len(registrations) == 4
    hashes = {}
    for tag in TAGS:
        matches = list(Path(".d1/encounter-research-20261007/tags").glob(tag + "_*.bin"))
        assert len(matches) == 1
        hashes[tag] = sha(matches[0])
    script = "/tmp/d1-visual-semantics-20261026/extract_crota_shield_sources.py"
    subprocess.run(["scp", "-q", str(Path(__file__)), "a3950x:" + script], check=True)
    request = {"registrations": registrations, "manifest_sha256": sha(manifest), "expected_tag_hashes": hashes}
    result = subprocess.run(["ssh", "-o", "BatchMode=yes", "a3950x", "python3 " + script + " --remote"],
                            input=json.dumps(request).encode(), capture_output=True, check=True)
    receipt = json.loads(result.stdout)
    path = ROOT / "infrastructure/actors-crota-shield-source-receipt.json"
    path.write_text(json.dumps(receipt, indent=2) + "\n")
    print(json.dumps({"files": receipt["files"], "block_integrity": receipt["block_integrity"], "receipt": str(path)}))


if __name__ == "__main__":
    remote() if "--remote" in sys.argv else local()
