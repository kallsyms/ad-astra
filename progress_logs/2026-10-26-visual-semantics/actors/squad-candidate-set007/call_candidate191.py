"""One CandidateSet block with separately measured Wizard viewpoints."""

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
from bounded_recording077 import BoundedRecording
from call_reference009 import SAMPLER_STOP_SCRIPT
from written_candidate004 import written_frame
from call_support009 import UncertainWrite, exchange, json_lines
from decode_candidate004 import RecordDecoder


# Recorded ordinary player landings in the same loaded Current32. NPC/source
# coordinates are never used as landing points. See view-plan086.json.
WIZARD_VIEWS = (
    ("B-left-entry", (-671.6680297851562, 825.4554443359375, -1134.1439208984375)),
    ("B-center-platform", (-608.0421752929688, 788.9767456054688, -1132.689453125)),
)


def owned_member(sample, expected):
    """Keep image attribution on the originally allocated member, not a replacement."""
    identity = ("member_token", "actor_handle", "owner", "entity_address")
    if any(key not in expected for key in identity):
        raise RuntimeError("image attribution requires the complete allocated identity")
    matches = [row for row in sample["member_positions"]["targets"]
               if all(row.get(key) == expected[key] for key in identity)]
    if len(matches) != 1 or sample["member_positions"]["member_count"] != 1:
        raise RuntimeError("image bracket lost the exact newly allocated member")
    return matches[0]


def camera_relationship(sample, member):
    """Report native geometry without assuming a lens, visibility or a head bone."""
    camera = sample["living"]["actor"]["camera"]
    delta = [target - origin for target, origin in zip(member["position"], camera["position"])]
    distance = math.sqrt(sum(value * value for value in delta))
    forward_length = math.sqrt(sum(value * value for value in camera["forward"]))
    if distance <= 0 or not all(math.isfinite(value) for value in delta) or forward_length <= 0:
        raise RuntimeError("image bracket has invalid native member/camera geometry")
    depth = sum(value * direction for value, direction in zip(delta, camera["forward"])) / forward_length
    angle = math.acos(max(-1, min(1, depth / distance)))
    return dict(camera=camera, player_angles=sample["living"]["actor"]["angles"],
                member_position=member["position"], distance_metres=distance,
                forward_depth_metres=depth, feet_ray_separation_radians=angle,
                limit="Native foot position/camera relation only. No projected pixel, head bone, line-of-sight or visible-model qualification.")


def expected_native(captured, step):
    state = copy.deepcopy(captured)
    if step == 0:
        return state
    if step == 1:
        state.update(Generation=2, DesiredMemberCounts=[0])
    elif step == 2:
        state.update(Generation=2, MemberSelection=[1, 0, 0, 0])
    elif step == 3:
        state["Generation"] = 3
    else:
        raise RuntimeError("finite candidate step required")
    return state


def applied(sample, expected):
    return sample["generation_applied"] and sample["authority"] == expected


