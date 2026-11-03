"""Exercise this exact batch and existing file transport with stubbed game I/O."""

import copy
import importlib.util
import json
from pathlib import Path
import tempfile
import threading
import time

HERE = Path(__file__).parent


def load(name, filename):
    spec = importlib.util.spec_from_file_location(name, HERE / filename)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


def scenario(mode):
    batch = load('mode3_batch', 'P01-map-mode3-batch006.py')
    fixture = load('mode3_bytes', 'P01-mode3-reader-offline006.py')
    batch.HELPER = HERE / 'P04-rewards-batch003.py'
    clock = dict(now=time.time())

    class Clock:
        @staticmethod
        def time():
            return clock['now']

        @staticmethod
        def sleep(seconds):
            clock['now'] += seconds

    batch.time = Clock
    context = dict(binary_sha256='OFFLINE', expect=dict(session_id='activity-offline-mode3', occurrence=1,
                   object_generation=9, character_key_hex=batch.CHARACTER, group=0,
                   current_hash_hex='811c9dc5', epoch=0, deadline=int((clock['now'] + 40) * 1000)))
    if mode == 'short-window':
        context['expect']['deadline'] = int((clock['now'] + 29) * 1000)
    state = dict(map=1, actions=[], screenshots=[], positive=None)
    original = dict(Phase=3, Waypoints=[dict(Kind=8, MapBubble=1,
                                          Target=dict(Registry=0x25211ADD, Family=4, Index=41))])
    stopped = threading.Event()
    receiver_errors = []
    with tempfile.TemporaryDirectory(prefix='mode3-offline-') as temporary:
        batch.BASE = Path(temporary)
        (batch.BASE / 'requests').mkdir()
        helper = batch.load_helper(context)

        def native(helper, label, expected_map, cached=None):
            assert state['map'] == expected_map
            clock['now'] += .75  # Retained Map004 max0.424s + transport margin.
            if mode == 'B-native-fails' and label == 'B-map1':
                raise ValueError('OFFLINE injected read failure after known written B')
            memory, catalog, resolver = fixture.fixture(expected_map)
            value = fixture.reader.snapshot(memory, catalog, resolver, expected_map)
            if mode == 'positive-oracle-fails' and label == 'A-map2':
                value['candidates'] = []
            actor = dict(angles=[4.63, 0], position=[-296.38, -348.95, -.81], camera=dict(camera_mode=4))
            result = dict(after=value, lifetime=dict(owner=123, process=[1, 'OFFLINE'], uuid='OFFLINE'),
                          player_binding=dict(character=batch.CHARACTER, group=0),
                          actor_before=actor, actor_after=copy.deepcopy(actor))
            return 'OFFLINE-cached-native.json', result

        def screenshot(label):
            state['screenshots'].append(label)
            clock['now'] += 1.3  # Retained original1.14–1.23s + transport margin.
            if mode == 'A2-screenshot-fails' and label == 'A2-captured-map2':
                raise RuntimeError('OFFLINE injected capture failure after written A2')

        batch.native_snapshot = native
        helper.screenshot = screenshot

        def receive():
            seen = set()
            try:
                while not stopped.is_set():
                    request_path = batch.BASE / 'request.json'
                    if not request_path.exists():
                        time.sleep(.002)
                        continue
                    request = json.loads(request_path.read_text())
                    if request['case_id'] in seen:
                        time.sleep(.002)
                        continue
                    seen.add(request['case_id'])
                    assert request['domain'] == 'public_waypoint_map' and request['catalog'] == 'moon_world'
                    assert request['registry'] == 0x25211ADD and request['family'] == 32
                    assert request['sensor_name'] == 'pf_event_countdown_dropship[0].pf_preset.po_event_countdown'
                    assert request['expected_session_id'] == context['expect']['session_id']
                    assert request['baseline_id'] == batch.BASELINE
                    assert request['parameters'] == dict(occurrence=1, object_generation=9,
                                                        character_key_hex=batch.CHARACTER, expected_map=state['map'])
                    assert clock['now'] * 1000 < request['deadline_unix_milli'] <= context['expect']['deadline']
                    state['actions'].append(request['action'])
                    clock['now'] += .75  # Conservative existing common sender/write budget.
                    action = request['action']
                    result = dict(original=copy.deepcopy(original))
                    status = 'observed'
                    if action != 'capture':
                        status = 'written'
                        if action == 'publish':
                            assert request['field'] == batch.FIELD and request['value'] in (1, 2)
                            state['map'] = request['value']
                            if state['positive'] is None and state['map'] == 2:
                                state['positive'] = 2
                        else:
                            assert request['field'] == '' and 'value' not in request
                            state['map'] = state['positive'] if action == 'restore_positive' else 1
                        result['committed'] = copy.deepcopy(original)
                        result['committed']['Waypoints'][0]['MapBubble'] = state['map']
                    else:
                        assert request['field'] == '' and 'value' not in request
                    if ((mode == 'B-uncertain' and request['case_id'].endswith('B-map1')) or
                        (mode == 'A2-uncertain' and action == 'restore_positive') or
                        (mode == 'cleanup-uncertain' and action == 'restore_original')):
                        status = 'publication_error_state_may_be_uncertain'
                    receipt = dict(case_id=request['case_id'], status=status, binary_sha256='OFFLINE',
                                   started_unix_milli=int(clock['now'] * 1000),
                                   finished_unix_milli=int(clock['now'] * 1000), result=result)
                    with (batch.BASE / 'receipts.jsonl').open('a') as stream:
                        stream.write(json.dumps(receipt) + '\n')
            except Exception as error:
                receiver_errors.append(repr(error))

        thread = threading.Thread(target=receive)
        thread.start()
        outcome = None
        try:
            outcome = batch.measure(helper, context)
        except AssertionError:
            assert mode == 'short-window'
        finally:
            stopped.set()
            thread.join(1)
        assert not receiver_errors and not thread.is_alive(), receiver_errors
        expected = {
            'normal': ['capture', 'publish', 'publish', 'restore_positive', 'restore_original'],
            'positive-oracle-fails': ['capture', 'publish', 'restore_original'],
            'B-native-fails': ['capture', 'publish', 'publish'],
            'A2-screenshot-fails': ['capture', 'publish', 'publish', 'restore_positive', 'restore_original'],
            'B-uncertain': ['capture', 'publish', 'publish'],
            'A2-uncertain': ['capture', 'publish', 'publish', 'restore_positive'],
            'cleanup-uncertain': ['capture', 'publish', 'publish', 'restore_positive', 'restore_original'],
            'short-window': [],
        }
        assert state['actions'] == expected[mode], state
        if mode == 'normal':
            assert not outcome['failure'] and outcome['explicit_original_cleanup']
            assert state['screenshots'] == ['A-map2', 'B-map1', 'A2-captured-map2']
            assert clock['now'] - (context['expect']['deadline'] / 1000 - 40) < 18
        if mode.endswith('uncertain'):
            assert outcome['uncertain_send']
        if mode == 'B-native-fails':
            assert outcome['known_written_map'] == 1 and not outcome['explicit_original_cleanup']
        return dict(scenario=mode, actions=state['actions'], screenshots=state['screenshots'], passed=True,
                    projected_seconds=round(clock['now'] - (context['expect']['deadline'] / 1000 - (29 if mode == 'short-window' else 40)), 3))


def main():
    cases = [scenario(mode) for mode in ['normal', 'positive-oracle-fails', 'B-native-fails',
             'A2-screenshot-fails', 'B-uncertain', 'A2-uncertain', 'cleanup-uncertain', 'short-window']]
    print(json.dumps(dict(status='passed', cases=cases, actual_existing_sender_file_transport=True,
                         limits='Game I/O, clock, native bytes and pixels are explicit offline stubs; no native/UI evidence.')))


if __name__ == '__main__':
    main()
