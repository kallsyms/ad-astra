#!/usr/bin/env python3
"""Read exact landing0 authority, full-generation child and kind5 phase; no calls/writes."""
import argparse
import hashlib
import importlib.util
import json
import math
import struct
from pathlib import Path
import time

from rpcs3ctl import PineClient

BASE_SHA = 'cb4d5c38103c4608cef87a2ed0ac5f9f9b85f93a1958dd3871e36f31a30b73f4'
BINDING_SHA = '5ddbee24d3b6c07bb3497e8b18edf37cdbe28984d83c090d6f2e1130fb72d2cc'
ABSENT = 0xffffffff
KEY = 0x8bd80dbe
SOURCE_SHA = '97399973193ed3354c0bef2cb1d738f05c8747434c56d1977200496a32e87a2f'
PHASE_SHA = '175eea42e5c0ca93da5033c73b00279a7b0319f46345273ca7e41e9f32409848'
# Re-encoded known fields from pinned1680; not a recovered whole-asset hash.
EVENT0_FIELDS = struct.pack('>4I4f2I6I', 0x808007aa, 0x722b43f9, 0, 0,
    .15000000596046448, .15000000596046448, 9.302000045776367, 9.302000045776367,
    0x05000000, 0xefcd14be, 0x80cb9490, 0x80cb949e, 0x722b43f9,
    0x80cb9491, 0x80cb949e, 0x9915024a)


def load(path, expected, name):
    if hashlib.sha256(path.read_bytes()).hexdigest() != expected:
        raise ValueError('qualified dependency changed: ' + name)
    spec = importlib.util.spec_from_file_location(name, path)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


def authority(read, base, utility, registry, index, current):
    entry = utility.source_pair(read, base, registry, index, False)
    component = base.pointer(entry['receiver'], 0x144)
    header = read.words(component, 3)
    if entry['pair'][2] != 0x808026b9 or header[2] != 0x808028da:
        raise ValueError('source does not bind the typed sequence-controller class')
    sensor_handle = read.word(component + 0x104)
    allocation = base.resource(read, sensor_handle)
    sensor = base.pointer(allocation['resolved'], 0x46)
    if read.words(sensor, 4) != [KEY, 0x05000000 | index, ABSENT, 0x808029a1]:
        raise ValueError('exact F5 key/index/schema differs')
    association = utility.signed(read.word(sensor + 0x3c))
    if utility.byte(read, sensor + 0x15) or utility.byte(read, sensor + 0x42):
        raise ValueError('F5 source is not initialized and settled')
    if 0 <= association <= 127 and association != current >> 3:
        raise ValueError('F5 source belongs to another map')
    words = read.words(component + 0x108, 8)
    if not 0 <= words[2] <= 3:
        raise ValueError('native sequence argument count exceeds fixed capacity')
    return dict(binding=entry, definition_header=header, sensor_handle=sensor_handle,
                sensor_allocation=allocation, sensor=sensor, association=association,
                authority_words=words, StartTick=utility.signed(words[0]),
                Marker=words[1] >> 24, argument_count=words[2],
                arguments=words[3:3 + words[2]], source_words=words[6:8])


