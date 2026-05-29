#!/usr/bin/env python3
"""Run a bounded Destiny bootflow probe with cleanup.

This harness starts the local Go server, optionally boots RPCS3, sends repeated
menu-confirm input, waits for server-log milestones, optionally runs an RSP
probe, records status, and then tears down the processes it started.
"""

from __future__ import annotations

import argparse
import datetime as dt
import json
import os
from pathlib import Path
import resource
import shlex
import signal
import subprocess
import sys
import threading
import time
from typing import Any

import rpcs3ctl


REPO_ROOT = Path(__file__).resolve().parents[1]
RUNLOG_DIR = REPO_ROOT / ".d1/runlogs"
DEFAULT_SERVER_BIN = REPO_ROOT / ".d1/d1-server-test"
DEFAULT_EBOOT = (
    Path.home()
    / "Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.d1pushdispatch8443.elf"
)
DEFAULT_PUSH_MODE = "direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-apply"
DEFAULT_PUSH_TRIGGER = "post-generated-ack"
DEFAULT_SPLIT_PUSH_TRIGGER = "post-generated-ack,post-stage20-generated-1"
DEFAULT_ZERO_A_RESPONSE = "id0b-statusc8-token1f7-msg0-handle1-header3ffffff-sentinel-stage20-off"
DEFAULT_ZERO_A_ORDER = "after-status"
DEFAULT_STUN_ADDRS = "127.0.0.1:3478,127.0.0.1:3074,127.0.0.2:3478,127.0.0.2:3074"
DEFAULT_CERT_FILE = REPO_ROOT / ".d1/certs/d1-local.crt"
DEFAULT_KEY_FILE = REPO_ROOT / ".d1/certs/d1-local.key"
DEFAULT_WAIT_LOGS = ["generated-completion-request", "keepalive-request"]


def stamp() -> str:
    return dt.datetime.now().strftime("%Y%m%d-%H%M%S")


def quote_cmd(cmd: list[str]) -> str:
    return " ".join(shlex.quote(part) for part in cmd)


def raise_nofile(limit: int) -> None:
    try:
        soft, hard = resource.getrlimit(resource.RLIMIT_NOFILE)
        target = min(max(soft, limit), hard)
        resource.setrlimit(resource.RLIMIT_NOFILE, (target, hard))
    except Exception:
        # This is a best-effort guard against RPCS3 fd exhaustion.
        return


def terminate_process(proc: subprocess.Popen[bytes], timeout: float) -> None:
    if proc.poll() is not None:
        return
    try:
        os.killpg(proc.pid, signal.SIGTERM)
    except ProcessLookupError:
        return
    except Exception:
        proc.terminate()
    deadline = time.time() + timeout
    while proc.poll() is None and time.time() < deadline:
        time.sleep(0.1)
    if proc.poll() is None:
        try:
            os.killpg(proc.pid, signal.SIGKILL)
        except ProcessLookupError:
            return
        except Exception:
            proc.kill()


def wait_for_log_patterns(path: Path, patterns: list[str], timeout: float) -> dict[str, Any]:
    remaining = list(patterns)
    seen: list[str] = []
    offset = 0
    deadline = time.time() + timeout
    while time.time() < deadline and remaining:
        if path.exists():
            with path.open("r", encoding="utf-8", errors="replace") as handle:
                handle.seek(offset)
                chunk = handle.read()
                offset = handle.tell()
            for pattern in list(remaining):
                if pattern in chunk:
                    seen.append(pattern)
                    remaining.remove(pattern)
        if remaining:
            time.sleep(0.25)
    return {"ok": not remaining, "seen": seen, "missing": remaining}


def parse_addr_value(text: str) -> tuple[int, int]:
    if "=" in text:
        addr_text, value_text = text.split("=", 1)
    elif ":" in text:
        addr_text, value_text = text.split(":", 1)
    else:
        raise argparse.ArgumentTypeError(f"expected ADDR=VALUE, got {text!r}")
    try:
        return int(addr_text, 0), int(value_text, 0)
    except ValueError as exc:
        raise argparse.ArgumentTypeError(str(exc)) from exc


def parse_pine_read8_watch(text: str) -> dict[str, Any]:
    parts = text.split(":", 3)
    if len(parts) not in (3, 4):
        raise argparse.ArgumentTypeError("expected ADDR:INTERVAL:COUNT[:NAME], e.g. 0x40735088:1:90:profile-byte")
    try:
        addr = int(parts[0], 0)
        interval = float(parts[1])
        count = int(parts[2], 0)
    except ValueError as exc:
        raise argparse.ArgumentTypeError(str(exc)) from exc
    name = parts[3] if len(parts) == 4 and parts[3] else f"0x{addr:08x}"
    if addr <= 0 or interval < 0 or count <= 0:
        raise argparse.ArgumentTypeError("ADDR must be positive, INTERVAL non-negative, and COUNT positive")
    if count > 0x1000:
        raise argparse.ArgumentTypeError("COUNT is too large")
    return {"addr": addr, "interval": interval, "count": count, "name": name}


