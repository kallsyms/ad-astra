import copy
import sys
import unittest
from pathlib import Path

TOOLS = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(TOOLS))
from rpcs3_guardian_arrival import arrival_events
from rpcs3_guardian_complete import scale_route_movement


class GuardianArrivalTests(unittest.TestCase):
    def test_hardware_movies_and_automatic_selections(self):
        trace = TOOLS.parent/'captures/ps3/analysis/guardian-intro/reassembled-city-arrival.jsonl'
        value = arrival_events(trace)
        self.assertEqual(value['city_selection']['frame'], 3486)
        self.assertEqual(value['tower_selection']['frame'], 3755)
        self.assertEqual(set(value['movies']), {'0', '1'})
        for movie in value['movies'].values():
            self.assertEqual(set(movie), {'2120', '1393', '734'})
            self.assertLess(movie['2120']['time'], movie['734']['time'])
        # This extract stops before Tower admission. Selection is not loading.
        self.assertIsNone(value['tower_current'])
        self.assertEqual(value['tower_last_client'], 0)

    def test_slow_movement_preserves_bounded_controls(self):
        # Exercise the scaling contract independently of measured routes, whose
        # longer hops may legitimately exhaust the four-action safety budget.
        original = {'hops': [dict(
            id='walk', position=[1, 2, 3], expect_signal='example',
            actions=[
                dict(kind='face', control='right', x=1, y=0, seconds=4),
                dict(kind='stick', control='left', x=0, y=-1, seconds=4),
                dict(kind='press', control='cross', x=0, y=0, seconds=0.2),
            ])]}
        before = copy.deepcopy(original)
        scaled = scale_route_movement(original, 1.5)
        for old, new in zip(original['hops'], scaled['hops']):
            self.assertLessEqual(len(new['actions']), 4)
            self.assertEqual(old['position'], new['position'])
            self.assertEqual(old.get('expect_signal'), new.get('expect_signal'))
            old_walk = sum(a['seconds'] for a in old['actions'] if a['kind'] == 'stick' and a['control'] == 'left')
            new_walk = sum(a['seconds'] for a in new['actions'] if a['kind'] == 'stick' and a['control'] == 'left')
            self.assertAlmostEqual(new_walk, 1.5*old_walk)
            for a in new['actions']:
                if a['kind'] == 'stick':
                    self.assertLessEqual(a['seconds'], 4)
            self.assertEqual([a for a in old['actions'] if not (a['kind']=='stick' and a['control']=='left')],
                             [a for a in new['actions'] if not (a['kind']=='stick' and a['control']=='left')])
        self.assertEqual(original, before)
        single = {'hops': [dict(id='walk', actions=[dict(kind='stick', control='left', x=0, y=-1, seconds=4)])]}
        self.assertEqual([a['seconds'] for a in scale_route_movement(single,2)['hops'][0]['actions']], [4,4])

    def test_movement_scale_rejects_overfull_hop_without_mutation(self):
        route = {'hops': [dict(id='tunnel', actions=[
            dict(kind='face', control='right', x=0, y=1, seconds=4),
            dict(kind='stick', control='left', x=0, y=-1, seconds=4),
            dict(kind='stick', control='left', x=0, y=-1, seconds=4),
        ])]}
        before = copy.deepcopy(route)
        with self.assertRaisesRegex(ValueError, 'four actions at tunnel'):
            scale_route_movement(route, 1.5)
        self.assertEqual(route, before)

    def test_movement_scale_rejects_unsafe_values(self):
        for factor in (0, -1, 2.1, float('nan'), float('inf')):
            with self.assertRaises(ValueError):
                scale_route_movement({'hops': []}, factor)


if __name__ == '__main__':
    unittest.main()
