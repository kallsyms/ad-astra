"""Receipt controls for the finite fresh-allocation caller."""
import copy
import hashlib
import json
from pathlib import Path
import tempfile
import threading
import time
import unittest

import request071 as request


ACTOR = dict(Generation=2, Unknown04=0, Unknown05=0, Enabled=False,
             Route=dict(Unknown00=0, Unknown04=0, Unknown05=0, Unknown08=None,
                        Reference=dict(Registry=0x420903E4, Family=56, Index=67),
                        Operation=0, Arguments=None), Commands=None, Passengers=None)


def context():
    return dict(session_id='owned', catalog='exclusion-zone', activity='exclusion-zone',
                selection=193, generation=7, occurrence=2, epoch=0,
                current=dict(Index=144), character_key='200000000ef35ec8')


def create_receipt():
    payload = dict(case_id='finite-create-A', action='publish', scope='activity',
                   domain='exclusion_route071', expected_session_id='owned',
                   catalog='exclusion-zone', registry=0x420903E4, family=2,
                   sensor_name='sq_dropship_base__pilot', baseline_id='finite-baseline',
                   field='/Route/ParameterIndex', value=0, deadline_unix_milli=3000)
    full_echo = dict(case_id='finite-create-A', action='publish', scope='activity',
                    domain='exclusion_route071', expected_session_id='owned',
                    catalog='exclusion-zone', registry=0x420903E4, family=2,
                    sensor_name='sq_dropship_base__pilot', baseline_id='finite-baseline',
                    field='/Route/ParameterIndex', value=0, setup_state=None, parameters=None,
                    deadline_unix_milli=3000)
    before = dict(player={'CharacterKey': 1}, effective={'CharacterKey': 1},
                  lifetime={'Phase': 2}, mission={'phase': 'vent'},
                  parent={'Generation': 1, 'DesiredMemberCounts': [0]}, actor=copy.deepcopy(ACTOR))
    after = copy.deepcopy(before)
    after['actor'].update(Generation=3, Enabled=True)
    result = context()
    result.update(before=before, requested=after, committed=copy.deepcopy(after),
                  parent_after_setup=after['parent'])
    row = dict(request=full_echo, request_sha256='digest', binary_sha256=request.BINARY,
               source_digest=request.SOURCE, status='written', result=result)
    return payload, row, dict(character='200000000ef35ec8'), dict(context(), committed=before)


class Controls(unittest.TestCase):
    def test_actual_go_echo_and_exact_fresh_transition(self):
        payload, row, config, previous = create_receipt()
        request.validate(row, payload, 'digest', config, previous)
        sparse = copy.deepcopy(row)
        sparse['request'] = payload
        with self.assertRaisesRegex(RuntimeError, 'Go echo'):
            request.validate(sparse, payload, 'digest', config, previous)

    def test_generation_parent_commands_and_siblings_cannot_drift(self):
        payload, row, config, previous = create_receipt()
        mutations = (
            lambda value: value['actor'].update(Generation=4),
            lambda value: value['actor'].update(Commands={'Entries': []}),
            lambda value: value['actor'].update(Enabled=False),
            lambda value: value['parent'].update(Generation=2),
            lambda value: value['lifetime'].update(Phase=3),
        )
        for mutate in mutations:
            changed = copy.deepcopy(row)
            mutate(changed['result']['requested'])
            mutate(changed['result']['committed'])
            with self.assertRaises(RuntimeError):
                request.validate(changed, payload, 'digest', config, previous)

    def test_written_authority_is_separate_from_its_receipt_status(self):
        payload, row, config, previous = create_receipt()
        for status in ('planned', 'refused', 'error', 'uncertain'):
            changed = copy.deepcopy(row)
            changed['status'] = status
            with self.assertRaisesRegex(RuntimeError, 'never resend'):
                request.validate(changed, payload, 'digest', config, previous)
        changed = copy.deepcopy(row)
        changed['result']['committed']['actor']['Route']['Operation'] = 1
        with self.assertRaisesRegex(RuntimeError, 'committed'):
            request.validate(changed, payload, 'digest', config, previous)

    def test_real_request_file_is_once_even_after_terminal_error(self):
        with tempfile.TemporaryDirectory() as directory:
            probe = Path(directory)
            config = dict(probe_dir=directory, trial_id='finite', character='200000000ef35ec8')
            errors = []

            def writer():
                try:
                    deadline = time.monotonic() + 2
                    while not (probe / 'request.json').exists():
                        if time.monotonic() > deadline:
                            raise RuntimeError('caller never published')
                        time.sleep(.005)
                    raw = (probe / 'request.json').read_bytes()
                    payload = json.loads(raw)
                    # Literal Go-shaped echo includes all three omitted zero values.
                    full = dict(case_id='finite-inspect', action='inspect', scope='activity',
                                domain='exclusion_route071', expected_session_id='',
                                catalog='exclusion-zone', registry=0x420903E4, family=2,
                                sensor_name='sq_dropship_base__pilot', baseline_id='finite-baseline',
                                field='', value=None, setup_state=None, parameters=None,
                                deadline_unix_milli=payload['deadline_unix_milli'])
                    row = dict(request=full, request_sha256=hashlib.sha256(raw).hexdigest(),
                               binary_sha256=request.BINARY, source_digest=request.SOURCE,
                               status='error', result=context())
                    (probe / 'receipt.jsonl').write_text(json.dumps(row) + '\n')
                except BaseException as error:
                    errors.append(error)

            worker = threading.Thread(target=writer)
            worker.start()
            with self.assertRaisesRegex(RuntimeError, 'never resend'):
                request.send(config, 'inspect')
            worker.join()
            self.assertEqual(errors, [])
            raw = (probe / 'request.json').read_bytes()
            with self.assertRaises((FileExistsError, RuntimeError)):
                request.send(config, 'inspect')
            self.assertEqual((probe / 'request.json').read_bytes(), raw)
            self.assertEqual(len(list((probe / 'requests').glob('*.json'))), 2)


if __name__ == '__main__':
    unittest.main()