def be32(data: bytes, offset: int = 0) -> int:
    if offset < 0 or offset + 4 > len(data):
        return 0
    return int.from_bytes(data[offset : offset + 4], "big")


def run_pine_write8(writes: list[tuple[int, int]]) -> list[dict[str, Any]]:
    if not writes:
        return []
    client = rpcs3ctl.PineClient()
    results: list[dict[str, Any]] = []
    for addr, value in writes:
        item = {"addr": addr, "value": value & 0xFF}
        try:
            before = client.read("read8", addr)
            client.write("write8", addr, value & 0xFF)
            after = client.read("read8", addr)
            item.update({"before": before, "after": after, "ok": True})
        except Exception as exc:  # noqa: BLE001 - diagnostic harness
            item.update({"ok": False, "error": str(exc)})
        results.append(item)
    return results


def run_pine_read8_watch(watches: list[dict[str, Any]]) -> list[dict[str, Any]]:
    if not watches:
        return []
    client = rpcs3ctl.PineClient()
    results: list[dict[str, Any]] = []
    for watch in watches:
        addr = int(watch["addr"])
        interval = float(watch["interval"])
        count = int(watch["count"])
        item = {
            "addr": addr,
            "interval": interval,
            "count": count,
            "name": str(watch["name"]),
            "samples": [],
        }
        start = time.monotonic()
        for index in range(count):
            sample: dict[str, Any] = {"index": index, "elapsed": round(time.monotonic() - start, 3)}
            try:
                sample["value"] = client.read("read8", addr)
                sample["ok"] = True
            except Exception as exc:  # noqa: BLE001 - diagnostic harness
                sample["ok"] = False
                sample["error"] = str(exc)
            item["samples"].append(sample)
            if index + 1 < count and interval > 0:
                time.sleep(interval)
        transitions: list[dict[str, Any]] = []
        previous_value: int | None = None
        for sample in item["samples"]:
            if not sample.get("ok"):
                continue
            value = int(sample["value"])
            if previous_value is not None and value != previous_value:
                transitions.append(
                    {
                        "index": sample["index"],
                        "elapsed": sample["elapsed"],
                        "from": previous_value,
                        "to": value,
                    }
                )
            previous_value = value
        item["transitions"] = transitions
        item["ok"] = all(sample.get("ok") for sample in item["samples"])
        results.append(item)
    return results


def parse_stage20_trace_object_writes(
    path: Path,
    event: int = 0x24,
    sub: int = 0x0006,
) -> list[tuple[int, int]]:
    if not path.exists():
        return []
    writes: list[tuple[int, int]] = []
    seen: set[int] = set()
    wanted = ((event & 0xFFFF) << 16) | (sub & 0xFFFF)
    text = path.read_text(encoding="utf-8", errors="replace")
    for part in text.replace("|", "\n").splitlines():
        part = part.strip()
        if not part.startswith("hit,006b8a34,"):
            continue
        fields = part.split(",")
        values: dict[str, int] = {}
        captures: list[tuple[str, bytes]] = []
        for field in fields[5:]:
            name, sep, raw = field.partition("=")
            if not sep:
                continue
            if name == "cap":
                meta, _, raw_hex = raw.partition(":")
                try:
                    captures.append((meta, bytes.fromhex(raw_hex)))
                except ValueError:
                    pass
                continue
            try:
                values[name.lower()] = int(raw, 16)
            except ValueError:
                continue

        obj = values.get("r4", 0) & 0xFFFFFFFF
        if obj < 0x10000 or obj > 0x7FFFFFFF:
            continue
        for meta, data in captures:
            if not meta.startswith("r30+"):
                continue
            if be32(data, 0x14) != wanted:
                continue
            if be32(data, 0xCC) != obj:
                continue
            addr = obj + 0x12
            if addr not in seen:
                writes.append((addr, 0))
                seen.add(addr)
    return writes


def run_json_command(cmd: list[str], output: Path | None = None) -> dict[str, Any]:
    proc = subprocess.run(cmd, cwd=REPO_ROOT, check=False, capture_output=True, text=True)
    result = {
        "cmd": cmd,
        "returncode": proc.returncode,
        "stdout": proc.stdout,
        "stderr": proc.stderr,
    }
    if output is not None:
        output.write_text(proc.stdout + proc.stderr, encoding="utf-8")
    return result


