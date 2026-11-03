"""Actual-shaped echo and full-authority refusal controls for request062."""
import copy
import unittest

import request062 as request
import states062


class Controls(unittest.TestCase):
    def fixture(self):
        config = dict(native=dict(character='200000000ef35ec8'))
        owned = dict(session_id='owned', catalog='crotas-end', activity='fixture',
                     generation=7, occurrence=2, epoch=0,
                     current=dict(Ordinal=0, Hash=2166136261, Index=0, Kind=0, Mode=0),
                     character_key=config['native']['character'])
        sparse = dict(case_id='field-B', action='publish', scope='activity', domain='abyss_filter062',
                      expected_session_id='owned', catalog='crotas-end', registry=0xF72ADF7F,
                      family=33, sensor_name='of_cleared', baseline_id='original',
                      field='/Predicates/1/Operation', value=0, deadline_unix_milli=9999999)
        # Actual Go's untagged zero-value members are present even though the
        # sparse Python publication omitted them. Do not reuse full_echo here.
        actual_echo = dict(case_id='field-B', action='publish', scope='activity', domain='abyss_filter062',
                           expected_session_id='owned', catalog='crotas-end', registry=0xF72ADF7F,
                           family=33, sensor_name='of_cleared', baseline_id='original',
                           field='/Predicates/1/Operation', value=0, setup_state=None,
                           parameters=None, deadline_unix_milli=9999999)
        captured = dict(retained={'CharacterKey': 1}, effective={'CharacterKey': 1},
                        holder={'Filter': 'fixed'}, lifetime={'PhaseIndex': 1},
                        filter=states062.state('original'))
        result = dict(owned, before=dict(copy.deepcopy(captured), filter=states062.state('ready')),
                      captured_original=captured, requested_filter=states062.state('include'),
                      committed=states062.state('include'))
        row = dict(request=actual_echo, request_sha256='digest', source_digest=request.SOURCE,
                   binary_sha256=request.BINARY, status='written', result=result)
        return sparse, config, owned, captured, row

    def validate(self, sparse, config, owned, captured, row):
        return request.validate(row, sparse, 'digest', config, captured, 'ready', 'include', owned)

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
        for defect in ('body', 'holder', 'epoch'):
            with self.subTest(defect=defect):
                sparse, config, owned, captured, row = self.fixture()
                if defect == 'body':
                    row['result']['committed'] = states062.state('null')
                elif defect == 'holder':
                    row['result']['before']['holder'] = {'Filter': None}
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
