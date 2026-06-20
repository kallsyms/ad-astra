#!/usr/bin/env python3
"""Run a physical-PS3 capture while routing Destiny traffic to d1-server.

This is the local-private-server counterpart to tools/ps3_capture_mitm.py.  It
does not forward SignOn to retail.  Instead it:

- answers Destiny DNS names with the Mac's PS3-facing IPv4 address;
- starts tcpdump for later packet inspection;
- starts d1-server with PS3-facing HTTP/HTTPS/BAP/STUN/world-UDP/lobby listeners; and
- signs the HTTPS server certificate with the same capture CA used by the
  patched PS3 EBOOT.

Run it with sudo when binding DNS/HTTP/HTTPS privileged ports or capturing with
tcpdump.  Point the PS3 DNS setting at --listen-ip.
"""

from __future__ import annotations

import argparse
import asyncio
from contextlib import suppress
from datetime import datetime
import ipaddress
import json
import os
from pathlib import Path
import signal
import subprocess
import sys
from typing import Any


SCRIPT_DIR = Path(__file__).resolve().parent
if str(SCRIPT_DIR) not in sys.path:
    sys.path.insert(0, str(SCRIPT_DIR))

from ps3_capture_mitm import (  # noqa: E402
    CertificateAuthority,
    DNSProtocol,
    JsonlWriter,
    start_tcpdump,
    utc_ts,
)


DEFAULT_DNS_PATTERNS = (
    "www*.signon.deadorbit.net",
    "www*.signon.gravityshavings.net",
    "panther-ps3-auth3.dev.demonware.net",
    "panther-ps3-auth3.cert.demonware.net",
    "panther-ps3-auth3.prod.demonware.net",
)

DEFAULT_CERT_NAMES = (
    "*.deadorbit.net",
    "*.signon.deadorbit.net",
    "*.gravityshavings.net",
    "*.signon.gravityshavings.net",
    "*.demonware.net",
    "*.bungie.net",
    "*.d.net",
)

DEFAULT_MANIFEST = Path("captures/ps3/content/cdn-manifest-51273.pb")
DEFAULT_SERVER_BIN = Path(".d1/bin/d1-server-current")
DEFAULT_WORLD_UDP_PORT = 3074
DEFAULT_REPLAY_CAPTURE = "tower-solo-gold"
DEFAULT_ENDPOINT_LAUNCH_TAIL_DELAY = "0"
COMPAT_20260605_MAIN_CAPTURE = "captures/ps3/traffic/20260604-192525/decrypted/decrypted_bap.jsonl"
COMPAT_20260605_ACTIVITY_CAPTURE = "captures/ps3/traffic/20260604-192149/decrypted/decrypted_bap.jsonl"
COMPAT_PROFILE_CHOICES = ("none", "tower-20260605-flags", "tower-20260605")
COMPAT_20260605_SELECTED_ACCOUNT_ARGS = (
    "-bap-replay-preserve-pre-activity-launch-records",
    "-bap-replay-selected-account-probe-mode",
    "defer",
    "-bap-replay-selected-account-promote-post-probe-25",
    "-bap-replay-selected-account-promote-post-probe-15",
    "-bap-replay-selected-account-allow-post-2f-poll-continuation",
    "-bap-replay-selected-account-allow-post-25-poll-continuation",
    "-bap-replay-selected-account-post-25-poll-status-only",
)


def apply_compat_profile(args: argparse.Namespace) -> None:
    profile = args.compat_profile
    if profile == "none":
        return
    if profile not in COMPAT_PROFILE_CHOICES:
        raise SystemExit(f"unknown compatibility profile {profile!r}")
    if profile == "tower-20260605":
        args.replay_capture = COMPAT_20260605_MAIN_CAPTURE
        args.activity_capture = COMPAT_20260605_ACTIVITY_CAPTURE
        args.activity_connection = "1"
        args.activity_state_udp_endpoint = "drop"
        args.defer_launch_tail = False


