#!/usr/bin/env python3
"""Qualify only three explicit Lair prerequisite resources, without runtime access."""

import hashlib
import importlib.util
import json
import os
from pathlib import Path
import struct
import subprocess
import sys


TASK = Path("/tmp/d1-visual-semantics-20261026")
NAS = Path("/mnt/nas/srv/tmp/d1-visual-semantics-20261026")
OUTPUT = NAS / "infrastructure/equipment-lair-access-001"
TOOL = Path("/home/nickgregory/d1-destination-core-20260926/tool")
ASSETS = Path("/home/nickgregory/d1-shared-runtime/current-ps3-1.24/config-lower/dev_hdd0/game/NPUB31202/USRDIR")
MANIFEST = Path("internal/manifest/content/ps3-51273.json")
MANIFEST_SHA = "f320b666edab90c257c37461c1fca974907532866a7663e089fcb65dd6c4da42"
VIEWS = {
    "80a60d9f": TASK / "equipment-progression232-packages-001",
    "80a5f219": TASK / "identity-feature-catalog-packages-001",
    "80a5e244": TASK / "identity-feature-catalog-packages-001",
}


def sha(path):
    with path.open("rb") as stream:
        return hashlib.file_digest(stream, "sha256").hexdigest()


def read_exact(path, offset, size):
    with path.open("rb") as stream:
        stream.seek(offset)
        data = stream.read(size)
    if len(data) != size:
        raise ValueError(f"Truncated read: {path} {offset:#x}+{size:#x}")
    return data


