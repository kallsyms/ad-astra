"""Run the complete Position batch and unchanged existing sender offline."""

import copy
import importlib.util
import json
from pathlib import Path
import tempfile
import threading
import time
from types import SimpleNamespace

HERE = Path(__file__).parent


def load(name, filename):
    spec = importlib.util.spec_from_file_location(name, HERE / filename)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


def scenario(mode):
    batch = load('position_batch', 'P01-position-batch008.py')
    byte_fixture = load('position_bytes', 'P01-position-reader-offline008.py')
    alias_fixture = load('alias_bytes', 'P01-empty-alias-offline008.py')
    batch.HELPER = HERE / 'P04-rewards-batch003.py'
    batch.time = SimpleNamespace(sleep=lambda seconds: None)
    # Go's float32 JSON uses shortest round-trip spelling; compare native bits,
    # not Python decimal equality with the expanded read32 representation.
    original = dict(Phase=3, Waypoints=[dict(Kind=9, MapBubble=7, Position=[-83.91325, -651.8061, 8.775662],
                                            Target=dict(Registry=0x1200A031, Family=44, Index=42))])
    context = dict(session_id='activity-offline-position', character_key='2000000011f35ec8',
                   current=dict(Index=56), epoch=0)
    state = dict(current=copy.deepcopy(original), baselines={}, actions=[], screenshots=[])
    stop = threading.Event()
    errors = []
    with tempfile.TemporaryDirectory(prefix='position-offline-') as temporary:
        batch.BASE = Path(temporary)
        (batch.BASE / 'requests').mkdir()
        helper = batch.load_helper(context['session_id'])
        batch.admission = lambda helper, context: None
        helper.movement_checkpoint = lambda: None
        helper.pad = lambda *args: None

        def native(helper, label, target, position='A'):
            if mode == 'missing-alias' and target == 'original':
                raise ValueError('OFFLINE initialized alias absent; no preparation')
            if mode == 'nonempty-list' and target == 'original':
                raise ValueError('OFFLINE entity list nonempty; no preparation')
            if mode == 'B-reader-refusal' and position == 'B':
                raise ValueError('OFFLINE injected read refusal after written B')
            memory, catalog, resolve, desired = byte_fixture.fixture(target, position == 'B')
            actual = byte_fixture.reader.snapshot(memory, catalog, resolve, target, desired)
            alias = alias_fixture.reader.empty_alias(alias_fixture.fixture())
            actor = dict(position=[47.22, -738.73, 10.27], angles=[2.279, 0], camera=dict(camera_mode=4))
            return dict(after=actual, alias_before=alias, alias_after=copy.deepcopy(alias),
                        lifetime=dict(process=[1, 2], owner=123), player_binding=dict(character='owned'),
                        actor_before=actor, actor_after=copy.deepcopy(actor))

        def screenshot(label):
            state['screenshots'].append(label)
            if mode == 'A2-frame-fails' and label == 'A2-positive-restore':
                raise RuntimeError('OFFLINE frame failure after written A2')

        batch.native = native
        helper.screenshot = screenshot

        def receive():
            seen = set()
            try:
                while not stop.is_set():
                    path = batch.BASE / 'request.json'
                    if not path.exists():
                        time.sleep(.002)
                        continue
                    request = json.loads(path.read_text())
                    if request['case_id'] in seen:
                        time.sleep(.002)
                        continue
                    seen.add(request['case_id'])
                    assert request['domain'] == 'objective' and request['catalog'] == 'restoration'
                    assert request['registry'] == 0x1200A031 and request['family'] == 32
                    assert request['expected_session_id'] == context['session_id']
                    assert request['sensor_name'] == 'cosmo_m0_5_phase00_delta_s.obj_m0_5_o1._player_objective'
                    action = request['action']
                    state['actions'].append(request['case_id'].removeprefix(batch.PREFIX + '-'))
                    result, status = copy.deepcopy(context), 'observed'
                    if action == 'capture':
                        assert request['field'] == '' and 'value' not in request
                        state['baselines'][request['baseline_id']] = copy.deepcopy(state['current'])
                        result['baseline'] = copy.deepcopy(state['current'])
                    elif action == 'publish':
                        status = 'written'
                        desired = copy.deepcopy(state['baselines'][request['baseline_id']])
                        if request['field'] == '/Waypoints/0/Target':
                            assert request['value'] == batch.ALIAS and request['baseline_id'] == batch.ORIGINAL
                            desired['Waypoints'][0]['Target'] = request['value']
                        else:
                            assert request['field'] == batch.FIELD and request['baseline_id'] == batch.POSITIVE
                            assert request['value'] == batch.POSITION_B
                            desired['Waypoints'][0]['Position'] = request['value']
                        state['current'] = desired
                        result['committed'] = copy.deepcopy(desired)
                    elif action == 'restore':
                        assert request['field'] == '' and 'value' not in request
                        status = 'written'
                        state['current'] = copy.deepcopy(state['baselines'][request['baseline_id']])
                        result['committed'] = copy.deepcopy(state['current'])
                    else:
                        assert action == 'inspect'
                    if ((mode == 'B-uncertain' and request['case_id'].endswith('B-position-x-plus8')) or
                        (mode == 'A2-uncertain' and request['case_id'].endswith('A2-positive-restore'))):
                        status = 'publication_error_state_may_be_uncertain'
                    receipt = dict(case_id=request['case_id'], status=status, binary_sha256=helper.SERVER_SHA,
                                   started_unix_milli=1, finished_unix_milli=2, result=result)
                    with (batch.BASE / 'receipts.jsonl').open('a') as stream:
                        stream.write(json.dumps(receipt) + '\n')
            except Exception as error:
                errors.append(repr(error))

        thread = threading.Thread(target=receive)
        thread.start()
        try:
            batch.run(helper)
        finally:
            stop.set()
            thread.join(1)
        assert not errors and not thread.is_alive(), errors
        closed = [json.loads(line) for line in helper.JOURNAL.read_text().splitlines() if 'batch_closed' in line][-1]
        common = ['inspect', 'capture-original', 'disclosed-target61-setup']
        expected = {
            'normal': common + ['capture-positive', 'B-position-x-plus8', 'A2-positive-restore', 'full-original-cleanup'],
            'missing-alias': ['inspect'],
            'nonempty-list': ['inspect'],
            'B-reader-refusal': common + ['capture-positive', 'B-position-x-plus8', 'full-original-cleanup'],
            'A2-frame-fails': common + ['capture-positive', 'B-position-x-plus8', 'A2-positive-restore', 'full-original-cleanup'],
            'B-uncertain': common + ['capture-positive', 'B-position-x-plus8'],
            'A2-uncertain': common + ['capture-positive', 'B-position-x-plus8', 'A2-positive-restore'],
        }
        assert state['actions'] == expected[mode], state
        if mode == 'normal':
            assert not closed['failure'] and closed['full_original_restored']
            assert state['current'] == original and closed['positive_restored']
            assert state['screenshots'] == ['A-position', 'B-position-x-plus8', 'A2-positive-restore']
        if mode in {'missing-alias', 'nonempty-list'}:
            assert not closed['target_prepared'] and not state['screenshots']
        if mode.endswith('uncertain'):
            assert closed['uncertain_send'] and not closed['full_original_restored']
        return dict(scenario=mode, actions=state['actions'], screenshots=state['screenshots'], passed=True)


def main():
    cases = [scenario(name) for name in ['normal', 'missing-alias', 'nonempty-list',
             'B-reader-refusal', 'A2-frame-fails', 'B-uncertain', 'A2-uncertain']]
    print(json.dumps(dict(status='passed', cases=cases, actual_existing_sender_file_transport=True,
                         no_game_process_or_native_writes=True,
                         limit='Synthetic I/O and bytes only; actual source validity, original native records and marker frames remain required.')))


if __name__ == '__main__':
    main()
