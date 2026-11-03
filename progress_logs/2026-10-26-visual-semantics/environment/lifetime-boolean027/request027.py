"""Finite Boolean stage, then independent PhaseIndex notification; no resends."""
import argparse
import copy
import hashlib
import json
import os
from pathlib import Path
import time

import request026 as prior

LABELS = ('inspect', 'capture', 'parameters', 'inspect-index', 'capture-index', 'publish')
KEY = 0x6FE14F01


def expected_parameters(leg):
    prior.require(leg in ('A', 'B'), 'unknown Boolean leg')
    return [dict(Key=KEY, Value=dict(Boolean=leg == 'B'))]


def native_matches(native, leg, alive, now):
    prior.require(native['status'] == 'sampled', 'native reader refused')
    prior.require(native['lifetime']['Phase'] == 3 and native['lifetime']['PhaseIndex'] == 0 and
                  native['lifetime']['PhaseHash'] == '904f3e56', 'native entrance tuple changed')
    for name in ('eligibility_before', 'eligibility_after'):
        sample = native[name]
        prior.require(sample['block_predicate']['value'] is False,
                      'native independent connection predicate blocks')
        prior.require((sample['avatar_word'] != 'ffffffff') is alive,
                      'actual avatar eligibility differs')
        key = sample['effective_key']
        prior.require(key['typed_boolean'] is True and key['true'] is (True if alive else leg == 'B'),
                      'actual effective Boolean differs')
    prior.require(native['eligibility_after']['completed_unix'] <= now <=
                  native['eligibility_after']['completed_unix'] + 2, 'native sample is not immediate')
    params = native['lifetime']['parameters']
    if alive:
        prior.require(params['count'] == 0, 'initial parameter collection was not empty')
    else:
        parameter_matches(native, leg)


def parameter_matches(native, leg):
    params = native['lifetime']['parameters']
    prior.require(params['count'] == 1 and len(params['entries']) == 1,
                  'one explicit F16 parameter required')
    row = params['entries'][0]
    prior.require(row['key'] == '6fe14f01' and row['type'] == '80800004' and
                  row['boolean'] is (leg == 'B'), 'actual F16 Boolean entry differs')
    for name in ('eligibility_before', 'eligibility_after'):
        key = native[name]['effective_key']
        prior.require(key['typed_boolean'] is True and key['true'] is (leg == 'B'),
                      'later sources did not retain the intended Boolean')


def build(label, leg, inspection=None, capture=None, native=None, now=None):
    prior.require(label in LABELS, 'unapproved action')
    prior.require(leg in ('A', 'B'), 'unapproved leg')
    now = time.time() if now is None else now
    prefix = 'ENV-BOOLEAN027-' + leg
    action = 'inspect' if label.startswith('inspect') else 'capture' if label.startswith('capture') else 'publish'
    request = prior.build('inspect', now=now)
    request.update(case_id=prefix + '-' + label, action=action,
                   baseline_id=prefix + ('-index' if label in ('inspect-index', 'capture-index', 'publish') else '-parameter'))
    if inspection is not None:
        prior.require(inspection['status'] == 'observed', 'inspection not observed')
        current = prior.context(inspection['result'])
        request['expected_session_id'] = current['session_id']
        if action != 'inspect':
            value = prior.lifetime(current['states']['24c67333:16:3'])
            expected = expected_parameters(leg) if label in ('capture-index', 'publish') else None
            prior.require(value['Parameters'] == expected, 'inspected parameter baseline differs')
    else:
        prior.require(label == 'inspect', 'owned initial inspection required')
    if action != 'publish':
        return request
    captured = prior.context(capture['result'])
    prior.require(capture['status'] == 'observed' and all(captured[k] == current[k] for k in
                  ('session_id', 'current', 'generation', 'occurrence', 'epoch', 'character_key')),
                  'captured source/admission changed')
    baseline = prior.lifetime(captured['baseline'])
    prior.require(baseline['Parameters'] == (None if label == 'parameters' else expected_parameters(leg)),
                  'captured full parameter baseline differs')
    native_matches(native, leg, label == 'parameters', now)
    request.update(field='/Parameters' if label == 'parameters' else '/PhaseIndex',
                   value=expected_parameters(leg) if label == 'parameters' else 1)
    return request


