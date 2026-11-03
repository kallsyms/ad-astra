#!/usr/bin/env python3
"""Freeze the stopped owned run and select a unique next trace directory."""
import hashlib
import json
from pathlib import Path
import shutil

root = Path("/mnt/nas/srv/tmp/d1-visual-semantics-20261026/actors/trial-001")
source = root / "server/traces"
frozen = root / "server/traces-build4-frozen"
shutil.copytree(source, frozen)
hashes = {str(p.relative_to(frozen)): hashlib.sha256(p.read_bytes()).hexdigest()
          for p in frozen.rglob("*") if p.is_file()}
(root / "server/build4-trace-freeze.json").write_text(json.dumps({
    "original_unchanged": str(source), "frozen": str(frozen), "sha256": hashes,
}, indent=2) + "\n")

launcher = Path("/home/nickgregory/d1-visual-semantics-20261026/actors/start-server.sh")
backup = launcher.with_name("start-server-build4.sh")
with backup.open("x") as stream:
    stream.write(launcher.read_text())
text = launcher.read_text().replace(
    "cd /run/server\n",
    'cd /run/server\nTRACE_DIR=/run/evidence/server/traces-build5-run001\nmkdir -- "$TRACE_DIR"\n')
text = text.replace("d1-v2-server-actor-probe-build4", "d1-v2-server-actor-probe-build5")
text = text.replace("-trace-dir /run/evidence/server/traces ", '-trace-dir "$TRACE_DIR" ')
launcher.write_text(text)
print(json.dumps({"frozen_files": len(hashes), "trace_sha256": hashes.get("decrypted_bap.jsonl"),
                  "next_trace": "server/traces-build5-run001"}, indent=2))