def tls_cert_args(args: argparse.Namespace) -> list[str]:
    if args.no_local_cert:
        return []

    cert = Path(args.cert).expanduser()
    key = Path(args.key).expanduser()
    custom_cert = args.cert != str(DEFAULT_CERT_FILE)
    custom_key = args.key != str(DEFAULT_KEY_FILE)
    if cert.is_file() and key.is_file():
        return ["-cert", str(cert.resolve()), "-key", str(key.resolve())]
    if custom_cert or custom_key:
        return ["-cert", str(cert.resolve()), "-key", str(key.resolve())]
    return []


def default_bap_push_trigger(push_mode: str) -> str:
    if "-then-" in push_mode:
        return DEFAULT_SPLIT_PUSH_TRIGGER
    return DEFAULT_PUSH_TRIGGER


def server_command(args: argparse.Namespace) -> list[str]:
    server_bin = Path(args.server_bin).expanduser().resolve()
    return [
        str(server_bin),
        "-https-accept-cleartext",
        *tls_cert_args(args),
        "-signon-feature-flags",
        args.signon_feature_flags,
        "-lobby-tcp",
        args.lobby_tcp,
        "-stun",
        args.stun,
        "-bap-push-mode",
        args.bap_push_mode,
        "-bap-push-trigger",
        args.bap_push_trigger,
        "-bap-push-cadence",
        args.bap_push_cadence,
        "-bap-push-start-delay",
        args.bap_push_start_delay,
        "-bap-push-delay",
        args.bap_push_delay,
        "-bap-0a-response",
        args.bap_0a_response,
        "-bap-0a-trigger",
        args.bap_0a_trigger,
        "-bap-0a-first-keepalive-order",
        args.bap_0a_order,
        "-bap-0a-delay",
        args.bap_0a_delay,
        *args.server_arg,
    ]


def start_server(args: argparse.Namespace, server_log: Path) -> subprocess.Popen[bytes]:
    server_bin = Path(args.server_bin).expanduser().resolve()
    if not server_bin.is_file():
        raise FileNotFoundError(f"server binary not found: {server_bin}")

    cmd = server_command(args)
    server_log.parent.mkdir(parents=True, exist_ok=True)
    handle = server_log.open("ab")
    proc = subprocess.Popen(
        cmd,
        cwd=REPO_ROOT,
        stdout=handle,
        stderr=subprocess.STDOUT,
        start_new_session=True,
    )
    handle.close()
    return proc


def rpcs3_command(args: argparse.Namespace) -> list[str]:
    rpcs3_bin = rpcs3ctl.resolve_rpcs3_bin(args.rpcs3)
    boot_path = Path(args.boot_path).expanduser().resolve()
    cmd = [str(rpcs3_bin), "--no-gui", "--input-config", args.input_config]
    for extra in args.rpcs3_arg:
        cmd.append(extra)
    cmd.append(str(boot_path))
    return cmd


def start_rpcs3(args: argparse.Namespace, rpcs3_log: Path) -> int:
    existing = rpcs3ctl.find_rpcs3_pids()
    if existing and not args.allow_existing_rpcs3:
        raise RuntimeError(f"RPCS3 already appears to be running: {existing}")

    rpcs3_bin = rpcs3ctl.resolve_rpcs3_bin(args.rpcs3)
    if not rpcs3_bin.is_file():
        raise FileNotFoundError(f"RPCS3 binary not found: {rpcs3_bin}")

    boot_path = Path(args.boot_path).expanduser().resolve()
    if not boot_path.is_file():
        raise FileNotFoundError(f"boot EBOOT not found: {boot_path}")

    cmd = rpcs3_command(args)
    rpcs3_log.parent.mkdir(parents=True, exist_ok=True)
    handle = rpcs3_log.open("ab")
    env, applied_env = rpcs3ctl.launch_env_for_rpcs3(rpcs3_bin)
    proc = subprocess.Popen(
        cmd,
        cwd=REPO_ROOT,
        stdout=handle,
        stderr=subprocess.STDOUT,
        env=env,
        start_new_session=True,
        preexec_fn=lambda: raise_nofile(args.nofile),
    )
    handle.close()
    rpcs3ctl.write_pid(proc.pid)
    if applied_env:
        print("qt env:", json.dumps(applied_env, sort_keys=True))
    return proc.pid


