#!/usr/bin/env python3
"""Archive only the coordinator's explicitly finished temporary downloads."""
import datetime
import hashlib
import io
import json
import os
from pathlib import Path
import shlex
import shutil
import stat as stat_mode
import subprocess
import tarfile
import time


NAMES = [
    "d1-root-pair004-review", "d1-root-vehicle-discovery-review", "d1-root-saber-f22-review",
    "d1-root-vehicle-review", "d1-root-ship-review", "d1-root-type-labels-review",
    "d1-root-rarity-labels-review", "d1-root-shader-review", "d1-root-emblem-review",
    "d1-root-currency-hash-review", "d1-root-power-roster-review", "d1-root-glimmer-review",
    "d1-root-level-roster-bounds-review", "d1-root-grimoire-review", "d1-root-light-roster-review",
    "d1-root-level-review", "d1-root-guardian003-visual-review", "d1-root-classany-review",
    "d1-root-dismantle-review.jsonl", "d1-root-material-review.jsonl", "d1-root-f40-trace.jsonl",
    "d1-root-lift-purchase-review.jsonl", "d1-root-lift-review.jsonl", "d1-root-clamp010.jsonl",
    "d1-root-rate007.jsonl", "d1-root-primary-original-native-frames.jsonl",
    "d1-root-primary-original-selected-bodies.json", "d1-root-f1-s05.json", "d1-root-notice010.jsonl",
    "d1-root-exo-creator-originals.jsonl", "d1-root-f1-joins.json", "d1-root-decal002.jsonl",
    "d1-root-counter-wire.json",
]
REMOTE = "/mnt/nas/srv/tmp/d1-visual-semantics-20261026/infrastructure/local-review-cleanup-001"
RECEIPT = Path("progress_logs/2026-10-26-visual-semantics/infrastructure/local-review-cleanup-001.json")
AUTHORIZATION = "Root explicitly released finished review downloads, including pair004 and vehicle discovery, for exact NAS retention and cleanup."


def sha(path):
    with path.open("rb") as stream:
        return hashlib.file_digest(stream, "sha256").hexdigest()


def main():
    started = time.time_ns()
    roots = [Path("/tmp") / name for name in NAMES if (Path("/tmp") / name).exists()]
    rows = []
    for root in roots:
        assert not root.is_symlink()
        files = sorted(root.rglob("*")) if root.is_dir() else [root]
        for path in files:
            assert not path.is_symlink(), "refuse symbolic links"
            if not path.is_file():
                continue
            stat = path.stat()
            assert stat.st_mtime_ns < started
            rows.append({"path": str(path.relative_to(Path("/tmp"))), "bytes": stat.st_size,
                         "mtime_ns": stat.st_mtime_ns, "sha256": sha(path)})
    manifest = {
        "created_utc": datetime.datetime.now(datetime.timezone.utc).isoformat(),
        "authorization": AUTHORIZATION,
        "original_base": "/tmp", "archive_host": "a3950x", "archive_path": REMOTE,
        "roots": [str(root) for root in roots], "files": rows,
        "preserved": ["/tmp/d1_native_review.py", "Any unlisted or new review folder", "All original trials, source/assets and session history"],
        "limit": "Verbatim download snapshots, independently hash-verified on NAS before local removal. This does not assert every mutable original trial pathname still has the same bytes.",
    }
    remote_extract = """
import pathlib
import sys
import tarfile

root = pathlib.Path(sys.argv[1])
root.mkdir(mode=0o700)
with tarfile.open(fileobj=sys.stdin.buffer, mode='r|') as archive:
    for member in archive:
        relative = pathlib.PurePosixPath(member.name)
        assert not relative.is_absolute() and '..' not in relative.parts
        assert member.isfile() or member.isdir()
        archive.extract(member, path=root, filter='data')
"""
    command = "python3 -c " + shlex.quote(remote_extract) + " " + shlex.quote(REMOTE)
    process = subprocess.Popen(["ssh", "a3950x", command], stdin=subprocess.PIPE)
    try:
        with tarfile.open(fileobj=process.stdin, mode="w|") as archive:
            for root in roots:
                archive.add(root, arcname=root.name, recursive=True)
            data = json.dumps(manifest, indent=2).encode()
            info = tarfile.TarInfo("download-manifest.json")
            info.size, info.mode = len(data), 0o400
            archive.addfile(info, io.BytesIO(data))
    finally:
        process.stdin.close()
    assert process.wait() == 0, "archive transfer failed; retain every local file"
    remote_verify = """
import hashlib
import json
import pathlib
import sys

root = pathlib.Path(sys.argv[1])
manifest = json.loads((root / 'download-manifest.json').read_text())
for row in manifest['files']:
    path = root / row['path']
    assert path.stat().st_size == row['bytes']
    with path.open('rb') as stream:
        assert hashlib.file_digest(stream, 'sha256').hexdigest() == row['sha256'], row['path']
    path.chmod(0o400)
result = {'verified_files': len(manifest['files']),
          'verified_bytes': sum(row['bytes'] for row in manifest['files'])}
(root / 'verification.json').write_text(json.dumps(result, indent=2) + '\\n')
print(json.dumps(result))
"""
    command = "python3 -c " + shlex.quote(remote_verify) + " " + shlex.quote(REMOTE)
    verified = json.loads(subprocess.run(["ssh", "a3950x", command], check=True, capture_output=True).stdout)
    assert verified["verified_files"] == len(rows)
    # Refuse any new or changed file, rather than deleting an active download.
    current = []
    for root in roots:
        if root.is_dir():
            current.extend(path for path in root.rglob("*") if path.is_file())
        else:
            current.append(root)
    assert {str(path.relative_to('/tmp')) for path in current} == {row["path"] for row in rows}
    for row in rows:
        path = Path("/tmp") / row["path"]
        assert path.stat().st_mtime_ns == row["mtime_ns"] and sha(path) == row["sha256"]
    # The remote manifest is durable before the first local deletion.
    for root in roots:
        if root.is_dir():
            directories = [root] + [path for path in root.rglob("*") if path.is_dir()]
            for directory in directories:
                assert directory.stat().st_uid == os.getuid()
                directory.chmod(stat_mode.S_IMODE(directory.stat().st_mode) | stat_mode.S_IWUSR | stat_mode.S_IXUSR)
            shutil.rmtree(root)
        else:
            root.unlink()
    receipt = {**manifest, "verification": verified, "local_downloads_removed": True,
               "native_review_helper_preserved": Path("/tmp/d1_native_review.py").exists()}
    RECEIPT.write_text(json.dumps(receipt, indent=2) + "\n")
    print(json.dumps({"roots_removed": len(roots), **verified,
                      "receipt": str(RECEIPT), "helper_preserved": receipt["native_review_helper_preserved"]}))


