#!/usr/bin/env python3
"""Offline actual-main uncertainty/cleanup and sensitive-entry controls."""
import hashlib
import json
import math
import os
from pathlib import Path
import sys
import tempfile
import unittest
from unittest.mock import patch

HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(HERE))
sys.path.insert(0, str(HERE.parent / "f4-immediate001"))
sys.path.insert(0, str(HERE.parents[3] / "tools"))
import call_reference009 as caller
import sample_reference005 as sampler
from check_reference005 import Fixture

COHORT_OWNERS = [500, 501, 502, 503, 504]


class Clock:
    def __init__(self):
        self.value = 0

    def monotonic(self):
        return self.value

    def sleep(self, seconds):
        self.value += seconds


class Process:
    def __init__(self):
        self.waits = 0

    def poll(self):
        return None

    def wait(self, timeout):
        self.waits += 1
        return 0


class Recording:
    def __init__(self, *unused):
        self.finished = False

    def start(self):
        pass

    def check(self):
        pass

    def finish(self):
        self.finished = True


class BlockControls(unittest.TestCase):
    def test_pre_B_geometry_refuses_a_member_that_moved_into_the_new_region(self):
        sample = Fixture().sample()
        source = json.loads((HERE / "source001.json").read_text())
        areas = next(row["areas"] for row in source["parents"] if row["binding"]["index"] == 20)
        self.assertGreaterEqual(caller.sensitive_baseline(sample, COHORT_OWNERS, areas)["500"], 2)
        area = areas[0]
        center = [(low + high) / 2 for low, high in zip(area["minimum"], area["maximum"])]
        sample["member_positions"]["targets"][0]["position"] = center
        with self.assertRaisesRegex(RuntimeError, "every bound cohort member"):
            caller.sensitive_baseline(sample, COHORT_OWNERS, areas)

    def test_one_offscreen_outside_candidate_does_not_make_other_members_sensitive(self):
        sample = Fixture().sample()
        areas = next(row["areas"] for row in json.loads((HERE / "source001.json").read_text())["parents"]
                     if row["binding"]["index"] == 20)
        center = [(low + high) / 2 for low, high in zip(areas[0]["minimum"], areas[0]["maximum"])]
        for member in sample["member_positions"]["targets"][1:]:
            member["position"] = center
        with self.assertRaisesRegex(RuntimeError, "every bound cohort member"):
            caller.sensitive_baseline(sample, COHORT_OWNERS, areas)

    def test_incomplete_candidate_owner_list_refuses(self):
        with self.assertRaisesRegex(RuntimeError, "complete native cohort candidate set"):
            caller.sensitive_baseline(Fixture().sample(), [500], [])

    def test_nonfinite_member_position_refuses_before_any_request(self):
        for value in (math.nan, math.inf, -math.inf):
            with self.subTest(value=value):
                sample = Fixture().sample()
                sample["member_positions"]["targets"][0]["position"][0] = value
                with self.assertRaisesRegex(RuntimeError, "finite native cohort positions"):
                    caller.sensitive_baseline(sample, COHORT_OWNERS, [])

    def test_binding_snapshot_without_selected_assignment_is_not_sensitive(self):
        sample = Fixture().sample()
        sample["assignment_matches_cached_row"] = False
        with self.assertRaisesRegex(RuntimeError, "sensitive baseline"):
            caller.sensitive_baseline(sample, COHORT_OWNERS, [])

    def test_original_native_record_decoder_fixtures(self):
        elf = Path(os.environ.get("SABER_NATIVE_ELF",
                                  HERE.parents[3] / ".d1/ps3-capture-update/ca/EBOOT.elf"))
        decoder = caller.RecordDecoder(elf)
        fixture = json.loads((HERE / "native-decoder-fixture005.json").read_text())
        self.assertEqual([decoder.decode(row["record"])["attachment"] for row in fixture["records"]], [-1, 4])

    def run_actual_main_malformed_writer(self, *, marker_failure):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            (root / "probe").mkdir()
            (root / "evidence").mkdir()
            tools = root / "tools"
            tools.mkdir()
            proof = dict(pid=123, start_ticks=456, guardian=701,
                         environment_file=str(root / "environment.json"),
                         native_elf="mocked-only-for-main-control", client_container="owned-client",
                         container_binding="/run/evidence/binding.json", session_id="owned-primary",
                         source_digest="exact-source", binary_sha256="exact-binary")
            (root / "environment.json").write_text("{}\n")
            (root / "proof.json").write_text(json.dumps(proof))
            image = root / "view.png"
            image.write_bytes(b"independent original view fixture")
            view = dict(process=[123, 456], guardian=701, candidate_owners=COHORT_OWNERS,
                        cohort_region_visible=True, observed_unix=caller.time.time(),
                        image=str(image), image_sha256=hashlib.sha256(image.read_bytes()).hexdigest())
            (root / "view.json").write_text(json.dumps(view))
            output = root / "evidence/reference-control"
            sample = Fixture().sample()
            process = Process()
            recording = Recording()
            clock = Clock()
            requests = []
            # exchange is imported from the unchanged reviewed F4 support file.
            support = sys.modules[caller.exchange.__module__]
            real_replace = support.os.replace
            real_write_text = Path.write_text

            def launch(*unused, **kwargs):
                sample["start_unix"] = sample["end_unix"] = caller.time.time()
                (output / "samples.jsonl").write_text(json.dumps(dict(status="sample", **sample)) + "\n")
                return process

            def publish(source, destination):
                real_replace(source, destination)
                body = destination.read_bytes()
                request = json.loads(body)
                requests.append(request)
                receipt = dict(case_id=request["case_id"], request=request,
                               request_sha256=hashlib.sha256(body).hexdigest(),
                               binary_sha256="exact-binary", source_digest="exact-source",
                               status="observed" if request["action"] == "capture" else "written")
                if request["action"] == "capture":
                    receipt["result"] = {"baseline": {"ObjectiveAttachment": 4}}
                # A real-shaped written terminal without result is ambiguous.
                with (root / "probe/receipts.jsonl").open("a") as stream:
                    stream.write(json.dumps(receipt) + "\n")

            def write_text(path, value, *args, **kwargs):
                if marker_failure and path.suffix == ".stop":
                    raise OSError("injected stop marker failure")
                return real_write_text(path, value, *args, **kwargs)

            def screenshot(arguments, **unused):
                guest = arguments[-2]
                (output / Path(guest).name).write_bytes(b"mocked image; no visual claim")

            arguments = ["caller", "--root", str(root), "--proof", str(root / "proof.json"),
                         "--view", str(root / "view.json"), "--tools", str(tools), "--run-id", "control"]
            with patch.object(sys, "argv", arguments), patch.object(caller, "RecordDecoder"), \
                    patch.object(caller, "BoundedRecording", return_value=recording), \
                    patch.object(caller.subprocess, "Popen", side_effect=launch), \
                    patch.object(caller.subprocess, "run", side_effect=screenshot), \
                    patch.object(caller.time, "monotonic", side_effect=clock.monotonic), \
                    patch.object(caller.time, "sleep", side_effect=clock.sleep), \
                    patch.object(support.os, "replace", side_effect=publish), \
                    patch.object(Path, "write_text", new=write_text):
                caller.main()
            result = json.loads((output / "result.json").read_text())
            self.assertEqual(result["status"], "uncertain_write_no_retry")
            self.assertTrue(result["uncertain"])
            self.assertEqual([row["action"] for row in requests], ["capture", "publish"])
            self.assertTrue(recording.finished)
            self.assertEqual(process.waits, 1)
            return result

    def test_malformed_written_receipt_through_actual_main_never_restores_or_retries(self):
        self.run_actual_main_malformed_writer(marker_failure=False)

    def test_stop_marker_failure_does_not_skip_owned_sampler_or_recorder_cleanup(self):
        result = self.run_actual_main_malformed_writer(marker_failure=True)
        self.assertIn("injected stop marker failure", result["sampler_stop_marker_error"])

    def test_sampler_discards_only_exact_bracket_and_propagates_owner_loss(self):
        with tempfile.TemporaryDirectory() as directory:
            output = Path(directory) / "samples.jsonl"
            transient = sampler.reader.ObservationRefused("member goal changed during observation", {})
            fatal = sampler.reader.ObservationRefused("stale actor handle or different owning squad", {})
            values = [transient, {"start_unix": 1, "end_unix": 2}, fatal]
            with patch.object(sampler.reader, "sample", side_effect=values), \
                    patch.object(sampler.time, "sleep"), self.assertRaisesRegex(sampler.reader.ObservationRefused, "stale actor"):
                sampler.sample_loop(None, {}, output, 1, {})
            rows = [json.loads(line) for line in output.read_text().splitlines()]
            self.assertEqual([row["status"] for row in rows], ["discarded_goal_bracket", "sample", "refused"])

    def test_sampler_ninth_consecutive_coherence_miss_exceeds_bound(self):
        with tempfile.TemporaryDirectory() as directory:
            output = Path(directory) / "samples.jsonl"
            error = sampler.reader.ObservationRefused("assignment changed during observation", {})
            with patch.object(sampler.reader, "sample", side_effect=error), patch.object(sampler.time, "sleep"), \
                    self.assertRaisesRegex(RuntimeError, "miss bound exceeded"):
                sampler.sample_loop(None, {}, output, 1, {})
            self.assertEqual(len(output.read_text().splitlines()), 9)


if __name__ == "__main__":
    unittest.main(verbosity=2)