def selected_member(sample, template):
    targets = sample["member_positions"]["targets"]
    content = sample["selected_member_content"]
    if (sample["member_positions"]["member_count"] != 1 or len(targets) != 1
            or sample["member_positions"]["unresolved"] or len(content) != 1):
        return None
    if (content[0]["member_token"] != targets[0]["member_token"]
            or content[0]["owner"] != targets[0]["owner"]
            or content[0]["actual_template"] != template
            or not content[0]["selected_template_matches"]):
        return None
    return targets[0]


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
            or view.get("template") != "810964df" or not view.get("visible_member_reviewed")
            or not 0 <= time.time() - view.get("observed_unix", 0) <= 120
            or hashlib.sha256(Path(view["image"]).read_bytes()).hexdigest() != view.get("image_sha256")):
        raise RuntimeError("fresh reviewed same-player view and reviewed exact Knight member required")
    decoder = RecordDecoder(proof["native_elf"])
    observations = Path(proof.get("host_observation_directory", args.root / "evidence"))
    output = observations / ("candidate-" + args.run_id)
    output.mkdir(exist_ok=False)
    guest_directory = proof.get("container_observation_directory", "/run/evidence").rstrip("/") + "/" + output.name
    environment = json.loads(Path(proof["environment_file"]).read_text())
    environment["PYTHONPATH"] = proof["observer_pythonpath"]
    guest = ["docker", "exec"]
    for key, value in sorted(environment.items()):
        guest += ["-e", key + "=" + value]
    guest += [proof["client_container"]]
    observer = proof["observer_directory"]
    recording = BoundedRecording(guest, output, guest_directory)
    prefix = "ACTORS-CANDIDATE-" + args.run_id
    request_base = dict(scope="activity", domain="squad", catalog="crotas-end", registry=0xCBF226C5,
                        family=1, sensor_name="sq_knights_cleaver_left", baseline_id=prefix + "-capture",
                        expected_session_id=proof["session_id"])
    process, stderr, samples = None, None, None
    accepted, uncertain, restarts = 0, False, 0
    end = time.monotonic() + 75
    result = dict(status="started", view=view, writes=[], legs=[], sampler_parts=[], view_hops=[])

    def start_sampler():
        nonlocal process, stderr, samples
        if stderr:
            stderr.close()
        part = len(result["sampler_parts"])
        samples = output / f"samples-{part}.jsonl"
        stderr = (output / f"sampler-{part}.stderr").open("xb")
        process = subprocess.Popen(guest + ["python3", observer + "/sample_candidate137.py",
            "--binding", proof["container_binding"], "--output", guest_directory + "/" + samples.name,
            "--seconds", str(max(0.1, min(74, end - time.monotonic())))],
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
            subprocess.run(guest + ["python3", observer + "/read_candidate137.py", "--pid", str(proof["pid"]),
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

    camera_sequence = 0

    def face_member(step, expected_member):
        nonlocal camera_sequence
        row = await_state(step)
        point = owned_member(row, expected_member)["position"]
        actor = row["living"]["actor"]
        camera = actor["camera"]
        yaw = math.atan2(point[1] - camera["position"][1], point[0] - camera["position"][0])
        camera_sequence += 1
        evidence = guest_directory + f"/camera-{camera_sequence}.json"
        command = guest + ["python3", "/run/tools/rpcs3ctl.py", "memory", "actor",
                           "--expect-angles", *map(str, actor["angles"]),
                           "--angles", str(yaw), "0", "--output", evidence]
        started = time.time()
        view_limit = None
        try:
            subprocess.run(command, check=True, capture_output=True, timeout=5)
        except subprocess.CalledProcessError as error:
            detail = error.stderr.decode(errors="replace") if isinstance(error.stderr, bytes) else str(error.stderr)
            # A moving target or flinch can make this optional framing assist
            # miss its orientation endpoint. Only that exact endpoint failure
            # is observational; fresh full actor/state guards still follow.
            if expected_member is None or not any(message in detail for message in (
                    "post-write verification failed: camera did not settle at the requested orientation",
                    "camera turned since expected angles were recorded")):
                raise
            view_limit = detail
        after = await_state(step)
        if expected_member is not None:
            owned_member(after, expected_member)
        return dict(source_position=point, before_actor=actor, final_actor=after["living"]["actor"],
                    actions=[dict(start_unix=started, end_unix=time.time(), command=command)],
                    evidence=evidence, optional_framing_limit=view_limit,
                    limit="One guarded camera-angle assist; no convergence loop, line-of-sight or model-visibility assertion.")

    def member_original(step, member, name, follow=False):
        followed_view = face_member(step, member) if follow else None
        before = await_state(step)
        before_member = owned_member(before, member)
        started = time.time()
        subprocess.run(guest + ["python3", "/run/tools/rpcs3ctl.py", "screenshot",
            guest_directory + "/" + name, "--full-screen"], check=True, capture_output=True, timeout=4)
        finished = time.time()
        after = await_state(step, after=finished)
        after_member = owned_member(after, member)
        return dict(path=str(output / name), capture_start_unix=started, capture_end_unix=finished,
                    sha256=hashlib.sha256((output / name).read_bytes()).hexdigest(),
                    before=before, after=after,
                    before_geometry=camera_relationship(before, before_member),
                    after_geometry=camera_relationship(after, after_member),
                    ordinary_follow_camera=followed_view,
                    visible_model_attribution="Pending original review; native geometry alone is insufficient.")

    def change_view(step, member, label, position):
        before = await_state(step)
        owned_member(before, member)
        if selected_member(before, "81096219") is None:
            raise RuntimeError("Wizard view requires the exact selected Wizard member")
        actor = before["living"]["actor"]
        evidence = guest_directory + "/floor-" + label + ".json"
        command = guest + ["python3", "/run/tools/rpcs3ctl.py", "memory", "actor",
                           "--physics-component", "auto", "--expect", *map(str, actor["position"]),
                           "--expect-angles", *map(str, actor["angles"]),
                           "--position", *map(str, position), "--output", evidence]
        started = time.time()
        # A failed position/physics/lifetime guard is fatal. This operation is
        # never retried, and no optional camera-endpoint exception applies.
        subprocess.run(command, check=True, capture_output=True, timeout=6)
        after = await_state(step)
        owned_member(after, member)
        result["view_hops"].append(dict(
            label=label, requested_position=list(position), before=before, after=after,
            command=command, evidence=evidence, start_unix=started, end_unix=time.time(),
            limit="Known player landing plus fresh physics/owner guards; no visibility inferred."))

    def request(action, step):
        nonlocal accepted
        await_state(accepted, check_recording=action != "restore")
        item = dict(request_base, case_id=prefix + f"-{action}-{step}", action=action,
                    deadline_unix_milli=int((time.time() + min(5, end - time.monotonic())) * 1000))
        if action == "publish":
            item.update(field="/CandidateStep", value=step)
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
                    or decoded["attachment"] != expected["ObjectiveAttachment"] or decoded["selector"] != 8
                    or decoded["member_selection"] != expected["MemberSelection"]):
                raise RuntimeError("actual complete native F1 record differs from declared committed step")
            record.update(frame=frame, decoded=decoded)
            return frame["frame_ts"]
        return 0

    def await_member(step, template, after=0):
        until = min(end, time.monotonic() + 6)
        while time.monotonic() < until:
            row = await_state(step, after=after)
            member = selected_member(row, template)
            if member is not None:
                return row, member
            time.sleep(0.025)
        raise RuntimeError("exact selected full-owned template not observed within6s")

    def hold_leg(step, template, member, label):
        entry = dict(step=step, template=template, member=member, view_label=label, hold=[], images=[])
        result["legs"].append(entry)
        started = time.monotonic()
        milestones = [1, 3, 6, 12]
        while milestones:
            row = await_state(step)
            if selected_member(row, template) is None:
                raise RuntimeError("held selected member/template changed")
            owned_member(row, member)
            entry["hold"].append(row)
            if time.monotonic() - started >= milestones[0]:
                milestone = milestones.pop(0)
                entry["images"].append(member_original(step, member,
                    f"{label}-selection-{template}-at-{milestone}-original.png", follow=milestone in (1, 6)))
            time.sleep(0.1)

    try:
        recording.start()
        start_sampler()
        baseline, knight = await_member(0, "810964df")
        owned_member(baseline, view["member"])
        request("capture", 0)
        hold_leg(0, "810964df", knight, "A")
        owned_member(await_state(0), knight)
        request("publish", 1)
        result["retired"] = await_zero(1)
        after = request("publish", 2)
        row, wizard = await_member(2, "81096219", after)
        if wizard["member_token"] == knight["member_token"] or wizard["actor_handle"] == knight["actor_handle"]:
            raise RuntimeError("fresh Wizard allocation reused the original full member identity")
        result["first_B"] = row
        # Both fixed views occur under the same one B publication/member.
        # This avoids a short human approval deadline or a second field write
        # merely because the first camera ray intersects architecture.
        for label, position in WIZARD_VIEWS:
            change_view(2, wizard, label, position)
            hold_leg(2, "81096219", wizard, label)
        request("restore", 3)
        result["restored"] = await_state(3)
        result["status"] = "completed"
    except BaseException as error:
        uncertain = isinstance(error, UncertainWrite)
        result.update(status="uncertain_write_no_retry" if uncertain else "stopped", error=str(error))
        raise
    finally:
        if accepted not in (0, 3) and not uncertain and time.monotonic() < end:
            try:
                request("restore", 3)
                result["cleanup_restored"] = await_state(3, check_recording=False)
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
                script = SAMPLER_STOP_SCRIPT.replace("sample_reference005.py", "sample_candidate137.py")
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
        (output / "block004.json").write_text(json.dumps(result, indent=2) + "\n")


if __name__ == "__main__":
    main()
