#!/usr/bin/env python3
"""One prepared objective22/20/captured22 block; no successful write is replayed."""
import argparse
import hashlib
import json
import math
from pathlib import Path
import subprocess
import sys
import time

from bounded_recording009 import BoundedRecording
from call_support009 import UncertainWrite, exchange, json_lines
from decode_assignment005 import RecordDecoder


SAMPLER_STOP_SCRIPT = """import json
import os
import pathlib
import signal
import sys
record = json.loads(pathlib.Path(sys.argv[1]).read_text())
process = pathlib.Path('/proc') / str(record['pid'])
assert record['script'] == 'sample_reference005.py' and record['output'] == sys.argv[2]
if process.exists():
    fields = (process / 'stat').read_text().rsplit(')', 1)[1].split()
    arguments = (process / 'cmdline').read_bytes().split(bytes([0]))
    assert int(fields[19]) == record['start_ticks'] and sys.argv[2].encode() in arguments
    assert any(pathlib.Path(value.decode()).name == 'sample_reference005.py' for value in arguments if value)
    os.kill(record['pid'], signal.SIGTERM)
"""


def applied(sample, objective):
    indices = (113,) if objective == 20 else (134, 135)
    reference = dict(Registry=0x4C63792C, Family=3, Index=objective)
    other = 22 if objective == 20 else 20
    return (sample["authority"]["AIObjective"] == sample["cached_ref"] == reference
            and sample["authority"]["ObjectiveAttachment"] == sample["cached_attachment"] == 4
            and sample["row_chains"][str(objective)]["linked"]
            and not sample["row_chains"][str(other)]["linked"]
            and sample["assignment_matches_cached_row"]
            and sample["selected_area_set_index"] in indices)


def sensitive_baseline(sample, candidate_owners, areas):
    if not applied(sample, 22) or len(sample["members"]) != 5:
        raise RuntimeError("sensitive baseline requires original objective22/row4/set/slot and five members")
    targets = sample["member_positions"]["targets"]
    if set(candidate_owners) != {member["owner"] for member in targets}:
        raise RuntimeError("complete native cohort candidate set required")
    distances = {}
    for member in targets:
        if len(member["position"]) != 3 or not all(math.isfinite(value) for value in member["position"]):
            raise RuntimeError("finite native cohort positions required")
        x, y, _ = member["position"]
        distances[str(member["owner"])] = min(
            math.hypot(max(area["minimum"][0] - x, 0, x - area["maximum"][0]),
                       max(area["minimum"][1] - y, 0, y - area["maximum"][1]))
            for area in areas)
    # Individual on-screen owner identities are not assumed. Requiring every
    # bound member outside makes any actually visible subset sensitive.
    if len(distances) != 5 or min(distances.values()) < 2:
        raise RuntimeError("every bound cohort member must lie outside all B-region AABBs by2m")
    return distances


