"""Copy only stopped A's two owned RPCS3 compiled-cache roots for serial reuse."""

import hashlib
import json
from pathlib import Path
import subprocess

ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/environment-tower-state009")
CID = "3f100213ed398a2afe450d01980f6f08a1d9a5364cfdaace08a3ce1cab01a776"
SOURCE = {"client": "/run/client/rpcs3/cache", "xdg": "/root/.cache/rpcs3"}
PROGRAM = r'''
import pathlib,json,hashlib
roots={"client":"/run/client/rpcs3/cache","xdg":"/root/.cache/rpcs3"}
result={}
for name,directory in roots.items():
    folder=pathlib.Path(directory)
    rows=[]
    for p in sorted(folder.rglob("*")):
        assert not p.is_symlink(),str(p)
        if p.is_file():
            rows.append({"path":str(p.relative_to(folder)),"bytes":p.stat().st_size,
                         "sha256":hashlib.sha256(p.read_bytes()).hexdigest()})
    result[name]=rows
print(json.dumps(result))
'''


def native_stopped():
    result = subprocess.check_output(
        ["docker", "exec", CID, "python3", "/run/tools/rpcs3ctl.py", "status"], text=True)
    status = json.loads(result)
    assert status["processes"] == [] and status["tracked_pid"] is None


def source_manifest():
    return json.loads(subprocess.check_output(
        ["docker", "exec", CID, "python3", "-c", PROGRAM], text=True))


def main():
    native_stopped()
    before = source_manifest()
    target = ROOT / "compiled-cache-A015"
    target.mkdir()
    for name, directory in SOURCE.items():
        destination = target / name
        destination.mkdir()
        # Docker's daemon archive view returned an empty directory for this
        # tmpfs mount. Read the actual live namespace, after native shutdown.
        source = subprocess.Popen(
            ["docker", "exec", CID, "tar", "--format=posix", "-cf", "-", "-C", directory, "."],
            stdout=subprocess.PIPE)
        unpack = subprocess.run(["tar", "--no-same-owner", "-xf", "-", "-C", str(destination)],
                                stdin=source.stdout)
        source.stdout.close()
        assert source.wait() == 0 and unpack.returncode == 0
        for row in before[name]:
            file = destination / row["path"]
            assert file.stat().st_size == row["bytes"]
            assert hashlib.sha256(file.read_bytes()).hexdigest() == row["sha256"]
        assert sum(p.is_file() for p in destination.rglob("*")) == len(before[name])
    native_stopped()
    assert source_manifest() == before
    manifest = target / "source-manifest015.json"
    manifest.write_text(json.dumps(before, indent=2) + "\n")
    result = {
        "id": "cold-tower-owned-compiled-cache015", "native_stopped_before_and_after": True,
        "source_manifest_unchanged_during_copy": True,
        "source_CID": CID, "destination": str(target),
        "files": sum(len(rows) for rows in before.values()),
        "bytes": sum(row["bytes"] for rows in before.values() for row in rows),
        "manifest_sha256": hashlib.sha256(manifest.read_bytes()).hexdigest(),
        "scope": "Only A's private RPCS3 PPU/SPU/shader cache roots. No profile, dev_hdd1 game cache, DB, credentials, RAM or foreign cache copied. Same custom binary/ELF/Core+Video settings required for serial B/A2 reuse."}
    (ROOT / "owned-cache-export015.json").write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps(result))


if __name__ == "__main__":
    main()
