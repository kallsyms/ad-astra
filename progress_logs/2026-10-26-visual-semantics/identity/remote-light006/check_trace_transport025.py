#!/usr/bin/env python3
"""Offline packet-path and actual-procfs checks; never attach to an emulator."""

import contextlib
import hashlib
import importlib.util
import io
import json
import os
from pathlib import Path
import socket
import unittest.mock

import dump_contact_trace025 as guard


class FakeRemote:
    def __init__(self, supported):
        self.supported = supported
        self.packets = []
        self.closed = False

    def send(self, packet, **kwargs):
        self.packets.append(packet)
        if packet == "Qd1TraceCounts" or packet.startswith("Qd1TraceDump"):
            return "counts;0088ada4=0;00f5a700=0" if self.supported else ""
        if packet in ("qSupported", "?", "Hg0", "Hc0", "D"):
            return "OK"
        raise AssertionError(f"unexpected packet: {packet}")

    def close(self):
        self.closed = True


def main():
    tool = Path("/run/tools/rpcs3_rsp_probe.py")
    assert hashlib.sha256(tool.read_bytes()).hexdigest() == guard.TOOL_SHA256
    spec = importlib.util.spec_from_file_location("trace_tool025", tool)
    module = importlib.util.module_from_spec(spec)
    import sys
    sys.modules[spec.name] = module
    spec.loader.exec_module(module)
    args = ["memtrace-only", "--trace-dump-only", "--trace-no-default-memory",
            "--trace-dump-filter-pc", "0x0088ada4", "--trace-dump-filter-pc", "0x00f5a700",
            "--trace-dump-limit", "16", "--connect-deadline", "2", "--socket-timeout", "1"]
    runs = []
    expected = ["qSupported", "?", "Hg0", "Hc0", "Qd1TraceCounts",
                "Qd1TraceDump:0088ada4:10", "Qd1TraceDump:00f5a700:10", "D"]
    for supported in (True, False):
        remote = FakeRemote(supported)
        output = io.StringIO()
        with unittest.mock.patch.object(module, "connect_with_retry", return_value=remote), contextlib.redirect_stdout(output):
            result = module.main(args)
        wanted = list(expected)
        if not supported:
            wanted.insert(5, "Qd1TraceDump")
        assert result == 0 and remote.closed and remote.packets == wanted
        runs.append(dict(supported=supported, exit_code=result, packets=remote.packets,
                         stdout=output.getvalue(), limitation="Exit0 alone is not trace support"))
    # Test the exact Linux listener ownership join, without an RSP service/game.
    # Exclusive bind fails safely if any unexpected owner already uses this port.
    with socket.socket() as listener:
        listener.bind(("127.0.0.1", 2345))
        listener.listen(1)
        inode = guard.listener_inode(os.getpid())
        assert inode.isdecimal()
    try:
        guard.listener_inode(os.getpid())
    except RuntimeError as error:
        assert "unique loopback2345" in str(error)
        closed_refusal = str(error)
    else:
        raise AssertionError("closed listener accepted")
    print(json.dumps(dict(tool_sha256=guard.TOOL_SHA256, packet_runs=runs,
                          actual_procfs_listener=dict(pid=os.getpid(), inode=inode,
                                                      closed_refusal=closed_refusal),
                          live_transport_attachments=0), indent=2))


if __name__ == "__main__":
    main()
