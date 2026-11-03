#!/usr/bin/env python3
"""One short capture-latch block inside the exclusively owned actor client."""
import argparse
import copy
import hashlib
import json
import os
from pathlib import Path
import re
import subprocess
import sys
import time

import read_moon_capture as reader


def validate_recording(recording, comm, cmdline, capture_size):
    capture = recording.get("capture", "")
    if (recording.get("status") != "recording" or
            recording.get("container") != "d1-visual-semantics-actors-20261026-client" or
            not re.fullmatch(r"/run/shots/d1-recording-[0-9]+/capture\.mkv", capture) or
            recording.get("directory") != str(Path(capture).parent) or comm != "ffmpeg" or
            capture.encode() not in cmdline or capture_size <= 0):
        raise RuntimeError("owned continuous original recorder is not active")


def check_recording(recording):
    pid = recording["pid"]
    proc = Path("/proc") / str(pid)
    validate_recording(recording, (proc / "comm").read_text().strip(), (proc / "cmdline").read_bytes(),
                       Path(recording["capture"]).stat().st_size)


class CaptureBatch:
    def __init__(self, root, output, qualification, binding, held, session, binary_sha, recording, release_only=False):
        self.root, self.output = root, output
        self.release_only = release_only
        self.case_prefix = "CAPTURE004" if release_only else "CAPTURE003"
        self.qualification, self.entry, self.held = qualification, binding["entry"], held
        self.session, self.binary_sha = session, binary_sha
        self.recording = recording
        self.client = reader.PineClient(28012)
        self.started = time.monotonic()
        self.context = None
        self.authority = None
        self.last_native = None
        self.samples = []
        self.unready_samples = []
        self.phase = "preflight"
        self.publication_in_flight = False
        self.last_request = None
        self.last_receipt = None
        self.output.mkdir(exist_ok=False)

    def retain_unready(self, result, allowed):
        revisions = {value[0] for value in allowed}
        booleans = {value[1] for value in allowed}
        for revision, held in result["observed_latch_pairs"]:
            if revision not in revisions or bool(held) not in booleans:
                raise RuntimeError("incoherent sample includes an unexpected application value")
        result.update(phase=self.phase, monotonic_elapsed=time.monotonic() - self.started)
        self.unready_samples.append(result)
        with (self.output / "native-unready.jsonl").open("a") as out:
            out.write(json.dumps(result) + "\n")

    def observe(self, allowed, deadline=None):
        deadline = min(time.monotonic() + 2, deadline) if deadline is not None else time.monotonic() + 2
        while True:
            try:
                return self.observe_once(allowed)
            except reader.CaptureObservationUnready:
                if time.monotonic() >= deadline:
                    raise RuntimeError("coherent native observation deadline expired; no resend")
                time.sleep(0.05)

    def record_guard(self, stage, player=None, guardian=None, after_player=None,
                     after_guardian=None, native=None, error=None):
        record = dict(stage=stage, time=time.time(), phase=self.phase,
                      monotonic_elapsed=time.monotonic() - self.started, qualified=False,
                      expected_guardian=self.qualification["guardian"],
                      expected_player=self.qualification["player"],
                      player=player, guardian=guardian, player_after=after_player,
                      guardian_after=after_guardian, native=native, error=error)
        with (self.output / "guard-observations.jsonl").open("a") as out:
            out.write(json.dumps(record) + "\n")

    def observe_once(self, allowed):
        if time.monotonic() - self.started >= 43:
            raise RuntimeError("continuous block reached its conservative wall bound")
        check_recording(self.recording)
        process = tuple(self.qualification["process"])
        if reader.process_identity() != process:
            raise RuntimeError("owned process lifetime changed")
        reader.verify_peer(28012, process[0])
        if self.client.query_string("uuid") != reader.UUID:
            raise RuntimeError("wrong native executable")
        # Read the fully validated local player, retain its actual owner/pose,
        # then enforce the same expected owner before any old-target traversal.
        player, guardian = reader.player_snapshot(self.client)
        self.record_guard("before-native", player, guardian)
        if guardian != self.qualification["guardian"]:
            raise RuntimeError("owned player changed before native sample")
        pose_changed = any(player[key] != self.qualification["player"][key]
                           for key in ("position", "angles", "quaternion"))
        director = self.client.read("read32", 0x01ABC8AC)
        if self.client.read("read32", director + 0x90) != 8:
            raise RuntimeError("owned Moon scene changed")
        unready = None
        try:
            result = self.read_native()
        except reader.CaptureObservationUnready as error:
            unready, result = error, error.sample
        except BaseException as error:
            # Terminal logging only: no exception suppression or retry.
            self.record_guard("native-rejected", player, guardian,
                              native=getattr(error, "sample", None), error=repr(error))
            raise
        applied = (result["native"]["reset_revision"], bool(result["native"]["hold_reset"]))
        after_player, after_guardian = reader.player_snapshot(self.client)
        self.record_guard("after-native", player, guardian, after_player, after_guardian, result)
        if pose_changed:
            raise RuntimeError("owned fixed player pose/view changed")
        if unready is None and applied not in allowed:
            raise RuntimeError("native latch is outside this phase's exact old/new states")
        if guardian != after_guardian or guardian != self.qualification["guardian"] or reader.process_identity() != process:
            raise RuntimeError("owned player changed during native sample")
        for key in ("position", "angles", "quaternion"):
            if after_player[key] != self.qualification["player"][key]:
                raise RuntimeError("owned pose/view changed during native sample")
        if self.client.read("read32", director + 0x90) != 8:
            raise RuntimeError("scene changed during native sample")
        if self.last_native:
            previous = self.last_native
            prior = (previous["native"]["reset_revision"], bool(previous["native"]["hold_reset"]))
            if unready is None and applied == prior and result["native"]["remaining_fixed"] > previous["native"]["remaining_fixed_end"]:
                raise RuntimeError("same-latch native time unexpectedly reset")
            for key in ("component_handle", "component_header", "controller", "controller_header",
                        "source_asset", "source_asset_bank", "duration_seconds", "rate_selectors",
                        "rate_words", "scene_conversion_object", "ticks_per_second"):
                if result[key] != previous[key]:
                    raise RuntimeError("capture binding/source changed: " + key)
        result.update(phase=self.phase, monotonic_elapsed=time.monotonic() - self.started,
                      process=process, guardian=guardian, player=player, player_after=after_player)
        if unready is not None:
            self.retain_unready(result, allowed)
            raise unready
        self.samples.append(result)
        with (self.output / "native.jsonl").open("a") as out:
            out.write(json.dumps(result) + "\n")
        self.last_native = result
        return result

    def read_native(self):
        return reader.read_capture(self.client, self.entry, self.held["component_handle"],
                                   int(self.held["target"]["entity_handle"], 16),
                                   self.held["target"]["sensed_generation"],
                                   self.held["native"]["configured_fixed"])

    def request(self, phase, action, allowed, field=None, value=None):
        self.phase = phase
        before = copy.deepcopy(self.authority)
        capture = before["arguments"][1]["capture"] if before else None
        expected = dict(occurrence=self.context["occurrence"] if self.context else self.qualification["occurrence"],
                        object_generation=self.held["target"]["sensed_generation"],
                        expected_reset_revision=capture["ResetRevision"] if capture else self.qualification["defense_reset_revision"],
                        expected_hold_reset=capture["HoldReset"] if capture else False)
        request = dict(case_id=self.case_prefix + "-" + phase, action=action, scope="activity", domain="public_capture",
                       expected_session_id=self.session, catalog="moon_world", registry=0x25211ADD,
                       family=4, sensor_name="pf_event_countdown_dropship[0].o_event_countdown_object_spawner",
                       baseline_id=self.case_prefix, parameters=expected,
                       deadline_unix_milli=int((time.time() + 4) * 1000))
        if field:
            request.update(field=field, value=value)
        result = self.send_request(request, allowed)
        if action == "capture":
            self.authority = result["before"]
            if self.authority["arguments"][1]["capture"]["HoldReset"]:
                raise RuntimeError("baseline is not ordinary released defense")
        else:
            desired = copy.deepcopy(before)
            desired["arguments"][1]["capture"][field.removeprefix("/")] = value
            if result["before"] != before or result["prepared"] != desired or result["committed"] != desired:
                raise RuntimeError("typed writer changed another authority field")
            self.authority = desired
            self.publication_in_flight = False
        return result

    def send_request(self, request, allowed):
        archive = self.root / "probe/requests" / (request["case_id"] + ".json")
        archive.parent.mkdir(exist_ok=True)
        with archive.open("x") as out:
            json.dump(request, out, indent=2)
            out.write("\n")
            out.flush()
            os.fsync(out.fileno())
        temporary = self.root / "probe" / (request["case_id"] + ".new")
        with temporary.open("x") as out:
            json.dump(request, out)
            out.flush()
            os.fsync(out.fileno())
        self.last_request = copy.deepcopy(request)
        self.publication_in_flight = request["action"] in ("publish", "setup")
        temporary.replace(self.root / "probe/request.json")
        receipt = None
        while time.time() * 1000 < request["deadline_unix_milli"] + 1000:
            self.observe(allowed)
            journal = self.root / "probe/receipts.jsonl"
            if journal.exists():
                for line in journal.read_text().splitlines():
                    try:
                        item = json.loads(line)
                    except json.JSONDecodeError:
                        continue
                    if item.get("case_id") == request["case_id"] and item.get("status") != "planned":
                        receipt = item
            if receipt:
                break
            time.sleep(0.1)
        if receipt is None:
            raise RuntimeError("publication uncertain: no receipt; inspect originals, never blindly retry")
        self.last_receipt = copy.deepcopy(receipt)
        (self.output / (request["case_id"] + ".json")).write_text(json.dumps(receipt, indent=2) + "\n")
        if receipt.get("binary_sha256") != self.binary_sha or receipt.get("status") not in ("observed", "written"):
            raise RuntimeError("publication refused/uncertain or binary changed")
        result = receipt["result"]
        identity = {key: result[key] for key in ("session_id", "activity", "occurrence", "generation", "object_generation", "current", "epoch")}
        if (identity["session_id"] != self.session or identity["occurrence"] != self.qualification["occurrence"] or
                identity["object_generation"] != self.held["target"]["sensed_generation"] or identity["generation"] <= 0):
            raise RuntimeError("typed receipt does not match the qualified admission")
        if self.context is None:
            self.context = identity
        if identity != self.context or identity["current"]["Index"] != 8:
            raise RuntimeError("actual admission/occurrence/scene changed")
        return result

    def await_applied(self, phase, target, prior):
        # A whole server write does not acknowledge native application. Poll
        # only the coherent unchanged prior states or the exact expected state.
        self.phase = phase
        deadline = time.monotonic() + 2
        while True:
            observed = self.observe(set(prior) | {target}, deadline=deadline)
            applied = (observed["native"]["reset_revision"], bool(observed["native"]["hold_reset"]))
            if applied == target:
                return observed
            if time.monotonic() >= deadline:
                raise RuntimeError("native application deadline expired; no resend")
            time.sleep(0.1)

    def cleanup_after_failure(self, error):
        # This executes immediately in the owned host's finally path. A known
        # complete write may be cleared; uncertainty never authorizes a resend.
        result = dict(error=repr(error), elapsed=time.monotonic() - self.started,
                      authority=self.authority, last_request=self.last_request,
                      last_receipt=self.last_receipt, publication_in_flight=self.publication_in_flight)
        try:
            if self.authority is None or self.publication_in_flight:
                result["disposition"] = "No write: no qualified baseline or publication may be uncertain."
            elif result["elapsed"] >= 30:
                result["disposition"] = "No write: insufficient remaining bounded cleanup time."
            else:
                argument = self.authority["arguments"][1]["capture"]
                received = (argument["ResetRevision"], argument["HoldReset"])
                prior = (self.last_native["native"]["reset_revision"], bool(self.last_native["native"]["hold_reset"]))
                self.phase = "cleanup-requalification"
                native = self.observe({received, prior})
                current = (native["native"]["reset_revision"], bool(native["native"]["hold_reset"]))
                if not argument["HoldReset"] and not current[1]:
                    result["disposition"] = "No write needed: known authority and native Boolean are already false."
                elif not argument["HoldReset"] and self.last_request["field"] == "/ResetRevision":
                    self.await_applied("cleanup-read-only-pending-release", received, {current})
                    result["disposition"] = "Pending known release applied; no resend or extra write."
                else:
                    allowed = {received, current}
                    if argument["HoldReset"]:
                        self.request("cleanup-Boolean-false", "publish", allowed, "/HoldReset", False)
                        allowed.add((received[0], False))
                    newer = received[0] + 1
                    self.request("cleanup-newer-false", "publish", allowed | {(newer, False)}, "/ResetRevision", newer)
                    self.await_applied("cleanup-applied-release", (newer, False), allowed)
                    result["disposition"] = "Authored Boolean restored with a newer revision; native release observed."
                result["final_authority"] = self.authority
                result["final_native"] = self.last_native
        except BaseException as cleanup_error:
            result["refusal"] = repr(cleanup_error)
            result["disposition"] = "Cleanup refused or remained uncertain; no additional request or retry."
        (self.output / "failure-cleanup.json").write_text(json.dumps(result, indent=2) + "\n")
        return result

    def window(self, phase, applied, seconds, must_progress):
        self.phase = phase
        start = self.observe({applied})
        end_at = time.monotonic() + seconds
        while time.monotonic() < end_at:
            time.sleep(min(0.35, max(0, end_at - time.monotonic())))
            self.observe({applied})
        screenshot = self.output / (phase + ".png")
        if screenshot.exists():
            raise RuntimeError("refuse existing original image")
        subprocess.run([sys.executable, "/run/tools/rpcs3ctl.py", "screenshot", str(screenshot), "--full-screen"],
                       check=True, stdout=subprocess.DEVNULL, timeout=4)
        end = self.observe({applied})
        if must_progress and end["native"]["remaining_fixed_end"] >= start["native"]["remaining_fixed"]:
            raise RuntimeError("sensitive ordinary progress did not advance")
        return start, end

    def run_release_only(self, revision):
        self.window("A-positive", (revision, False), 0.35, True)
        self.request("hold-Boolean-setup", "publish", {(revision, False)}, "/HoldReset", True)
        self.request("hold-newer-setup", "publish", {(revision, False), (revision + 1, True)},
                     "/ResetRevision", revision + 1)
        self.await_applied("hold-established-application", (revision + 1, True), {(revision, False)})
        self.window("hold-established", (revision + 1, True), 0.35, False)
        self.request("release-Boolean", "publish", {(revision + 1, True)}, "/HoldReset", False)
        self.request("release-newer", "publish", {(revision + 1, True), (revision + 2, False)},
                     "/ResetRevision", revision + 2)
        self.await_applied("release-application", (revision + 2, False), {(revision + 1, True)})
        self.window("release-progress", (revision + 2, False), 3, True)

    def qualify_post_ghost(self):
        # Ordinary Ghost deployment can turn the view. Establish the measured
        # pose after that setup, retaining the original travel pose separately.
        self.phase = "post-Ghost-setup"
        pre_ghost = copy.deepcopy(self.qualification)
        time.sleep(0.4)
        r = pre_ghost["defense_reset_revision"]
        ordinary_setup = []
        while True:
            if time.monotonic() - self.started >= 4:
                raise RuntimeError("ordinary Ghost defense was not acknowledged within the setup bound")
            check_recording(self.recording)
            if reader.process_identity() != tuple(pre_ghost["process"]):
                raise RuntimeError("ordinary Ghost setup changed the process")
            reader.verify_peer(28012, pre_ghost["process"][0])
            if self.client.query_string("uuid") != reader.UUID:
                raise RuntimeError("ordinary Ghost setup changed the executable")
            player, guardian = reader.player_snapshot(self.client, pre_ghost["guardian"])
            if guardian != pre_ghost["guardian"] or player["address"] != pre_ghost["player"]["address"]:
                raise RuntimeError("ordinary Ghost setup changed the owned player")
            director = self.client.read("read32", 0x01ABC8AC)
            if self.client.read("read32", director + 0x90) != 8:
                raise RuntimeError("ordinary Ghost setup changed the scene")
            try:
                native = reader.read_capture(self.client, self.entry, self.held["component_handle"],
                    int(self.held["target"]["entity_handle"], 16), self.held["target"]["sensed_generation"],
                    self.held["native"]["configured_fixed"])
            except (reader.CaptureObservationUnready, reader.CaptureReadRace) as error:
                if isinstance(error, reader.CaptureReadRace):
                    with (self.output / "native-read-races.jsonl").open("a") as stream:
                        stream.write(json.dumps(dict(time=time.time(), phase=self.phase, sample=error.sample)) + "\n")
                after_player, after_guardian = reader.player_snapshot(self.client, pre_ghost["guardian"])
                if (reader.process_identity() != tuple(pre_ghost["process"]) or after_guardian != guardian or
                        after_player["address"] != player["address"] or self.client.read("read32", director + 0x90) != 8):
                    raise RuntimeError("ordinary Ghost setup changed owner/scene during an unready sample")
                error.sample.update(process=pre_ghost["process"], guardian=guardian,
                                    player=player, player_after=after_player)
                if isinstance(error, reader.CaptureReadRace):
                    with (self.output / "native-read-race-requalification.jsonl").open("a") as stream:
                        stream.write(json.dumps(dict(time=time.time(), phase=self.phase, sample=error.sample)) + "\n")
                else:
                    self.retain_unready(error.sample, {(r - 1, True), (r, False)})
                time.sleep(0.05)
                continue
            applied = (native["native"]["reset_revision"], bool(native["native"]["hold_reset"]))
            if applied not in {(r - 1, True), (r, False)}:
                raise RuntimeError("ordinary Ghost setup received an unrelated capture latch")
            ordinary_setup.append(native)
            if applied == (r, False) and 0 < native["native"]["elapsed_seconds"] <= 3:
                break
            if applied == (r, False) and native["native"]["elapsed_seconds"] > 3:
                raise RuntimeError("ordinary Ghost setup missed early positive defense")
            time.sleep(0.1)
        self.qualification = copy.deepcopy(pre_ghost)
        self.qualification["player"] = player
        r = self.qualification["defense_reset_revision"]
        setup_before = self.observe({(r, False)})
        time.sleep(0.2)
        setup_after = self.observe({(r, False)})
        if not 0 < setup_before["native"]["elapsed_seconds"] <= setup_after["native"]["elapsed_seconds"] <= 3:
            raise RuntimeError("post-Ghost setup is not bounded early positive defense")
        (self.output / "post-Ghost-qualification.json").write_text(json.dumps(dict(
            pre_Ghost=pre_ghost, ordinary_setup=ordinary_setup, measured=self.qualification,
            before=setup_before, after=setup_after,
            limit="Ordinary interaction setup; strict pose guards remain unchanged for every measured sample."
        ), indent=2) + "\n")
        r = self.qualification["defense_reset_revision"]
        return r

    def run(self):
        r = self.qualify_post_ghost()
        first = self.observe({(r, False)})
        if not 0 < first["native"]["elapsed_seconds"] <= 3:
            raise RuntimeError("baseline is not bounded early positive defense")
        self.request("A-capture", "capture", {(r, False)})
        if self.release_only:
            self.run_release_only(r)
        else:
            self.window("A-positive", (r, False), 0.5, True)
            before_control = self.last_native["native"]["remaining_fixed_end"]
            self.request("N-newer-same-false", "publish", {(r, False), (r + 1, False)}, "/ResetRevision", r + 1)
            self.await_applied("N-control-application", (r + 1, False), {(r, False)})
            self.window("N-control", (r + 1, False), 1.2, True)
            if self.last_native["native"]["remaining_fixed"] > before_control:
                raise RuntimeError("same-false newer control unexpectedly reset elapsed progress")
            self.request("B-equal-true", "publish", {(r + 1, False)}, "/HoldReset", True)
            self.await_applied("B-equal-continues-application", (r + 1, False), {(r + 1, False)})
            self.window("B-equal-continues", (r + 1, False), 2.5, True)
            self.request("C-newer-true", "publish", {(r + 1, False), (r + 2, True)}, "/ResetRevision", r + 2)
            self.await_applied("C-newer-reset-application", (r + 2, True), {(r + 1, False)})
            self.window("C-newer-reset", (r + 2, True), 1, False)
            self.request("D-equal-false", "publish", {(r + 2, True)}, "/HoldReset", False)
            self.await_applied("D-equal-held-application", (r + 2, True), {(r + 2, True)})
            self.window("D-equal-held", (r + 2, True), 2.5, False)
            self.request("E-newer-false", "publish", {(r + 2, True), (r + 3, False)}, "/ResetRevision", r + 3)
            self.await_applied("E-newer-resumed-application", (r + 3, False), {(r + 2, True)})
            self.window("E-newer-resumed", (r + 3, False), 4.5, True)
        result = dict(context=self.context, final_authority=self.authority,
                      elapsed_wall=time.monotonic() - self.started, samples=len(self.samples),
                      unready_samples=len(self.unready_samples),
                      recording=self.recording,
                      scope="Await original wire/native/video/image review; no automatic visual acceptance.",
                      cleanup="Authored HoldReset false restored with monotonic accepted revision; original elapsed time/revision not restored.")
        (self.output / "completed.json").write_text(json.dumps(result, indent=2) + "\n")


