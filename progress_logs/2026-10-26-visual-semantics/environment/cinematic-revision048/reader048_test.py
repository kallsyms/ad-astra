"""Finite fake-memory Revision048 controls; never open a native process."""
import importlib.util
from pathlib import Path
import sys
import unittest
from unittest.mock import patch

HERE = Path(__file__).resolve().parent
TOOLS = str(Path.cwd() / 'tools')
sys.path.insert(0, TOOLS)
spec = importlib.util.spec_from_file_location('revision048_reader', HERE / 'reader048.py')
reader = importlib.util.module_from_spec(spec)
spec.loader.exec_module(reader)
OWNER = 0x00800001
PHYSICS = 0x67000000
CHARACTER = 0x2000000011F35EC8


class Memory:
    def __init__(self):
        self.bytes = {}

    def put(self, address, value, size=4):
        self.bytes.update({address+i: byte for i, byte in enumerate(value.to_bytes(size, 'big'))})

    def read(self, kind, address):
        size = {'read8': 1, 'read16': 2, 'read32': 4, 'read64': 8}[kind]
        return int.from_bytes(bytes(self.bytes.get(address+i, 0) for i in range(size)), 'big')

    def read_many(self, requests):
        return [self.read(kind, address) for kind, address in requests]

    def status(self):
        return {'status': 'running'}

    def query_string(self, name):
        return {'uuid': reader.UUID, 'id': 'NPUB31202', 'game-version': '01.24'}[name]


