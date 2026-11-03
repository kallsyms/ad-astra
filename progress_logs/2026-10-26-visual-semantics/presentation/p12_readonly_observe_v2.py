#!/usr/bin/env python3
"""One bounded P12 observation; existing readers only, no memory writes."""
import argparse
import hashlib
import json
import math
from pathlib import Path
import struct
import subprocess
import threading
import time

from rpcs3ctl import PineClient
from rpcs3_vitals import snapshot as cache_snapshot, VITALS
from rpcs3_vitality_assist import inspect, DEFINITION, SCHEMA, OFFSETS, BASELINES
from rpcs3_assist_probe import OwnedComponentProbe, process_identity

CACHE_FIELDS = ('health', 'maximum_health', 'shield', 'maximum_shield')
DAMAGE_OFFSETS = (0x4E0, 0x4EC, 0x508, 0x514)
CONTROL = '/run/tools/rpcs3ctl.py'


def exclusive_json(path, value):
    with path.open('x') as stream:
        json.dump(value, stream, indent=2)
        stream.write('\n')


def observe(client, probe):
    started = time.time()
    state = probe.read()
    actor = state['actor']
    if actor['camera']['player_index'] != 0:
        raise RuntimeError('local cache index changed')
    component = state['component']
    header = client.read_many([('read32', component + offset)
                               for offset in (0, 8, 0x1C, 0x4D0, 0x4D4)])
    if header != [DEFINITION, SCHEMA, state['owner'], 4, 0x80802C31]:
        raise RuntimeError('owned damage pool header changed')
    words = client.read_many([('read32', component + offset) for offset in DAMAGE_OFFSETS])
    damage = [struct.unpack('>f', struct.pack('>I', word))[0] for word in words]
    if not all(math.isfinite(value) and 0 <= value <= 1 for value in damage):
        raise RuntimeError('damage fraction outside qualified range')
    mapping = client.read('read32', 0x01B294F0)
    if not 0x10000 <= mapping < 0x70000000 - 0x10100:
        raise RuntimeError('local player mapping pointer outside range')
    # Reuse the accepted P07 native-player join, not the actor-entity row.
    owner_mapping, players, stride = client.read_many(
        [('read32', address) for address in (0x01A1D714, 0x01A1D728, 0x01A1D72C)])
    if (stride != 0x1B0 or not 0x60000000 <= players < 0x68000000
            or not 0x30000000 <= owner_mapping < 0x70000000 or owner_mapping % 4):
        raise RuntimeError('native player pool layout changed')
    handles = client.read_many([('read32', owner_mapping + 8 + index * 4) for index in range(20)])
    matches = [index for index, handle in enumerate(handles) if handle == state['owner']]
    if len(matches) != 1 or matches[0] >= 16:
        raise RuntimeError('owned generation lacks unique native player row')
    player = players + matches[0] * stride
    identity = client.read_many([('read8', player + 4), ('read64', player + 8),
                                ('read64', player + 0x18), ('read32', player + 0x4C)])
    if identity[2] != 0x2000000021F35EC8:
        raise RuntimeError('native player character differs from the owned fixture')
    datum = identity[3]
    reverse = client.read('read32', mapping + 0xCC)
    membership = client.read('read8', mapping + (datum & 0xFFFF) + 0xD4)
    if datum == 0xFFFFFFFF or reverse != datum or membership != 1:
        raise RuntimeError('full player datum/local cache index join failed')
    cache = cache_snapshot(client)
    after = probe.guard(state)
    roots_after = client.read_many(
        [('read32', address) for address in (0x01A1D714, 0x01A1D728, 0x01A1D72C)])
    identity_after = client.read_many([('read8', player + 4), ('read64', player + 8),
                                      ('read64', player + 0x18), ('read32', player + 0x4C)])
    if (client.read('read32', 0x01B294F0) != mapping
            or roots_after != [owner_mapping, players, stride] or identity_after != identity
            or client.read('read32', owner_mapping + 8 + matches[0] * 4) != state['owner']):
        raise RuntimeError('local cache mapping moved during observation')
    return dict(start_unix=started, end_unix=time.time(), process=process_identity(),
                owner=state['owner'], resource_handle=state['resource_handle'],
                component=component, actor=actor, limits=state['limits'],
                raw_damage_words=words, damage_fractions=damage, cache=cache,
                cache_join=dict(local_index=0, cache_base=VITALS, mapping=mapping,
                                native_player_datum=datum, reverse_player_datum=reverse,
                                native_player_row=player, native_player_pool=players,
                                owner_mapping=owner_mapping, owner_pool_index=matches[0],
                                character_key_hex=f"{identity[2]:016x}",
                                hardware_sha256=hashlib.sha256(identity[1].to_bytes(8, "big")).hexdigest(),
                                forward_local_membership=membership))


