"""Actual-main controls for fixed ordering, uncertain writes and cleanup."""

import copy
import hashlib
import json
from pathlib import Path
import sys
import tempfile
import unittest
from unittest.mock import patch

import call_visible104 as caller


class Clock:
    def __init__(self):
        self.value = 0

    def monotonic(self):
        return self.value

    def sleep(self, seconds):
        self.value += seconds
        if hasattr(self, "on_sleep"):
            self.on_sleep()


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


class RetainedGeometryControls(unittest.TestCase):
    def fixture(self):
        return json.loads(Path(__file__).with_name("geometry076.json").read_text())

    def test_actual_owned_member_and_camera_geometry_substage(self):
        fixture = self.fixture()
        sample, expected = fixture["sample"], fixture["expected_member"]
        member = caller.owned_member(sample, expected)
        result = caller.camera_relationship(sample, member)
        self.assertEqual(member, expected)
        self.assertGreater(result["distance_metres"], 42)
        self.assertLess(result["distance_metres"], 44)
        self.assertGreater(result["forward_depth_metres"], 31)
        self.assertLess(result["forward_depth_metres"], 33)
        self.assertGreater(result["feet_ray_separation_radians"], 0.7)
        self.assertLess(result["feet_ray_separation_radians"], 0.8)

    def test_actual_native_member_cannot_be_replaced_by_guardian_or_foreign_handle(self):
        fixture = self.fixture()
        for field, value in (("owner", fixture["sample"]["guardian"]), ("actor_handle", "00000001")):
            with self.subTest(field=field):
                expected = dict(fixture["expected_member"], **{field: value})
                with self.assertRaisesRegex(RuntimeError, "exact newly allocated member"):
                    caller.owned_member(fixture["sample"], expected)

    def test_missing_member_token_does_not_qualify_image_identity(self):
        fixture = self.fixture()
        expected = dict(fixture["expected_member"])
        del expected["member_token"]
        with self.assertRaisesRegex(RuntimeError, "complete allocated identity"):
            caller.owned_member(fixture["sample"], expected)


