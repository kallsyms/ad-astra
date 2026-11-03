"""Finite actual-main controls; synthetic transport only, no visual/live claim."""
import copy
import hashlib
import json
from pathlib import Path
import sys
import tempfile
import unittest
from unittest.mock import patch

import call_candidate191 as caller


class Clock:
    def __init__(self):
        self.elapsed = 0

    def monotonic(self):
        return self.elapsed

    def sleep(self, seconds):
        self.elapsed += seconds


class Process:
    def poll(self):
        return None

    def wait(self, timeout=None):
        return 0


class Recording:
    def __init__(self):
        self.finished = False
        self.started = False

    def start(self):
        self.started = True

    def check(self):
        if not self.started or self.finished:
            raise RuntimeError('recording lifecycle differs')

    def finish(self):
        self.finished = True
        return {'exit': 0}


class MainControls(unittest.TestCase):
    def run_block(self, failure=None):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            for name in ['probe', 'evidence', 'tools']:
                (root / name).mkdir()
            captured = dict(Generation=1, SpawnSeed=79, DesiredMemberCounts=[1],
                            MemberSelection=[0, 0, 0, 0], ObjectiveAttachment=5, Unknown68=8,
                            AIObjective=dict(Registry=0xCBF226C5, Family=3, Index=4))
            binding = dict(pid=123, process=[123, 456], guardian=701, character='2000000021f35ec8',
                           captured_authority=captured)
            (root / 'binding.json').write_text(json.dumps(binding))
            (root / 'environment.json').write_text('{}')
            proof = dict(pid=123, binding_file=str(root / 'binding.json'),
                         environment_file=str(root / 'environment.json'), native_elf='mocked-main-only',
                         client_container='owned-client', container_binding='/run/binding.json',
                         session_id='owned-primary', source_digest='frozen-source', binary_sha256='frozen-binary',
                         observer_directory='/run/observers', observer_pythonpath='/run/tools:/run/observers')
            (root / 'proof.json').write_text(json.dumps(proof))
            knight = dict(member_token='10000001', actor_handle='20000001', owner=100,
                          entity_address=0x60010000, position=[20, 0, 0])
            wizard = dict(member_token='10000002', actor_handle='20000002', owner=101,
                          entity_address=0x60010100, position=[20, 0, 1])
            view_image = root / 'view.png'
            view_image.write_bytes(b'main-control only; no real image claim')
            view = dict(process=[123, 456], guardian=701, template='810964df',
                        visible_member_reviewed=True, member=knight, observed_unix=caller.time.time(),
                        image=str(view_image), image_sha256=hashlib.sha256(view_image.read_bytes()).hexdigest())
            (root / 'view.json').write_text(json.dumps(view))
            current, requests, process, recording, clock = [0], [], Process(), Recording(), Clock()
            hops, player_position, B_reads = [], [0, 0, 0], [0]
            output = root / 'evidence/candidate-control'
            support = sys.modules[caller.exchange.__module__]
            original_replace, original_write = support.os.replace, Path.write_text

            def sample():
                state = caller.expected_native(captured, current[0])
                member = wizard if current[0] == 2 else knight
                if current[0] == 2:
                    B_reads[0] += 1
                    if failure == 'changed-B-owner' and B_reads[0] > 1:
                        member = dict(wizard, owner=102, member_token='10000003',
                                      actor_handle='20000003', entity_address=0x60010200)
                targets = [] if current[0] == 1 else [copy.deepcopy(member)]
                template = '81096219' if current[0] == 2 else '810964df'
                if current[0] == 2 and failure == 'wrong-B-template':
                    template = '810964df'
                content = [dict(member_token=member['member_token'], owner=member['owner'],
                                actual_template=template, selected_template_matches=True)] if targets else []
                return dict(status='sample', process=[123, 456], guardian=701,
                            authority=state, generation_applied=True,
                            start_unix=caller.time.time(), end_unix=caller.time.time(),
                            member_positions=dict(member_count=len(targets), targets=targets, unresolved=[]),
                            selected_member_content=content,
                            living={'actor': {'position': list(player_position), 'angles': [0, 0], 'camera': {
                                'position': [0, 0, 1], 'forward': [1, 0, 0]}}})

            def replace(source, target):
                original_replace(source, target)
                request = json.loads(Path(target).read_text())
                requests.append(request)
                action = request['action']
                if action == 'publish':
                    current[0] = request['value']
                elif action == 'restore':
                    current[0] = 3
                state = caller.expected_native(captured, current[0])
                result = dict(committed=state, epoch=1, sensor_sequence_after=current[0] + 1)
                receipt = dict(case_id=request['case_id'], request_sha256=hashlib.sha256(Path(target).read_bytes()).hexdigest(),
                               source_digest='frozen-source', binary_sha256='frozen-binary',
                               status='written' if action in ('publish', 'restore') else 'observed', result=result)
                if failure == 'malformed-B' and action == 'publish' and current[0] == 2:
                    del receipt['result']
                if failure == 'malformed-restore' and action == 'restore':
                    del receipt['result']
                with (root / 'probe/receipts.jsonl').open('a') as stream:
                    stream.write(json.dumps(receipt) + '\n')

            def run(argv, **kwargs):
                if '--angles' in argv and failure == 'camera-prewrite':
                    raise caller.subprocess.CalledProcessError(1, argv, stderr=b'camera turned since expected angles were recorded')
                if '--position' in argv:
                    self.assertEqual(current[0], 2)
                    self.assertIn('--expect', argv)
                    self.assertIn('--expect-angles', argv)
                    self.assertEqual(argv[argv.index('--physics-component') + 1], 'auto')
                    position = list(map(float, argv[argv.index('--position') + 1:argv.index('--position') + 4]))
                    hops.append(position)
                    if failure == 'hop-guard':
                        raise caller.subprocess.CalledProcessError(1, argv, stderr=b'position guard changed')
                    player_position[:] = position
                if 'screenshot' in argv:
                    name = Path(argv[argv.index('screenshot') + 1]).name
                    (output / name).write_bytes(b'mocked main screenshot, no native/render claim')
                return type('Completed', (), {'returncode': 0, 'stdout': b'', 'stderr': b''})()

            def frame(_proof, receipt):
                return {'frame_ts': caller.time.time(), 'record': {'control_step': current[0]}}

            class Decoder:
                def __init__(self, _elf):
                    pass

                def decode(self, record):
                    state = caller.expected_native(captured, record['control_step'])
                    return dict(generation=state['Generation'], seed=state['SpawnSeed'],
                                counts=state['DesiredMemberCounts'], AIObjective=state['AIObjective'],
                                attachment=state['ObjectiveAttachment'], selector=state['Unknown68'],
                                member_selection=state['MemberSelection'])

            def write_text(path, text, *args, **kwargs):
                if failure == 'stop-marker' and path.suffix == '.stop':
                    raise OSError('injected stop marker refusal')
                return original_write(path, text, *args, **kwargs)

            def rows(path):
                if path.name.startswith('samples-'):
                    return [sample()]
                return support.json_lines(path)

            argv = ['candidate', '--root', str(root), '--proof', str(root / 'proof.json'),
                    '--view', str(root / 'view.json'), '--tools', str(root / 'tools'), '--run-id', 'control']
            with patch.object(sys, 'argv', argv), patch.object(caller, 'RecordDecoder', Decoder), \
                    patch.object(caller, 'BoundedRecording', lambda *_args: recording), \
                    patch.object(caller.subprocess, 'Popen', lambda *_a, **_k: process), \
                    patch.object(caller.subprocess, 'run', run), patch.object(caller, 'written_frame', frame), \
                    patch.object(caller, 'json_lines', rows), patch.object(support.os, 'replace', replace), \
                    patch.object(caller.time, 'monotonic', clock.monotonic), patch.object(caller.time, 'sleep', clock.sleep), \
                    patch.object(Path, 'write_text', write_text):
                if failure in ('malformed-B', 'malformed-restore'):
                    with self.assertRaises(caller.UncertainWrite):
                        caller.main()
                elif failure == 'hop-guard':
                    with self.assertRaises(caller.subprocess.CalledProcessError):
                        caller.main()
                elif failure in ('changed-B-owner', 'wrong-B-template'):
                    with self.assertRaises(RuntimeError):
                        caller.main()
                else:
                    caller.main()
            result = json.loads((output / 'block004.json').read_text())
            self.assertTrue(recording.started and recording.finished)
            result['control_hops'] = hops
            return result, [(row['action'], row.get('value')) for row in requests]

    def test_complete_finite_A_B_and_restore(self):
        result, requests = self.run_block()
        self.assertEqual(requests, [('capture', None), ('publish', 1), ('publish', 2), ('restore', None)])
        self.assertEqual(result['status'], 'completed')
        self.assertEqual([leg['template'] for leg in result['legs']], ['810964df', '81096219', '81096219'])
        self.assertTrue(all(len(leg['images']) == 4 for leg in result['legs']))
        self.assertEqual(result['control_hops'], [list(point) for _, point in caller.WIZARD_VIEWS])
        self.assertEqual([leg['view_label'] for leg in result['legs']], ['A', 'B-left-entry', 'B-center-platform'])
        paths = [image['path'] for leg in result['legs'] for image in leg['images']]
        self.assertEqual(len(paths), len(set(paths)))
        self.assertEqual(result['last_accepted_step'], 3)

    def test_exact_prewrite_camera_refusal_keeps_full_native_sequence(self):
        result, requests = self.run_block('camera-prewrite')
        self.assertEqual(result['status'], 'completed')
        self.assertEqual(requests, [('capture', None), ('publish', 1), ('publish', 2), ('restore', None)])
        self.assertTrue(all('camera turned' in image['ordinary_follow_camera']['optional_framing_limit']
                            for leg in result['legs'] for image in leg['images']
                            if image['ordinary_follow_camera']))

    def test_changed_B_member_refuses_hop_then_restores_known_authority_once(self):
        result, requests = self.run_block('changed-B-owner')
        self.assertEqual(result['control_hops'], [])
        self.assertEqual(requests, [('capture', None), ('publish', 1), ('publish', 2), ('restore', None)])
        self.assertEqual(result['last_accepted_step'], 3)
        self.assertIn('exact newly allocated member', result['error'])

    def test_wrong_B_template_refuses_all_view_hops(self):
        result, requests = self.run_block('wrong-B-template')
        self.assertEqual(result['control_hops'], [])
        self.assertEqual(requests[-1], ('restore', None))
        self.assertEqual(len(requests), 4)

    def test_position_guard_failure_is_not_retried_and_recorder_finishes(self):
        result, requests = self.run_block('hop-guard')
        self.assertEqual(len(result['control_hops']), 1)
        self.assertEqual(result['view_hops'], [])
        self.assertEqual(requests[-1], ('restore', None))
        self.assertEqual(len(requests), 4)

    def test_actual_shaped_malformed_written_B_never_restores_or_retries(self):
        result, requests = self.run_block('malformed-B')
        self.assertEqual(requests, [('capture', None), ('publish', 1), ('publish', 2)])
        self.assertEqual(result['last_accepted_step'], 1)
        self.assertEqual(result['status'], 'uncertain_write_no_retry')

    def test_uncertain_restore_is_not_repeated_by_finally(self):
        result, requests = self.run_block('malformed-restore')
        self.assertEqual(len(requests), 4)
        self.assertEqual(requests[-1], ('restore', None))
        self.assertEqual(result['last_accepted_step'], 2)
        self.assertTrue(result['uncertain'])

    def test_stop_marker_failure_still_finishes_recording(self):
        result, requests = self.run_block('stop-marker')
        self.assertEqual(result['status'], 'completed')
        self.assertIn('injected stop marker refusal', result['stop_marker_error'])
        self.assertEqual(len(requests), 4)

    def test_known_other_template_is_not_accepted_as_selected_member(self):
        sample = dict(member_positions=dict(member_count=1, targets=[{'member_token': 'a', 'owner': 2}], unresolved=[]),
                      selected_member_content=[dict(member_token='a', owner=2, actual_template='810964df', selected_template_matches=False)])
        self.assertIsNone(caller.selected_member(sample, '81096219'))


