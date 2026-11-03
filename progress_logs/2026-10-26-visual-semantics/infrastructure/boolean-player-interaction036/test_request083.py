"""Cold false is a legal control; changed origin/authority must still refuse."""
import copy
from pathlib import Path
import sys
import unittest

HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(HERE.parents[1] / 'environment/phase-index021'))
import request083


def fixtures(phase):
    life = dict(Phase=3, PhaseIndex=0, PhaseHash=0x904F3E56, MapBubble=2,
                SpawnOverrideSlice=-1, SpawnPointName=0x811C9DC5,
                Parameters=None, Unknown4E8=None)
    context = dict(catalog='crotas-end', current=dict(Index=16),
                   character_key='2000000011f35ec8', session_id='owned',
                   selection=dict(ActivityHash=0x6D7CC3BC), generation=7, occurrence=1, epoch=0)
    inspection = dict(status='observed', result=dict(context, states={'24c67333:16:3': life}))
    capture = dict(status='observed', result=dict(context, baseline=copy.deepcopy(life)))
    sample = dict(block_predicate=dict(value=False), avatar_word='ffffffff',
                  effective_key=dict(typed_boolean=True, true=phase == 'B'), completed_unix=100)
    native = dict(status='sampled', lifetime=dict(Phase=3, PhaseIndex=0, PhaseHash='904f3e56',
        parameters=dict(count=0), s01_origin=dict(boolean=phase == 'B',
            F16_parameters_count=0, F16_modifier_count=0, later_keys=['00000001'])),
        eligibility_before=copy.deepcopy(sample), eligibility_after=copy.deepcopy(sample))
    return inspection, capture, native


class Controls(unittest.TestCase):
    def test_all_three_cold_legs_use_only_phase_index(self):
        for phase in ('A', 'B', 'A2'):
            with self.subTest(phase=phase):
                request083.configure(phase)
                request = request083.build('publish', phase, *fixtures(phase), now=100.5)
                self.assertEqual((request['field'], request['value']), ('/PhaseIndex', 1))
                self.assertEqual(request['deadline_unix_milli'], 103500)
                self.assertNotIn('parameters', request)

    def test_wrong_actual_origin_effective_map_and_later_layers_refuse(self):
        for mode in ('origin', 'effective', 'type', 'parameters', 'modifiers', 'later-key',
                     'stale', 'avatar', 'block', 'native-refusal'):
            with self.subTest(mode=mode):
                inspection, capture, native = fixtures('A')
                if mode == 'origin': native['lifetime']['s01_origin']['boolean'] = True
                elif mode == 'effective': native['eligibility_after']['effective_key']['true'] = True
                elif mode == 'type': native['eligibility_before']['effective_key']['typed_boolean'] = False
                elif mode == 'parameters': native['lifetime']['parameters']['count'] = 1
                elif mode == 'modifiers': native['lifetime']['s01_origin']['F16_modifier_count'] = 1
                elif mode == 'later-key': native['lifetime']['s01_origin']['later_keys'] = ['6fe14f01']
                elif mode == 'stale': native['eligibility_after']['completed_unix'] = 97
                elif mode == 'avatar': native['eligibility_before']['avatar_word'] = '00010001'
                elif mode == 'block': native['eligibility_after']['block_predicate']['value'] = True
                else: native['status'] = 'refused'
                with self.assertRaises(RuntimeError):
                    request083.build('publish', 'A', inspection, capture, native, now=100.5)

    def test_changed_admission_or_full_authority_refuses(self):
        for mode in ('session', 'character', 'parameter', 'modifier', 'sibling'):
            with self.subTest(mode=mode):
                inspection, capture, native = fixtures('B')
                if mode == 'session': capture['result']['session_id'] = 'foreign'
                elif mode == 'character': inspection['result']['character_key'] = 'foreign'
                elif mode == 'parameter': inspection['result']['states']['24c67333:16:3']['Parameters'] = [1]
                elif mode == 'modifier': inspection['result']['states']['24c67333:16:3']['Unknown4E8'] = [1]
                else: capture['result']['baseline']['MapBubble'] = 3
                with self.assertRaises(RuntimeError):
                    request083.build('publish', 'B', inspection, capture, native, now=100.5)


if __name__ == '__main__':
    unittest.main()
