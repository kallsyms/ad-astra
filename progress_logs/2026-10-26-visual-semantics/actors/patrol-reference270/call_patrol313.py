"""One fixed-generation Patrol.Reference A/B/A2 prompt observation.

No movement, attack or interaction is sent. The controller owner first reviews
the actual Get Mission original and native full terminal/player binding.
"""
import argparse
import hashlib
import json
import math
from pathlib import Path
import subprocess
import sys
import time

from bounded_recording077 import BoundedRecording
from call_support009 import UncertainWrite, exchange, json_lines

STOP = """import json,os,pathlib,signal,sys
record=json.loads(pathlib.Path(sys.argv[1]).read_text());process=pathlib.Path('/proc')/str(record['pid'])
assert record['script']=='sample_patrol310.py' and record['output']==sys.argv[2]
if process.exists():
 fields=(process/'stat').read_text().rsplit(')',1)[1].split();arguments=(process/'cmdline').read_bytes().split(bytes([0]))
 assert int(fields[19])==record['start_ticks'] and sys.argv[2].encode() in arguments
 assert any(pathlib.Path(value.decode()).name=='sample_patrol310.py' for value in arguments if value)
 os.kill(record['pid'],signal.SIGTERM)
"""


def exact_state(row, binding, step):
    expected = [0x0EC11855, 0x210000B7] if step == 1 else [0x811C9DC5, 0xFF00FFFF]
    return (row.get("qualified") and row["target"]["entity_handle"] == binding["terminal_owner"]
            and row["controllers"]["terminal"]["generation"] == binding["generation"]
            and row["controllers"]["terminal"]["reference_words"] == expected
            and row["receiver"]["source_words"] == expected and row["receiver"]["available"])


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--root", type=Path, required=True)
    parser.add_argument("--proof", type=Path, required=True)
    parser.add_argument("--view", type=Path, required=True)
    parser.add_argument("--tools", type=Path, required=True)
    parser.add_argument("--run-id", required=True)
    args = parser.parse_args()
    if not 1 <= len(args.run_id) <= 24 or not args.run_id.replace("-", "").isalnum():
        raise RuntimeError("simple bounded unique run ID required")
    sys.path.insert(0, str(args.tools.resolve(strict=True)))
    from decode_patrol312 import RecordDecoder, written_frame
    proof = json.loads(args.proof.read_text())
    binding = json.loads(Path(proof["binding_file"]).read_text())
    view = json.loads(args.view.read_text())
    if (view.get("process") != binding["process"] or view.get("guardian") != binding["guardian"]
            or view.get("terminal_owner") != binding["terminal_owner"] or not view.get("get_mission_reviewed")
            or not 0 <= time.time() - view.get("observed_unix", 0) <= 180
            or hashlib.sha256(Path(view["image"]).read_bytes()).hexdigest() != view.get("image_sha256")
            or not proof.get("actual_journal_replay") or not proof.get("deployment_full_scope_inspect")):
        raise RuntimeError("fresh actual Get Mission view, native journal replay and deployed scope required")
    decoder = RecordDecoder(proof["native_elf"])
    baseline = proof["baseline_native"]
    output = Path(proof["host_observation_directory"]) / ("patrol-" + args.run_id)
    output.mkdir(exist_ok=False)
    guest_directory = proof["container_observation_directory"].rstrip("/") + "/" + output.name
    environment = json.loads(Path(proof["environment_file"]).read_text())
    environment["PYTHONPATH"] = proof["observer_pythonpath"]
    guest = ["docker", "exec"]
    for key, value in sorted(environment.items()):
        guest += ["-e", key + "=" + value]
    guest += [proof["client_container"]]
    recording = BoundedRecording(guest, output, guest_directory)
    samples = output / "samples.jsonl"
    sampler, stderr = None, None
    accepted, uncertain = 0, False
    end = time.monotonic() + 45
    prefix = "ACTORS-PATROL-REFERENCE-" + args.run_id
    base = dict(scope="activity", domain="object", catalog="patrol", registry=0x639C0B08,
                family=4, sensor_name="patrol_terminal_1._terminal", baseline_id=prefix + "-capture",
                expected_session_id=proof["session_id"])
    result = dict(status="started", view=view, writes=[], originals=[], inputs_sent=0, memory_writes=0,
                  limit="Only typed server Reference publication. No acceptance, progression, marker-Available or field70 Source effect claimed.")

    def await_state(step, after=0, require_recording=True, require_view=True):
        until = min(end, time.monotonic() + 6)
        while time.monotonic() < until:
            if require_recording:
                recording.check()
            if sampler is None or sampler.poll() is not None:
                raise RuntimeError("owned Patrol sampler stopped")
            rows = json_lines(samples)
            if rows and rows[-1].get("status") == "refused":
                raise RuntimeError("owned native reader refused: " + str(rows[-1].get("error")))
            valid = [row for row in rows if row.get("status") == "sample"]
            if valid:
                row = valid[-1]
                if 0 <= time.time() - row["end_unix"] <= 1.5 and row["start_unix"] >= after and exact_state(row, binding, step):
                    actor = row["living"]["actor"]
                    distance = sum((a - b) ** 2 for a, b in zip(actor["position"], view["position"]))
                    angular = [abs(math.atan2(math.sin(a - b), math.cos(a - b))) for a, b in zip(actor["angles"], view["angles"])]
                    if require_view and (distance > .25 or max(angular) > .03):
                        raise RuntimeError("reviewed fixed terminal/player view changed")
                    return row
            time.sleep(.025)
        raise RuntimeError("fresh exact applied Reference not observed within6s")

    def request(action, step):
        nonlocal accepted, uncertain
        await_state(accepted, require_recording=action != "restore", require_view=action != "restore")
        item = dict(base, case_id=prefix + "-" + action, action=action,
                    deadline_unix_milli=int((time.time() + min(5, end - time.monotonic())) * 1000))
        if action == "publish":
            item.update(field="/ReferenceStep", value=1)
        receipt = exchange(args.root, proof, item, output)
        if action in ("publish", "restore"):
            accepted, uncertain = step, True
            written = dict(step=step, receipt=receipt)
            result["writes"].append(written)
            try:
                frame = written_frame(proof, receipt)
                written.update(frame=frame, decoded=decoder.check(frame["record"], step, baseline))
                written["first_qualified_application"] = await_state(step, after=frame["frame_ts"], require_recording=action != "restore", require_view=action != "restore")
            except BaseException as error:
                raise UncertainWrite("written Reference failed wire/native/application qualification; no subsequent publication: " + str(error)) from error
            uncertain = False

    def original(label, step):
        before = await_state(step)
        name = label + "-original.png"
        started = time.time()
        subprocess.run(guest + ["python3", "/run/tools/rpcs3ctl.py", "screenshot", guest_directory + "/" + name, "--full-screen"],
                       check=True, capture_output=True, timeout=4)
        finished = time.time()
        after = await_state(step, after=finished)
        result["originals"].append(dict(label=label, path=str(output / name), start_unix=started, end_unix=finished,
            sha256=hashlib.sha256((output / name).read_bytes()).hexdigest(), before=before, after=after,
            visual_qualification="Pending actual prompt/image review; native eligibility is separate from pixels."))

    try:
        recording.start()
        stderr = (output / "sampler.stderr").open("xb")
        sampler = subprocess.Popen(guest + ["python3", proof["observer_directory"] + "/sample_patrol310.py",
            "--binding", proof["container_binding"], "--output", guest_directory + "/samples.jsonl", "--seconds", "43"],
            stdout=subprocess.DEVNULL, stderr=stderr)
        await_state(0)
        request("capture", 0)
        for step, label in ((0, "A-null"), (1, "B-filter"), (2, "A2-restored")):
            if step:
                request("publish" if step == 1 else "restore", step)
            original(label + "-early", step)
            until = min(end, time.monotonic() + 3)
            while time.monotonic() < until:
                await_state(step)
                time.sleep(.1)
            original(label + "-late", step)
        result["status"] = "completed_pending_prompt_review"
    except BaseException as error:
        uncertain = uncertain or isinstance(error, UncertainWrite)
        result.update(status="uncertain_write_no_retry" if uncertain else "stopped", error=str(error))
        raise
    finally:
        if accepted == 1 and not uncertain and time.monotonic() < end:
            try:
                request("restore", 2)
                result["cleanup_restored"] = await_state(2, require_recording=False, require_view=False)
            except BaseException as error:
                result["cleanup_restore_error"] = str(error)
                if isinstance(error, UncertainWrite):
                    uncertain = True
                    result["status"] = "uncertain_write_no_retry"
        try:
            samples.with_suffix(".stop").write_text("stop\n")
        except OSError as error:
            result["stop_marker_error"] = str(error)
        if sampler:
            try:
                sampler.wait(timeout=2)
            except subprocess.TimeoutExpired:
                try:
                    subprocess.run(guest + ["python3", "-c", STOP, guest_directory + "/samples-process.json", guest_directory + "/samples.jsonl"],
                                   check=True, capture_output=True, timeout=4)
                    sampler.wait(timeout=3)
                except BaseException as error:
                    result["sampler_stop_error"] = str(error)
        if stderr:
            stderr.close()
        try:
            result["recording"] = recording.finish()
        except BaseException as error:
            result["recording_finish_error"] = str(error)
        result.update(last_accepted_step=accepted, uncertain=uncertain, end_unix=time.time())
        (output / "block313.json").write_text(json.dumps(result, indent=2) + "\n")


if __name__ == "__main__":
    main()
