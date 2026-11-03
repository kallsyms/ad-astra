"""Restore this stopped private clone's exact pretrial audio configuration."""

import hashlib
import json
from pathlib import Path
import shutil
import subprocess


ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/actors/squad-placement-view006")
RAM = Path("/run/user/1000/d1-lair-view006-254")


def main():
    client = json.loads(subprocess.check_output(["docker", "inspect", "d1-actors-lair-view006-client"]))[0]
    if client["State"]["Running"] or client["State"]["Pid"]:
        raise RuntimeError("private client must be stopped before config restoration")
    output = ROOT / "evidence/audio-restore110.json"
    if output.exists():
        raise RuntimeError("preserve the original audio restoration receipt")
    rows = []
    for row in json.loads((ROOT / "evidence/clone107.json").read_text())["audio"]:
        original = Path(row["original"])
        target = RAM / "client/rpcs3" / row["relative_path"]
        if not original.is_relative_to(RAM / "audio-original107") or not target.is_relative_to(RAM / "client/rpcs3"):
            raise RuntimeError("foreign config path")
        data = original.read_bytes()
        if hashlib.sha256(data).hexdigest() != row["original_sha256"]:
            raise RuntimeError("original config changed")
        before = hashlib.sha256(target.read_bytes()).hexdigest()
        shutil.copy2(original, target)
        after = hashlib.sha256(target.read_bytes()).hexdigest()
        if after != row["original_sha256"]:
            raise RuntimeError("config restore differs")
        rows.append(dict(path=str(target), before_sha256=before, restored_sha256=after))
    output.write_text(json.dumps(dict(status="restored", configs=rows), indent=2) + "\n")
    print(output.read_text())


if __name__ == "__main__":
    main()
