#!/usr/bin/env python3
"""Continue only unused Immediate/restoration after the proven normal return.

The supervisor supplies a fresh whole-door view receipt before this block and
checks two original normal-leg images at its bounded visual gate. A missing
or failed gate returns the already accepted normal close to the captured target
only when a fresh fully guarded observation permits that unused return step.
"""
import argparse
import hashlib
import importlib
import json
from pathlib import Path
import subprocess
import sys
import time

from bounded_recording009 import BoundedRecording
from call_support009 import UncertainWrite, exchange, json_lines, written_frame
from decode_record009 import RecordDecoder


def fields(step):
    if step not in range(5):
        raise RuntimeError("invalid device step")
    values = {f"field{i}": 0 for i in range(9)}
    values.update(field6=step + 1, field7=int(step == 3), field8=int(step % 2 == 0))
    return values


def expected(step):
    return dict(revision=step + 1, immediate_revision=int(step >= 3),
                target=int(step % 2 == 0))


def channel_matches(sample, step, settled=False):
    actual = sample["physical"]["channels"][2]
    wanted = expected(step)
    if any(actual[key] != value for key, value in wanted.items()):
        return False
    return not settled or abs(actual["current"] - wanted["target"]) <= 1e-5


def latest(samples, process, recording, held, step=None, settled=False, after=0):
    recording.check()
    if process.poll() is not None:
        raise RuntimeError("owned door sampler stopped")
    rows = [row for row in json_lines(samples) if row.get("status") == "sample"]
    if not rows or not 0 <= time.time() - rows[-1]["read_end_unix"] <= 2:
        raise RuntimeError("no fresh fully guarded door observation")
    row = rows[-1]
    if row["read_start_unix"] < after:
        raise RuntimeError("fresh door observation precedes written F4")
    if held is not None and row["physical"]["channels"][:2] != held:
        raise RuntimeError("physical channels0/1 changed")
    if step is not None and not channel_matches(row, step, settled):
        raise RuntimeError("native target/applied counters or endpoint differ")
    return row


def await_step(samples, process, recording, held, step, after=0, seconds=4, settled=False):
    end = time.monotonic() + seconds
    while time.monotonic() < end:
        latest(samples, process, recording, held)
        candidates = [row for row in json_lines(samples) if row.get("status") == "sample"
                      and row["read_start_unix"] >= after and channel_matches(row, step, settled)]
        if candidates:
            first = candidates[0]
            if held is not None and first["physical"]["channels"][:2] != held:
                raise RuntimeError("physical channels0/1 changed in first applied sample")
            return first
        time.sleep(.025)
    raise RuntimeError("no exact applied door step in bounded read window")


def normal_sensitive(rows):
    return any(channel_matches(row, 1)
               and 0 < row["physical"]["channels"][2]["current"] < 1
               for row in rows)


def validate_view(path, proof):
    row = json.loads(path.read_text())
    identity = [proof[key] for key in ("pid", "start_ticks", "guardian")]
    if (row.get("identity") != identity or row.get("door_owner") != proof["door_owner"]
            or not 0 <= time.time() - row.get("observed_unix", 0) <= 60
            or not all(row.get(key) is True for key in
                       ("whole_door_visible", "stable_support_verified", "outside_motion_path"))):
        raise RuntimeError("fresh whole-door view and supported outside floor required")
    if hashlib.sha256(Path(row["image"]).read_bytes()).hexdigest() != row.get("image_sha256"):
        raise RuntimeError("qualified view original differs")
    return row


def validate_normal_approval(path, images, proof):
    row = json.loads(path.read_text())
    if (row.get("normal_motion_visible") is not True
            or row.get("door_owner") != proof["door_owner"]
            or not 0 <= time.time() - row.get("observed_unix", 0) <= 15
            or row.get("images") != images):
        raise RuntimeError("exact normal-leg originals do not have a fresh positive visual review")
    for image in images:
        if hashlib.sha256(Path(image["path"]).read_bytes()).hexdigest() != image["sha256"]:
            raise RuntimeError("normal motion image changed")
    return row


def stop_sampler(process, samples, guest_command, container_output):
    samples.with_suffix(".stop").write_text("owned door block finished\n")
    try:
        process.wait(timeout=3)
        return
    except subprocess.TimeoutExpired:
        pass
    cleanup = '''import json,os,pathlib,signal,sys
output=pathlib.Path(sys.argv[1]);record=json.loads((output.parent/'sampler-process.json').read_text())
assert record['output']==str(output) and record['script']=='read_door008.py'
p=pathlib.Path('/proc')/str(record['pid'])
if p.exists():
 fields=(p/'stat').read_text().rsplit(')',1)[1].split()
 argv=(p/'cmdline').read_bytes().split(bytes([0]))
 assert int(fields[19])==record['start_ticks'] and str(output).encode() in argv
 assert any(pathlib.Path(arg.decode()).name=='read_door008.py' for arg in argv if arg)
 os.kill(record['pid'],signal.SIGTERM)
'''
    subprocess.run(guest_command + ["python3", "-c", cleanup, container_output],
                   check=True, capture_output=True, timeout=4)
    process.wait(timeout=3)