def compat_profile_server_args(args: argparse.Namespace) -> list[str]:
    if args.compat_profile in {"tower-20260605-flags", "tower-20260605"}:
        return list(COMPAT_20260605_SELECTED_ACCOUNT_ARGS)
    return []


def repo_go_source_mtime() -> float:
    newest = 0.0
    for root in (Path("cmd"), Path("internal")):
        if not root.exists():
            continue
        for path in root.rglob("*.go"):
            newest = max(newest, path.stat().st_mtime)
    for path in (Path("go.mod"), Path("go.sum")):
        if path.exists():
            newest = max(newest, path.stat().st_mtime)
    return newest


def server_binary_stale(path: Path) -> bool:
    if not path.exists():
        return True
    return path.stat().st_mtime < repo_go_source_mtime()


def build_server_binary(path: Path) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    build_cmd = ["go", "build", "-o", str(path), "./cmd/d1-server"]
    sudo_user = os.environ.get("SUDO_USER", "").strip()
    if hasattr(os, "geteuid") and os.geteuid() == 0 and sudo_user and sudo_user != "root":
        build_cmd = [
            "sudo",
            "-u",
            sudo_user,
            "-H",
            "env",
            f"PATH={os.environ.get('PATH', '')}",
            *build_cmd,
        ]
    print("building current d1-server:")
    print("  " + " ".join(build_cmd))
    subprocess.run(build_cmd, cwd=Path.cwd(), check=True)


def ensure_default_server_binary(args: argparse.Namespace) -> None:
    if args.no_server or args.print_server_command or args.server_bin or args.no_rebuild_server:
        return
    if not server_binary_stale(DEFAULT_SERVER_BIN):
        return
    build_server_binary(DEFAULT_SERVER_BIN)


def parse_ports(text: str) -> list[int]:
    ports: list[int] = []
    for raw in text.split(","):
        raw = raw.strip()
        if not raw:
            continue
        value = int(raw, 10)
        if value <= 0 or value > 65535:
            raise argparse.ArgumentTypeError(f"invalid port {raw!r}")
        ports.append(value)
    if not ports:
        raise argparse.ArgumentTypeError("expected at least one port")
    return ports


def default_server_command_prefix(args: argparse.Namespace) -> list[str]:
    if args.server_bin:
        return [args.server_bin]
    if DEFAULT_SERVER_BIN.exists():
        return [str(DEFAULT_SERVER_BIN)]
    if Path("d1-server").exists():
        return ["./d1-server"]
    return ["go", "run", "./cmd/d1-server"]


def resolved_activity_state_udp_endpoint(args: argparse.Namespace) -> str:
    endpoint = (args.activity_state_udp_endpoint or "").strip()
    if endpoint:
        return endpoint
    return f"{args.listen_ip}:{args.world_udp_port}"


def local_activity_state_udp_port(args: argparse.Namespace) -> int | None:
    endpoint = resolved_activity_state_udp_endpoint(args)
    try:
        host, port_text = endpoint.rsplit(":", 1)
        port = int(port_text, 10)
    except ValueError:
        return None
    if host != args.listen_ip:
        return None
    return port


def resolved_bap_push_mode(args: argparse.Namespace) -> str:
    mode = (args.bap_push_mode or "").strip()
    if args.bap_push_hex and mode in {"", "off", "none", "disabled"}:
        return "hex"
    return mode or "off"


