#!/usr/bin/env python3
"""Smoke-test a built service image using disposable SQLite state and public keys."""
import argparse
import base64
import json
import os
from pathlib import Path
import subprocess
import tempfile
import time
import urllib.error
import urllib.request
import uuid


def docker(*args):
    return subprocess.check_output(["docker", *args], text=True).strip()


def get(url):
    with urllib.request.urlopen(url, timeout=2) as response:
        return response.read()


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("service", choices=("d1-server", "auth"))
    parser.add_argument("image")
    parser.add_argument("--platform", choices=("linux/amd64", "linux/arm64"),
                        help="Require this image architecture and run it explicitly")
    parser.add_argument("--qemu-static", type=Path,
                        help="Run ARM64 through this host-native static QEMU binary; no binfmt registration")
    args = parser.parse_args()
    if args.qemu_static and args.platform != "linux/arm64":
        parser.error("--qemu-static requires --platform linux/arm64")
    platform_args = []
    if args.platform:
        actual = docker("image", "inspect", "--format", "{{.Os}}/{{.Architecture}}", args.image)
        if actual != args.platform:
            raise RuntimeError(f"image platform {actual!r} does not match {args.platform!r}")
        platform_args = ["--platform", args.platform]
    port = 8080 if args.service == "d1-server" else 8090
    name = "ad-astra-smoke-" + uuid.uuid4().hex[:12]
    with tempfile.TemporaryDirectory() as directory:
        config = Path(directory)
        config.chmod(0o755)
        public_key = Path(__file__).resolve().parents[1] / "v2/internal/http/testdata/rpcn-public.pem"
        (config / "rpcn.pem").write_bytes(public_key.read_bytes())
        (config / "consumers.json").write_text("[]")
        for child in config.iterdir():
            child.chmod(0o644)
        options = ["-rpcn-public-key", "/config/rpcn.pem", "-metrics", "0.0.0.0:9090"]
        env = []
        if args.service == "d1-server":
            options += ["-seed", "none", "-http", "0.0.0.0:8080", "-trace-dir", "/data/traces"]
        else:
            options += ["-listen", "0.0.0.0:8090", "-consumers", "/config/consumers.json"]
            env = ["-e", "AD_ASTRA_ENCRYPTION_KEY=" + base64.b64encode(os.urandom(32)).decode()]
        emulator_args = []
        if args.qemu_static:
            emulator = args.qemu_static.resolve(strict=True)
            if not emulator.is_file() or not os.access(emulator, os.X_OK):
                parser.error("--qemu-static must name an executable file")
            entrypoint = json.loads(docker("image", "inspect", "--format",
                                           "{{json .Config.Entrypoint}}", args.image))
            if not entrypoint:
                raise RuntimeError("image has no service entrypoint")
            emulator_args = ["-v", f"{emulator}:/test-tools/qemu-aarch64:ro",
                             "--entrypoint", "/test-tools/qemu-aarch64"]
            options = [*entrypoint, *options]
        try:
            docker("run", "-d", *platform_args, "--name", name, "--read-only",
                   "--tmpfs", "/data:uid=65532,gid=65532,mode=0700",
                   "--tmpfs", "/tmp:mode=1777", "-v", f"{config}:/config:ro",
                   "-p", f"127.0.0.1::{port}", "-p", "127.0.0.1::9090",
                   *env, *emulator_args, args.image, *options)
            address = "http://" + docker("port", name, f"{port}/tcp")
            metrics = "http://" + docker("port", name, "9090/tcp") + "/metrics"
            for attempt in range(40):
                try:
                    assert b"go_memstats_alloc_bytes" in get(metrics)
                    break
                except (OSError, AssertionError):
                    if attempt == 39:
                        raise
                    time.sleep(0.25)
            if args.service == "d1-server":
                assert "changelog history loaded" in docker("logs", name), "image is missing readable commit history"
                manifest_request = urllib.request.Request(
                    address + "/content/manifest",
                    headers={"Host": "www1.signon.deadorbit.net"})
                with urllib.request.urlopen(manifest_request, timeout=2) as response:
                    assert response.headers.get("X-D1-Private-Server") == "content-manifest"
                    assert response.read(), "embedded signed content manifest is empty"
                result = json.loads(get(address + "/D1/Platform/Destiny/SearchDestinyPlayer/2/nobody/"))
                assert result["ErrorCode"] == 1 and result["Response"] == [], result
                request = urllib.request.Request(address + "/D1/Platform/Destiny/EquipItem/", data=b"{}", headers={"Content-Type": "application/json"})
                try:
                    urllib.request.urlopen(request, timeout=2).close()
                    raise AssertionError("unauthenticated inventory mutation was accepted")
                except urllib.error.HTTPError as error:
                    assert error.code == 503, error.code  # No identity consumer configured.
            else:
                assert b"Ad Astra" in get(address + "/")
                result = json.loads(get(address + "/.well-known/oauth-authorization-server"))
                assert result["authorization_endpoint"].endswith("/oauth/authorize"), result
            if args.qemu_static:
                print("Explicit userspace QEMU used; image and host binfmt registrations unchanged")
            print(f"{args.service} ({args.platform or 'default platform'}): non-root startup, SQLite, HTTP and metrics passed")
        except Exception:
            print(docker("logs", name))
            raise
        finally:
            subprocess.run(["docker", "rm", "-f", name], stdout=subprocess.DEVNULL, check=False)


if __name__ == "__main__":
    main()
