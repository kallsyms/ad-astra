#!/usr/bin/env python3
"""Run a physical-PS3 capture while routing Destiny traffic to d1-v2-server.

This is the local-private-server counterpart to tools/ps3_capture_mitm.py.  It
does not forward SignOn to retail.  Instead it:

- answers Destiny DNS names with the Mac's PS3-facing IPv4 address;
- starts tcpdump for later packet inspection;
- starts d1-v2-server with PS3-facing HTTP/HTTPS/BAP/STUN/world-UDP listeners,
  a per-capture database, and decrypted BAP traces under <capture>/decrypted;
  and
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
DEFAULT_SERVER_BIN = Path(".d1/bin/d1-v2-server")
SERVER_PACKAGE = "./v2/cmd/d1-v2-server"
DEFAULT_WORLD_UDP_PORT = 3074
DEFAULT_SEED = "tower-solo-gold"
SEED_CHOICES = ("none", "tower-solo-gold", "d1-showcase", "guardian-intro")


def repo_go_source_mtime() -> float:
    newest = 0.0
    for root in (Path("v2"), Path("internal")):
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
    build_cmd = ["go", "build", "-o", str(path), SERVER_PACKAGE]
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
    print("building current d1-v2-server:")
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
        return [args.server_bin, "serve"]
    if DEFAULT_SERVER_BIN.exists():
        return [str(DEFAULT_SERVER_BIN), "serve"]
    return ["go", "run", SERVER_PACKAGE, "serve"]


def world_udp_addr(args: argparse.Namespace) -> str:
    return f"{args.listen_ip}:{args.world_udp_port}"


def stun_addrs(args: argparse.Namespace) -> str:
    stun_listen_ip = args.stun_listen_ip or args.listen_ip
    ports = list(args.stun_ports)
    if stun_listen_ip == args.listen_ip:
        # The world listener owns this UDP port on the shared address.
        ports = [port for port in ports if port != args.world_udp_port]
    return ",".join(f"{stun_listen_ip}:{port}" for port in ports)


def server_command(args: argparse.Namespace, out_dir: Path, cert_path: Path, key_path: Path) -> list[str]:
    listen_ip = args.listen_ip
    content_base_url = args.content_base_url
    if not content_base_url:
        content_base_url = f"http://{listen_ip}:{args.http_port}{args.content_base_path}"

    cmd = [
        *default_server_command_prefix(args),
        "-db",
        str(args.db or out_dir / "server.sqlite"),
        "-seed",
        args.seed,
        "-trace-dir",
        str(out_dir / "decrypted"),
        "-metrics",
        args.metrics,
        "-changelog-git-dir",
        args.changelog_git_dir,
        "-http",
        f"{listen_ip}:{args.http_port}",
        "-https",
        f"{listen_ip}:{args.https_port}",
        "-cert",
        str(cert_path),
        "-key",
        str(key_path),
        "-content-manifest-file",
        str(args.content_manifest_file),
        "-content-base-url",
        content_base_url,
        "-bap-main",
        f"{listen_ip}:{args.bap_port}",
        "-bap-activity",
        f"{listen_ip}:{args.activity_port}",
        "-stun",
        stun_addrs(args),
        "-world-udp",
        world_udp_addr(args),
    ]
    if args.stun_alternate_ip:
        cmd.extend(["-stun-alternate-ip", args.stun_alternate_ip])
    if args.rpcn_public_key:
        cmd.extend(["-rpcn-public-key", str(args.rpcn_public_key)])
    else:
        # A physical PS3 signs in through PSN, not RPCN, so it has no ticket
        # the server can verify. Cleartext on the HTTPS port is only permitted
        # together with unauthenticated local logins.
        cmd.extend(["-insecure-local-auth", "-https-accept-cleartext"])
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
        "server": "d1-v2-server",
        "listen_ip": args.listen_ip,
        "interface": args.interface,
        "ps3_ip": args.ps3_ip,
        "stun_listen_ip": args.stun_listen_ip,
        "stun_alternate_ip": args.stun_alternate_ip,
        "dns_port": args.dns_port,
        "dns_patterns": list(args.domain),
        "dns_log": str(out_dir / "dns.jsonl"),
        "pcap": str(out_dir / "traffic.pcap"),
        "server_log": str(out_dir / "d1-server.log"),
        "server_command": command,
        "seed": args.seed,
        "changelog_git_dir": args.changelog_git_dir,
        "database": str(args.db or out_dir / "server.sqlite"),
        "bap_trace": str(out_dir / "decrypted" / "decrypted_bap.jsonl"),
        "auth": "rpcn" if args.rpcn_public_key else "insecure-local",
        "world_udp_listener": world_udp_addr(args),
        "server_cert_mode": "fixed" if args.server_cert else "generated-ca",
        "ca_cert": str(args.ca_cert),
        "server_cert": str(cert_path),
        "server_bin": str(server_bin) if server_bin else "",
        "server_bin_mtime": datetime.fromtimestamp(server_bin.stat().st_mtime).isoformat() if server_bin and server_bin.exists() else "",
    }
    (out_dir / "capture_metadata.json").write_text(json.dumps(metadata, indent=2) + "\n", encoding="utf-8")


async def run(args: argparse.Namespace) -> int:
    out_dir = args.out_dir.expanduser()
    if args.timestamped_out_dir:
        out_dir = out_dir / datetime.now().strftime("%Y%m%d-%H%M%S")

    if not args.listen_ip:
        raise SystemExit("--listen-ip is required")
    ipaddress.IPv4Address(args.listen_ip)
    if args.stun_listen_ip:
        ipaddress.IPv4Address(args.stun_listen_ip)
    if args.stun_alternate_ip:
        ipaddress.IPv4Address(args.stun_alternate_ip)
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
    if args.rpcn_public_key and not args.rpcn_public_key.exists():
        raise SystemExit(f"RPCN public key does not exist: {args.rpcn_public_key}")

    ensure_default_server_binary(args)

    if args.print_server_command:
        cert_path = fixed_cert_path or out_dir / "leaf-certs" / "d1-custom-server.crt"
        key_path = fixed_key_path or out_dir / "leaf-certs" / "d1-custom-server.key"
        command = [] if args.no_server else server_command(args, out_dir, cert_path, key_path)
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
    command = [] if args.no_server else server_command(args, out_dir, cert_path, key_path)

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
            print("starting d1-v2-server:")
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
                raise RuntimeError(f"d1-v2-server exited early with code {server_proc.returncode}; see {out_dir / 'd1-server.log'}")

        print(f"custom-server capture dir: {out_dir}")
        print(f"PS3 DNS should be set to: {args.listen_ip}")
        print(f"world UDP listener: {world_udp_addr(args)}")
        print(f"decrypted BAP trace: {out_dir / 'decrypted' / 'decrypted_bap.jsonl'}")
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
            "IPv4 address used only for d1-v2-server STUN/NAT UDP listeners; "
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
        help="fixed TLS certificate passed directly to d1-v2-server instead of generating a leaf from --ca-cert",
    )
    parser.add_argument(
        "--server-key",
        type=Path,
        default=None,
        help="fixed TLS private key passed directly to d1-v2-server with --server-cert",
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
        help="DNS SAN to include in the d1-v2-server TLS certificate; may be repeated",
    )

    parser.add_argument("--no-server", action="store_true", help="only run DNS/tcpdump, leaving server management manual")
    parser.add_argument("--server-bin", help=f"d1-v2-server binary to run; defaults to {DEFAULT_SERVER_BIN} when present")
    parser.add_argument(
        "--no-rebuild-server",
        action="store_true",
        help=f"do not auto-build {DEFAULT_SERVER_BIN} when repo Go sources are newer",
    )
    parser.add_argument("--server-arg", action="append", help="extra argument appended to the d1-v2-server command; may be repeated")
    parser.add_argument("--server-start-grace", type=float, default=1.0, help="seconds to wait for early server failure")
    parser.add_argument("--print-server-command", action="store_true", help="print the d1-v2-server command and exit")
    parser.add_argument(
        "--seed",
        choices=SEED_CHOICES,
        default=DEFAULT_SEED,
        help="initial seed for a new per-capture database",
    )
    parser.add_argument("--db", type=Path, default=None, help="database path; defaults to <capture>/server.sqlite")
    parser.add_argument(
        "--rpcn-public-key",
        type=Path,
        default=None,
        help="verify RPCN tickets with this key instead of using -insecure-local-auth (RPCS3/RPCN clients only)",
    )
    parser.add_argument(
        "--stun-alternate-ip",
        default="",
        help="second local IPv4 address for alternate-source SignOn NAT probe replies",
    )
    parser.add_argument("--metrics", default="", help="Prometheus listen address; empty disables")
    parser.add_argument(
        "--changelog-git-dir",
        default="",
        help="Git repository for the login changelog notice; empty (default) disables it",
    )
    parser.add_argument("--http-port", type=int, default=80)
    parser.add_argument("--https-port", type=int, default=443)
    parser.add_argument("--bap-port", type=int, default=10000)
    parser.add_argument("--activity-port", type=int, default=30001)
    parser.add_argument("--stun-ports", type=parse_ports, default=parse_ports("3478,3074,3075"))
    parser.add_argument(
        "--world-udp-port",
        type=int,
        default=DEFAULT_WORLD_UDP_PORT,
        help="world/activity UDP port on --listen-ip; removed from the STUN ports when they share an address",
    )
    parser.add_argument("--content-manifest-file", type=Path, default=DEFAULT_MANIFEST)
    parser.add_argument("--content-base-url", default="", help="override full retail content base URL advertised by SignOn")
    parser.add_argument("--content-base-path", default="/retail/v1", help="path used when deriving content base URL from --listen-ip")
    return asyncio.run(run(parser.parse_args()))


if __name__ == "__main__":
    raise SystemExit(main())
