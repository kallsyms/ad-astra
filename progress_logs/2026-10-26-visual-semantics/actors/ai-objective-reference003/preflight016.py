"""Actual owned-container output/binary/config checks before native startup."""
import argparse
import hashlib
import json
import os
from pathlib import Path


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def writable(directory):
    path = Path(directory) / ".output-canary016"
    with path.open("xb") as stream:
        stream.write(b"created")
        stream.flush()
        os.fsync(stream.fileno())
    try:
        with path.open("ab") as stream:
            stream.write(b" appended")
            stream.flush()
            os.fsync(stream.fileno())
        assert path.read_bytes() == b"created appended"
    finally:
        path.unlink()
    return dict(directory=directory, create_append_fsync_cleanup=True)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("kind", choices=("client", "server"))
    args = parser.parse_args()
    assert os.getuid() == 0
    result = dict(kind=args.kind, uid=os.getuid())
    if args.kind == "client":
        import yaml
        checks = {
            "/run/bin/rpcn34/rpcs3": "fe2b034f1315a1bb62523b91cf4f9fd8d81fdee1e04b03eca78029840087a12a",
            "/run/client/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf":
                "81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c",
        }
        for path, expected in checks.items():
            assert digest(Path(path)) == expected, path
        config = yaml.safe_load(Path("/run/client/rpcs3/config.yml").read_text())
        assert "LLVM" in config["Core"]["PPU Decoder"]
        assert "LLVM" in config["Core"]["SPU Decoder"]
        assert config["Video"]["Renderer"] == "Vulkan"
        assert os.environ["NVIDIA_DRIVER_CAPABILITIES"] == "all"
        result.update(binary_checks=checks, PPU=config["Core"]["PPU Decoder"],
                      SPU=config["Core"]["SPU Decoder"], renderer=config["Video"]["Renderer"])
        directories = ("/run/evidence/setup", "/run/evidence/client", "/run/evidence/server",
                       "/run/probe", "/run/shots", "/run/.d1")
    else:
        assert digest(Path("/proc/1/exe")) == "c1c6ebbfde6d603118820cfdd4748d0dbfc00988274ba8c01ac21a7c7e0bd753"
        ports = {}
        for protocol in ("tcp", "tcp6", "udp", "udp6"):
            rows = Path("/proc/net/" + protocol).read_text().splitlines()[1:]
            ports[protocol] = sorted({int(row.split()[1].split(":")[-1], 16)
                                      for row in rows if not protocol.startswith("tcp") or row.split()[3] == "0A"})
        assert {8080, 8443, 10000, 30001} <= set(ports["tcp"] + ports["tcp6"])
        assert {3074, 3478} <= set(ports["udp"] + ports["udp6"])
        result["listeners"] = ports
        directories = ("/run/server", "/run/probe", "/run/evidence/server")
    result["outputs"] = [writable(directory) for directory in directories]
    print(json.dumps(result))


if __name__ == "__main__":
    main()
