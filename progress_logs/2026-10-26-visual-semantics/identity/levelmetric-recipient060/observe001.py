"""One five-second F12 virtual-caller observation using the qualified framework."""

import argparse
import contextlib
import hashlib
import importlib.util
import json
from pathlib import Path
import re
import sys
import time

from read_binding001 import CODE, UUID, snapshot


PCS = (0x005AE46C, 0x005AE49C)


def saved_lr_offset():
    instruction = CODE[0x005AE478]
    if instruction >> 26 != 62 or (instruction >> 21) & 31 or (instruction >> 16) & 31 != 1 or instruction & 3:
        raise ValueError("expected native std r0,displacement(r1)")
    displacement = instruction & 0xFFFC
    return displacement - 0x10000 if displacement & 0x8000 else displacement


def require_static_decoder(text):
    # Same effective-configuration gate as the proven Performance017 caller.
    if "invalid enum or integer" in text:
        raise ValueError("RPCS3 rejected a configured enum")
    parts = text.split("Used configuration:", 1)
    if len(parts) != 2:
        raise ValueError("effective boot configuration is unavailable")
    config = parts[1].split("Boot path:", 1)[0]
    if ("  PPU Decoder: Interpreter (static)\n" not in config
            or "  SPU Decoder: Recompiler (LLVM)\n" not in config):
        raise ValueError("actual PPU static/SPU LLVM diagnostic required")


def trace_arguments(binding):
    character = int(binding["character"], 16)
    high, low = character >> 32, character & 0xFFFFFFFF
    entry, result = PCS
    args = ["identity-levelmetric060", "--trace-only", "--trace-no-default-memory",
            "--trace-dump-on-sigusr1", "--wait-timeout", "5", "--timeout-ok",
            "--resume-target-on-exit", "--trace-dump-limit", "16"]
    conditions = [(entry, "r3", 0, 0x013ECEE8),
                  (entry, "r4", 0, high), (entry, "r4", 4, low),
                  (result, "r1", 0x74, high), (result, "r1", 0x78, low)]
    for pc, register, offset, value in conditions:
        args += ["--trace-memory-condition", f"{pc:#x}:{register}:{offset:#x}:{value:#x}"]
    args += ["--trace-condition", f"{result:#x}:r3:{binding['selected_state']:#x}"]
    for pc, register, offset, size in (
            (entry, "r4", 0, 8), (result, "r1", 0x74, 12),
            (result, "r3", 0x34, 4), (result, "r1", saved_lr_offset(), 8)):
        args += ["--trace-memory-rule", f"{pc:#x}:{register}:{offset:#x}:{size:#x}"]
    for pc in PCS:
        args += ["--trace-dump-filter-pc", hex(pc)]
    return args


def require_framework_success(code, text):
    if code != 0 or "Traceback" in text or re.search(r"-> E[0-9a-fA-F]{2}\b", text):
        raise ValueError("trace framework failed; no caller result is qualified")
    for pc in PCS:
        line = f"Qd1TraceAdd:{pc:08x} (identity LevelMetric {pc:08x}) -> OK"
        if line not in text:
            raise ValueError("a required tracepoint registration is missing")
    for prefix, count in (("Qd1TraceMemCond:", 5), ("Qd1TraceCond:", 1),
                          ("Qd1TraceMemAdd:", 4)):
        lines = [line for line in text.splitlines() if line.startswith(prefix)]
        if len(lines) != count or any(not line.endswith(" -> OK") for line in lines):
            raise ValueError("a required trace condition or capture was not accepted")
    if ("trace SIGUSR1 trigger armed" not in text
            or "Qd1TraceRemoveAll -> OK" not in text):
        raise ValueError("trace ready/removal boundary is incomplete")
    counts = {}
    for pc in PCS:
        if f"Qd1TraceDump:{pc:08x}:10 -> counts" not in text:
            raise ValueError("a selected-PC dump is missing")
        match = re.search(rf";{pc:08x}=(\d+)(?:[;|\s]|$)", text)
        if match is None:
            raise ValueError("a selected-PC count is missing")
        counts[f"{pc:08x}"] = int(match[1])
    return counts


def same_owner(before, after):
    fields = ("character", "guardian", "metadata_row", "full_player_handle", "F12_handle",
              "F12_resource", "selected_handle", "selected_offset", "selected_state",
              "selected_mode", "pool_words")
    if any(before[field] != after[field] for field in fields):
        raise ValueError("selected F12 owner, lifecycle or getter buffer changed")


