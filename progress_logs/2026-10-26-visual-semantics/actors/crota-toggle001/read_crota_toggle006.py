#!/usr/bin/env python3
"""Read one exact Crota allocation, named input mask and Body/Shield pools."""
import argparse
import contextlib
import io
import json
import math
from pathlib import Path
import runpy
import struct
import sys
import time

sys.path.insert(0, '/run/tools')
from rpcs3_assist_probe import player_snapshot, process_identity, resolve_component
from rpcs3_enemy_vitality import damage_contract, EnemyProbe, DEFINITION_SCHEMA
from rpcs3_mission_target import current_target
from rpcs3_transition_state import verify_peer
from rpcs3_sensor_catalog import catalog
from rpcs3ctl import PineClient
import read_toggle_words001 as toggle_words
from selected_registry001 import SelectedRegistry
from unit_reference001 import unit_identity

UUID = 'PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a'
HEADER = [0x8108E2D9, 0xA64, 0x80800904]
SENSOR = [0xCBF226C5, 0x0200000A, 0x808005D9, 0x80800868]
SOURCE = Path('/run/evidence/source-tags/crota-shield001')


def words(client, address, count):
    return client.read_many([('read32', address + 4 * i) for i in range(count)])


def fresh_complete_sample(read, requalify, record_race, deadline):
    """Discard one mixed read; qualify only a new complete guarded sample."""
    try:
        return read()
    except RuntimeError as error:
        if str(error) != 'target moved during observation':
            raise
        requalify()
        record_race(error)
        if time.monotonic() >= deadline:
            raise
        return read()


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--pid', type=int, required=True)
    parser.add_argument('--start-ticks', type=int, required=True)
    parser.add_argument('--guardian', type=lambda x: int(x, 0), required=True)
    parser.add_argument('--seconds', type=float, default=0)
    parser.add_argument('--output', type=Path, required=True)
    args = parser.parse_args()
    if args.output.exists() or not 0 <= args.seconds <= 155:
        raise RuntimeError('new output and bounded read-only window required')
    identity = (args.pid, args.start_ticks)
    client = PineClient(28012)

    def context():
        verify_peer(28012, args.pid)
        if (process_identity() != identity or client.status()['status'] != 'running'
                or client.query_string('uuid') != UUID or client.query_string('id') != 'NPUB31202'
                or client.query_string('game-version') != '01.24'):
            raise RuntimeError('owned executable/process lifetime changed')
        outer = client.read('read32', 0x01ABC8AC)
        if client.read('read32', outer + 0x90) != 32:
            raise RuntimeError('actual shared Moon Current32 required')
        player, owner = player_snapshot(client, args.guardian)
        return dict(pid=args.pid, start_ticks=args.start_ticks, guardian=owner, current=32, player=player)

    context()
    native = args.output.with_suffix('.binding.json')
    saved = sys.argv
    try:
        sys.argv = ['fixed_actor_snapshot.py', '--registry', 'cbf226c5', '--index', '10', '--output', str(native)]
        with contextlib.redirect_stdout(io.StringIO()):
            binding = runpy.run_path('/run/evidence/tools/fixed_actor_snapshot.py', run_name='__main__')['result']
    finally:
        sys.argv = saved
    sensor = binding['sensor']
    if (binding['resource_header_words'] != HEADER
            or not isinstance(sensor['activity'], int) or not 0 <= sensor['activity'] <= 255
            or sensor['initial_pending'] or sensor['update_pending'] or not binding['bound']
            or binding.get('entity_owner') in (None, 'ffffffff') or binding['raw_controller_byte_14c']):
        raise RuntimeError('exact warm living Crota controller required')
    resource, sensor_address = sensor['resource_address'], sensor['sensor_address']
    # The registry's controller-resource handle is distinct from the sensor
    # handle at controller +0x104. Keep both and recheck the same registry row.
    sensor_handle = client.read('read32', resource + 0x104)
    full_actor = int(binding['bound_actor_handle'], 16)
    owner = int(binding['entity_owner'], 16)
    generation = client.read('read32', resource + 0x108)
    if generation <= 0:
        raise RuntimeError('positive native controller generation required')
    contract = damage_contract(SOURCE / '8108e476_ref-80800734_type-10_subtype-00.bin',
                               SOURCE / '8108e4b8_ref-80800861_type-10_subtype-00.bin')
    if (contract['pools'] != 5 or contract['body'] != 0
            or [(s['kind'], s['pool']) for s in contract['sections'][:2]] != [(0, 0), (1, 1)]):
        raise RuntimeError('source Body/Shield pool mapping changed')
    probe = EnemyProbe(client, 28012, args.pid, owner, contract)

    selected_registry = SelectedRegistry(client, sensor)

    def controller():
        # Full discovery finished before measurement. Recheck the exact native
        # key row, full resource slot and sensor association on every bracket.
        selected_registry.check()
        if (words(client, resource, 3) != HEADER or words(client, sensor_address, 4) != SENSOR
                or client.read('read32', resource + 0x104) != sensor_handle
                or client.read('read32', sensor_address + 0x3C) != sensor['activity']
                or client.read('read8', sensor_address + 0x15)
                or client.read('read8', sensor_address + 0x42)
                or client.read('read32', resource + 0x174) != full_actor
                or client.read('read32', resource + 0x108) != generation
                or client.read('read8', resource + 0x14C) != 0):
            raise RuntimeError('Crota controller/allocation/generation changed; stop attribution')
        actors, stride = words(client, 0x01A1E168, 2)
        address = actors + (full_actor & 8191) * stride
        if (stride != 0x28E0 or address != binding['actor_address']
                or words(client, address + 0x2C, 2) != [full_actor, owner]):
            raise RuntimeError('full actor allocation/entity association changed')
        # EnemyProbe independently resolves the exact full damage component
        # handle and repeats current_target entity/template/owner guards.
        raw = words(client, resource + 0x144, 2)
        return dict(generation=generation, full_actor_handle=f'{full_actor:08x}', entity_owner=f'{owner:08x}',
                    resource_handle=sensor['resource_handle'], sensor_handle=sensor_handle, resource_header=HEADER,
                    sensor_identity=SENSOR, resource_address=resource, sensor_address=sensor_address,
                    raw_body_shield_words=raw,
                    body_shield=[struct.unpack('>f', struct.pack('>I', x))[0] for x in raw], retired=0)

    pinned_target = current_target(client, owner, contract['entity'])
    deadline = time.monotonic() + args.seconds

    def complete_sample():
        sample_started_unix = time.time()
        before = context()
        state = controller()
        after = controller()
        for key in state.keys() - {'raw_body_shield_words', 'body_shield'}:
            if after[key] != state[key]:
                raise RuntimeError('controller identity changed during pool read')
        if any(not math.isfinite(x) or not 0 <= x <= 1 for x in state['body_shield'] + after['body_shield']):
            raise RuntimeError('invalid derived vitality fraction')
        clock_address = client.read('read32', 0x01AB6710)
        if not 0x10000 <= clock_address < 0xBFFFFF00 or clock_address % 4:
            raise RuntimeError('invalid source-qualified native clock pointer')
        clock_read_started = time.time()
        clock_hz, clock_scale, clock_tick = words(client, clock_address + 4, 3)
        clock_read_finished = time.time()
        seconds_per_tick = struct.unpack('>f', struct.pack('>I', clock_scale))[0]
        if clock_hz != 30 or not math.isfinite(seconds_per_tick) or abs(seconds_per_tick - 1 / clock_hz) > 1e-6:
            raise RuntimeError('native clock conversion changed')
        if client.read('read32', 0x01AB6710) != clock_address:
            raise RuntimeError('native clock changed during sample')
        toggle_race = None
        try:
            toggle = toggle_words.sample(client, binding['actor_address'])
        except toggle_words.ToggleReadRace as error:
            toggle, toggle_race = None, error
        # Added named-input reads precede fresh process, catalog, full
        # allocation, entity and source guards. A read race is preserved
        # only after those guards succeed; it never qualifies application.
        after_context = context()
        final_controller = controller()
        for key in state.keys() - {'raw_body_shield_words', 'body_shield'}:
            if final_controller[key] != state[key]:
                raise RuntimeError('controller changed after named-input reads')
        # Catalog refresh and late player reads precede a fresh check of
        # the same damage destination. Fractions may evolve naturally;
        # the component, definition, owner and pool layout must not.
        pools = probe.read()
        if unit_identity(pools['target']) != unit_identity(pinned_target):
            raise RuntimeError('pinned full unit allocation changed')
        if pools['fractions'][0] <= 0 or pools['fractions'][5] <= 0:
            raise RuntimeError('Crota Body depleted; stop the Shield observation')
        after_context = context()
        late_controller = controller()
        for key in state.keys() - {'raw_body_shield_words', 'body_shield'}:
            if late_controller[key] != state[key]:
                raise RuntimeError('controller changed during short damage bracket')
        final_controller = late_controller
        component = resolve_component(client, probe.handle)
        if component != pools['component']:
            raise RuntimeError('target moved during observation')
        expected_component = [contract['damage'], contract['definition_offset'],
                              DEFINITION_SCHEMA, probe.handle, owner]
        if client.read_many([('read32', component + offset)
                             for offset in (0, 4, 8, 0x14, 0x1C)]) != expected_component:
            raise RuntimeError('damage identity changed after controller reads')
        if client.read_many([('read32', component + offset)
                             for offset in contract['guards']]) != list(contract['guards'].values()):
            raise RuntimeError('damage source layout changed after controller reads')
        late_target = current_target(client, owner, contract['entity'])
        if unit_identity(late_target) != unit_identity(pools['target']):
            raise RuntimeError('damage full owner/unit identity changed after controller reads')
        if late_target != pools['target'] or resolve_component(client, probe.handle) != component:
            raise RuntimeError('target moved during observation')
        row = dict(time=time.time(), sample_started_unix=sample_started_unix,
                   context_before=before, context_after=after_context,
                   controller=state, controller_after=after,
                   controller_final=final_controller, toggle=toggle, pools=pools,
                   mapping=dict(body_indices=[0, 5], shield_indices=[1, 6]), native_writes=False,
                   native_clock=dict(pointer=clock_address, hz=clock_hz,
                                     seconds_per_tick_word=clock_scale, tick=clock_tick,
                                     read_interval_unix=[clock_read_started, clock_read_finished],
                                     sampled_unix=time.time()))
        if toggle_race is not None:
            row.update(status='named_input_read_race', partial=toggle_race.partial)
        else:
            row['status'] = 'qualified'
        return row, toggle_race

    with args.output.open('x') as output, args.output.with_suffix('.read-races.jsonl').open('x') as races:
        def requalify():
            context()
            controller()
            if unit_identity(current_target(client, owner, contract['entity'])) != unit_identity(pinned_target):
                raise RuntimeError('source changed after non-atomic read')
            probe.read()

        def record_race(error):
            races.write(json.dumps(dict(time=time.time(), status='discarded_non_atomic_read',
                                        error=str(error), qualifying=False)) + '\n')
            races.flush()

        while True:
            row, toggle_race = fresh_complete_sample(complete_sample, requalify, record_race, deadline)
            output.write(json.dumps(row) + '\n')
            output.flush()
            if toggle_race is not None:
                raise toggle_race
            if time.monotonic() >= deadline:
                break
            time.sleep(.25)


if __name__ == '__main__':
    main()
