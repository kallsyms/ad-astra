#!/usr/bin/env python3
"""One fixed U/A/B/A2 attack-timer block inside the owned client container.

The outer, existing launch/recorder/cleanup helper owns the lifetime. This module
sends no controller input, never retries a request, and adopts no respawn.
"""
import argparse
import hashlib
import importlib.util
import json
import os
from pathlib import Path
import subprocess
import sys
import time

PREFIX = "ENV-OBJECT-TIMER006-"
HELPER_SHA = "5f65e4f1c28dd7540cc03defbc1e162b46a4f05329aa0cebaef8b0e2864a5eb3"
REQUEST = Path("/run/server/object-timer-request.json")


class KnownReadOnlyFailure(RuntimeError):
    """A local read-only action failed after acknowledged publications."""


class ReadOnlyInspectionRejected(RuntimeError):
    """A hash-matched explicit rejection of the initial read-only inspection."""

    def __init__(self, receipt):
        super().__init__("initial read-only inspection explicitly rejected: " + receipt.get("error", ""))
        self.receipt = receipt


def new_json(path, value):
    with path.open("x") as output:
        json.dump(value, output, indent=2)
        output.write("\n")


def request_for(action, session, now=None, validity_seconds=10):
    if action not in ("inspect", "capture_original", "setup_u", "prepare_a", "b", "a2", "cleanup"):
        raise RuntimeError("fixed private action required")
    if not session and action != "inspect":
        raise RuntimeError("captured exact primary ID required")
    return dict(case_id="ENV-OBJECT-TIMER015-inspect" if action == "inspect" else PREFIX + action, action=action, scope="activity", domain="object_timer_enabled",
                catalog="crotas-end", registry=0xF8B8A075, family=4,
                sensor_name="dark_lens.o_lens_attack", expected_session_id=session,
                baseline_id="ENV-OBJECT-TIMER006",
                deadline_unix_milli=int(((time.time() if now is None else now) + validity_seconds) * 1000))


def acknowledged(row, action, digest, binary_sha):
    if row.get("request_sha256") != digest or row.get("binary_sha256") != binary_sha or row.get("source_digest") != HELPER_SHA:
        raise RuntimeError("receipt request/binary/source ownership mismatch")
    if action == "inspect" and row.get("status") == "rejected" and row.get("result") is None:
        raise ReadOnlyInspectionRejected(row)
    expected = "observed" if action == "inspect" else "written"
    if row.get("status") != expected:
        raise RuntimeError("request refused or write uncertain; no further publication")
    value = row["result"]
    if (value.get("character") != "200000000ef35ec8" or value.get("current", {}).get("Index") != 32
            or value.get("current", {}).get("Ordinal") != 32 or value.get("scene") != "finale"
            or value.get("stage") != "waiting" or value.get("ordinary_oversoul_deadline") is not False):
        raise RuntimeError("receipt does not retain the exact waiting Finale owner/current")
    if action not in ("inspect", "capture_original") and value.get("committed") != value.get("requested"):
        raise RuntimeError("missing exact committed whole-state acknowledgement")
    return value


def execute(io):
    try:
        return execute_block(io)
    except Exception as error:
        if isinstance(error, KnownReadOnlyFailure):
            try:
                error.known_failure_cleanup = io.cleanup_after_known_failure()
            except Exception as cleanup_error:
                error.known_failure_cleanup = dict(status="cleanup refused; no retry",
                    error_type=type(cleanup_error).__name__, error=str(cleanup_error))
        raise