def cleanup_partial_registration(rsp, guard):
    """Remove instrumentation from this same process after a partial refusal."""
    guard(allow_paused=True)
    remote = rsp.Remote("127.0.0.1", 2345, 1.0)
    try:
        removed = remote.send("Qd1TraceRemoveAll", timeout=1.0)
        if removed != "OK":
            raise ValueError("partial tracepoint cleanup was not accepted")
        detached = remote.send("D", timeout=1.0)
        if detached != "OK":
            raise ValueError("cleanup detach was not accepted")
        return {"RemoveAll": removed, "detach": detached}
    finally:
        remote.close()


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--qualification", required=True, type=Path)
    parser.add_argument("--character", required=True, type=lambda value: int(value, 16))
    parser.add_argument("--guardian", required=True, type=lambda value: int(value, 0))
    parser.add_argument("--framework", required=True, type=Path)
    parser.add_argument("--framework-sha256", required=True)
    parser.add_argument("--boot-log", required=True, type=Path)
    parser.add_argument("--output", required=True, type=Path)
    args = parser.parse_args()
    if not 0 < args.character < 1 << 64 or not 0 < args.guardian < 0xFFFFFFFF:
        parser.error("exact character key and full physical guardian are required")
    expected = json.loads(args.qualification.read_text())
    if expected["uuid"] != UUID:
        raise ValueError("qualification names another executable")
    if hashlib.sha256(args.framework.read_bytes()).hexdigest() != args.framework_sha256:
        raise ValueError("qualified framework bytes changed")
    from rpcs3_assist_probe import process_identity
    from rpcs3_transition_state import verify_peer
    from rpcs3ctl import PineClient
    client = PineClient(28012, timeout=0.5)

    def guard(*, allow_paused=False):
        identity = list(process_identity())
        if identity != expected["process"]:
            raise ValueError("native process lifetime differs")
        verify_peer(28012, identity[0])
        if (client.query_string("id") != "NPUB31202"
                or client.query_string("game-version") != "01.24"
                or client.query_string("uuid") != UUID
                or client.status()["status"] not in
                (("running", "paused") if allow_paused else ("running",))):
            raise ValueError("exact running Destiny process required")
        return identity

    guard()
    require_static_decoder(args.boot_log.read_text(errors="replace"))
    # Both the standard bounded attach pause and the dump pause are approved
    # at this quiet boundary. The optional no-pause setting is informational.
    environment = (Path("/proc") / str(expected["process"][0]) / "environ").read_bytes().split(b"\0")
    no_pause_on_attach = b"RPCS3_D1_GDB_NO_PAUSE_ON_ATTACH=1" in environment
    if args.output.exists() or args.output.with_suffix(".trace.log").exists():
        raise ValueError("output or trace log already exists")
    before = snapshot(client, args.character, args.guardian)
    guard()
    spec = importlib.util.spec_from_file_location("levelmetric_rsp", args.framework)
    rsp = importlib.util.module_from_spec(spec)
    sys.modules[spec.name] = rsp
    spec.loader.exec_module(rsp)
    rsp.PROBES["identity-levelmetric060"] = [
        rsp.Breakpoint(pc, f"identity LevelMetric {pc:08x}", lambda *_: None)
        for pc in PCS]
    result = {"status": "refused_diagnostic_only", "started_unix": time.time(),
              "before": before, "framework_sha256": args.framework_sha256,
              "guest_data_writes": 0, "guest_function_calls": 0, "controller_inputs": 0,
              "no_pause_on_attach_configured": no_pause_on_attach,
              "dump_pause": "The qualified standard framework briefly interrupts for dump, then removes tracepoints and resumes."}
    with args.output.open("x") as receipt:
        trace = args.output.with_suffix(".trace.log")
        attempted = False
        try:
            with trace.open("x", buffering=1) as stream, contextlib.redirect_stdout(stream), contextlib.redirect_stderr(stream):
                attempted = True
                code = rsp.main(trace_arguments(before))
            result["framework_exit_code"] = code
            counts = require_framework_success(code, trace.read_text())
            guard()
            after = snapshot(client, args.character, args.guardian)
            guard()
            same_owner(before, after)
            result.update(status="qualified_finite_trace_window", after=after,
                          trace_path=str(trace), counts=counts,
                          bounded_absence_only=not any(counts.values()),
                          engine_default_capture="The existing framework also retains up to 16 readable bytes at each of r3/r4/r5/r29/r30/r31 per hit; these private raw context bytes do not establish additional consumers.")
        except BaseException as error:
            result["refusal"] = f"{type(error).__name__}: {error}"
            raise
        finally:
            if attempted and "Qd1TraceRemoveAll -> OK" not in trace.read_text():
                try:
                    result["partial_registration_cleanup"] = cleanup_partial_registration(rsp, guard)
                except BaseException as cleanup_error:
                    result["cleanup_error"] = f"{type(cleanup_error).__name__}: {cleanup_error}"
            result["finished_unix"] = time.time()
            json.dump(result, receipt, indent=2)
            receipt.write("\n")
    print(json.dumps({"status": result["status"], "output": str(args.output)}))


if __name__ == "__main__":
    main()
