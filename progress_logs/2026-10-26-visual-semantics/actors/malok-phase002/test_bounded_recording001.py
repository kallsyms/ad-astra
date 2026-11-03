"""Actual-image CPU smoke for recorder first frame and exact process cleanup."""
import json
import os
from pathlib import Path
import subprocess
import tempfile
import time
import unittest
from unittest.mock import patch

import bounded_recording001 as recording


@unittest.skipUnless(os.environ.get('MALOK_RECORDER_SMOKE') == '1',
                     'actual Linux image/Xvfb control is opt-in')
class RecorderImageTests(unittest.TestCase):
    def test_actual_ffmpeg_first_frame_lifetime_and_guarded_stop(self):
        with tempfile.TemporaryDirectory(prefix='malok-recorder-') as temporary:
            output = Path(temporary)
            recorder = recording.BoundedRecording([], output, output)
            try:
                recorder.start()
                self.assertGreater(recorder.first_frame['frame'], 0)
                recorder.check()
                time.sleep(.2)
            finally:
                recorder.finish()
            with self.assertRaisesRegex(RuntimeError, 'recorder stopped'):
                recorder.check()
            metadata = json.loads((output / 'recorder-process.json').read_text())
            self.assertEqual(metadata['output'], str(output / 'continuous.mkv'))
            probe = subprocess.run(['ffprobe', '-v', 'error', '-show_format',
                                    '-of', 'json', str(output / 'continuous.mkv')],
                                   check=True, capture_output=True, text=True)
            self.assertGreater(float(json.loads(probe.stdout)['format']['duration']), .2)

    def test_actual_early_child_exit_refuses_before_first_frame(self):
        with tempfile.TemporaryDirectory(prefix='malok-recorder-exit-') as temporary:
            output = Path(temporary)
            recorder = recording.BoundedRecording([], output, output)
            with patch.object(recording, 'START_SCRIPT', 'raise SystemExit(4)'):
                try:
                    with self.assertRaisesRegex(RuntimeError, 'recorder stopped'):
                        recorder.start()
                finally:
                    recorder.finish()
            self.assertIsNone(recorder.first_frame)
            self.assertEqual(recorder.process.returncode, 4)


if __name__ == '__main__':
    unittest.main()
