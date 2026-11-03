#!/usr/bin/env python3
"""Three read-only clock samples, using existing RPCS3 identity/owner guards."""
import json
import math
from pathlib import Path
import struct
import sys
import time

sys.path.insert(0, '/run/tools')
from rpcs3ctl import PineClient
import rpcs3_memory as memory

OUTPUT = Path('/run/evidence/worldtime-tower-readonly-001/client/clock-samples-001.jsonl')
CLOCK = 0x01C5A070
CLOCK_VTABLE = 0x013EE5E0
CONTEXT = 0x01C5E940
CONTEXT_VTABLE = 0x013EE598
UUID = 'PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a'


def f32(word):
    return struct.unpack('>f', struct.pack('>I', word))[0]


def rounded(value):
    return struct.unpack('>f', struct.pack('>f', value))[0]


def clock_sample(client):
    header = client.read_many([('read32', CLOCK), ('read32', CLOCK + 4)])
    assert header[0] == CLOCK_VTABLE, 'clock vtable not qualified'
    pointer = header[1]
    assert pointer and pointer % 4 == 0, 'clock storage unavailable'
    words = client.read_many([('read32', pointer + n) for n in range(0, 16, 4)])
    phase, period, prior = [f32(x) for x in words[:3]]
    paused = client.read('read8', pointer + 12)
    assert all(math.isfinite(x) for x in (phase, period, prior))
    assert 0 <= phase < 1 and period > 0 and paused in (0, 1)
    game = client.read('read32', 0x01AB6710)
    assert game and game % 4 == 0, 'game-time root unavailable'
    valid = client.read('read8', game)
    game_words = client.read_many([('read32', game + 8), ('read32', game + 12)])
    interval = f32(game_words[0])
    ticks = struct.unpack('>i', struct.pack('>I', game_words[1]))[0]
    assert valid and math.isfinite(interval) and interval > 0
    context_vtable = client.read('read32', CONTEXT)
    selector = client.read('read32', CONTEXT + 0x28) if context_vtable == CONTEXT_VTABLE else None
    after = client.read_many([('read32', CLOCK), ('read32', CLOCK + 4)])
    assert header == after, 'clock storage/header changed during read'
    return {'clock_object': CLOCK, 'clock_header_words': header, 'clock_storage': pointer,
            'clock_initialization_byte': client.read('read8', CLOCK + 8),
            'clock_data_words': words, 'phase': phase, 'period_seconds': period,
            'prior_game_seconds': prior, 'paused': paused,
            'game_time_root': game, 'game_time_valid': valid, 'game_time_words': game_words,
            'seconds_per_tick': interval, 'game_ticks': ticks,
            'game_seconds_native_f32_formula': rounded(rounded(ticks) * interval),
            'context_vtable': context_vtable, 'opaque_context_selector': selector,
            'authored_definition_pointer': None}


def main():
    client = PineClient(28012)
    assert client.query_string('uuid') == UUID
    lifetime, root = memory.relocation_lifetime(client)
    samples = []
    start = time.monotonic()
    with OUTPUT.open('x') as output:
        def emit(value):
            output.write(json.dumps(value) + '\n')
            output.flush()
        try:
            for relative in (0, 1, 3):
                time.sleep(max(0, start + relative - time.monotonic()))
                before = time.time()
                _, observed_root = memory.relocation_lifetime(client, expected=lifetime)
                assert observed_root == root
                observed = clock_sample(client)
                _, after_root = memory.relocation_lifetime(client, expected=lifetime)
                assert after_root == root
                pose = memory.actor_snapshot(client, root)
                row = {'kind': 'read-only-sample', 'target_relative_seconds': relative,
                       'started_unix': before, 'finished_unix': time.time(),
                       'lifetime': lifetime, 'actor_root': root, 'pose': pose, **observed}
                if samples:
                    first = samples[0]
                    assert observed['clock_storage'] == first['clock_storage']
                    assert observed['period_seconds'] == first['period_seconds']
                    assert observed['paused'] == first['paused']
                    delta = observed['game_seconds_native_f32_formula'] - first['game_seconds_native_f32_formula']
                    row['predicted_phase_from_first'] = (first['phase'] + (0 if observed['paused'] else delta / first['period_seconds'])) % 1
                    row['wrapped_prediction_error'] = ((observed['phase'] - row['predicted_phase_from_first'] + .5) % 1) - .5
                samples.append(row)
                emit(row)
            emit({'kind': 'complete', 'count': len(samples), 'no_write_operations': True})
        except Exception as failure:
            emit({'kind': 'refused', 'time_unix': time.time(), 'error': str(failure),
                  'no_write_operations': True})
            raise


if __name__ == '__main__':
    main()
