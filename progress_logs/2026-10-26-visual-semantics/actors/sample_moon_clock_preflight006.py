#!/usr/bin/env python3
"""Low-overhead native clock/wall comparison at the owned loaded Moon spawn."""
import argparse
import json
import math
from pathlib import Path
import struct
import time

import read_moon_capture as reader
import player_filter_source_reader as players


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--pid', type=int, required=True)
    parser.add_argument('--start-ticks', type=int, required=True)
    parser.add_argument('--character', type=lambda value: int(value, 0), required=True)
    parser.add_argument('--output', type=Path, required=True)
    args = parser.parse_args()
    expected = (args.pid, args.start_ticks)
    client = reader.PineClient(28012)

    def process_guard():
        if reader.process_identity() != expected:
            raise RuntimeError('owned process lifetime changed')
        reader.verify_peer(28012, expected[0])
        if client.query_string('uuid') != reader.UUID:
            raise RuntimeError('owned executable changed')
        world = client.read('read32', 0x01ABC8AC)
        if not world or client.read('read32', world + 0x90) != 8:
            raise RuntimeError('loaded Moon Current8 not ready')

    def subject(expected_owner=None):
        process_guard()
        player, guardian = reader.player_snapshot(client, expected_owner)
        candidate = players.read_player_candidates(client, guardian, args.character)
        if client.read('read64', candidate['player_row'] + 0x18) != args.character:
            raise RuntimeError('actual owned character changed')
        return dict(player=player, guardian=guardian, candidate=candidate)

    before = subject()
    samples = []
    began = time.monotonic()
    for offset in (0, 7.5, 15):
        time.sleep(max(0, began + offset - time.monotonic()))
        process_guard()
        pointer = client.read('read32', 0x01AB6710)
        if pointer % 4 or not 0x10000 <= pointer < 0x70000000 - 0x10:
            raise RuntimeError('native scene clock pointer outside qualified domain')
        start_unix, start = time.time(), time.monotonic()
        hz, reciprocal_word, tick = client.read_many([
            ('read32', pointer + value) for value in (4, 8, 12)])
        end = time.monotonic()
        if client.read('read32', 0x01AB6710) != pointer:
            raise RuntimeError('native scene clock object changed within sample')
        reciprocal = struct.unpack('>f', struct.pack('>I', reciprocal_word))[0]
        if hz != 30 or not math.isfinite(reciprocal) or abs(reciprocal - 1 / hz) > 1e-6:
            raise RuntimeError('native clock scale differs from capture/respawn source')
        sample = dict(unix=start_unix, monotonic_midpoint=(start + end) / 2,
            read_seconds=end - start, pointer=pointer, hz=hz,
            seconds_per_tick_word=reciprocal_word, tick=tick)
        samples.append(sample)
        with args.output.with_suffix('.jsonl').open('a') as stream:
            stream.write(json.dumps(sample) + '\n')
    after = subject(before['guardian'])
    if len({(x['pointer'], x['hz'], x['seconds_per_tick_word']) for x in samples}) != 1:
        raise RuntimeError('clock identity/scale changed across interval')
    delta = (samples[-1]['tick'] - samples[0]['tick']) & 0xFFFFFFFF
    if delta >= 0x80000000:
        raise RuntimeError('unsupported backwards native clock interval')
    wall = samples[-1]['monotonic_midpoint'] - samples[0]['monotonic_midpoint']
    game = delta / samples[0]['hz']
    result = dict(mode='read-only loaded native-clock preflight', process=expected,
        before=before, after=after, samples=samples, native_tick_delta=delta,
        native_seconds=game, wall_seconds=wall, native_per_wall=game / wall,
        comfortably_fast=game / wall >= .85, inputs_sent=0, memory_writes=0,
        source='Root207 personal-respawn reader006 clock +4/+8/+c; same01ab6710 object used by capture002ba598 conversion. RenderFPS/serverF15 are not substituted.',
        limits='Three compact reads in15s with full subject guards at endpoints; no capture/progress/rate/deadline mutation. Does not infer survival or event completion.')
    with args.output.open('x') as stream:
        json.dump(result, stream, indent=2)
        stream.write('\n')
    print(json.dumps({key: result[key] for key in (
        'native_seconds', 'wall_seconds', 'native_per_wall', 'comfortably_fast')}))


if __name__ == '__main__':
    main()
