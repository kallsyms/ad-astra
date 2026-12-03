#!/usr/bin/env python3
"""Offline checks of the owned shadPS4 pad report projection."""

import io
import json
import unittest
from unittest.mock import Mock, call, patch

from pad_observe import Controller, watch


class PadObservationTests(unittest.TestCase):
    def test_sample_projects_buttons_and_axes_from_a_settled_report(self):
        controller = Controller.__new__(Controller)
        controller.memory = Mock()
        controller.base = 0x200000
        controller.memory.u32.return_value = 0
        neutral = (0, 2000, 128, 128, 128, 128, 0, 0)
        changed = (0x8200, 2001, 128, 0, 128, 128, 0, 255)
        controller.memory.read.side_effect = [
            neutral, (1,), changed,
            changed, (1,), changed,
        ]
        report_time, state = controller.sample(0x300000)
        self.assertEqual(controller.memory.read.call_args_list[:3], [
            call(0x3000B8, 'I4xQ6i'), call(0x300120, 'B'), call(0x3000B8, 'I4xQ6i'),
        ])
        self.assertEqual(report_time, 2001)
        self.assertEqual(state, dict(buttons='00008200', left=[128, 0], right=[128, 128],
                                     triggers=[0, 255], intercepted=False))

    def test_watch_emits_digital_changes_without_logging_every_timestamp(self):
        stream = io.StringIO()
        memory = Mock()
        memory.pid = 25
        memory.player.return_value = dict(body=0x123)
        neutral = dict(buttons='00000000', left=[128, 128], right=[128, 128],
                       triggers=[0, 0], intercepted=False)
        cross = dict(neutral, buttons='00004000')
        with (patch('pad_observe.Controller') as constructor,
              patch('pad_observe.time.monotonic', side_effect=[0, 0.02, 0.04, 0.06]),
              patch('pad_observe.time.sleep')):
            controller = constructor.return_value
            controller.open_pad.return_value = (2, 0, 0x300000)
            controller.sample.side_effect = [(2000, neutral), (2019, neutral), (2039, cross)]
            watch(memory, 0.05, stream)
        start, first, second, complete = map(json.loads, stream.getvalue().splitlines())
        self.assertEqual(start['body'], '00000123')
        self.assertEqual((first['buttons'], first['report_time_us']), ('00000000', 2000))
        self.assertEqual((second['buttons'], second['report_time_us']), ('00004000', 2039))
        self.assertEqual((complete['samples'], complete['report_advances']), (3, 2))
        self.assertEqual((complete['first_report_time_us'], complete['last_report_time_us']),
                         (2000, 2039))
        memory.guard_player.assert_called_once_with(dict(body=0x123))


if __name__ == '__main__':
    unittest.main()