def execute_block(io):
    """Exact live order, reused unchanged by the offline actual-envelope check."""
    inspected = io.send("inspect", "")
    session = inspected["session_id"]
    io.send("capture_original", session)
    io.start_bound()
    u = io.send("setup_u", session)
    first = io.prepare(u)
    io.wait_fraction("u", 0)
    io.wait_native("u", first, 11)
    io.frame("U-unexpired-birth-settled")
    io.send("prepare_a", session)
    a = io.wait_fraction("a", 0)
    io.wait_native("a", a, 1)
    io.frame("A-completed-disabled")
    io.send("b", session)
    b = io.wait_fraction("b", 1)
    io.frame("B-expiry-onset")
    io.wait_native("b", b, 1)
    io.frame("B-authored-expiry-response")
    # Later than both first native fraction1 and the requested B response frame.
    # Using this sampled tick is conservative about rendering/screenshot latency.
    later_b = io.observe("b")
    io.send("a2", session)
    io.wait_fraction("a2", 0)
    io.frame("A2-disabled-child-may-persist")
    io.wait_native("a2", later_b, 7)
    io.frame("A2-after-child-drain")
    final = io.observe("a2")
    cleanup = io.send("cleanup", session)
    return dict(session=session, first=first, first_fraction_one=b, final=final,
                cleanup=cleanup, scope="sole Enabled inner gate / combined authored expiry response",
                no_kind20_only_pixel_claim=True, controller_inputs=0,
                visual_timing_limit="Final review must identify actual readable onset in retained B frames/video; requested capture time alone does not prove that onset. Seven-native wait is measured from a sample after B capture.")