class NativeWireControls(unittest.TestCase):
    def setUp(self):
        import os
        from decode_candidate004 import RecordDecoder
        configured = os.environ.get('CANDIDATE_NATIVE_ELF')
        elf = Path(configured) if configured else Path(__file__).resolve().parents[4] / '.d1/ps3-capture/EBOOT.1.24.elf'
        self.decoder = RecordDecoder(elf)
        self.rows = json.loads(Path(__file__).with_name('whole-writer001.json').read_text())

    def record(self, row):
        from analyze_story_sensors import sensor_records
        return sensor_records(bytes.fromhex(row['whole_s05_hex']), include_payload=True)['records'][0]

    def test_actual_complete_production_whole_S05_values_and_companions(self):
        other = None
        for row in self.rows:
            decoded = self.decoder.decode(self.record(row))
            self.assertEqual(decoded['member_selection'], [row['candidate_set'], 0, 0, 0])
            self.assertEqual(decoded['counts'], [1])
            self.assertEqual(decoded['selector'], 8)
            self.assertEqual(decoded['attachment'], 5)
            fields = [field for field in decoded['authority'] if field['offset'] != '40']
            if other is not None:
                self.assertEqual(fields, other)
            other = fields

    def test_foreign_key_and_incomplete_body_are_refused(self):
        record = self.record(self.rows[0])
        foreign = dict(record, key='4c63792c')
        with self.assertRaisesRegex(RuntimeError, 'foreign'):
            self.decoder.decode(foreign)
        with self.assertRaisesRegex(RuntimeError, 'incomplete'):
            self.decoder.decode(dict(record, bits=record['bits'] - 1))

    def test_nonzero_padding_does_not_qualify_a_complete_body(self):
        record = self.record(self.rows[0])
        raw = bytearray.fromhex(record['payload_hex'])
        self.assertGreater(len(raw) * 8 - record['bits'], 0)
        raw[-1] |= 1
        with self.assertRaisesRegex(RuntimeError, 'padding'):
            self.decoder.decode(dict(record, payload_hex=raw.hex()))


if __name__ == '__main__':
    unittest.main()
