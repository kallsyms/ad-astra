#!/usr/bin/env python3
"""Exact read-interleaving fixtures; no emulator or native writes."""
import importlib.util
import json
from pathlib import Path
import sys

import preflight_moon_capture_reader as fixture


def trial():
    fixture.install_stubs()
    path = Path(__file__).with_name('read_moon_capture.py')
    spec = importlib.util.spec_from_file_location('coherent_capture_reader', path)
    reader = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(reader)
    values = fixture.fixture(reader, False, 4, 5)
    return reader, values


def main():
    outcomes = []
    for name in ['C_mid_body', 'E_mid_body', 'compact_tick', 'pending_settles',
                 'pending_owner_change', 'transition_owner_change', 'transition_contact_loss']:
        reader, values = trial()
        memory, entry, handle, owner, component, asset, clock, target = values
        original_read = memory.read
        triggered = [False]
        dispatch_reads = [0]
        if name == 'E_mid_body':
            memory.put(component + 0x38, 5)
            memory.put(component + 0x31, 1, 1)
            memory.put(component + 0x2C, 0, 1)
            memory.put(component + 0x21, 255, 1)
            memory.put(component + 0x28, 108000)
        if name in ('pending_settles', 'pending_owner_change'):
            memory.put(entry['sensor_address'] + 0x42, 1, 1)

        def read(operation, address):
            if address == entry['sensor_address'] + 0x42:
                dispatch_reads[0] += 1
                if name == 'pending_settles' and dispatch_reads[0] == 2:
                    memory.put(address, 0, 1)
            if address == component + 0x2C and not triggered[0]:
                triggered[0] = True
                if name in ('C_mid_body', 'transition_owner_change', 'transition_contact_loss'):
                    memory.put(component + 0x38, 5)
                    memory.put(component + 0x31, 1, 1)
                    memory.put(component + 0x2C, 0, 1)
                    memory.put(component + 0x21, 255, 1)
                    memory.put(component + 0x28, 108000)
                elif name == 'E_mid_body':
                    memory.put(component + 0x38, 6)
                    memory.put(component + 0x31, 0, 1)
                    memory.put(component + 0x2C, 5, 1)
                    memory.put(component + 0x21, 0, 1)
                elif name == 'compact_tick':
                    memory.put(component + 0x28, 104980)
                if name in ('pending_owner_change', 'transition_owner_change'):
                    memory.put(component + 0x1C, owner + 1)
                if name == 'transition_contact_loss':
                    memory.put(component + 0x24, 0)
            return original_read(operation, address)

        memory.read = read
        try:
            reader.read_capture(memory, entry, handle, owner, 1, 108000)
        except reader.CaptureObservationUnready as error:
            assert name in ('C_mid_body', 'E_mid_body', 'compact_tick', 'pending_settles'), name
            assert error.sample['ready'] is False
            after = reader.read_capture(memory, entry, handle, owner, 1, 108000)
            assert after['ready'] is True
            outcomes.append(dict(case=name, result='unready then coherent',
                                 raw=error.sample['coherence'], final=after['native']))
        except RuntimeError as error:
            assert name in ('pending_owner_change', 'transition_owner_change', 'transition_contact_loss'), name
            outcomes.append(dict(case=name, result='hard refusal; never retryable', error=str(error)))
        else:
            raise AssertionError('interleaving was not detected: ' + name)

    for name, revision, held in [('C_latch_before_recalculation', 5, True), ('E_latch_before_recalculation', 6, False)]:
        reader, values = trial()
        memory, entry, handle, owner, component, *_ = values
        memory.put(component + 0x38, revision)
        memory.put(component + 0x31, int(held), 1)
        if not held:
            memory.put(component + 0x28, 108000)
            memory.put(component + 0x2C, 0, 1)
            memory.put(component + 0x21, 255, 1)
        try:
            reader.read_capture(memory, entry, handle, owner, 1, 108000)
        except reader.CaptureObservationUnready as error:
            assert 'recalculated' in str(error)
            before = error.sample['native']
        else:
            raise AssertionError('new latch with stale recalculation was accepted')
        memory.put(component + 0x28, 108000 if held else 107980)
        memory.put(component + 0x2C, 0 if held else 5, 1)
        memory.put(component + 0x21, 255 if held else 0, 1)
        observed = reader.read_capture(memory, entry, handle, owner, 1, 108000)
        assert observed['ready']
        outcomes.append(dict(case=name, result='unready until recalculation', before=before, after=observed['native']))

    reader, values = trial()
    memory, entry, handle, owner, component, *_ = values
    original_target = reader.read_target
    calls = [0]

    def read_target(*args):
        calls[0] += 1
        if calls[0] == 2:
            memory.put(component + 0x28, 104980)
        return original_target(*args)

    reader.read_target = read_target
    observed = reader.read_capture(memory, entry, handle, owner, 1, 108000)
    assert observed['ready'] is True
    assert observed['native']['remaining_fixed'] == 105000
    assert observed['native']['remaining_fixed_end'] == 104980
    outcomes.append(dict(case='ordinary_tick_during_long_identity_check', result='coherent; monotonic movement retained'))
    print(json.dumps(dict(cases=outcomes, limit='Synthetic instruction/read interleavings only; no native or visual claim.'), indent=2))


if __name__ == '__main__':
    main()
