#!/usr/bin/env python3
"""Probe metrics through both real binaries using isolated databases/listeners.

Build the binaries first and supply a signed PS4 catalog.
Only subprocesses started here are stopped; all output goes into --output-dir.
"""
import argparse
import base64
import json
import os
from pathlib import Path
import secrets
import signal
import socket
import struct
import subprocess
import time
import urllib.error
import urllib.request

ROOT = Path(__file__).resolve().parents[1]


def port(udp=False):
    with socket.socket(type=socket.SOCK_DGRAM if udp else socket.SOCK_STREAM) as s:
        s.bind(("127.0.0.1", 0))
        return s.getsockname()[1]


def request(url, data=None):
    try:
        with urllib.request.urlopen(url, data=data, timeout=3) as response:
            return response.status, response.read().decode()
    except urllib.error.HTTPError as error:
        return error.code, error.read().decode()


def wait_for(url, processes):
    deadline = time.monotonic() + 20
    while time.monotonic() < deadline:
        if any(p.poll() is not None for p in processes):
            raise RuntimeError("service exited; inspect output logs")
        try:
            status, body = request(url)
            if status == 200:
                return body
        except (OSError, urllib.error.URLError):
            pass
        time.sleep(0.1)
    raise RuntimeError(f"service did not start: {url}")


def sample(body, name, **labels):
    for line in body.splitlines():
        if line.startswith(name + "{") or line.startswith(name + " "):
            if all(f'{key}="{value}"' in line for key, value in labels.items()):
                return float(line.split()[-1])
    raise AssertionError(f"missing metric {name} {labels}")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--d1-binary", type=Path, required=True)
    parser.add_argument("--auth-binary", type=Path, required=True)
    parser.add_argument("--output-dir", type=Path, required=True)
    parser.add_argument("--orbis-manifest", type=Path, required=True)
    parser.add_argument("--orbis-manifest-public-key", type=Path)
    args = parser.parse_args()
    catalog = ["-orbis-manifest", str(args.orbis_manifest.resolve())]
    if args.orbis_manifest_public_key:
        catalog += ["-orbis-manifest-public-key", str(args.orbis_manifest_public_key.resolve())]
    provider = ["-shadnet-webapi", "http://127.0.0.1:31315"]
    out = args.output_dir.resolve()
    out.mkdir(parents=True, exist_ok=False)
    os.chmod(out, 0o700)
    tcp_ports = set()
    while len(tcp_ports) < 7:
        tcp_ports.add(port())
    hp, tls, bap, activity, gm, ah, am = sorted(tcp_ports)
    udp = port(udp=True)
    clients = out / "consumers.json"
    clients.write_text("[]\n")
    commands = [
        [str(args.d1_binary.resolve()), "serve", "-db", str(out / "game.sqlite"),
         *provider, *catalog, "-http", f"127.0.0.1:{hp}",
         "-https", f"127.0.0.1:{tls}", "-bap-main", f"127.0.0.1:{bap}",
         "-bap-activity", f"127.0.0.1:{activity}", "-stun", f"127.0.0.1:{udp}",
         "-metrics", f"127.0.0.1:{gm}"],
        [str(args.auth_binary.resolve()), *provider, "-listen", f"127.0.0.1:{ah}",
         "-origin", f"http://127.0.0.1:{ah}", "-db", str(out / "auth.sqlite"),
         "-consumers", str(clients), "-metrics", f"127.0.0.1:{am}"],
    ]
    env = dict(os.environ)
    # Do not inherit live account-service configuration or credentials.
    for key in list(env):
        if key.startswith("AD_ASTRA_") or key == "BUNGIE_API_KEY":
            del env[key]
    env["AD_ASTRA_ENCRYPTION_KEY"] = base64.b64encode(secrets.token_bytes(32)).decode()
    processes, logs = [], []
    try:
        for name, command in zip(("game", "auth"), commands):
            log = (out / f"{name}.log").open("w")
            logs.append(log)
            processes.append(subprocess.Popen(command, cwd=ROOT, env=env, stdout=log, stderr=subprocess.STDOUT))
        urls = [f"http://127.0.0.1:{p}/metrics" for p in (gm, am)]
        for url in urls:
            wait_for(url, processes)
        with urllib.request.urlopen(f"http://127.0.0.1:{hp}/orbis/content_manifest/m", timeout=3) as response:
            assert response.read() == args.orbis_manifest.read_bytes()
        wait_for(f"http://127.0.0.1:{hp}/D1/Platform/Destiny/SearchDestinyPlayer/2/smoke/", processes)
        wait_for(f"http://127.0.0.1:{ah}/", processes)
        assert request(f"http://127.0.0.1:{ah}/oauth/token", b"grant_type=authorization_code")[0] == 401
        with socket.create_connection(("127.0.0.1", bap), timeout=3) as s:
            s.sendall(b"\x00")  # truncated frame then EOF; read failure, no login
        with socket.socket(type=socket.SOCK_DGRAM) as s:
            s.settimeout(3)
            s.sendto(struct.pack("!HHI12s", 1, 0, 0x2112A442, b"metrics-test"), ("127.0.0.1", udp))
            response, _ = s.recvfrom(1500)
            assert response[:2] == b"\x01\x01"
        deadline = time.monotonic() + 5
        while True:
            game = request(urls[0])[1]
            if (sample(game, "ad_astra_connections_active", transport="bap_main") == 0
                    and 'mechanism="bap",result="rejected"' in game):
                break
            if time.monotonic() >= deadline:
                raise AssertionError("BAP teardown metrics did not settle")
            time.sleep(0.05)
        auth = request(urls[1])[1]
        assert sample(game, "ad_astra_auth_attempts_total", mechanism="bap", result="rejected") == 1
        assert sample(game, "ad_astra_players_connected") == 0
        assert sample(game, "ad_astra_players_active") == 0
        assert sample(game, "ad_astra_connections_total", transport="bap_main") == 1
        assert sample(game, "ad_astra_protocol_messages_total", transport="stun", direction="in") == 1
        assert sample(game, "ad_astra_protocol_messages_total", transport="stun", direction="out") == 1
        assert sample(game, "ad_astra_http_requests_total", surface="api", status="200") >= 1
        assert sample(auth, "ad_astra_auth_attempts_total", mechanism="oauth_exchange", result="rejected") == 1
        summary = {}
        for name, body in (("game", game), ("auth", auth)):
            assert sample(body, "go_sql_open_connections") >= 1
            assert sample(body, "go_memstats_heap_alloc_bytes") > 0
            rss = sample(body, "process_resident_memory_bytes")
            assert rss > 0
            (out / f"{name}.prom").write_text(body)
            summary[name] = {"rss_bytes": int(rss), "scrape": "passed"}
        # Operator endpoint is never mounted on the public account listener.
        assert request(f"http://127.0.0.1:{ah}/metrics")[0] == 404
        (out / "summary.json").write_text(json.dumps(summary, indent=2) + "\n")
        print(json.dumps(summary))
    finally:
        for p in processes:
            if p.poll() is None:
                p.send_signal(signal.SIGTERM)
        for p in processes:
            try:
                p.wait(timeout=10)
            except subprocess.TimeoutExpired:
                p.kill()
                p.wait()
        for log in logs:
            log.close()


if __name__ == "__main__":
    main()
