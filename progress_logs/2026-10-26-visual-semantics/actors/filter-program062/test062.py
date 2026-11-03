"""Finite cache replay and sequence failure controls; no runtime attachment."""
import copy
import json
from pathlib import Path
import time
import unittest
from unittest.mock import patch

import read_filter062 as reader
import sequence062 as sequence
import states062


class CacheClient:
    def __init__(self, state='original'):
        self.retained = json.loads(Path(__file__).with_name('retained-cache062.json').read_text())['filter']
        self.entry = self.retained['entry']
        self.cache = list(self.retained['cache_words'])
        self.pending = 0
        if state != 'original':
            self.cache[20] |= 1 << 16
        if state == 'order':
            self.cache[4:28] = self.cache[16:28] + self.cache[4:16]
        elif state == 'include':
            self.cache[20] &= 0x00FFFFFF
        elif state == 'null':
            self.cache[21] = 0x811C9DC5
            self.cache[22] = (self.cache[22] & 0x00FF0000) | 0xFF00FFFF

    def read(self, kind, address):
        resource, sensor = self.entry['resource_address'], self.entry['sensor_address']
        if kind == 'read8' and address in (sensor + 0x15, sensor + 0x42):
            return self.pending
        if kind != 'read32':
            raise RuntimeError('missing captured read')
        words = {resource + i * 4: value for i, value in enumerate(self.retained['header'])}
        words.update({sensor + i * 4: value for i, value in enumerate(
            (0xF72ADF7F, 0x2100005E, 0xFFFFFFFF, 0x80800750))})
        words.update({resource + 0x110 + i * 4: value for i, value in enumerate(self.cache)})
        words[resource + 0x104] = self.retained['sensor_link']['handle']
        if address not in words:
            raise RuntimeError('missing captured read')
        return words[address]

    def read_many(self, requests):
        return [self.read(*request) for request in requests]

    def observe(self, state):
        # This is only the cache parser prefix. The historically qualified
        # resource resolver is replaced by its actual retained result here.
        with patch.object(reader.volume, 'resource', return_value=self.retained['sensor_link']):
            return reader.read_filter(self, self.entry, state)


class ReaderControls(unittest.TestCase):
    def test_actual_original_cache(self):
        value = CacheClient().observe('original')
        self.assertEqual(value['model'], states062.state('original'))

    def test_four_disclosed_synthetic_cache_edits(self):
        for name in ('ready', 'order', 'include', 'null'):
            with self.subTest(name=name):
                self.assertEqual(CacheClient(name).observe(name)['model'], states062.state(name))

    def test_changed_tag_count_inside_or_reference_refuses(self):
        for index, value in ((0, 3), (4, 0x4557C73F), (20, 0x01020000), (21, 1), (22, 0x3A000008)):
            with self.subTest(index=index):
                client = CacheClient('ready')
                client.cache[index] = value
                with self.assertRaises(RuntimeError):
                    client.observe('ready')

    def test_pending_is_recorded_without_claiming_application(self):
        client = CacheClient('ready')
        client.pending = 1
        value = client.observe('ready')
        self.assertTrue(value['pending'])
        self.assertNotIn('model', value)

    def test_missing_word_or_foreign_resolved_controller_refuses(self):
        client = CacheClient()
        with self.assertRaises(RuntimeError):
            client.read('read32', 0x1234)
        foreign = dict(client.retained['sensor_link'], address=0x60000000)
        with patch.object(reader.volume, 'resource', return_value=foreign):
            with self.assertRaises(RuntimeError):
                reader.read_filter(client, client.entry, 'original')


class SequenceFixture:
    def __init__(self):
        self.state = 'original'
        self.requests, self.images, self.cleanup = [], [], []
        self.baseline = dict(retained={'character': 'owned'}, effective={'character': 'owned'},
                             holder={'Filter': 'fixed'}, lifetime={'PhaseIndex': 1},
                             filter=states062.state('original'))
        self.uncertain = None
        self.failed_capture = None

    def observe(self, label, expected):
        membership = dict(qualified=True, member=True, held={'candidate': 7, 'member': True})
        contact = dict(contact_count=1, raw_contacts=[9], membership=membership, source=3)
        sample = dict(filter={'model': states062.state(self.state)}, owned=7,
                      volume=dict(before=contact, after=contact, membership_stable=True))
        return dict(qualified=True, ready=True, expected_filter_state=expected,
                    completed_unix=time.time(), before=sample, after=sample)

    def request(self, label, action, field='', value=None):
        self.requests.append(label)
        if label == self.uncertain:
            raise TimeoutError('delivered status unknown')
        if action == 'capture':
            return {'baseline': copy.deepcopy(self.baseline)}
        before = dict(copy.deepcopy(self.baseline), filter=states062.state(self.state))
        if action == 'restore':
            self.state = 'original'
        elif action == 'setup':
            self.state = 'ready'
        elif field == '/Predicates':
            self.state = 'order' if value[0].get('Inside') else 'ready'
        elif field.endswith('/Operation'):
            self.state = 'include' if value == 0 else 'ready'
        elif field.endswith('/Volume'):
            self.state = 'null' if value['Family'] == -1 else 'ready'
        else:
            raise RuntimeError('unsupported fixture request')
        return dict(before=before, captured_original=copy.deepcopy(self.baseline),
                    requested_filter=states062.state(self.state), committed=states062.state(self.state))

    def capture(self, label, expected):
        self.images.append(label)
        if label == self.failed_capture:
            raise RuntimeError('recorder capture failed')

    def run(self):
        return sequence.execute(self.request, self.observe, self.capture, self.cleanup.append)


class SequenceControls(unittest.TestCase):
    def test_separate_blocks_and_full_authored_cleanup(self):
        fixture = SequenceFixture()
        fixture.run()
        self.assertEqual(fixture.requests, [
            'capture-original', 'setup-Inside-true', 'order-A', 'order-B', 'order-A2',
            'operation-A', 'operation-B', 'operation-A2', 'volume-A', 'volume-B',
            'volume-A2', 'cleanup-authored-original'])
        self.assertEqual(fixture.state, 'original')
        self.assertTrue(fixture.cleanup[0]['restored'])

    def test_uncertain_field_is_never_resent_or_blindly_restored(self):
        fixture = SequenceFixture()
        fixture.uncertain = 'order-B'
        with self.assertRaises(TimeoutError):
            fixture.run()
        self.assertEqual(fixture.requests[-1], 'order-B')
        self.assertTrue(fixture.cleanup[0]['publication_uncertain'])
        self.assertFalse(fixture.cleanup[0]['restored'])

    def test_capture_failure_after_known_write_restores_and_stops_later_blocks(self):
        fixture = SequenceFixture()
        fixture.failed_capture = 'order-B'
        with self.assertRaises(RuntimeError):
            fixture.run()
        self.assertEqual(fixture.requests[-1], 'cleanup-authored-original')
        self.assertNotIn('operation-B', fixture.requests)
        self.assertEqual(fixture.state, 'original')

    def test_stale_completed_sample_refuses(self):
        value = SequenceFixture().observe('initial', 'original')
        with self.assertRaises(RuntimeError):
            sequence.check_native(value, 'original', now=value['completed_unix'] + 2.01)


if __name__ == '__main__':
    unittest.main()
