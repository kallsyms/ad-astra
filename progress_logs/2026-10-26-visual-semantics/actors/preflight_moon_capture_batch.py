#!/usr/bin/env python3
"""Execute every batch phase, real request IO and receipt parse without a game."""
import argparse
import copy
import hashlib
import importlib.util
import json
from pathlib import Path
import sys
import tempfile
import types

import preflight_moon_capture_reader as fixture_source


class Clock:
    def __init__(self, advance):
        self.elapsed, self.advance = 0.0, advance

    def time(self):
        return 1800000000 + self.elapsed

    def monotonic(self):
        return self.elapsed

    def sleep(self, seconds):
        self.elapsed += seconds
        self.advance(seconds)


def load(path, name):
    spec = importlib.util.spec_from_file_location(name, path)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


def run_case(directory, name, writer_results, live_capture, release_only=False):
    fixture_source.install_stubs()
    here = Path(__file__).resolve().parent
    reader = load(here / "read_moon_capture.py", "capture_reader_fixture")
    sys.modules["read_moon_capture"] = reader
    batch_module = load(here / "run_moon_capture_batch.py", "capture_batch_fixture")
    memory, entry, handle, owner, component, asset, scene_clock, target = fixture_source.fixture(reader, True, 2, 0)
    held = reader.read_capture(memory, entry, handle, owner, 1, 108000, 2, True)
    held.update(process=[123, 456], guardian=0x77FB800A)
    player = dict(address=0x60100000, position=[1, 2, 3], angles=[0, 0], quaternion=[0, 0, 0, 1])
    qualification = dict(process=[123, 456], guardian=0x77FB800A, player=copy.deepcopy(player), occurrence=1, defense_reset_revision=3)
    if name == "post_Ghost_view_success":
        player["angles"] = [0.1, 0.2]
        player["position"][2] -= 0.00000006
    reader.PineClient = lambda port: memory
    reader.process_identity = lambda: (123, 456)
    reader.verify_peer = lambda port, pid: None
    observed_player_owner = [0x77FB800A]
    snapshot_counts = {}

    def player_snapshot(client, guardian=None):
        phase = batch.phase
        snapshot_counts[phase] = snapshot_counts.get(phase, 0) + 1
        target_phase = "hold-established" if release_only else "N-control"
        if name == "post_read_pose_change" and phase == target_phase and snapshot_counts[phase] == 2:
            player["position"][0] += 0.1
        return copy.deepcopy(player), observed_player_owner[0]

    reader.player_snapshot = player_snapshot
    memory.query_string = lambda key: reader.UUID
    memory.put(0x01ABC8AC, 0x65000000)
    memory.put(0x65000090, 8)
    memory.put(component + 0x31, 0, 1)
    memory.put(component + 0x2C, 5, 1)
    memory.put(component + 0x21, 0, 1)
    memory.put(component + 0x38, 3)
    memory.put(component + 0x28, 106800)
    if name in ("post_Ghost_delayed_success", "post_Ghost_missing_ack"):
        memory.put(component + 0x31, 1, 1)
        memory.put(component + 0x2C, 0, 1)
        memory.put(component + 0x21, 255, 1)
        memory.put(component + 0x38, 2)
        memory.put(component + 0x28, 108000)
    root = directory / (("release-" if release_only else "full-") + name)
    (root / "probe/requests").mkdir(parents=True)
    request_ids, seen = [], set()
    state = copy.deepcopy(live_capture["result"]["before"])
    identity_keys = ("session_id", "activity", "occurrence", "generation", "object_generation", "current", "epoch")
    identity = {key: copy.deepcopy(live_capture["result"][key]) for key in identity_keys}
    # The actual Go writer fixture has its own admitted context. Match only its
    # seven admission identifiers to the preserved live capture; every authority
    # value and all response keys come from the original serialized result.
    assert writer_results["A"]["before"] == state
    assert writer_results["A"]["original"] == state
    object_generation = state["generation"]
    target["sensed_generation"] = object_generation
    memory.put(entry["resource_address"] + 0x110, object_generation)
    held["target"]["sensed_generation"] = object_generation
    assert state["arguments"][1]["capture"]["ResetRevision"] == 3
    assert state["arguments"][1]["capture"]["HoldReset"] is False

    pending_native = []
    pending_recalculation = []
    dispatch_clears_at = []
    transition_capture = [None]
    successful_cases = {"success", "post_Ghost_view_success", "post_Ghost_delayed_success", "delayed_all", "pending_C", "mid_read_C", "mid_read_E", "recalculation_C", "recalculation_E"} | {"delayed_" + leg for leg in "NBCDE"}

    def apply_native(capture):
        if capture["ResetRevision"] > memory.read("read32", component + 0x38):
            was_held = bool(memory.read("read8", component + 0x31))
            memory.put(component + 0x38, capture["ResetRevision"])
            memory.put(component + 0x31, int(capture["HoldReset"]), 1)
            memory.put(component + 0x2C, 0 if capture["HoldReset"] else 5, 1)
            memory.put(component + 0x21, 255 if capture["HoldReset"] else 0, 1)
            if capture["HoldReset"] or was_held:
                memory.put(component + 0x28, 108000)

    original_memory_read = memory.read

    def interleaved_read(operation, address):
        if address == component + 0x2C and transition_capture[0] is not None:
            capture = transition_capture[0]
            transition_capture[0] = None
            apply_native(capture)
        return original_memory_read(operation, address)

    memory.read = interleaved_read
    if name == "permanent_pending_setup":
        memory.put(entry["sensor_address"] + 0x42, 1, 1)

    def advance(seconds):
        nonlocal state
        for due, capture in list(pending_recalculation):
            if due <= clock.elapsed:
                held_now = capture["HoldReset"]
                memory.put(component + 0x2C, 0 if held_now else 5, 1)
                memory.put(component + 0x21, 255 if held_now else 0, 1)
                if held_now:
                    memory.put(component + 0x28, 108000)
                pending_recalculation.remove((due, capture))
        if dispatch_clears_at and clock.elapsed >= dispatch_clears_at[0]:
            memory.put(entry["sensor_address"] + 0x42, 0, 1)
            dispatch_clears_at.clear()
        for due, capture in list(pending_native):
            if due <= clock.elapsed:
                apply_native(capture)
                pending_native.remove((due, capture))
        if name == "post_Ghost_delayed_success" and clock.elapsed >= 0.6 and memory.read("read32", component + 0x38) == 2:
            memory.put(component + 0x31, 0, 1)
            memory.put(component + 0x2C, 5, 1)
            memory.put(component + 0x21, 0, 1)
            memory.put(component + 0x38, 3)
            memory.put(component + 0x28, 107940)
        if name == "post_Ghost_unstable" and seconds == 0.2:
            player["angles"][0] += 0.01
        if name == "post_Ghost_owner_change" and seconds == 0.4:
            memory.put(component + 0x1C, owner + 1)
        if (memory.read("read8", component + 0x31) == 0 and memory.read("read8", component + 0x2C) == 5
                and name != "frozen_clock"):
            remaining = memory.read("read32", component + 0x28)
            memory.put(component + 0x28, max(0, remaining - int(seconds * 600)))
        path = root / "probe/request.json"
        if not path.exists():
            return
        request = json.loads(path.read_text())
        if request["case_id"] in seen:
            return
        seen.add(request["case_id"])
        request_ids.append(request["case_id"])
        assert request["domain"] == "public_capture" and request["registry"] == 0x25211ADD
        assert request["family"] == 4 and request["expected_session_id"] == identity["session_id"]
        leg = request["case_id"].split("-", 1)[1].split("-", 1)[0]
        if release_only:
            phase = request["case_id"].split("-", 1)[1]
            leg = {"A-capture": "A", "hold-Boolean-setup": "B", "hold-newer-setup": "C",
                   "release-Boolean": "D", "release-newer": "E",
                   "cleanup-Boolean-false": "D", "cleanup-newer-false": "E"}[phase]
        first_publish = leg == ("B" if release_only else "N")
        if "cleanup-Boolean" in request["case_id"]:
            leg = "D"
        elif "cleanup-newer" in request["case_id"]:
            leg = "E"
        if request["action"] == "capture":
            # Preserve and replay the exact actual observed receipt, including
            # omitted prepared/committed members and mixed JSON casing.
            receipt = copy.deepcopy(live_capture)
        else:
            result = copy.deepcopy(writer_results[leg])
            for key in identity_keys:
                result[key] = copy.deepcopy(identity[key])
            assert result["before"] == state
            expected = copy.deepcopy(state)
            expected["arguments"][1]["capture"][request["field"].removeprefix("/")] = request["value"]
            assert result["requested"] == result["prepared"] == result["committed"] == expected
            state = copy.deepcopy(result["committed"])
            capture = state["arguments"][1]["capture"]
            delay = 0.45 if name in ("delayed_all", "delayed_" + leg) else 0
            if name == "C_application_timeout" and leg == "C":
                delay = 3.2
            if name in ("E_application_timeout", "E_never_applies") and leg == "E":
                delay = 3.2 if name == "E_application_timeout" else 99
            if "cleanup" in request["case_id"]:
                delay = 0.35
            if name == "recalculation_" + leg:
                memory.put(component + 0x38, capture["ResetRevision"])
                memory.put(component + 0x31, int(capture["HoldReset"]), 1)
                pending_recalculation.append((clock.elapsed + 0.35, copy.deepcopy(capture)))
            elif name == "mid_read_" + leg:
                transition_capture[0] = copy.deepcopy(capture)
            elif delay:
                pending_native.append((clock.elapsed + delay, copy.deepcopy(capture)))
            else:
                apply_native(capture)
            receipt = copy.deepcopy(live_capture)
            receipt.update(result=result, status="written")
        if name in ("pending_C", "permanent_pending_C") and leg == "C":
            memory.put(entry["sensor_address"] + 0x42, 1, 1)
            if name == "pending_C":
                dispatch_clears_at.append(clock.elapsed + 0.35)
        if name == "pending_owner_change" and leg == "N":
            memory.put(entry["sensor_address"] + 0x42, 1, 1)
            memory.put(component + 0x1C, owner + 1)
        if name == "pending_pose_change" and leg == "N":
            memory.put(entry["sensor_address"] + 0x42, 1, 1)
            player["position"][0] += 0.1
        receipt["case_id"] = request["case_id"]
        receipt["request"] = copy.deepcopy(request)
        if name == "wrong_receipt_session":
            receipt["result"]["session_id"] = "another-session"
        if name == "wrong_binary":
            receipt["binary_sha256"] = "b" * 64
        if name == "uncertain_writer" and first_publish:
            result = copy.deepcopy(writer_results["uncertain"])
            for key in identity_keys:
                result[key] = copy.deepcopy(identity[key])
            receipt.update(status="publication_error_state_may_be_uncertain", result=result)
        if name == "rejected_writer" and first_publish:
            receipt.update(status="rejected", result=None, error="offline replay of no-result refusal")
        if name == "missing_receipt" and first_publish:
            return
        if name == "cleanup_uncertain" and "cleanup-Boolean" in request["case_id"]:
            receipt["status"] = "publication_error_state_may_be_uncertain"
            receipt["result"].pop("committed")
        for phase in ("N", "B", "C", "D", "E"):
            if name == "changed_committed_" + phase and leg == phase:
                receipt["result"]["committed"]["enabled"] = False
        with (root / "probe/receipts.jsonl").open("a") as out:
            out.write(json.dumps(receipt) + "\n")
        if name == "contact_loss" and leg == "B":
            memory.put(component + 0x24, 0)
        if name == "elapsed_bound" and first_publish:
            memory.put(component + 0x28, 108000 - 18 * 600)
        if name == "owner_change" and first_publish:
            memory.put(component + 0x1C, owner + 1)
        if name == "player_owner_change" and first_publish:
            observed_player_owner[0] += 1
        if name == "pose_change" and first_publish:
            player["position"][0] += 0.1
        if name == "scene_change" and first_publish:
            memory.put(0x65000090, 16)
        if name == "process_change" and first_publish:
            reader.process_identity = lambda: (124, 456)
        if name == "recorder_stops" and first_publish:
            recording["status"] = "exported"
        if name == "newer_control_resets" and first_publish:
            memory.put(component + 0x28, 108000)

    clock = Clock(advance)
    batch_module.time = clock
    reader.time = clock

    def screenshot(command, **kwargs):
        assert command[1:3] == ["/run/tools/rpcs3ctl.py", "screenshot"]
        assert command[-1] == "--full-screen"
        Path(command[3]).write_bytes(b"OFFLINE_PLACEHOLDER_NOT_VISUAL_EVIDENCE")
        clock.sleep(0.08)
        if Path(command[3]).name == ("hold-established.png" if release_only else "C-newer-reset.png") and name in (
                "failure_after_C", "cleanup_owner_refusal", "cleanup_expired", "cleanup_uncertain"):
            if name == "cleanup_owner_refusal":
                memory.put(component + 0x1C, owner + 1)
            if name == "cleanup_expired":
                clock.elapsed += 31
            raise RuntimeError("offline injected host failure after known applied C")
        return types.SimpleNamespace(returncode=0)

    batch_module.subprocess = types.SimpleNamespace(run=screenshot, DEVNULL=-3)
    recording = dict(status="recording", container="d1-visual-semantics-actors-20261026-client", pid=99,
                     directory="/run/shots/d1-recording-1", capture="/run/shots/d1-recording-1/capture.mkv")
    batch_module.check_recording = lambda data: batch_module.validate_recording(data, "ffmpeg", data["capture"].encode(), 1024)
    batch = batch_module.CaptureBatch(root, root / "case001", qualification, dict(entry=entry),
                                      held, identity["session_id"], live_capture["binary_sha256"], recording, release_only)
    try:
        batch_module.run_batch_with_cleanup(batch)
    except RuntimeError as error:
        if name in successful_cases:
            raise
        assert not (root / "case001/completed.json").exists()
        cleanup = json.loads((root / "case001/failure-cleanup.json").read_text())
        guards = [json.loads(line) for line in (root / "case001/guard-observations.jsonl").read_text().splitlines()] if (root / "case001/guard-observations.jsonl").exists() else []
        if name in ("pose_change", "pending_pose_change"):
            assert any(x["player"] and x["player"]["position"] != qualification["player"]["position"] and x["native"] is not None for x in guards)
        if name == "player_owner_change":
            assert any(x["guardian"] is not None and x["guardian"] != qualification["guardian"] for x in guards)
        if name == "post_read_pose_change":
            assert any(x["player"] and x["player_after"] and x["player"]["position"] != x["player_after"]["position"] and x["native"] is not None for x in guards)
        if name == "contact_loss":
            assert any(x["stage"] == "native-rejected" and x["native"]["native"]["effective_contact_mask"] == 0 for x in guards)
        cleanup_requests = [value for value in request_ids if "cleanup" in value]
        if name in ("failure_after_C", "C_application_timeout"):
            assert len(cleanup_requests) == 2 and "native release observed" in cleanup["disposition"], cleanup
        elif name == "cleanup_uncertain":
            assert len(cleanup_requests) == 1 and "refused" in cleanup["disposition"], cleanup
        else:
            assert not cleanup_requests, (name, cleanup_requests)
        if name == "E_application_timeout":
            assert "no resend" in cleanup["disposition"], cleanup
        return dict(case=name, mode="release-only" if release_only else "full", kind="refusal", error=str(error), requests=request_ids,
                    failure_cleanup={key: cleanup[key] for key in ("disposition", "publication_in_flight")},
                    unready_samples=len(batch.unready_samples),
                    final_authority=state["arguments"][1]["capture"], elapsed=clock.elapsed)
    if name not in successful_cases:
        raise AssertionError("batch accepted " + name)
    completed = json.loads((root / "case001/completed.json").read_text())
    prefix = "CAPTURE004" if release_only else "CAPTURE003"
    phases = (["A-capture", "hold-Boolean-setup", "hold-newer-setup", "release-Boolean", "release-newer"]
              if release_only else ["A-capture", "N-newer-same-false", "B-equal-true", "C-newer-true", "D-equal-false", "E-newer-false"])
    assert request_ids == [prefix + "-" + phase for phase in phases]
    assert len(list((root / "case001").glob("*.png"))) == (3 if release_only else 6)
    if name in ("pending_C", "mid_read_C", "mid_read_E", "recalculation_C", "recalculation_E"):
        assert completed["unready_samples"] > 0
    assert state["arguments"][1]["capture"]["HoldReset"] is False
    assert state["arguments"][1]["capture"]["ResetRevision"] == (5 if release_only else 6)
    assert completed["samples"] > (15 if release_only else 30) and completed["elapsed_wall"] < 43
    post_Ghost = json.loads((root / "case001/post-Ghost-qualification.json").read_text())
    assert post_Ghost["pre_Ghost"] == qualification
    assert post_Ghost["measured"]["player"] == player
    if name == "post_Ghost_view_success":
        assert post_Ghost["pre_Ghost"]["player"] != post_Ghost["measured"]["player"]
    return dict(case=name, mode="release-only" if release_only else "full", kind="success", requests=request_ids, samples=completed["samples"],
                screenshots=3 if release_only else 6, unready_samples=len(batch.unready_samples), elapsed=clock.elapsed, final_reset=5 if release_only else 6, final_held=False)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--writer-results", type=Path, required=True)
    parser.add_argument("--live-capture", type=Path, required=True)
    parser.add_argument("--release-writer-results", type=Path)
    args = parser.parse_args()
    writer_results = json.loads(args.writer_results.read_text())
    live_capture = json.loads(args.live_capture.read_text())
    cases = []
    with tempfile.TemporaryDirectory(prefix="d1-capture-batch-offline-") as directory:
        for name in ["recalculation_C", "recalculation_E", "pending_C", "mid_read_C", "mid_read_E", "permanent_pending_setup", "permanent_pending_C",
                     "pending_owner_change", "pending_pose_change", "delayed_all", "delayed_N", "delayed_B", "delayed_C", "delayed_D", "delayed_E",
                     "failure_after_C", "C_application_timeout", "E_application_timeout", "E_never_applies",
                     "cleanup_owner_refusal", "cleanup_expired", "cleanup_uncertain", "success", "post_Ghost_view_success", "post_Ghost_delayed_success", "post_Ghost_missing_ack",
                     "post_Ghost_unstable", "post_Ghost_owner_change",
                     "wrong_receipt_session", "wrong_binary", "uncertain_writer", "rejected_writer", "missing_receipt",
                     "changed_committed_N", "changed_committed_B", "changed_committed_C", "changed_committed_D", "changed_committed_E",
                     "contact_loss", "elapsed_bound",
                     "owner_change", "pose_change", "player_owner_change", "post_read_pose_change", "scene_change", "process_change", "recorder_stops", "newer_control_resets", "frozen_clock"]:
            cases.append(run_case(Path(directory), name, writer_results, live_capture))
    if args.release_writer_results is not None:
        release_results = json.loads(args.release_writer_results.read_text())
        # The uncertain envelope is an intentional negative fixture; its exact
        # original Go serialization is retained and never accepted as committed.
        release_results["uncertain"] = writer_results["uncertain"]
        with tempfile.TemporaryDirectory(prefix="d1-capture-release-offline-") as directory:
            for name in ["success", "delayed_all", "pending_C", "mid_read_C", "mid_read_E",
                         "recalculation_C", "recalculation_E", "C_application_timeout", "E_application_timeout",
                         "failure_after_C", "cleanup_owner_refusal", "cleanup_expired", "cleanup_uncertain",
                         "wrong_binary", "contact_loss", "pose_change", "player_owner_change", "post_read_pose_change", "uncertain_writer"]:
                cases.append(run_case(Path(directory), name, release_results, live_capture, True))
    here = Path(__file__).resolve().parent
    batch_module = load(here / "run_moon_capture_batch.py", "capture_recorder_validation")
    recording = dict(status="recording", container="d1-visual-semantics-actors-20261026-client", pid=99,
                     directory="/run/shots/d1-recording-1", capture="/run/shots/d1-recording-1/capture.mkv")
    for invalid in ["wrong_container", "wrong_pid_command", "empty_video", "other_directory"]:
        candidate = copy.deepcopy(recording)
        command, size = candidate["capture"].encode(), 1024
        if invalid == "wrong_container":
            candidate["container"] = "another-lane"
        elif invalid == "wrong_pid_command":
            command = b"another-process"
        elif invalid == "empty_video":
            size = 0
        else:
            candidate["directory"] = "/run/shots/another-recording"
        try:
            batch_module.validate_recording(candidate, "ffmpeg", command, size)
        except RuntimeError as error:
            cases.append(dict(case=invalid, kind="recorder_refusal", error=str(error)))
        else:
            raise AssertionError("invalid original recorder accepted")
    result = dict(files={name: hashlib.sha256((here / name).read_bytes()).hexdigest() for name in (
        "run_moon_capture_batch.py", "read_moon_capture.py", "preflight_moon_capture_reader.py", "preflight_moon_capture_batch.py")},
        receipt_fixtures={str(path): hashlib.sha256(path.read_bytes()).hexdigest() for path in (args.writer_results, args.live_capture, args.release_writer_results) if path is not None},
        context_adaptation="Only seven admission identifiers in offline Go writer outputs are matched to the exact live A receipt; authority/response keys and values are unmodified actual Go serialization.",
        cases=cases,
        checks="All six actual file-request/receipt/phase paths run offline, with the complete source/contact/rate/elapsed reader. Timed success restores only authored Boolean with monotonic revision; twelve phase/writer/ownership/progress failures and four recorder failures stop without automatic further requests or restoration.",
        limits="Synthetic read-only memory, time and screenshots; exact live A receipt plus actual queued-writer N/B/C/D/E/uncertain result JSON. No native/visual result. Actual PID/PINE/recording process and readable oracle remain live launch qualifications.")
    print(json.dumps(result, indent=2))


if __name__ == "__main__":
    main()
