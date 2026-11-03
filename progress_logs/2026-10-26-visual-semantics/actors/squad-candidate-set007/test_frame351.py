"""Execute frame350 main with retained318 process/native outputs; no native I/O."""
import copy
import json
import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile
import unittest
from unittest.mock import patch

import frame_view350 as framing

HERE = Path(__file__).resolve().parent
INPUT = Path(os.environ.get('CANDIDATE350_REPLAY', str(HERE / 'actual-input350')))
IMAGE = Path(os.environ.get('CANDIDATE350_IMAGE', '.d1/candidate318/A347-original.png'))


def load(name):
    return json.loads((INPUT / name).read_text())


def without_output_path(arguments):
    result = list(arguments)
    result[result.index('--output') + 1] = '<owned-output>'
    return result


class ActualDeploymentReplay(unittest.TestCase):
    def execute(self, source='A347', unknown_camera=False, owner_drift=False):
        native = [load(source + '-after-hop.json')]
        if source == 'A347':
            native += [load('A347-before-image.json'), load('A347-after-image.json')]
        camera = next(row for row in load(source + '-commands.json') if row['label'] == 'derived-camera')
        if owner_drift:
            native[-1] = copy.deepcopy(native[-1])
            native[-1]['member_positions']['targets'][0]['owner'] ^= 1
        operations = []
        with tempfile.TemporaryDirectory() as temporary:
            root = Path(temporary)
            ram = root / 'ram'
            (root / 'evidence').mkdir()
            (ram / 'observations').mkdir(parents=True)
            proof = load('proof011.json')
            proof['binding_file'] = str(root / 'binding.json')
            proof['environment_file'] = str(root / 'environment.json')
            (root / 'evidence/proof011.json').write_text(json.dumps(proof))
            (root / 'binding.json').write_text(json.dumps(load('native-binding011.json')))
            (root / 'environment.json').write_text(json.dumps(load('runtime-env.json')))
            view = root / 'view.json'
            view.write_text(json.dumps(load('view011-draft.json')))

            def execute(argv, **kwargs):
                if argv[:2] == ['python3', str(root / 'boundary331.py')]:
                    self.assertEqual(argv[2:], ['close'])
                    operations.append('owned_close')
                    return subprocess.CompletedProcess(argv, 0)
                self.assertEqual(argv[:2], ['docker', 'exec'])
                if any(str(value).endswith('/read_candidate246.py') for value in argv):
                    index = sum(item == 'fresh_native' for item in operations)
                    operations.append('fresh_native')
                    if index >= len(native):
                        # Actual348 ended at the camera error. Do not synthesize
                        # the missing fresh native observation after it.
                        raise RuntimeError('retained348 has no post-camera native bracket')
                    target = ram / 'observations' / Path(argv[argv.index('--output') + 1]).name
                    target.write_text(json.dumps(native[index]))
                    return subprocess.CompletedProcess(argv, 0, b'', b'')
                if 'memory' in argv:
                    operations.append('derived_camera')
                    arguments = argv[argv.index('python3'):]
                    self.assertEqual(without_output_path(arguments), without_output_path(camera['argv']))
                    stderr = camera['stderr'] if not unknown_camera else 'unrelated transport failure'
                    code = camera['rc'] if not unknown_camera else 1
                    return subprocess.CompletedProcess(argv, code, camera['stdout'].encode(), stderr.encode())
                if 'screenshot' in argv:
                    operations.append('original')
                    target = ram / 'observations' / Path(argv[argv.index('screenshot') + 1]).name
                    shutil.copyfile(IMAGE, target)
                    return subprocess.CompletedProcess(argv, 0, b'', b'')
                self.fail('unexpected external operation: ' + repr(argv))

            argv = ['frame_view350.py', '--root', str(root), '--ram', str(ram), '--pid', '68',
                    '--view', str(view), '--run-id', 'replay351']
            with patch.object(sys, 'argv', argv), patch.object(framing.subprocess, 'run', execute):
                if source == 'A348' or unknown_camera or owner_drift:
                    with self.assertRaises((RuntimeError, subprocess.CalledProcessError)):
                        framing.main()
                else:
                    framing.main()
            result = json.loads((ram / 'observations/replay351-framing.json').read_text())
            path = root / 'evidence/replay351-view-draft.json'
            draft = json.loads(path.read_text()) if path.exists() else None
        return operations, result, draft

    def test_actual347_full_entrypoint_keeps_actual_original_unreviewed(self):
        operations, result, draft = self.execute()
        self.assertEqual(operations, ['fresh_native', 'derived_camera', 'fresh_native', 'original', 'fresh_native'])
        self.assertEqual(result['native_brackets'], 3)
        self.assertEqual(result['status'], 'fresh_native_original_ready_for_actual_model_review')
        self.assertFalse(draft['visible_member_reviewed'])
        self.assertIsNone(result['optional_framing_limit'])

    def test_actual348_optional_camera_continues_to_missing_fresh_read_then_closes(self):
        operations, result, draft = self.execute('A348')
        self.assertEqual(operations, ['fresh_native', 'derived_camera', 'fresh_native', 'owned_close'])
        self.assertIn('camera did not settle', result['optional_framing_limit'])
        self.assertIn('no post-camera native bracket', result['error'])
        self.assertEqual(result['native_brackets'], 1)
        self.assertIsNone(draft)

    def test_unrelated_camera_failure_stays_fatal(self):
        operations, result, draft = self.execute(unknown_camera=True)
        self.assertEqual(operations, ['fresh_native', 'derived_camera', 'owned_close'])
        self.assertIsNone(result['optional_framing_limit'])
        self.assertIsNone(draft)

    def test_mutated_full_owner_after_image_cannot_make_a_reviewable_draft(self):
        operations, result, draft = self.execute(owner_drift=True)
        self.assertEqual(operations[-1], 'owned_close')
        self.assertIn('framing lost the selected Knight template', result['error'])
        self.assertIsNone(draft)


if __name__ == '__main__':
    unittest.main(verbosity=2)
