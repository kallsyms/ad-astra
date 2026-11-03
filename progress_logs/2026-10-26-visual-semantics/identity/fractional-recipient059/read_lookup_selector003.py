#!/usr/bin/env python3
"""Read one source-qualified interface selector; no further lookup or guest call."""

import argparse
import json
from pathlib import Path
import signal
import time


OUTER = 0x018F2AB0
EXPECTED_CELL = 0x01BDFB48
GUARDS = {0x00CD3784: 0x3CC0018F, 0x00CD3798: 0x80E62AB0,
          0x00CD37A8: 0x80870000}


def observe(client, identity):
    before = identity()
    addresses = [*GUARDS, OUTER]
    words = client.read_many([('read32', address) for address in addresses])
    if words != [*GUARDS.values(), EXPECTED_CELL]:
        raise ValueError('exact native code or static selector cell differs')
    selector = client.read('read32', EXPECTED_CELL)
    after_words = client.read_many([('read32', address) for address in [*addresses, EXPECTED_CELL]])
    if after_words != [*words, selector] or identity() != before:
        raise ValueError('code, selector or native lifetime changed')
    return {'status': 'stable_source_selector_word_only', 'before_after': before,
            'outer_address': OUTER, 'cell': EXPECTED_CELL,
            'selector_word_u32': selector, 'selector_word_hex': f'{selector:08x}',
            'code_guards': {f'{key:08x}': f'{value:08x}' for key, value in GUARDS.items()},
            'fixed_guest_bytes_read': 40, 'guest_calls': 0, 'writes': 0, 'inputs': 0,
            'limit': 'Only the uint32 argument supplied to 00147340 is observed. Its declared type and meaning remain unqualified: no GUID, registration-index, pointer, field-source or visible-effect inference. No further lookup was performed.'}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--qualification', type=Path, required=True)
    parser.add_argument('--output', type=Path, required=True)
    args = parser.parse_args()
    expected = json.loads(args.qualification.read_text())
    with args.output.open('x') as stream:
        result = {'status': 'refused_selector_diagnostic_only', 'started_unix': time.time(),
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
                raise TimeoutError('three-second selector read expired')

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