def server_command(args: argparse.Namespace, cert_path: Path, key_path: Path) -> list[str]:
    listen_ip = args.listen_ip
    stun_listen_ip = args.stun_listen_ip or listen_ip
    content_base_url = args.content_base_url
    if not content_base_url:
        content_base_url = f"http://{listen_ip}:{args.http_port}{args.content_base_path}"

    bap_endpoint = f"{listen_ip}:{args.bap_port}"
    activity_endpoint = f"{listen_ip}:{args.activity_port}"
    activity_state_udp_endpoint = resolved_activity_state_udp_endpoint(args)
    peer_udp_endpoint = args.peer_udp_endpoint
    stun_ports = list(args.stun_ports)
    local_world_port = local_activity_state_udp_port(args)
    world_udp_addr = ""
    if local_world_port:
        if stun_listen_ip == listen_ip:
            stun_ports = [port for port in stun_ports if port != local_world_port]
        world_udp_addr = f"{listen_ip}:{local_world_port}"
    stun_addrs = ",".join(f"{stun_listen_ip}:{port}" for port in stun_ports)

    cmd = [
        *default_server_command_prefix(args),
        "-http",
        f"{listen_ip}:{args.http_port}",
        "-https",
        f"{listen_ip}:{args.https_port}",
        "-https-accept-cleartext",
        "-cert",
        str(cert_path),
        "-key",
        str(key_path),
        "-signon-feature-flags",
        args.signon_feature_flags,
        "-signon-retail-content-config",
        "-signon-retail-content-base-url",
        content_base_url,
        "-content-manifest-file",
        str(args.content_manifest_file),
        "-stun",
        stun_addrs,
        "-world-udp",
        world_udp_addr,
        "-lobby-tcp",
        f"{listen_ip}:{args.lobby_port}",
        "-bap-push-mode",
        resolved_bap_push_mode(args),
        "-bap-0a-response",
        "off",
        "-bap-tcp",
        f"{bap_endpoint},{activity_endpoint}",
        "-bap-advertise",
        bap_endpoint,
        "-bap-replay-capture",
        args.replay_capture,
        "-bap-replay-activity-endpoint",
        activity_endpoint,
        "-bap-replay-peer-udp-endpoint",
        peer_udp_endpoint,
        "-bap-replay-activity-state-udp-endpoint",
        activity_state_udp_endpoint,
    ]

    if args.bap_push_hex:
        cmd.extend(["-bap-push-hex", args.bap_push_hex])
    if args.bap_push_trigger:
        cmd.extend(["-bap-push-trigger", args.bap_push_trigger])
    if args.bap_push_cadence:
        cmd.extend(["-bap-push-cadence", args.bap_push_cadence])
    if args.bap_push_start_delay and args.bap_push_start_delay != "0":
        cmd.extend(["-bap-push-start-delay", args.bap_push_start_delay])
    if args.bap_push_delay and args.bap_push_delay != "0":
        cmd.extend(["-bap-push-delay", args.bap_push_delay])
    if args.bap_push_delays:
        cmd.extend(["-bap-push-delays", args.bap_push_delays])
    if args.bap_push_rewrite_selected_account_token:
        cmd.append("-bap-push-rewrite-selected-account-token")

    if args.defer_launch_tail:
        cmd.append("-bap-replay-suppress-launch-skipped-promotion")
    endpoint_tail_delay = (args.endpoint_launch_tail_delay or "").strip()
    if endpoint_tail_delay and endpoint_tail_delay != "0":
        cmd.extend(["-bap-replay-endpoint-launch-tail-delay", endpoint_tail_delay])
    endpoint_tail_skip = args.endpoint_launch_tail_frame_skip
    if endpoint_tail_skip > 0:
        cmd.extend(["-bap-replay-endpoint-launch-tail-frame-skip", str(endpoint_tail_skip)])
    endpoint_tail_limit = args.endpoint_launch_tail_frame_limit
    if endpoint_tail_limit >= 0:
        cmd.extend(["-bap-replay-endpoint-launch-tail-frame-limit", str(endpoint_tail_limit)])
    if args.activity_capture:
        cmd.extend(["-bap-replay-activity-capture", args.activity_capture])
    if args.activity_connection:
        cmd.extend(["-bap-replay-activity-connection", args.activity_connection])
    if args.activity_selected_account_terminal:
        cmd.extend(
            [
                "-bap-replay-activity-selected-account-terminal",
                args.activity_selected_account_terminal,
            ]
        )
    if args.demo_vault_gjallarhorn:
        cmd.append("-bap-demo-vault-gjallarhorn")
        cmd.extend(
            [
                "-bap-demo-vault-gjallarhorn-incident-ordinal",
                str(args.demo_vault_gjallarhorn_incident_ordinal),
            ]
        )
        if args.demo_vault_item_kind:
            cmd.extend(["-bap-demo-vault-item-kind", args.demo_vault_item_kind])
    cmd.extend(
        [
            "-bap-demo-character-item-target-key",
            args.demo_character_item_target_key,
            "-bap-demo-character-item-source-kind",
            args.demo_character_item_source_kind,
            "-bap-demo-character-item-kind",
            args.demo_character_item_kind,
            "-bap-demo-character-item-rewrite-mode",
            args.demo_character_item_rewrite_mode,
        ]
    )
    cmd.extend(compat_profile_server_args(args))
    for extra in args.server_arg or []:
        cmd.append(extra)
    return cmd


