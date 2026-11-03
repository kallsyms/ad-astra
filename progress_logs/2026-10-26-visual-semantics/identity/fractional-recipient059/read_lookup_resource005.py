#!/usr/bin/env python3
"""Resolve only the captured resource handle and its native query word."""

import argparse
import json
from pathlib import Path
import signal
import time

from read_lookup_selector003 import OUTER, EXPECTED_CELL, GUARDS


HANDLE = 0x808027F3
RESOURCE_ROOT = 0x01896D50
CODE = {**GUARDS, 0x001FC49C: 0x80630004}


def pointer(address, extent=4):
    if address % 4 or not 0x10000 <= address <= 0x70000000 - extent:
        raise ValueError('source-derived pointer or extent is outside the read domain')
    return address


def bank(handle):
    signed = handle - 0x100000000 if handle & 0x80000000 else handle
    shifted = (signed >> 13) & 0xFFFFFFFF
    return shifted & ((shifted >> 18) | 0x3FF)


class Read:
    def __init__(self, client):
        self.client, self.saved, self.bytes = client, {}, 0

    def words(self, addresses):
        if self.bytes + 4 * len(addresses) > 128:
            raise ValueError('fixed 128-byte budget exhausted')
        for address in addresses:
            pointer(address)
        values = self.client.read_many([('read32', address) for address in addresses])
        self.bytes += 4 * len(addresses)
        if len(values) != len(addresses):
            raise ValueError('partial typed read')
        for address, value in zip(addresses, values):
            if address in self.saved and self.saved[address] != value:
                raise ValueError('retained source word changed')
            self.saved[address] = value
        return values

    def word(self, address):
        return self.words([address])[0]


def observe(client, identity):
    before = identity()
    read = Read(client)
    if read.words([*CODE, OUTER, EXPECTED_CELL]) != [*CODE.values(), EXPECTED_CELL, HANDLE]:
        raise ValueError('native code, static cell or captured handle differs')
    owner = pointer(read.word(RESOURCE_ROOT))
    tables = pointer(read.word(owner))
    selected_bank = bank(HANDLE)
    if selected_bank != 0x401 or (HANDLE & 0x1FFF) != 0x7F3:
        raise ValueError('fixed native handle arithmetic differs')
    table = pointer(tables + selected_bank * 64, 64)
    data, stride, mask = read.words([table + offset for offset in (0x10, 0x30, 0x34)])
    if not 12 <= stride <= 0x100000 or stride % 4:
        raise ValueError('resource slot stride differs from the bounded representation')
    pointer(data)
    slot = pointer(data + (HANDLE & 0x1FFF) * stride, 12)
    slot_words = read.words([slot, slot + 4, slot + 8])
    resolved = pointer((slot - (slot_words[2] & mask)) & 0xFFFFFFFF, 8)
    prefix = read.words([resolved, resolved + 4])
    addresses = list(read.saved)
    read.words(addresses)
    if identity() != before:
        raise ValueError('native lifetime changed')
    return {'status': 'stable_fixed_resource_query_word_only', 'before_after': before,
            'handle': f'{HANDLE:08x}', 'registry_owner': owner, 'tables': tables,
            'bank': selected_bank, 'table': table, 'data': data, 'stride': stride,
            'mask': mask, 'slot': slot, 'slot_words': slot_words,
            'resolved': resolved, 'resource_prefix_u32': prefix,
            'derived_query_word_u32': prefix[1], 'derived_query_word_hex': f'{prefix[1]:08x}',
            'retained_words': {f'{address:08x}': f'{value:08x}' for address, value in read.saved.items()},
            'fixed_guest_bytes_read': read.bytes, 'guest_calls': 0, 'writes': 0, 'inputs': 0,
            'limit': 'One exact source-qualified resource resolution and its +4 query word. No pool enumeration, member target invocation, installed-tag assumption, receiver/World field binding or visual effect is established.'}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--qualification', type=Path, required=True)
    parser.add_argument('--output', type=Path, required=True)
    args = parser.parse_args()
    expected = json.loads(args.qualification.read_text())
    with args.output.open('x') as stream:
        result = {'status': 'refused_resource_diagnostic_only', 'started_unix': time.time(),
                  'guest_calls': 0, 'writes': 0, 'inputs': 0}
        try:
            from rpcs3_assist_probe import process_identity
            from rpcs3_transition_state import verify_peer
            from rpcs3ctl import PineClient
            port = expected.get('port', 28012)
            client = PineClient(port, timeout=0.3)

            def identity():
                if list(process_identity()) != [expected['pid'], expected['start_ticks']]:
                    raise ValueError('tracked process lifetime differs')
                verify_peer(port, expected['pid'])
                actual = {'title': client.query_string('id'),
                          'version': client.query_string('game-version'),
                          'uuid': client.query_string('uuid'), 'state': client.status()['status']}
                if actual != {'title': 'NPUB31202', 'version': '01.24',
                              'uuid': expected['uuid'], 'state': 'running'}:
                    raise ValueError('native title, build or running state differs')
                return {'pid': expected['pid'], 'start_ticks': expected['start_ticks'], **actual}

            def expired(_signal, _frame):
                raise TimeoutError('three-second resource read expired')

            signal.signal(signal.SIGALRM, expired)
            signal.setitimer(signal.ITIMER_REAL, 3)
            result.update(observe(client, identity))
        except Exception as error:
            result['refusal'] = f'{type(error).__name__}: {error}'
        finally:
            signal.setitimer(signal.ITIMER_REAL, 0)
        result['finished_unix'] = time.time()
        stream.write(json.dumps(result, indent=2) + '\n')
    print(json.dumps({'status': result['status'], 'output': str(args.output),
                      'refusal': result.get('refusal')}))


if __name__ == '__main__':
    main()
