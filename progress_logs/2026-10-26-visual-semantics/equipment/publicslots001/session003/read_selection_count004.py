#!/usr/bin/env python3
"""Read finite, source-rooted context headers; no native calls or guest writes."""
import argparse
import json
from pathlib import Path
import struct
import sys
import time

sys.path.insert(0, '/run/tools')
from rpcs3ctl import PineClient, read_pid


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument('--source', type=Path, required=True)
    parser.add_argument('--expected-pid', type=int, required=True)
    parser.add_argument('--expected-start-ticks', required=True)
    parser.add_argument('--output', type=Path, required=True)
    args = parser.parse_args()
    if args.output.exists():
        raise ValueError('exclusive diagnostic output required')
    source = json.loads(args.source.read_text())
    client = PineClient(timeout=3)
    identity = client.snapshot()
    assert identity['uuid'] == 'PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a'
    assert identity['id'] == 'NPUB31202' and identity['game-version'] == '01.24'
    assert client.status()['status'] == 'running'
    pid = read_pid()
    assert pid == args.expected_pid
    start = Path(f'/proc/{pid}/stat').read_text().rsplit(')', 1)[1].split()[19]
    assert start == args.expected_start_ticks
    total = 0
    started = time.monotonic()

    def words(addresses):
        nonlocal total
        assert all(0x10000 <= address < 0xdffffffc and address % 4 == 0 for address in addresses)
        total += len(addresses) * 4
        assert total <= 8192 and time.monotonic() - started < 8
        return client.read_many([('read32', address) for address in addresses])

    def verify():
        for span in source['raw_spans']:
            start = int(span['start'], 16)
            expected = bytes.fromhex(span['hex'])
            actual = b''.join(struct.pack('>I', word) for word in words(range(start, start + len(expected), 4)))
            assert actual == expected

    result = {'time_unix': time.time(), 'pid': pid, 'process_start_ticks': start,
              'identity': identity, 'source_receipt': source['id'], 'snapshots': []}
    try:
        verify()
        for repeat in range(2):
            manager, = words([0x01abca14])
            assert 0x10000 <= manager <= 0xdffb0000 and manager % 4 == 0
            initialized, = words([manager])
            assert initialized >> 24 != 0
            selectors = words([manager + 8, manager + 0x12208 + 8])
            assert all(value in (0, 1) for value in selectors)
            banks = []
            for domain in (0, 1):
                for bank in (0, 1):
                    context = manager + domain * 0x12208 + bank * 0x9100 + 0x10
                    membership = context + 0x400
                    addresses = [context + 0x8468, context + 0x408,
                                 membership + 0x28, membership + 0x2c,
                                 membership + 0x1c50, membership + 0x1c54,
                                 membership + 0x5bcc]
                    raw = words(addresses)
                    incoming = None
                    owners = []
                    if domain == 0 and selectors[0] == bank and 4 <= raw[0] <= 10:
                        assert 0 <= raw[6] < 20 and raw[4] <= 20
                        assert raw[5] & ~((1 << 20) - 1) == 0
                        # The exact local-only peer mask cannot lose any player bits
                        # in008c1098: its sole enabled peer is retained by i==L.
                        if raw[3] == 1 << raw[6]:
                            enabled = [i for i in range(20) if raw[5] & (1 << i)]
                            owner_addresses = [membership + 0x1c58 + i * 0xe0 + 0xc for i in enabled]
                            owners = [{'player': i, 'address': f'{address:08x}', 'owner_peer': owner}
                                      for i, address, owner in zip(enabled, owner_addresses, words(owner_addresses))]
                            incoming = sum(row['owner_peer'] == raw[6] for row in owners)
                    banks.append({'incoming_count_local_only_case': incoming,
                                  'player_owner_reads': owners,
                                  'domain': domain, 'bank': bank, 'selected': selectors[domain] == bank,
                                  'context': f'{context:08x}', 'membership': f'{membership:08x}',
                                  'addresses': [f'{address:08x}' for address in addresses],
                                  'raw_words': raw, 'mode': raw[0], 'session_guard': raw[1],
                                  'peer_count': raw[2], 'peer_mask': raw[3],
                                  'player_count': raw[4], 'player_mask': raw[5], 'local_peer': raw[6]})
            final_manager, = words([0x01abca14])
            final_selectors = words([manager + 8, manager + 0x12208 + 8])
            result['snapshots'].append({'time_unix': time.time(), 'manager': f'{manager:08x}',
                                        'initialized_word': initialized, 'initial_selectors': selectors,
                                        'final_selectors': final_selectors, 'banks': banks})
            assert final_manager == manager and final_selectors == selectors
        verify()
        first, last = result['snapshots']
        assert first['manager'] == last['manager'] and first['initial_selectors'] == last['initial_selectors']
        for a,b in zip(first['banks'],last['banks']):
            if b['selected']:
                assert a['raw_words'] == b['raw_words']
                assert words([int(address,16) for address in b['addresses']]) == b['raw_words']
        assert client.snapshot() == identity and client.status()['status'] == 'running'
        assert Path(f'/proc/{pid}/stat').read_text().rsplit(')', 1)[1].split()[19] == start
        result['source_process_guards_passed'] = True
    except Exception as error:
        result['refusal'] = type(error).__name__ + ': ' + str(error)
        result['source_process_guards_passed'] = False
    result['guest_read_bytes'] = total
    result['elapsed_seconds'] = time.monotonic() - started
    args.output.write_text(json.dumps(result, indent=2) + '\n')
    print(json.dumps(result))


if __name__ == '__main__':
    main()
