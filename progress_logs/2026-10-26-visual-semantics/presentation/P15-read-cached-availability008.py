#!/usr/bin/env python3
"""Read only already-cached source-qualified flag providers; never invoke getters."""
import argparse
import json
from pathlib import Path
import struct
import sys
import time

sys.path.insert(0, "/run/tools")
from rpcs3ctl import PineClient


def pointer(address):
    if address & 3 or not 0x10000 <= address < 0xC0000000:
        raise RuntimeError("invalid cached-provider pointer")
    return address


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--pid", type=int, required=True)
    parser.add_argument("--start-ticks", type=int, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    client = PineClient(28012)
    started = time.time()

    def guard():
        proc = Path("/proc") / str(args.pid)
        if int((proc / "stat").read_text().rsplit(")", 1)[1].split()[19]) != args.start_ticks:
            raise RuntimeError("native process lifetime changed")
        if b"/run/rpcs3" not in (proc / "cmdline").read_bytes():
            raise RuntimeError("native process command differs")
        if client.status()["status"] != "running" or client.query_string("uuid") != "PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a":
            raise RuntimeError("wrong native process/build")
        if client.query_string("id") != "NPUB31202" or client.query_string("game-version") != "01.24":
            raise RuntimeError("wrong title/version")

    def read():
        provider = pointer(client.read("read32", 0x01897CEC))
        if client.read("read32", provider) != 0x013E6478:
            raise RuntimeError("cached-provider class differs from the qualified implementation")
        slots = []
        for offset, expected_opd, expected_entry in [(0x5C, 0x0184EEC8, 0x001CFBE0),
                                                       (0x68, 0x0184EEE0, 0x001CFDF0),
                                                       (0x6C, 0x0184EEE8, 0x001CFEA0)]:
            opd = client.read("read32", 0x013E6478 + offset)
            if opd != expected_opd or client.read("read32", opd) != expected_entry:
                raise RuntimeError("cached-provider getter implementation differs")
            slots.append({"slot": offset, "opd": opd, "entry": expected_entry})
        roots = client.read_many([("read32", address) for address in (0x01A20864, 0x01A20870, 0x01A20874)])
        caches = []
        for label, address in zip(("primary", "alternate_context", "alternate_merged"), roots):
            row = {"label": label, "base": address, "available": address != 0}
            if address:
                pointer(address)
                words = client.read_many([("read32", address + i) for i in range(0, 16, 4)])
                row["first16_hex"] = b"".join(struct.pack(">I", value) for value in words).hex()
                if label != "alternate_context":
                    row["flag434_byte"] = client.read("read8", address + 0x1BA)
            caches.append(row)
        return {"provider": provider, "vtable": 0x013E6478, "getter_slots": slots,
                "cache_roots": roots, "cached_views": caches}

    guard()
    first = read()
    second = read()
    guard()
    if first != second:
        raise RuntimeError("cached provider/source changed during the bounded read")
    result = {"started_unix": started, "finished_unix": time.time(), "pid": args.pid,
              "start_ticks": args.start_ticks, "non_atomic": True, **second,
              "memory_writes": 0, "guest_calls": 0,
              "source": "infrastructure/anomaly-runtime-flag434-cached-provider002.json",
              "limit": "Already-cached views only; dirty/alternate selection and final predicate remain separate."}
    with args.output.open("x") as stream:
        stream.write(json.dumps(result, indent=2) + "\n")
    print(json.dumps(result))


if __name__ == "__main__":
    main()