def full_natural(sample):
    cache = sample['cache']
    return (tuple(sample['limits']) in BASELINES
            and all(value == 0 for value in sample['damage_fractions'])
            and abs(cache['health'] - cache['maximum_health']) <= 0.0001
            and abs(cache['shield'] - cache['maximum_shield']) <= 0.0001)


def screenshot(directory, label):
    target = directory / (label + '.png')
    if target.exists():
        raise RuntimeError('preserve original frame')
    start = time.time()
    subprocess.run(['python3', CONTROL, 'screenshot', str(target), '--full-screen'],
                   capture_output=True, check=True, timeout=3)
    result = dict(path=str(target), start_unix=start, end_unix=time.time(),
                  sha256=hashlib.sha256(target.read_bytes()).hexdigest())
    exclusive_json(target.with_suffix('.json'), result)
    return result


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('mode', choices=('qualify', 'observe'))
    parser.add_argument('--output-dir', required=True, type=Path)
    parser.add_argument('--native-qualification', type=Path)
    parser.add_argument('--ui-proof', type=Path)
    args = parser.parse_args()
    args.output_dir.mkdir()
    client = PineClient(28012)
    first = inspect(client)
    probe = OwnedComponentProbe(client, first, DEFINITION, SCHEMA, OFFSETS)
    initial = observe(client, probe)
    if not full_natural(initial):
        raise RuntimeError('full unassisted natural vitality/cache baseline required')
    exclusive_json(args.output_dir / 'initial.json', initial)
    if args.mode == 'qualify':
        print(json.dumps(initial))
        return
    if not args.native_qualification or not args.ui_proof:
        raise RuntimeError('exact native and visually reviewed UI qualification required')
    qualification = json.loads(args.native_qualification.read_text())
    if (qualification['process'], qualification['owner'], qualification['resource_handle']) != (
            list(initial['process']), initial['owner'], initial['resource_handle']):
        raise RuntimeError('qualification is from another native lifetime')
    proof = json.loads(args.ui_proof.read_text())
    if (proof['native_equipped_grenade'] != 'Flashbang'
            or proof['native_input_binding'] != 'L2: Grenade'
            or proof['native_grenade_ready'] is not True
            or proof['process'] != list(initial['process'])):
        raise RuntimeError('current equipped grenade/input/readiness not qualified')
    for original in proof['originals']:
        if hashlib.sha256(Path(original['path']).read_bytes()).hexdigest() != original['sha256']:
            raise RuntimeError('UI qualification original changed')
    stop = threading.Event()
    latest = {}
    errors = []
    lock = threading.Lock()
    outcome = dict(status='partial', original_frames=[], controller_actions=0)

    def sample_loop():
        try:
            with (args.output_dir / 'native-samples.jsonl').open('x') as log:
                while not stop.is_set():
                    sample = observe(client, probe)
                    if sample['limits'] != initial['limits']:
                        raise RuntimeError('unassisted vitality limits changed')
                    log.write(json.dumps(sample) + '\n')
                    log.flush()
                    with lock:
                        latest.clear()
                        latest.update(sample)
                    stop.wait(0.2)
        except Exception as error:
            errors.append(repr(error))
            stop.set()

    worker = threading.Thread(target=sample_loop)
    worker.start()
    try:
        baseline_start = time.monotonic()
        if stop.wait(3):
            raise RuntimeError('baseline reader stopped')
        outcome['baseline_seconds_before_frame'] = time.monotonic() - baseline_start
        outcome['original_frames'].append(screenshot(args.output_dir, 'baseline'))
        with lock:
            current = dict(latest)
        if errors or time.time() - current['end_unix'] > 0.5 or not full_natural(current):
            raise RuntimeError('stable full natural baseline ended before action')
        action_start = time.time()
        subprocess.run(['python3', CONTROL, 'pad', 'press', 'l2', '--duration', '0.12'],
                       capture_output=True, check=True, timeout=3)
        outcome.update(controller_actions=1, action_start_unix=action_start,
                       action_end_unix=time.time())
        deadline = time.monotonic() + 20
        action_end = time.monotonic()
        for elapsed in (1, 3, 6, 9, 15):
            if stop.wait(max(0, action_end + elapsed - time.monotonic())):
                raise RuntimeError('same-owner reader stopped after action')
            outcome['original_frames'].append(screenshot(args.output_dir, 'after-%02d' % elapsed))
        if stop.wait(max(0, deadline - time.monotonic())):
            raise RuntimeError('same-owner reader stopped during natural regeneration')
        outcome['status'] = 'recorded_pending_native_and_original_visual_review'
    except Exception as error:
        outcome['failure'] = repr(error)
    finally:
        stop.set()
        worker.join(timeout=3)
        outcome['reader_errors'] = errors
        outcome['reader_stopped'] = not worker.is_alive()
        outcome['finished_unix'] = time.time()
        exclusive_json(args.output_dir / 'outcome.json', outcome)
    print(json.dumps(outcome))


if __name__ == '__main__':
    main()
