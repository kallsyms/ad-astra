"""Archive exact closed redundant F4 DB/bootstrap copies before bounded reclaim."""

import hashlib
import json
from pathlib import Path
import sys
import tarfile


OLD = Path("/home/nickgregory/d1-visual-semantics-20261026/actors/f4-immediate001")
ROOT = OLD.parent / "squad-placement-visible005"
RAM_COPY = Path("/run/user/1000/d1-lair-visible005-254/client/rpcs3/dev_hdd1")


def digest(path):
    hasher = hashlib.sha256()
    with path.open("rb") as stream:
        for block in iter(lambda: stream.read(1048576), b""):
            hasher.update(block)
    return hasher.hexdigest()


def main():
    bootstrap = OLD / "client/rpcs3/dev_hdd1"
    files = [OLD / "server/prepared004.sqlite", OLD / "server/earned-source.sqlite"]
    bootstrap_files = sorted(path for path in bootstrap.rglob("*") if path.is_file())
    if len(bootstrap_files) != 17 or any(path.is_symlink() for path in bootstrap_files):
        raise RuntimeError("exact seventeen regular bootstrap files required")
    entries, clones = {}, []
    for path in files + bootstrap_files:
        relative = path.relative_to(OLD)
        member = "f4-immediate001/" + relative.as_posix()
        sha = digest(path)
        entry = dict(source=str(path), kind="file", bytes=path.stat().st_size,
                     allocated_bytes=path.stat().st_blocks * 512, sha256=sha)
        entries[member] = entry
        if path in bootstrap_files:
            copy = RAM_COPY / path.relative_to(bootstrap)
            if not copy.is_file() or digest(copy) != sha or digest(path) != sha:
                raise RuntimeError("independent own RAM bootstrap differs")
            clones.append(dict(source=str(path), clone=str(copy), sha256=sha))
    manifest = ROOT / "evidence/headroom106-source.json"
    with manifest.open("x") as stream:
        json.dump(dict(entries=entries, own_RAM_bootstrap=clones,
                       preservation="Actual F4 server.sqlite, small journals/proofs, profiles and all other files remain. Source paths restore from their exact archive member; no package/game canonical source is removed."), stream, indent=2)
        stream.write("\n")
    with tarfile.open(fileobj=sys.stdout.buffer, mode="w|gz", compresslevel=3) as archive:
        for member, entry in entries.items():
            archive.add(entry["source"], arcname=member, recursive=False)
        archive.add(manifest, arcname="headroom106-source.json", recursive=False)


if __name__ == "__main__":
    main()