def send_taps(
    key: str,
    delay: float,
    count: int,
    interval: float,
    duration: float,
    label: str,
    pid: int | None = None,
) -> list[dict[str, Any]]:
    results: list[dict[str, Any]] = []
    if count <= 0:
        return results
    time.sleep(delay)
    for index in range(count):
        cmd = [
            sys.executable,
            str(REPO_ROOT / "tools/rpcs3ctl.py"),
            "tap",
            key,
            "--duration",
            str(duration),
        ]
        if pid is not None:
            cmd.extend(["--pid", str(pid)])
        proc = subprocess.run(cmd, cwd=REPO_ROOT, check=False, capture_output=True, text=True)
        results.append(
            {
                "label": label,
                "key": key,
                "index": index,
                "returncode": proc.returncode,
                "stdout": proc.stdout,
                "stderr": proc.stderr,
            }
        )
        if index + 1 < count:
            time.sleep(interval)
    return results


def send_cross_taps(args: argparse.Namespace, pid: int | None = None) -> list[dict[str, Any]]:
    return send_taps(
        "cross",
        args.tap_cross_delay,
        args.tap_cross_count,
        args.tap_cross_interval,
        args.tap_duration,
        "cross",
        pid,
    )


def parse_extra_tap(value: str) -> dict[str, Any]:
    parts = value.split(":")
    if len(parts) not in (4, 5):
        raise argparse.ArgumentTypeError(
            "expected KEY:DELAY:COUNT:INTERVAL[:DURATION], e.g. circle:42:8:1.0:0.08"
        )
    key = parts[0]
    if not key:
        raise argparse.ArgumentTypeError("extra tap key must not be empty")
    try:
        delay = float(parts[1])
        count = int(parts[2])
        interval = float(parts[3])
        duration = float(parts[4]) if len(parts) == 5 else 0.05
    except ValueError as exc:
        raise argparse.ArgumentTypeError(str(exc)) from exc
    if delay < 0 or count < 0 or interval < 0 or duration < 0:
        raise argparse.ArgumentTypeError("extra tap numeric values must be non-negative")
    return {
        "key": key,
        "delay": delay,
        "count": count,
        "interval": interval,
        "duration": duration,
    }


def tap_schedule_duration(delay: float, count: int, interval: float, duration: float) -> float:
    if count <= 0:
        return 0.0
    return delay + ((count - 1) * interval) + (count * duration)


def max_tap_schedule_duration(args: argparse.Namespace) -> float:
    longest = tap_schedule_duration(
        args.tap_cross_delay,
        args.tap_cross_count,
        args.tap_cross_interval,
        args.tap_duration,
    )
    for spec in args.extra_tap:
        longest = max(
            longest,
            tap_schedule_duration(
                spec["delay"],
                spec["count"],
                spec["interval"],
                spec["duration"],
            ),
        )
    return longest


def normalized_tap_schedule(args: argparse.Namespace) -> dict[str, Any]:
    return {
        "cross": {
            "key": "cross",
            "delay": args.tap_cross_delay,
            "count": args.tap_cross_count,
            "interval": args.tap_cross_interval,
            "duration": args.tap_duration,
        },
        "extra": list(args.extra_tap),
    }


def rsp_command(args: argparse.Namespace) -> list[str] | None:
    if not args.rsp_probe:
        return None
    cmd = [
        sys.executable,
        str(REPO_ROOT / "tools/rpcs3_rsp_probe.py"),
        args.rsp_probe,
        "--connect-deadline",
        str(args.rsp_connect_deadline),
        "--wait-timeout",
        str(args.rsp_wait_timeout),
    ]
    if args.rsp_trace_only:
        cmd.append("--trace-only")
    if args.rsp_trace_counts_only:
        cmd.append("--trace-counts-only")
    for extra in args.rsp_arg:
        cmd.append(extra)
    return cmd


def rsp_dump_command(args: argparse.Namespace) -> list[str] | None:
    if not args.rsp_probe or not args.rsp_dump_after_wait:
        return None
    cmd = [
        sys.executable,
        str(REPO_ROOT / "tools/rpcs3_rsp_probe.py"),
        args.rsp_probe,
        "--connect-deadline",
        str(args.rsp_connect_deadline),
        "--trace-dump-only",
    ]
    if args.rsp_trace_counts_only:
        cmd.append("--trace-counts-only")
    for extra in args.rsp_dump_arg:
        cmd.append(extra)
    return cmd


def run_rsp_probe(args: argparse.Namespace, rsp_log: Path) -> dict[str, Any] | None:
    cmd = rsp_command(args)
    if cmd is None:
        return None
    with rsp_log.open("ab") as handle:
        proc = subprocess.run(cmd, cwd=REPO_ROOT, check=False, stdout=handle, stderr=subprocess.STDOUT)
    return {"cmd": cmd, "returncode": proc.returncode}