def child_phase(read, base, utility, row):
    """Finite substage observation; raw returned pair is not an active entry proof."""
    component = row['binding']['receiver']
    if row['definition_header'] != [0x80cc3a81, 404, 0x808028da]:
        raise ValueError('landing0 controller definition differs')
    pair = read.words(component + 0x128, 2)
    packed = read.word(component + 0x130)
    state, attempted = packed >> 24, (packed >> 16) & 255
    if state not in (0, 1, 2) or attempted not in (0, 1):
        raise ValueError('F5 child/attempt flags outside qualified domains')
    result = dict(child_pair=pair, state=state, attempted=attempted,
                  execution_observed=False)
    if state != 2:
        if pair != [ABSENT, ABSENT]:
            raise ValueError('inactive/pending F5 retains an unexpected child pair')
        result['substage'] = 'pending' if state == 1 else 'no_retained_child'
        return result
    if pair[0] == ABSENT or pair[1] == ABSENT:
        raise ValueError('active F5 lacks its complete retained child pair')
    child = utility.pool_object(read, base, pair[1])
    body = child['address']
    if read.words(body, 3) != [0x80cb9484, 632, 0x80800610]:
        raise ValueError('retained child is not exact landing0 event component')
    definition = base.resource(read, 0x80cb9484)['resolved']
    if utility.raw(read, definition + 1140, len(EVENT0_FIELDS)) != EVENT0_FIELDS:
        raise ValueError('landing0 one-shot kind/primary/alternate known fields differ')
    if read.word(body + 0x58) != 1:
        raise ValueError('landing0 runtime lacks its sole one-shot0 extent')
    entry = base.pointer((body + read.word(body + 0x5c)) & ABSENT)
    relative = read.word(entry + 0x6c)
    if relative == 0:
        raise ValueError('landing0 runtime one-shot0 has no node')
    event = base.pointer((entry + relative + 0x6c) & ABSENT, 0x18)
    # +4 is selected authored duration, not elapsed age. +8 naturally counts down.
    duration_word = read.word(event + 4)
    duration = struct.unpack('>f', duration_word.to_bytes(4, 'big'))[0]
    if not math.isfinite(duration) or duration < 0:
        raise ValueError('one-shot selectedDuration is not finite nonnegative')
    phase_pair = read.words(event + 0xc, 3)
    phase = phase_pair[0] >> 24
    active_count = read.word(body + 0x88)
    if active_count not in (0, 1):
        raise ValueError('landing0 one-shot active count exceeds exact extent')
    opd = read.word(0x01a21330 + 44 * 5)
    if opd != 0x018584b8 or read.word(base.pointer(opd)) != 0x00455008:
        raise ValueError('exact kind5 dialogue start callback is not registered')
    result.update(child=child, event=event, event_phase_raw=phase,
                  selectedDuration=duration, selected_duration_word=duration_word,
                  active_one_shot_count=active_count, registered_start_OPD=opd,
                  returned_dialogue_pair_raw=phase_pair[1:],
                  substage='retained_kind5_child',
                  phase1_callback_eligible=phase == 1 and active_count == 1,
                  limits='State2 binds a live full-generation child. Phase1 precedes callback dispatch; returned pair is raw and may already be retired. Neither proves visible subtitle, active dialogue entry or fresh elapsed age. selectedDuration is never elapsed age.')
    return result


def source_guards(read, base, utility, args):
    source_bytes = args.source_proof.read_bytes()
    phase_bytes = args.phase_source.read_bytes()
    if hashlib.sha256(source_bytes).hexdigest() != SOURCE_SHA or hashlib.sha256(phase_bytes).hexdigest() != PHASE_SHA:
        raise ValueError('frozen child/phase source proof changed')
    source, phase = json.loads(source_bytes), json.loads(phase_bytes)
    labels = {'F5_child_starter', 'F5_age_classifier', 'kind5_dialogue_callback', 'kind5_start_OPD',
              'one_shot_phase1_counter_and_start_callback', 'one_shot_phase_counter_tick_and_retirement'}
    for span in source['native_spans'] + phase['native_spans']:
        if span['label'] in labels:
            if utility.raw(read, int(span['start'], 16), span['bytes']) != bytes.fromhex(span['raw_hex']):
                raise ValueError('loaded exact child/phase source differs')
    definition = base.resource(read, 0x80cc3a81)['resolved']
    for span in source['selected_asset_spans']:
        if utility.raw(read, definition + span['offset'], span['bytes']) != bytes.fromhex(span['raw_hex']):
            raise ValueError('landing0 sequence/mode/duration/prerequisite fields differ')


