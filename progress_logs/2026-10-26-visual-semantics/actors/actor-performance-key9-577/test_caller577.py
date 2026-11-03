"""Finite request filesystem, main-entry, and independent cleanup controls."""
import copy
import hashlib
import json
from pathlib import Path
import subprocess
import sys
import tempfile
import threading
import time
import unittest
from unittest.mock import patch

import request577 as request
import run577


def config(root):
    return dict(probe_dir=str(root / "probe"), trial_id="control577", character="200000000ef35ec8",
                process=[69, 123456], output_dir=str(root / "outputs"), report_path=str(root / "summary.json"),
                controller_lock=str(root / "controller.lock"), once_path=str(root / "window.once"))


def context():
    return dict(session_id="owned", catalog="exclusion-zone", activity="exclusion-zone", selection=193,
                generation=7, occurrence=2, epoch=0, current=dict(Index=144), character_key="200000000ef35ec8")


def actor():
    return dict(Generation=3, Unknown04=0, Unknown05=0, Enabled=True, Commands=None, Passengers=None,
                Route=dict(Unknown00=0, Unknown04=0, Unknown05=0, Unknown08=None,
                           Reference=dict(Registry=0x420903E4, Family=56, Index=67), Operation=0, Arguments=None))


def observation():
    return dict(qualified=True, source_sha256=request.NATIVE_SOURCE, finished_unix_milli=int(time.time()*1000),
                character="200000000ef35ec8", character_key=0x200000000EF35EC8, generation=3,
                actor_handle=0x12340004, owner=0x24680001, task_owner=0x24680001,
                effective_graph=0xCBFDCA32, task_index=6, current_task=-1, process=[69, 123456])


class RequestControls(unittest.TestCase):
    def setUp(self):
        self.pins = patch.multiple(request, BINARY="b"*64, SOURCE="s"*64)
        self.pins.start()
        self.addCleanup(self.pins.stop)

    def test_native_proof_is_exact_subset_and_fresh(self):
        c = dict(character="200000000ef35ec8", process=[69, 123456])
        previous = dict(committed=dict(actor=actor()))
        value = observation()
        value["reads"] = ["not sent to the typed server decoder"]
        self.assertEqual(set(request.publish_native(c, value, previous)), set(request.NATIVE_FIELDS))
        for key, replacement in (("finished_unix_milli", int(time.time()*1000)-251),
                                 ("character_key", 0x200000000EF35EC9), ("current_task", 6),
                                 ("task_owner", 0x24680002), ("source_sha256", "foreign")):
            changed = dict(value, **{key: replacement})
            with self.subTest(key=key), self.assertRaises(RuntimeError):
                request.publish_native(c, changed, previous)

    def test_foreign_active_file_is_never_overwritten(self):
        with tempfile.TemporaryDirectory() as d:
            root = Path(d)
            c = config(root)
            Path(c["probe_dir"]).mkdir()
            active = Path(c["probe_dir"]) / "request.json"
            active.write_bytes(b'{"case_id":"expired foreign capture"}\n')
            before = active.read_bytes()
            with self.assertRaisesRegex(RuntimeError, "foreign/unterminated"):
                request.send(c, "inspect")
            self.assertEqual(before, active.read_bytes())
            self.assertEqual(list((active.parent / "requests").glob("*.json")), [])

    def test_actual_request_refusal_is_terminal_and_cannot_be_resent(self):
        with tempfile.TemporaryDirectory() as d:
            root = Path(d)
            c = config(root)
            probe = Path(c["probe_dir"])
            probe.mkdir()
            errors = []

            def server():
                try:
                    until = time.monotonic() + 2
                    while not (probe / "request.json").exists():
                        if time.monotonic() >= until:
                            raise RuntimeError("caller did not publish")
                        time.sleep(.002)
                    raw = (probe / "request.json").read_bytes()
                    value = json.loads(raw)
                    row = dict(request=request.echo(value), request_sha256=hashlib.sha256(raw).hexdigest(),
                               binary_sha256=request.BINARY, source_digest=request.SOURCE,
                               status="refused", result=context())
                    (probe / "receipt.jsonl").write_text(json.dumps(row) + "\n")
                except BaseException as error:
                    errors.append(error)

            worker = threading.Thread(target=server)
            worker.start()
            with self.assertRaisesRegex(RuntimeError, "terminal refused"):
                request.send(c, "inspect")
            worker.join()
            self.assertEqual(errors, [])
            before = (probe / "request.json").read_bytes()
            with self.assertRaisesRegex(RuntimeError, "already attempted"):
                request.send(c, "inspect")
            self.assertEqual(before, (probe / "request.json").read_bytes())
            self.assertTrue((probe / "requests/inspect.receipt.json").exists())

    def test_task_scope_and_retirement_follow_actual_retained_authority(self):
        before = dict(actor=actor(), parent={"Generation": 1}, player={}, effective={}, lifetime={}, mission={})
        after = copy.deepcopy(before)
        after["actor"]["Commands"] = dict(Revision=1, StartingCursor=0, Entries=[dict(
            Key=dict(Unknown00=0x07EBF354, Unknown04=0x5783B29A, Unknown08=0x811C9DC5,
                     Reference=dict(Registry=0x811C9DC5, Family=-1, Index=-1), Unknown14=-1, Unknown15=0),
            Value=dict(Schema=0x808007B3))])
        payload = dict(action="publish")
        result = dict(context(), before=before, requested=after, committed=copy.deepcopy(after),
                      parent_after_setup=before["parent"])
        row = dict(request=request.echo(payload), request_sha256="digest", binary_sha256=request.BINARY,
                   source_digest=request.SOURCE, status="written", result=result)
        c = dict(character="200000000ef35ec8")
        request.validate(row, payload, "digest", c)
        for mutation in (lambda a: a.update(Generation=4),
                         lambda a: a["Commands"]["Entries"][0]["Key"].update(Unknown04=0x7D0D39A9)):
            changed = copy.deepcopy(row)
            mutation(changed["result"]["requested"]["actor"])
            mutation(changed["result"]["committed"]["actor"])
            with self.assertRaises(RuntimeError):
                request.validate(changed, payload, "digest", c)
        retired = copy.deepcopy(after)
        retired["actor"].update(Generation=4, Enabled=False)
        payload = dict(action="restore")
        row.update(request=request.echo(payload), result=dict(context(), before=after, requested=retired,
                   committed=copy.deepcopy(retired), parent_after_setup=after["parent"]))
        request.validate(row, payload, "digest", c)


