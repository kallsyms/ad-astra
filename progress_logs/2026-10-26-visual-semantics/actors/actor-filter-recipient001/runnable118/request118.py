"""Once-only file requests for the fixed actor118 private publisher."""
import argparse
import copy
import fcntl
import hashlib
import json
import os
from pathlib import Path
import time

import sequence118 as sequence
import states118

BINARY = 'c8df64133158aad85ad599bbccb2a17d3d3af211c4610042d66b2951083e3893'
SOURCE = '03b1dcfea99ff6eaf91ecd9dc46725819d8a22dc3e170c346da6557b90a103a7'
CONTEXT = ('session_id', 'catalog', 'activity', 'generation', 'occurrence', 'epoch', 'current', 'character_key')
STEPS = {
    'A-same-actor': ('publish', '/Predicates/0/Actor', states118.ACTOR, 'actor', 'actor'),
    'B-null': ('publish', '/Predicates/0/Actor', states118.NULL, 'actor', 'null'),
    'A2-actor': ('publish', '/Predicates/0/Actor', states118.ACTOR, 'null', 'actor'),
}
LABELS = ('inspect', 'capture-original', *STEPS, 'cleanup-authored-original')


def require(value, message):
    sequence.require(value, message)


def full_echo(request):
    echo = dict(case_id='', action='', scope='', domain='', expected_session_id='', catalog='',
                registry=0, family=0, sensor_name='', baseline_id='', field='', value=None,
                setup_state=None, parameters=None, deadline_unix_milli=0)
    echo.update(request)
    return echo


def context(result, character):
    value = {name: result[name] for name in CONTEXT}
    require(value['catalog'] == 'crotas-end' and value['current']['Index'] == 32 and
            value['character_key'] == character, 'actual owned Crota context differs')
    return value


def validate(row, request, digest, config, captured=None, before=None, after=None, owned=None):
    require(row.get('request') == full_echo(request) and row.get('request_sha256') == digest and
            row.get('source_digest') == SOURCE and row.get('binary_sha256') == BINARY,
            'terminal source/binary/full Go echo differs; never resend')
    observed = request['action'] in ('inspect', 'capture')
    require(row.get('status') == ('observed' if observed else 'written'),
            'terminal rejected or uncertain; never resend')
    result = row['result']
    current = context(result, config['native']['character'])
    if owned is not None:
        require(current == owned, 'complete admission/current ownership changed')
    if request['action'] == 'capture':
        require(result['baseline']['filter'] == states118.state('actor'),
                'captured original filter differs')
    elif not observed:
        require(result['captured_original'] == captured and
                result['before']['filter'] == states118.state(before) and
                all(result['before'][name] == captured[name]
                    for name in ('retained', 'effective', 'actor', 'holder', 'lifetime')) and
                result['requested_filter'] == states118.state(after) and
                result['committed'] == states118.state(after),
                'full before/requested/committed authority or held siblings differ')
    return result


def send(label, config):
    require(label in LABELS, 'unsupported actor118 action')
    probe = Path(config['probe_dir'])
    archive = probe / 'requests'
    require(probe.is_dir() and not probe.is_symlink(), 'existing owned probe directory required')
    archive.mkdir(exist_ok=True)
    with (archive / '.lock').open('a') as lock:
        fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
        return send_locked(label, config, probe, archive)


def send_locked(label, config, probe, archive):
    def retained(name):
        row = json.loads((archive / (name + '.receipt.json')).read_text())
        require(row.get('binary_sha256') == BINARY and row.get('source_digest') == SOURCE and
                row.get('status') in ('observed', 'written'), 'prior terminal is not qualified')
        return row

    request = dict(case_id=config['trial_id'] + '-' + label, action='inspect', scope='activity',
                   domain='council_actor118', catalog='crotas-end', registry=0x51D22AA9,
                   family=33, sensor_name='of_invulnerable', baseline_id=config['trial_id'] + '-original')
    captured, before, after, owned = None, None, None, None
    if label != 'inspect':
        inspection = retained('inspect')
        owned = context(inspection['result'], config['native']['character'])
        request['expected_session_id'] = owned['session_id']
        if label == 'capture-original':
            request['action'] = 'capture'
        else:
            capture = retained('capture-original')
            require(context(capture['result'], config['native']['character']) == owned,
                    'capture and inspection ownership differ')
            captured = capture['result']['baseline']
            native_path = Path(config['native_dir'], label + '-before.json')
            require(native_path.is_file() and not native_path.is_symlink(), 'original exclusive native report required')
            native = json.loads(native_path.read_text())
            if label == 'cleanup-authored-original':
                before = native['phase']
                after = 'actor'
                request['action'] = 'restore'
            else:
                action, field, value, before, after = STEPS[label]
                request.update(action=action, field=field, value=copy.deepcopy(value))
            sequence.check_native(native, before, native_path.stat().st_mtime)
            expected_identity = config['native']
            require(native['process'] == [expected_identity['pid'], expected_identity['start_ticks']] and
                    all(row['guardian'] == expected_identity['guardian'] and
                        isinstance(row['current'], list) and len(row['current']) == 3 and
                        row['current'][1:] == [expected_identity['current_hash'], 32]
                        for row in native['observations']),
                    'native lifetime/full owner/actual Current differs')
    request['deadline_unix_milli'] = int(time.time() * 1000) + 3000
    active = probe / 'request.json'
    if active.exists():
        previous = active.read_bytes()
        previous_hash = hashlib.sha256(previous).hexdigest()
        completed = [json.loads(path.read_text()) for path in archive.glob('*.receipt.json')]
        require(any(row.get('request_sha256') == previous_hash and row.get('status') in ('observed', 'written')
                    for row in completed), 'prior request lacks a successful terminal; do not resend or restore blindly')
    blob = (json.dumps(request, indent=2) + '\n').encode()
    digest = hashlib.sha256(blob).hexdigest()
    with (archive / (label + '.json')).open('xb') as output:
        output.write(blob)
        output.flush()
        os.fsync(output.fileno())
    pending = probe / (label + '.pending')
    with pending.open('xb') as output:
        output.write(blob)
        output.flush()
        os.fsync(output.fileno())
    os.replace(pending, active)
    journal = probe / 'receipt.jsonl'
    while time.time() <= request['deadline_unix_milli'] / 1000 + 2:
        for line in journal.read_text().splitlines() if journal.exists() else []:
            try:
                row = json.loads(line)
            except json.JSONDecodeError:
                continue
            if row.get('request_sha256') != digest or row.get('status') == 'planned':
                continue
            with (archive / (label + '.receipt.json')).open('x') as output:
                output.write(json.dumps(row, indent=2) + '\n')
            return validate(row, request, digest, config, captured, before, after, owned)
        time.sleep(.05)
    raise RuntimeError('terminal absent; preserve active request/native/clip and never resend')


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('label', choices=LABELS)
    parser.add_argument('--config', type=Path, required=True)
    args = parser.parse_args()
    result = send(args.label, json.loads(args.config.read_text()))
    print(json.dumps(dict(label=args.label, session_id=result['session_id'], completed=True)))