async def pump_process_output(proc: subprocess.Popen[str], log_path: Path, prefix: str) -> None:
    if proc.stdout is None:
        return
    log_path.parent.mkdir(parents=True, exist_ok=True)
    with log_path.open("a", encoding="utf-8") as logfile:
        while True:
            line = await asyncio.to_thread(proc.stdout.readline)
            if line == "":
                break
            logfile.write(line)
            logfile.flush()
            print(f"{prefix}{line}", end="")


async def wait_for_process_exit(proc: subprocess.Popen[str], stop: asyncio.Event) -> None:
    await asyncio.to_thread(proc.wait)
    stop.set()


def write_metadata(out_dir: Path, args: argparse.Namespace, cert_path: Path, command: list[str]) -> None:
    server_bin = Path(command[0]) if command and command[0] == str(DEFAULT_SERVER_BIN) else None
    metadata: dict[str, Any] = {
        "started_at": utc_ts(),
        "mode": "custom-server",
        "listen_ip": args.listen_ip,
        "interface": args.interface,
        "ps3_ip": args.ps3_ip,
        "stun_listen_ip": args.stun_listen_ip,
        "dns_port": args.dns_port,
        "dns_patterns": list(args.domain),
        "dns_log": str(out_dir / "dns.jsonl"),
        "pcap": str(out_dir / "traffic.pcap"),
        "server_log": str(out_dir / "d1-server.log"),
        "server_command": command,
        "compat_profile": args.compat_profile,
        "compat_profile_server_args": compat_profile_server_args(args),
        "replay_capture": args.replay_capture,
        "activity_capture": args.activity_capture,
        "activity_connection": args.activity_connection,
        "peer_udp_endpoint": args.peer_udp_endpoint,
        "activity_state_udp_endpoint": resolved_activity_state_udp_endpoint(args),
        "bap_push_mode": resolved_bap_push_mode(args),
        "bap_push_hex": args.bap_push_hex,
        "bap_push_trigger": args.bap_push_trigger,
        "bap_push_cadence": args.bap_push_cadence,
        "bap_push_start_delay": args.bap_push_start_delay,
        "bap_push_delay": args.bap_push_delay,
        "bap_push_rewrite_selected_account_token": args.bap_push_rewrite_selected_account_token,
        "defer_launch_tail": args.defer_launch_tail,
        "endpoint_launch_tail_delay": args.endpoint_launch_tail_delay,
        "endpoint_launch_tail_frame_skip": args.endpoint_launch_tail_frame_skip,
        "endpoint_launch_tail_frame_limit": args.endpoint_launch_tail_frame_limit,
        "demo_vault_gjallarhorn": args.demo_vault_gjallarhorn,
        "demo_vault_gjallarhorn_incident_ordinal": args.demo_vault_gjallarhorn_incident_ordinal,
        "demo_vault_item_kind": args.demo_vault_item_kind,
        "world_udp_listener": f"{args.listen_ip}:{local_activity_state_udp_port(args)}" if local_activity_state_udp_port(args) else "",
        "world_udp_port": args.world_udp_port,
        "server_cert_mode": "fixed" if args.server_cert else "generated-ca",
        "ca_cert": str(args.ca_cert),
        "server_cert": str(cert_path),
        "server_bin": str(server_bin) if server_bin else "",
        "server_bin_mtime": datetime.fromtimestamp(server_bin.stat().st_mtime).isoformat() if server_bin and server_bin.exists() else "",
    }
    (out_dir / "capture_metadata.json").write_text(json.dumps(metadata, indent=2) + "\n", encoding="utf-8")