class Live:
    def __init__(self, root, binary_sha):
        self.root, self.binary_sha = root, binary_sha
        self.journal = root / "server/probe-receipts.jsonl"
        self.requests = root / "requests"
        self.requests.mkdir()
        self.observations = (root / "native-samples.jsonl").open("x")
        self.command_journal = (root / "commands.jsonl").open("x")
        self.prefix = self.journal.read_bytes() if self.journal.exists() else b""
        if REQUEST.exists():
            raise RuntimeError("fresh private request path must be absent")
        self.used, self.failed, self.deadline, self.binding = set(), False, None, None
        self.last_acknowledged_stage = None
        self.last_native_authority = None
        spec = importlib.util.spec_from_file_location("timer_reader", Path(__file__).with_name("object-timer-reader010.py"))
        self.reader = importlib.util.module_from_spec(spec)
        spec.loader.exec_module(self.reader)
        sys.path.insert(0, "/run/tools")
        from rpcs3ctl import PineClient
        from rpcs3_assist_probe import process_identity, player_snapshot, resolve_component
        from rpcs3_transition_state import verify_peer
        from rpcs3_sensor_catalog import catalog
        from rpcs3_interaction_target import read_target
        from rpcs3_vitality_assist import discover_owned_component
        from rpcs3_vitals import snapshot
        self.client = PineClient(28012)
        self.discover = discover_owned_component
        self.deps = dict(identity=process_identity, player_snapshot=player_snapshot,
                         resolve=resolve_component, verify_peer=verify_peer,
                         catalog=catalog, read_target=read_target, cache_snapshot=snapshot)
        self.process = process_identity()
        _, self.guardian = player_snapshot(self.client)
        initial = self.reader.living(self.client, self.guardian,
                                     player_snapshot=player_snapshot, cache_snapshot=snapshot)
        new_json(root / "pre-request-player.json", dict(process=self.process, living=initial))

    def log(self, **record):
        self.command_journal.write(json.dumps(dict(time=time.time(), **record)) + "\n")
        self.command_journal.flush()

    def check_bound(self):
        if self.deadline is not None and time.monotonic() >= self.deadline:
            raise RuntimeError("fixed post-U120 wall bound expired by %.6fs" %
                               (time.monotonic() - self.deadline))

    def send(self, action, session):
        self.check_bound()
        if self.failed or action in self.used:
            raise RuntimeError("request replay or post-error publication prohibited")
        self.used.add(action)
        now = time.monotonic()
        validity = 10 if self.deadline is None else min(10, self.deadline - now)
        request = request_for(action, session, validity_seconds=validity)
        blob = (json.dumps(request, indent=2) + "\n").encode()
        digest = hashlib.sha256(blob).hexdigest()
        archive = self.requests / (action + ".json")
        with archive.open("xb") as output:
            output.write(blob)
        temporary = REQUEST.with_name(REQUEST.name + ".pending-" + action)
        self.log(status="request_planned", action=action, request_sha256=digest)
        publication_started = time.monotonic()
        try:
            with temporary.open("xb") as output:
                output.write(blob)
                output.flush()
                os.fsync(output.fileno())
            os.replace(temporary, REQUEST)
            published_unix = time.time()
            self.log(status="request_published", action=action, request_sha256=digest,
                     published_unix=published_unix, publication_elapsed_seconds=time.monotonic() - publication_started,
                     deadline_remaining_millis=request["deadline_unix_milli"] - int(published_unix * 1000))
            deadline = time.monotonic() + 12
            if self.deadline is not None:
                deadline = min(deadline, self.deadline)
            while time.monotonic() < deadline:
                current = self.journal.read_bytes() if self.journal.exists() else b""
                if current[:len(self.prefix)] != self.prefix:
                    raise RuntimeError("receipt journal prefix changed")
                for line in current[len(self.prefix):].splitlines():
                    try:
                        row = json.loads(line)
                    except json.JSONDecodeError:
                        continue
                    if row.get("case_id") != request["case_id"] or row.get("status") == "planned":
                        continue
                    new_json(self.requests / (action + ".receipt.json"), row)
                    value = acknowledged(row, action, digest, self.binary_sha)
                    self.check_bound()
                    stage = {"setup_u": "u", "prepare_a": "a", "b": "b", "a2": "a2"}.get(action)
                    if stage is not None:
                        self.last_acknowledged_stage = stage
                    self.log(status="request_acknowledged", action=action,
                             request_sha256=digest, sensor_sequence=value.get("sensor_sequence_after"))
                    return value
                time.sleep(.1)
            raise RuntimeError("receipt deadline; publication uncertain, never retry")
        except Exception:
            self.failed = True
            raise

    def cleanup_after_known_failure(self):
        """One existing cleanup after a fresh full guard; uncertain writes refuse."""
        self.check_bound()
        if (self.failed or self.binding is None or self.last_acknowledged_stage is None
                or "cleanup" in self.used):
            raise RuntimeError("known-failure cleanup lacks an unambiguous acknowledged binding")
        guard = "intended authority applied"
        try:
            self.observe(self.last_acknowledged_stage)
        except self.reader.TimerAuthorityPending:
            # This class is raised only after all final source/owner guards.
            guard = "same source/owner qualified; intended authority pending"
        self.check_bound()
        self.log(status="known_failure_cleanup_guarded", guard=guard,
                 stage=self.last_acknowledged_stage)
        value = self.send("cleanup", self.binding["session_id"])
        result = dict(status="cleanup acknowledged after known read-only failure", guard=guard, cleanup=value)
        new_json(self.root / "known-failure-cleanup.json", result)
        return result

    def start_bound(self):
        self.deadline = time.monotonic() + 120

    def append_sample(self, sample):
        self.observations.write(json.dumps(sample) + "\n")
        self.observations.flush()

    def read(self, action):
        self.check_bound()
        try:
            return action()
        except self.reader.ObservationRefused as error:
            self.append_sample(dict(qualified=False, time=time.time(), refusal=str(error),
                                    cause_type=error.cause_type, partial=error.partial))
            if isinstance(error, self.reader.TimerAuthorityPending):
                actual = error.partial.get("timer")
                if actual is None or timer_authority(actual) != self.last_native_authority:
                    self.failed = True
                    raise RuntimeError("timer authority is not the retained qualified predecessor") from error
            else:
                self.failed = True
            raise

    def prepare(self, u):
        state = u["committed"]
        sample = state["arguments"][0]["timer"]["Timer"]["SampleTick"]
        # Ordinary one-native-second delivery/creation settle, with purposeful
        # prior setup already complete. No new request or counter write occurs.
        process, owner = self.process, self.guardian
        self.deps["player_snapshot"](self.client, owner)
        first_clock = self.reader.clock(self.client)
        while True:
            self.check_bound()
            self.deps["verify_peer"](28012, process[0])
            if self.deps["identity"]() != process:
                raise RuntimeError("process changed during ordinary U delivery settle")
            self.deps["player_snapshot"](self.client, owner)
            current = self.reader.clock(self.client)
            if (current["address"], current["hz"]) != (first_clock["address"], first_clock["hz"]):
                raise RuntimeError("clock changed during U delivery settle")
            elapsed = (current["tick"] - first_clock["tick"]) & 0xFFFFFFFF
            if elapsed > 0x7FFFFFFF:
                raise RuntimeError("native clock reset during U settle")
            if elapsed >= first_clock["hz"]:
                break
            time.sleep(.1)
        self.binding, result = self.read(lambda: self.reader.prepare(
            self.client, state["generation"], sample, discover_owned_component=self.discover, **self.deps))
        if self.binding["process"] != list(self.process) or self.binding["guardian"] != self.guardian:
            raise RuntimeError("U prepare cannot adopt a replacement process/player")
        self.binding["session_id"] = u["session_id"]
        self.last_native_authority = timer_authority(result["timer"])
        new_json(self.root / "native-binding.json", self.binding)
        self.append_sample(result)
        return result

    def observe(self, stage):
        result = self.read(lambda: self.reader.capture(self.client, self.binding, stage, **self.deps))
        self.last_native_authority = timer_authority(result["timer"])
        self.append_sample(result)
        return result

    def wait_native(self, stage, first, seconds):
        hz, start = first["clock"]["hz"], first["clock"]["tick"]
        while True:
            current = self.observe(stage)
            if current["clock"]["hz"] != hz or current["clock"]["address"] != first["clock"]["address"]:
                raise RuntimeError("native clock domain changed during wait")
            elapsed = (current["clock"]["tick"] - start) & 0xFFFFFFFF
            if elapsed > 0x7FFFFFFF:
                raise RuntimeError("native tick reset during bounded wait")
            if elapsed >= math_ceil_ticks(seconds, hz):
                return current
            time.sleep(.2)

    def wait_fraction(self, stage, expected):
        deadline = time.monotonic() + 6
        while time.monotonic() < deadline:
            try:
                sample = self.observe(stage)
            except self.reader.TimerAuthorityPending:
                time.sleep(.1)
                continue
            if sample["timer"]["fraction"] == expected:
                return sample
            time.sleep(.1)
        raise KnownReadOnlyFailure("native timer fraction did not reach the intended endpoint")

    def frame(self, label):
        self.check_bound()
        path = self.root / (label + ".png")
        if path.exists():
            raise RuntimeError("preserve original screenshot")
        command = ["python3", "/run/tools/rpcs3ctl.py", "screenshot", str(path), "--full-screen"]
        self.log(status="frame_started", label=label, command=command)
        timeout = 5 if self.deadline is None else min(5, self.deadline - time.monotonic())
        try:
            completed = subprocess.run(command, capture_output=True, timeout=timeout)
        except subprocess.TimeoutExpired as error:
            self.log(status="frame_timeout", label=label, timeout_seconds=timeout,
                     bound_remaining_seconds=None if self.deadline is None else self.deadline - time.monotonic())
            raise KnownReadOnlyFailure("original screenshot capture timed out") from error
        self.log(status="frame_finished", label=label, exit_code=completed.returncode,
                 stdout=completed.stdout.decode(errors="replace"), stderr=completed.stderr.decode(errors="replace"),
                 sha256=hashlib.sha256(path.read_bytes()).hexdigest() if path.exists() else None,
                 bound_remaining_seconds=None if self.deadline is None else self.deadline - time.monotonic())
        self.check_bound()
        if completed.returncode != 0 or not path.exists():
            raise KnownReadOnlyFailure("original screenshot capture failed")


def math_ceil_ticks(seconds, hz):
    import math
    return math.ceil(seconds * hz)


def timer_authority(timer):
    return dict(enabled=timer["enabled"], running=timer["running"],
                unknown20=timer["unknown20"], core_words=timer["core_words"])


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("--root", required=True, type=Path)
    p.add_argument("--binary-sha", required=True)
    args = p.parse_args()
    if len(args.binary_sha) != 64:
        p.error("exact reviewed private binary hash required")
    io = Live(args.root, args.binary_sha)
    result = dict(status="blocked before any field result")
    try:
        result = execute(io)
        result["status"] = "block completed; original visual/wire review pending"
    except Exception as error:
        result.update(error_type=type(error).__name__, error=str(error),
                      requests=sorted(io.used), publication_blocked=True)
        if hasattr(error, "known_failure_cleanup"):
            result["known_failure_cleanup"] = error.known_failure_cleanup
        raise
    finally:
        new_json(args.root / "block-result.json", result)
        io.observations.close()
        io.command_journal.close()


if __name__ == "__main__":
    main()
