#!/usr/bin/env python3
"""Finite, read-only account-offer snapshot through the qualified unlock root."""

import argparse
import hashlib
import json
from pathlib import Path
import time

from rpcs3ctl import PineClient
from rpcs3_assist_probe import process_identity
from rpcs3_transition_state import verify_peer


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--pid", type=int, required=True)
    parser.add_argument("--start-ticks", type=int, required=True)
    parser.add_argument("--source", type=Path, required=True)
    parser.add_argument("--source-sha256", required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    source_bytes = args.source.read_bytes()
    if hashlib.sha256(source_bytes).hexdigest() != args.source_sha256:
        raise RuntimeError("source receipt changed")
    source = json.loads(source_bytes)
    client = PineClient(timeout=1)
    started = time.monotonic()
    count = 0

    def owner():
        if process_identity() != (args.pid, args.start_ticks):
            raise RuntimeError("owned process changed")
        verify_peer(28012, args.pid)
        if (client.query_string("uuid") != "PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a"
                or client.query_string("id") != "NPUB31202"
                or client.query_string("game-version") != "01.24"
                or client.status()["status"] != "running"):
            raise RuntimeError("native lifecycle changed")

    def read(address, size):
        nonlocal count
        if (address % 4 or size % 4 or not 0 < size <= 1024
                or not 0x10000 <= address <= 0xBFFFFFFF - size):
            raise RuntimeError("bounded aligned read required")
        count += size
        if count > 8192 or time.monotonic() - started > 3:
            raise RuntimeError("finite read budget exceeded")
        return b"".join(value.to_bytes(4, "big") for value in client.read_many(
            [("read32", a) for a in range(address, address + size, 4)]))

    result = {"time_unix": time.time(), "pid": args.pid, "start_ticks": args.start_ticks,
              "source_sha256": args.source_sha256, "writes": []}
    try:
        owner()
        for span in source["spans"]:
            expected = bytes.fromhex(span["hex"])
            if read(span["start"], len(expected)) != expected:
                raise RuntimeError("native source guard differs: " + span["name"])
        root = source["root"]
        context = read(root, 0x20)
        account = int.from_bytes(context[8:12], "big")
        if not 0x10000 <= account < 0xBFFF0000 or account % 4:
            raise RuntimeError("qualified account pointer unavailable")
        header = read(account, 0x10)
        statuses = read(account + source["decoded_offers_offset"], source["count"])
        queue = read(0x01B3A410, 0xC4)
        if (read(root + 8, 4) != context[8:12] or read(account, 0x10) != header
                or read(account + source["decoded_offers_offset"], source["count"]) != statuses):
            raise RuntimeError("account/root/complete status array changed")
        owner()
        result.update(status="stable_account_offer_snapshot", context_hex=context.hex(),
                      account_address=account, account_header_hex=header.hex(),
                      decoded_offers_hex=statuses.hex(),
                      decoded_statuses={str(i): statuses[i] - 256 if statuses[i] >= 128 else statuses[i]
                                        for i in (1, 221, 231, 248)},
                      promotion_manager_diagnostic_hex=queue.hex())
    except Exception as error:
        result.update(status="refused_diagnostic_only", refusal=str(error))
    result.update(guest_read_bytes=count, elapsed_seconds=time.monotonic() - started)
    with args.output.open("x") as stream:
        stream.write(json.dumps(result, indent=2) + "\n")
    print(json.dumps({k: result[k] for k in ("status", "guest_read_bytes")}))


if __name__ == "__main__":
    main()
