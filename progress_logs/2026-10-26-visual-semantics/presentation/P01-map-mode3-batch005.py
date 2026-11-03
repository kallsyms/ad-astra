"""One prepared, automatic exact-site mode3 map contrast; no live OCR gate."""

import hashlib
import importlib.util
import json
import math
from pathlib import Path
import subprocess
import sys
import time


ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/presentation')
BASE = ROOT / 'server/visual-probe-map-mode3-005'
HELPER = ROOT / 'server/visual-probe-rewards-003/P04-rewards-batch003.py'
PREFIX = 'P01-MAP-MODE3-005'
BASELINE = PREFIX + '-original'
FIELD = '/Waypoints/0/MapBubble'
CHARACTER = '2000000021f35ec8'


def load_helper(context):
    assert hashlib.sha256(HELPER.read_bytes()).hexdigest() == '977dc5d1edce74d8115b68a9754ddd3583c72566880a0530075251caf7c17758'
    spec = importlib.util.spec_from_file_location('qualified_host', HELPER)
    helper = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(helper)
    helper.BASE, helper.PREFIX, helper.SESSION = BASE, PREFIX, context['expect']['session_id']
    helper.SERVER_SHA = context['binary_sha256']
    helper.JOURNAL = BASE / 'host-batch.jsonl'
    return helper


def request(helper, context, suffix, action, expected_map, value=None):
    expect = context['expect']
    deadline = min(expect['deadline'], int(time.time() * 1000) + 7500)
    assert deadline - time.time() * 1000 > 1000, 'insufficient original deadline; no send'
    parameters = dict(occurrence=expect['occurrence'], object_generation=expect['object_generation'],
                      character_key_hex=CHARACTER, expected_map=expected_map)
    extra = dict(domain='public_waypoint_map', catalog='moon_world', registry=0x25211ADD, family=32,
                 sensor_name='pf_event_countdown_dropship[0].pf_preset.po_event_countdown',
                 field=FIELD if action == 'publish' else '', parameters=parameters,
                 deadline_unix_milli=deadline)
    if action == 'publish':
        assert value in (1, 2)
        extra['value'] = value
    result = helper.request(suffix, action, BASELINE, **extra)
    if action != 'capture':
        desired = value if action == 'publish' else (2 if action == 'restore_positive' else 1)
        assert result['committed']['Waypoints'][0]['MapBubble'] == desired
    return result


def native_snapshot(helper, label, expected_map, cached=None):
    destination = '/run/evidence/client/' + PREFIX + '-' + label + '-native.json'
    command = ['python3', '/tmp/P01-mode3-005-reader.py',
               '--admission', '/tmp/P01-mode3-005-admission.json',
               '--definition-helper', '/tmp/P01-mode3-005-definition.py',
               '--expected-map', str(expected_map), '--output', destination]
    if cached:
        command += ['--cached', cached]
    try:
        result = json.loads(helper.docker(*command))
    except subprocess.CalledProcessError as error:
        helper.record('native_reader_command_failed', label=label, command=command,
                      exit=error.returncode, stdout=(error.stdout or '')[-6000:],
                      stderr=(error.stderr or '')[-6000:])
        raise RuntimeError('native reader refused: ' + (error.stderr or '')[-2000:]) from error
    helper.record('native_snapshot', label=label, path=destination, result=result)
    return destination, result


def same_view(original, current):
    assert original['lifetime'] == current['lifetime'], 'owned process/component lifetime changed'
    assert original['player_binding'] == current['player_binding'], 'native player/GROUP mapping changed'
    for actor in (current['actor_before'], current['actor_after']):
        assert actor['angles'] == original['actor_before']['angles']
        assert math.dist(actor['position'], original['actor_before']['position']) < .05
        assert actor['camera']['camera_mode'] == 4


def require_polarity(snapshot, present):
    state = snapshot['after']
    assert state['effective_mode_raw'] == 3
    match = state['waypoint_map'] == state['current_map_projection']
    assert state['map_or_source_match'] == int(match)
    if present:
        assert not match and len(state['candidates']) == 1
        assert state['this_registration_selected'] and state['ui_records'], 'owned positive marker output absent'
    else:
        assert match and not state['candidates'], 'same-map mode3 candidate has not retired'


def measure(helper, context):
    expect = context['expect']
    assert expect['character_key_hex'] == CHARACTER and expect['group'] == 0
    assert expect['current_hash_hex'] == '811c9dc5' and expect['epoch'] == 0
    assert expect['deadline'] - time.time() * 1000 >= 30000
    helper.JOURNAL.open('x').close()
    written_map = 1
    uncertain_send = False
    explicit_original_cleanup = False
    failure = None
    started = time.time()
    try:
        cached, original = native_snapshot(helper, 'original-map1', 1)
        require_polarity(original, False)
        captured = request(helper, context, 'capture', 'capture', 1)
        state = captured['original']
        assert state['Phase'] == 3 and state['Waypoints'][0]['Kind'] == 8
        assert state['Waypoints'][0]['MapBubble'] == 1
        assert state['Waypoints'][0]['Target'] == dict(Registry=0x25211ADD, Family=4, Index=41)
        uncertain_send = True
        request(helper, context, 'positive-prep-map2', 'publish', 1, 2)
        uncertain_send, written_map = False, 2
        time.sleep(.25)
        _, a = native_snapshot(helper, 'A-map2', 2, cached)
        same_view(original, a)
        require_polarity(a, True)
        helper.screenshot('A-map2')
        # There is deliberately no model/manual roundtrip after this A frame.
        uncertain_send = True
        request(helper, context, 'B-map1', 'publish', 2, 1)
        uncertain_send, written_map = False, 1
        time.sleep(.25)
        _, b = native_snapshot(helper, 'B-map1', 1, cached)
        same_view(original, b)
        require_polarity(b, False)
        helper.screenshot('B-map1')
        uncertain_send = True
        request(helper, context, 'A2-captured-map2', 'restore_positive', 1)
        uncertain_send, written_map = False, 2
        time.sleep(.25)
        _, a2 = native_snapshot(helper, 'A2-captured-map2', 2, cached)
        same_view(original, a2)
        require_polarity(a2, True)
        helper.screenshot('A2-captured-map2')
    except Exception as error:
        failure = repr(error)
        helper.record('failed_stop', error=failure, known_written_map=written_map, uncertain_send=uncertain_send)
    finally:
        if written_map == 2 and not uncertain_send:
            try:
                uncertain_send = True
                request(helper, context, 'cleanup-captured-original1', 'restore_original', 2)
                uncertain_send, written_map, explicit_original_cleanup = False, 1, True
            except Exception as error:
                helper.record('cleanup_refused_or_uncertain', error=repr(error))
                failure = failure or repr(error)
        helper.record('batch_closed', failure=failure, known_written_map=written_map,
                      explicit_original_cleanup=explicit_original_cleanup, uncertain_send=uncertain_send,
                      elapsed_seconds=time.time() - started,
                      semantic_status='Pending independent original packets/images; native candidate change alone is not a visual pass.')
    return dict(failure=failure, known_written_map=written_map, uncertain_send=uncertain_send,
                explicit_original_cleanup=explicit_original_cleanup)


def main():
    context = json.loads((BASE / 'context-active.json').read_text())
    helper = load_helper(context)
    try:
        measure(helper, context)
    finally:
        stopped = helper.docker('python3', '/run/tools/rpcs3ctl.py', 'stop')
        status = helper.docker('python3', '/run/tools/rpcs3ctl.py', 'status')
        helper.record('owned_native_stopped', stop=stopped, status=status)


if __name__ == '__main__':
    main()