def run_batch_with_cleanup(batch):
    failure = None
    try:
        batch.run()
    except BaseException as error:
        failure = error
        (batch.output / "failure.json").write_text(json.dumps(dict(error=repr(error), phase=batch.phase,
            elapsed=time.monotonic() - batch.started, samples=len(batch.samples),
            limit="No automatic retry/restore after uncertainty or changed ownership; inspect original wire."), indent=2) + "\n")
        raise
    finally:
        if failure is not None:
            batch.cleanup_after_failure(failure)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    for name in ("qualification", "binding", "held-baseline", "recording", "output"):
        parser.add_argument("--" + name, type=Path, required=True)
    parser.add_argument("--release-only", action="store_true")
    parser.add_argument("--session", required=True)
    parser.add_argument("--binary-sha", required=True)
    args = parser.parse_args()
    if not re.fullmatch(r"[0-9a-f]{64}", args.binary_sha):
        raise RuntimeError("exact built binary SHA required")
    root = Path("/run/evidence")
    if root not in args.output.resolve().parents:
        raise RuntimeError("output is outside the owned evidence mount")
    qualification, binding, held, recording = [json.loads(path.read_text()) for path in (
        args.qualification, args.binding, args.held_baseline, args.recording)]
    check_recording(recording)
    if (held["process"] != qualification["process"] or held["guardian"] != qualification["guardian"] or
            held["native"]["remaining_fixed"] != held["native"]["configured_fixed"] or
            held["native"]["hold_reset"] != 1):
        raise RuntimeError("same-life ordinary deployment held baseline is missing")
    batch = CaptureBatch(root, args.output, qualification, binding, held, args.session, args.binary_sha, recording, args.release_only)
    run_batch_with_cleanup(batch)


if __name__ == "__main__":
    main()
