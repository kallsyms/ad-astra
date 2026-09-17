from pathlib import Path
import subprocess
import sys
import unittest
from unittest.mock import Mock, patch

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from rpcs3_mission_route import relocation_rejected_before_write, wait_for_trigger_signal


class RelocationRetryTests(unittest.TestCase):
    def test_retry_requires_a_known_guard_and_no_write_journal(self):
        remote = Mock()
        self.assertTrue(relocation_rejected_before_write(
            remote, '/run/shots/hop.json',
            'error: actor moved since the expected position was recorded'))
        remote.command.assert_called_once_with(
            ['test', '!', '-e', '/run/shots/hop.json'], capture_output=True)

    def test_compaction_owner_guard_reacquires_only_before_a_write(self):
        remote = Mock()
        self.assertTrue(relocation_rejected_before_write(
            remote, '/run/shots/hop.json',
            'error: physics component belongs to another entity'))
        remote.command.assert_called_once_with(
            ['test', '!', '-e', '/run/shots/hop.json'], capture_output=True)

    def test_existing_journal_or_failed_probe_prevents_retry(self):
        for error in (subprocess.CalledProcessError(1, 'test'),
                      subprocess.CalledProcessError(255, 'ssh'),
                      subprocess.TimeoutExpired('ssh', 45)):
            with self.subTest(error=error):
                remote = Mock()
                remote.command.side_effect = error
                self.assertFalse(relocation_rejected_before_write(
                    remote, '/run/shots/hop.json',
                    'error: player posture must settle before relocating'))

    def test_postwrite_or_unknown_failures_are_never_retried(self):
        for error in ('error: relocation did not settle at the requested position',
                      'error: camera did not settle at the requested orientation',
                      'connection lost'):
            remote = Mock()
            self.assertFalse(relocation_rejected_before_write(remote, 'hop.json', error))
            remote.command.assert_not_called()


class TriggerWaitTests(unittest.TestCase):
    @patch('rpcs3_mission_route.time.sleep')
    @patch('rpcs3_mission_route.observed_trigger_signals')
    def test_delayed_report_is_verified_without_replaying_inputs(self, observed, sleep):
        observed.side_effect = [set(), {'scene:29:30'}]
        guard = Mock()
        self.assertEqual(wait_for_trigger_signal(None, 1, 100, 'scene:29:30', guard), {'scene:29:30'})
        self.assertEqual(guard.call_count, 2)
        sleep.assert_called_once_with(.5)

    @patch('rpcs3_mission_route.time.monotonic', side_effect=[0, 16])
    @patch('rpcs3_mission_route.observed_trigger_signals', return_value=set())
    def test_missing_signal_still_fails(self, observed, clock):
        with self.assertRaisesRegex(RuntimeError, 'expected trigger'):
            wait_for_trigger_signal(None, 1, 100, 'scene:29:30', Mock())

    def test_disconnected_context_stops_wait(self):
        with self.assertRaisesRegex(RuntimeError, 'disconnected'):
            wait_for_trigger_signal(None, 1, 100, 'scene:29:30', Mock(side_effect=RuntimeError('disconnected')))


if __name__ == '__main__':
    unittest.main()