async def run(args: argparse.Namespace) -> int:
    apply_compat_profile(args)

    out_dir = args.out_dir.expanduser()
    if args.timestamped_out_dir:
        out_dir = out_dir / datetime.now().strftime("%Y%m%d-%H%M%S")

    if not args.listen_ip:
        raise SystemExit("--listen-ip is required")
    ipaddress.IPv4Address(args.listen_ip)
    if args.stun_listen_ip:
        ipaddress.IPv4Address(args.stun_listen_ip)
    if args.world_udp_port <= 0 or args.world_udp_port > 65535:
        raise SystemExit("--world-udp-port must be in 1..65535")
    if not args.interface and not args.no_tcpdump:
        raise SystemExit("--interface is required unless --no-tcpdump is used")
    if args.content_manifest_file and not args.content_manifest_file.exists():
        raise SystemExit(f"content manifest does not exist: {args.content_manifest_file}")
    if bool(args.server_cert) != bool(args.server_key):
        raise SystemExit("--server-cert and --server-key must be provided together")
    fixed_cert_path = args.server_cert.expanduser() if args.server_cert else None
    fixed_key_path = args.server_key.expanduser() if args.server_key else None
    if fixed_cert_path is not None and not fixed_cert_path.exists():
        raise SystemExit(f"server cert does not exist: {fixed_cert_path}")
    if fixed_key_path is not None and not fixed_key_path.exists():
        raise SystemExit(f"server key does not exist: {fixed_key_path}")

    ensure_default_server_binary(args)

    if args.print_server_command:
        cert_path = fixed_cert_path or out_dir / "leaf-certs" / "d1-custom-server.crt"
        key_path = fixed_key_path or out_dir / "leaf-certs" / "d1-custom-server.key"
        command = [] if args.no_server else server_command(args, cert_path, key_path)
        print(" ".join(command))
        return 0

    out_dir.mkdir(parents=True, exist_ok=True)
    ca: CertificateAuthority | None = None
    if fixed_cert_path is not None and fixed_key_path is not None:
        cert_path, key_path = fixed_cert_path, fixed_key_path
    else:
        ca = CertificateAuthority(
            cert_path=args.ca_cert.expanduser(),
            key_path=args.ca_key.expanduser(),
            leaf_dir=out_dir / "leaf-certs",
        )
        ca.ensure()
        cert_path, key_path = ca.ensure_leaf("d1-custom-server", list(args.cert_name))
    command = [] if args.no_server else server_command(args, cert_path, key_path)

    write_metadata(out_dir, args, cert_path, command)
    dns_log = JsonlWriter(out_dir / "dns.jsonl")
    tcpdump_proc: subprocess.Popen[bytes] | None = None
    server_proc: subprocess.Popen[str] | None = None
    output_task: asyncio.Task[None] | None = None
    server_exit_task: asyncio.Task[None] | None = None
    dns_transport: asyncio.DatagramTransport | None = None

    stop = asyncio.Event()
    loop = asyncio.get_running_loop()
    for sig in (signal.SIGINT, signal.SIGTERM):
        with suppress(NotImplementedError):
            loop.add_signal_handler(sig, stop.set)

    try:
        tcpdump_proc = start_tcpdump(args, out_dir)
        if tcpdump_proc is not None:
            print(f"tcpdump writing {out_dir / 'traffic.pcap'} on {args.interface}")

        dns_transport, _ = await loop.create_datagram_endpoint(
            lambda: DNSProtocol(
                listen_ip=args.listen_ip,
                patterns=list(args.domain),
                upstream=args.dns_upstream,
                log=dns_log,
                forward_unknown=not args.no_dns_forward,
            ),
            local_addr=(args.listen_ip, args.dns_port),
        )
        print(f"DNS listening on {args.listen_ip}:{args.dns_port}")

        if not args.no_server:
            print("starting d1-server:")
            print("  " + " ".join(command))
            server_proc = subprocess.Popen(
                command,
                cwd=Path.cwd(),
                stdout=subprocess.PIPE,
                stderr=subprocess.STDOUT,
                text=True,
                bufsize=1,
                env=os.environ.copy(),
            )
            output_task = asyncio.create_task(pump_process_output(server_proc, out_dir / "d1-server.log", "[d1-server] "))
            server_exit_task = asyncio.create_task(wait_for_process_exit(server_proc, stop))
            await asyncio.sleep(args.server_start_grace)
            if server_proc.poll() is not None:
                raise RuntimeError(f"d1-server exited early with code {server_proc.returncode}; see {out_dir / 'd1-server.log'}")

        print(f"custom-server capture dir: {out_dir}")
        print(f"PS3 DNS should be set to: {args.listen_ip}")
        print(f"compatibility profile: {args.compat_profile}")
        print(f"0x2b peer UDP endpoint policy: {args.peer_udp_endpoint}")
        print(f"0x12d activity/world UDP endpoint: {resolved_activity_state_udp_endpoint(args)}")
        if ca is not None:
            print(f"server TLS cert signed by capture CA: {ca.cert_path}")
        else:
            print(f"server TLS cert: {cert_path}")
        await stop.wait()
    finally:
        if dns_transport is not None:
            dns_transport.close()
        if server_proc is not None and server_proc.poll() is None:
            server_proc.terminate()
            with suppress(subprocess.TimeoutExpired):
                server_proc.wait(timeout=5)
            if server_proc.poll() is None:
                server_proc.kill()
        if tcpdump_proc is not None:
            tcpdump_proc.terminate()
            with suppress(subprocess.TimeoutExpired):
                tcpdump_proc.wait(timeout=5)
            if tcpdump_proc.poll() is None:
                tcpdump_proc.kill()
        if server_exit_task is not None:
            server_exit_task.cancel()
        if output_task is not None:
            with suppress(asyncio.CancelledError):
                await output_task
        dns_log.close()
    return 0


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--listen-ip", help="Mac IPv4 address on the PS3-facing network")
    parser.add_argument(
        "--stun-listen-ip",
        default="",
        help=(
            "IPv4 address used only for d1-server STUN/NAT UDP listeners; "
            "defaults to --listen-ip. Useful when RPCS3 rewrites STUN traffic "
            "to a different loopback address such as 127.0.0.2."
        ),
    )
    parser.add_argument("--interface", help="tcpdump interface facing the PS3; use the bridge member, not bridge1, when possible")
    parser.add_argument("--ps3-ip", help="optional tcpdump filter for the PS3 IPv4 address")
    parser.add_argument("--out-dir", type=Path, default=Path("captures/ps3/traffic"))
    parser.add_argument("--timestamped-out-dir", action="store_true", default=True)
    parser.add_argument("--no-timestamped-out-dir", dest="timestamped_out_dir", action="store_false")
    parser.add_argument("--ca-cert", type=Path, default=Path(".d1/ps3-capture-ca/ca.pem"))
    parser.add_argument("--ca-key", type=Path, default=Path(".d1/ps3-capture-ca/ca.key"))
    parser.add_argument(
        "--server-cert",
        type=Path,
        default=None,
        help="fixed TLS certificate passed directly to d1-server instead of generating a leaf from --ca-cert",
    )
    parser.add_argument(
        "--server-key",
        type=Path,
        default=None,
        help="fixed TLS private key passed directly to d1-server with --server-cert",
    )
    parser.add_argument("--dns-port", type=int, default=53)
    parser.add_argument("--dns-upstream", default="8.8.8.8")
    parser.add_argument("--no-dns-forward", action="store_true", help="return NXDOMAIN for unmatched DNS names")
    parser.add_argument("--tcpdump", default="tcpdump")
    parser.add_argument("--no-tcpdump", action="store_true")
    parser.add_argument("--tcpdump-filter", default="", help="extra tcpdump filter expression appended after PS3 host filter")
    parser.add_argument(
        "--domain",
        action="append",
        default=list(DEFAULT_DNS_PATTERNS),
        help="domain or wildcard pattern to answer with --listen-ip; may be repeated",
    )
    parser.add_argument(
        "--cert-name",
        action="append",
        default=list(DEFAULT_CERT_NAMES),
        help="DNS SAN to include in the d1-server TLS certificate; may be repeated",
    )

    parser.add_argument("--no-server", action="store_true", help="only run DNS/tcpdump, leaving d1-server management manual")
    parser.add_argument("--server-bin", help="d1-server binary to run; defaults to .d1/bin/d1-server-current when present")
    parser.add_argument(
        "--no-rebuild-server",
        action="store_true",
        help="do not auto-build .d1/bin/d1-server-current when repo Go sources are newer",
    )
    parser.add_argument("--server-arg", action="append", help="extra argument appended to the d1-server command; may be repeated")
    parser.add_argument("--server-start-grace", type=float, default=1.0, help="seconds to wait for early d1-server failure")
    parser.add_argument("--print-server-command", action="store_true", help="print the d1-server command and exit")
    parser.add_argument("--http-port", type=int, default=80)
    parser.add_argument("--https-port", type=int, default=443)
    parser.add_argument("--bap-port", type=int, default=7501)
    parser.add_argument("--activity-port", type=int, default=30001)
    parser.add_argument("--lobby-port", type=int, default=3074)
    parser.add_argument("--stun-ports", type=parse_ports, default=parse_ports("3478,3074,3075"))
    parser.add_argument(
        "--world-udp-port",
        type=int,
        default=DEFAULT_WORLD_UDP_PORT,
        help="UDP port used when deriving the default 0x12d activity/world endpoint from --listen-ip",
    )
    parser.add_argument("--signon-feature-flags", default="0")
    parser.add_argument("--content-manifest-file", type=Path, default=DEFAULT_MANIFEST)
    parser.add_argument("--content-base-url", default="", help="override full retail content base URL advertised by SignOn")
    parser.add_argument("--content-base-path", default="/retail/v1", help="path used when deriving content base URL from --listen-ip")
    parser.add_argument("--replay-capture", default=DEFAULT_REPLAY_CAPTURE)
    parser.add_argument("--activity-capture", default="", help="optional BAP JSONL replay used only for the activity listener")
    parser.add_argument("--activity-connection", default="", help="optional 0-based captured activity connection index")
    parser.add_argument(
        "--demo-vault-gjallarhorn",
        action="store_true",
        help="enable d1-server's opt-in demo vault Gjallarhorn resource-row push",
    )
    parser.add_argument(
        "--demo-vault-gjallarhorn-incident-ordinal",
        type=int,
        default=3,
        help="activity selected-account kind-0x12 ordinal that triggers the demo vault item push",
    )
    parser.add_argument(
        "--demo-vault-item-kind",
        default="0x8e0f",
        help="with --demo-vault-gjallarhorn, rewrite the captured Khvostov compact item-kind references to this raw 16-bit value; use 0 to keep 0x8e0e",
    )
    parser.add_argument(
        "--demo-character-item-target-key",
        default="0x60000019d4579372",
        help="runtime item key to rewrite in selected-character resource-list payloads",
    )
    parser.add_argument(
        "--demo-character-item-source-kind",
        default="0x8e0e",
        help="expected captured compact item kind before selected-character rewrite",
    )
    parser.add_argument(
        "--demo-character-item-kind",
        default="0",
        help="rewrite selected-character compact item-kind references to this raw 16-bit value; 0 disables",
    )
    parser.add_argument(
        "--demo-character-item-rewrite-mode",
        choices=["coherent", "runtime-only", "references-only"],
        default="coherent",
        help="selected-character item rewrite scope",
    )
    parser.add_argument(
        "--compat-profile",
        choices=COMPAT_PROFILE_CHOICES,
        default="none",
        help=(
            "diagnostic replay compatibility bundle. "
            "tower-20260605-flags keeps the current capture but enables the older selected-account flags; "
            "tower-20260605 recreates the older mixed June 4 capture profile that reached the second fly-in."
        ),
    )
    parser.add_argument(
        "--peer-udp-endpoint",
        default="none",
        help="0x2b Demonware player peer UDP endpoint policy; defaults to 'none' to remove player P2P peers",
    )
    parser.add_argument(
        "--activity-state-udp-endpoint",
        default="",
        help="0x12d activity/world UDP endpoint to advertise; defaults to --listen-ip:--world-udp-port",
    )
    parser.add_argument(
        "--bap-push-mode",
        default="off",
        help="d1-server -bap-push-mode value; --bap-push-hex implies hex when left off",
    )
    parser.add_argument(
        "--bap-push-hex",
        default="",
        help="comma-separated d1-server -bap-push-hex entries, for example 0x9:<hex>",
    )
    parser.add_argument(
        "--bap-push-trigger",
        default="post-nat",
        help="d1-server -bap-push-trigger value, including post-id-<bap-id>[-N|-from-N]",
    )
    parser.add_argument(
        "--bap-push-cadence",
        default="burst",
        help="d1-server -bap-push-cadence value: burst, per-trigger, chunk:<n>, or repeat-burst",
    )
    parser.add_argument(
        "--bap-push-start-delay",
        default="0",
        help="Go duration for d1-server -bap-push-start-delay",
    )
    parser.add_argument(
        "--bap-push-delay",
        default="0",
        help="Go duration for d1-server -bap-push-delay",
    )
    parser.add_argument(
        "--bap-push-delays",
        default="",
        help="comma-separated Go durations for d1-server -bap-push-delays",
    )
    parser.add_argument(
        "--bap-push-rewrite-selected-account-token",
        action="store_true",
        help="rewrite BAP 0x09 push selected-account service tokens to the current live activity token",
    )
    parser.add_argument(
        "--no-defer-launch-tail",
        dest="defer_launch_tail",
        action="store_false",
        help=(
            "do not pass -bap-replay-suppress-launch-skipped-promotion; "
            "by default the post-0x11 0x7b/0x12d Tower launch tail is held until "
            "the later launch poll/status boundary"
        ),
    )
    parser.add_argument(
        "--endpoint-launch-tail-delay",
        default=DEFAULT_ENDPOINT_LAUNCH_TAIL_DELAY,
        help=(
            "Go duration passed to -bap-replay-endpoint-launch-tail-delay. "
            "Default 0 keeps the deferred tail tied to the next launch poll/status request; "
            "non-zero values are experimental fixed-timer probes."
        ),
    )
    parser.add_argument(
        "--endpoint-launch-tail-frame-limit",
        type=int,
        default=-1,
        help=(
            "Diagnostic cap passed to -bap-replay-endpoint-launch-tail-frame-limit. "
            "-1 sends all deferred post-0x11 tail frames; 0 drops the tail."
        ),
    )
    parser.add_argument(
        "--endpoint-launch-tail-frame-skip",
        type=int,
        default=0,
        help=(
            "Diagnostic skip passed to -bap-replay-endpoint-launch-tail-frame-skip. "
            "Use 1 to suppress the first deferred post-0x11 tail frame while sending later frames."
        ),
    )
    parser.add_argument("--activity-selected-account-terminal", default="minimal-poll-post15-state")
    return asyncio.run(run(parser.parse_args()))


if __name__ == "__main__":
    raise SystemExit(main())
