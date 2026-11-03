"""Actual-main controls for fixed ordering, uncertain writes and cleanup."""

import copy
import hashlib
import json
from pathlib import Path
import sys
import tempfile
import unittest
from unittest.mock import patch

import call_placement006 as caller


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
    def __init__(self):
        self.finished = False

    def start(self):
        pass

    def check(self):
        pass

    def finish(self):
        self.finished = True


class MainControls(unittest.TestCase):
    def run_block(self, failure=None, stop_failure=False):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            (root / "probe").mkdir()
            (root / "evidence").mkdir()
            (root / "tools").mkdir()
            captured = dict(Generation=1, SpawnSeed=47, DesiredMemberCounts=[5, 0],
                            PlacementSource=dict(caller.NULL), ObjectiveAttachment=4, Unknown68=6,
                            AIObjective=dict(Registry=0x4C63792C, Family=3, Index=22))
            binding = dict(pid=123, process=[123, 456], guardian=701, character="2000000021f35ec8",
                           captured_authority=captured)
            (root / "binding.json").write_text(json.dumps(binding))
            proof = dict(pid=123, binding_file=str(root / "binding.json"),
                         environment_file=str(root / "environment.json"),
                         native_elf="mocked-main-control-only", client_container="owned-client",
                         container_binding="/run/binding.json", session_id="owned-primary",
                         source_digest="exact-source", binary_sha256="exact-binary",
                         observer_directory="/run/observers/actors/squad-placement-seed004",
                         observer_pythonpath="/run/tools:/run/observers")
            (root / "environment.json").write_text("{}")
            (root / "proof.json").write_text(json.dumps(proof))
            image = root / "view.png"
            image.write_bytes(b"reviewed view mock; no visual claim")
            view = dict(process=binding["process"], guardian=701, placement_regions_observed=["24", "25", "27"],
                        observed_unix=caller.time.time(), image=str(image),
                        image_sha256=hashlib.sha256(image.read_bytes()).hexdigest())
            (root / "view.json").write_text(json.dumps(view))
            output = root / "evidence/placement-control"
            requests, current = [], [0]
            process, recording, clock = Process(), Recording(), Clock()
            support = sys.modules[caller.exchange.__module__]
            replace, write_text = support.os.replace, Path.write_text

            def sample(step):
                state = caller.expected_native(captured, step)
                rows = {}
                positions = {"24": [[90, -107, 9]], "25": [[71, -85, 6]],
                             "27": [[25, -75, 4], [25, -75, 4], [71, -85, 6], [71, -85, 6]]}
                for key, points in positions.items():
                    rows[key] = [dict(position=point, flags_hex="00000000", match_hash="811c9dc5", cache_mask=1)
                                 for point in points]
                count = state["DesiredMemberCounts"][0]
                targets = []
                if count == 1:
                    leg = (step - 1) // 2
                    chosen = rows[str(caller.DONORS[leg])]
                    seed, scores = caller.SEEDS[leg], []
                    for _ in chosen:
                        seed = (seed * 1664525 + 1013904223) & 0xFFFFFFFF
                        scores.append(seed >> 16)
                    point = chosen[min(range(len(chosen)), key=scores.__getitem__)]["position"]
                    targets = [dict(owner=500 + step, actor_handle=f"{500 + step:08x}", position=point)]
                return dict(status="sample", start_unix=caller.time.time(), end_unix=caller.time.time(),
                            generation_applied=True, authority=state, region_lists=rows,
                            member_positions=dict(member_count=count, targets=targets, unresolved=[]))

            def append_sample():
                with (output / "samples-0.jsonl").open("a") as stream:
                    stream.write(json.dumps(sample(current[0])) + "\n")

            def launch(*unused, **kwargs):
                append_sample()
                return process

            def publish(source, destination):
                replace(source, destination)
                body = destination.read_bytes()
                request = json.loads(body)
                requests.append(request)
                step = request.get("value", 13 if request["action"] == "restore" else 0)
                if step == 2 and failure == "read-error":
                    raise OSError("injected post-visible I/O failure")
                receipt = dict(case_id=request["case_id"], request=request,
                               request_sha256=hashlib.sha256(body).hexdigest(), source_digest="exact-source",
                               binary_sha256="exact-binary", status="observed" if step == 0 else "written")
                if step == 2 and failure == "malformed-written":
                    pass  # Real-shaped terminal status without result is ambiguous.
                elif step == 2 and failure == "explicit-nonwrite":
                    receipt.update(status="rejected", result=None, error="known prepublication refusal",
                                   started_unix_milli=1, finished_unix_milli=2)
                else:
                    receipt["result"] = dict(committed=caller.expected_native(captured, step),
                                              epoch=1, sensor_sequence_after=step + 1)
                    current[0] = step
                    append_sample()
                with (root / "probe/receipts.jsonl").open("a") as stream:
                    stream.write(json.dumps(receipt) + "\n")

            def decode(record):
                state = caller.expected_native(captured, current[0])
                return dict(generation=state["Generation"], seed=state["SpawnSeed"],
                            counts=state["DesiredMemberCounts"], attachment=state["ObjectiveAttachment"],
                            selector=6, placement_present=True, placement_source=state["PlacementSource"],
                            AIObjective=state["AIObjective"])

            def write(path, value, *args, **kwargs):
                if stop_failure and path.suffix == ".stop":
                    raise OSError("injected stop marker failure")
                return write_text(path, value, *args, **kwargs)

            def screenshot(arguments, **kwargs):
                if arguments[-1] == "--full-screen":
                    (output / Path(arguments[-2]).name).write_bytes(b"mock screenshot")

            arguments = ["caller", "--root", str(root), "--proof", str(root / "proof.json"),
                         "--view", str(root / "view.json"), "--tools", str(root / "tools"), "--run-id", "control"]
            with patch.object(sys, "argv", arguments), patch.object(caller, "RecordDecoder") as decoder, \
                    patch.object(caller, "BoundedRecording", return_value=recording), \
                    patch.object(caller.subprocess, "Popen", side_effect=launch), \
                    patch.object(caller.subprocess, "run", side_effect=screenshot), \
                    patch.object(caller.time, "monotonic", side_effect=clock.monotonic), \
                    patch.object(caller.time, "sleep", side_effect=clock.sleep), \
                    patch.object(support.os, "replace", side_effect=publish), \
                    patch.object(Path, "write_text", new=write), \
                    patch.object(caller, "written_frame", return_value=dict(record={}, frame_ts=0)):
                decoder.return_value.decode.side_effect = decode
                if failure:
                    with self.assertRaises(RuntimeError):
                        caller.main()
                else:
                    caller.main()
            result = json.loads((output / "block006.json").read_text())
            self.assertTrue(recording.finished)
            self.assertEqual(process.waits, 1)
            return result, requests

    def test_complete_actual_main_is_exactly_six_legs_then_restore(self):
        result, requests = self.run_block()
        self.assertEqual(result["status"], "completed")
        self.assertEqual([request.get("value") for request in requests[1:-1]], list(range(1, 13)))
        self.assertEqual(requests[-1]["action"], "restore")
        self.assertEqual(result["last_accepted_step"], 13)
        self.assertEqual(len(result["legs"]), 6)

    def test_malformed_written_after_accepted_retirement_never_restores(self):
        result, requests = self.run_block("malformed-written")
        self.assertEqual(result["status"], "uncertain_write_no_retry")
        self.assertEqual(result["last_accepted_step"], 1)
        self.assertEqual([request["action"] for request in requests], ["capture", "publish", "publish"])

    def test_post_visible_io_error_never_restores(self):
        result, requests = self.run_block("read-error")
        self.assertTrue(result["uncertain"])
        self.assertEqual(len(requests), 3)

    def test_known_zero_write_refusal_permits_only_captured_restoration(self):
        result, requests = self.run_block("explicit-nonwrite")
        self.assertEqual([request["action"] for request in requests], ["capture", "publish", "publish", "restore"])
        self.assertEqual(result["last_accepted_step"], 13)
        self.assertFalse(result["uncertain"])

    def test_stop_marker_failure_preserves_sampler_and_recording_cleanup(self):
        result, _ = self.run_block("malformed-written", stop_failure=True)
        self.assertIn("injected stop marker failure", result["stop_marker_error"])


if __name__ == "__main__":
    unittest.main()
