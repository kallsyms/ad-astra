#!/usr/bin/env python3
"""Guard one existing dump-only RSP invocation; no tracing/debugger framework."""

import argparse
import hashlib
import json
import os
from pathlib import Path
import subprocess
import sys
import time

TOOL_SHA256 = "e24d9befb930b51060e198234978ecdbb882b175d395416feabadfe9d04bc3a9"
RUNTIME_SHA256 = "fe2b034f1315a1bb62523b91cf4f9fd8d81fdee1e04b03eca78029840087a12a"
UUID = "PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a"


def listener_inode(pid):
    # Linux procfs TCP tables expose listeners for this container namespace.
    rows = []
    for line in Path(f"/proc/{pid}/net/tcp").read_text().splitlines()[1:]:
        fields = line.split()
        if fields[1] == "0100007F:0929" and fields[3] == "0A":
            rows.append(fields[9])
    if len(rows) != 1:
        raise RuntimeError("unique loopback2345 listener required")
    owned = set()
    for fd in Path(f"/proc/{pid}/fd").iterdir():
        try:
            target = os.readlink(fd)
        except FileNotFoundError:
            continue
        if target.startswith("socket:["):
            owned.add(target[8:-1])
    if rows[0] not in owned:
        raise RuntimeError("RSP listener is not owned by qualified RPCS3")
    return rows[0]


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--pid", type=int, required=True)
    parser.add_argument("--start-ticks", type=int, required=True)
    parser.add_argument("--directory", type=Path, required=True)
    args = parser.parse_args()
    if args.pid <= 0 or args.start_ticks <= 0:
        parser.error("positive actual PID/start required")
    # Exclusive writable output is required before even a transport attachment.
    args.directory.mkdir(exist_ok=False)
    started = time.time()
    receipt = dict(pid=args.pid, start_ticks=args.start_ticks, started=started,
                   tool_sha256=TOOL_SHA256, attached=False)
    try:
        sys.path.insert(0, "/run/tools")
        from rpcs3_assist_probe import process_identity
        from rpcs3_transition_state import verify_peer
        from rpcs3ctl import PineClient

        if process_identity() != (args.pid, args.start_ticks):
            raise RuntimeError("owned process differs before transport")
        runtime = Path(f"/proc/{args.pid}/exe")
        with runtime.open("rb") as stream:
            if hashlib.file_digest(stream, "sha256").hexdigest() != RUNTIME_SHA256:
                raise RuntimeError("owned executable differs")
        environment = dict(entry.split(b"=", 1) for entry in
                           Path(f"/proc/{args.pid}/environ").read_bytes().split(b"\0") if b"=" in entry)
        if (environment.get(b"RPCS3_D1_GDB_NO_PAUSE_ON_ATTACH") != b"1"
                or environment.get(b"RPCS3_D1_TRACE") != b"0088ada4,00f5a700"):
            raise RuntimeError("exact no-pause/two-PC prearm environment required")
        tool = Path("/run/tools/rpcs3_rsp_probe.py")
        if hashlib.sha256(tool.read_bytes()).hexdigest() != TOOL_SHA256:
            raise RuntimeError("dump-only tool differs")
        client = PineClient(28012, timeout=0.5)

        def ownership():
            if process_identity() != (args.pid, args.start_ticks):
                raise RuntimeError("owned process token changed")
            verify_peer(28012, args.pid)
            if (client.query_string("id") != "NPUB31202"
                    or client.query_string("game-version") != "01.24"
                    or client.query_string("uuid") != UUID
                    or client.status()["status"] != "running"):
                raise RuntimeError("native identity/lifecycle changed")
            return listener_inode(args.pid)

        before = ownership()
        receipt.update(initial_owner=True, listener_inode=before)
        command = [sys.executable, str(tool), "memtrace-only", "--trace-dump-only",
                   "--trace-no-default-memory", "--trace-dump-filter-pc", "0x0088ada4",
                   "--trace-dump-filter-pc", "0x00f5a700", "--trace-dump-limit", "16",
                   "--connect-deadline", "2", "--socket-timeout", "1"]
        receipt.update(command=command, attached=True)
        with (args.directory / "trace.log").open("x") as log:
            result = subprocess.run(command, stdout=log, stderr=subprocess.STDOUT, timeout=12)
            log.flush()
            os.fsync(log.fileno())
        after = ownership()
        if after != before:
            raise RuntimeError("owned listener changed across dump")
        receipt.update(final_owner=True, exit_code=result.returncode,
                       status="captured" if result.returncode == 0 else "refused",
                       limits="Exit0 is transport only; counts/hits require independent validation")
    except Exception as error:
        receipt.update(status="refused", error_type=type(error).__name__, error=str(error))
    receipt["finished"] = time.time()
    trace = args.directory / "trace.log"
    if trace.exists():
        receipt["trace_sha256"] = hashlib.sha256(trace.read_bytes()).hexdigest()
    with (args.directory / "execution.json").open("x") as stream:
        json.dump(receipt, stream, indent=2)
        stream.write("\n")
        stream.flush()
        os.fsync(stream.fileno())
    print(json.dumps(receipt))
    return 0 if receipt["status"] == "captured" else 2


if __name__ == "__main__":
    raise SystemExit(main())
