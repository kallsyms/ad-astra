"""One fixed legal PhaseIndex publication through the existing file probe."""
import argparse
import copy
import hashlib
import json
import os
from pathlib import Path
import time

PREFIX = 'ENV-PHASEINDEX026'
BINARY = 'aeef9ea8c48413211eedf3ad7538b2dbdbae3d2d5cc5ab97a495acffbd815ca3'
SOURCE = 'a4dacb0f8328219b87cf0f5ea403164393c2b0a87bf3641f3d865c86cea926c3'
EVIDENCE = Path('/mnt/nas/srv/tmp/d1-visual-semantics-20261026/environment/phase-index021/runtime-B026/evidence')


def require(condition, message):
    if not condition:
        raise RuntimeError(message)


def context(result):
    require(result['catalog'] == 'crotas-end' and result['current']['Index'] == 16 and
            result['character_key'] == '2000000011f35ec8' and result['session_id'] and
            result['selection']['ActivityHash'] == 0x6D7CC3BC,
            'fresh exact normal Crota entrance context required')
    return result


def lifetime(value):
    expected = dict(Phase=3, PhaseIndex=0, PhaseHash=0x904F3E56, MapBubble=2,
                    SpawnOverrideSlice=-1, SpawnPointName=0x811C9DC5)
    require(all(value.get(k) == v for k, v in expected.items()),
            'captured authority is not the authored entrance tuple')
    return value


def build(label, inspection=None, capture=None, native=None, now=None):
    now = time.time() if now is None else now
    request = dict(case_id=PREFIX + '-' + label, action=label, scope='activity',
        domain='lifetime', catalog='crotas-end', registry=0x24C67333, family=16,
        sensor_name='lifetime', baseline_id=PREFIX, deadline_unix_milli=int((now + 3) * 1000))
    if label == 'inspect':
        return request
    require(label in ('capture', 'publish'), 'unapproved action')
    inspected = context(inspection['result'])
    require(inspection['status'] == 'observed', 'inspection was not observed')
    request['expected_session_id'] = inspected['session_id']
    if label == 'capture':
        lifetime(inspected['states']['24c67333:16:3'])
        return request
    captured = context(capture['result'])
    require(capture['status'] == 'observed' and all(captured[k] == inspected[k] for k in
        ('session_id', 'current', 'generation', 'occurrence', 'epoch', 'character_key')),
        'captured admission changed')
    lifetime(captured['baseline'])
    require(native['status'] == 'sampled' and native['lifetime']['PhaseIndex'] == 0 and
            native['lifetime']['Phase'] == 3 and native['lifetime']['PhaseHash'] == '904f3e56' and
            native['eligibility_before']['eligible'] and native['eligibility_after']['eligible'],
            'actual no-avatar source-qualified native prerequisite missing')
    require(native['eligibility_after']['completed_unix'] <= now <=
            native['eligibility_after']['completed_unix'] + 2,
            'native prerequisite is not immediate')
    request.update(field='/PhaseIndex', value=1)
    return request


def validate_terminal(row, request, digest, baseline=None):
    # The canonical Go request struct emits every field, including zero values.
    # Keep the published bytes sparse; qualify the receipt's decoded echo.
    echoed_request = dict(case_id='', action='', scope='', domain='', expected_session_id='',
                          catalog='', registry=0, family=0, sensor_name='', baseline_id='',
                          field='', value=None, setup_state=None, parameters=None,
                          deadline_unix_milli=0)
    echoed_request.update(request)
    require(row.get('request') == echoed_request and row.get('request_sha256') == digest and
            row.get('binary_sha256') == BINARY and row.get('source_digest') == SOURCE,
            'receipt request/source/binary differs; preserve and do not resend')
    expected = 'observed' if request['action'] in ('inspect', 'capture') else 'written'
    require(row.get('status') == expected, 'refused or uncertain publication; do not resend')
    result = context(row['result'])
    if request.get('expected_session_id'):
        require(result['session_id'] == request['expected_session_id'], 'receipt changed session')
    if request['action'] == 'publish':
        desired = copy.deepcopy(lifetime(baseline))
        desired['PhaseIndex'] = 1
        require(result.get('before') == baseline and result.get('captured_baseline') == baseline and
                result.get('requested') == desired and result.get('committed') == desired,
                'actual typed authority or an uncontrolled sibling differs; no resend')
    return row


def send(label):
    archive = EVIDENCE / 'probe/requests'
    archive.mkdir(exist_ok=True)
    def prior(name):
        row = json.loads((archive / (name + '.receipt.json')).read_text())
        require(row['binary_sha256'] == BINARY and row['source_digest'] == SOURCE,
                'prior receipt does not belong to this serving package')
        return row
    inspected = None if label == 'inspect' else prior('inspect')
    captured = prior('capture') if label == 'publish' else None
    native = json.loads((EVIDENCE / 'client/before-publish026.json').read_text()) if label == 'publish' else None
    request = build(label, inspected, captured, native)
    blob = (json.dumps(request, indent=2) + '\n').encode()
    digest = hashlib.sha256(blob).hexdigest()
    # Exclusive archive is the durable once boundary, including write uncertainty.
    with (archive / (label + '.json')).open('xb') as output:
        output.write(blob)
        output.flush()
        os.fsync(output.fileno())
    active = EVIDENCE / 'probe/request.json'
    if active.exists():
        require(any(active.read_bytes() == p.read_bytes() for p in archive.glob('*.json')
                    if not p.name.endswith('.receipt.json')), 'foreign active request')
    temporary = active.with_name(label + '.pending')
    with temporary.open('xb') as output:
        output.write(blob)
        output.flush()
        os.fsync(output.fileno())
    os.replace(temporary, active)
    journal = EVIDENCE / 'probe/receipt.jsonl'
    while time.time() < request['deadline_unix_milli'] / 1000 + 2:
        for line in journal.read_text().splitlines() if journal.exists() else []:
            try:
                row = json.loads(line)
            except json.JSONDecodeError:
                continue
            if row.get('request_sha256') != digest or row.get('status') == 'planned':
                continue
            with (archive / (label + '.receipt.json')).open('x') as output:
                output.write(json.dumps(row, indent=2) + '\n')
            validate_terminal(row, request, digest, captured['result']['baseline'] if captured else None)
            print(json.dumps(dict(status=row['status'], case_id=request['case_id'],
                                  request_sha256=digest)), flush=True)
            return
        time.sleep(.05)
    raise RuntimeError('terminal receipt absent; preserve native/recording and never resend')


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('label', choices=('inspect', 'capture', 'publish'))
    send(parser.parse_args().label)
