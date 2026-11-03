#!/usr/bin/env python3
"""Retain the bounded closed Sept11 counter trial remotely for source review."""

import hashlib
import io
import json
from pathlib import Path
import shlex
import subprocess
import tarfile


SOURCE = Path(".d1/runlogs/spinmetal-quest-a")
OUTPUT = "/mnt/nas/srv/tmp/d1-visual-semantics-20261026/infrastructure/spinmetal-history-20260911-001"
RECEIPT = Path("progress_logs/2026-10-26-visual-semantics/infrastructure/spinmetal-history-receipt.json")


def sha(path):
    with path.open("rb") as stream:
        return hashlib.file_digest(stream, "sha256").hexdigest()


def main():
    rows, excluded = [], []
    for path in sorted(SOURCE.rglob("*")):
        assert not path.is_symlink()
        if not path.is_file():
            continue
        if path.name.startswith("server.sqlite"):
            excluded.append(str(path.relative_to(SOURCE)))
            continue
        rows.append({"path": str(path.relative_to(SOURCE)), "bytes": path.stat().st_size,
                     "mtime_ns": path.stat().st_mtime_ns, "sha256": sha(path)})
    assert sum(row["bytes"] for row in rows) < 30_000_000
    manifest = {"source": str(SOURCE), "archive_host": "a3950x", "archive_path": OUTPUT,
                "files": rows, "omitted": excluded,
                "scope": "Closed Sept11 raw traces, screenshots, logs and private diagnostic source/requests for historical consumer provenance review. No current visual qualification or source equality implied.",
                "historical_log": "progress_logs/2026-09-11-spinmetal-quest-counters.md",
                "historical_log_sha256": sha(Path("progress_logs/2026-09-11-spinmetal-quest-counters.md")),
                "local_originals_unchanged": True, "database_credentials_omitted": True}
    extract = """
import pathlib,sys,tarfile
p=pathlib.Path(sys.argv[1]);p.mkdir(mode=0o700)
with tarfile.open(fileobj=sys.stdin.buffer,mode='r|') as a:
 for m in a:
  q=pathlib.PurePosixPath(m.name)
  assert not q.is_absolute() and '..' not in q.parts and m.isfile()
  a.extract(m,path=p,filter='data')
"""
    process = subprocess.Popen(["ssh", "a3950x", "python3 -c " + shlex.quote(extract) + " " + shlex.quote(OUTPUT)], stdin=subprocess.PIPE)
    with tarfile.open(fileobj=process.stdin, mode="w|") as archive:
        for row in rows:
            archive.add(SOURCE / row["path"], arcname=row["path"], recursive=False)
        data = json.dumps(manifest, indent=2).encode()
        info = tarfile.TarInfo("archive-manifest.json")
        info.size, info.mode = len(data), 0o400
        archive.addfile(info, io.BytesIO(data))
    process.stdin.close()
    assert process.wait() == 0
    verify = """
import hashlib,json,sys
from pathlib import Path
p=Path(sys.argv[1]);m=json.loads((p/'archive-manifest.json').read_text())
for r in m['files']:
 q=p/r['path'];assert q.stat().st_size==r['bytes']
 assert hashlib.file_digest(q.open('rb'),'sha256').hexdigest()==r['sha256']
 q.chmod(0o400)
print(json.dumps({'verified_files':len(m['files']),'verified_bytes':sum(r['bytes'] for r in m['files'])}))
"""
    result = subprocess.check_output(["ssh", "a3950x", "python3 -c " + shlex.quote(verify) + " " + shlex.quote(OUTPUT)])
    manifest["verification"] = json.loads(result)
    for row in rows:
        path = SOURCE / row["path"]
        assert path.stat().st_mtime_ns == row["mtime_ns"] and sha(path) == row["sha256"]
    RECEIPT.write_text(json.dumps(manifest, indent=2) + "\n")
    print(json.dumps({"archive": OUTPUT, **manifest["verification"], "omitted": excluded, "receipt": str(RECEIPT)}))


if __name__ == "__main__":
    main()
