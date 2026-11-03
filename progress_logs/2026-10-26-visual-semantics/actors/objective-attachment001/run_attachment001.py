#!/usr/bin/env python3
"""One prearmed, bounded attachment4/-1/4 comparison in the owned container."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import subprocess
import time


class NativeGuardFailure(RuntimeError):
    pass


class NativeApplyTimeout(RuntimeError):
    pass


class UncertainPublication(RuntimeError):
    pass


def require(condition, message):
    if not condition:
        raise RuntimeError(message)


def transition(previous, expected):
    """Only source-ordered states of this exact acknowledged scalar change."""
    old_link, new_link = previous == 4, expected == 4
    return [(previous, previous, old_link), (expected, previous, old_link),
            (expected, expected, old_link), (expected, expected, new_link)]


class Trial:
    def __init__(self, root, container, proof, binding):
        self.root, self.container, self.proof, self.binding = root, container, proof, binding
        self.output = root / "evidence" / "comparison001"
        self.output.mkdir(parents=True, exist_ok=False)
        self.deadline = time.monotonic() + 90
        self.number = 0
        self.last_qualified = 4
        self.last_written = 4
        self.cleanup_started = False
        self.field_write_attempted = False
        self.binary = proof["binary_sha256"]
        self.source = proof["source_digest"]
        self.session = None
        self.baseline = None
        self.admission = None
        self.journal = self.output / "events.jsonl"
        self.env = json.loads((root / "runtime-environment001.json").read_text())
        require(self.env and all(isinstance(k, str) and isinstance(v, str) for k, v in self.env.items()),
                "shared subprocess environment required")

    def event(self, kind, **values):
        with self.journal.open("a") as stream:
            stream.write(json.dumps(dict(kind=kind, unix=time.time(), monotonic=time.monotonic(), **values)) + "\n")

    def remaining(self, cap):
        remaining = min(cap, self.deadline - time.monotonic())
        require(remaining > 0, "prearmed whole-trial bound expired")
        return remaining

    def command(self, arguments):
        result = ["docker", "exec"]
        for key, value in sorted(self.env.items()):
            result += ["-e", key + "=" + value]
        return result + [self.container] + arguments

    def run(self, arguments, *, cap=10):
        return subprocess.run(self.command(arguments), capture_output=True, text=True,
                              timeout=self.remaining(cap), check=True)

    def native(self, label, cap=8):
        self.number += 1
        path = self.output / f"native-{self.number:03d}-{label}.json"
        guest = "/run/evidence/comparison001/" + path.name
        try:
            self.run(["python3", "/run/local-tools/read_attachment001.py", "--pid", str(self.binding["pid"]),
                      "--character", self.binding["character"], "--binding", "/run/evidence/native-binding001.json",
                      "--output", guest], cap=cap)
        except (subprocess.SubprocessError, OSError) as error:
            self.event("native_refused", label=label, path=str(path), error=str(error))
            raise NativeGuardFailure("native guard/read failed; no further field publication") from error
        value = json.loads(path.read_text())
        if not value.get("authority"):
            raise NativeGuardFailure("native sample lacks qualified complete authority")
        return value

    @staticmethod
    def native_tuple(value):
        return (value["authority"]["ObjectiveAttachment"], value["cached_attachment"], value["linked_in_row4"])

    def applied(self, label, expected, previous, *, bound=5):
        allowed = transition(previous, expected)
        end = min(self.deadline, time.monotonic() + bound)
        pending = None
        while True:
            value = self.native(label, cap=max(.01, min(8, end - time.monotonic())))
            actual = self.native_tuple(value)
            if actual not in allowed:
                raise NativeGuardFailure("foreign/superseding native tuple: " + repr(actual))
            wanted = (expected, expected, expected == 4)
            if actual == wanted:
                if pending is None or (value["tick"] > pending["tick"] and
                                       value["completed_buffer_sequence"] != pending["completed_buffer_sequence"]):
                    self.last_qualified = expected
                    self.event("native_applied", label=label, expected=expected, sample=value)
                    return value
            pending = pending or value
            if time.monotonic() >= end:
                raise NativeApplyTimeout("acknowledged attachment did not settle within its application bound")
            time.sleep(min(.1, max(0, end - time.monotonic())))

    def request(self, action, label, value=None):
        duration = self.remaining(10)
        item = dict(case_id="ACT-ATTACHMENT001-" + label, action=action, scope="activity", domain="squad",
                    catalog="devils-lair", registry=0x4C63792C, family=1, sensor_name="sq_objective_fallen01a",
                    baseline_id="ACT-ATTACHMENT001-original", deadline_unix_milli=int((time.time() + duration) * 1000))
        if self.session:
            item["expected_session_id"] = self.session
        if action == "publish":
            item.update(field="/ObjectiveAttachment", value=value)
        blob = (json.dumps(item, sort_keys=True) + "\n").encode()
        digest = hashlib.sha256(blob).hexdigest()
        original = self.output / (label + ".request.json")
        original.write_bytes(blob)
        temporary = self.root / "probe" / (label + ".tmp")
        with temporary.open("xb") as stream:
            stream.write(blob)
            stream.flush()
            os.fsync(stream.fileno())
        os.replace(temporary, self.root / "probe" / "request.json")
        if action in ("publish", "restore"):
            self.field_write_attempted = True
        self.event("request_published", label=label, action=action, request_sha256=digest)
        end = min(self.deadline, time.monotonic() + duration)
        while time.monotonic() < end:
            receipts = self.root / "probe" / "receipts.jsonl"
            if receipts.exists():
                for line in receipts.read_text().splitlines():
                    try:
                        receipt = json.loads(line)
                    except json.JSONDecodeError:
                        continue  # Only a partial appended line; retain and inspect the complete line later.
                    if receipt.get("case_id") != item["case_id"] or receipt.get("status") == "planned":
                        continue
                    (self.output / (label + ".receipt.json")).write_text(json.dumps(receipt, indent=2) + "\n")
                    require(receipt.get("request_sha256") == digest and receipt.get("binary_sha256") == self.binary
                            and receipt.get("source_digest") == self.source, "receipt source/request identity differs")
                    status = receipt["status"]
                    if status == "publication_error_state_may_be_uncertain":
                        raise UncertainPublication("publication outcome uncertain; no retry or cleanup write")
                    require(status == ("observed" if action in ("inspect", "capture") else "written"),
                            "private request refused: " + str(receipt.get("error")))
                    result = receipt["result"]
                    if self.admission is not None:
                        for key, expected in self.admission.items():
                            require(result[key] == expected, "server admission changed: " + key)
                    if action in ("publish", "restore"):
                        expected = dict(self.baseline, ObjectiveAttachment=value) if action == "publish" else self.baseline
                        require(result.get("committed") == expected, "whole committed squad differs from sole-field intent")
                        self.last_written = expected["ObjectiveAttachment"]
                    self.event("receipt", label=label, status=status)
                    return result
            time.sleep(.05)
        if action in ("publish", "restore"):
            raise UncertainPublication("receipt deadline expired after publication; no retry or cleanup write")
        raise TimeoutError("read-only request deadline expired")

    def screenshot(self, label):
        path = self.output / (label + ".png")
        started = time.time()
        self.run(["python3", "/run/tools/rpcs3ctl.py", "screenshot", "/run/evidence/comparison001/" + path.name,
                  "--full-screen"], cap=7)
        self.event("original", label=label, start_unix=started, end_unix=time.time(),
                   path=str(path), sha256=hashlib.sha256(path.read_bytes()).hexdigest())

    def observe(self, label, expected):
        end = min(self.deadline, time.monotonic() + 6)
        samples = []
        while time.monotonic() < end:
            samples.append(self.applied(label, expected, expected, bound=3))
            time.sleep(min(.7, max(0, end - time.monotonic())))
        if len(samples) >= 2:
            ratio = (samples[-1]["tick"] - samples[0]["tick"]) / (samples[-1]["end_unix"] - samples[0]["end_unix"])
            self.event("loaded_native_clock", label=label, ticks_per_wall_second=ratio)
            require(20 <= ratio <= 40, "native clock slowed under actual reader/recorder load")
        self.screenshot(label)

    def cleanup(self):
        if self.cleanup_started or self.last_written != -1:
            return
        self.cleanup_started = True
        # Requalify source/owner and only either exact known written predecessor.
        current = self.native("cleanup-prewrite")
        allowed = transition(4, -1) + transition(-1, 4)
        if self.native_tuple(current) not in allowed:
            raise NativeGuardFailure("cleanup lost exact known source state")
        self.request("restore", "failure-restore")
        self.applied("failure-restore", 4, -1)
        self.event("guarded_cleanup_written", positive_A2_claim=False)

    def execute(self):
        video = None
        try:
            first = self.applied("preflight-A", 4, 4)
            time.sleep(2)
            second = self.applied("preflight-clock", 4, 4)
            ratio = (second["tick"] - first["tick"]) / (second["end_unix"] - first["end_unix"])
            self.event("native_clock", ticks_per_wall_second=ratio)
            require(20 <= ratio <= 40, "native gameplay clock is not healthy near30Hz")
            inspected = self.request("inspect", "inspect")
            require(inspected["current"]["Index"] == 152, "server Current152 required")
            self.session = inspected["session_id"]
            self.admission = {key: inspected[key] for key in
                              ("session_id", "catalog", "activity", "selection", "generation", "occurrence", "epoch", "current", "character_key")}
            captured = self.request("capture", "capture")
            self.baseline = captured["baseline"]
            state = self.binding["authority"]
            for field in ("AIObjective", "DesiredMemberCounts", "Generation", "SpawnSeed", "Unknown68", "ObjectiveAttachment", "Unknown75"):
                require(self.baseline[field] == state[field], "server/native baseline differs: " + field)
            video_path = "/run/evidence/comparison001/original.mp4"
            arguments = ["ffmpeg", "-nostdin", "-y", "-loglevel", "error", "-f", "x11grab", "-draw_mouse", "0",
                         "-framerate", "15", "-video_size", "1280x720", "-i", ":99", "-t", "45", "-an",
                         "-c:v", "libx264", "-preset", "ultrafast", "-crf", "22", video_path]
            recorder = (
                "import subprocess,json,time,sys;from pathlib import Path;"
                "p=subprocess.Popen(sys.argv[2:]);"
                "start=Path('/proc/'+str(p.pid)+'/stat').read_text().rsplit(')',1)[1].split()[19];"
                "Path(sys.argv[1]).write_text(json.dumps(dict(pid=p.pid,starttime=start,argv=sys.argv[2:],unix=time.time())));"
                "sys.exit(p.wait())")
            video = subprocess.Popen(self.command(["python3", "-c", recorder,
                                                     "/run/evidence/comparison001/recorder-pid.json", *arguments]), stdout=subprocess.DEVNULL,
                                     stderr=(self.output / "recorder.stderr").open("w"))
            self.event("recorder_started", requested_wall_duration=45)
            self.observe("A-row4", 4)
            require(video.poll() is None and (self.output / "recorder-pid.json").exists(),
                    "recorder failed before treatment")
            self.request("publish", "B-detached", -1)
            self.applied("B-detached", -1, 4)
            self.observe("B-detached", -1)
            self.cleanup_started = True
            self.request("restore", "A2-row4")
            self.applied("A2-row4", 4, -1)
            self.observe("A2-row4", 4)
            self.event("comparison_completed", last_written=self.last_written)
        except (NativeGuardFailure, UncertainPublication):
            self.event("refused_without_further_publication", last_written=self.last_written,
                       cleanup_started=self.cleanup_started)
            raise
        except Exception as error:
            self.event("known_action_failure", error=repr(error), last_written=self.last_written)
            self.cleanup()
            raise
        finally:
            if video is not None:
                # Finalize only our exact ffmpeg child promptly, including after
                # a field guard refusal. Never wait45s to begin owned teardown.
                stop_recorder = (
                    "import json,os,signal;from pathlib import Path;"
                    "x=json.loads(Path('/run/evidence/comparison001/recorder-pid.json').read_text());"
                    "p=Path('/proc/'+str(x['pid']));"
                    "start=(p/'stat').read_text().rsplit(')',1)[1].split()[19];"
                    "argv=(p/'cmdline').read_bytes().split(bytes([0]));"
                    "assert start==x['starttime'] and argv[0]==b'ffmpeg' and "
                    "b'/run/evidence/comparison001/original.mp4' in argv;"
                    "os.kill(x['pid'],signal.SIGINT)")
                try:
                    if video.poll() is None:
                        stopped = subprocess.run(self.command(["python3", "-c", stop_recorder]),
                                                 timeout=5, capture_output=True, text=True, check=False)
                        self.event("owned_recorder_stop", returncode=stopped.returncode)
                    video.wait(timeout=8)
                    self.event("recorder_finalized", returncode=video.returncode)
                except subprocess.SubprocessError as error:
                    self.event("recorder_finalize_error", error=str(error))
            assist = self.proof.get("vitality_receipt")
            if assist:
                try:
                    restored = subprocess.run(self.command(["python3", "/run/tools/rpcs3_vitality_assist.py",
                                                            "--restore", assist, "--output",
                                                            "/run/evidence/comparison001/vitality-restore.json"]),
                                              timeout=10, capture_output=True, text=True, check=False)
                    self.event("vitality_cleanup", returncode=restored.returncode)
                except subprocess.SubprocessError as error:
                    self.event("vitality_cleanup_error", error=str(error))
            if self.field_write_attempted:
                # A semantic uncertainty ends this disposable native lifetime.
                # Closing exact owned containers never republishes a field.
                for command in (["python3", "/run/tools/rpcs3ctl.py", "pad", "clear", "--all"],
                                ["python3", "/run/tools/rpcs3ctl.py", "stop"]):
                    try:
                        subprocess.run(self.command(command), timeout=8, capture_output=True, check=False)
                    except subprocess.SubprocessError as error:
                        self.event("owned_native_teardown_error", error=str(error))
                for container in (self.container, self.proof["server_container"]):
                    try:
                        closed = subprocess.run(["docker", "stop", "-t", "3", container],
                                                timeout=10, capture_output=True, text=True, check=False)
                        self.event("owned_container_closed", container=container, returncode=closed.returncode)
                    except subprocess.SubprocessError as error:
                        self.event("owned_container_close_error", container=container, error=str(error))
            self.event("trial_closed", elapsed_bound_overrun=max(0, time.monotonic() - self.deadline))


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--root", type=Path, required=True)
    parser.add_argument("--container", required=True)
    parser.add_argument("--proof", type=Path, required=True)
    args = parser.parse_args()
    proof = json.loads(args.proof.read_text())
    binding = json.loads((args.root / "evidence" / "native-binding001.json").read_text())
    Trial(args.root, args.container, proof, binding).execute()


if __name__ == "__main__":
    main()
