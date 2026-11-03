import json
from pathlib import Path
import tempfile
import unittest

import run_toggle021 as caller
from test_cli021 import Replay


class CompatibilityCases(unittest.TestCase):
    def fixture(self):
        directory = tempfile.TemporaryDirectory()
        self.addCleanup(directory.cleanup)
        root = Path(directory.name)
        replay = Replay(root, 'success')
        proof = json.loads((root/'proof.json').read_text())
        qualification = json.loads((root/'qualification.json').read_text())
        proof.update(binary_sha256='quiet-binary', source_digest='quiet-source')
        trial = caller.Trial(root, 'owned-client', proof, 'compare', qualification)
        trial.native_source = caller.Trial.source_identity(replay.row())
        trial.native_baseline = replay.row()["toggle"]
        return trial

    def test_exact_private_omission_compatibility_keeps_historical_recipe_scoped(self):
        trial = self.fixture()
        trial.proof['source_compatibility'] = dict(
            parent_binary_sha256='binary', parent_source_digest='source',
            binary_sha256='quiet-binary', source_digest='quiet-source',
            crota_encoded_commands_equal=True,
            private_fixture='non_crota_population_zero')
        trial.qualify_sensitivity()

    def test_changed_build_without_matching_whole_identity_or_equal_crota_refuses(self):
        for change in (dict(), dict(crota_encoded_commands_equal=False),
                       dict(binary_sha256='foreign'), dict(private_fixture='changed_crota')):
            with self.subTest(change=change):
                trial = self.fixture()
                trial.proof['source_compatibility'] = dict(
                    parent_binary_sha256='binary', parent_source_digest='source',
                    binary_sha256='quiet-binary', source_digest='quiet-source',
                    crota_encoded_commands_equal=True,
                    private_fixture='non_crota_population_zero')
                if change:
                    trial.proof['source_compatibility'].update(change)
                else:
                    del trial.proof['source_compatibility']
                with self.assertRaisesRegex(RuntimeError, 'compatibility'):
                    trial.qualify_sensitivity()


if __name__ == '__main__':
    unittest.main()
