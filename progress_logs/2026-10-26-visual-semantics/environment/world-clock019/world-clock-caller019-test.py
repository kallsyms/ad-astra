#!/usr/bin/env python3
"""Serialized receipt controls for the actual019 caller transport."""
import hashlib
import importlib.util
import json
from pathlib import Path
import tempfile
import threading
import time
import unittest

spec = importlib.util.spec_from_file_location('caller019', Path(__file__).with_name('world-clock-caller019.py'))
caller = importlib.util.module_from_spec(spec)
spec.loader.exec_module(caller)


class TransportTests(unittest.TestCase):
    def fixture(self):
        directory = tempfile.TemporaryDirectory()
        self.addCleanup(directory.cleanup)
        root = Path(directory.name)
        for name in ('server', 'requests'):
            (root / name).mkdir()
        transport = caller.Transport(root, root / 'request.json')
        transport.session = 'qualified-own-session'
        return transport

    def responder(self, transport, mutation=None):
        def respond():
            deadline = time.monotonic() + 2
            while not transport.request_path.exists():
                if time.monotonic() >= deadline:
                    return
                time.sleep(0.005)
            blob = transport.request_path.read_bytes()
            request = json.loads(blob)
            receipt = dict(case_id=request['case_id'], request=request,
                           request_sha256=hashlib.sha256(blob).hexdigest(),
                           binary_sha256=caller.BINARY_SHA, source_digest=caller.HELPER_SHA,
                           status='observed', result=dict(session_id='qualified-own-session'))
            planned = dict(receipt, status='planned', pending_reason='source application pending')
            with transport.journal.open('a') as stream:
                stream.write(json.dumps(planned) + '\n')
            time.sleep(0.05)
            if mutation:
                mutation(receipt)
            with transport.journal.open('a') as stream:
                stream.write(json.dumps(receipt) + '\n')
        thread = threading.Thread(target=respond)
        thread.start()
        self.addCleanup(thread.join, 3)

    def test_delayed_serialized_ack_and_actual_publication_journal(self):
        transport = self.fixture()
        self.responder(transport)
        result = transport.send('capture', 'capture')
        self.assertEqual(result['session_id'], 'qualified-own-session')
        records = [json.loads(line) for line in (transport.root / 'commands.jsonl').read_text().splitlines()]
        self.assertEqual([row['event'] for row in records], ['request_planned', 'request_published', 'acknowledged'])
        self.assertGreater(records[1]['validity_remaining_seconds'], 0)
        self.assertFalse(transport.blocked)

    def test_foreign_serving_hash_is_uncertain_and_cannot_cleanup(self):
        transport = self.fixture()
        self.responder(transport, lambda row: row.update(binary_sha256='0' * 64))
        with self.assertRaises(caller.PublicationUncertain):
            transport.send('capture', 'capture')
        with self.assertRaises(caller.PublicationRefused):
            transport.send('restore', 'restore')
        self.assertEqual(transport.used, {'capture'})

    def test_explicit_readonly_rejection_retains_receipt_and_blocks_reissue(self):
        transport = self.fixture()
        self.responder(transport, lambda row: row.update(status='rejected', result=None, error='Current changed'))
        with self.assertRaises(caller.PublicationRefused) as raised:
            transport.send('inspect', 'inspect')
        self.assertEqual(raised.exception.receipt['error'], 'Current changed')
        self.assertIsNone(raised.exception.receipt['result'])
        self.assertTrue((transport.root / 'requests/inspect.receipt.json').exists())
        self.assertTrue(transport.blocked)

    def test_original_bound_caps_request_and_unknown_result_blocks(self):
        transport = self.fixture()
        transport.deadline = time.monotonic() + 0.65
        started = time.monotonic()
        with self.assertRaises(caller.PublicationUncertain):
            transport.send('capture', 'capture')
        self.assertLess(time.monotonic() - started, 1)
        request = json.loads(transport.request_path.read_text())
        self.assertLess(request['deadline_unix_milli'] / 1000 - time.time(), 0.1)
        self.assertTrue(transport.blocked)


if __name__ == '__main__':
    unittest.main()
