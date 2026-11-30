import copy
import gzip
import hashlib
import json
from pathlib import Path
import sys
import unittest

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
import package_sensor_catalog as catalog


def catalogs():
    def sensor(key, family, index, groups):
        return dict(key=key, variant=family, index=index, name='controller',
                    global_placement=True, resource_groups=groups,
                    auth_schema='80800463', sense_schema=None)
    scene = dict(state_hash='12345678', state_index=0, public=True,
                 map_bubble=2, entry_tag='80cb0001', sensors=[
                     sensor('11111111', 29, 1, [0]),
                     sensor('22222222', 29, 2, [0]),
                     sensor('33333333', 1, 3, [1])])
    complete = dict(format_version=1, scenario=dict(
        tag='80cb0000', name='scenario', scenes=[scene]))
    selected = copy.deepcopy(complete)
    selected['scenario']['scenes'][0]['sensors'] = copy.deepcopy(scene['sensors'][:1])
    return selected, complete


class PrimaryDependencyTests(unittest.TestCase):
    def test_primary_dependencies_survive_registry_selection_without_world_actors(self):
        selected, complete = catalogs()
        original = copy.deepcopy(selected)
        result = catalog.retain_primary_dependencies(selected, complete)
        self.assertEqual(selected, original)
        self.assertEqual([d['key'] for d in result['scenario']['scenes'][0]['sensors']],
                         ['11111111', '22222222'])
        self.assertEqual(catalog.retain_primary_dependencies(result, complete), result)

    def test_existing_selected_world_binding_is_preserved(self):
        selected, complete = catalogs()
        world = copy.deepcopy(complete['scenario']['scenes'][0]['sensors'][2])
        selected['scenario']['scenes'][0]['sensors'].append(world)
        result = catalog.retain_primary_dependencies(selected, complete)
        self.assertIn(world, result['scenario']['scenes'][0]['sensors'])

    def test_changed_ambiguous_and_foreign_bindings_fail_closed(self):
        for mutation in ('scenario', 'map', 'unknown_state', 'duplicate_state',
                         'duplicate_selected', 'duplicate_authored', 'schema', 'scope'):
            with self.subTest(mutation=mutation):
                selected, complete = catalogs()
                scene = selected['scenario']['scenes'][0]
                source = complete['scenario']['scenes'][0]
                if mutation == 'scenario':
                    selected['scenario']['tag'] = '80cb0002'
                elif mutation == 'map':
                    scene['map_bubble'] = 3
                elif mutation == 'unknown_state':
                    scene['state_hash'] = 'ffffffff'
                elif mutation == 'duplicate_state':
                    selected['scenario']['scenes'].append(copy.deepcopy(scene))
                elif mutation == 'duplicate_selected':
                    scene['sensors'].append(copy.deepcopy(scene['sensors'][0]))
                elif mutation == 'duplicate_authored':
                    source['sensors'].append(copy.deepcopy(source['sensors'][0]))
                elif mutation == 'schema':
                    scene['sensors'][0]['auth_schema'] = '808029a1'
                else:
                    source['sensors'][1]['resource_groups'] = []
                with self.assertRaises(ValueError):
                    catalog.retain_primary_dependencies(selected, complete)

    def test_retained_native_dependencies_and_all29_slices_match_package_fixture(self):
        root = Path(__file__).resolve().parents[2]
        path = root / 'testdata/research/ps3/analysis/20261010-cerberus-dependencies/declared-primary-dependencies.json'
        raw = path.read_bytes()
        self.assertEqual(hashlib.sha256(raw).hexdigest(),
                         '513d41ca00588eb35247c73fbd39688ad1919911e0dd9d10420fb81a2d1323e0')
        fixture = json.loads(raw)
        with gzip.open(root / 'v2/internal/bap/content/cerberus-vae-iii_sensor_catalog.json.gz', 'rt', encoding='utf-8') as f:
            normalized = json.load(f)
        identity = lambda d: f"{d['key']}:{d['variant']}:{d['index']}"
        dependencies = {identity(d['definition']): d['definition'] for d in fixture['dependencies']}
        self.assertEqual(len(dependencies), 23)
        self.assertEqual(len(normalized['scenario']['scenes']), 29)
        for scene, expected in zip(normalized['scenario']['scenes'], fixture['scenes']):
            self.assertEqual((scene['map_bubble'], scene['state_hash']),
                             (expected['map_bubble'], expected['state_hash']))
            self.assertEqual({identity(d): d for d in scene['sensors'] if identity(d) in dependencies}, dependencies)
            unchanged = sorted((d for d in scene['sensors'] if identity(d) not in dependencies), key=identity)
            canonical = json.dumps(unchanged, sort_keys=True, separators=(',', ':')).encode()
            self.assertEqual(hashlib.sha256(canonical).hexdigest(), expected['unchanged_definitions_sha256'])
            self.assertEqual(sum(0 in d['resource_groups'] for d in scene['sensors']), expected['declared_primary_count'])
        package = {r['tag']: bytes.fromhex(r['raw_hex']) for r in fixture['raw_package']}
        self.assertEqual(catalog.parse_scene_entry(package['80d00100'])['resource_list'], '80d0810b')
        self.assertIn('80d0bdb0', catalog.parse_resource_list(package['80d0810b'])[0])
        slots = catalog.parse_object(package['80d0bdb0'])['slots']
        self.assertTrue(set(dependencies).issubset({identity(d) for d in slots}))


if __name__ == '__main__':
    unittest.main()
