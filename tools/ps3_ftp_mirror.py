#!/usr/bin/env python3
"""Mirror a PS3 FTP directory to a local directory.

The PS3 FTP servers commonly used on CFW are simple enough that full mirror
tools can be flaky. This helper shells out to curl for control/data transfers
and handles the recursive walk itself.
"""

from __future__ import annotations

import argparse
import pathlib
import posixpath
import subprocess
import sys
from dataclasses import dataclass
from urllib.parse import quote


@dataclass(frozen=True)
class Entry:
    name: str
    is_dir: bool
    size: int | None


def parse_args() -> argparse.Namespace:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--host", default="ps3", help="FTP host; default: ps3")
    parser.add_argument("--user", default="anonymous", help="FTP username")
    parser.add_argument("--password", default="", help="FTP password")
    parser.add_argument("--remote", required=True, help="Remote directory to mirror")
    parser.add_argument("--local", required=True, type=pathlib.Path, help="Local output directory")
    parser.add_argument("--force", action="store_true", help="Download even when local size already matches")
    return parser.parse_args()


def ftp_url(host: str, user: str, password: str, remote_path: str) -> str:
    auth = quote(user, safe="")
    if password:
        auth += ":" + quote(password, safe="")
    return f"ftp://{auth}@{host}{quote(remote_path, safe='/')}"


def run_curl(args: list[str]) -> subprocess.CompletedProcess[str]:
    return subprocess.run(
        ["curl", "--disable", "--retry", "8", "--retry-all-errors", "--retry-delay", "2", *args],
        check=True,
        text=True,
        encoding="utf-8",
        errors="replace",
        stdout=subprocess.PIPE,
        stderr=subprocess.PIPE,
    )


def list_entries(host: str, user: str, password: str, remote_dir: str) -> list[Entry]:
    result = run_curl(["--silent", "--show-error", ftp_url(host, user, password, remote_dir.rstrip("/") + "/")])
    lines = result.stdout.splitlines()
    entries: list[Entry] = []
    for line in lines:
        parts = line.split(maxsplit=8)
        if len(parts) < 9:
            continue
        name = parts[8]
        if name in {".", ".."}:
            continue
        size: int | None = None
        try:
            size = int(parts[4])
        except ValueError:
            pass
        entries.append(Entry(name=name, is_dir=parts[0].startswith("d"), size=size))
    return entries


def download_file(host: str, user: str, password: str, remote_path: str, local_path: pathlib.Path) -> None:
    tmp_path = local_path.with_name(local_path.name + ".part")
    subprocess.run(
        [
            "curl",
            "--disable",
            "--retry",
            "8",
            "--retry-all-errors",
            "--retry-delay",
            "2",
            "--fail",
            "--silent",
            "--show-error",
            "--output",
            str(tmp_path),
            ftp_url(host, user, password, remote_path),
        ],
        check=True,
    )
    tmp_path.replace(local_path)


def mirror_dir(
    host: str,
    user: str,
    password: str,
    remote_dir: str,
    local_dir: pathlib.Path,
    force: bool,
) -> tuple[int, int]:
    local_dir.mkdir(parents=True, exist_ok=True)
    files = 0
    bytes_written = 0
    for entry in list_entries(host, user, password, remote_dir):
        remote_path = posixpath.join(remote_dir, entry.name)
        local_path = local_dir / entry.name
        if entry.is_dir:
            child_files, child_bytes = mirror_dir(host, user, password, remote_path, local_path, force)
            files += child_files
            bytes_written += child_bytes
            continue

        if not force and entry.size is not None and local_path.exists() and local_path.stat().st_size == entry.size:
            print(f"skip same-size {remote_path}", flush=True)
            continue

        print(f"download {remote_path} -> {local_path}", flush=True)
        download_file(host, user, password, remote_path, local_path)
        files += 1
        bytes_written += local_path.stat().st_size
    return files, bytes_written


def main() -> int:
    args = parse_args()
    files, bytes_written = mirror_dir(
        args.host,
        args.user,
        args.password,
        args.remote.rstrip("/"),
        args.local,
        args.force,
    )
    print(f"mirrored files={files} bytes={bytes_written}", flush=True)
    return 0


if __name__ == "__main__":
    sys.exit(main())
