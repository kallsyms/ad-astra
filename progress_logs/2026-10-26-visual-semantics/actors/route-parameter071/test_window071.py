"""Execute the actual prearmed window with finite transport/native substitutes."""
import copy
import json
from pathlib import Path
import sys
import tempfile
import time
import unittest
from unittest.mock import patch

import run071 as window


class World:
    def __init__(self, root, ram, *, pending_once=False, recycled_body=False):
        self.root, self.ram = root, ram
        self.generation, self.index, self.mode = 0, 0, 'present'
        self.labels = []
        self.pending_once, self.recycled_body = pending_once, recycled_body
        self.pending_raised = False

    def sample(self, config, label, index, generation, mode, *, player_only=False):
        if player_only:
            actor = None
        else:
            if self.pending_once and self.generation == 3 and not self.pending_raised:
                self.pending_raised = True
                raise RuntimeError('native qualifier refused: native route transform is still pending')
            if (generation, index, mode) != (self.generation, self.index, self.mode):
                raise AssertionError('window observed the wrong committed lifetime')
            body = 1 if self.recycled_body else self.generation
            actor = dict(pair=[1, 0, 0], controller=0x61001000, sensor_handle=10, sensor=0x62000000,
                         authority_address=0x64000000, generation=generation, parameter_index=index,
                         mode=mode, applicability={'qualified': True}, actor_handle=0xFFFFFFFF)
            if mode == 'present':
                actor.update(actor_handle=100 + body, actor=0x66000000 + body * 0x28E0,
                             entity_owner=200 + body, unit_handle=300 + body, unit=0x62500000 + body * 4096,
                             root={'chain': [{'owner': 200 + body}], 'position': [500, -450, 10]})
        return dict(qualified=True, process=[55, 1000], character='owned', current=144,
                    finished_unix=time.time(), player_only=player_only,
                    applicability={'qualified': True}, registry={'context_handle': 17}, table={'values': [0, 4]},
                    player={'position': [537, -425, 3], 'angles': [0, 0]}, actuator=actor)

    def send(self, config, label, native):
        self.labels.append(label)
        if label in ('inspect', 'capture'):
            return {'session_id': 'owned'}
        self.generation += 1
        if label == 'setup':
            self.mode = 'present'
        elif label in ('retire-A', 'retire-B', 'stop'):
            if native['actuator']['mode'] != 'present':
                raise AssertionError('retirement did not use the owned live body')
            self.mode = 'absent'
        elif label in ('create-A', 'create-B'):
            if native['actuator']['mode'] != 'absent' or native['actuator']['actor_handle'] != 0xFFFFFFFF:
                raise AssertionError('fresh create was issued before native absence')
            self.mode, self.index = 'present', 0 if label == 'create-A' else 1
        return {'committed': {'actor': {'Generation': self.generation,
                                        'Route': {'Operation': self.index}}}}

    def run(self, argv, **kwargs):
        if 'screenshot' in argv:
            name = Path(argv[argv.index('screenshot') + 1]).name
            (self.ram / 'observations' / name).write_bytes(b'original-frame-placeholder')
        return type('Completed', (), {'returncode': 0})()


class Controls(unittest.TestCase):
    def execute(self, *, pending_once=False, recycled_body=False):
        with tempfile.TemporaryDirectory() as directory:
            root, ram = Path(directory) / 'root', Path(directory) / 'ram'
            (root / 'evidence').mkdir(parents=True)
            (ram / 'observations').mkdir(parents=True)
            (root / 'evidence/config071.json').write_text(json.dumps(dict(process=[55, 1000], character='owned')))
            (root / 'evidence/input-feedback071.json').write_text(json.dumps(dict(
                both_categories_observed=True, combined_advanced=True, finished_unix=time.time())))
            original = root / 'original.png'
            original.write_bytes(b'prearmed-view')
            world = World(root, ram, pending_once=pending_once, recycled_body=recycled_body)
            with patch.object(window, 'ROOT', root), patch.object(window, 'RAM', ram), \
                 patch.object(window, 'sample', world.sample), patch.object(window.request071, 'send', world.send), \
                 patch.object(window.subprocess, 'run', world.run), \
                 patch.object(window.subprocess, 'check_output', return_value='9000'), \
                 patch.object(window.time, 'sleep'), \
                 patch.object(sys, 'argv', ['run071.py', '--original-image', str(original)]):
                if recycled_body:
                    with self.assertRaisesRegex(RuntimeError, 'distinct full actor/body generation'):
                        window.main()
                else:
                    window.main()
                first_labels = list(world.labels)
                with self.assertRaises(FileExistsError):
                    window.main()
                self.assertEqual(world.labels, first_labels)
            return copy.deepcopy(world.labels), json.loads((root / 'evidence/window071.json').read_text())

    def test_actual_window_runs_matched_new_bodies_without_endpoint_gate(self):
        labels, result = self.execute()
        self.assertEqual(labels, ['inspect', 'capture', 'setup', 'retire-A', 'create-A',
                                  'retire-B', 'create-B', 'stop'])
        self.assertEqual([row['label'] for row in result['frames']], ['A-early', 'A-held', 'B-early', 'B-held'])
        self.assertEqual(result['stopped_native']['actuator']['mode'], 'absent')
        self.assertIn('matched fresh', result['status'])

    def test_pending_native_poll_does_not_repeat_the_field(self):
        labels, result = self.execute(pending_once=True)
        self.assertEqual(labels.count('create-A'), 1)
        self.assertTrue(any(not row['qualified'] and 'still pending' in row['error'] for row in result['samples']))
        self.assertIn('matched fresh', result['status'])

    def test_recycled_body_retains_partial_and_does_not_start_b(self):
        labels, result = self.execute(recycled_body=True)
        self.assertEqual(labels, ['inspect', 'capture', 'setup', 'retire-A', 'create-A'])
        self.assertIn('interrupted', result['status'])
        self.assertEqual(result['frames'], [])
        self.assertIn('finished_unix', result['recording'])


if __name__ == '__main__':
    unittest.main()
