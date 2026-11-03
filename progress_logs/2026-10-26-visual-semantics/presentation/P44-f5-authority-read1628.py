#!/usr/bin/env python3
"""Observe owned Dark Within landing/scope F5 authorities; no calls or writes."""
import argparse
import hashlib
import importlib.util
import json
from pathlib import Path
import time

from rpcs3ctl import PineClient

BASE_SHA = 'cb4d5c38103c4608cef87a2ed0ac5f9f9b85f93a1958dd3871e36f31a30b73f4'
BINDING_SHA = '5ddbee24d3b6c07bb3497e8b18edf37cdbe28984d83c090d6f2e1130fb72d2cc'
ABSENT = 0xffffffff
KEY = 0x8bd80dbe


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


def observe(client, args, base, binding, utility, result):
    base.process_guard(args.pid, args.start_ticks)
    if (client.query_string('id') != 'NPUB31202' or client.query_string('game-version') != '01.24'
            or client.query_string('uuid') != base.UUID or client.status()['status'] != 'running'):
        raise ValueError('game build/process lifecycle differs')
    result['owner_before'] = binding.snapshot(client, args.character, args.guardian)
    read = base.Read(client)
    read.deadline = min(read.deadline, time.monotonic() + 3)
    result['retained_words'] = read.retained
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
    for index in (0, 9):
        row = authority(read, base, utility, registry, index, args.current)
        result['controllers'][str(index)] = row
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
                  limits='Non-atomic typed authority sample. No child state, playback, audible effect, continuous bound or general descriptor-tag meaning is inferred.')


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