def written_frame(proof, receipt):
    from analyze_story_sensors import sensor_records
    expected = receipt["result"]
    matches = []
    for row in json_lines(Path(proof["trace_path"])):
        if (row.get("kind") != "bap_frame" or row.get("direction") != "server_to_client"
                or row.get("conn_index") != proof["activity_connection"] or row.get("id") != 9):
            continue
        packet = bytes.fromhex(row.get("payload_hex", ""))
        if len(packet) < 17 or int.from_bytes(packet[9:13], "big") != 5:
            continue
        if len(packet) != 17 + int.from_bytes(packet[13:17], "big"):
            raise RuntimeError("incomplete actual whole S05 envelope")
        state = sensor_records(packet[17:], include_payload=True)
        selected = [record for record in state["records"] if
                    (record["key"], record["variant"], record["index"]) == ("4c63792c", 1, 24)]
        if (state["epoch"] == expected["epoch"] and state["sequence"] == expected["sensor_sequence_after"]
                and len(selected) == 1):
            matches.append(dict(frame_order=row["frame_order"], frame_ts=row["frame_ts"],
                                context=row["context"], epoch=state["epoch"], sequence=state["sequence"],
                                record=selected[0], whole_envelope_hex=packet.hex(),
                                body_sha256=hashlib.sha256(packet[17:]).hexdigest()))
    if len(matches) != 1:
        raise RuntimeError("one exact actual whole written F1 frame required")
    return matches[0]


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--root", type=Path, required=True)
    parser.add_argument("--proof", type=Path, required=True)
    parser.add_argument("--view", type=Path, required=True)
    parser.add_argument("--tools", type=Path, required=True)
    parser.add_argument("--run-id", required=True)
    args = parser.parse_args()
    if not 1 <= len(args.run_id) <= 24 or not args.run_id.replace("-", "").isalnum():
        raise RuntimeError("bounded unique simple block ID required")
    sys.path.insert(0, str(args.tools.resolve(strict=True)))
    proof = json.loads(args.proof.read_text())
    decoder = RecordDecoder(proof["native_elf"])
    source = json.loads(Path(__file__).with_name("source001.json").read_text())
    areas = next(row["areas"] for row in source["parents"] if row["binding"]["index"] == 20)
    view = json.loads(args.view.read_text())
    if (view.get("process") != [proof["pid"], proof["start_ticks"]]
            or view.get("guardian") != proof["guardian"] or not view.get("candidate_owners")
            or view.get("cohort_region_visible") is not True
            or not 0 <= time.time() - view.get("observed_unix", 0) <= 60
            or hashlib.sha256(Path(view["image"]).read_bytes()).hexdigest() != view.get("image_sha256")):
        raise RuntimeError("fresh same-lifetime reviewed original cohort view required")
    output = args.root / "evidence" / ("reference-" + args.run_id)
    output.mkdir(exist_ok=False)
    guest_directory = "/run/evidence/" + output.name
    samples = output / "samples.jsonl"
    environment = json.loads(Path(proof["environment_file"]).read_text())
    environment["PYTHONPATH"] = "/run/tools:/run/local-tools"
    guest = ["docker", "exec"]
    for key, value in sorted(environment.items()):
        guest += ["-e", key + "=" + value]
    guest += [proof["client_container"]]
    prefix = "ACTORS-OBJECTIVE-REFERENCE-" + args.run_id
    request_base = dict(scope="activity", domain="squad", catalog="devils-lair", registry=0x4C63792C,
                        family=1, sensor_name="sq_objective_fallen01a", baseline_id=prefix + "-capture",
                        expected_session_id=proof["session_id"])
    recording = BoundedRecording(guest, output, guest_directory)
    process = None
    stderr = None
    accepted_step, uncertain = 0, False
    end = time.monotonic() + 75
    result = dict(status="started", view=view, writes=[], holds=[])

    def fresh(check_recording=True):
        if check_recording:
            recording.check()
        if time.monotonic() >= end or process is None or process.poll() is not None:
            raise RuntimeError("original block bound expired or owned sampler stopped")
        all_rows = json_lines(samples)
        if all_rows and all_rows[-1].get("status") == "refused":
            raise RuntimeError("native sampler refused the current scope")
        rows = [row for row in all_rows if row.get("status") == "sample"]
        if not rows or not 0 <= time.time() - rows[-1]["end_unix"] <= 1.5:
            raise RuntimeError("no fresh fully guarded assignment observation")
        return rows[-1]

    def request(action, label, cleanup=False):
        nonlocal accepted_step
        before = fresh(check_recording=not cleanup)
        if action == "publish":
            result["fresh_pre_B_distances"] = sensitive_baseline(
                before, view["candidate_owners"], areas)
            result["fresh_pre_B_sample_end_unix"] = before["end_unix"]
        item = dict(request_base, case_id=prefix + "-" + label, action=action,
                    deadline_unix_milli=int((time.time() + min(5, end - time.monotonic())) * 1000))
        if action == "publish":
            item.update(field="/AIObjective", value=dict(Registry=0x4C63792C, Family=3, Index=20))
        receipt = exchange(args.root, proof, item, output)
        if action in ("publish", "restore"):
            accepted_step = 1 if action == "publish" else 2
            result["writes"].append(dict(action=action, receipt=receipt))
            frame = written_frame(proof, receipt)
            decoded = decoder.decode(frame["record"])
            committed = receipt["result"]["committed"]
            if (decoded["attachment"] != committed["ObjectiveAttachment"] or decoded["selector"] != 6
                    or decoded["AIObjective"] != committed["AIObjective"]
                    or decoded["generation"] != committed["Generation"] or decoded["seed"] != committed["SpawnSeed"]):
                raise RuntimeError("actual full native F1 decode differs from committed source state")
            result["writes"][-1].update(frame=frame, decoded=decoded)
        return receipt

    def hold(label, objective, seconds, applied_after=0):
        start = time.monotonic()
        observed, frames = [], []
        saved = set()
        while time.monotonic() - start < seconds:
            sample = fresh()
            if sample["start_unix"] < applied_after:
                time.sleep(0.025)
                continue
            if label == "A" and not applied(sample, 22):
                raise RuntimeError("original A assignment changed without treatment")
            observed.append(sample)
            elapsed = time.monotonic() - start
            for moment in (1, 5, seconds - 1):
                if elapsed >= moment and moment not in saved:
                    name = f"{label}-objective{objective}-{moment:g}.png"
                    host, container = output / name, guest_directory + "/" + name
                    subprocess.run(guest + ["python3", "/run/tools/rpcs3ctl.py", "screenshot", container,
                                            "--full-screen"], check=True, capture_output=True, timeout=4)
                    frames.append(dict(path=str(host), unix=time.time(), sha256=hashlib.sha256(host.read_bytes()).hexdigest()))
                    saved.add(moment)
            time.sleep(0.05)
        if not observed:
            raise RuntimeError("bounded hold produced no guarded samples")
        entry = dict(label=label, objective=objective, seconds=seconds, samples=observed, originals=frames,
                     actual_assignment_observed=any(applied(row, objective) for row in observed))
        result["holds"].append(entry)
        return entry

    try:
        recording.start()
        stderr = (output / "sampler.stderr").open("xb")
        process = subprocess.Popen(guest + ["python3", "/run/local-tools/sample_reference005.py",
                                   "--binding", proof["container_binding"], "--output", guest_directory + "/samples.jsonl",
                                   "--seconds", "70"], stdout=subprocess.DEVNULL, stderr=stderr)
        wait_end = time.monotonic() + 8
        while not samples.exists() or not any(row.get("status") == "sample" for row in json_lines(samples)):
            recording.check()
            if process.poll() is not None or time.monotonic() >= wait_end:
                raise RuntimeError("owned assignment sampler did not establish readiness")
            time.sleep(0.05)
        baseline = fresh()
        result["baseline_distances"] = sensitive_baseline(baseline, view["candidate_owners"], areas)
        result["capture"] = request("capture", "capture")
        hold("A", 22, 12)
        request("publish", "B")
        hold("B", 20, 15, result["writes"][-1]["frame"]["frame_ts"])
        request("restore", "restored")
        hold("A2", 22, 12, result["writes"][-1]["frame"]["frame_ts"])
        result["status"] = "bounded_block_complete_observations_require_review"
    except UncertainWrite as error:
        uncertain = True
        result.update(status="uncertain_write_no_retry", error=str(error))
    except BaseException as error:
        result.update(status="block_refused_or_incomplete", error=str(error))
    finally:
        if accepted_step == 1 and not uncertain:
            try:
                result["cleanup"] = request("restore", "cleanup-captured", cleanup=True)
            except UncertainWrite as error:
                uncertain = True
                result["cleanup_error"] = "uncertain_write_no_retry: " + str(error)
            except BaseException as error:
                result["cleanup_error"] = str(error)
        try:
            samples.with_suffix(".stop").write_text("owned assignment block ended\n")
        except OSError as error:
            result["sampler_stop_marker_error"] = str(error)
        try:
            if process is not None:
                try:
                    process.wait(timeout=4)
                except subprocess.TimeoutExpired:
                    # Stop only the exact process tied to this immutable output.
                    subprocess.run(guest + ["python3", "-c", SAMPLER_STOP_SCRIPT, guest_directory + "/sampler-process.json",
                                            guest_directory + "/samples.jsonl"], check=True, capture_output=True, timeout=4)
                    process.wait(timeout=3)
        except BaseException as error:
            result["sampler_cleanup_error"] = str(error)
        try:
            recording.finish()
        except BaseException as error:
            result["recording_cleanup_error"] = str(error)
        if stderr is not None:
            stderr.close()
        result.update(accepted_step=accepted_step, uncertain=uncertain, finished_unix=time.time())
        (output / "result.json").write_text(json.dumps(result, indent=2) + "\n")
        print(json.dumps(dict(output=str(output), status=result["status"], accepted_step=accepted_step, uncertain=uncertain)))


if __name__ == "__main__":
    main()
