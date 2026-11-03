#!/usr/bin/env python3
"""Retain released reviews and two closed historical runs before local removal."""

import datetime
import hashlib
import io
import json
import os
from pathlib import Path
import shlex
import shutil
import subprocess
import sys
import tarfile


BASE = Path(__file__).resolve().parent
REPO = BASE.parents[2]
REMOTE = "/mnt/nas/srv/tmp/d1-visual-semantics-20261026/infrastructure/local-review-cleanup-011"
RECEIPT = BASE / "local-review-cleanup-011.json"
REVIEW_NAMES = [
    "d1-root-quest-history-review", "d1-root-director-playlist-review",
    "d1-root-director-nightfall-review", "d1-root-rewards-review",
    "d1-root-primary-review", "d1-root-crota-shield-review",
    "d1-root-compact-inspect-review", "d1-root-warsat-history-review",
    "d1-root-saber-attachment-review", "d1-root-primary002-review",
]
HISTORICAL_NAMES = ["shadow-trial2-20261009", "native-dark-20261002"]
PROTECTED = [
    Path("/tmp/d1_native_review.py"), Path("/tmp/d1-root-material-menu-review"),
    Path("/tmp/d1-root-p09-baseline020.png"), Path("/tmp/d1-root-p12-review"),
    Path("/tmp/d1-root-world-stat-review"), REPO / ".d1/runlogs/pkg-merged-packages-hard",
]


def digest(path):
    with path.open("rb") as stream:
        return hashlib.file_digest(stream, "sha256").hexdigest()


def ssh_python(code, *arguments, **kwargs):
    command = "python3 -c " + shlex.quote(code)
    command += "".join(" " + shlex.quote(str(arg)) for arg in arguments)
    return subprocess.run(["ssh", "a3950x", command], check=True, **kwargs)


def require_unused(roots):
    for root in roots:
        result = subprocess.run(["lsof", "-nP", "+D", str(root)], capture_output=True, text=True)
        assert result.returncode == 1 and not result.stdout, (root, result.stdout, result.stderr)


