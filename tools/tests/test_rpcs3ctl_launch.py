"""Launch preflight/status controls without starting RPCS3 or using PINE."""

import argparse
import contextlib
import io
import os
from pathlib import Path
import sys
import tempfile
import unittest
from unittest import mock

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
import rpcs3ctl as ctl


class LaunchTests(unittest.TestCase):
    def setUp(self):
        self.temporary = tempfile.TemporaryDirectory(prefix="rpcs3-launch-test-")
        self.addCleanup(self.temporary.cleanup)
        self.root = Path(self.temporary.name)
        self.binary = self.root / "rpcs3"
        self.binary.write_text("test placeholder; never executed\n")
        self.binary.chmod(0o700)
        self.boot = self.root / "game.elf"
        self.boot.write_bytes(b"test boot placeholder")
        self.state = self.root / "state"
        self.pid = self.state / "rpcs3.pid"
        self.args = argparse.Namespace(
            rpcs3=str(self.binary), boot_path=str(self.boot), game_id=None,
            headless=False, gui=False, fullscreen=False, input_config=None,
            user_id=None, extra_arg=None, log=str(self.root / "output/start.log"),
            wait_pine=1, port=28012)
        self.process = mock.Mock(pid=12345)
        self.process.poll.return_value = None
        self.client = mock.Mock()
        self.client.status.return_value = {"status": "running"}
        self.client.query_string.side_effect = {
            "title": "Destiny", "id": "NPUB31202", "version": "custom",
            "game-version": "01.24"}.__getitem__
        self.client.snapshot.return_value = {"error": "not available"}
        self.output = io.StringIO()
        for name, value in (("STATE_DIR", self.state), ("PID_FILE", self.pid)):
            patcher = mock.patch.object(ctl, name, value)
            patcher.start()
            self.addCleanup(patcher.stop)

    def run_start(self, times):
        with mock.patch.object(ctl.subprocess, "Popen", return_value=self.process) as popen, \
                mock.patch.object(ctl, "PineClient", return_value=self.client) as pine, \
                mock.patch.object(ctl.time, "time", side_effect=times), \
                mock.patch.object(ctl.time, "sleep"), contextlib.redirect_stdout(self.output):
            result = ctl.cmd_start(self.args)
        return result, popen, pine

    def test_missing_explicit_binary_and_boot_refuse_before_popen(self):
        for field in ("rpcs3", "boot_path"):
            with self.subTest(field=field):
                original = getattr(self.args, field)
                setattr(self.args, field, str(self.root / "absent"))
                with mock.patch.object(ctl.subprocess, "Popen") as popen:
                    with self.assertRaises(FileNotFoundError):
                        ctl.cmd_start(self.args)
                popen.assert_not_called()
                self.assertFalse(self.pid.exists())
                setattr(self.args, field, original)

    def test_nonexecutable_binary_refuses_before_popen(self):
        with mock.patch.object(ctl.os, "access", return_value=False), \
                mock.patch.object(ctl.subprocess, "Popen") as popen:
            with self.assertRaises(PermissionError):
                ctl.cmd_start(self.args)
        popen.assert_not_called()

    def test_actual_output_directory_failure_refuses_before_popen(self):
        with mock.patch.object(ctl, "check_launch_output_directory", side_effect=PermissionError("output owner")), \
                mock.patch.object(ctl.subprocess, "Popen") as popen:
            with self.assertRaisesRegex(PermissionError, "output owner"):
                ctl.cmd_start(self.args)
        popen.assert_not_called()
        self.assertFalse(self.pid.exists())

    def test_output_probe_writes_flushes_and_removes_its_canary(self):
        directory = self.root / "actual-output"
        ctl.check_launch_output_directory(directory)
        self.assertEqual(list(directory.iterdir()), [])

    def test_unwritable_existing_pid_refuses_before_spawn_and_preserves_contents(self):
        self.state.mkdir()
        original = b"87654321\n"
        self.pid.write_bytes(original)
        original_open = os.open

        def deny_pid(path, flags, *args, **kwargs):
            if Path(path) == self.pid:
                raise PermissionError("PID target owner")
            return original_open(path, flags, *args, **kwargs)

        with mock.patch.object(ctl.os, "open", side_effect=deny_pid), \
                mock.patch.object(ctl.subprocess, "Popen") as popen:
            with self.assertRaisesRegex(PermissionError, "PID target owner"):
                ctl.cmd_start(self.args)
        popen.assert_not_called()
        self.assertEqual(self.pid.read_bytes(), original)
        self.assertEqual(list(self.state.iterdir()), [self.pid])

    def test_writable_existing_pid_contents_survive_preflight_until_spawn(self):
        self.state.mkdir()
        original = b"87654321\n"
        self.pid.write_bytes(original)
        self.args.wait_pine = 0

        def spawn(*args, **kwargs):
            self.assertEqual(self.pid.read_bytes(), original)
            return self.process

        with mock.patch.object(ctl.subprocess, "Popen", side_effect=spawn), \
                contextlib.redirect_stdout(self.output):
            self.assertEqual(ctl.cmd_start(self.args), 0)
        self.assertEqual(self.pid.read_text(), "12345\n")

    def test_nonregular_existing_pid_refuses_before_spawn(self):
        self.pid.mkdir(parents=True)
        with mock.patch.object(ctl.subprocess, "Popen") as popen:
            with self.assertRaisesRegex(ValueError, "not a regular file"):
                ctl.cmd_start(self.args)
        popen.assert_not_called()
        self.assertTrue(self.pid.is_dir())

    def test_early_child_exit_is_failure_without_waiting_for_pine(self):
        self.process.poll.return_value = 42
        result, _, _ = self.run_start([100, 100])
        self.assertEqual(result, 1)
        self.assertIn('"exit_code": 42', self.output.getvalue())
        self.client.status.assert_not_called()
        self.process.terminate.assert_not_called()
        self.process.kill.assert_not_called()

    def test_timeout_is_failure_and_preserves_live_owned_process(self):
        self.client.status.side_effect = ConnectionError("PINE unavailable")
        result, _, _ = self.run_start([100, 100, 102])
        self.assertEqual(result, 1)
        self.assertIn("PINE startup timed out", self.output.getvalue())
        self.assertEqual(self.pid.read_text(), "12345\n")
        self.process.terminate.assert_not_called()
        self.process.kill.assert_not_called()

    def test_child_exit_during_pine_handshake_is_still_failure(self):
        self.process.poll.side_effect = [None, 42]
        result, _, _ = self.run_start([100, 100])
        self.assertEqual(result, 1)
        self.assertIn('"exit_code": 42', self.output.getvalue())
        self.client.status.assert_called_once()
        self.process.terminate.assert_not_called()
        self.process.kill.assert_not_called()

    def test_success_preserves_command_environment_and_default_input_profile(self):
        environment = {"QT_QPA_PLATFORM_PLUGIN_PATH": "/configured/plugins", "CUSTOM_IMAGE_VALUE": "retained"}
        with mock.patch.object(ctl, "launch_env_for_rpcs3", return_value=(environment, {})):
            result, popen, _ = self.run_start([100, 100])
        self.assertEqual(result, 0)
        self.assertEqual(popen.call_args.args[0], [str(self.binary), "--no-gui", "--input-config", "Default", str(self.boot)])
        self.assertIs(popen.call_args.kwargs["env"], environment)
        self.assertIn('"id": "NPUB31202"', self.output.getvalue())
        self.assertEqual(self.pid.read_text(), "12345\n")

    def test_no_wait_and_existing_directory_boot_keep_normal_semantics(self):
        directory = self.root / "disc-directory"
        directory.mkdir()
        self.args.boot_path = str(directory)
        self.args.wait_pine = 0
        result, popen, pine = self.run_start([])
        self.assertEqual(result, 0)
        self.assertEqual(popen.call_args.args[0][-1], str(directory))
        pine.assert_not_called()
        self.process.poll.assert_not_called()

    def test_no_wait_game_id_boot_is_retained(self):
        self.args.boot_path = None
        self.args.game_id = "NPUB31202"
        self.args.wait_pine = 0
        result, popen, pine = self.run_start([])
        self.assertEqual(result, 0)
        self.assertEqual(popen.call_args.args[0][-1], "%RPCS3_GAMEID%:NPUB31202")
        pine.assert_not_called()


if __name__ == "__main__":
    unittest.main()