def finish_verified_archive():
    """Resume removal only after rechecking a complete existing NAS snapshot."""
    code = """
import hashlib,json,sys
from pathlib import Path
p=Path(sys.argv[1])
m=json.loads((p/'download-manifest.json').read_text())
for r in m['files']:
 q=p/r['path']
 assert q.stat().st_size==r['bytes']
 assert hashlib.file_digest(q.open('rb'),'sha256').hexdigest()==r['sha256']
print(json.dumps(m))
"""
    command = "python3 -c " + shlex.quote(code) + " " + shlex.quote(REMOTE)
    manifest = json.loads(subprocess.run(["ssh", "a3950x", command], capture_output=True, check=True).stdout)
    assert {Path(root).name for root in manifest["roots"]} <= set(NAMES)
    expected = {row["path"]: row for row in manifest["files"]}
    actual = {}
    for root_text in manifest["roots"]:
        root = Path(root_text)
        assert root.parent == Path("/tmp") and not root.is_symlink()
        for path in root.rglob("*") if root.is_dir() else [root]:
            assert not path.is_symlink()
            if path.is_file():
                actual[str(path.relative_to("/tmp"))] = path
    assert actual.keys() == expected.keys()
    for name, path in actual.items():
        row = expected[name]
        assert path.stat().st_mtime_ns == row["mtime_ns"]
        assert path.stat().st_size == row["bytes"] and sha(path) == row["sha256"]
    for root_text in manifest["roots"]:
        root = Path(root_text)
        directories = [root] + [path for path in root.rglob("*") if path.is_dir()] if root.is_dir() else []
        for directory in directories:
            assert directory.stat().st_uid == os.getuid()
            directory.chmod(stat_mode.S_IMODE(directory.stat().st_mode) | stat_mode.S_IWUSR | stat_mode.S_IXUSR)
        shutil.rmtree(root) if root.is_dir() else root.unlink()
    verified = {"verified_files": len(expected), "verified_bytes": sum(row["bytes"] for row in expected.values())}
    receipt = {**manifest, "verification": verified, "local_downloads_removed": True,
               "prior_attempt": "Archive fully transferred/hash-verified. Local removal refused before any deletion because the local stat variable shadowed the stat module. Reverified complete unchanged local/NAS file sets before this resumed removal.",
               "native_review_helper_preserved": Path("/tmp/d1_native_review.py").exists()}
    RECEIPT.write_text(json.dumps(receipt, indent=2) + "\n")
    print(json.dumps({"roots_removed": len(manifest["roots"]), **verified, "receipt": str(RECEIPT)}))


if __name__ == "__main__":
    main()
