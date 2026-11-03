#!/usr/bin/env python3
"""Bounded read-only timing of the exact 1.24 NUX interface during admission."""
import argparse
import json
from pathlib import Path
import time

from rpcs3ctl import PineClient
from rpcs3_assist_probe import process_identity
from rpcs3_transition_state import verify_peer


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--pid', type=int, required=True)
    parser.add_argument('--output', type=Path, required=True)
    parser.add_argument('--seconds', type=float, default=150)
    args = parser.parse_args()
    assert 1 <= args.seconds <= 180
    verify_peer(28012, args.pid)
    process = process_identity()
    client = PineClient(28012)
    assert process[0] == args.pid
    assert client.query_string('uuid') == 'PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a'
    assert client.query_string('id') == 'NPUB31202'
    assert client.query_string('game-version') == '01.24'
    start = time.monotonic()
    with args.output.open('x') as stream:
        while time.monotonic() - start < args.seconds:
            before = time.time()
            assert process_identity() == process
            address = client.read('read32', 0x01ab683c)
            assert 0x10000 <= address < 0x70000000 and address % 4 == 0
            words = client.read_many([('read32', address + n) for n in range(0, 160, 4)])
            core_after = client.read_many([('read32', address + n) for n in (0, 4, 0x38)])
            stable = core_after == [words[0], words[1], words[14]]
            assert client.read('read32', 0x01ab683c) == address
            assert process_identity() == process
            clock = client.read('read32', 0x01ab6710)
            ticks = client.read('read32', clock + 12) if 0x10000 <= clock < 0xbfffff00 and clock % 4 == 0 else None
            resource = client.read('read32', 0x01ab63c0)
            assert 0x10000 <= resource < 0xbfffff00
            account = client.read_many([('read32', resource + n) for n in (8, 12)])
            assert account == [0x40000000, 0x1abad13f]
            flags = client.read('read32', resource + 0x410)
            ui = client.read('read32', 0x01b28860)
            assert 0x10000 <= ui < 0xbfffff00
            ui_bytes = client.read_many([('read8', ui + n) for n in (0, 1, 0x2968, 0x125a)])
            ui_predicate = bool(ui_bytes[2] and not ui_bytes[0] and ui_bytes[1])
            ui_enabled = bool(ui_bytes[3]) if ui_predicate else True
            resource_after = client.read('read32', 0x01ab63c0)
            assert resource_after == resource
            assert client.read_many([('read32', resource_after + n) for n in (8, 12)]) == account
            assert client.read('read32', 0x01b28860) == ui
            assert process_identity() == process
            row = dict(start_unix=before, end_unix=time.time(), process=process,
                       address=address, raw_hex=''.join(f'{word:08x}' for word in words),
                       sequence_tag=f'{words[0]:08x}', row=words[1], queue_count=words[14],
                       active_byte=(words[6] >> 24) & 255, core_after=core_after,
                       core_stable=stable, native_ticks=ticks,
                       gate_flag_word=f'{flags:08x}', gate_bit4=bool(flags & 16),
                       ui_gate_bytes=ui_bytes, ui_gate_effective_enabled=ui_enabled,
                       account_key_hex='400000001abad13f',
                       mode='read-only non-atomic source-qualified interface and gate context')
            stream.write(json.dumps(row) + '\n')
            stream.flush()
            time.sleep(0.5)
    verify_peer(28012, args.pid)


if __name__ == '__main__':
    main()
