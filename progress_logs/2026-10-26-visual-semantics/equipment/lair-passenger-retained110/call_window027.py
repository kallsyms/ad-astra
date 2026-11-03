#!/usr/bin/env python3
"""One held whole Walker command, a fixed continuous view and read-only samples."""

import argparse
import hashlib
import importlib.util
import json
from pathlib import Path
import subprocess
import time


def load(path):
    spec = importlib.util.spec_from_file_location("f37_recording027", path)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--proof", type=Path, required=True)
    args = parser.parse_args()
    proof = json.loads(args.proof.read_text())
    view = proof["reviewed_view"]
    if (view["pid"] != proof["pid"] or view["current"] != 16
            or not 0 <= time.time() - view["observed_unix"] <= 60
            or hashlib.sha256(Path(view["image"]).read_bytes()).hexdigest() != view["sha256"]):
        raise RuntimeError("fresh reviewed same-process Blast view required")
    output = Path(proof["host_output"])
    output.mkdir(exist_ok=False)
    environment = json.loads(Path(proof["environment_file"]).read_text())
    guest = ["docker", "exec"]
    for key, value in sorted(environment.items()):
        guest += ["-e", key + "=" + value]
    guest += [proof["client_container"]]
    status_path = Path(proof["host_timing_directory"]) / "status.json"
    status = json.loads(status_path.read_text())
    if (not status.get("ready") or status["instance_id"] != "devils-lair-760355278d91ee667aa95e2a77aa04b9"
            or time.time() - status_path.stat().st_mtime > 2):
        raise RuntimeError("fresh actual held-command status required")
    result = dict(started_unix=time.time(), session_id=status["session_id"], samples=[],
                  timing_control="Release an existing whole authored outbox command once; no event injection",
                  original_proof_sha256=hashlib.sha256(args.proof.read_bytes()).hexdigest())
    recording = load(proof["recording_helper"]).BoundedRecording(guest, output, proof["guest_output"])

    def journal():
        text = json.dumps(result, indent=2) + "\n"
        (output / "result.json").write_text(text)
        Path(proof["persistent_journal"]).write_text(text)

    def sample(name, binding):
        host_path = output / (name + ".json")
        command = guest + ["python3", proof["reader"], "--pid", str(proof["pid"]),
                           "--source", proof["source"], "--living-reader", proof["living_reader"],
                           "--output", proof["guest_output"] + "/" + host_path.name]
        if binding:
            command += ["--binding", proof["guest_output"] + "/baseline.json"]
        attempt = subprocess.run(command, capture_output=True, timeout=5)
        row = json.loads(host_path.read_text()) if host_path.exists() else dict(qualified=False)
        result["samples"].append(dict(name=name, returncode=attempt.returncode,
                                      observed_unix=time.time(), qualified=row.get("qualified", False),
                                      error=row.get("error"), scalar_applied=row.get("scalar_applied"),
                                      authority_words=row.get("authority_words"), cached_words=row.get("cached_words"),
                                      engine_parent_matches_carrier=row.get("engine_parent_matches_carrier")))
        if attempt.returncode:
            (output / (name + ".stderr")).write_bytes(attempt.stderr)
        journal()
        return row

    try:
        recording.start()
        result["first_continuous_frame"] = recording.first_frame
        baseline = sample("baseline", False)
        if (baseline.get("identity", {}).get("process") != view["process"]
                or baseline.get("identity", {}).get("guardian") != view["guardian"]):
            raise RuntimeError("reviewed view/player lifetime differs from the fresh native baseline")
        if (not baseline.get("qualified") or baseline.get("authority_words", [None])[0] != 0
                or baseline.get("cached_words", [None])[0] != 0
                or baseline.get("authority_ref", {}).get("family") != -1
                or baseline.get("cached_ref", {}).get("family") != -1):
            raise RuntimeError("actual null/zero F37 baseline required before the one request")
        request = dict(case_id="F37-WALKER-ENTRY111", expected_session_id=status["session_id"],
                       deadline_unix_milli=int((time.time() + 70) * 1000))
        request_path = Path(proof["host_timing_directory"]) / "begin.json"
        with request_path.open("x") as stream:
            json.dump(request, stream)
            stream.write("\n")
        result["request"] = request
        result["request_written_unix"] = time.time()
        journal()
        started = time.monotonic()
        next_sample = started
        for index in range(50):
            recording.check()
            delay = next_sample - time.monotonic()
            if delay > 0:
                time.sleep(delay)
            sample(f"sample-{index:03d}", True)
            if index in (0, 2, 10, 22, 35, 49):
                subprocess.run(guest + ["python3", "/run/tools/rpcs3ctl.py", "screenshot", "--full-screen",
                                        proof["guest_output"] + f"/original-{index:03d}.png"],
                               check=True, capture_output=True, timeout=5)
            next_sample += 1
            if time.monotonic() - started >= 50:
                break
        reply_path = Path(proof["host_timing_directory"]) / "begin-result.json"
        result["begin_result"] = json.loads(reply_path.read_text()) if reply_path.exists() else None
        result["status"] = "fixed observation window ended; wire and originals require review"
    except Exception as error:
        result.update(status="refused", error=str(error))
        raise
    finally:
        try:
            recording.finish()
        finally:
            result["ended_unix"] = time.time()
            journal()


if __name__ == "__main__":
    main()