def fixture(stage='same', activation=123):
    phase, null, active, playing = {'baseline': (0, True, False, False), 'prepared': (2, True, False, False),
        'same': (2, True, False, True), 'changed': (3, True, True, True), 'cleanup': (4, True, False, False)}[stage]
    m = Memory()
    for address, value in reader.CODE.items():
        m.put(address, value)
    m.put(reader.POOL, 0x20000000)
    m.put(0x20000000, 0x21000000)

    def resource(handle, resolved):
        index = reader.bucket(handle)
        table = 0x21000000+index*64
        data = 0x30000000+index*0x10000
        for offset, value in ((0x10, data), (0x30, 64), (0x34, 0xFFFFFFFF)):
            m.put(table+offset, value)
        slot = data+(handle & 0x1FFF)*64
        m.put(slot+8, (slot-resolved) & 0xFFFFFFFF)

    for handle, address in ((0x812710DB, 0x40000000), (0x81271141, 0x41000000),
            (0x80AA9A07, 0x42000000), (0x2001, 0x43000000), (0x2002, 0x44000000),
            (0x2003, 0x45000000), (0x2004, 0x46000000), (0x2005, 0x47000000),
            (0x2006, 0x48000000), (0x2007, 0x49000000), (0x812844B8, 0x4A000000),
            (0x812710EA, 0x4B000000)):
        resource(handle, address)
    for root, size, offset, tag, schema in ((0x40000000, 755, 544, 0x812710DB, 0x80802286),
            (0x41000000, 5980, 5532, 0x81271141, 0x80802B63),
            (0x4A000000, 839, 636, 0x812844B8, 0x80802236),
            (0x4B000000, 942, 740, 0x812710EA, 0x8080071C)):
        m.put(root, size)
        m.put(root+offset, tag)
        m.put(root+offset+8, schema)
    m.put(0x40000000+544+0x44, 0x06545404)
    m.put(0x41000000+5532+0x30, 0x06545404)
    m.put(0x41000000+5532+0x34, 1, 1)
    for offset, value in ((0, 512), (8, 0x80800957), (0xC, 29), (0x10, 0x10)):
        m.put(0x42000000+offset, value)
    for offset, opd in reader.PAIRS.items():
        m.put(0x42000010+offset, opd)
    m.put(reader.CURRENT_MANAGER, 0x22000000)
    m.put(0x2200110C, 8)
    m.put(reader.FILM_MANAGER, 0x23000000)
    m.put(0x23001350, 1)
    for offset, value in ((0, 0x1106E4C3), (4, 0x01366890), (8, 38)):
        m.put(0x018C0090+offset, value)
    for i, value in enumerate((0x81271141, 5608, 0x80AA9A07, 0x2001, 0, 0x1106E4C3)):
        m.put(0x2300135C+4*i, value)
    for offset, value, size in ((0, 0x81271141, 4), (4, 5532, 4), (0x28, 0 if active else 0xFFFFFFFF, 4), (0x21, 255, 1)):
        m.put(0x43000000+offset, value, size)
    for offset, value, size in ((0, 0x812710DB, 4), (4, 544, 4), (0x104, 0x2003, 4),
            (0x108, activation, 4), (0x10C, phase, 4), (0x110, int(playing), 1),
            (0x114, 0x811C9DC5 if null else 0x368A1501, 4), (0x118, 255 if null else 33, 1),
            (0x11A, 65535 if null else 80, 2), (0x11C, 255, 1), (0x120, int(phase != 0), 4),
            (0x124, CHARACTER if phase != 0 else 0, 8), (0x1DC, int(active), 1)):
        m.put(0x44000000+offset, value, size)
    for offset, value in ((0, 0x368A1501), (4, 0x06000034), (12, 0x8080254D)):
        m.put(0x45000000+offset, value)
    for offset, value in ((0, 0x812844B8), (4, 636), (8, 0x8080295E),
            (0x14, 0x80802236), (0x1C, 0x2004), (0x104, 0x2005), (0x13C, 0x2004), (0x140, 0x180)):
        m.put(0x46000000+offset, value)
    m.put(0x46000180, CHARACTER, 8)
    for offset, value in ((0, 0x4786C0E0), (4, 0x0C000005), (8, 0x80802C30), (12, 0x808022A5)):
        m.put(0x47000000+offset, value)
    for address, value in ((0x01897C44, 0x01AB9D7C), (0x01AB9D7C, 0x013E7CF0),
            (0x013E7CF0+0x98, 0x01853EC8), (0x01853EC8, 0x002FBA10),
            (0x01B294F0, 0x62000000), (0x6200000C, 0x10000), (0x620000CC, 0x10000),
            (0x01A1D720, 0x63000000), (0x01A1D728, 0x60010000), (0x01A1D72C, 0x1B0),
            (0x01A1D730, 20), (0x63000008, 0x63000100), (0x63000108, 0x63000200),
            (0x63000200, 1), (0x60010050, 0x2004), (0x60010054, OWNER), (0x6001004C, 0x10000),
            (0x01A1D714, 0x64000000), (0x64000008, OWNER), (0x01B29450, 0x65000000),
            (0x65000004, 0x66000000), (0x66000644, 0x100000)):
        m.put(address, value)
    m.put(0x620000D4, 1, 1)
    m.put(0x60010018, CHARACTER, 8)
    for offset, value in ((0, 0x812710EA), (4, 740), (8, 0x8080069E), (0x104, 0x2007)):
        m.put(0x48000000+offset, value)
    for offset, value in ((0, 0x368A1501), (4, 0x21000050), (8, 0xFFFFFFFF), (12, 0x80800750), (0x3C, 0xFFFFFFFF)):
        m.put(0x49000000+offset, value)
    m.put(0x01A1DEC0, 1, 2)
    m.put(0x01917100, 0x100)
    m.put(0x01917108, 0x100)
    m.put(0x01917330, 0x24000000)
    for offset, value in ((4, 1), (8, 100), (12, 0), (16, 0x368A1501)):
        m.put(0x24000000+offset, value)
    m.put(0x24000000+0x510+28*80, 0x2006)
    sensors = [dict(key='368a1501', variant=6, index=52, resource_handle=0x2002,
        resource_address=0x44000000, sensor_address=0x45000000, auth_schema='8080254d', sense_schema=None,
        initial_pending=False, update_pending=False),
        dict(key='4786c0e0', variant=12, index=5, resource_handle=0x2004, resource_address=0x46000000,
        sensor_address=0x47000000, auth_schema='808022a5', sense_schema='80802c30', initial_pending=False, update_pending=False),
        dict(key='368a1501', variant=33, index=80, resource_handle=0x2006, resource_address=0x48000000,
        sensor_address=0x49000000, auth_schema='80800750', sense_schema=None, initial_pending=False, update_pending=False)]
    loaded = dict(sensors=sensors, activity_registry=1, registry_address=0x24000000)
    dependencies = dict(actor={'uuid': reader.UUID, 'address': 0x60000090, 'position': [1, 2, 3]},
        physics={'owner': OWNER, 'component': PHYSICS, 'body': 0x33000000},
        vitals={'player_index': 0, 'camera_mode': 4, 'health': 100})
    return m, loaded, dependencies