def continuation(path, proof, decoder):
    previous = json.loads(path.read_text())
    if (previous.get("accepted_step") != 2 or previous.get("uncertain_write") is not False
            or previous.get("error") != "normal visible sensitivity not approved in bounded window"
            or [row.get("step") for row in previous.get("writes", [])] != [1, 2]):
        raise RuntimeError("only exact successful normal/return with no uncertain write may continue")
    capture = previous["capture"]
    if (capture.get("status") != "observed" or capture.get("binary_sha256") != proof["binary_sha256"]
            or capture.get("source_digest") != proof["source_digest"]
            or capture["result"]["session_id"] != proof["session_id"]):
        raise RuntimeError("original capture belongs to another source/session")
    for row in previous["writes"]:
        receipt = row["receipt"]
        if (receipt.get("status") != "written" or receipt.get("binary_sha256") != proof["binary_sha256"]
                or receipt.get("source_digest") != proof["source_digest"]):
            raise RuntimeError("original publication is not a whole written result")
        actual = written_frame(proof, receipt)
        if actual != row["frame"] or decoder.decode(actual["record"]) != row["native_decoded"]:
            raise RuntimeError("original full wire/native join changed")
    return previous


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--root", type=Path, required=True)
    parser.add_argument("--proof", type=Path, required=True)
    parser.add_argument("--tools", type=Path, required=True)
    parser.add_argument("--view", type=Path, required=True)
    parser.add_argument("--run-id", required=True)
    parser.add_argument("--continue-from", type=Path, required=True)
    args = parser.parse_args()
    if not 1 <= len(args.run_id) <= 24 or not args.run_id.replace("-", "").isalnum():
        raise RuntimeError("simple bounded unique block ID required")
    sys.path.insert(0, str(args.tools.resolve(strict=True)))
    importlib.import_module("analyze_story_sensors")
    proof = json.loads(args.proof.read_text())
    decoder = RecordDecoder(proof["native_elf"])
    view = validate_view(args.view, proof)
    previous = continuation(args.continue_from, proof, decoder)
    output = args.root / "evidence" / ("door-" + args.run_id)
    output.mkdir(exist_ok=False)
    samples = output / "samples.jsonl"
    container_directory = "/run/evidence/" + output.name
    container_output = container_directory + "/samples.jsonl"
    env = json.loads(Path(proof["environment_file"]).read_text())
    env["PYTHONPATH"] = "/run/tools:/run/local-tools"
    guest_command = ["docker", "exec"]
    for key, value in sorted(env.items()):
        guest_command += ["-e", key + "=" + value]
    guest_command += [proof["client_container"]]
    command = guest_command + ["python3", "/run/local-tools/read_door008.py", "sample",
                              "--pid", str(proof["pid"]), "--start-ticks", str(proof["start_ticks"]),
                              "--guardian", str(proof["guardian"]),
                              "--binding", proof["container_binding"], "--output", container_output,
                              "--seconds", "75"]
    prefix = "ACTORS-F4-IMMEDIATE-" + args.run_id
    base = dict(scope="activity", domain="object", catalog="cayde-stash", registry=0x9D6D5F70,
                family=4, sensor_name="specops_ball_elevator_b.o_door_top",
                expected_session_id=proof["session_id"], baseline_id=previous["capture"]["request"]["baseline_id"])
    recording = BoundedRecording(guest_command, output, container_directory)
    result = dict(status="started", view=view, writes=[], holds=[],
                  original_result=str(args.continue_from),
                  original_result_sha256=hashlib.sha256(args.continue_from.read_bytes()).hexdigest(),
                  prior_refusal_preserved=previous["error"], capture_replayed=False, normal_steps_replayed=False)
    accepted_step, uncertain, process, held = 2, False, None, None
    block_end = time.time() + 60

    def fresh(step, settled=False):
        if time.time() >= block_end:
            raise RuntimeError("original bounded block expired")
        return latest(samples, process, recording, held, step, settled)

    def request(step, label):
        nonlocal accepted_step
        fresh(accepted_step, settled=step == 3)
        action = "restore" if step == 4 else "publish"
        item = dict(base, case_id=prefix + "-" + label, action=action,
                    deadline_unix_milli=int(min(time.time() + 5, block_end) * 1000))
        if action == "publish":
            item.update(field="/arguments/0/fields", value=fields(step))
        receipt = exchange(args.root, proof, item, output)
        accepted_step = step  # A whole-write receipt precedes decoder/observer work.
        result["writes"].append(dict(step=step, label=label, receipt=receipt))
        frame = written_frame(proof, receipt)
        decoded = decoder.decode(frame["record"])
        wanted = [dict(revision=0, immediate_revision=0, target=0)] * 2
        wanted += [dict(revision=step + 1, immediate_revision=int(step == 3),
                        target=int(step % 2 == 0))]
        committed = receipt["result"]["committed"]["arguments"][0]["fields"]
        if decoded["channels"] != wanted or committed != fields(step):
            raise RuntimeError("actual F4 decode differs from exact committed step")
        result["writes"][-1].update(frame=frame, native_decoded=decoded)
        return await_step(samples, process, recording, held, step, frame["frame_ts"])

    def image(name):
        host_path = output / (name + ".png")
        guest_path = container_directory + "/" + host_path.name
        subprocess.run(guest_command + ["python3", "/run/tools/rpcs3ctl.py", "screenshot",
                                       guest_path, "--full-screen"],
                       check=True, capture_output=True, timeout=4)
        return dict(path=str(host_path), sha256=hashlib.sha256(host_path.read_bytes()).hexdigest())

    def hold(step, seconds, images=False):
        start, rows, originals = time.monotonic(), [], []
        captured = set()
        while time.monotonic() - start < seconds:
            row = fresh(step)
            if not rows or rows[-1]["read_end_unix"] != row["read_end_unix"]:
                rows.append(row)
            elapsed = time.monotonic() - start
            if images:
                for index, when in enumerate((.25, 2.5)):
                    if elapsed >= when and index not in captured:
                        originals.append(image(f"normal-{index}"))
                        captured.add(index)
            time.sleep(.025)
        final = fresh(step, settled=True)
        tick_delta = (final["native_ticks"][-1] - rows[0]["native_ticks"][0]) & 0xFFFFFFFF if rows else 0
        if not 0 < tick_delta < 0x80000000:
            raise RuntimeError("native clock failed to advance")
        summary = dict(step=step, seconds=time.monotonic() - start, samples=len(rows),
                       first_unix=rows[0]["read_start_unix"], final_unix=final["read_end_unix"],
                       first_ticks=rows[0]["native_ticks"], final_ticks=final["native_ticks"],
                       current_values=[row["physical"]["channels"][2]["current"] for row in rows],
                       images=originals)
        result["holds"].append(summary)
        return rows, originals

    with (output / "sampler.stdout").open("xb") as stdout, (output / "sampler.stderr").open("xb") as stderr:
        try:
            recording.start()
            result["recording_first_frame"] = recording.first_frame
            process = subprocess.Popen(command, stdout=stdout, stderr=stderr)
            end = time.monotonic() + 4
            while time.monotonic() < end:
                rows = [row for row in json_lines(samples) if row.get("status") == "sample"]
                if rows:
                    held = rows[-1]["physical"]["channels"][:2]
                    break
                if process.poll() is not None:
                    raise RuntimeError("native sampler refused before capture")
                time.sleep(.025)
            fresh(2, settled=True)
            result["capture_reused"] = previous["capture"]
            result["normal_visible_review"] = "Supervisor directly reviewed the two original normal-leg images; root authorized continuation without another human timing gate."
            hold(2, 3)
            first_immediate = request(3, "immediate-close")
            if not channel_matches(first_immediate, 3, settled=True):
                raise RuntimeError("first qualified applied Immediate sample is not at target")
            hold(3, 5)
            request(4, "captured-restore")
            hold(4, 5)
            result["status"] = "qualified_native_comparison_original_visual_review_pending"
        except UncertainWrite as error:
            uncertain = True
            result.update(status="uncertain_write_no_retry", error=str(error))
        except Exception as error:
            result.update(status="stopped_without_repeating_field", error=str(error))
        finally:
            if accepted_step in (1, 3) and not uncertain:
                try:
                    # These are unused authorized steps back to captured target1;
                    # never replay a successful or uncertain publication.
                    step = 2 if accepted_step == 1 else 4
                    request(step, "cleanup-return" if step == 2 else "cleanup-restore")
                    await_step(samples, process, recording, held, step, settled=True)
                    result["cleanup_target_restored"] = True
                except UncertainWrite as error:
                    uncertain = True
                    result["cleanup_error"] = str(error)
                except Exception as error:
                    result["cleanup_error"] = str(error)
            try:
                if process is not None:
                    stop_sampler(process, samples, guest_command, container_output)
                result["sampler_closed"] = True
            except Exception as error:
                result["sampler_cleanup_error"] = str(error)
            try:
                recording.finish()
                result["recorder_closed"] = True
            except Exception as error:
                result["recorder_cleanup_error"] = str(error)
    result.update(accepted_step=accepted_step, uncertain_write=uncertain,
                  live_client_and_server_stopped=False, sampler_command=command)
    (output / "result.json").write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps(dict(status=result["status"], output=str(output))))
    return 0 if result["status"] == "qualified_native_comparison_original_visual_review_pending" else 1


if __name__ == "__main__":
    raise SystemExit(main())