def main():
    assert not RECEIPT.exists(), "refuse overwriting a completed cleanup receipt"
    roots = [(Path("/tmp") / name, "reviews/" + name) for name in REVIEW_NAMES]
    roots += [(REPO / ".d1/runlogs" / name, "runlogs/" + name) for name in HISTORICAL_NAMES]
    assert all(root.is_dir() and not root.is_symlink() for root, _ in roots)
    assert all(path.exists() for path in PROTECTED)
    require_unused([root for root, _ in roots])
    rows = []
    for root, prefix in roots:
        for path in sorted(root.rglob("*")):
            assert not path.is_symlink(), path
            if not path.is_file():
                assert path.is_dir(), path
                continue
            info = path.stat()
            assert info.st_uid == os.getuid(), path
            rows.append({"local_path": str(path), "archive_path": prefix + "/" + str(path.relative_to(root)),
                         "bytes": info.st_size, "mtime_ns": info.st_mtime_ns,
                         "mode": info.st_mode & 0o777, "sha256": digest(path)})
    manifest = {
        "created_utc": datetime.datetime.now(datetime.timezone.utc).isoformat(),
        "authorization": "Root released these completed review copies and authorized reversible archive of clearly closed historical run directories to restore at least about500MiB headroom.",
        "archive_host": "a3950x", "archive_path": REMOTE,
        "roots": [{"local_path": str(root), "archive_prefix": prefix} for root, prefix in roots],
        "files": rows, "protected_paths": [str(path) for path in PROTECTED],
        "process_preflight": "lsof +D returned1 with empty stdout for every exact root before transfer; rechecked before deletion.",
        "historical_closure_evidence": [
            ".d1/runlogs/shadow-trial2-20261009/final-preservation/status-after-stop.json",
            ".d1/runlogs/native-dark-20261002/j-cleanup.json",
        ],
        "limits": "All files, scripts, DB/WAL/SHM, media and compact derivatives copied verbatim. No game, build, active log, session history, protected package or owner file is modified.",
    }
    remote_extract = """
import pathlib,sys,tarfile
root=pathlib.Path(sys.argv[1]);root.mkdir(mode=0o700)
with tarfile.open(fileobj=sys.stdin.buffer,mode='r|') as archive:
 for member in archive:
  relative=pathlib.PurePosixPath(member.name)
  assert not relative.is_absolute() and '..' not in relative.parts
  assert member.isfile() or member.isdir()
  archive.extract(member,path=root,filter='data')
"""
    assert sys.argv[1:] in [[], ["--resume-transferred-copy"]]
    if sys.argv[1:]:
        read_manifest = "import pathlib,sys;print((pathlib.Path(sys.argv[1])/'archive-manifest.json').read_text())"
        transferred = json.loads(ssh_python(read_manifest, REMOTE, capture_output=True, text=True).stdout)
        assert transferred["roots"] == manifest["roots"] and transferred["files"] == rows
        assert transferred["archive_path"] == REMOTE and transferred["archive_host"] == "a3950x"
        manifest = transferred
    else:
        command = "python3 -c " + shlex.quote(remote_extract) + " " + shlex.quote(REMOTE)
        process = subprocess.Popen(["ssh", "a3950x", command], stdin=subprocess.PIPE)
        try:
            with tarfile.open(fileobj=process.stdin, mode="w|") as archive:
                for root, prefix in roots:
                    archive.add(root, arcname=prefix, recursive=True)
                data = (json.dumps(manifest, indent=2) + "\n").encode()
                info = tarfile.TarInfo("archive-manifest.json")
                info.size, info.mode = len(data), 0o400
                archive.addfile(info, io.BytesIO(data))
        finally:
            process.stdin.close()
        assert process.wait() == 0, "transfer failed; local files retained"
    remote_verify = r"""
import hashlib,json,pathlib,sys
root=pathlib.Path(sys.argv[1]);m=json.loads((root/'archive-manifest.json').read_text())
actual={str(p.relative_to(root)) for p in root.rglob('*') if p.is_file()}
assert actual=={r['archive_path'] for r in m['files']}|{'archive-manifest.json'}
for row in m['files']:
 p=root/row['archive_path'];assert p.stat().st_size==row['bytes']
 with p.open('rb') as f:assert hashlib.file_digest(f,'sha256').hexdigest()==row['sha256'],row['archive_path']
 p.chmod(0o400)
result={'verified_files':len(m['files']),'verified_bytes':sum(r['bytes'] for r in m['files'])}
(root/'verification.json').write_text(json.dumps(result,indent=2)+'\n');print(json.dumps(result))
"""
    verification = json.loads(ssh_python(remote_verify, REMOTE, capture_output=True, text=True).stdout)
    require_unused([root for root, _ in roots])
    expected = {row["local_path"]: row for row in rows}
    actual = {str(path) for root, _ in roots for path in root.rglob("*") if path.is_file()}
    assert actual == expected.keys(), "local file set changed; retain originals"
    for name, row in expected.items():
        path = Path(name)
        assert path.stat().st_mtime_ns == row["mtime_ns"] and digest(path) == row["sha256"], name
    before = shutil.disk_usage(REPO).free
    redirects = []
    for root, prefix in roots:
        for directory in [root] + [p for p in root.rglob("*") if p.is_dir()]:
            assert directory.stat().st_uid == os.getuid()
            directory.chmod((directory.stat().st_mode & 0o777) | 0o700)
        shutil.rmtree(root)
        if prefix.startswith("runlogs/"):
            root.mkdir()
            redirect = {"original_local_path": str(root), "archive_host": "a3950x",
                        "archive_path": REMOTE + "/" + prefix,
                        "manifest_path": REMOTE + "/archive-manifest.json",
                        "verification_path": REMOTE + "/verification.json",
                        "receipt": str(RECEIPT.relative_to(REPO)),
                        "limit": "Historical run archived verbatim; no semantic status or original provenance changed."}
            (root / "NAS-ARCHIVE.json").write_text(json.dumps(redirect, indent=2) + "\n")
            redirects.append(str((root / "NAS-ARCHIVE.json").relative_to(REPO)))
    receipt = {**manifest, "verification": verification, "local_duplicates_removed": True,
               "historical_run_redirects": redirects, "free_bytes_before_deletion": before,
               "free_bytes_after": shutil.disk_usage(REPO).free,
               "protected_paths_preserved": {str(path): path.exists() for path in PROTECTED}}
    RECEIPT.write_text(json.dumps(receipt, indent=2) + "\n")
    print(json.dumps({"receipt": str(RECEIPT.relative_to(REPO)), **verification,
                      "free_bytes_after": receipt["free_bytes_after"]}))


if __name__ == "__main__":
    main()
