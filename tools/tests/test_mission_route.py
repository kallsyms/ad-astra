from pathlib import Path
import json
import subprocess
import sys
import tempfile
import unittest
from unittest.mock import Mock, patch

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from rpcs3_mission_route import (
    main, relocation_rejected_before_write, require_loaded_support,
    validate_route, wait_for_trigger_signal,
)


class LoadedSupportTests(unittest.TestCase):
    def route(self):
        return dict(version=1, mission='Known upper floor', selector_hex='00',
                    game_uuid='native-uuid', hops=[dict(
                        id='upper-floor', position=[-414, -834, -188], angles=[0, 0],
                        from_bubble=88, to_bubble=200, required_loaded_bubble=200,
                        prealign_view=True, expect_text='', verify_bubble_only=True)])

    def test_replay_mismatch_leaves_memory_writer_and_prealignment_untouched(self):
        # Reproduce the dangerous edit: source changed to88 and destination
        # still200, but the floor's proven support remains loaded only in200.
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            route = root/'route.json'
            route.write_text(json.dumps(self.route()))
            output = root/'result'
            remote = Mock()
            argv = ['rpcs3_mission_route.py', 'replay', str(route),
                    '--container', 'owned-trial', '--trace', str(root/'trace'),
                    '--output-dir', str(output)]
            with patch('rpcs3_mission_route.Remote', return_value=remote), \
                    patch('rpcs3_mission_route.live_context',
                          return_value=(1, 88, {'uuid': 'native-uuid'})), \
                    patch.object(sys, 'argv', argv):
                self.assertEqual(main(), 1)
            self.assertTrue(remote.ctl.called)
            self.assertTrue(all(call.args[0] == 'pad'
                                for call in remote.ctl.call_args_list))
            remote.command.assert_not_called()
            remote.shot.assert_not_called()
            result = json.loads((output/'summary.json').read_text())
            self.assertIn('requires loaded bubble 200', result['error'])

    def test_requirement_is_separate_from_destination_expectation(self):
        hop = self.route()['hops'][0]
        hop['to_bubble'] = 88
        with self.assertRaisesRegex(RuntimeError, 'current bubble is 88'):
            require_loaded_support(hop, 88)
        require_loaded_support(hop, 200)

    def test_metadata_requires_a_real_bubble_index(self):
        for value in (-1, 1024, True, '200', None):
            with self.subTest(value=value):
                route = self.route()
                route['hops'][0]['required_loaded_bubble'] = value
                with self.assertRaisesRegex(ValueError, 'required_loaded_bubble'):
                    validate_route(route)

    def test_legacy_boundary_route_is_not_universally_prohibited(self):
        route = self.route()
        del route['hops'][0]['required_loaded_bubble']
        validate_route(route)
        require_loaded_support(route['hops'][0], 88)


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