class MainControls(unittest.TestCase):
    def run_block(self, failure=None, stop_failure=False, ram_output=False):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            (root / "probe").mkdir()
            (root / "evidence").mkdir()
            (root / "tools").mkdir()
            observations = root / "observationsRAM" if ram_output else root / "evidence"
            observations.mkdir(exist_ok=True)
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
                         observer_pythonpath="/run/tools:/run/observers",
                         host_observation_directory=str(observations),
                         container_observation_directory="/run/observations" if ram_output else "/run/evidence")
            (root / "environment.json").write_text("{}")
            (root / "proof.json").write_text(json.dumps(proof))
            image = root / "view.png"
            image.write_bytes(b"reviewed view mock; no visual claim")
            view = dict(process=binding["process"], guardian=701, placement_regions_observed=["24", "25", "27"],
                        observed_unix=caller.time.time(), image=str(image),
                        image_sha256=hashlib.sha256(image.read_bytes()).hexdigest())
            (root / "view.json").write_text(json.dumps(view))
            output = observations / "placement-control"
            requests, current = [], [0]
            view_angle, image_drift = [0.5], [False]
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
                    targets = [dict(owner=500 + step + int(image_drift[0]), actor_handle=f"{500 + step:08x}",
                                    member_token=f"{1000 + step:08x}", entity_address=0x60001000 + step * 128,
                                    position=point)]
                return dict(status="sample", start_unix=caller.time.time(), end_unix=caller.time.time(),
                            generation_applied=True, authority=state, region_lists=rows,
                            living=dict(actor=dict(angles=[view_angle[0], 0],
                                camera=dict(position=[52.7, -128.8, 5.94],
                                            forward=[caller.math.cos(view_angle[0]), caller.math.sin(view_angle[0]), 0],
                                            up=[0, 0, 1]))),
                            member_positions=dict(member_count=count, targets=targets, unresolved=[]))

            def append_sample():
                with (output / "samples-0.jsonl").open("a") as stream:
                    stream.write(json.dumps(sample(current[0])) + "\n")

            clock.on_sleep = append_sample

            def launch(*unused, **kwargs):
                append_sample()
                return process

            def publish(source, destination):
                replace(source, destination)
                body = destination.read_bytes()
                request = json.loads(body)
                requests.append(request)
                step = request.get("value", 7 if request["action"] == "restore" else 0)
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
                    image_drift[0] = failure == "image-owner"
                    append_sample()
                elif "actor" in arguments and "--angles" in arguments:
                    if failure == "camera-owner":
                        raise caller.subprocess.CalledProcessError(1, arguments, stderr="player lifetime changed")
                    if failure == "optional-frame" and current[0] % 2 == 0 and current[0] not in (0, 7):
                        raise caller.subprocess.CalledProcessError(1, arguments, stderr="post-write verification failed: camera did not settle at the requested orientation")
                    view_angle[0] = float(arguments[arguments.index("--angles") + 1])
                    append_sample()
                elif "right" in arguments and "--x" in arguments:
                    axis = float(arguments[arguments.index("--x") + 1])
                    seconds = float(arguments[arguments.index("--duration") + 1])
                    view_angle[0] -= axis * seconds * 3
                    append_sample()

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
                if failure and failure != "optional-frame":
                    with self.assertRaises((RuntimeError, caller.subprocess.CalledProcessError)):
                        caller.main()
                else:
                    caller.main()
            result = json.loads((output / "block006.json").read_text())
            if ram_output:
                self.assertFalse((root / "evidence/placement-control").exists())
                self.assertTrue((root / "probe/receipts.jsonl").is_file())
            self.assertTrue(recording.finished)
            self.assertEqual(process.waits, 1)
            return result, requests

    def test_complete_actual_main_is_exactly_three_legs_then_restore(self):
        result, requests = self.run_block()
        self.assertEqual(result["status"], "completed")
        self.assertEqual([request.get("value") for request in requests[1:-1]], list(range(1, 7)))
        self.assertEqual(requests[-1]["action"], "restore")
        self.assertEqual(result["last_accepted_step"], 7)
        self.assertEqual(len(result["legs"]), 3)
        self.assertEqual([len(leg["images"]) for leg in result["legs"]], [5, 5, 5])
        for leg in result["legs"]:
            for image in leg["images"]:
                self.assertGreaterEqual(image["after"]["start_unix"], image["capture_end_unix"])
                self.assertIn("Pending original review", image["visible_model_attribution"])

    def test_optional_orientation_endpoint_failure_does_not_stop_later_legs(self):
        result, requests = self.run_block(failure="optional-frame")
        self.assertEqual(result["status"], "completed")
        self.assertEqual(len(result["legs"]), 3)
        self.assertEqual([request.get("value") for request in requests[1:-1]], list(range(1, 7)))
        follow = result["legs"][0]["images"][1]["ordinary_follow_camera"]
        self.assertIn("camera did not settle", follow["optional_framing_limit"])
        self.assertEqual(requests[-1]["action"], "restore")

    def test_camera_owner_failure_is_fatal_and_preserves_sole_restore(self):
        result, requests = self.run_block(failure="camera-owner")
        self.assertEqual(result["status"], "stopped")
        self.assertEqual([request.get("value") for request in requests], [None, 1, None])
        self.assertEqual(requests[-1]["action"], "restore")

    def test_private_ram_observations_keep_publication_journal_persistent(self):
        result, requests = self.run_block(ram_output=True)
        self.assertEqual(result["status"], "completed")
        self.assertEqual(len(result["legs"]), 3)
        self.assertEqual(requests[-1]["action"], "restore")

    def test_image_member_change_stops_later_legs_and_restores_once(self):
        result, requests = self.run_block(failure="image-owner")
        self.assertEqual(result["status"], "stopped")
        self.assertIn("exact newly allocated member", result["error"])
        self.assertEqual([request.get("value") for request in requests], [None, 1, 2, None])
        self.assertEqual(requests[-1]["action"], "restore")
        self.assertEqual(result["last_accepted_step"], 7)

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
        self.assertEqual(result["last_accepted_step"], 7)
        self.assertFalse(result["uncertain"])

    def test_stop_marker_failure_preserves_sampler_and_recording_cleanup(self):
        result, _ = self.run_block("malformed-written", stop_failure=True)
        self.assertIn("injected stop marker failure", result["stop_marker_error"])


if __name__ == "__main__":
    unittest.main()
