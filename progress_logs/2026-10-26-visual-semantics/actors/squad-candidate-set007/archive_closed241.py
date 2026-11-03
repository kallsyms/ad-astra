"""Stream this exact closed runtime to the verified NAS receiver."""

import hashlib
import json
from pathlib import Path
import subprocess
import sys
import tarfile


ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/actors/squad-candidate-visible203")
RAM = Path("/run/user/1000/d1-crota-candidate203-252")


def sha256(path):
    hasher = hashlib.sha256()
    with path.open("rb") as stream:
        for chunk in iter(lambda: stream.read(1024 * 1024), b""):
            hasher.update(chunk)
    return hasher.hexdigest()


def main():
    for name in ("d1-actors-crota-candidate203-client", "d1-actors-crota-candidate203-server"):
        state = json.loads(subprocess.check_output(["docker", "inspect", name]))[0]["State"]
        if state["Running"] or state["Pid"]:
            raise RuntimeError("owned runtime must be closed before archive")
    entries = {}
    omitted_unreadable = []
    selections = [(ROOT / "evidence", "persistent/evidence"),
                  (ROOT / "server", "persistent/server"),
                  (ROOT / "frozen-tools", "persistent/frozen-tools")]
    selections += [(path, "persistent/" + path.name) for path in sorted(ROOT.iterdir())
                   if path.is_file() and not path.is_symlink() and path.suffix in (".json", ".py", ".sh", ".log", ".txt", ".md", ".d1script")]
    selections += [(RAM / name, "ram/" + name) for name in ("client", "cache", "observers", "bin", "native", "observations", "traces", "tools")]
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
                try:
                    item = dict(kind="file", bytes=path.stat().st_size, sha256=sha256(path))
                except PermissionError:
                    if path != ROOT / "evidence/client/pulse.log":
                        raise
                    omitted_unreadable.append(dict(path=str(path), bytes=path.stat().st_size,
                                                   reason="closed root-owned PulseAudio diagnostic log; original retained"))
                    continue
            elif path.is_dir():
                item = dict(kind="directory")
            else:
                # Runtime Unix sockets have no restorable file contents.
                continue
            entries[member] = dict(source=str(path), **item)
    manifest = ROOT / "closed-source241.private.json"
    with manifest.open("x") as stream:
        json.dump(dict(entries=entries, omitted="Unix sockets and explicitly listed unreadable diagnostic log; symlinks retained without following game mounts.", omitted_unreadable=omitted_unreadable),
                  stream, indent=2)
        stream.write("\n")
    with tarfile.open(fileobj=sys.stdout.buffer, mode="w|gz", compresslevel=3) as archive:
        for member, entry in entries.items():
            archive.add(entry["source"], arcname=member, recursive=False)
        archive.add(manifest, arcname="closed-source241.private.json", recursive=False)


if __name__ == "__main__":
    main()
