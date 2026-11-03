#!/usr/bin/env python3
"""Replay discarded008 words, fresh rooted reads, and the actual bounded wrapper."""
import copy
import contextlib
import importlib
import io
import json
from pathlib import Path
import sys
import types

import preflight_moon_capture_reader as fixtures


HERE = Path(__file__).resolve().parent


def main():
    fixtures.install_stubs()
    reader = importlib.import_module('read_moon_capture_filter')
    actual = json.loads((HERE / 'ownerteam008-reader-chronology.json').read_text())['failure']['native']
    results = []

    def storage_case(name, change=None, expected='race'):
        memory, entry, handle, owner, component, asset, clock, target = fixtures.fixture(reader)
        relocated = component + 0x1000
        current = [component]
        first = [True]
        original = memory.read_many

        def read_many(requests):
            result = original(requests)
            offsets = (0, 4, 8, 0x14, 0x1C)
            if first[0] and requests == [('read32', component + value) for value in offsets]:
                first[0] = False
                # Addresses and fresh destination bytes are an offline model,
                # not missing facts retroactively supplied to actual008.
                for offset in range(0x80):
                    memory.data[relocated + offset] = memory.data.get(component + offset, 0)
                for offset, value in zip(offsets, actual['identity_after']['component_header']):
                    memory.put(component + offset, value)
                for offset, value in enumerate(actual['compact_words']):
                    memory.put(component + 0x20 + offset * 4, value)
                current[0] = relocated
                if change:
                    change(memory, relocated, asset, entry, target)
            return result

        memory.read_many = read_many
        reader.resolve_component = lambda client, key: current[0]
        try:
            reader.read_capture(memory, entry, handle, owner, 1, 108000, 3, False,
                                expected_filter=222, expected_revision=1)
        except reader.CaptureReadRace as error:
            outcome, sample = 'race', error.sample
        except reader.CaptureObservationRejected as error:
            outcome, sample = 'rejected', error.sample
        except RuntimeError as error:
            outcome, sample = 'rejected', {'reason': str(error)}
        else:
            raise AssertionError('accepted a discarded component sample: ' + name)
        assert outcome == expected, (name, outcome)
        if expected == 'race':
            assert sample['ready'] is False
            assert sample['compact_words'] == actual['compact_words']
            assert sample['component'] == component
            assert sample['identity_after']['component'] == relocated
            assert sample['identity_after']['original_component_header_after'] == actual['identity_after']['component_header']
            fresh = reader.read_capture(memory, entry, handle, owner, 1, 108000, 3, False,
                                        expected_filter=222, expected_revision=1)
            assert fresh['ready'] and fresh['component'] == relocated
            assert fresh['native']['remaining_fixed'] == 106800
        results.append({'case': name, 'outcome': outcome})

    storage_case('actual008-old-header-and-garbage-discarded-then-fresh-root')
    storage_case('new-owner-still-hard', lambda m, c, a, e, t: m.put(c + 0x1C, 0x6AFB8003), 'rejected')
    storage_case('new-type-still-hard', lambda m, c, a, e, t: m.put(c, 0x80AA856B), 'rejected')
    storage_case('new-full-handle-still-hard', lambda m, c, a, e, t: m.put(c + 0x14, 0x19FACB83), 'rejected')
    storage_case('target-generation-still-hard', lambda m, c, a, e, t: t.update(sensed_generation=2), 'rejected')
    storage_case('source-duration-still-hard', lambda m, c, a, e, t: m.put(a + 0x240, 0x43350000), 'rejected')
    storage_case('controller-generation-still-hard', lambda m, c, a, e, t: m.put(e['resource_address'] + 0x110, 2), 'rejected')

    sys.modules['player_filter_source_reader'] = types.ModuleType('player_filter_source_reader')
    wrapper = importlib.import_module('run_moon_capture_filter_batch005')
    original_read = reader.read_capture
    player = dict(position=[1, 2, 3], angles=[0, 0], quaternion=[0, 0, 0, 1])
    context = {'source': 1}
    candidate = dict(guardian=7, candidates=[7], player_index=0)
    wrapper.references.observe = lambda *args: copy.deepcopy(context)
    wrapper.references.held_identity = lambda value: value['source']
    wrapper.players.read_player_candidates = lambda *args: copy.deepcopy(candidate)
    wrapper.players.read_selectors = lambda *args: [1]
    reader.player_snapshot = lambda *args: (copy.deepcopy(player), 7)
    reader.process_identity = lambda: (1, 2)

    def wrapper_case(name, failures, drift=False, hard=False, throws=None):
        batch = wrapper.FilterBatch.__new__(wrapper.FilterBatch)
        batch.client = types.SimpleNamespace(query_string=lambda key: reader.UUID,
            read=lambda operation, address: 0x1000 if address == 0x01ABC8AC else 8)
        batch.filter_context = {}
        batch.qualification = dict(guardian=7, process=[1, 2], player=copy.deepcopy(player),
                                   defense_reset_revision=3, occurrence=1)
        batch.held = dict(component_handle=4, target=dict(entity_handle='00000007', sensed_generation=1),
                          native=dict(configured_fixed=108000))
        batch.entry, batch.character = {}, 8
        batch.desired_filter, batch.allowed_filters = 222, {222}
        batch.setup_written = False
        batch.reference_held = batch.candidate_held = batch.filters_held = batch.measurement_started = None
        journal, calls = [], []
        batch.journal = lambda name, value: journal.append((name, copy.deepcopy(value)))
        saved_player = reader.player_snapshot
        saved_context = wrapper.references.observe
        context_calls = []
        def context_read(*args):
            context_calls.append(1)
            if throws == 'source' and len(context_calls) > 1:
                raise RuntimeError('hard source revalidator fixture')
            return saved_context(*args)
        wrapper.references.observe = context_read
        if throws == 'owner':
            def owner_read(*args):
                raise RuntimeError('hard owner revalidator fixture')
            reader.player_snapshot = owner_read

        def read(*args, **kwargs):
            calls.append(1)
            if len(calls) <= failures:
                if drift:
                    context['source'] = 2
                error = reader.CaptureObservationRejected if hard else reader.CaptureReadRace
                raise error('fixture discarded sample', {'ready': False, 'raw': copy.deepcopy(actual)})
            return {'native': {'filter': [0x25211ADD, 33, 222]}}

        reader.read_capture = read
        try:
            value = batch.read_native()
        except RuntimeError:
            outcome = 'rejected'
        else:
            outcome = 'ready'
            assert value['native']['filter'][2] == 222
        finally:
            context['source'] = 1
            reader.player_snapshot = saved_player
            wrapper.references.observe = saved_context
        expected_calls = 1 if drift or hard or throws else min(failures + 1, 3)
        assert len(calls) == expected_calls, (name, calls)
        assert outcome == ('rejected' if drift or hard or throws or failures >= 3 else 'ready'), (name, outcome)
        if throws:
            assert len([row for row in journal if row[0] == 'native-read-races.jsonl']) == 1
        results.append(dict(case=name, outcome=outcome, native_calls=len(calls),
                            discarded=len([row for row in journal if row[0] == 'native-read-races.jsonl'])))

    wrapper_case('one-race-then-only-fresh-result', 1)
    wrapper_case('two-races-then-only-fresh-result', 2)
    wrapper_case('permanent-race-bounded-three-no-result', 3)
    wrapper_case('source-drift-during-race-hard-no-resample', 1, drift=True)
    wrapper_case('hard-type-owner-refusal-never-retried', 1, hard=True)
    wrapper_case('owner-revalidator-throws-raw-discard-retained', 1, throws='owner')
    wrapper_case('source-revalidator-throws-raw-discard-retained', 1, throws='source')
    reader.read_capture = original_read

    for name in ('ownerteam_continuation', 'ownerteam_terminal_observer'):
        sys.modules[name] = types.ModuleType(name)
    terminal = importlib.import_module('run_moon_ownerteam_ordinary009')

    def terminal_case(name, races=0, drift=False, owner_team=254, capturing_team=0):
        expected = dict(process=[1, 2], uuid='fixture', character_key='0000000000000008',
            guardian=7, current=8, map=1, entity='00000007', generation=1,
            component_handle=4, component_header=[0x80AA856A, 0x200, 0x808028FB, 4, 7],
            revision=1, reset_revision=3, hold_reset=0, filter=[0x25211ADD, 33, 222])
        entry = {'sensor_address': 0x3000}
        calls = dict(clients=0, player=0, target=0, resolve=0)
        words = [(owner_team << 24) | (capturing_team << 16), 1, 600, 5 << 24,
                 0, 0, 3, 1, 0x25211ADD, (33 << 24) | 222, 0, 1]
        class Client:
            def query_string(self, key):return 'fixture'
            def read(self, operation, address):
                return {0x01ABC8AC: 0x1000, 0x1090: 8, 0x303C: 1, 0x2018: 8}[address]
            def read_many(self, requests):return list(expected['component_header'])
        def client_factory(*args):
            calls['clients'] += 1
            return Client()
        def player_read(*args):
            calls['player'] += 1
            return {'position': [1, 2, 3], 'camera': {'camera_mode': 4}}, 7
        def target_read(*args):
            calls['target'] += 1
            return dict(entity_handle='00000007', sensed_has_live_entity=True,
                        sensed_generation=2 if drift and calls['clients'] > 1 else 1)
        def resolve(*args):
            calls['resolve'] += 1
            return 0x61001000 if calls['clients'] <= races and calls['resolve'] % 2 == 0 else 0x61000000
        module = types.SimpleNamespace(PineClient=client_factory, process_identity=lambda: (1, 2),
            verify_peer=lambda *args: None, player_snapshot=player_read, read_target=target_read,
            resolve_component=resolve, words=lambda *args: list(words),
            capture_native_words=reader.capture_native_words,
            CaptureReadRace=reader.CaptureReadRace, CaptureObservationRejected=reader.CaptureObservationRejected)
        sources = types.SimpleNamespace(read_player_candidates=lambda *args: {'player_row': 0x2000})
        stderr = io.StringIO()
        try:
            with contextlib.redirect_stderr(stderr):
                value = terminal.terminal_observation(module, sources, expected, entry)
        except (RuntimeError, AssertionError):
            outcome = 'rejected'
        else:
            outcome = 'ready'
            assert value['raw']['native']['elapsed_seconds'] == 179
            assert value['raw']['native']['owner_team'] == owner_team
            assert value['raw']['native']['capturing_team'] == capturing_team
        expected_calls = 2 if drift else min(races + 1, 3)
        assert calls['clients'] == expected_calls
        assert calls['target'] == expected_calls
        assert calls['player'] == expected_calls + (1 if outcome == 'ready' else 0)
        assert outcome == ('rejected' if drift or races >= 3 else 'ready')
        messages = [json.loads(line) for line in stderr.getvalue().splitlines()]
        assert sum(row['kind'] == 'discarded-terminal-read-race' for row in messages) == min(races, 3)
        results.append(dict(case=name, outcome=outcome, fresh_guard_attempts=calls['clients']))

    terminal_case('terminal-coherent179s-no-early-time-gate')
    terminal_case('terminal-one-race-restarts-full-owner-and-target-guard', races=1)
    terminal_case('terminal-three-races-hard-stop', races=3)
    terminal_case('terminal-source-drift-after-race-hard-no-third-try', races=1, drift=True)
    terminal_case('terminal-owner-and-capturing-team-remain-dynamic', owner_team=0, capturing_team=255)
    print(json.dumps(dict(status='PASS', cases=results, actual008_limits=actual.get('limits'),
        limits='Actual008 old header/words are replayed; missing original address and fresh end header remain unknown. Synthetic fresh destination is only a focused reader fixture. No runtime, write retry or semantic claim.'), indent=2))


if __name__ == '__main__':
    main()