def remote():
    request = json.load(sys.stdin)
    assert request["manifest_sha256"] == MANIFEST_SHA
    assert sha(TASK / "source" / MANIFEST) == MANIFEST_SHA
    assert not OUTPUT.exists(), "Preserve any existing attempt; choose a new reviewed output"
    OUTPUT.mkdir(mode=0o700)
    verifier = TASK / "source/tools/verify_package_tag_blocks.py"
    spec = importlib.util.spec_from_file_location("verify_tag_blocks", verifier)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    executable = TOOL / "target/debug/examples/tag_meta"
    assert sha(executable) == "7fc9d9a50d05b14e059c27b0416987647ceb8babd2ad8e740016134e0e52d6a5"
    headers, entries, integrity = [], [], []
    for tag, view in VIEWS.items():
        package = (int(tag, 16) >> 13) & 0x3ff
        rows = [row for row in request["registrations"] if row["id"] == package]
        assert len(rows) == (4 if package == 0x130 else 5)
        paths = {path.name: path for path in view.glob(f"*_{package:04x}_*.pkg")}
        assert set(paths) == {row["name"] for row in rows}
        for row in rows:
            namespace = "packages" if row["namespace"] == 0xd00000bb else "a0000001/packages"
            assert row["namespace"] in (0xd00000bb, 0xa0000001)
            source = ASSETS / namespace / row["name"]
            assert paths[row["name"]].is_symlink()
            assert paths[row["name"]].resolve() == source.resolve()
            header = read_exact(source, 0, 0x100)
            assert struct.unpack_from(">H", header, 4)[0] == row["id"]
            assert struct.unpack_from(">Q", header, 8)[0] == row["header_id"]
            if not any(existing["path"] == str(source) for existing in headers):
                headers.append({"registration": row, "path": str(source),
                                "header_sha256": hashlib.sha256(header).hexdigest(),
                                "file_bytes": source.stat().st_size})
        selected = max(paths.values(), key=lambda path: int(path.stem.rsplit("_", 1)[1]))
        header = read_exact(selected, 0, 0x100)
        table = struct.unpack_from(">I", header, 0xb8)[0]
        raw = read_exact(selected, table + (int(tag, 16) & 0x1fff) * 16, 16)
        bits = struct.unpack_from(">Q", raw, 8)[0]
        size = (bits >> 28) & 0x3fffffff
        assert 0 < size <= 2 * 1024 * 1024, "Refuse unexpected extraction extent"
        entries.append({"tag": tag, "view": str(view), "selected_package": str(selected),
                        "entry_hex": raw.hex(), "payload_bytes": size})
        proof = module.verify(view, [tag])
        assert not proof["issues"], proof
        integrity.append({"tag": tag, **proof})
    preflight = {"manifest_sha256": MANIFEST_SHA, "headers": headers,
                 "entries": entries, "compressed_block_integrity": integrity}
    (OUTPUT / "preflight.json").write_text(json.dumps(preflight, indent=2) + "\n")
    files, commands = [], []
    for entry in entries:
        tag, view = entry["tag"], Path(entry["view"])
        command = ["taskset", "-c", "0,1", str(executable), str(view), tag, "-v", "d1_ttk", "-p", "ps3",
                   "--extract-dir", str(OUTPUT)]
        log = OUTPUT / f"{tag}-extract.log"
        with log.open("x") as stream:
            result = subprocess.run(command, cwd=view,
                                    env=dict(os.environ, LD_LIBRARY_PATH=str(TOOL),
                                             RAYON_NUM_THREADS="2"),
                                    stdout=stream, stderr=subprocess.STDOUT)
        assert result.returncode == 0, f"Preserved failed extraction log: {log}"
        matches = list(OUTPUT.glob(tag + "_*.bin"))
        assert len(matches) == 1 and matches[0].stat().st_size == entry["payload_bytes"]
        path = matches[0]
        files.append({"tag": tag, "path": str(path), "bytes": path.stat().st_size,
                      "sha256": sha(path), "first32_hex": read_exact(path, 0, 32).hex()})
        commands.append({"argv": command, "cwd": str(view), "exit": result.returncode,
                         "LD_LIBRARY_PATH": str(TOOL), "RAYON_NUM_THREADS": "2",
                         "log": str(log), "log_sha256": sha(log)})
    assert len(list(OUTPUT.glob("*.bin"))) == 3
    assert len(headers) == 9
    for row in headers:
        actual = hashlib.sha256(read_exact(Path(row["path"]), 0, 0x100)).hexdigest()
        assert actual == row["header_sha256"], "Registered header changed during extraction"
    receipt = {"scope": "Only three explicit Lair prerequisite resources; no row semantics, child traversal, runtime, DB setup or visual result.",
               **preflight, "block_verifier": str(verifier), "block_verifier_sha256": sha(verifier),
               "extractor_sha256": sha(executable), "loader_sha256": sha(TOOL / "oo2core_3_win64.dll"),
               "commands": commands, "files": files, "all_nine_headers_unchanged": True,
               "existing_views_unchanged": "Registered package symlinks were reused without edits; extractor cache diagnostics remain in the original logs.",
               "runtime_actions": 0, "source_package_writes": 0}
    (OUTPUT / "receipt.json").write_text(json.dumps(receipt, indent=2) + "\n")
    print(json.dumps(receipt))


def local():
    assert sha(MANIFEST) == MANIFEST_SHA
    data = json.loads(MANIFEST.read_text())
    rows = [row for row in data["content"]["packages"] if row["id"] in (0x12f, 0x130)]
    assert len(rows) == 9
    remote_script = TASK / "extract_equipment_lair_sources.py"
    subprocess.run(["scp", "-q", str(Path(__file__)), "a3950x:" + str(remote_script)], check=True)
    result = subprocess.run(["ssh", "-o", "BatchMode=yes", "a3950x",
                             "python3 " + str(remote_script) + " --remote"],
                            input=json.dumps({"manifest_sha256": MANIFEST_SHA,
                                              "registrations": rows}).encode(),
                            capture_output=True, check=True)
    receipt = json.loads(result.stdout)
    destination = Path(__file__).with_name("equipment-lair-access-source-receipt-001.json")
    assert not destination.exists()
    destination.write_text(json.dumps(receipt, indent=2) + "\n")
    print(json.dumps({"receipt": str(destination), "files": receipt["files"],
                      "compressed_block_integrity": receipt["compressed_block_integrity"]}, indent=2))


if __name__ == "__main__":
    remote() if "--remote" in sys.argv else local()
