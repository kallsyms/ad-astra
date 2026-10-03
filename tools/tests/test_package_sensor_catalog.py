import copy
from pathlib import Path
import struct
import sys
import tempfile
import unittest

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
import package_sensor_catalog as catalog


def put(blob, offset, value):
    struct.pack_into('>I', blob, offset, value & 0xffffffff)


def fixture():
    """Synthetic object: a phase, a trigger, and one placed configuration."""
    blob = bytearray(320)
    put(blob, 0, len(blob))
    put(blob, 8, 0x12345678)
    for field, header, count, cls in [(0x10, 0x40, 2, 0x808007d3),
                                     (0x1c, 0x70, 1, 0x808005e9),
                                     (0x90, 0xb0, 1, 0x80804222)]:
        put(blob, field, count)
        put(blob, field + 4, header - field - 4)
        put(blob, header - 4, 0x80800184)
        put(blob, header, count)
        put(blob, header + 4, cls)
    for offset, family, target, name in [(0x50, 60, 0xd0, b'phase_test'),
                                       (0x58, 29, 0xe0, b'trigger_test')]:
        put(blob, offset, family << 24)
        put(blob, offset + 4, target - offset - 4)
        blob[target:target + len(name)] = name
    put(blob, 0x80, -1)
    put(blob, 0x84, int(catalog.fnv1('phase_test'), 16))
    put(blob, 0x8c, 0xffffffff)
    put(blob, 0xc0, 0x80cb0002)
    desc = bytearray(64)
    for offset, value in {0: 0x80cb0002, 4: 0x40, 8: 0x80800111,
                          36: 0x12345678, 40: (29 << 24) | 1, 44: -1,
                          56: 0xffffffff, 60: 0x80800463}.items():
        put(desc, offset, value)
    return bytes(blob), bytes(desc)


def tags():
    obj, desc = fixture()
    return {0x80cb0001: (catalog.OBJECT_CLASS, obj, 'object.bin'),
            0x80cb0002: (catalog.CONFIG_CLASS, desc, 'config.bin')}