def observe(client, args, base, binding, utility, result):
    base.process_guard(args.pid, args.start_ticks)
    if (client.query_string('id') != 'NPUB31202' or client.query_string('game-version') != '01.24'
            or client.query_string('uuid') != base.UUID or client.status()['status'] != 'running'):
        raise ValueError('game build/process lifecycle differs')
    result['owner_before'] = binding.snapshot(client, args.character, args.guardian)
    read = base.Read(client)
    read.deadline = min(read.deadline, time.monotonic() + 3)
    result['retained_words'] = read.retained
    source_guards(read, base, utility, args)
    context = base.pointer(read.word(0x01abc8ac), 0x94)
    if read.word(context + 0x90) != args.current:
        raise ValueError('native Current differs from the exact expected scene')
    activity_index = read.word(0x01a1dec0) >> 16
    offset, _, stride = read.words(0x01917100, 3)
    if not 0 < activity_index <= 1024 or not 0 < stride <= 4096:
        raise ValueError('activity registry shape differs')
    registry = base.pointer(read.word(base.pointer(0x01917100 + offset + activity_index * stride + 0x30)))
    result['context'] = dict(Current=args.current, activity_index=activity_index, registry=registry)
    result['controllers'] = {}
    for index in (0,):
        row = authority(read, base, utility, registry, index, args.current)
        result['controllers'][str(index)] = row
        row['child_observation'] = child_phase(read, base, utility, row)
        if row['argument_count'] != 0 or row['source_words'] != [0x811c9dc5, 0xff00ffff]:
            raise ValueError('held empty arguments/null Source differ')
    read.recheck()
    result['owner_after'] = binding.snapshot(client, args.character, args.guardian)
    if utility.identity(result['owner_before']) != utility.identity(result['owner_after']):
        raise ValueError('selected owner/full-generation binding changed during sample')
    base.process_guard(args.pid, args.start_ticks)
    if client.query_string('uuid') != base.UUID or client.status()['status'] != 'running':
        raise ValueError('game lifetime changed after sample')
    result.update(qualified=True, bytes_read=read.bytes, finished_unix=time.time(),
                  limits='Finite non-atomic read of exact0 authority and full-generation child substage. No calls/writes, elapsed-age from selectedDuration, active dialogue-entry, caption/audio/continuous claim.')


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--pid', required=True, type=int)
    parser.add_argument('--start-ticks', required=True, type=int)
    parser.add_argument('--guardian', required=True, type=lambda value: int(value, 0))
    parser.add_argument('--character', required=True, type=lambda value: int(value, 0))
    parser.add_argument('--current', required=True, type=int, choices=(56, 48))
    parser.add_argument('--base-reader', required=True, type=Path)
    parser.add_argument('--binding-reader', required=True, type=Path)
    parser.add_argument('--utility-reader', required=True, type=Path)
    parser.add_argument('--utility-sha256', required=True)
    parser.add_argument('--source-proof', required=True, type=Path)
    parser.add_argument('--phase-source', required=True, type=Path)
    parser.add_argument('--output', required=True, type=Path)
    args = parser.parse_args()
    result = dict(qualified=False, pid=args.pid, start_ticks=args.start_ticks,
                  observed_unix=time.time(), read_only=True, guest_calls=0, data_writes=0)
    with args.output.open('x') as output:
        try:
            if args.pid <= 0 or args.start_ticks <= 0 or args.guardian in (0, ABSENT):
                raise ValueError('explicit owned native lifetime required')
            base = load(args.base_reader, BASE_SHA, 'scope_base192')
            binding = load(args.binding_reader, BINDING_SHA, 'scope_binding060')
            utility = load(args.utility_reader, args.utility_sha256, 'scope_utility399')
            if utility.KEY != KEY:
                raise ValueError('utility namespace is not the qualified Dark Within key')
            observe(PineClient(28012, timeout=3), args, base, binding, utility, result)
        except Exception as error:
            result.update(error_type=type(error).__name__, error=str(error), finished_unix=time.time())
        json.dump(result, output, indent=2)
        output.write('\n')
    return 0 if result['qualified'] else 2


if __name__ == '__main__':
    raise SystemExit(main())
