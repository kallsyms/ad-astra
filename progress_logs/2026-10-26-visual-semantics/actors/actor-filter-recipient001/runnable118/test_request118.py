"""Actual-shaped echo and full-authority refusal controls for request118."""
import copy
import hashlib
import json
import os
from pathlib import Path
import tempfile
import time
import unittest
from unittest.mock import patch

import request118 as request
import states118
from test_host118 import native


class Controls(unittest.TestCase):
    def test_actual_sender_preserves_unresolved_active_file(self):
        with tempfile.TemporaryDirectory() as temporary:
            root = Path(temporary)
            active = root / 'request.json'
            original = b'{"prior":"unknown outcome"}\n'
            active.write_bytes(original)
            config = dict(probe_dir=str(root), trial_id='cpu-once')
            with self.assertRaisesRegex(RuntimeError, 'prior request lacks'):
                request.send('inspect', config)
            self.assertEqual(active.read_bytes(), original)
            self.assertEqual(list((root / 'requests').glob('*.json')), [])

    def test_actual_file_sender_consumes_original_native_current_list(self):
        with tempfile.TemporaryDirectory() as temporary:
            root = Path(temporary)
            probe, native_dir = root / 'probe', root / 'native'
            archive = probe / 'requests'
            archive.mkdir(parents=True)
            native_dir.mkdir()
            config = dict(trial_id='cpu-actor118', probe_dir=str(probe), native_dir=str(native_dir),
                          native=dict(pid=123, start_ticks=456, guardian=0x70000001,
                                      character='2000000021f35ec8', current_hash=0x811C9DC5,
                                      current_index=32))
            owned = dict(session_id='owned', catalog='crotas-end', activity='fixture',
                         generation=7, occurrence=2, epoch=0,
                         current=dict(Ordinal=32, Hash=0x811C9DC5, Index=32, Kind=0, Mode=0),
                         character_key=config['native']['character'])
            captured = dict(retained={'CharacterKey': 1}, effective={'CharacterKey': 1},
                            actor={'Enabled': True}, holder={'Filter': 'fixed'},
                            lifetime={'PhaseIndex': 4}, filter=states118.state('actor'))
            terminal = dict(binary_sha256=request.BINARY, source_digest=request.SOURCE, status='observed')
            (archive / 'inspect.receipt.json').write_text(json.dumps(dict(terminal, result=owned)))
            (archive / 'capture-original.receipt.json').write_text(json.dumps(dict(terminal,
                result=dict(owned, baseline=captured))))
            original = native('actor')
            original['time'] = time.time() - 0.01
            path = native_dir / 'A-same-actor-before.json'
            path.write_text(json.dumps(original))
            actual_replace = os.replace
            def publish_and_terminal(pending, active):
                actual_replace(pending, active)
                sparse = json.loads(active.read_text())
                echo = dict(field='', value=None, setup_state=None, parameters=None)
                echo.update(sparse)
                result = dict(owned, before=captured, captured_original=captured,
                              requested_filter=states118.state('actor'), committed=states118.state('actor'))
                row = dict(request=echo, request_sha256=hashlib.sha256(active.read_bytes()).hexdigest(),
                           binary_sha256=request.BINARY, source_digest=request.SOURCE,
                           status='written', result=result)
                (probe / 'receipt.jsonl').write_text(json.dumps(row) + '\n')
            with patch.object(request.os, 'replace', side_effect=publish_and_terminal):
                result = request.send('A-same-actor', config)
            self.assertEqual(result['committed'], states118.state('actor'))
            self.assertEqual(json.loads((probe / 'request.json').read_text())['value'], states118.ACTOR)
            # A dict alias or foreign hash must fail before replacing active.
            for changed in ({'Index': 32}, [32, 0, 32]):
                original['observations'][0]['current'] = changed
                original['time'] = time.time() - 0.01
                path.write_text(json.dumps(original))
                with self.subTest(current=changed), patch.object(request.os, 'replace') as replace:
                    with self.assertRaisesRegex(RuntimeError, 'native lifetime'):
                        request.send('A-same-actor', config)
                    replace.assert_not_called()

    def fixture(self):
        config = dict(native=dict(character='200000000ef35ec8'))
        owned = dict(session_id='owned', catalog='crotas-end', activity='fixture',
                     generation=7, occurrence=2, epoch=0,
                     current=dict(Ordinal=0, Hash=2166136261, Index=32, Kind=0, Mode=0),
                     character_key=config['native']['character'])
        sparse = dict(case_id='field-B', action='publish', scope='activity', domain='council_actor118',
                      expected_session_id='owned', catalog='crotas-end', registry=0x51D22AA9,
                      family=33, sensor_name='of_invulnerable', baseline_id='original',
                      field='/Predicates/0/Actor', value=states118.NULL, deadline_unix_milli=9999999)
        # Actual Go's untagged zero-value members are present even though the
        # sparse Python publication omitted them. Do not reuse full_echo here.
        actual_echo = dict(case_id='field-B', action='publish', scope='activity', domain='council_actor118',
                           expected_session_id='owned', catalog='crotas-end', registry=0x51D22AA9,
                           family=33, sensor_name='of_invulnerable', baseline_id='original',
                           field='/Predicates/0/Actor', value=states118.NULL, setup_state=None,
                           parameters=None, deadline_unix_milli=9999999)
        captured = dict(retained={'CharacterKey': 1}, effective={'CharacterKey': 1},
                        holder={'Filter': 'fixed'}, actor={'Enabled': True}, lifetime={'PhaseIndex': 4},
                        filter=states118.state('actor'))
        result = dict(owned, before=dict(copy.deepcopy(captured), filter=states118.state('actor')),
                      captured_original=captured, requested_filter=states118.state('null'),
                      committed=states118.state('null'))
        row = dict(request=actual_echo, request_sha256='digest', source_digest=request.SOURCE,
                   binary_sha256=request.BINARY, status='written', result=result)
        return sparse, config, owned, captured, row

    def validate(self, sparse, config, owned, captured, row):
        return request.validate(row, sparse, 'digest', config, captured, 'actor', 'null', owned)

    def test_actual_go_full_echo_accepts_sparse_publication(self):
        sparse, config, owned, captured, row = self.fixture()
        self.validate(sparse, config, owned, captured, row)

    def test_sparse_echo_or_wrong_source_refuses(self):
        for defect in ('echo', 'source'):
            with self.subTest(defect=defect):
                sparse, config, owned, captured, row = self.fixture()
                if defect == 'echo':
                    row['request'] = sparse
                else:
                    row['source_digest'] = 'other'
                with self.assertRaises(RuntimeError):
                    self.validate(sparse, config, owned, captured, row)

    def test_whole_committed_body_and_held_companions_refuse(self):
        for defect in ('body', 'holder', 'actor', 'epoch'):
            with self.subTest(defect=defect):
                sparse, config, owned, captured, row = self.fixture()
                if defect == 'body':
                    row['result']['committed'] = states118.state('actor')
                elif defect == 'holder':
                    row['result']['before']['holder'] = {'Filter': None}
                elif defect == 'actor':
                    row['result']['before']['actor'] = {'Enabled': False}
                else:
                    row['result']['epoch'] = 1
                with self.assertRaises(RuntimeError):
                    self.validate(sparse, config, owned, captured, row)

    def test_uncertain_terminal_refuses(self):
        sparse, config, owned, captured, row = self.fixture()
        row['status'] = 'publication_error_state_may_be_uncertain'
        with self.assertRaises(RuntimeError):
            self.validate(sparse, config, owned, captured, row)


if __name__ == '__main__':
    unittest.main()