class PackageSensorCatalogTests(unittest.TestCase):
    def test_scenario_entries_and_resource_groups_preserve_state_identity(self):
        def arr(blob, field, header, cls, count=1):
            put(blob, field, count)
            put(blob, field+4, header-field-4)
            put(blob, header-4, 0x80800184)
            put(blob, header, count)
            put(blob, header+4, cls)
        scenario = bytearray(256)
        put(scenario, 0, len(scenario))
        put(scenario, 0x28, 224-0x28)
        scenario[224:233] = b'scenario\0'
        arr(scenario, 0x34, 0x50, 0x8080060c)
        put(scenario, 0x60, 0x11223344)
        arr(scenario, 0x64, 0x80, 0x808006a8)
        put(scenario, 0x94, 0x55667788)
        put(scenario, 0xc4, 0x80cb0005)
        self.assertEqual(catalog.parse_scenario(scenario), dict(name='scenario', states=[
            dict(bubble_hash='11223344', state_index=0, public=False, state_hash='55667788', entry_tag='80cb0005')]))
        resources = bytearray(96)
        put(resources, 0, len(resources))
        arr(resources, 4, 0x28, 0x808040d3)
        put(resources, 0x38, 0x80cb0001)
        arr(resources, 20, 0x40, 0x808040d3)
        put(resources, 0x50, 0x80cb0001)
        entry = bytearray(40)
        for off, value in [(0,40),(4,20),(8,0xaabbccdd),(12,3),(16,0x80cb0006)]:
            put(entry, off, value)
        entry[24:30] = b'scene\0'
        source = tags()
        source[0x80cb0005] = catalog.SCENE_ENTRY_CLASS, entry, 'entry'
        source[0x80cb0006] = 0, resources, 'resources'
        scene = catalog.scene_objects(source, 0x80cb0005)
        self.assertEqual(scene['objects'], ['80cb0001'])
        self.assertEqual(scene['object_groups'], [['80cb0001'], [], ['80cb0001']])
        self.assertEqual(scene['map_bubble'], 3)
        for parser, blob, field, value in [
            (catalog.parse_scenario, scenario, 0x84, 0x8080060c),
            (catalog.parse_resource_list, resources, 0x2c, 0x808006a8),
            (catalog.parse_scene_entry, entry, 4, 9999),
        ]:
            bad = bytearray(blob)
            put(bad, field, value)
            with self.assertRaises(ValueError):
                parser(bad)
        for parser, blob in [(catalog.parse_scenario,scenario),
                             (catalog.parse_resource_list,resources),
                             (catalog.parse_scene_entry,entry)]:
            with self.assertRaises(ValueError):
                parser(blob[:-1])

    def test_header_padding_is_not_a_slot_and_phase_name_is_resolved(self):
        obj = catalog.parse_object(fixture()[0])
        self.assertEqual([(s['index'], s['variant'], s['name']) for s in obj['slots']],
                         [(0, 60, 'phase_test'), (1, 29, 'trigger_test')])
        self.assertEqual(obj['placements'][0]['phase_names'], ['phase_test'])
        self.assertEqual(obj['placements'][0]['map_bubble'], -1)

    def test_fnv1_is_not_fnv1a(self):
        self.assertEqual(catalog.fnv1(''), '811c9dc5')
        self.assertEqual(catalog.fnv1('cosmo_m0_phase01_breach'), '36d0e115')
        self.assertEqual(catalog.fnv1('cosmo_m0_phase03_hangar'), '420d62e9')

    def test_bad_array_count_pointer_padding_and_extent_are_rejected(self):
        for field, value in [(0x10, 32769), (0x14, -1000), (0x48, 1),
                             (0x10, 2 + 100), (0x44, 0)]:
            with self.subTest(field=field, value=value):
                blob = bytearray(fixture()[0])
                put(blob, field, value)
                with self.assertRaises(ValueError):
                    catalog.parse_object(blob)
        blob = bytearray(fixture()[0])
        put(blob, 0x10, 100)
        put(blob, 0x40, 100)
        with self.assertRaisesRegex(ValueError, 'exceeds tag'):
            catalog.parse_object(blob)

    def test_bad_names_size_and_family_are_rejected(self):
        for field, value in [(0, 1), (0x54, 9999), (0x50, 0x3c000001)]:
            blob = bytearray(fixture()[0])
            put(blob, field, value)
            with self.assertRaises(ValueError):
                catalog.parse_object(blob)
        blob = bytearray(fixture()[0])
        blob[0xe0:] = b'x' * (len(blob) - 0xe0)
        with self.assertRaisesRegex(ValueError, 'unterminated'):
            catalog.parse_object(blob)

    def test_descriptor_prefix_variants_and_relocation_false_positives(self):
        _, original = fixture()
        identity = {('12345678', 29, 1)}
        for prefix in (0x3c, 0x40):
            desc = bytearray(original)
            put(desc, 4, prefix)
            rows = catalog.descriptors(desc, 0x80cb0002, identity)
            self.assertEqual(len(rows), 1)
            self.assertIsNone(rows[0]['sense_schema'])
            self.assertEqual(rows[0]['auth_schema'], '80800463')
        for field, value in [(0, 0x80cb0003), (4, 0x44), (8, 123), (36, 0),
                             (40, 0x1d010001), (40, 0x1d000002), (60, 3)]:
            desc = bytearray(original)
            put(desc, field, value)
            self.assertEqual(catalog.descriptors(desc, 0x80cb0002, identity), [])

    def test_direct_binding_and_provenance(self):
        result = catalog.build_catalog(tags(), {0x80cb0001})
        self.assertEqual(result['summary']['declared_slots'], 2)
        self.assertEqual(result['summary']['descriptors'], 1)
        binding = result['objects'][0]['placements'][0]['bindings'][0]
        self.assertEqual(binding['placed_tag'], '80cb0002')
        self.assertEqual(len(result['sources']['80cb0002']['sha256']), 64)
        self.assertEqual(result['missing_tags'], [])

    def test_indirect_binding_and_separate_entity_placements(self):
        source = tags()
        blob = bytearray(source[0x80cb0001][1])
        put(blob, 0xc0, 0x80cb0003)
        put(blob, 0x8c, 0x80cb0004)
        source[0x80cb0001] = catalog.OBJECT_CLASS, bytes(blob), 'object.bin'
        root = bytearray(48)
        put(root, 0, 48)
        put(root, 12, 0x80cb0002)
        source[0x80cb0003] = catalog.INDIRECT_CLASS, bytes(root), 'root.bin'
        result = catalog.build_catalog(source, set())
        placement = result['objects'][0]['placements'][0]
        self.assertEqual(len(placement['bindings']), 1)
        self.assertFalse(placement['entity_placements_decoded'])
        self.assertEqual(placement['entity_placement_tag'], '80cb0004')
        self.assertEqual(result['missing_tags'], [])
        source[0x80cb0003] = catalog.INDIRECT_CLASS, b'\0' * 16, 'other-root.bin'
        result = catalog.build_catalog(source, set())
        self.assertEqual(result['objects'][0]['placements'][0]['unsupported_tags'], ['80cb0003'])

    def test_missing_and_unsupported_resources_are_reported(self):
        source = tags()
        del source[0x80cb0002]
        self.assertEqual(catalog.build_catalog(source, set())['missing_tags'], ['80cb0002'])
        source[0x80cb0002] = 0x80809999, b'', 'unknown.bin'
        result = catalog.build_catalog(source, set())
        self.assertEqual(result['objects'][0]['placements'][0]['unsupported_tags'], ['80cb0002'])
        with self.assertRaises(ValueError):
            catalog.build_catalog(source, {0x80cb9999})

    def test_live_comparison_does_not_hide_ambiguity_or_missing_coverage(self):
        result = catalog.build_catalog(tags(), set())
        sensor = dict(key='12345678', variant=29, index=1,
                      sense_schema=None, auth_schema='80800463')
        live = dict(sensors=[sensor])
        def status():
            return catalog.compare_live(result, live)['sensors'][0]['status']
        self.assertEqual(status(), 'matched')
        result['descriptors'][0]['auth_schema'] = '80809999'
        self.assertEqual(status(), 'schema_mismatch')
        other = copy.deepcopy(result['descriptors'][0])
        other['auth_schema'] = '80800463'
        result['descriptors'].append(other)
        self.assertEqual(status(), 'ambiguous_schema')
        result['descriptors'] = []
        self.assertEqual(status(), 'missing_descriptor')
        sensor['key'] = 'ffffffff'
        self.assertEqual(status(), 'out_of_scope')

    def test_same_registry_key_objects_are_kept_separate(self):
        source = tags()
        source[0x80cb0004] = source[0x80cb0001]
        result = catalog.build_catalog(source, set())
        self.assertEqual([o['tag'] for o in result['objects']], ['80cb0001', '80cb0004'])

    def test_combatant_implicit_squad_requires_declared_reference(self):
        blob = bytearray(fixture()[1]) + bytearray(12)
        put(blob, 40, (2 << 24) | 1)
        put(blob, 68, 0x12345678)
        put(blob, 72, (1 << 24) | 2)
        actor = ('12345678', 2, 1)
        squad = ('12345678', 1, 2)
        rows = catalog.descriptors(blob, 0x80cb0002, {actor, squad})
        self.assertEqual(len(rows), 2)
        self.assertEqual(rows[1]['source'], 'combatant_squad_reference')
        self.assertEqual(rows[1]['auth_schema'], '8080071e')
        self.assertEqual(len(catalog.descriptors(blob, 0x80cb0002, {actor})), 1)
        put(blob, 72, 0x01010002)
        self.assertEqual(len(catalog.descriptors(blob, 0x80cb0002, {actor, squad})), 1)

    def test_roster_uses_placements_and_rejects_conflicting_schemas(self):
        result = catalog.build_catalog(tags(), set())
        rows = catalog.scene_roster(result, ['80cb0001'], 3)
        self.assertEqual([(r['variant'], r['index']) for r in rows], [(29, 1)])
        scoped = catalog.scene_roster(result, ['80cb0001'], 3,
                                      [['80cb0001'], [], ['80cb0001']])
        self.assertEqual(scoped[0]['resource_groups'], [0, 2])
        self.assertNotIn('resource_groups', rows[0])
        placement = result['objects'][0]['placements'][0]
        placement['bindings'].append(dict(placement['bindings'][0]))
        self.assertEqual(len(catalog.scene_roster(result, ['80cb0001'])), 1)
        placement['bindings'][-1]['auth_schema'] = '80809999'
        with self.assertRaisesRegex(ValueError, 'conflicting'):
            catalog.scene_roster(result, ['80cb0001'])
        placement['map_bubble'] = 4
        self.assertEqual(catalog.scene_roster(result, ['80cb0001'], 3), [])

    def test_conflicting_tag_revisions_are_rejected(self):
        with tempfile.TemporaryDirectory() as tmp:
            directory = Path(tmp)
            (directory / '80CB0001_ref-8080076E_one.bin').write_bytes(b'a')
            (directory / '80cb0001_ref-8080076e_two.bin').write_bytes(b'b')
            with self.assertRaisesRegex(ValueError, 'conflicting revisions'):
                catalog.load_tags(directory)


if __name__ == '__main__':
    unittest.main()
