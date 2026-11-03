"""Archive only the exact closed owned client layer and its recreation metadata."""

import hashlib
import json
from pathlib import Path
import stat
import subprocess
import sys
import tarfile


CID = "6c9649ca0ccec388e8145ca97b2658f6048f4678e993508df2f04ee9e831ca8f"
ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/actors/squad-placement-visible005")


def digest(path):
    hasher = hashlib.sha256()
    with path.open("rb") as stream:
        for block in iter(lambda: stream.read(1048576), b""):
            hasher.update(block)
    return hasher.hexdigest()


def main():
    value = json.loads(subprocess.check_output(["docker", "inspect", "--size", CID]))[0]
    if value["Id"] != CID or value["State"]["Running"] or value["State"]["Pid"]:
        raise RuntimeError("exact stopped owned client required")
    upper = Path(value["GraphDriver"]["Data"]["UpperDir"])
    metadata = ROOT / "evidence/closed-container105"
    metadata.mkdir(exist_ok=False)
    (metadata / "inspect.json").write_text(json.dumps(value, indent=2) + "\n")
    (metadata / "diff.txt").write_bytes(subprocess.check_output(["docker", "diff", CID]))
    entries, omitted = {}, []
    for directory, prefix in [(upper, "layer"), (metadata, "metadata")]:
        for source in [directory, *sorted(directory.rglob("*"))]:
            member = prefix if source == directory else prefix + "/" + source.relative_to(directory).as_posix()
            mode = source.lstat().st_mode
            if stat.S_ISSOCK(mode):
                omitted.append(dict(path=str(source), kind="nonrestorable_runtime_socket"))
                continue
            if source.is_symlink():
                item = dict(kind="symlink", target=str(source.readlink()))
            elif source.is_file():
                item = dict(kind="file", bytes=source.stat().st_size, sha256=digest(source))
            elif source.is_dir():
                item = dict(kind="directory")
            else:
                item = dict(kind="special", mode=mode, rdev=source.lstat().st_rdev)
            entries[member] = dict(source=str(source), **item)
    manifest = metadata / "manifest105.json"
    manifest.write_text(json.dumps(dict(container=CID, entries=entries, omitted=omitted,
        restore="Use metadata/inspect.json plus verified103 recipe/profile archive for supported Docker recreation. Layer files are retained evidence; never restore directly into Docker overlay directories."), indent=2) + "\n")
    with tarfile.open(fileobj=sys.stdout.buffer, mode="w|gz", compresslevel=3) as archive:
        for member, entry in entries.items():
            archive.add(entry["source"], arcname=member, recursive=False)
        archive.add(manifest, arcname="manifest105.json", recursive=False)


if __name__ == "__main__":
    main()
