#!/usr/bin/env python3
"""Read the owned current talent widget context; never writes guest memory."""

import argparse
import hashlib
import json
import os
import re
import struct
import sys
from pathlib import Path

sys.path.insert(0, "/run/tools")
from rpcs3ctl import PineClient


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--pid", type=int, required=True)
    parser.add_argument("--runtime-key", required=True)
    parser.add_argument("--xp", type=int, required=True)
    parser.add_argument("--grid", type=int, required=True)
    parser.add_argument("--progression", type=int, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    process = Path(f"/proc/{args.pid}")
    identity = process.joinpath("stat").read_text().split()[21]
    if process.joinpath("comm").read_text().strip() != "rpcs3":
        raise SystemExit("owned process is not RPCS3")
    command = process.joinpath("cmdline").read_bytes().replace(b"\0", b" ").decode()
    if "/run/bin/rpcn34/rpcs3" not in command:
        raise SystemExit("unexpected runtime executable")
    client = PineClient(timeout=3)
    if client.status()["status"] != "running" or client.query_string("id") != "NPUB31202":
        raise SystemExit("wrong PINE game/state")
    elf_path = Path("/run/client/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf")
    elf = elf_path.read_bytes()
    if hashlib.sha256(elf).hexdigest() != "81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c":
        raise SystemExit("unqualified boot ELF")
    checks = {}
    for address in (0x10000, 0x7F7740, 0x7F9210, 0x13F6580):
        expected = [int.from_bytes(elf[a - 0x10000:a - 0x10000 + 4], "big") for a in range(address, address + 16, 4)]
        actual = [client.read("read32", a) for a in range(address, address + 16, 4)]
        if actual != expected:
            raise SystemExit(f"current guest code/vtable differs from exact ELF at {address:x}")
        checks[f"{address:08x}"] = {"expected": [f"{x:08x}" for x in expected], "actual": [f"{x:08x}" for x in actual]}
    log = Path("/run/client/rpcs3/RPCS3.log").read_text(errors="replace")[:1048576]
    match = re.search(r"vm::g_base_addr = ([0-9a-fA-F]+)", log)
    if not match:
        raise SystemExit("current runtime VM base missing")
    base = int(match[1], 16)
    windows = [(0x30000000, 0x34700000), (0x40000000, 0x40800000), (0x50000000, 0x50400000), (0x60000000, 0x60B00000)]
    buffers = []
    fd = os.open(process / "mem", os.O_RDONLY)
    try:
        if os.pread(fd, 4, base + 0x10000) != struct.pack(">I", client.read("read32", 0x10000)):
            raise SystemExit("VM/PINE mapping disagrees")
        for line in process.joinpath("maps").read_text().splitlines():
            extent, permissions, *_ = line.split()
            if "r" not in permissions:
                continue
            low, high = (int(x, 16) - base for x in extent.split("-"))
            for start, end in windows:
                lo, hi = max(low, start), min(high, end)
                if lo < hi:
                    data = os.pread(fd, hi - lo, base + lo)
                    if len(data) != hi - lo:
                        raise SystemExit("incomplete bounded mapping read")
                    buffers.append((lo, data))
        states = []
        needle = struct.pack(">3i", args.xp, 0, 0)
        for start, data in buffers:
            offset = 0
            while True:
                offset = data.find(needle, offset)
                if offset < 0:
                    break
                address = start + offset
                offset += 4
                body = os.pread(fd, 0x50, base + address)
                if len(body) == 0x50 and struct.unpack_from(">h", body, 0xC)[0] == args.progression and struct.unpack_from(">h", body, 0x20)[0] == args.grid:
                    states.append(address)
        candidates = []
        key = bytes.fromhex(args.runtime_key)
        for state in states:
            needle = struct.pack(">I", state)
            for start, data in buffers:
                offset = 0
                while True:
                    offset = data.find(needle, offset)
                    if offset < 0:
                        break
                    root = start + offset - 0x788
                    offset += 4
                    if root & 3 or not 0x10000 < root < 0xE0000000:
                        continue
                    try:
                        body = os.pread(fd, 0x890, base + root)
                    except OSError:
                        continue
                    if len(body) != 0x890 or body[0xE0] > 4 or body[0xCF] > 4 or body[0xE8] >= 36 or body[0x75B] > 16:
                        continue
                    reason = struct.unpack_from(">I", body, 0x75C)[0]
                    # 007f9210 refreshes the owned-item cache at root+830.
                    # Its full key at +840 and exact 013f6580 widget vtable
                    # identify current-key widgets; prefix+98 is not a key.
                    key_offsets = ["0x840"] if body[0x840:0x848] == key else []
                    if struct.unpack_from(">I", body)[0] != 0x13F6580 or not key_offsets or not (reason <= 64 or reason == 0xFFFFFFFF):
                        continue
                    candidates.append({"uiroot": f"{root:08x}", "state_pointer": f"{state:08x}",
                        "vtable": f"{struct.unpack_from('>I', body)[0]:08x}", "context": body[0xE0],
                        "resolver_kind": body[0xCF], "node": body[0xE8], "action_state": body[0x75B],
                        "reason": reason, "owned_key_offsets": key_offsets})
        same_lifetime = process.joinpath("stat").read_text().split()[21] == identity
        if not same_lifetime:
            raise SystemExit("process lifetime changed")
    finally:
        os.close(fd)
    result = {"purpose": "read-only source-directed owned talent UI discovery; no code breakpoint or guest/state write",
        "pid": args.pid, "start_ticks": identity, "same_lifetime": same_lifetime, "runtime_key": args.runtime_key,
        "expected_xp": [args.xp, 0, 0], "expected_grid": args.grid, "expected_progression": args.progression,
        "code_checks": checks, "bounded_scanned_bytes": sum(len(data) for _, data in buffers),
        "talent_states": [f"{s:08x}" for s in states], "candidates": candidates,
        "source": "captures/ps3/analysis/20261014-story-quest-progression-base-dark-howl/talent-ui-prerequisite-native.txt",
        "limits": ["Candidate fields are observations; context/action/reason meanings require the exact native consumer branch",
                   "Only current exact-key widgets are retained; a missing candidate is unresolved, not permission to bypass guards"]}
    args.output.parent.mkdir(parents=True, exist_ok=True)
    args.output.write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps(result))


if __name__ == "__main__":
    main()
