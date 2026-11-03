#!/usr/bin/env python3
"""Read only the source-qualified CUI manager list heads; no heap scan."""
import argparse
import hashlib
import json
from pathlib import Path
import struct
import sys
import time

sys.path.insert(0, '/run/tools')
from rpcs3ctl import PineClient
from rpcs3_assist_probe import process_identity
from rpcs3_transition_state import verify_peer


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument('--pid', type=int, required=True)
    parser.add_argument('--start-ticks', type=int, required=True)
    parser.add_argument('--source', type=Path, required=True)
    parser.add_argument('--output', type=Path, required=True)
    args = parser.parse_args()
    source = json.loads(args.source.read_text())
    assert source['source_elf_sha256'] == 'c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8'
    assert not args.output.exists()
    started = time.monotonic()
    client = PineClient(timeout=1)
    count = 0

    def words(addresses):
        nonlocal count
        assert all(0x10000 <= x < 0xc0000000 and x % 4 == 0 for x in addresses)
        count += len(addresses) * 4
        assert count <= 4096 and time.monotonic() - started <= 4
        return client.read_many([('read32', x) for x in addresses])

    def owner():
        assert process_identity() == (args.pid, args.start_ticks)
        verify_peer(28012, args.pid)
        snap = client.snapshot()
        assert snap['id'] == 'NPUB31202' and snap['game-version'] == '01.24'
        assert snap['uuid'] == 'PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a'
        assert client.status()['status'] == 'running'

    def code():
        for span in source['raw_spans']:
            address = int(span['start'], 16)
            raw = bytes.fromhex(span['hex'])
            assert b''.join(struct.pack('>I', x) for x in words(range(address, address + len(raw), 4))) == raw

    record = {'time_unix': time.time(), 'pid': args.pid, 'start_ticks': args.start_ticks}
    try:
        owner()
        code()
        addresses = [0x01b3a660 + 0x880]
        addresses += [0x01b3a660 + offset + i for offset in (0x78, 0xa0) for i in range(0, 0x28, 4)]
        first = words(addresses)
        assert first[0] >> 24 != 0
        code()
        assert words(addresses) == first
        owner()
        record.update(status='observed', addresses=[f'{x:08x}' for x in addresses], words=[f'{x:08x}' for x in first], source_process_guards_passed=True)
    except Exception as error:
        record.update(status='refused', refusal=type(error).__name__ + ': ' + str(error))
    record.update(guest_read_bytes=count, elapsed_seconds=time.monotonic() - started)
    args.output.write_text(json.dumps(record, indent=2) + '\n')
    print(json.dumps(record))


if __name__ == '__main__':
    main()
