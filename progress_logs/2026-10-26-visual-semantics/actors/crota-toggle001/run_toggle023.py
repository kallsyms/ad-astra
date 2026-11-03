#!/usr/bin/env python3
"""One bounded Crota comparison using the actual PS3 L1/R1 gun mapping.

Runs on the owned host. All guest subprocesses use the same recorded runtime
environment. No enemy vitality, sensed state or guest command memory is written.
"""
import argparse
from copy import deepcopy
import hashlib
import json
import os
from pathlib import Path
import subprocess
import time

import toggle_contract001 as contract
from clock_window002 import qualified_clock_window
from dose_contract001 import comparable
from unit_reference001 import unit_identity


class NativeGuardFailure(RuntimeError):
    pass


class KnownActionFailure(RuntimeError):
    pass


class UncertainPublication(RuntimeError):
    pass


def require(condition, message):
    if not condition:
        raise RuntimeError(message)


class Trial:
    def __init__(self, root, container, proof, stage, qualification=None, run_id="010", preflight=None):
        self.root, self.container, self.proof, self.stage = root, container, proof, stage
        require(1 <= len(run_id) <= 32 and run_id.replace("-", "").isalnum(), "simple unique run ID required")
        self.run_id = run_id
        self.output = root / "evidence" / ("toggle-" + stage + run_id)
        self.output.mkdir(parents=True, exist_ok=False)
        self.deadline = time.monotonic() + (55 if stage == "baseline" else 150)
        self.journal = self.output / "events.jsonl"
        self.env = json.loads((root / "runtime-environment001.json").read_text())
        require(self.env and all(isinstance(k, str) and isinstance(v, str) for k, v in self.env.items()),
                "shared runtime environment required")
        self.qualification = qualification
        self.preflight = preflight
        self.session = self.admission = self.baseline = self.current = None
        self.native_baseline = self.identity = None
        self.last_written = True
        self.field_attempted = self.cleanup_started = False
        self.reader = self.recorder = None
        self.sample_path = self.output / "native.jsonl"
        self.last_sample_time = 0
        self.last_fire_started = None
        self.native_source = None
        self.reference_dose = None
        self.preserve_healthy = False
        self.preserved_guard = None

    def event(self, kind, **values):
        with self.journal.open("a") as stream:
            stream.write(json.dumps(dict(kind=kind, unix=time.time(), monotonic=time.monotonic(), **values)) + "\n")

    def remaining(self, cap):
        seconds = min(cap, self.deadline - time.monotonic())
        if seconds <= 0:
            raise KnownActionFailure("prearmed whole-trial bound expired")
        return seconds

    def command(self, arguments):
        argv = ["docker", "exec"]
        for key, value in sorted(self.env.items()):
            argv += ["-e", key + "=" + value]
        argv += ["-e", "D1_CROTA_WEAPON_JOURNAL=/run/evidence/" + self.output.name + "/weapons.jsonl"]
        return argv + [self.container] + arguments

    def run(self, arguments, cap=5):
        return subprocess.run(self.command(arguments), timeout=self.remaining(cap),
                              capture_output=True, text=True, check=True)

    def pad_clear(self):
        # Controller release remains possible after the experiment bound.
        return subprocess.run(self.command(["python3", "/run/tools/rpcs3ctl.py", "pad", "clear", "--all"]),
                              timeout=4, capture_output=True, check=False)

    def start_children(self):
        seconds = int(self.remaining(150))
        reader_arguments = [
            "python3", "/run/local-tools/read_crota_toggle006.py", "--pid", str(self.proof["pid"]),
            "--start-ticks", str(self.proof["start_ticks"]), "--guardian", str(self.proof["guardian"]),
            "--seconds", str(seconds), "--output", "/run/evidence/" + self.output.name + "/native.jsonl"]
        spawn = ("import json,subprocess,sys,time;from pathlib import Path;"
                 "p=subprocess.Popen(sys.argv[2:]);"
                 "s=Path('/proc/'+str(p.pid)+'/stat').read_text().rsplit(')',1)[1].split()[19];"
                 "Path(sys.argv[1]).write_text(json.dumps(dict(pid=p.pid,start_ticks=s,argv=sys.argv[2:],unix=time.time())));"
                 "sys.exit(p.wait())")
        with (self.output / "reader.stdout").open("w") as stdout, (self.output / "reader.stderr").open("w") as stderr:
            self.reader = subprocess.Popen(self.command(["python3", "-c", spawn,
                                           "/run/evidence/" + self.output.name + "/reader.json", *reader_arguments]),
                                           stdout=stdout, stderr=stderr)
        video = "/run/evidence/" + self.output.name + "/original.mp4"
        argv = ["ffmpeg", "-nostdin", "-y", "-loglevel", "error", "-f", "x11grab", "-draw_mouse", "0",
                "-framerate", "15", "-video_size", "1280x720", "-i", ":99", "-t", str(seconds),
                "-an", "-c:v", "libx264", "-preset", "ultrafast", "-crf", "22", video]
        with (self.output / "recorder.stderr").open("w") as stderr:
            self.recorder = subprocess.Popen(self.command(["python3", "-c", spawn,
                                            "/run/evidence/" + self.output.name + "/recorder.json", *argv]),
                                            stdout=subprocess.DEVNULL, stderr=stderr)
        self.event("children_started", reader_wall_bound=seconds, recorder_wall_bound=seconds)

    @staticmethod
    def native_identity(row):
        controller = row["controller_final"]
        return {key: controller[key] for key in
                ("generation", "full_actor_handle", "entity_owner", "resource_handle", "sensor_handle",
                 "resource_header", "sensor_identity", "resource_address", "sensor_address", "retired")}

    @staticmethod
    def source_identity(row):
        controller = row["controller_final"]
        return dict(resource_header=controller["resource_header"], sensor_identity=controller["sensor_identity"],
                    interface_reference=row["toggle"]["interface_reference"], mapping=row["mapping"])

    def zero_since(self, started, expected, *, terminal_drain=False):
        blob = self.sample_path.read_text()
        lines = blob.splitlines()
        during = []
        for index, line in enumerate(lines):
            try:
                row = json.loads(line)
            except json.JSONDecodeError as error:
                if terminal_drain and index == len(lines) - 1 and not blob.endswith("\n"):
                    self.event("discarded_incomplete_terminal_read", qualifying=False,
                               sha256=hashlib.sha256(line.encode()).hexdigest())
                    continue
                raise NativeGuardFailure("invalid complete native history") from error
            if row.get("time", 0) < started:
                continue
            if row.get("status") != "qualified" or self.native_identity(row) != self.identity:
                raise NativeGuardFailure("native source changed within sustained ordinary firing")
            try:
                pair = contract.native_pair(row["toggle"], self.native_baseline)
            except RuntimeError as error:
                raise NativeGuardFailure(str(error)) from error
            if pair != (expected, expected):
                raise NativeGuardFailure("named input changed within sustained ordinary firing")
            during.append(row)
        zero = next((row for row in during if row["pools"]["fractions"][1] == 0
                     and row["pools"]["fractions"][6] == 0
                     and row["pools"]["fractions"][0] == row["pools"]["fractions"][5] == 1), None)
        return zero, during

    def sample(self, *, newer=False, cap=5):
        end = min(self.deadline, time.monotonic() + cap)
        while True:
            # A nonzero reader exit invalidates even an earlier successful row.
            if self.reader.poll() is not None:
                raise NativeGuardFailure("native reader exited; no further field publication")
            rows = self.sample_path.read_text().splitlines() if self.sample_path.exists() else []
            row = None
            for line in reversed(rows):
                try:
                    row = json.loads(line)
                    break
                except json.JSONDecodeError:
                    continue
            if row is not None:
                if row.get("status") != "qualified":
                    raise NativeGuardFailure("native observation refused")
                if time.time() - row["time"] > 2:
                    if time.monotonic() >= end:
                        raise NativeGuardFailure("no fresh complete native observation within bounded read")
                    time.sleep(.05)
                    continue
                identity = self.native_identity(row)
                if self.identity is None:
                    self.identity = identity
                    self.native_baseline = row["toggle"]
                    self.native_source = self.source_identity(row)
                elif identity != self.identity:
                    raise NativeGuardFailure("Crota allocation/controller/source lifetime changed")
                try:
                    pair = contract.native_pair(row["toggle"], self.native_baseline)
                except RuntimeError as error:
                    raise NativeGuardFailure(str(error)) from error
                if not newer or row["time"] > self.last_sample_time:
                    self.last_sample_time = row["time"]
                    return row, pair
            if time.monotonic() >= end:
                raise NativeGuardFailure("no new complete native observation within bounded read")
            time.sleep(.05)

    def applied(self, previous, expected, label, cap=5):
        end = min(self.deadline, time.monotonic() + cap)
        first_pending = None
        permitted = contract.allowed(previous, expected)
        if self.cleanup_started:
            permitted |= contract.allowed(True, False)
        while True:
            if time.monotonic() >= end:
                raise KnownActionFailure("acknowledged command did not settle within its native application bound")
            row, pair = self.sample(newer=True, cap=max(.01, end - time.monotonic()))
            if pair not in permitted:
                raise NativeGuardFailure("foreign or superseding native input tuple: " + repr(pair))
            if pair == (expected, expected):
                if first_pending is None or row["native_clock"]["tick"] > first_pending:
                    self.event("native_applied", label=label, pair=pair, sample_time=row["time"])
                    return row
            first_pending = first_pending if first_pending is not None else row["native_clock"]["tick"]
            if time.monotonic() >= end:
                raise KnownActionFailure("acknowledged command did not settle within its native application bound")
            time.sleep(min(.05, max(0, end - time.monotonic())))

    def request(self, action, label, enabled=None):
        duration = self.remaining(9)
        request = dict(case_id="ACT-CROTA-TOGGLE013-" + self.run_id + "-" + label, action=action, scope="activity",
                       domain="crota_toggle", catalog="crotas-end", registry=0xCBF226C5, family=2,
                       sensor_name="sq_ultra_knight__boss", baseline_id="ACT-CROTA-TOGGLE013-" + self.run_id + "-original",
                       deadline_unix_milli=int((time.time() + duration) * 1000))
        if self.session:
            request["expected_session_id"] = self.session
        if action in ("publish", "restore"):
            revision, previous = contract.command(self.current)
            request["parameters"] = dict(expected_revision=revision, expected_enabled=previous)
            if action == "publish":
                value = deepcopy(self.baseline["Commands"])
                value["Entries"][0]["Key"]["Enabled"] = enabled
                request.update(field="/Commands", value=value)
        blob = (json.dumps(request, sort_keys=True) + "\n").encode()
        digest = hashlib.sha256(blob).hexdigest()
        (self.output / (label + ".request.json")).write_bytes(blob)
        temporary = self.root / "probe" / (label + ".tmp")
        with temporary.open("xb") as stream:
            stream.write(blob)
            stream.flush()
            os.fsync(stream.fileno())
        mutating = action in ("publish", "restore")
        if mutating:
            self.field_attempted = True
        os.replace(temporary, self.root / "probe" / "request.json")
        self.event("request_published", label=label, action=action, request_sha256=digest)
        end = min(self.deadline, time.monotonic() + duration)
        while time.monotonic() < end:
            path = self.root / "probe" / "receipts.jsonl"
            for line in path.read_text().splitlines() if path.exists() else []:
                try:
                    receipt = json.loads(line)
                except json.JSONDecodeError:
                    continue
                if receipt.get("case_id") != request["case_id"] or receipt.get("status") == "planned":
                    continue
                (self.output / (label + ".receipt.json")).write_text(json.dumps(receipt, indent=2) + "\n")
                if (receipt.get("request_sha256") != digest or receipt.get("binary_sha256") != self.proof["binary_sha256"]
                        or receipt.get("source_digest") != self.proof["source_digest"]):
                    raise UncertainPublication("receipt request/binary/source identity differs")
                if receipt["status"] == "publication_error_state_may_be_uncertain":
                    raise UncertainPublication("writer outcome uncertain; no retry or cleanup write")
                wanted = "written" if mutating else "observed"
                if receipt["status"] != wanted:
                    raise NativeGuardFailure("private request refused: " + str(receipt.get("error")))
                result = receipt["result"]
                if self.admission and any(result[key] != value for key, value in self.admission.items()):
                    raise NativeGuardFailure("server admission changed")
                if mutating:
                    after = result["committed"]
                    try:
                        contract.committed(self.current, after, enabled if action == "publish" else True)
                    except RuntimeError as error:
                        raise UncertainPublication(str(error)) from error
                    self.current = after
                    self.last_written = contract.command(after)[1]
                self.event("receipt", label=label, status=receipt["status"])
                return result
            time.sleep(.05)
        if mutating:
            raise UncertainPublication("receipt deadline expired; no retry or cleanup write")
        raise KnownActionFailure("read-only request expired")

    def screenshot(self, label):
        path = self.output / (label + ".png")
        started = time.time()
        self.run(["python3", "/run/tools/rpcs3ctl.py", "screenshot",
                  "/run/evidence/" + self.output.name + "/" + path.name, "--full-screen"], cap=6)
        self.event("original", label=label, started_unix=started, finished_unix=time.time(),
                   path=str(path), sha256=hashlib.sha256(path.read_bytes()).hexdigest())

    def wait_full_shield(self, expected, label, cap=12):
        end = min(self.deadline, time.monotonic() + cap)
        while True:
            row = self.applied(expected, expected, label, cap=min(3, max(.01, end - time.monotonic())))
            if row["pools"]["fractions"][1] == 1 and row["pools"]["fractions"][6] == 1:
                return row
            if time.monotonic() >= end:
                raise KnownActionFailure("ordinary full Shield recovery not observed")

    def fire(self, expected, label, cap=22, prepared_row=None):
        # Fire continuously while the independent reader records complete rows.
        # Waiting for a new row between short bursts allowed Shield recovery.
        if prepared_row is None:
            prepared = self.run(["python3", "/run/local-tools/fire_sequence005.py", "prepare",
                                 "--pid", str(self.proof["pid"]), "--start-ticks", str(self.proof["start_ticks"]),
                                 "--guardian", str(self.proof["guardian"])], cap=20)
            self.event("ordinary_weapon_preparation", stdout=prepared.stdout)
            before, pair = self.sample(newer=True)
        else:
            require(label == "A-true" and expected and not self.field_attempted, "prequalified row is only for initial ordinary A")
            before, pair = prepared_row, (True, True)
        if pair != (expected, expected):
            raise NativeGuardFailure("named input changed before ordinary firing")
        duration = min(cap, self.remaining(cap))
        wait_budget = 0 if prepared_row is not None else max(0, self.remaining(duration + 33) - duration - 3)
        camera = self.output / ("camera-" + label + ".jsonl")
        dose = self.output / ("dose-" + label + ".json")
        try:
            self.run(["python3", "/run/local-tools/aim_fire012.py", "--pid", str(self.proof["pid"]),
                      "--start-ticks", str(self.proof["start_ticks"]), "--guardian", str(self.proof["guardian"]),
                      "--target-owner", str(before["pools"]["target"]["owner"]), "--seconds", str(duration),
                      "--wait-seconds", str(wait_budget),
                      "--output", "/run/evidence/" + self.output.name + "/" + camera.name,
                      "--dose-output", "/run/evidence/" + self.output.name + "/" + dose.name],
                     cap=wait_budget + duration + 3)
        finally:
            self.pad_clear()
        controllers = [row for row in map(json.loads, camera.read_text().splitlines())
                       if row.get("status") == "controller"]
        require(len(controllers) == 1, "one actual ordinary fire start required")
        started = self.last_fire_started = controllers[0]["time"]
        finished = time.time()
        self.screenshot(label + "-after-fire")
        # A complete read that STARTED after controller release drains every
        # sequential read already in flight when the final shots landed.
        end = min(self.deadline, time.monotonic() + 5)
        while True:
            latest, pair = self.sample(newer=True, cap=max(.01, end - time.monotonic()))
            if pair != (expected, expected):
                raise NativeGuardFailure("named input changed during ordinary firing")
            if latest["sample_started_unix"] >= finished:
                break
            if time.monotonic() >= end:
                raise NativeGuardFailure("no complete post-input native read within bound")
        report = json.loads(dose.read_text())
        expected_clock = [before["native_clock"][key] for key in
                          ("pointer", "hz", "seconds_per_tick_word")]
        require(all(part["clock_identity"] == expected_clock for part in report.values()),
                "fire used another native clock lifetime")
        if self.reference_dose is None:
            self.reference_dose = report
        else:
            comparable(self.reference_dose, report)
        self.event("qualified_native_dose", label=label, report=report)
        zero, during = self.zero_since(started, expected)
        self.event("ordinary_fire_finished", label=label, shield_zero=zero is not None,
                   zero_sample_time=zero["time"] if zero else None, sustained_seconds=duration,
                   native_rows=len(during),
                   minimum_shield=min((row["pools"]["fractions"][1] for row in during), default=None))
        return zero

    def cleanup(self):
        if self.cleanup_started or self.last_written is not False:
            return
        self.cleanup_started = True
        _, pair = self.sample(newer=True)
        if pair not in contract.allowed(True, False):
            raise NativeGuardFailure("cleanup lost exact known command predecessor")
        self.request("restore", "failure-restore")
        self.applied(False, True, "failure-restore")
        self.event("guarded_cleanup_written", positive_A2_claim=False)

    def qualify_sensitivity(self):
        require(self.qualification is not None and self.qualification["visible_stun_observed"] is True,
                "comparison requires reviewed original visible stun")
        require(self.qualification["source_contract"] == self.native_source,
                "approved sensitivity recipe belongs to another authored source")
        same_build = (self.qualification["binary_sha256"] == self.proof["binary_sha256"]
                      and self.qualification["source_digest"] == self.proof["source_digest"])
        if not same_build:
            # Root-approved synthetic omission keeps the exact Crota F1/F2
            # constructors and encoded bodies. The older native-zero witness
            # remains historical; fresh A zero is still mandatory before B.
            expected = dict(parent_binary_sha256=self.qualification["binary_sha256"],
                            parent_source_digest=self.qualification["source_digest"],
                            binary_sha256=self.proof["binary_sha256"],
                            source_digest=self.proof["source_digest"],
                            crota_encoded_commands_equal=True,
                            private_fixture="non_crota_population_zero")
            require(self.proof.get("source_compatibility") == expected,
                    "changed build lacks exact approved Crota source compatibility")
        baseline_path = self.root / self.qualification["native_samples"]
        require(hashlib.sha256(baseline_path.read_bytes()).hexdigest() == self.qualification["native_samples_sha256"],
                "reviewed numeric baseline bytes changed")
        baseline_rows = [json.loads(line) for line in baseline_path.read_text().splitlines()]
        require(any(row.get("status") == "qualified" and self.native_identity(row) == self.qualification["identity"]
                    and self.source_identity(row) == self.native_source
                    and row["pools"]["fractions"][1] == row["pools"]["fractions"][6] == 0
                    and contract.native_pair(row["toggle"], self.native_baseline) == (True, True)
                    for row in baseline_rows), "reviewed baseline has no qualified Shield-zero observation")

    def execute(self):
        try:
            self.start_children()
            if self.preflight is None:
                first = self.applied(True, True, "initial")
                time.sleep(1)
                second = self.applied(True, True, "loaded-clock")
                require(second["time"] > first["time"], "fresh advancing native row required for clock qualification")
                clock = qualified_clock_window(first, second)
                require(self.recorder.poll() is None and (self.output / "recorder.json").exists(), "recorder did not start")
                self.wait_full_shield(True, "full-A")
            else:
                require(self.stage == "compare", "preflight only supports the comparison")
                p = self.preflight
                proof_keys = ("pid", "start_ticks", "guardian", "binary_sha256", "source_digest")
                require(p["proof"] == {key: self.proof[key] for key in proof_keys}, "preflight lifetime/source mismatch")
                require(0 <= time.time() - p["ready_time"] <= 2, "readiness handoff expired")
                require(0 < p["clock_bounds"]["lower_hz"] <= p["clock_bounds"]["upper_hz"]
                        and p["clock_bounds"]["upper_hz"] / p["clock_bounds"]["lower_hz"] <= 1.05,
                        "coherent preflight native clock bounds required")
                self.identity = self.native_identity(p["native"])
                self.native_baseline = p["native"]["toggle"]
                self.native_source = self.source_identity(p["native"])
                require(unit_identity(p["native"]["pools"]["target"]) == unit_identity(p["ready_pools"]["target"])
                        and p["native"]["pools"]["handle"] == p["ready_pools"]["handle"],
                        "ready damage allocation changed")
                require(p["ready_pools"]["fractions"][1] == p["ready_pools"]["fractions"][6] == 1,
                        "fresh ready full Shield required")
                # Constructor discovery must finish before any private request
                # or fire. Subsequent samples use the exact selected-row guard.
                fresh, pair = self.sample(newer=True, cap=max(.01, 2 - (time.time() - p["ready_time"])))
                require(pair == (True, True) and self.source_identity(fresh) == self.native_source,
                        "fresh reader source/input differs from readiness")
                require(fresh["pools"]["handle"] == p["ready_pools"]["handle"]
                        and unit_identity(fresh["pools"]["target"]) == unit_identity(p["ready_pools"]["target"]),
                        "fresh full damage handle/target differs from readiness")
                require(fresh["pools"]["fractions"][1] == fresh["pools"]["fractions"][6] == 1
                        and fresh["pools"]["fractions"][0] == fresh["pools"]["fractions"][5] == 1,
                        "fresh full Body/Shield required before ordinary A")
                require(0 <= time.time() - p["ready_time"] <= 2, "reader startup outlived readiness")
                p["native"] = fresh
                self.event("qualified_preflight_handoff", ready_time=p["ready_time"],
                           preflight_native_time=p["native"]["time"], clock_ratio=p["clock_ratio"])
            if self.stage == "baseline":
                zero = self.fire(True, "baseline-magazine1")
                self.event("provisional_baseline_numeric_result", shield_zero=zero is not None,
                           identity=self.identity, requires_original_visible_stun_review=True,
                           private_field_actions=0)
                if zero is not None:
                    self.wait_full_shield(True, "baseline-recovery")
                    self.screenshot("baseline-recovered")
                return
            self.qualify_sensitivity()
            inspected = self.request("inspect", "inspect")
            self.session = inspected["session_id"]
            require(inspected["current"]["Index"] == 32, "server Current32 required")
            self.admission = {key: inspected[key] for key in
                              ("session_id", "catalog", "activity", "selection", "generation", "occurrence", "epoch", "current", "character_key")}
            captured = self.request("capture", "capture")
            self.baseline = self.current = captured["baseline"]
            require(contract.command(self.baseline)[1] is True, "ordinary authored toggle must already be true")
            require(self.fire(True, "A-true", prepared_row=self.preflight["native"] if self.preflight else None) is not None, "A did not reproduce ordinary Shield zero")
            require(self.recorder.poll() is None and (self.output / "recorder.json").exists(),
                    "ordinary A recording unavailable before field treatment")
            self.wait_full_shield(True, "A-recovery")
            require(self.deadline - time.monotonic() >= 115,
                    "insufficient original bound for B, restoration and A2")
            self.request("publish", "B-false", False)
            self.applied(True, False, "B-false")
            b_zero = self.fire(False, "B-false")
            self.wait_full_shield(False, "B-recovery")
            self.cleanup_started = True
            self.request("restore", "A2-true")
            self.applied(False, True, "A2-true")
            a2_zero = self.fire(True, "A2-true")
            self.wait_full_shield(True, "A2-recovery")
            self.screenshot("A2-recovered")
            self.event("comparison_completed", B_shield_zero=b_zero is not None, A2_shield_zero=a2_zero is not None,
                       requires_original_behavior_review=True)
        except (NativeGuardFailure, UncertainPublication) as error:
            self.event("refused_without_further_publication", error=str(error), last_written=self.last_written)
            raise
        except Exception as error:
            self.event("known_action_failure", error=repr(error), last_written=self.last_written)
            self.cleanup()
            if not self.field_attempted and self.stage == "compare":
                try:
                    self.preserved_guard, _ = self.sample(newer=True, cap=3)
                except NativeGuardFailure:
                    self.preserve_healthy = False
                else:
                    self.preserve_healthy = True
            raise
        finally:
            self.pad_clear()
            reader_healthy = self.reader is not None and self.reader.poll() in (None, 0)
            try:
                self.stop_children()
                if self.stage == "baseline" and self.last_fire_started is not None:
                    drained = self.reader is not None and self.reader.poll() is not None
                    zero, _ = self.zero_since(self.last_fire_started, True, terminal_drain=drained)
                    self.event("sensitive_baseline_numeric_result", shield_zero=zero is not None and reader_healthy and drained,
                               zero_sample_time=zero["time"] if zero else None, reader_drained=drained,
                               reader_healthy_before_stop=reader_healthy, identity=self.identity,
                               requires_original_visible_stun_review=True, private_field_actions=0)
            finally:
                if self.stage == "compare":
                    if self.preserve_healthy:
                        if self.preflight is not None:
                            # The supervisor keeps this bounded player assistance
                            # while the same owned player remains in combat.
                            self.event("healthy_owned_native_preserved", field_attempted=False,
                                       guard_time=self.preserved_guard["time"], identity=self.identity,
                                       bounded_player_assists_retained=True)
                        elif self.stop_assists():
                            self.pad_clear()
                            self.event("healthy_owned_native_preserved", field_attempted=False,
                                       guard_time=self.preserved_guard["time"], identity=self.identity)
                        else:
                            self.close_native()
                    else:
                        self.close_owned_trial()
            self.event("trial_closed", field_attempted=self.field_attempted, last_written=self.last_written,
                       elapsed_bound_overrun=max(0, time.monotonic() - self.deadline))

    def stop_children(self):
        # Signal only the exact recorded PID/starttime and complete argv, never
        # docker exec's host client or an unrelated guest Python process.
        stop = ("import json,os,signal,sys;from pathlib import Path;"
                "x=json.loads(Path(sys.argv[1]).read_text());p=Path('/proc/'+str(x['pid']));"
                "s=(p/'stat').read_text().rsplit(')',1)[1].split()[19];"
                "a=[v.decode() for v in (p/'cmdline').read_bytes().split(bytes([0])) if v];"
                "assert s==x['start_ticks'] and a==x['argv'];"
                "os.kill(x['pid'],int(sys.argv[2]))")
        path = "/run/evidence/" + self.output.name + "/"
        for name, child, signal in (("recorder", self.recorder, 2), ("reader", self.reader, 15)):
            if child is None or child.poll() is not None:
                continue
            try:
                stopped = subprocess.run(self.command(["python3", "-c", stop, path + name + ".json", str(signal)]),
                                         timeout=5, capture_output=True, check=False)
                self.event("owned_child_stop", name=name, returncode=stopped.returncode)
                child.wait(timeout=8)
            except subprocess.SubprocessError as error:
                self.event("owned_child_stop_error", name=name, error=str(error))

    def stop_assists(self):
        clean = True
        for child_key in ("assistance_child", "ammo_child"):
            child = self.proof.get(child_key)
            if not child:
                continue
            stop = ("import json,os,signal,sys;from pathlib import Path;"
                    "x=json.loads(Path(sys.argv[1]).read_text());p=Path('/proc/'+str(x['pid']));"
                    "s=(p/'stat').read_text().rsplit(')',1)[1].split()[19];"
                    "a=[v.decode() for v in (p/'cmdline').read_bytes().split(bytes([0])) if v];"
                    "assert s==x['start_ticks'] and a==x['argv'];os.kill(x['pid'],signal.SIGTERM)")
            result = subprocess.run(self.command(["python3", "-c", stop, child]),
                                    timeout=5, capture_output=True, check=False)
            self.event("owned_assistance_stop", child_key=child_key, returncode=result.returncode)
            clean = clean and result.returncode == 0
        assist = self.proof.get("vitality_receipt")
        if assist:
            result = subprocess.run(self.command(["python3", "/run/tools/rpcs3_vitality_assist.py", "--restore", assist,
                                                  "--output", "/run/evidence/" + self.output.name + "/vitality-restore.json"]),
                                    timeout=8, capture_output=True, check=False)
            self.event("vitality_restore", returncode=result.returncode)
            clean = clean and result.returncode == 0
        return clean

    def close_owned_trial(self):
        self.stop_assists()
        self.close_native()

    def close_native(self):
        self.pad_clear()
        stopped = subprocess.run(self.command(["python3", "/run/tools/rpcs3ctl.py", "stop"]),
                                 timeout=8, capture_output=True, check=False)
        self.event("owned_native_stop", returncode=stopped.returncode)
        for container in (self.container, self.proof["server_container"]):
            result = subprocess.run(["docker", "stop", "-t", "3", container], timeout=10,
                                    capture_output=True, check=False)
            self.event("owned_container_stop", container=container, returncode=result.returncode)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--root", type=Path, required=True)
    parser.add_argument("--container", required=True)
    parser.add_argument("--proof", type=Path, required=True)
    parser.add_argument("--stage", choices=("baseline", "compare"), required=True)
    parser.add_argument("--qualification", type=Path)
    parser.add_argument("--preflight", type=Path)
    parser.add_argument("--run-id", default="010", help="unique ID for this bounded run and its receipts")
    args = parser.parse_args()
    proof = json.loads(args.proof.read_text())
    qualification = json.loads(args.qualification.read_text()) if args.qualification else None
    preflight = json.loads(args.preflight.read_text()) if args.preflight else None
    Trial(args.root, args.container, proof, args.stage, qualification, args.run_id, preflight).execute()


if __name__ == "__main__":
    main()