def start_rsp_probe(args: argparse.Namespace, rsp_log: Path) -> tuple[list[str], subprocess.Popen[bytes]] | None:
    cmd = rsp_command(args)
    if cmd is None:
        return None
    rsp_log.parent.mkdir(parents=True, exist_ok=True)
    handle = rsp_log.open("ab")
    proc = subprocess.Popen(
        cmd,
        cwd=REPO_ROOT,
        stdout=handle,
        stderr=subprocess.STDOUT,
        start_new_session=True,
    )
    handle.close()
    return cmd, proc


def wait_rsp_probe(cmd: list[str], proc: subprocess.Popen[bytes], timeout: float) -> dict[str, Any]:
    try:
        returncode = proc.wait(timeout=timeout)
        return {"cmd": cmd, "returncode": returncode}
    except subprocess.TimeoutExpired:
        terminate_process(proc, timeout=5.0)
        return {"cmd": cmd, "returncode": proc.poll(), "timed_out": True}


def run_rsp_dump(args: argparse.Namespace, rsp_log: Path) -> dict[str, Any] | None:
    cmd = rsp_dump_command(args)
    if cmd is None:
        return None
    with rsp_log.open("ab") as handle:
        proc = subprocess.run(cmd, cwd=REPO_ROOT, check=False, stdout=handle, stderr=subprocess.STDOUT)
    return {"cmd": cmd, "returncode": proc.returncode}


