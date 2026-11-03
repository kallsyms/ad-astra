#!/usr/bin/env python3
"""Guard the existing dump-only tool for one disclosed interpreter diagnostic."""

import argparse
import contextlib
import hashlib
import importlib.util
import json
import os
from pathlib import Path
import re
import signal
import sys
import time

from dump_contact_trace025 import TOOL_SHA256, RUNTIME_SHA256, UUID, listener_inode

CONTROL_PC = 0x005B3350
PCS = {CONTROL_PC, 0x0088ADA4, 0x00F5A700}
ENV_PCS = "005b3350,0088ada4,00f5a700"
CONTROL_START = 0x005B3350
# Current registered generated-response callback; event gate precedes transport.
CONTROL_WORDS = [0x7C0802A6, 0x487E56CD, 0xF821FF71, 0xF80100A0, 0x60FF0000,
                 0x30610070, 0x60BE0000, 0xA09F0000, 0x7C840734, 0x4BEBDBB5]


def arm_successes(log):
    return {int(value, 16) for value in re.findall(
        r"D1 prearmed tracepoint 0x([0-9a-fA-F]{8})\.", log)}


def qualified_counts(log):
    replies = [line.split(" -> ", 1)[1] for line in log.splitlines()
               if line.startswith("Qd1TraceCounts -> ")]
    if len(replies) != 1 or not replies[0].startswith("counts;"):
        raise RuntimeError("one supported counts reply required")
    entries = [entry.split("=", 1) for entry in replies[0].split(";")[1:]]
    if len(entries) != 3:
        raise RuntimeError("exact three-PC count set required")
    counts = {int(key, 16): int(value) for key, value in entries}
    if set(counts) != PCS or any(value < 0 for value in counts.values()):
        raise RuntimeError("unexpected trace count set/value")
    if counts[CONTROL_PC] <= 0:
        raise RuntimeError("positive executed control required")
    return counts


def require_continuity(previous, counts, pid, start_ticks):
    if (previous.get("status") != "captured"
            or (previous.get("pid"), previous.get("start_ticks")) != (pid, start_ticks)
            or previous.get("runtime_sha256") != RUNTIME_SHA256):
        raise RuntimeError("previous trace owner/result differs")
    old = {int(key, 16): value for key, value in previous["counts"].items()}
    if set(old) != PCS or old[CONTROL_PC] <= 0:
        raise RuntimeError("previous positive trace control missing")
    if any(counts[pc] < old[pc] for pc in PCS):
        raise RuntimeError("trace count reset across detach")


