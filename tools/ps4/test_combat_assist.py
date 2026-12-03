"""Exercise the supervisor's native recharge and respawn boundaries offline."""

import struct
import unittest
from unittest.mock import patch

import combat_assist
from player_position import NoLiveBody
from test_assists import ReferenceSuperMemory


class SuperWatchTests(unittest.TestCase):
    def setUp(self):
        self.memory = ReferenceSuperMemory()
        self.memory.identity.update(definition=0x80A7E2AC, view=0x15D0)
        self.events = []
        self.watch = combat_assist.SuperWatch()

    def sample(self, energy, published, used=1):
        struct.pack_into('<I', self.memory.data, 0x1F8, used)
        struct.pack_into('<f', self.memory.data, 0x1FC, energy)
        struct.pack_into('<f', self.memory.data, 0xBEC, published)

    def record(self, status, **fields):
        self.events.append((status, fields))

    def poll(self):
        self.watch.poll(self.memory, dict(self.memory.player_state),
                        self.memory.identity, self.record)

    def test_two_real_spends_get_one_refill_each_after_recharge(self):
        self.sample(1., 1., used=0)
        self.poll()
        for cycle in range(2):
            for energy, published in ((.99, .99), (.5, .5), (0., -.00095624),
                                      (0., 0.), (.01, .01), (.011, .011),
                                      (.012, .012), (.012, .012), (.013, .013),
                                      (.014, .014)):
                self.sample(energy, published)
                self.poll()
            self.assertEqual(len(self.memory.writes), cycle)
            self.sample(.015, .015)
            self.poll()
            self.assertEqual(len(self.memory.writes), cycle + 1)
            self.poll()
            self.assertEqual(len(self.memory.writes), cycle + 1)
            self.sample(1., 1.000001, used=0)
            self.poll()
        self.assertEqual(self.memory.writes, [(0x1FC, struct.pack('<f', .9999))] * 2)
        self.assertEqual([fields['source'] for kind, fields in self.events if kind == 'super_ready'],
                         ['native', 'refill', 'refill'])
        self.assertEqual(sum(kind == 'super_spent' for kind, _ in self.events), 2)

    def test_stalled_native_readiness_cannot_repeat_a_write(self):
        with patch.object(combat_assist.time, 'monotonic', return_value=0) as clock:
            for energy in (.01, .02, .03, .04):
                self.sample(energy, energy)
                self.poll()
            clock.return_value = 5.01
            with self.assertRaisesRegex(ValueError, 'no retry'):
                self.poll()
        self.assertEqual(len(self.memory.writes), 1)


class LifeWatchTests(unittest.TestCase):
    def test_no_body_and_retired_body_yield_to_a_freshly_qualified_life(self):
        first = dict(pid=9, start_ticks=10, body=0x123, owner=0x456)
        second = dict(first, body=0x321, owner=0x654)
        memory = unittest.mock.Mock()
        memory.player.side_effect = [first, NoLiveBody('no body'), first, second]
        memory.owned_components.side_effect = [[{'handle': 0xA0}], [{'handle': 0xA1}]]
        events = []
        heals = []

        def record(status, **fields):
            events.append((status, fields))

        def discover(_memory, player, components):
            return player, components[0]

        def inspect(_memory, player, component):
            if player == first and heals:
                raise NoLiveBody('no body')
            return player, component

        def refresh(_memory, player, component, observed, _record):
            self.assertEqual(observed, (player, component))
            heals.append((player['body'], component['handle']))

        with (patch.object(combat_assist, 'check_image') as image,
              patch.object(combat_assist.vitality_refresh, 'discover', side_effect=discover),
              patch.object(combat_assist.vitality_refresh, 'inspect', side_effect=inspect),
              patch.object(combat_assist.vitality_refresh, 'refresh', side_effect=refresh),
              patch.object(combat_assist.time, 'sleep')):
            combat_assist.supervise(memory, first['body'], None, {'build': 56578}, 20,
                                    record, lambda: len(heals) == 2)
        self.assertEqual(image.call_count, 2)
        self.assertEqual(heals, [(0x123, 0xA0), (0x321, 0xA1)])
        self.assertEqual([status for status, _ in events],
                         ['life_qualified', 'life_retired', 'life_qualified', 'stopped'])


if __name__ == '__main__':
    unittest.main()