def validate(row, request, digest, baseline=None):
    echo = dict(case_id='', action='', scope='', domain='', expected_session_id='', catalog='',
                registry=0, family=0, sensor_name='', baseline_id='', field='', value=None,
                setup_state=None, parameters=None, deadline_unix_milli=0)
    echo.update(request)
    prior.require(row.get('request') == echo and row.get('request_sha256') == digest and
                  row.get('binary_sha256') == prior.BINARY and row.get('source_digest') == prior.SOURCE,
                  'actual request/source/binary echo differs; no resend')
    prior.require(row['status'] == ('written' if request['action'] == 'publish' else 'observed'),
                  'terminal refused or uncertain; no resend')
    result = prior.context(row['result'])
    if request.get('expected_session_id'):
        prior.require(result['session_id'] == request['expected_session_id'], 'session changed')
    if request['action'] == 'publish':
        desired = copy.deepcopy(baseline)
        desired[request['field'][1:]] = request['value']
        prior.require(all(result.get(k) == baseline for k in ('before', 'captured_baseline')) and
                      all(result.get(k) == desired for k in ('requested', 'committed')),
                      'actual full typed authority/sibling differs; no resend')


def send(label, leg):
    evidence = Path('/mnt/nas/srv/tmp/d1-visual-semantics-20261026/environment/phase-index021') / ('runtime-Boolean' + leg + '027/evidence')
    archive = evidence / 'probe/requests'
    archive.mkdir(exist_ok=True)

    def retained(name):
        row = json.loads((archive / (name + '.receipt.json')).read_text())
        prior.require(row['binary_sha256'] == prior.BINARY and row['source_digest'] == prior.SOURCE,
                      'prior receipt package differs')
        return row

    inspection = None if label == 'inspect' else retained('inspect-index' if label in ('capture-index', 'publish') else 'inspect')
    capture = retained('capture-index' if label == 'publish' else 'capture') if label in ('parameters', 'publish') else None
    name = 'alive-before-parameter027.json' if label == 'parameters' else 'before-publish027.json'
    native = json.loads((evidence / 'client' / name).read_text()) if capture else None
    request = build(label, leg, inspection, capture, native)
    blob = (json.dumps(request, indent=2) + '\n').encode()
    digest = hashlib.sha256(blob).hexdigest()
    with (archive / (label + '.json')).open('xb') as stream:
        stream.write(blob)
        stream.flush()
        os.fsync(stream.fileno())
    active = evidence / 'probe/request.json'
    if active.exists():
        prior.require(any(active.read_bytes() == p.read_bytes() for p in archive.glob('*.json')
                          if not p.name.endswith('.receipt.json')), 'foreign active request')
    pending = active.with_name(label + '.pending')
    with pending.open('xb') as stream:
        stream.write(blob)
        stream.flush()
        os.fsync(stream.fileno())
    os.replace(pending, active)
    journal = evidence / 'probe/receipt.jsonl'
    while time.time() < request['deadline_unix_milli'] / 1000 + 2:
        for line in journal.read_text().splitlines() if journal.exists() else []:
            try:
                row = json.loads(line)
            except json.JSONDecodeError:
                continue
            if row.get('request_sha256') != digest or row.get('status') == 'planned':
                continue
            (archive / (label + '.receipt.json')).open('x').write(json.dumps(row, indent=2) + '\n')
            validate(row, request, digest, capture['result']['baseline'] if capture else None)
            print(json.dumps(dict(status=row['status'], case_id=request['case_id'], request_sha256=digest)), flush=True)
            return
        time.sleep(.05)
    raise RuntimeError('terminal receipt absent; preserve native/clip, never resend')


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('label', choices=LABELS)
    parser.add_argument('leg', choices=('A', 'B'))
    args = parser.parse_args()
    send(args.label, args.leg)
