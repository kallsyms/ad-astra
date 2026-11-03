"""Finite exactly-once route066 requests; uncertain work is never resent."""
import argparse
import copy
import fcntl
import hashlib
import json
import os
from pathlib import Path
import time

BINARY = '806aa0ff8991805d45672120a31db1530be2ab9dcd1cea61580d4127e1420f4e'
SOURCE = 'd39211321fdae9d83a4f893cfe88e4e3eb68f7516c919bc0a2427d73741a2bd8'
LABELS = ('inspect', 'capture', 'setup', 'A', 'B', 'A2', 'stop')
CONTEXT = ('session_id', 'catalog', 'activity', 'selection', 'generation',
           'occurrence', 'epoch', 'current', 'character_key')


def require(value, message):
    if not value:
        raise RuntimeError(message)


def echo(request):
    full = dict(case_id='', action='', scope='', domain='', expected_session_id='',
                catalog='', registry=0, family=0, sensor_name='', baseline_id='', field='',
                value=None, setup_state=None, parameters=None, deadline_unix_milli=0)
    full.update(request)
    return full


def validate(row, request, digest, config, previous=None):
    require(row.get('request') == echo(request) and row.get('request_sha256') == digest
            and row.get('binary_sha256') == BINARY and row.get('source_digest') == SOURCE,
            'full Go echo/source/binary differs; never resend')
    observed = request['action'] in ('inspect', 'capture')
    require(row.get('status') == ('observed' if observed else 'written'),
            'receipt refused/uncertain; never resend')
    result = row['result']
    require(result['catalog'] == 'exclusion-zone' and result['current']['Index'] == 144
            and result['character_key'] == config['character'], 'owned Current/source differs')
    if previous is not None:
        require(all(result[k] == previous[k] for k in CONTEXT), 'held admission/lifetime changed')
    if not observed:
        require(result['requested'] == result['committed'], 'whole committed snapshot differs')
        before, after = result['before'], result['committed']
        require(all(before[k] == after[k] for k in ('player', 'effective', 'lifetime', 'mission')),
                'unrelated player/lifetime/quiet mission mutation')
        if request['action'] == 'publish':
            expected = copy.deepcopy(before)
            expected['actor']['Route']['Operation'] = request['value']
            require(expected == after, 'mutation exceeds the sole typed ParameterIndex')
        elif request['action'] == 'setup':
            actor = after['actor']
            require(actor['Enabled'] is True and actor['Generation'] > 0
                    and actor['Commands'] is None and actor['Passengers'] is None
                    and actor['Route']['Operation'] == 0
                    and actor['Route']['Reference'] == dict(Registry=0x420903E4, Family=56, Index=67),
                    'command-free typed setup differs')
        elif request['action'] == 'restore':
            require(after['actor']['Enabled'] is False
                    and after['actor']['Generation'] != before['actor']['Generation'],
                    'ordinary typed stop did not retire the test generation')
    return result


def send(config, label, native=None):
    require(label in LABELS, 'unsupported finite route step')
    probe = Path(config['probe_dir'])
    archive = probe / 'requests'
    archive.mkdir(exist_ok=True)
    with (archive / '.lock').open('a') as lock:
        fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
        def retained(name):
            row = json.loads((archive / (name + '.receipt.json')).read_text())
            require(row['status'] in ('written', 'observed') and row['binary_sha256'] == BINARY
                    and row['source_digest'] == SOURCE, 'prior terminal is not qualified')
            return row['result']
        request = dict(case_id=config['trial_id'] + '-' + label, action='inspect', scope='activity',
                       domain='exclusion_route066', catalog='exclusion-zone', registry=0x420903E4,
                       family=2, sensor_name='sq_dropship_base__pilot',
                       baseline_id=config['trial_id'] + '-baseline')
        previous = None
        if label != 'inspect':
            previous = retained('inspect')
            request['expected_session_id'] = previous['session_id']
            request['action'] = 'capture' if label == 'capture' else 'setup' if label == 'setup' else 'restore' if label == 'stop' else 'publish'
            if label in ('A', 'B', 'A2'):
                request.update(field='/Route/ParameterIndex', value=1 if label == 'B' else 0)
            require(native is not None and native['qualified']
                    and native['character'] == config['character']
                    and native['current'] == 144
                    and 0 <= time.time() - native['finished_unix'] <= 2,
                    'fresh exact owned native context is required')
            require(native['process'] == config['process'], 'native lifetime differs')
            if label not in ('capture', 'setup'):
                expected = 1 if label == 'A2' else 0
                if label == 'stop':
                    expected = config['last_known_index']
                require(not native['player_only'] and native['actuator']['parameter_index'] == expected,
                        'pre-publication native parameter differs')
        request['deadline_unix_milli'] = int(time.time() * 1000) + 3000
        active = probe / 'request.json'
        if active.exists():
            old = hashlib.sha256(active.read_bytes()).hexdigest()
            require(any(json.loads(p.read_text()).get('request_sha256') == old
                        and json.loads(p.read_text()).get('status') in ('written', 'observed')
                        for p in archive.glob('*.receipt.json')), 'previous request lacks terminal; no resend')
        blob = (json.dumps(request, indent=2) + '\n').encode()
        digest = hashlib.sha256(blob).hexdigest()
        for path in (archive / (label + '.json'), probe / (label + '.pending')):
            with path.open('xb') as stream:
                stream.write(blob)
                stream.flush()
                os.fsync(stream.fileno())
        os.replace(probe / (label + '.pending'), active)
        journal = probe / 'receipt.jsonl'
        while time.time() <= request['deadline_unix_milli'] / 1000 + 2:
            for line in journal.read_text().splitlines() if journal.exists() else ():
                try:
                    row = json.loads(line)
                except json.JSONDecodeError:
                    continue
                if row.get('request_sha256') == digest and row.get('status') != 'planned':
                    with (archive / (label + '.receipt.json')).open('x') as stream:
                        json.dump(row, stream, indent=2)
                    return validate(row, request, digest, config, previous)
            time.sleep(.05)
        raise RuntimeError('terminal absent; retain recording/request and never resend')


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('label', choices=LABELS)
    parser.add_argument('--config', type=Path, required=True)
    parser.add_argument('--native', type=Path)
    args = parser.parse_args()
    result = send(json.loads(args.config.read_text()), args.label,
                  json.loads(args.native.read_text()) if args.native else None)
    print(json.dumps(dict(label=args.label, session_id=result['session_id'], completed=True)))
