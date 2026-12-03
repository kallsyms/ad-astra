#!/usr/bin/env python3
"""Offline controls for the native read-only meter projection."""

import struct
import unittest

from damage_observe import decode_meters


class DamageObservationTests(unittest.TestCase):
    def test_two_meter_target_has_independent_current_and_secondary_values(self):
        scale0, scale1 = struct.unpack('<ff', struct.pack('<ff', 0.99, 0.01))
        definition = dict(meters=[dict(flags=0, scale=scale0), dict(flags=0, scale=scale1)])
        current = struct.pack('<ff', 1, 0.25)
        secondary = bytearray(80)
        struct.pack_into('<f', secondary, 40 + 0x24, 0.5)
        values = decode_meters(definition, current, secondary, 100, 0, 0)
        self.assertEqual([row['current_unmodified_value'] for row in values], [99, 0.25])
        self.assertEqual([row['secondary_unmodified_value'] for row in values], [0, 0.5])

    def test_player_flags_choose_actual_stat_values(self):
        definition = dict(meters=[dict(flags=5, scale=1), dict(flags=3, scale=1)])
        values = decode_meters(definition, struct.pack('<ff', 0.5, 0.25), bytes(80),
                               100, 65, 85)
        self.assertEqual([row['current_unmodified_value'] for row in values], [32.5, 21.25])

    def test_invalid_native_values_refuse_projection(self):
        definition = dict(meters=[dict(flags=0, scale=1)])
        for value in (float('nan'), float('inf')):
            with self.assertRaises(ValueError):
                decode_meters(definition, struct.pack('<f', value), bytes(40), 100, 0, 0)
        with self.assertRaises(struct.error):
            decode_meters(definition, b'', bytes(40), 100, 0, 0)


if __name__ == '__main__':
    unittest.main()
