import copy
import json
from pathlib import Path
import sys
import unittest

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
import encounter_evidence as evidence
import encounter_trial_suite as suite
import encounter_workbench as workbench

FIXTURES = Path(__file__).resolve().parents[2] / 'progress_logs/2026-10-21-encounter-hillclimb-v2'


class EncounterEvidenceTests(unittest.TestCase):
    def test_native_terminal_in_earlier_message_of_same_capture_frame_is_not_lost(self):
        fixture = json.loads((FIXTURES / 'quota-order-fixture.json').read_text())
        rows = evidence.quota_events(fixture['reference'], fixture['evidence'])
        completed = [row for row in rows if row['first_saturation']]
        self.assertEqual(len(completed), 1)
        self.assertEqual(completed[0]['input'], 'c24:f57749:o202949')
        self.assertEqual(completed[0]['consumed'], [1, 1, 2])

    def test_consumed_quota_requires_observed_matching_generation(self):
        fixture = json.loads((FIXTURES / 'quota-order-fixture.json').read_text())
        for seed in [None, 2]:
            changed = copy.deepcopy(fixture)
            changed['evidence'][0]['state']['Generation'] = seed
            self.assertFalse(any(row['first_saturation'] for row in evidence.quota_events(
                changed['reference'], changed['evidence'])))

    def test_recorded_action_rejection_survives_perfect_count_agreement(self):
        reference = dict(origin_us=1, timeline=[])
        candidate = dict(final_state={}, coverage={}, script_hash='fixture', observations=[],
                         incidents=[dict(kind='interaction', status='candidate_controller_disabled')])
        report = workbench.compare(reference, candidate)
        self.assertEqual(report['totals'], {})
        self.assertEqual(report['recorded_actions']['totals'], {'candidate_controller_disabled': 1})

    def test_presentation_reports_missing_cues_and_separate_context_mismatch(self):
        observed = dict(family=5, key='cue', name='cue', time_us=100,
                        observation='authority_change', state=dict(marker=0, arguments=[],
                        source=dict(registry='12345678', family=44, index=94)))
        missing = workbench.presentation_comparison([observed], [], 0)
        self.assertEqual(missing['totals'], {'missing_change': 1})
        candidate = copy.deepcopy(observed)
        candidate['state']['source'] = dict(registry='811c9dc5', family=-1, index=-1)
        report = workbench.presentation_comparison([observed], [candidate], 0)
        self.assertEqual(report['totals'], {'matched_state': 1})
        self.assertEqual(report['findings'][0]['source_status'], 'different_reference')

    def test_action_controls_preserve_original_payloads_and_do_not_mutate_fixture(self):
        request = json.loads((FIXTURES / 'replay.json').read_text())
        before = copy.deepcopy(request)
        variants = suite.controls(request)
        self.assertEqual(before, request)
        original = suite.action_inputs(request)[0]
        self.assertFalse(suite.action_inputs(variants['without-action']))
        for name in ['early-action', 'late-action']:
            action = suite.action_inputs(variants[name])[0]
            self.assertEqual(action['schema_hex'], original['schema_hex'])
            self.assertNotEqual(action['time_us'], original['time_us'])
            for row in variants[name]['inputs']:
                self.assertEqual(row['schema_hex'], next(r['schema_hex'] for r in request['inputs'] if r['id'] == row['id']))

    def test_quota_control_removes_one_bap_message_not_its_whole_tcp_frame(self):
        request = json.loads((FIXTURES / 'replay.json').read_text())
        fixture = json.loads((FIXTURES / 'quota-order-fixture.json').read_text())
        variants, plan = suite.quota_controls(request, fixture['reference'], fixture, ['sq_wave_3_b'])
        ids = {row['id'] for row in variants['without-quota-0']['inputs']}
        self.assertNotIn('c24:f57749:o202949', ids)
        self.assertIn('c24:f57749:o203108', ids)
        self.assertEqual(plan['without-quota-0']['squad'], 'sq_wave_3_b')


if __name__ == '__main__':
    unittest.main()
