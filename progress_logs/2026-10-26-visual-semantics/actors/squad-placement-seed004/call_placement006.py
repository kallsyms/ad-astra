"""One fixed placement/seed block over existing whole-write/recording support."""

import argparse
import copy
import hashlib
import json
import math
from pathlib import Path
import subprocess
import sys
import time


HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(HERE.parent / "ai-objective-reference003"))
from bounded_recording009 import BoundedRecording
from call_reference009 import SAMPLER_STOP_SCRIPT, written_frame
from call_support009 import UncertainWrite, exchange, json_lines
from decode_placement006 import RecordDecoder


NULL = dict(Registry=0x811C9DC5, Family=-1, Index=-1)
DONORS = [24, 25, 24, 27, 27, 27]
SEEDS = [0, 0, 0, 0, 2, 0]


def expected_native(captured, step):
    state = copy.deepcopy(captured)
    if step == 0:
        return state
    if step == 13:
        state["Generation"] = 8
        state["PlacementSource"] = dict(NULL)
        return state
    if not 1 <= step <= 12:
        raise RuntimeError("finite declared placement step required")
    leg = (step - 1) // 2
    state.update(Generation=leg + 2, SpawnSeed=SEEDS[leg],
                 PlacementSource=dict(NULL) if DONORS[leg] == 24 else
                 dict(Registry=0x4C63792C, Family=1, Index=DONORS[leg]),
                 DesiredMemberCounts=[int(step % 2 == 0), 0], ObjectiveAttachment=-1)
    return state


def applied(sample, expected):
    return sample["generation_applied"] and sample["authority"] == expected


def seed_ready(sample):
    rows = sample["region_lists"]["27"]
    if len(rows) != 4 or any(row["flags_hex"] != "00000000" or row["match_hash"] != "811c9dc5" for row in rows):
        return False
    chosen = []
    for seed in (0, 2):
        values = []
        for _ in rows:
            seed = (seed * 1664525 + 1013904223) & 0xFFFFFFFF
            values.append(seed >> 16)
        chosen.append(rows[min(range(4), key=values.__getitem__)]["position"])
    return math.dist(*chosen) > 20