def build_parser() -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--label", default="bootflow-probe")
    parser.add_argument("--dry-run", action="store_true")
    parser.add_argument("--server-bin", default=str(DEFAULT_SERVER_BIN))
    parser.add_argument("--server-arg", action="append", default=[], help="Append one raw d1-server argument.")
    parser.add_argument("--cert", default=str(DEFAULT_CERT_FILE), help="TLS certificate for d1-server HTTPS.")
    parser.add_argument("--key", default=str(DEFAULT_KEY_FILE), help="TLS private key for d1-server HTTPS.")
    parser.add_argument("--no-local-cert", action="store_true", help="Use d1-server's ephemeral certificate.")
    parser.add_argument("--signon-feature-flags", default="0")
    parser.add_argument("--stun", default=DEFAULT_STUN_ADDRS)
    parser.add_argument("--lobby-tcp", default="127.0.0.1:3074")
    parser.add_argument("--bap-push-mode", default=DEFAULT_PUSH_MODE)
    parser.add_argument(
        "--bap-push-trigger",
        default=None,
        help="BAP push trigger list. Defaults to a split-mode trigger pair for '-then-' push modes.",
    )
    parser.add_argument("--bap-push-cadence", default="burst")
    parser.add_argument("--bap-push-start-delay", default="0s")
    parser.add_argument("--bap-push-delay", default="0s")
    parser.add_argument("--bap-0a-response", default=DEFAULT_ZERO_A_RESPONSE)
    parser.add_argument("--bap-0a-trigger", default="immediate")
    parser.add_argument("--bap-0a-order", default=DEFAULT_ZERO_A_ORDER)
    parser.add_argument("--bap-0a-delay", default="0s")
    parser.add_argument("--skip-rpcs3", action="store_true")
    parser.add_argument("--allow-existing-rpcs3", action="store_true")
    parser.add_argument(
        "--keep-running",
        action="store_true",
        help="Leave RPCS3 and d1-server running after milestones for live PINE follow-up.",
    )
    parser.add_argument("--rpcs3", help="Path to RPCS3 binary.")
    parser.add_argument("--boot-path", default=str(DEFAULT_EBOOT))
    parser.add_argument("--input-config", default="Default")
    parser.add_argument("--rpcs3-arg", action="append", default=[], help="Append one raw RPCS3 argument.")
    parser.add_argument("--nofile", type=int, default=4096)
    parser.add_argument("--tap-cross-delay", type=float, default=14.0)
    parser.add_argument("--tap-cross-count", type=int, default=10)
    parser.add_argument("--tap-cross-interval", type=float, default=2.5)
    parser.add_argument("--tap-duration", type=float, default=0.05)
    parser.add_argument(
        "--extra-tap",
        action="append",
        type=parse_extra_tap,
        default=[],
        help="Add another tap schedule as KEY:DELAY:COUNT:INTERVAL[:DURATION].",
    )
    parser.add_argument(
        "--screenshot-after-wait",
        default="",
        help="Capture an RPCS3 screenshot to this path after wait-log milestones.",
    )
    parser.add_argument(
        "--screenshot-delay",
        type=float,
        default=0.0,
        help="Delay in seconds after wait-log milestones before --screenshot-after-wait capture.",
    )
    parser.add_argument(
        "--screenshot-full-screen",
        action="store_true",
        help="Capture the whole screen instead of the RPCS3 window for --screenshot-after-wait.",
    )
    parser.add_argument(
        "--wait-log",
        action="append",
        default=None,
        help="Server log substring that must appear before optional RSP attach.",
    )
    parser.add_argument("--wait-timeout", type=float, default=120.0)
    parser.add_argument("--settle-timeout", type=float, default=10.0)
    parser.add_argument("--rsp-probe", default="")
    parser.add_argument(
        "--rsp-start",
        choices=("after-wait", "after-rpcs3"),
        default="after-wait",
        help="Start optional RSP probe after milestone wait or prearm it after RPCS3 launch.",
    )
    parser.add_argument("--rsp-connect-deadline", type=float, default=15.0)
    parser.add_argument("--rsp-wait-timeout", type=float, default=120.0)
    parser.add_argument("--rsp-trace-only", action="store_true")
    parser.add_argument("--rsp-trace-counts-only", action="store_true")
    parser.add_argument("--rsp-arg", action="append", default=[], help="Append one raw RSP probe argument.")
    parser.add_argument(
        "--rsp-dump-after-wait",
        action="store_true",
        help=(
            "After wait-log milestones, run a second RSP attach with --trace-dump-only. "
            "Useful with an after-rpcs3 prearm that uses --trace-keep and --resume-target-on-exit."
        ),
    )
    parser.add_argument(
        "--rsp-dump-after-wait-delay",
        type=float,
        default=0.0,
        help="Delay in seconds after wait-log milestones before --rsp-dump-after-wait.",
    )
    parser.add_argument(
        "--rsp-dump-arg",
        action="append",
        default=[],
        help="Append one raw RSP probe argument only to the --rsp-dump-after-wait command.",
    )
    parser.add_argument(
        "--wait-rsp-log-before-pine",
        action="append",
        default=[],
        help="When an after-rpcs3 RSP probe is running, wait for this RSP log substring before PINE actions.",
    )
    parser.add_argument("--wait-rsp-log-timeout", type=float, default=30.0)
    parser.add_argument(
        "--pine-write8",
        action="append",
        type=parse_addr_value,
        default=[],
        help="After wait-log milestones, write one PINE byte as ADDR=VALUE. Diagnostic only.",
    )
    parser.add_argument(
        "--pine-write-delay",
        type=float,
        default=0.0,
        help="Delay in seconds after wait-log milestones before --pine-write8 writes.",
    )
    parser.add_argument(
        "--pine-read8-watch",
        action="append",
        type=parse_pine_read8_watch,
        default=[],
        help="After wait-log milestones and optional PINE writes, sample a PINE byte as ADDR:INTERVAL:COUNT[:NAME].",
    )
    parser.add_argument(
        "--pine-clear-stage20-trace-objects",
        action="store_true",
        help="After RSP trace dump, clear object+0x12 for traced 0x24/0x0006 current objects.",
    )
    return parser


