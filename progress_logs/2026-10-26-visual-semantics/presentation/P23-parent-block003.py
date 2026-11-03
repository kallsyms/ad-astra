#!/usr/bin/env python3
"""One fixed A/B Timer-parent block inside the owned client container.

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
import threading

PREFIX = "P23-TIMER-PARENT001-"
HELPER_SHA = "6c336b1c44382a06ed775677d5e1f4cd367c031e5739e02fc9f9a9dce644775a"
REQUEST = Path("/run/server/object-timer-parent-request.json")
HISTORY_ROOT = Path("/run/evidence")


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
    if action not in ("inspect", "capture_original", "setup_u", "b", "cleanup"):
        raise RuntimeError("fixed private action required")
    if not session and action != "inspect":
        raise RuntimeError("captured exact primary ID required")
    return dict(case_id=PREFIX + action, action=action, scope="activity", domain="object_timer_parent",
                catalog="crotas-end", registry=0xF8B8A075, family=4,
                sensor_name="dark_lens.o_lens_attack", expected_session_id=session,
                baseline_id="P23-TIMER-PARENT001",
                deadline_unix_milli=int(((time.time() if now is None else now) + validity_seconds) * 1000))


def acknowledged(row, action, digest, binary_sha):
    if row.get("request_sha256") != digest or row.get("binary_sha256") != binary_sha or row.get("source_digest") != HELPER_SHA:
        raise RuntimeError("receipt request/binary/source ownership mismatch")
    if action == "inspect" and row.get("status") == "rejected" and row.get("result") is None:
        raise ReadOnlyInspectionRejected(row)
    expected = "observed" if action in ("inspect", "capture_original") else "written"
    if row.get("status") != expected:
        raise RuntimeError("request refused or write uncertain; no further publication")
    value = row["result"]
    if (value.get("character") != "2000000021f35ec8" or value.get("current", {}).get("Index") != 32
            or value.get("current", {}).get("Ordinal") != 32 or value.get("scene") != "finale"
            or value.get("stage") != "waiting" or value.get("ordinary_oversoul_deadline") is not False):
        raise RuntimeError("receipt does not retain the exact waiting Finale owner/current")
    if action not in ("inspect", "capture_original") and value.get("committed") != value.get("requested"):
        raise RuntimeError("missing exact committed whole-state acknowledgement")
    return value


def execute(io):
    """Run the fixed retained setup, prearmed sampler and one parent publication."""
    try:
        return execute_block(io)
    except Exception as error:
        io.stop_sampler()
        try:
            error.known_failure_cleanup = io.cleanup_after_known_failure()
        except Exception as cleanup_error:
            error.known_failure_cleanup = dict(status="cleanup refused; no retry; owned teardown required",
                error_type=type(cleanup_error).__name__, error=str(cleanup_error))
        raise


def execute_block(io):
    # Resume only the exact acknowledged paused A; no capture/setup replay.
    u = io.resume_setup
    session = u["session_id"]
    io.start_bound()
    first = io.prepare(u)
    settled = io.wait_native("u", first, 11)
    io.frame("A-unexpired-birth-settled")
    io.arm_sampler(first, settled)
    io.send("b", session)
    io.frame("B-after-publication")
    # The target may retire in0.1 native seconds. The prearmed sampler alone
    # can qualify B; ordinary world/living reads below never reuse dead bytes.
    io.wait_world(7)
    io.frame("after-expiry-child-duration")
    io.stop_sampler()
    native_b = [row for row in io.fast_rows if row.get("label") == "B-completed"]
    try:
        cleanup = io.cleanup_after_known_failure()
    except Exception as error:
        cleanup = dict(status="source did not qualify; no stale cleanup publication; owned teardown required",
                       error_type=type(error).__name__, error=str(error))
    return dict(session=session, first=first, settled=settled,
                qualified_native_B=native_b, fast_refusal=io.fast_refusal,
                cleanup=cleanup, scope="coherent Timer parent / combined authored expiry response",
                visible_result="Original video/images await review; no automatic visible pass",
                controller_inputs=0, no_kind20_only_pixel_claim=True)


class Live:
    def __init__(self, root, binary_sha):
        self.root, self.binary_sha = root, binary_sha
        self.journal = HISTORY_ROOT / "server/probe-receipts.jsonl"
        self.requests = root / "requests"
        self.requests.mkdir()
        self.observations = (root / "native-samples.jsonl").open("x")
        self.command_journal = (root / "commands.jsonl").open("x")
        self.prefix = self.journal.read_bytes() if self.journal.exists() else b""
        history = [json.loads(line) for line in self.prefix.splitlines()]
        expected_actions = ("inspect", "capture_original", "setup_u")
        completed = [row for row in history if row.get("status") != "planned"]
        if [row.get("request", {}).get("action") for row in completed] != list(expected_actions):
            raise RuntimeError("Resume requires only the exact three acknowledged predecessor actions; B/cleanup must be unused")
        for action, receipt in zip(expected_actions, completed):
            prior_request = HISTORY_ROOT / "requests" / (action + ".json")
            digest = hashlib.sha256(prior_request.read_bytes()).hexdigest()
            acknowledged(receipt, action, digest, binary_sha)
        if not REQUEST.exists() or REQUEST.read_bytes() != (HISTORY_ROOT / "requests/setup_u.json").read_bytes():
            raise RuntimeError("Current request is not the exact acknowledged setup predecessor")
        self.resume_setup = completed[-1]["result"]
        self.used, self.failed, self.deadline, self.binding = set(expected_actions), False, None, None
        self.last_acknowledged_stage = "u"
        self.last_native_authority = None
        spec = importlib.util.spec_from_file_location("timer_reader", Path(__file__).with_name("P23-timer-reader-base001.py"))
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
        spec = importlib.util.spec_from_file_location("timer_coalesced", Path(__file__).with_name("P23-coalesced-timer003.py"))
        self.fast = importlib.util.module_from_spec(spec)
        spec.loader.exec_module(self.fast)
        self.fast_rows, self.fast_refusal = [], None
        self.sampler_thread, self.sampler_stop, self.fast_plan = None, threading.Event(), None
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
            raise RuntimeError("fixed resumed-qualification120 wall bound expired by %.6fs" %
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
                    stage = {"setup_u": "u", "b": "b"}.get(action)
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
        self.observe(self.last_acknowledged_stage)
        self.check_bound()
        self.log(status="known_failure_cleanup_guarded", guard=guard,
                 stage=self.last_acknowledged_stage)
        value = self.send("cleanup", self.session_id)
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
        self.binding, self.fast_plan, positive = self.fast.prepare(
            self.reader, self.client, state["generation"], sample, self.discover, self.deps)
        if self.binding["process"] != list(self.process) or self.binding["guardian"] != self.guardian:
            raise RuntimeError("A prepare cannot adopt a replacement process/player")
        # Session is retained separately: changing binding would invalidate its
        # exact digest in the prequalified ordered-read plan.
        self.session_id = u["session_id"]
        self.last_native_authority = timer_authority(positive[-1]["observation"]["timer"])
        new_json(self.root / "native-binding.json", self.binding)
        new_json(self.root / "native-fast-plan.json", self.fast_plan)
        for row in positive:
            self.append_sample(row)
        return positive[-1]["observation"]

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

    def arm_sampler(self, first, settled):
        native = (settled["clock"]["tick"] - first["clock"]["tick"]) & 0xFFFFFFFF
        wall = settled["ended"] - first["started"]
        if native == 0 or native > 0x7FFFFFFF or wall <= 0:
            raise RuntimeError("Actual native/wall progression is not qualified")
        speed = native / settled["clock"]["hz"] / wall
        # Reserve half the authored0.1-native-second window for cadence/phase
        # uncertainty. This is a pre-B performance refusal, never a timer edit.
        budget = .05 / speed
        self.log(status="actual_clock_measurement", native_seconds=native / settled["clock"]["hz"],
                 wall_seconds=wall, native_per_wall=speed, sampler_budget_wall_seconds=budget)
        def collect():
            with (self.root / "coalesced-continuous.jsonl").open("x") as stream:
                deadline = time.monotonic() + 15
                while not self.sampler_stop.is_set() and time.monotonic() < deadline:
                    try:
                        row = self.fast.sample(self.reader, self.client, self.binding, self.fast_plan, self.deps)
                    except Exception as error:
                        row = dict(qualified=False, time_unix=time.time(), error=str(error),
                                   error_type=type(error).__name__, partial=getattr(error, "partial", None))
                        self.fast_refusal = row
                    stream.write(json.dumps(row) + "\n")
                    stream.flush()
                    self.fast_rows.append(row)
                    if not row["qualified"]:
                        break
                    time.sleep(.005)
        self.sampler_thread = threading.Thread(target=collect, name="prearmed-owned-timer-reader")
        self.sampler_thread.start()
        deadline = time.monotonic() + 5
        while len(self.fast_rows) < 3 and self.fast_refusal is None and time.monotonic() < deadline:
            time.sleep(.005)
        rows = self.fast_rows[:3]
        if len(rows) != 3 or self.fast_refusal or any(row["label"] != "A-unexpired" for row in rows):
            raise KnownReadOnlyFailure("Prearmed sampler did not return three actual positive A records")
        durations = [row["guard_finished_unix"] - row["cycle_started_unix"] for row in rows]
        gaps = [rows[i]["cycle_started_unix"] - rows[i-1]["cycle_started_unix"] for i in (1, 2)]
        if max(durations + gaps) >= budget:
            raise KnownReadOnlyFailure("Actual sampler cadence exceeds the reserved native retirement window")
        self.log(status="sampler_armed_before_B", positive_A=3, durations=durations, gaps=gaps,
                 budget_wall_seconds=budget)

    def stop_sampler(self):
        self.sampler_stop.set()
        if self.sampler_thread is not None:
            self.sampler_thread.join(timeout=5)
            if self.sampler_thread.is_alive():
                raise RuntimeError("Sampler did not stop; no further shared-client reads permitted")

    def wait_world(self, seconds):
        # A separate PINE connection prevents interleaving with the sampler's
        # ordered batch. No target/component read occurs after retirement.
        from rpcs3ctl import PineClient
        client = PineClient(28012)
        first = self.reader.clock(client)
        while True:
            self.check_bound()
            if self.deps["identity"]() != self.process:
                raise KnownReadOnlyFailure("Owned process changed during effect observation")
            self.deps["verify_peer"](28012, self.process[0])
            current = self.reader.clock(client)
            living = self.reader.living(client, self.guardian,
                player_snapshot=self.deps["player_snapshot"], cache_snapshot=self.deps["cache_snapshot"])
            self.append_sample(dict(stage="post-B-world-only", time_unix=time.time(), clock=current, living=living))
            if (current["address"], current["hz"], current["conversion_word"]) != (first["address"], first["hz"], first["conversion_word"]):
                raise KnownReadOnlyFailure("World clock domain changed during effect observation")
            elapsed = (current["tick"] - first["tick"]) & 0xFFFFFFFF
            if elapsed > 0x7FFFFFFF:
                raise KnownReadOnlyFailure("World clock reset during effect observation")
            if elapsed >= math_ceil_ticks(seconds, first["hz"]):
                return
            time.sleep(.1)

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
