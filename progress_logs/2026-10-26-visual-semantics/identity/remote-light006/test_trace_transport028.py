"""Actual pinned helper path plus independent readiness/lifecycle fixtures."""

import contextlib
import hashlib
import importlib.util
import io
import json
from pathlib import Path
import sys
import unittest

import dump_contact_trace028 as probe


class FakeRemote:
    instances = []

    def __init__(self, host, port, timeout):
        self.packets = []
        self.closed = False
        self.instances.append(self)

    def send(self, packet, **kwargs):
        self.packets.append(packet)
        if packet == "Qd1TraceCounts" or packet.startswith("Qd1TraceDump"):
            return "counts;005b3350=27;0088ada4=1;00f5a700=1"
        if packet in ("qSupported", "?", "Hg0", "Hc0", "D"):
            return "OK"
        raise AssertionError(f"unexpected packet:{packet}")

    def close(self):
        self.closed = True


class TransportTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        root = Path("/run/tools") if Path("/run/tools").is_dir() else Path(__file__).resolve().parents[4] / "tools"
        path = root / "rpcs3_rsp_probe.py"
        if hashlib.sha256(path.read_bytes()).hexdigest() != probe.TOOL_SHA256:
            raise RuntimeError("pinned tool mismatch")
        spec = importlib.util.spec_from_file_location("trace_helper_test028", path)
        cls.tool = importlib.util.module_from_spec(spec)
        sys.modules[spec.name] = cls.tool
        spec.loader.exec_module(cls.tool)

    def test_control_instructions_match_independent_pristine_boot_fixture(self):
        source = json.loads(Path(__file__).with_name("positive-control-source028.json").read_bytes())
        expected = bytes.fromhex(source["windows"][0]["hex"])
        self.assertEqual(expected, bytes.fromhex(source["windows"][1]["hex"]))
        self.assertEqual(b"".join(value.to_bytes(4, "big") for value in probe.CONTROL_WORDS), expected)
        self.assertEqual(probe.CONTROL_START, int(source["windows"][0]["start"], 16))

    def test_request_placeholders_are_not_arm_or_execution(self):
        requested = "D1 prearm requested 3 tracepoint(s) from RPCS3_D1_TRACE."
        self.assertEqual(probe.arm_successes(requested), set())
        actual = "\n".join(f"D1 prearmed tracepoint 0x{pc:08x}." for pc in probe.PCS)
        self.assertEqual(probe.arm_successes(actual), probe.PCS)
        for reply in ("counts", "counts;005b3350=0;0088ada4=0;00f5a700=0",
                      "counts;005b3350=27;0088ada4=1", "counts;005b3350=27;0088ada4=1;00f5a700=1;00001234=1"):
            with self.subTest(reply=reply), self.assertRaises(RuntimeError):
                probe.qualified_counts(f"Qd1TraceCounts -> {reply}\n")

    def test_same_owner_detach_continuity(self):
        prior = dict(status="captured", pid=10, start_ticks=20, runtime_sha256=probe.RUNTIME_SHA256,
                     counts={"005b3350": 27, "0088ada4": 1, "00f5a700": 1})
        counts = {probe.CONTROL_PC: 28, 0x88ADA4: 2, 0xF5A700: 2}
        probe.require_continuity(prior, counts, 10, 20)
        with self.assertRaisesRegex(RuntimeError, "owner/result"):
            probe.require_continuity(prior, counts, 10, 21)
        counts[probe.CONTROL_PC] = 0
        with self.assertRaisesRegex(RuntimeError, "reset"):
            probe.require_continuity(prior, counts, 10, 20)

    def test_actual_tool_counts_and_targets_have_only_expected_packets(self):
        original_remote = self.tool.Remote
        self.tool.Remote = FakeRemote
        try:
            for phase in ("counts", "targets"):
                args = ["memtrace-only", "--trace-dump-only", "--trace-no-default-memory"]
                expected = ["qSupported", "?", "Hg0", "Hc0", "Qd1TraceCounts"]
                if phase == "counts":
                    args.append("--trace-counts-only")
                else:
                    args += ["--trace-dump-filter-pc", "0x0088ada4", "--trace-dump-filter-pc", "0x00f5a700", "--trace-dump-limit", "16"]
                    expected += ["Qd1TraceDump:0088ada4:10", "Qd1TraceDump:00f5a700:10"]
                expected.append("D")
                detachments, connections = [], []
                def owner():
                    return dict(status="running", listener_inode="123")
                with contextlib.redirect_stdout(io.StringIO()):
                    result = probe.invoke_tool(self.tool, args, owner, detachments, lambda: connections.append(True))
                self.assertEqual(result, 0)
                self.assertEqual(FakeRemote.instances[-1].packets, expected)
                self.assertTrue(FakeRemote.instances[-1].closed)
                self.assertEqual(connections, [True])
                self.assertEqual(set(detachments[0]), {"before", "after"})
        finally:
            self.tool.Remote = original_remote

    def test_swallowed_tool_detach_failure_retains_incomplete_observation(self):
        original_remote = self.tool.Remote
        self.tool.Remote = FakeRemote
        calls, detachments = [], []
        def owner():
            calls.append(True)
            if len(calls) == 2:
                raise RuntimeError("paused at detach")
            return dict(status="running", listener_inode="123")
        try:
            with contextlib.redirect_stdout(io.StringIO()), contextlib.redirect_stderr(io.StringIO()):
                result = probe.invoke_tool(self.tool, ["memtrace-only", "--trace-dump-only", "--trace-no-default-memory", "--trace-counts-only"], owner, detachments)
        finally:
            self.tool.Remote = original_remote
        self.assertEqual(result, 0)  # Existing helper catches detach exceptions.
        self.assertEqual(detachments[0]["error"], "paused at detach")
        self.assertNotEqual(set(detachments[0]), {"before", "after"})


if __name__ == "__main__":
    unittest.main()