def invoke_tool(tool, args, ownership, detachments, on_connect=lambda: None):
    """Reuse the exact Remote implementation; inspect lifecycle only around D."""
    original_remote = tool.Remote

    class LifecycleRemote(original_remote):
        def __init__(self, *arguments, **kwargs):
            super().__init__(*arguments, **kwargs)
            on_connect()

        def send(self, packet, **kwargs):
            if packet != "D":
                return super().send(packet, **kwargs)
            record = {}
            detachments.append(record)
            try:
                record["before"] = ownership()
                reply = super().send(packet, **kwargs)
                record["after"] = ownership()
                return reply
            except Exception as error:
                record["error"] = str(error)
                raise

    tool.Remote = LifecycleRemote
    try:
        return tool.main(args)
    finally:
        tool.Remote = original_remote


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--pid", type=int, required=True)
    parser.add_argument("--start-ticks", type=int, required=True)
    parser.add_argument("--directory", type=Path, required=True)
    parser.add_argument("--phase", choices=("counts", "targets"), required=True)
    parser.add_argument("--previous", type=Path)
    args = parser.parse_args()
    if args.pid <= 0 or args.start_ticks <= 0:
        parser.error("positive actual process token required")
    if args.phase == "targets" and args.previous is None:
        parser.error("target capture requires previous positive/continuous receipt")
    args.directory.mkdir(exist_ok=False)
    receipt = dict(pid=args.pid, start_ticks=args.start_ticks, started=time.time(),
                   runtime_sha256=RUNTIME_SHA256, phase=args.phase,
                   mode="observer PPU Interpreter (static); SPU Recompiler (LLVM)",
                   tool_sha256=TOOL_SHA256, attached=False, detachments=[])
    try:
        sys.path.insert(0, "/run/tools")
        from rpcs3_assist_probe import process_identity
        from rpcs3_transition_state import verify_peer
        from rpcs3ctl import PineClient

        if process_identity() != (args.pid, args.start_ticks):
            raise RuntimeError("owned process differs before transport")
        with Path(f"/proc/{args.pid}/exe").open("rb") as stream:
            if hashlib.file_digest(stream, "sha256").hexdigest() != RUNTIME_SHA256:
                raise RuntimeError("owned executable differs")
        environment = dict(entry.split(b"=", 1) for entry in
                           Path(f"/proc/{args.pid}/environ").read_bytes().split(b"\0") if b"=" in entry)
        if (environment.get(b"RPCS3_D1_GDB_NO_PAUSE_ON_ATTACH") != b"1"
                or environment.get(b"RPCS3_D1_TRACE") != ENV_PCS.encode()):
            raise RuntimeError("exact no-pause/three-PC prearm required")
        log = Path("/run/client/rpcs3/RPCS3.log").read_text(errors="replace")
        if ("PPU Decoder: Interpreter (static)" not in log
                or "SPU Decoder: Recompiler (LLVM)" not in log):
            raise RuntimeError("disclosed PPU-static/SPU-LLVM diagnostic required")
        if arm_successes(log) != PCS:
            raise RuntimeError("actual exact three-PC arm success required")
        receipt["actual_arm_success"] = sorted(f"{pc:08x}" for pc in PCS)
        tool_path = Path("/run/tools/rpcs3_rsp_probe.py")
        if hashlib.sha256(tool_path.read_bytes()).hexdigest() != TOOL_SHA256:
            raise RuntimeError("existing dump-only tool differs")
        client = PineClient(28012, timeout=0.5)

        def ownership():
            if process_identity() != (args.pid, args.start_ticks):
                raise RuntimeError("owned process token changed")
            verify_peer(28012, args.pid)
            status = client.status()["status"]
            observed = dict(at=time.time(), status=status, listener_inode=listener_inode(args.pid))
            if (client.query_string("id") != "NPUB31202"
                    or client.query_string("game-version") != "01.24"
                    or client.query_string("uuid") != UUID or status != "running"):
                receipt.setdefault("lifecycle_refusals", []).append(observed)
                raise RuntimeError("owned native identity/lifecycle changed")
            return observed

        receipt["initial_owner"] = ownership()

        def verify_control_source():
            words = client.read_many([("read32", CONTROL_START + 4 * i)
                                      for i in range(len(CONTROL_WORDS))])
            receipt["control_code_bytes_requested"] = receipt.get("control_code_bytes_requested", 0) + 40
            if words != CONTROL_WORDS:
                raise RuntimeError("known control native instructions differ")

        verify_control_source()
        tool_args = ["memtrace-only", "--trace-dump-only", "--trace-no-default-memory",
                     "--connect-deadline", "2", "--socket-timeout", "1"]
        if args.phase == "counts":
            tool_args.append("--trace-counts-only")
        else:
            tool_args += ["--trace-dump-filter-pc", "0x0088ada4", "--trace-dump-filter-pc",
                          "0x00f5a700", "--trace-dump-limit", "16"]
        receipt["tool_args"] = tool_args
        spec = importlib.util.spec_from_file_location("contact_trace_existing028", tool_path)
        tool = importlib.util.module_from_spec(spec)
        sys.modules[spec.name] = tool
        spec.loader.exec_module(tool)

        def expired(signum, frame):
            raise TimeoutError("bounded dump deadline exceeded")

        previous_handler = signal.signal(signal.SIGALRM, expired)
        try:
            signal.setitimer(signal.ITIMER_REAL, 12)
            receipt["transport_attempted"] = True
            with (args.directory / "trace.log").open("x") as output:
                with contextlib.redirect_stdout(output), contextlib.redirect_stderr(output):
                    exit_code = invoke_tool(tool, tool_args, ownership, receipt["detachments"],
                                            lambda: receipt.update(attached=True))
                output.flush()
                os.fsync(output.fileno())
        finally:
            signal.setitimer(signal.ITIMER_REAL, 0)
            signal.signal(signal.SIGALRM, previous_handler)
        receipt["final_owner"] = ownership()
        verify_control_source()
        receipt["final_owner"] = ownership()
        if (exit_code != 0 or len(receipt["detachments"]) != 1
                or set(receipt["detachments"][0]) != {"before", "after"}):
            raise RuntimeError("dump result/detach observation incomplete")
        if any(observed["listener_inode"] != receipt["initial_owner"]["listener_inode"]
               for observed in (receipt["final_owner"], *receipt["detachments"][0].values())):
            raise RuntimeError("owned listener changed across dump/detach")
        counts = qualified_counts((args.directory / "trace.log").read_text())
        if args.previous:
            previous_bytes = args.previous.read_bytes()
            require_continuity(json.loads(previous_bytes), counts, args.pid, args.start_ticks)
            receipt["previous_sha256"] = hashlib.sha256(previous_bytes).hexdigest()
        receipt.update(status="captured", counts={f"{pc:08x}": counts[pc] for pc in sorted(PCS)})
    except Exception as error:
        receipt.update(status="refused", error_type=type(error).__name__, error=str(error))
    receipt["finished"] = time.time()
    trace = args.directory / "trace.log"
    if trace.exists():
        receipt["trace_sha256"] = hashlib.sha256(trace.read_bytes()).hexdigest()
    with (args.directory / "execution.json").open("x") as output:
        json.dump(receipt, output, indent=2)
        output.write("\n")
        output.flush()
        os.fsync(output.fileno())
    print(json.dumps(receipt))
    return 0 if receipt["status"] == "captured" else 2


if __name__ == "__main__":
    raise SystemExit(main())