def main(argv: list[str]) -> int:
    args = build_parser().parse_args(argv)
    if args.bap_push_trigger is None:
        args.bap_push_trigger = default_bap_push_trigger(args.bap_push_mode)
    if args.wait_log is None:
        args.wait_log = list(DEFAULT_WAIT_LOGS)
    run_id = f"{stamp()}-{args.label}"
    RUNLOG_DIR.mkdir(parents=True, exist_ok=True)
    server_log = RUNLOG_DIR / f"server-{run_id}.log"
    rpcs3_log = RUNLOG_DIR / f"rpcs3ctl-{run_id}.log"
    rsp_log = RUNLOG_DIR / f"rsp-{run_id}.log"
    status_log = RUNLOG_DIR / f"status-{run_id}-before-stop.json"
    summary_log = RUNLOG_DIR / f"summary-{run_id}.json"

    summary: dict[str, Any] = {
        "run_id": run_id,
        "bootflow": {
            "argv": [sys.argv[0], *argv],
            "tap_schedule": normalized_tap_schedule(args),
            "wait_log": args.wait_log,
            "rsp_start": args.rsp_start,
        },
        "logs": {
            "server": str(server_log),
            "rpcs3": str(rpcs3_log),
            "rsp": str(rsp_log) if args.rsp_probe else None,
            "status": str(status_log),
            "summary": str(summary_log),
        },
        "server_pid": None,
        "rpcs3_pid": None,
    }
    server_proc: subprocess.Popen[bytes] | None = None
    rpcs3_started = False
    tap_threads: list[threading.Thread] = []
    tap_start_time: float | None = None
    tap_results: list[dict[str, Any]] = []
    tap_error: list[str] = []
    rsp_cmd: list[str] | None = None
    rsp_proc: subprocess.Popen[bytes] | None = None

    if args.dry_run:
        rsp_cmd = rsp_command(args)
        rsp_dump_cmd = rsp_dump_command(args)
        print(
            json.dumps(
                {
                    "logs": summary["logs"],
                    "rpcs3": None if args.skip_rpcs3 else rpcs3_command(args),
                    "rsp": rsp_cmd,
                    "rsp_dump_after_wait": rsp_dump_cmd,
                    "rsp_dump_after_wait_delay": args.rsp_dump_after_wait_delay,
                    "rsp_start": args.rsp_start,
                    "server": server_command(args),
                    "wait_log": args.wait_log,
                    "extra_tap": args.extra_tap,
                    "screenshot_after_wait": args.screenshot_after_wait,
                    "screenshot_delay": args.screenshot_delay,
                    "pine_write8": args.pine_write8,
                    "pine_write_delay": args.pine_write_delay,
                    "pine_read8_watch": args.pine_read8_watch,
                    "wait_rsp_log_before_pine": args.wait_rsp_log_before_pine,
                    "wait_rsp_log_timeout": args.wait_rsp_log_timeout,
                    "pine_clear_stage20_trace_objects": args.pine_clear_stage20_trace_objects,
                },
                indent=2,
                sort_keys=True,
            )
        )
        return 0

    try:
        server_proc = start_server(args, server_log)
        summary["server_pid"] = server_proc.pid
        time.sleep(1.0)
        if server_proc.poll() is not None:
            raise RuntimeError(f"server exited early with code {server_proc.returncode}; see {server_log}")

        if not args.skip_rpcs3:
            summary["rpcs3_pid"] = start_rpcs3(args, rpcs3_log)
            rpcs3_started = True
            tap_start_time = time.monotonic()
            if args.rsp_probe and args.rsp_start == "after-rpcs3":
                started_rsp = start_rsp_probe(args, rsp_log)
                if started_rsp is not None:
                    rsp_cmd, rsp_proc = started_rsp
            if args.tap_cross_count > 0:
                def tap_worker() -> None:
                    try:
                        tap_results.extend(send_cross_taps(args, summary.get("rpcs3_pid")))
                    except Exception as exc:  # noqa: BLE001 - diagnostic harness
                        tap_error.append(str(exc))

                thread = threading.Thread(target=tap_worker, name="cross-taps", daemon=True)
                thread.start()
                tap_threads.append(thread)
            for index, spec in enumerate(args.extra_tap):
                def extra_tap_worker(tap_spec: dict[str, Any], tap_index: int = index) -> None:
                    try:
                        tap_results.extend(
                            send_taps(
                                tap_spec["key"],
                                tap_spec["delay"],
                                tap_spec["count"],
                                tap_spec["interval"],
                                tap_spec["duration"],
                                f"extra-{tap_index}",
                                summary.get("rpcs3_pid"),
                            )
                        )
                    except Exception as exc:  # noqa: BLE001 - diagnostic harness
                        tap_error.append(str(exc))

                thread = threading.Thread(target=extra_tap_worker, args=(spec,), name=f"extra-taps-{index}", daemon=True)
                thread.start()
                tap_threads.append(thread)

        summary["milestones"] = wait_for_log_patterns(server_log, args.wait_log, args.wait_timeout)
        if not summary["milestones"]["ok"]:
            summary["error"] = "milestone timeout"
            return 1
        if args.wait_rsp_log_before_pine:
            summary["rsp_milestones_before_pine"] = wait_for_log_patterns(
                rsp_log,
                args.wait_rsp_log_before_pine,
                args.wait_rsp_log_timeout,
            )
            if not summary["rsp_milestones_before_pine"]["ok"]:
                summary["error"] = "rsp milestone timeout"
                return 1
        if args.pine_write8:
            if args.pine_write_delay > 0:
                time.sleep(args.pine_write_delay)
            summary["pine_write8"] = run_pine_write8(args.pine_write8)
        if args.pine_read8_watch:
            summary["pine_read8_watch"] = run_pine_read8_watch(args.pine_read8_watch)
        if args.screenshot_after_wait:
            if args.screenshot_delay > 0:
                time.sleep(args.screenshot_delay)
            shot = rpcs3ctl.screenshot(
                Path(args.screenshot_after_wait),
                full_screen=args.screenshot_full_screen,
                pid=summary.get("rpcs3_pid"),
            )
            summary["screenshot_after_wait"] = str(shot)

        if args.rsp_dump_after_wait and rsp_proc is not None and rsp_cmd is not None:
            rsp_result = wait_rsp_probe(rsp_cmd, rsp_proc, args.rsp_connect_deadline + args.rsp_wait_timeout + 10.0)
            summary["rsp"] = rsp_result
            rsp_proc = None
            rsp_cmd = None
            if rsp_result["returncode"] != 0:
                return rsp_result["returncode"]

        if args.rsp_dump_after_wait:
            if args.rsp_dump_after_wait_delay > 0:
                time.sleep(args.rsp_dump_after_wait_delay)
            rsp_dump_result = run_rsp_dump(args, rsp_log)
            if rsp_dump_result is not None:
                summary["rsp_dump_after_wait"] = rsp_dump_result
                if rsp_dump_result["returncode"] != 0:
                    return rsp_dump_result["returncode"]

        if rsp_proc is not None and rsp_cmd is not None:
            rsp_result = wait_rsp_probe(rsp_cmd, rsp_proc, args.rsp_connect_deadline + args.rsp_wait_timeout + 10.0)
            summary["rsp"] = rsp_result
            if rsp_result["returncode"] != 0:
                return rsp_result["returncode"]
            if args.pine_clear_stage20_trace_objects:
                writes = parse_stage20_trace_object_writes(rsp_log)
                summary["pine_clear_stage20_trace_objects"] = {
                    "writes": [{"addr": addr, "value": value} for addr, value in writes],
                    "results": run_pine_write8(writes),
                }
        elif not args.rsp_dump_after_wait:
            rsp_result = run_rsp_probe(args, rsp_log)
            if rsp_result is not None:
                summary["rsp"] = rsp_result
                if rsp_result["returncode"] != 0:
                    return rsp_result["returncode"]
                if args.pine_clear_stage20_trace_objects:
                    writes = parse_stage20_trace_object_writes(rsp_log)
                    summary["pine_clear_stage20_trace_objects"] = {
                        "writes": [{"addr": addr, "value": value} for addr, value in writes],
                        "results": run_pine_write8(writes),
                    }

        if args.settle_timeout > 0:
            time.sleep(args.settle_timeout)
        return 0
    except SystemExit:
        raise
    except Exception as exc:
        summary["error"] = str(exc)
        return 1
    finally:
        if not args.dry_run:
            tap_join_timeout = 1.0
            if tap_start_time is not None:
                elapsed = time.monotonic() - tap_start_time
                tap_join_timeout = max(1.0, max_tap_schedule_duration(args) - elapsed + 5.0)
            for thread in tap_threads:
                thread.join(timeout=tap_join_timeout)
            alive_tap_threads = [thread.name for thread in tap_threads if thread.is_alive()]
            if alive_tap_threads:
                summary["tap_threads_alive"] = alive_tap_threads
            if tap_results:
                summary["tap_results"] = tap_results
            if tap_error:
                summary["tap_error"] = tap_error
            if rsp_proc is not None and "rsp" not in summary:
                if rsp_proc.poll() is None:
                    terminate_process(rsp_proc, timeout=5.0)
                    summary["rsp"] = {"cmd": rsp_cmd, "returncode": rsp_proc.poll(), "terminated": True}
                else:
                    summary["rsp"] = {"cmd": rsp_cmd, "returncode": rsp_proc.poll()}
            status_cmd = [sys.executable, str(REPO_ROOT / "tools/rpcs3ctl.py"), "status"]
            summary["status"] = run_json_command(status_cmd, status_log)
            if rpcs3_started and not args.keep_running:
                stop_cmd = [
                    sys.executable,
                    str(REPO_ROOT / "tools/rpcs3ctl.py"),
                    "stop",
                    "--kill",
                    "--timeout",
                    "10",
                ]
                summary["rpcs3_stop"] = run_json_command(stop_cmd)
            elif rpcs3_started:
                summary["rpcs3_stop"] = {"skipped": "keep-running"}
            if server_proc is not None and not args.keep_running:
                terminate_process(server_proc, timeout=5.0)
                summary["server_returncode"] = server_proc.poll()
            elif server_proc is not None:
                summary["server_returncode"] = "kept-running"
            summary_log.write_text(json.dumps(summary, indent=2, sort_keys=True), encoding="utf-8")
            print(json.dumps(summary, indent=2, sort_keys=True))


if __name__ == "__main__":
    raise SystemExit(main(sys.argv[1:]))
