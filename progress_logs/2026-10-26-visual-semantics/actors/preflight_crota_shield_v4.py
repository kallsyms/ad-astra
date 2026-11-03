#!/usr/bin/env python3
"""Replay the finite reader with actual source layout and modeled read races."""
import copy
import importlib.util
import json
from pathlib import Path
import sys
import tempfile
import types
from unittest.mock import patch

ROOT = Path(__file__).resolve().parents[3]
HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(ROOT / 'tools'))
from rpcs3_enemy_vitality import DEFINITION_SCHEMA, damage_contract

TAGS = ROOT / '.d1/encounter-research-20261007/tags'
CONTRACT = damage_contract(
    TAGS / '8108e476_ref-80800734_type-10_subtype-00.bin',
    TAGS / '8108e4b8_ref-80800861_type-10_subtype-00.bin')
RESOURCE, SENSOR, ACTORS, COMPONENT = 0x60800000, 0x60A00000, 0x61000000, 0x62000000
ACTOR, OWNER, GUARDIAN, DAMAGE_HANDLE = 0x11F58001, 0x12FB8008, 0x20F08009, 0x12340003
ACTOR_ADDRESS = ACTORS + (ACTOR & 8191) * 0x28E0
SENSOR_ROW = dict(activity=4, initial_pending=False, update_pending=False,
                  resource_address=RESOURCE, sensor_address=SENSOR,
                  resource_handle=0x1111, key='cbf226c5', variant=2, index=10,
                  sense_schema='808005d9', auth_schema='80800868')
BINDING = dict(sensor=SENSOR_ROW,
               resource_header_words=[0x8108E2D9, 0xA64, 0x80800904],
               bound=True, bound_actor_handle=f'{ACTOR:08x}',
               entity_owner=f'{OWNER:08x}', actor_address=ACTOR_ADDRESS,
               raw_controller_byte_14c=0)


def exercise(failure=None):
    memory = {
        RESOURCE: 0x8108E2D9, RESOURCE + 4: 0xA64, RESOURCE + 8: 0x80800904,
        SENSOR: 0xCBF226C5, SENSOR + 4: 0x0200000A,
        SENSOR + 8: 0x808005D9, SENSOR + 12: 0x80800868,
        SENSOR + 0x15: 0, SENSOR + 0x42: 0, SENSOR + 0x3C: 4,
        RESOURCE + 0x104: 0x1111, RESOURCE + 0x174: ACTOR,
        RESOURCE + 0x108: 1, RESOURCE + 0x14C: 0,
        RESOURCE + 0x144: 0x3F800000, RESOURCE + 0x148: 0x3F333333,
        0x01A1E168: ACTORS, 0x01A1E16C: 0x28E0,
        ACTOR_ADDRESS + 0x2C: ACTOR, ACTOR_ADDRESS + 0x30: OWNER,
        0x01ABC8AC: 0x60801000, 0x60801090: 32,
    }
    expected = [CONTRACT['damage'], CONTRACT['definition_offset'],
                DEFINITION_SCHEMA, DAMAGE_HANDLE, OWNER]
    memory.update({COMPONENT + offset: value for offset, value in
                   zip((0, 4, 8, 0x14, 0x1C), expected)})
    memory.update({COMPONENT + offset: value for offset, value in CONTRACT['guards'].items()})
    calls = dict(pool_reads=0, catalog_reads=0, final_process_guards=0)

    class Pine:
        def __init__(self, port):
            assert port == 28012

        def status(self):
            return {'status': 'running'}

        def query_string(self, key):
            return {'uuid': 'PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a',
                    'id': 'NPUB31202', 'game-version': '01.24'}[key]

        def read(self, operation, address):
            assert operation in ('read32', 'read8')
            return memory[address]

        def read_many(self, items):
            return [self.read(operation, address) for operation, address in items]

    class Probe:
        def __init__(self, client, port, pid, owner, contract):
            assert (port, pid, owner, contract) == (28012, 1234, OWNER, CONTRACT)
            self.handle = DAMAGE_HANDLE

        def read(self):
            calls['pool_reads'] += 1
            memory[RESOURCE + 0x148] = 0x3F19999A  # Ordinary evolving fraction is allowed.
            if failure == 'generation-change':
                memory[RESOURCE + 0x108] += 1
            if failure == 'late-scene-change':
                memory[0x60801090] = 24
            return dict(component=COMPONENT, target={'owner': OWNER},
                        fractions=[1, .7, 1, 1, 1, 1, .7, 1, 1, 1])

        def guard_process(self):
            calls['final_process_guards'] += 1
            if failure == 'late-process-change':
                raise RuntimeError('emulator lifetime changed')

    def catalog(client):
        calls['catalog_reads'] += 1
        row = copy.deepcopy(SENSOR_ROW)
        if calls['pool_reads']:
            if failure == 'pending-authority':
                row['update_pending'] = True
            if failure == 'late-damage-header':
                memory[COMPONENT + 0x1C] ^= 1
        return {'sensors': [row]}

    modules = {}
    exports = {
        'rpcs3ctl': dict(PineClient=Pine),
        'rpcs3_assist_probe': dict(
            process_identity=lambda: (1234, 99),
            player_snapshot=lambda client, owner: ({'position': [0, 0, 0]}, GUARDIAN),
            resolve_component=lambda client, handle:
                COMPONENT + (0x100 if failure == 'late-damage-destination' else 0)),
        'rpcs3_transition_state': dict(verify_peer=lambda port, pid: None),
        'rpcs3_enemy_vitality': dict(damage_contract=lambda *args: CONTRACT,
                                   EnemyProbe=Probe, DEFINITION_SCHEMA=DEFINITION_SCHEMA),
        'rpcs3_mission_target': dict(current_target=lambda *args: {'owner': OWNER}),
        'rpcs3_sensor_catalog': dict(catalog=catalog),
    }
    for name, values in exports.items():
        module = types.ModuleType(name)
        module.__dict__.update(values)
        modules[name] = module
    with tempfile.TemporaryDirectory(prefix='crota-reader-v4-') as temporary:
        output = Path(temporary) / 'sample.jsonl'
        argv = ['reader', '--pid', '1234', '--start-ticks', '99',
                '--guardian', str(GUARDIAN), '--output', str(output)]
        with patch.dict(sys.modules, modules), patch.object(sys, 'argv', argv), patch(
                'runpy.run_path', return_value={'result': copy.deepcopy(BINDING)}):
            spec = importlib.util.spec_from_file_location('shield_reader_v4', HERE / 'read_crota_shield_v4.py')
            reader = importlib.util.module_from_spec(spec)
            spec.loader.exec_module(reader)
            try:
                reader.main()
            except RuntimeError as error:
                assert failure is not None, str(error)
                assert not output.exists() or not output.read_text()
                reason = str(error)
            else:
                assert failure is None
                result = json.loads(output.read_text())
                assert result['mapping'] == {'body_indices': [0, 5], 'shield_indices': [1, 6]}
                assert result['controller']['body_shield'] != result['controller_after']['body_shield']
                assert result['native_writes'] is False
                assert calls['final_process_guards'] == 1
                reason = 'qualified evolving read-only sample'
    return dict(case=failure or 'ordinary-fraction-evolution', passed=True, reason=reason, **calls)


if __name__ == '__main__':
    failures = [None, 'pending-authority', 'generation-change', 'late-scene-change',
                'late-process-change', 'late-damage-destination', 'late-damage-header']
    print(json.dumps(dict(native_access=False, write_api_available=False,
                          actual_extracted_contract=CONTRACT,
                          cases=[exercise(failure) for failure in failures]), indent=2))
