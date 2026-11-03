"""Stream this exact closed runtime to the verified NAS receiver."""

import hashlib
import json
from pathlib import Path
import subprocess
import sys
import tarfile


ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/actors/squad-placement-seed004")
RAM = Path("/run/user/1000/d1-lair-placement004-254")


def sha256(path):
    hasher = hashlib.sha256()
    with path.open("rb") as stream:
        for chunk in iter(lambda: stream.read(1024 * 1024), b""):
            hasher.update(chunk)
    return hasher.hexdigest()


def main():
    for name in ("d1-actors-lair-placement004-client", "d1-actors-lair-placement004-server"):
        state = json.loads(subprocess.check_output(["docker", "inspect", name]))[0]["State"]
        if state["Running"] or state["Pid"]:
            raise RuntimeError("owned runtime must be closed before archive")
    entries = {}
    selections = [(ROOT / "evidence", "persistent/evidence"),
                  (ROOT / "server", "persistent/server"),
                  (ROOT / "route-tools", "persistent/route-tools")]
    selections += [(path, "persistent/" + path.name) for path in sorted(ROOT.iterdir())
                   if path.is_file() and not path.is_symlink() and path.suffix in (".json", ".py", ".sh", ".log")]
    selections += [(RAM / name, "ram/" + name) for name in ("client", "cache", "observers", "bin")]
    for source, prefix in selections:
        paths = [source]
        if source.is_dir():
            paths += sorted(source.rglob("*"))
        for path in paths:
            member = prefix if path == source else prefix + "/" + path.relative_to(source).as_posix()
            if member in entries:
                raise RuntimeError("duplicate archive member")
            if path.is_symlink():
                item = dict(kind="symlink", target=str(path.readlink()))
            elif path.is_file():
                item = dict(kind="file", bytes=path.stat().st_size, sha256=sha256(path))
            elif path.is_dir():
                item = dict(kind="directory")
            else:
                # Runtime Unix sockets have no restorable file contents.
                continue
            entries[member] = dict(source=str(path), **item)
    manifest = ROOT / "closed-source069.json"
    with manifest.open("x") as stream:
        json.dump(dict(entries=entries, omitted="Unix sockets only; symlinks retained without following external game mounts."),
                  stream, indent=2)
        stream.write("\n")
    with tarfile.open(fileobj=sys.stdout.buffer, mode="w|gz", compresslevel=3) as archive:
        for member, entry in entries.items():
            archive.add(entry["source"], arcname=member, recursive=False)
        archive.add(manifest, arcname="closed-source069.json", recursive=False)


if __name__ == "__main__":
    main()