def first_placement(sample, retired, donor, seed):
    targets = sample["member_positions"]["targets"]
    if sample["member_positions"]["member_count"] != 1 or len(targets) != 1 or sample["member_positions"]["unresolved"]:
        return None
    if retired["member_positions"]["member_count"] != 0:
        raise RuntimeError("settled zero membership must precede first-placement observation")
    regions = sample["region_lists"][str(donor)]
    scores = []
    for _ in regions:
        seed = (seed * 1664525 + 1013904223) & 0xFFFFFFFF
        scores.append(seed >> 16)
    selected = regions[min(range(len(regions)), key=scores.__getitem__)]
    distance = math.dist(targets[0]["position"], selected["position"])
    spatial = [region for rows in sample["region_lists"].values() for region in rows
               if region["cache_mask"] and math.dist(targets[0]["position"], region["position"]) <= 6]
    return dict(member=targets[0], predicted_region=selected, reporting_distance=distance,
                expected_neighborhood_observed=distance <= 6,
                spatially_initialized_in_known_region=bool(spatial),
                cache_materialized=selected["cache_mask"] != 0,
                limit="6m reporting neighborhood, not decoded navpoint coordinates or a safe-floor boundary.")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--root", type=Path, required=True)
    parser.add_argument("--proof", type=Path, required=True)
    parser.add_argument("--view", type=Path, required=True)
    parser.add_argument("--tools", type=Path, required=True)
    parser.add_argument("--run-id", required=True)
    args = parser.parse_args()
    if not 1 <= len(args.run_id) <= 24 or not args.run_id.replace("-", "").isalnum():
        raise RuntimeError("bounded simple unique block ID required")
    sys.path.insert(0, str(args.tools.resolve(strict=True)))
    proof = json.loads(args.proof.read_text())
    binding = json.loads(Path(proof["binding_file"]).read_text())
    view = json.loads(args.view.read_text())
    if (view.get("process") != binding["process"] or view.get("guardian") != binding["guardian"]
            or set(view.get("placement_regions_observed", [])) != {"24", "25", "27"}
            or not 0 <= time.time() - view.get("observed_unix", 0) <= 60
            or hashlib.sha256(Path(view["image"]).read_bytes()).hexdigest() != view.get("image_sha256")):
        raise RuntimeError("fresh reviewed same-player view and qualified observed placement regions required")
    decoder = RecordDecoder(proof["native_elf"])
    output = args.root / "evidence" / ("placement-" + args.run_id)
    output.mkdir(exist_ok=False)
    guest_directory = "/run/evidence/" + output.name
    environment = json.loads(Path(proof["environment_file"]).read_text())
    environment["PYTHONPATH"] = proof["observer_pythonpath"]
    guest = ["docker", "exec"]
    for key, value in sorted(environment.items()):
        guest += ["-e", key + "=" + value]
    guest += [proof["client_container"]]
    observer = proof["observer_directory"]
    recording = BoundedRecording(guest, output, guest_directory)
    prefix = "ACTORS-PLACEMENT-SEED-" + args.run_id
    request_base = dict(scope="activity", domain="squad", catalog="devils-lair", registry=0x4C63792C,
                        family=1, sensor_name="sq_objective_fallen01a", baseline_id=prefix + "-capture",
                        expected_session_id=proof["session_id"])
    process, stderr, samples = None, None, None
    accepted, uncertain, restarts = 0, False, 0
    end = time.monotonic() + 150
    result = dict(status="started", view=view, writes=[], legs=[], sampler_parts=[])

    def start_sampler():
        nonlocal process, stderr, samples
        if stderr:
            stderr.close()
        part = len(result["sampler_parts"])
        samples = output / f"samples-{part}.jsonl"
        stderr = (output / f"sampler-{part}.stderr").open("xb")
        process = subprocess.Popen(guest + ["python3", observer + "/sample_placement006.py",
            "--binding", proof["container_binding"], "--output", guest_directory + "/" + samples.name,
            "--seconds", str(max(0.1, min(145, end - time.monotonic())))],
            stdout=subprocess.DEVNULL, stderr=stderr)
        result["sampler_parts"].append(str(samples))

    def fresh(check_recording=True, permit_restart=True):
        nonlocal restarts
        if check_recording:
            recording.check()
        if time.monotonic() >= end:
            raise RuntimeError("original placement block deadline expired")
        if process is None or process.poll() is not None:
            if not permit_restart or restarts >= 2:
                raise RuntimeError("owned sampler stopped; finite restart bound reached")
            # A separate fresh full reader must pass the original binding and
            # exact committed state before resuming reads. No request is replayed.
            path = output / f"resume-{restarts}.json"
            subprocess.run(guest + ["python3", observer + "/read_placement006.py", "--pid", str(proof["pid"]),
                "--character", binding["character"], "--binding", proof["container_binding"],
                "--output", guest_directory + "/" + path.name], check=True, capture_output=True, timeout=10)
            row = json.loads(path.read_text())
            if not row.get("qualified") or not applied(row, expected_native(binding["captured_authority"], accepted)):
                raise RuntimeError("read-only sampler resume lacks exact fresh committed state")
            restarts += 1
            start_sampler()
        rows = json_lines(samples)
        if rows and rows[-1].get("status") == "refused":
            # A refusal never authorizes a write. After this owned process exits,
            # only a new full reader at the original binding/committed state can
            # permit the bounded read-only restart above.
            process.wait(timeout=2)
            return fresh(check_recording, permit_restart)
        rows = [row for row in rows if row.get("status") == "sample"]
        if not rows or not 0 <= time.time() - rows[-1]["end_unix"] <= 1.5:
            return None
        return rows[-1]

    def await_state(step, seconds=6, after=0, check_recording=True):
        until = min(end, time.monotonic() + seconds)
        while time.monotonic() < until:
            row = fresh(check_recording)
            if row and row["start_unix"] >= after and applied(row, expected_native(binding["captured_authority"], step)):
                return row
            time.sleep(0.025)
        raise RuntimeError("no fresh exact applied F1 state within bounded wait")

    def await_zero(step):
        until = min(end, time.monotonic() + 6)
        while time.monotonic() < until:
            row = await_state(step)
            if row["member_positions"]["member_count"] == 0:
                return row
            time.sleep(0.025)
        raise RuntimeError("new generation did not settle zero before allocation")

    def request(action, step):
        nonlocal accepted
        await_state(accepted, check_recording=action != "restore")
        item = dict(request_base, case_id=prefix + f"-{action}-{step}", action=action,
                    deadline_unix_milli=int((time.time() + min(5, end - time.monotonic())) * 1000))
        if action == "publish":
            item.update(field="/PlacementSeedStep", value=step)
        receipt = exchange(args.root, proof, item, output)
        if action in ("publish", "restore"):
            accepted = step
            record = dict(step=step, receipt=receipt)
            result["writes"].append(record)
            frame = written_frame(proof, receipt)
            decoded = decoder.decode(frame["record"])
            expected = expected_native(binding["captured_authority"], step)
            if (decoded["generation"] != expected["Generation"] or decoded["seed"] != expected["SpawnSeed"]
                    or decoded["counts"] != expected["DesiredMemberCounts"]
                    or decoded["AIObjective"] != expected["AIObjective"]
                    or decoded["attachment"] != expected["ObjectiveAttachment"] or decoded["selector"] != 6
                    or not decoded["placement_present"] or decoded["placement_source"] != expected["PlacementSource"]):
                raise RuntimeError("actual complete native F1 record differs from declared committed step")
            record.update(frame=frame, decoded=decoded)
            return frame["frame_ts"]
        return 0

    try:
        recording.start()
        start_sampler()
        await_state(0)
        request("capture", 0)
        for leg, (donor, seed) in enumerate(zip(DONORS, SEEDS)):
            if leg == 3 and not seed_ready(await_state(accepted)):
                result["seed_block"] = "skipped: actual ordered candidate list does not discriminate fixed seeds"
                break
            request("publish", 2 * leg + 1)
            retired = await_zero(accepted)
            after = request("publish", 2 * leg + 2)
            until, first = min(end, time.monotonic() + 6), None
            pending_positions = []
            while time.monotonic() < until:
                row = await_state(accepted, after=after)
                first = first_placement(row, retired, donor, seed)
                if first is not None and first["spatially_initialized_in_known_region"]:
                    break
                if first is not None:
                    pending_positions.append(dict(unix=row["end_unix"], member=first["member"]))
                first = None
                time.sleep(0.025)
            if first is None:
                raise RuntimeError("first full-owned allocation not observed within6s")
            entry = dict(leg=leg, first_sample=row, first=first,
                         earlier_unqualified_positions=pending_positions, hold=[])
            result["legs"].append(entry)
            if not first["expected_neighborhood_observed"]:
                raise RuntimeError("qualified first placement did not match the source prediction")
            until = min(end, time.monotonic() + 5)
            while time.monotonic() < until:
                entry["hold"].append(await_state(accepted))
                time.sleep(0.1)
            name = f"leg-{leg}-original.png"
            subprocess.run(guest + ["python3", "/run/tools/rpcs3ctl.py", "screenshot",
                guest_directory + "/" + name, "--full-screen"], check=True, capture_output=True, timeout=4)
            entry["original"] = dict(path=str(output / name), unix=time.time(),
                                      sha256=hashlib.sha256((output / name).read_bytes()).hexdigest())
        request("restore", 13)
        result["restored"] = await_state(13)
        result["status"] = "completed"
    except BaseException as error:
        uncertain = isinstance(error, UncertainWrite)
        result.update(status="uncertain_write_no_retry" if uncertain else "stopped", error=str(error))
        raise
    finally:
        if accepted not in (0, 13) and not uncertain and time.monotonic() < end:
            try:
                request("restore", 13)
                result["cleanup_restored"] = await_state(13, check_recording=False)
            except BaseException as error:
                result["cleanup_restore_error"] = str(error)
                if isinstance(error, UncertainWrite):
                    uncertain = True
                    result["status"] = "uncertain_write_no_retry"
        if samples:
            try:
                samples.with_suffix(".stop").write_text("stop\n")
            except OSError as error:
                result["stop_marker_error"] = str(error)
        if process:
            try:
                process.wait(timeout=2)
            except subprocess.TimeoutExpired:
                script = SAMPLER_STOP_SCRIPT.replace("sample_reference005.py", "sample_placement006.py")
                try:
                    subprocess.run(guest + ["python3", "-c", script,
                        guest_directory + "/" + samples.stem + "-process.json",
                        guest_directory + "/" + samples.name], check=True, capture_output=True, timeout=4)
                    process.wait(timeout=3)
                except BaseException as error:
                    result["sampler_stop_error"] = str(error)
        if stderr:
            stderr.close()
        try:
            result["recording"] = recording.finish()
        except BaseException as error:
            result["recording_finish_error"] = str(error)
        result.update(last_accepted_step=accepted, uncertain=uncertain, sampler_restarts=restarts,
                      finished_unix=time.time())
        (output / "block006.json").write_text(json.dumps(result, indent=2) + "\n")


if __name__ == "__main__":
    main()
