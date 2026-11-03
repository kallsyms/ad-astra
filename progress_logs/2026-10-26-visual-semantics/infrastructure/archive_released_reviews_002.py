#!/usr/bin/env python3
"""Retain and remove only the next explicitly released root review copies."""

import importlib.util
import json
import os
from pathlib import Path
import shlex
import shutil
import stat
import subprocess
import sys


def main():
    helper = Path(__file__).with_name("archive_review_downloads.py")
    spec = importlib.util.spec_from_file_location("review_archive", helper)
    archive = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(archive)
    archive.NAMES = [
        "d1-root-fraction-world-review", "d1-root-fraction-selected-review",
        "d1-root-body-hit-review", "d1-root-ghost-review", "d1-root-lifecycle-review",
        "d1-root-emote-review", "d1-root-cinematic006-review", "d1-root-armor-review",
        "d1-root-stats011-review", "d1-root-stats012-review", "d1-root-actor7-review",
        "d1-root-actor7-files.txt", "d1-root-horn-review", "d1-root-player-level-review",
    ]
    archive.REMOTE = "/mnt/nas/srv/tmp/d1-visual-semantics-20261026/infrastructure/local-review-cleanup-002"
    archive.RECEIPT = helper.with_name("local-review-cleanup-002.json")
    if "--finish-verified-archive" not in sys.argv:
        archive.main()
        return

    # The first deletion refused read-only download directories. Retain that
    # failure, reverify the complete archive and local bytes, then make only
    # this explicitly released copy's owned directories removable.
    code = """
import hashlib,json
from pathlib import Path
p=Path(REMOTE)
m=json.loads((p/'download-manifest.json').read_text())
for r in m['files']:
 q=p/r['path']
 assert q.stat().st_size==r['bytes']
 assert hashlib.file_digest(q.open('rb'),'sha256').hexdigest()==r['sha256']
print(json.dumps(m))
""".replace("REMOTE", repr(archive.REMOTE))
    result = subprocess.run(["ssh", "a3950x", "python3 -c " + shlex.quote(code)],
                            capture_output=True, text=True, check=True)
    manifest = json.loads(result.stdout)
    assert {Path(root).name for root in manifest["roots"]} <= set(archive.NAMES)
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
        assert path.stat().st_size == row["bytes"] and archive.sha(path) == row["sha256"]
    for root_text in manifest["roots"]:
        root = Path(root_text)
        directories = [root] + [p for p in root.rglob("*") if p.is_dir()] if root.is_dir() else []
        for directory in directories:
            assert directory.stat().st_uid == os.getuid()
            directory.chmod(stat.S_IMODE(directory.stat().st_mode) | stat.S_IWUSR | stat.S_IXUSR)
        shutil.rmtree(root) if root.is_dir() else root.unlink()
    receipt = {**manifest, "local_downloads_removed": True,
               "verification": {"verified_files": len(expected), "verified_bytes": sum(r["bytes"] for r in expected.values())},
               "prior_attempt": "All NAS files verified; initial removal refused read-only owned download directories before receipt creation. Reverified archive and unchanged full local file set before adding owner write permission to only these released directories.",
               "native_review_helper_preserved": Path("/tmp/d1_native_review.py").exists()}
    archive.RECEIPT.write_text(json.dumps(receipt, indent=2) + "\n")
    print(json.dumps({"roots_removed": len(manifest["roots"]), **receipt["verification"], "receipt": str(archive.RECEIPT)}))


if __name__ == "__main__":
    main()