def qualify(memory, loaded, dependencies, stage='same', activation=123):
    phase, null, active, playing = {'baseline': (0, True, False, False), 'prepared': (2, True, False, False),
        'same': (2, True, False, True), 'changed': (3, True, True, True), 'cleanup': (4, True, False, False)}[stage]
    with patch.object(reader, 'process_identity', return_value=(123, 456)), patch.object(reader, 'catalog', return_value=loaded), \
            patch('rpcs3_assist_probe.player_snapshot', return_value=(dependencies['actor'], OWNER)), \
            patch('rpcs3_memory.physics_snapshot', return_value=dependencies['physics']), \
            patch('rpcs3_vitals.snapshot', return_value=dependencies['vitals']):
        return reader.qualify(memory, (123, 456), activation, phase=phase, team=-1, active=active,
            source_null=null, playing=playing, owner=OWNER, physics_component=PHYSICS)


class SourceGuards(unittest.TestCase):
    def test_expected_complete_stages(self):
        for stage in ('baseline', 'prepared', 'same', 'changed', 'cleanup'):
            with self.subTest(stage=stage):
                m, loaded, dependencies = fixture(stage)
                result = qualify(m, loaded, dependencies, stage)
                self.assertEqual(result['source_filter']['cache'][0], 0)
                self.assertEqual(result['living']['identity']['owner'], OWNER)
                self.assertEqual(result['predicate_busy'], stage == 'changed')

    def test_source_body_and_provider_refusals(self):
        for address, value, size in ((0x48000110, 1, 4), (0x48000000, 0x812710FA, 4),
                (0x24000000+0x510+28*80, 0xFFFFFFFF, 4), (0x01917330, 0, 4),
                (0x60010054, OWNER+1, 4), (0x66000644, 0xFFFFFFFF, 4), (0x620000D4, 0, 1),
                (0x44000114, 0x368A1501, 4), (0x41000000+5532+0x34, 0, 1),
                (0x46000000, 0x80C4E025, 4), (0x49000042, 1, 1)):
            with self.subTest(address=hex(address)):
                m, loaded, dependencies = fixture()
                m.put(address, value, size)
                with self.assertRaises(RuntimeError):
                    qualify(m, loaded, dependencies)

    def test_prewrite_physics_and_health_are_required(self):
        for key, field, value in (('physics', 'owner', OWNER+1), ('vitals', 'health', 0)):
            m, loaded, dependencies = fixture()
            dependencies[key][field] = value
            with self.assertRaises(RuntimeError):
                qualify(m, loaded, dependencies)

    def test_late_body_and_source_drift_refuse(self):
        for address, value in ((0x66000644, 0xFFFFFFFF), (0x48000110, 1), (0x60010054, OWNER+1)):
            m, loaded, dependencies = fixture()
            original = m.read_many
            full_reads = 0
            def changing(requests):
                nonlocal full_reads
                if len(requests) == 0xD4//4 and requests[0] == ('read32', 0x44000108):
                    full_reads += 1
                    if full_reads == 2:
                        m.put(address, value)
                return original(requests)
            m.read_many = changing
            with self.assertRaises(RuntimeError):
                qualify(m, loaded, dependencies)


if __name__ == '__main__':
    unittest.main(verbosity=2)