class WindowControls(unittest.TestCase):
    def test_existing_report_is_preserved_even_when_preflight_refuses(self):
        with tempfile.TemporaryDirectory() as d:
            root = Path(d)
            window = run577.Window(config(root))
            window.report.write_text("prior immutable receipt\n")
            with self.assertRaises(FileExistsError):
                window.save()
            self.assertEqual(window.report.read_text(), "prior immutable receipt\n")

    def test_actual_subprocess_stderr_is_preserved(self):
        with tempfile.TemporaryDirectory() as d:
            root = Path(d)
            window = run577.Window(config(root))
            window.output.mkdir()
            with self.assertRaisesRegex(RuntimeError, "returned 7"):
                window.command([sys.executable, "-c", "import sys;print('precise failure',file=sys.stderr);sys.exit(7)"], "failure")
            self.assertEqual((window.output / "failure.stderr").read_text(), "precise failure\n")

    def test_real_main_is_once_and_missing_output_refuses_before_docker(self):
        with tempfile.TemporaryDirectory() as d:
            root = Path(d)
            c = config(root)
            c.update(binary_sha256=request.BINARY, source_digest=request.SOURCE, binary_path=str(root / "missing"))
            path = root / "config.json"
            path.write_text(json.dumps(c))
            with patch.object(sys, "argv", ["run577.py", "--config", str(path)]), \
                    patch.object(subprocess, "run", side_effect=AssertionError("no Docker before preflight")):
                with self.assertRaises(FileNotFoundError):
                    run577.main()
                self.assertIn("FileNotFoundError", json.loads((root / "summary.json").read_text())["primary_error"])
                with self.assertRaises(FileExistsError):
                    run577.main()

    def test_uncertain_publish_closes_without_resend_and_preserves_primary(self):
        with tempfile.TemporaryDirectory() as d:
            root = Path(d)
            c = config(root)
            archive = Path(c["probe_dir"]) / "requests"
            archive.mkdir(parents=True)
            (archive / "setup.receipt.json").write_text("{}")
            window = run577.Window(c)
            calls = []

            def send(label, native=None):
                calls.append(label)
                if label == "setup":
                    return dict(committed=dict(actor=actor()))
                if label == "task6":
                    (archive / "task6.json").write_text("{}")
                    raise RuntimeError("actual terminal absent")

            def close():
                calls.append("close")
                raise RuntimeError("separate close failure")

            with patch.object(window, "preflight"), patch.object(window, "start_recorder"), \
                    patch.object(window, "observe", return_value={}), patch.object(window, "frame", return_value={}), \
                    patch.object(window, "sample", return_value={}), patch.object(window, "lifetime", return_value=()), \
                    patch.object(window, "send", side_effect=send), \
                    patch.object(window, "stop_recorder", side_effect=RuntimeError("separate recorder failure")), \
                    patch.object(window, "close", side_effect=close):
                with self.assertRaisesRegex(RuntimeError, "actual terminal absent"):
                    window.execute()
            self.assertEqual(calls, ["inspect", "capture", "setup", "task6", "close"])
            result = json.loads(Path(c["report_path"]).read_text())
            self.assertFalse(result["all_owned_closed"])
            self.assertEqual(result["primary_error"], "RuntimeError('actual terminal absent')")
            self.assertTrue(any(r["stage"] == "typed-retirement" and "skipped" in r for r in result["cleanup"]))
            self.assertEqual(sum("error" in r for r in result["cleanup"]), 2)


if __name__ == "__main__":
    unittest.main()
