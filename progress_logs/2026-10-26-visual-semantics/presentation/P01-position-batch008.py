"""Disclosed exact family61 setup, sole Position contrast and two restores."""

import hashlib
import importlib.util
import json
import math
from pathlib import Path
import subprocess
import struct
import time

ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/presentation')
BASE = ROOT / 'server/visual-probe-position-008'
HELPER = ROOT / 'server/visual-probe-rewards-003/P04-rewards-batch003.py'
PREFIX = 'P01-POSITION-008'
CLIENT = 'd1-visual-semantics-presentation-20261026-client'
ORIGINAL = PREFIX + '-original'
POSITIVE = PREFIX + '-positive'
FIELD = '/Waypoints/0/Position'
POSITION_A = [-83.91325378417969, -651.8060913085938, 8.775662422180176]
POSITION_B = [POSITION_A[0] + 8, *POSITION_A[1:]]
ALIAS = dict(Registry=0x1200A031, Family=61, Index=46)


def load_helper(session):
    assert hashlib.sha256(HELPER.read_bytes()).hexdigest() == '977dc5d1edce74d8115b68a9754ddd3583c72566880a0530075251caf7c17758'
    spec = importlib.util.spec_from_file_location('qualified_host', HELPER)
    helper = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(helper)
    helper.BASE, helper.PREFIX, helper.SESSION = BASE, PREFIX, session
    helper.JOURNAL = BASE / 'host-batch.jsonl'
    return helper


def request(helper, suffix, action, baseline='', **extra):
    return helper.request(suffix, action, baseline, domain='objective', catalog='restoration',
                          registry=0x1200A031, family=32,
                          sensor_name='cosmo_m0_5_phase00_delta_s.obj_m0_5_o1._player_objective',
                          field=extra.pop('field', ''), **extra)


def admission(helper, context):
    with (BASE / 'initial-context.json').open('x') as stream:
        json.dump(context, stream, indent=2)
    subprocess.run(['python3', str(BASE / 'P01-position-admission008.py')], check=True,
                   stdout=(BASE / 'native-admission.stdout').open('x'),
                   stderr=(BASE / 'native-admission.stderr').open('x'))
    for old, new in [('P01-read-waypoint-position008.py', 'P01-position008-reader.py'),
                     ('P01-read-empty-alias008.py', 'P01-position008-alias.py'),
                     ('P05-read-summary-definition002.py', 'P01-position008-definition.py'),
                     ('native-admission.json', 'P01-position008-admission.json')]:
        subprocess.run(['docker', 'cp', str(BASE / old), CLIENT + ':/tmp/' + new], check=True)


def native(helper, label, target, position='A'):
    output = '/run/evidence/client/' + PREFIX + '-' + label + '-native.json'
    command = ['python3', '/tmp/P01-position008-reader.py',
               '--admission', '/tmp/P01-position008-admission.json',
               '--definition-helper', '/tmp/P01-position008-definition.py',
               '--alias-helper', '/tmp/P01-position008-alias.py', '--expected-target', target,
               '--position', position, '--output', output]
    try:
        result = json.loads(helper.docker(*command))
    except subprocess.CalledProcessError as error:
        helper.record('native_reader_refused', label=label, command=command, exit=error.returncode,
                      stdout=(error.stdout or '')[-6000:], stderr=(error.stderr or '')[-6000:])
        raise RuntimeError('exact alias/marker prerequisite refused: ' + (error.stderr or '')[-2000:]) from error
    helper.record('native_snapshot', label=label, path=output, result=result)
    return result


def same_view(original, current):
    assert original['lifetime'] == current['lifetime'] and original['player_binding'] == current['player_binding']
    assert original['alias_before'] == current['alias_before'] == current['alias_after']
    for actor in (current['actor_before'], current['actor_after']):
        assert actor['angles'] == original['actor_before']['angles']
        assert math.dist(actor['position'], original['actor_before']['position']) < .05
        assert actor['camera']['camera_mode'] == 4


def run(helper):
    helper.JOURNAL.open('x').close()
    original_captured = False
    target_prepared = False
    uncertain_send = False
    positive_restored = False
    original_restored = False
    failure = None
    try:
        context = request(helper, 'inspect', 'inspect')
        assert context['session_id'] == helper.SESSION and context['character_key'] == '2000000011f35ec8'
        assert context['current']['Index'] == 56 and context['epoch'] == 0
        admission(helper, context)
        helper.movement_checkpoint()
        helper.pad('press', 'select', '--duration', '0.12')
        time.sleep(1)
        # The initialized empty-list prerequisite is checked BEFORE any Target
        # preparation. A missing/nonempty alias stops without a field send.
        before = native(helper, 'original-qualified', 'original')
        captured = request(helper, 'capture-original', 'capture', ORIGINAL)
        original_captured = True
        first = captured['baseline']['Waypoints'][0]
        assert first['Kind'] == 9 and first['MapBubble'] == 7
        assert struct.pack('>3f', *first['Position']) == struct.pack('>3f', *POSITION_A)
        assert first['Target'] == dict(Registry=0x1200A031, Family=44, Index=42)
        uncertain_send = True
        request(helper, 'disclosed-target61-setup', 'publish', ORIGINAL, field='/Waypoints/0/Target', value=ALIAS)
        uncertain_send, target_prepared = False, True
        time.sleep(.3)
        a = native(helper, 'A-position', 'alias')
        same_view(before, a)
        helper.screenshot('A-position')
        positive = request(helper, 'capture-positive', 'capture', POSITIVE)
        assert positive['baseline']['Waypoints'][0]['Target'] == ALIAS
        uncertain_send = True
        request(helper, 'B-position-x-plus8', 'publish', POSITIVE, field=FIELD, value=POSITION_B)
        uncertain_send = False
        time.sleep(.3)
        b = native(helper, 'B-position-x-plus8', 'alias', 'B')
        same_view(before, b)
        helper.screenshot('B-position-x-plus8')
        uncertain_send = True
        request(helper, 'A2-positive-restore', 'restore', POSITIVE)
        uncertain_send, positive_restored = False, True
        time.sleep(.3)
        a2 = native(helper, 'A2-positive-restore', 'alias')
        same_view(before, a2)
        helper.screenshot('A2-positive-restore')
    except Exception as error:
        failure = repr(error)
        helper.record('failed_stop', error=failure, original_captured=original_captured,
                      target_prepared=target_prepared, uncertain_send=uncertain_send)
    finally:
        if target_prepared and not uncertain_send:
            try:
                uncertain_send = True
                request(helper, 'full-original-cleanup', 'restore', ORIGINAL)
                uncertain_send, original_restored = False, True
            except Exception as error:
                failure = failure or repr(error)
                helper.record('cleanup_refused_or_uncertain', error=repr(error))
        helper.record('batch_closed', failure=failure, target_prepared=target_prepared,
                      positive_restored=positive_restored, full_original_restored=original_restored,
                      uncertain_send=uncertain_send,
                      semantic_status='Original packets/images decide Position only; disclosed Target preparation is separate.')


def main():
    binding = json.loads((BASE / 'fresh-stream-binding.json').read_text())
    session, = [row['session'] for row in binding['eligible']]
    helper = load_helper(session)
    try:
        run(helper)
    finally:
        stop = helper.docker('python3', '/run/tools/rpcs3ctl.py', 'stop')
        status = helper.docker('python3', '/run/tools/rpcs3ctl.py', 'status')
        helper.record('owned_native_stopped', stop=stop, status=status)


if __name__ == '__main__':
    main()
