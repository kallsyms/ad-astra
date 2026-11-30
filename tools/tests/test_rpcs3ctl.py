"""Tests for rpcs3ctl launch preflight, emulation state, runtime logs, and process checks."""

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
import rpcs3_memory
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
            rpcs3=str(self.binary),
            boot_path=str(self.boot),
            game_id=None,
            headless=False,
            gui=False,
            fullscreen=False,
            input_config=None,
            user_id=None,
            extra_arg=None,
            log=str(self.root / "output/start.log"),
            wait_pine=1,
            port=28012,
        )
        self.process = mock.Mock(pid=12345)
        self.process.poll.return_value = None
        self.client = mock.Mock()
        self.client.status.return_value = {"status": "running"}
        self.client.query_string.side_effect = {
            "title": "Destiny",
            "id": "NPUB31202",
            "version": "custom",
            "game-version": "01.24",
        }.__getitem__
        self.client.snapshot.return_value = {"error": "not available"}
        self.output = io.StringIO()
        for name, value in (("STATE_DIR", self.state), ("PID_FILE", self.pid)):
            patcher = mock.patch.object(ctl, name, value)
            patcher.start()
            self.addCleanup(patcher.stop)

    def run_start(self, times):
        with (
            mock.patch.object(ctl.subprocess, "Popen", return_value=self.process) as popen,
            mock.patch.object(ctl, "PineClient", return_value=self.client) as pine,
            mock.patch.object(ctl.time, "time", side_effect=times),
            mock.patch.object(ctl.time, "sleep"),
            contextlib.redirect_stdout(self.output),
        ):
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
        with (
            mock.patch.object(ctl.os, "access", return_value=False),
            mock.patch.object(ctl.subprocess, "Popen") as popen,
        ):
            with self.assertRaises(PermissionError):
                ctl.cmd_start(self.args)
        popen.assert_not_called()

    def test_actual_output_directory_failure_refuses_before_popen(self):
        with (
            mock.patch.object(
                ctl, "check_launch_output_directory", side_effect=PermissionError("output owner")
            ),
            mock.patch.object(ctl.subprocess, "Popen") as popen,
        ):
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

        with (
            mock.patch.object(ctl.os, "open", side_effect=deny_pid),
            mock.patch.object(ctl.subprocess, "Popen") as popen,
        ):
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

        with (
            mock.patch.object(ctl.subprocess, "Popen", side_effect=spawn),
            contextlib.redirect_stdout(self.output),
        ):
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
        environment = {
            "QT_QPA_PLATFORM_PLUGIN_PATH": "/configured/plugins",
            "CUSTOM_IMAGE_VALUE": "retained",
        }
        with mock.patch.object(ctl, "launch_env_for_rpcs3", return_value=(environment, {})):
            result, popen, _ = self.run_start([100, 100])
        self.assertEqual(result, 0)
        self.assertEqual(
            popen.call_args.args[0],
            [str(self.binary), "--no-gui", "--input-config", "Default", str(self.boot)],
        )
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


class EmulationStateTests(unittest.TestCase):
    def invoke(self, states, windows="17\n", title="Destiny [NPUB31202]"):
        client = mock.Mock()
        client.status.side_effect = [{"status": state} for state in states]
        client.query_string.return_value = "NPUB31202"
        with (
            mock.patch.object(ctl.sys, "platform", "linux"),
            mock.patch.dict(ctl.os.environ, DISPLAY=":99"),
            mock.patch.object(ctl, "read_pid", return_value=123),
            mock.patch.object(ctl, "PineClient", return_value=client),
            mock.patch.object(
                ctl.subprocess, "check_output", side_effect=[windows, title]
            ) as query,
            mock.patch.object(ctl.subprocess, "run") as run,
            contextlib.redirect_stdout(io.StringIO()),
        ):
            result = ctl.cmd_emulation_state(
                argparse.Namespace(port=28012, emulation_state="paused")
            )
            return result, query.call_args_list, run.call_args_list

    def test_idempotent_does_not_toggle(self):
        result, queries, commands = self.invoke(["paused"])
        self.assertEqual(result, 0)
        self.assertEqual(queries, [])
        self.assertEqual(commands, [])

    def test_targets_tracked_game_then_verifies_state(self):
        result, queries, commands = self.invoke(["running", "paused"])
        self.assertEqual(result, 0)
        self.assertIn("123", queries[0].args[0])
        self.assertEqual(len(commands), 1)
        self.assertEqual(
            commands[0].args[0],
            ["xdotool", "windowfocus", "--sync", "17", "key", "--clearmodifiers", "ctrl+p"],
        )

    def test_rejects_unrelated_window(self):
        with self.assertRaisesRegex(RuntimeError, "found 0"):
            self.invoke(["running"], title="Unrelated desktop window")

    def test_rejects_shutdown(self):
        with self.assertRaisesRegex(RuntimeError, "not running or paused"):
            self.invoke(["shutdown"])


class RuntimeLogTests(unittest.TestCase):
    def test_explicit_profile_log_overrides_legacy_cache(self):
        with mock.patch.dict(
            os.environ,
            {
                "RPCS3_RUNTIME_LOG": "/run/.config/rpcs3/RPCS3.log",
                "XDG_CACHE_HOME": "/another-client/cache",
            },
        ):
            self.assertEqual(
                ctl.rpcs3_runtime_log_path(),
                Path("/run/.config/rpcs3/RPCS3.log"),
            )

    def test_unconfigured_linux_profile_retains_existing_cache_rule(self):
        with (
            mock.patch.dict(os.environ, {"XDG_CACHE_HOME": "/trial/cache"}, clear=True),
            mock.patch.object(ctl.sys, "platform", "linux"),
        ):
            self.assertEqual(
                ctl.rpcs3_runtime_log_path(),
                Path("/trial/cache/rpcs3/RPCS3.log"),
            )

    def test_snapshot_default_and_explicit_argument_use_selected_log(self):
        with mock.patch.dict(
            os.environ,
            {"RPCS3_RUNTIME_LOG": "/run/.config/rpcs3/RPCS3.log"},
        ):
            parser = argparse.ArgumentParser()
            rpcs3_memory.configure(parser.add_subparsers(dest="command"))
            args = parser.parse_args(["memory", "snapshot", "--output-dir", "trial"])
            self.assertEqual(args.rpcs3_log, "/run/.config/rpcs3/RPCS3.log")
            args = parser.parse_args(
                [
                    "memory",
                    "snapshot",
                    "--output-dir",
                    "trial",
                    "--rpcs3-log",
                    "/explicit/log",
                ]
            )
            self.assertEqual(args.rpcs3_log, "/explicit/log")


class ProcessTests(unittest.TestCase):
    def test_linux_zombie_is_not_a_live_emulator(self):
        with (
            mock.patch("rpcs3ctl.sys.platform", "linux"),
            mock.patch("rpcs3ctl.os.kill"),
            mock.patch("rpcs3ctl.Path.read_text") as read,
        ):
            read.return_value = "6405 (rpcs3) Z 1 0 0"
            self.assertFalse(ctl.pid_alive(6405))
            read.return_value = "6405 (rpcs3) S 1 0 0"
            self.assertTrue(ctl.pid_alive(6405))
            read.side_effect = FileNotFoundError
            self.assertFalse(ctl.pid_alive(6405))


if __name__ == "__main__":
    unittest.main()
