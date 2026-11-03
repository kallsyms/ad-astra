"""Capture one exact012phase and one ordinary round; no mutation retry."""

import argparse
import hashlib
import json
import math
import os
from pathlib import Path
import subprocess
import time


ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/equipment/publicslots001")
CASE = Path("/mnt/nas/srv/tmp/d1-visual-semantics-20261026/equipment/publicslots001/runtime004/subject/stat-index012/retry016")
SOURCE_HOST = ROOT / "server/stat-index012/source016"
SOURCE_GUEST = "/run/server/stat-index012/source016"
NATIVE = "/run/evidence/stat-index012/retry016"
CLIENT = "d1-equipment-publicslots004-subject"
CLIENT_ID = "1971b641bfa94a3a562105233aa39086c467c3bec481cdda512c51d82d5040cf"
EXEC = ["docker", "exec", "-e", "DISPLAY=:99", "-e", "PYTHONPATH=/run/server/stat-index012/source016:/run/tools",
        "-e", "XDG_CONFIG_HOME=/run/client", "-e", "RPCS3_RUNTIME_LOG=/run/client/rpcs3/RPCS3.log", CLIENT]
CONTROL = "/run/tools/rpcs3ctl.py"
PROOF_SHA = "f3ef61a1216b3e17c183103dae956ba6491a225d698e85cfd53e2992847cc2ab"


def require_index_source(row, guardian, phase):
    raw = (SOURCE_HOST / "producer-native-proof013.json").read_bytes()
    if hashlib.sha256(raw).hexdigest() != PROOF_SHA:
        raise RuntimeError("qualified producer proof differs")
    expected = [dict(index=index, value=value) for index, value in json.loads(raw)["outputs"][phase]["primary_pairs"]]
    world = row["world_source"]
    if (row["player_owner"] != guardian or row["item_runtime_key"] != "60000019d4484597"
            or row["weapon_snapshot"]["active_slot"] != 0
            or not world["world_and_assembled_vectors_equal"]
            or world["world_primary_stats"] != expected
            or world["assembled_primary_stats"] != expected
            or (row["provider_output_words"][8] >> 8) & 255 != 1):
        raise RuntimeError("exact active Marshal Index/source/guardian differs")
    ratings = (world["materialized_attack_rating"], row["item_rating"], row["provider_rating"])
    if any(not math.isfinite(value) or value < 0 for value in ratings):
        raise RuntimeError("invalid source-qualified rating observation")
    if phase in ("A", "A2") and ratings != (20.0, 20.0, 20.0):
        raise RuntimeError("held Index11/Value100 does not match the prior qualified rating")
    # The empty-entry phase's derived ratings are observations, not guessed
    # fallback semantics. All original ownership/component/native read guards
    # remain in the unchanged source readers.
    primary = row["weapon_snapshot"]["weapons"][0]
    if primary["loaded"] < 1 or primary["definition"] != "80a6a09d":
        raise RuntimeError("no qualified ordinary Primary round")
    return primary


def require_nonlethal_hit(before, after, ammo_before, ammo_after):
    old, new = before["targets"]["28"], after["targets"]["28"]
    if (old["owner"] != new["owner"]
            or old["fixed_actor_handle"] != new["fixed_actor_handle"]
            or old["received_generation"] != new["received_generation"]
            or before["selected_provider"]["effective_target_rating"] !=
            after["selected_provider"]["effective_target_rating"]):
        raise RuntimeError("target identity, generation or rating changed")
    for index in (0, 2):
        if old["body"]["fractions"][index] != 1 or not 0 < new["body"]["fractions"][index] < 1:
            raise RuntimeError("selected target has no qualified nonlethal Body decrease")
    if (ammo_before["loaded"] - ammo_after["loaded"] != 1
            or ammo_before["reserve"] != ammo_after["reserve"]
            or ammo_before["weapon_owner"] != ammo_after["weapon_owner"]
            or ammo_before["state_handle"] != ammo_after["state_handle"]):
        raise RuntimeError("the single ordinary round is not independently qualified")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--phase", required=True, choices=("A", "B", "A2"))
    parser.add_argument("--pid", required=True, type=int)
    parser.add_argument("--guardian", required=True, type=int)
    parser.add_argument("--session", required=True)
    args = parser.parse_args()
    if os.geteuid() != 0:
        raise RuntimeError("run the entire host batch and redirects via the qualified sudo-n shell")
    record = json.loads(subprocess.check_output(["docker", "inspect", CLIENT]))[0]
    if record["Id"] != CLIENT_ID or not record["State"]["Running"]:
        raise RuntimeError("owned subject container lifetime differs")
    PHASE = CASE / ("phase-" + args.phase)
    output = PHASE / "calibration"
    output.mkdir(exist_ok=False)
    guest = NATIVE + "/phase-" + args.phase + "/calibration"
    result = dict(status="started", pid=args.pid, guardian=args.guardian,
                  session=args.session, started=time.time(), shot_pulses_submitted=0,
                  phase=args.phase, qualified_nonlethal_single_round=False)
    video = None
    video_log = None

    def run(command, label, timeout=20):
        print(label, flush=True)
        with (output / (label + ".log")).open("x") as stream:
            environment = dict(os.environ, PYTHONPATH=str(SOURCE_HOST) + ":/tmp/d1-visual-semantics-20261026/source/tools")
            completed = subprocess.run(command, stdout=stream, stderr=subprocess.STDOUT,
                                       timeout=timeout, env=environment)
        if completed.returncode:
            raise RuntimeError(label + " refused; no mutation retry")

    def source(label):
        run(EXEC + ["python3", SOURCE_GUEST + "/read_owned_weapon_provider.py",
                    "--pid", str(args.pid), "--output", guest + "/" + label + ".json"], label)
        return json.loads((output / (label + ".json")).read_text())

    try:
        before = source("owned-before")
        ammo_before = require_index_source(before, args.guardian, args.phase)
        run(EXEC + ["python3", SOURCE_GUEST + "/read_attack_scaling_source.py",
                    "--pid", str(args.pid), "--output", guest + "/scaling-before.json"],
            "scaling-before")
        overrides = json.loads((output / "scaling-before.json").read_text())["runtime_overrides"]["overrides"]
        if any(overrides[key]["effective_value"] != expected for key, expected in (
                ("f958f59e", 0.0), ("015902f0", 0.0), ("0dfed454", -10.0))):
            raise RuntimeError("current scaling overrides differ from the held baseline")
        run(["python3", str(SOURCE_HOST / "guard_original_index012.py"),
             "--phase", str(PHASE), "--leg", args.phase], "original-index-guard")
        for action in ("capture", "prepare_encounter"):
            run(["python3", str(SOURCE_HOST / "submit_index012_encounter.py"),
                 action, "--phase", args.phase, "--session-id", args.session], "target-" + action, timeout=28)
        result["prepared_at"] = time.time()
        video_log = (output / "video.log").open("x")
        video = subprocess.Popen(EXEC + ["ffmpeg", "-nostdin", "-n", "-f", "x11grab",
            "-framerate", "15", "-video_size", "1280x720", "-i", ":99", "-t", "40",
            "-c:v", "libx264", "-preset", "ultrafast", "-crf", "23", "-pix_fmt",
            "yuv420p", guest + "/ordinary-index.mp4"], stdout=video_log, stderr=subprocess.STDOUT)
        time.sleep(3)
        selected_command = EXEC + ["python3", SOURCE_GUEST + "/read_attack_shank28_v2.py",
                                   "--pid", str(args.pid), "--guardian", str(args.guardian)]
        run(selected_command + ["--require-full-body", "--output", guest + "/target-before.json"],
            "target-before")
        selected = json.loads((output / "target-before.json").read_text())
        target = selected["targets"]["28"]["owner"]
        result["target_owner"] = target
        # The known source point is initially behind the doorway at about44m.
        # Wait for this same uninjured owner to approach the accepted foreground
        # geometry. Neither allocation nor numerical distance proves visibility.
        for index in range(16):
            if 13 <= selected["selected_geometry"]["distance_m"] <= 16:
                break
            time.sleep(1)
            label = f"target-approach-{index:02d}"
            run(selected_command + ["--require-full-body", "--expected-owner", str(target),
                "--output", guest + "/" + label + ".json"], label)
            selected = json.loads((output / (label + ".json")).read_text())
        else:
            raise RuntimeError("same target did not enter bounded foreground geometry; no shot")
        immediate = source("owned-immediate")
        ammo_before = require_index_source(immediate, args.guardian, args.phase)
        run(EXEC + ["python3", SOURCE_GUEST + "/aim_attack_shank28.py", "--pid", str(args.pid),
                    "--guardian", str(args.guardian), "--target", str(target),
                    "--baseline", guest + "/target-before.json", "--output", guest + "/aim.json"],
            "aim-only")
        run(EXEC + ["python3", CONTROL, "screenshot", "--full-screen",
                    guest + "/pre-shot-view.png"], "pre-shot-view")
        view = output / "pre-shot-view.png"
        digest = hashlib.sha256(view.read_bytes()).hexdigest()
        ready = dict(status="original_captured_pending_offline_measurement_validity_review",
                     image=str(view), image_sha256=digest, target_owner=target,
                     geometry=selected["selected_geometry"], captured_at=time.time(),
                     qualified_reference="A004 pre-shot-view.png SHA94f45e4ace89ac873c8b6d678831fcdac18bcb8088859858cfcd9a3abe8180d3",
                     limit="Discard this measurement if its original view is occluded, off target or identity differs. This receipt does not assert a visible hit.")
        with (output / "pre-shot-view-receipt.json").open("x") as stream:
            json.dump(ready, stream, indent=2)
            stream.write("\n")
        print(json.dumps(ready), flush=True)
        run(selected_command + ["--require-full-body", "--expected-owner", str(target),
            "--output", guest + "/target-final-before.json"], "target-final-before")
        final_before = json.loads((output / "target-final-before.json").read_text())
        if (not 10 <= final_before["selected_geometry"]["distance_m"] <= 18
                or math.dist(final_before["selected_geometry"]["target_position"],
                             selected["selected_geometry"]["target_position"]) > 2):
            raise RuntimeError("target moved outside the reviewed foreground geometry")
        if time.time() - result["prepared_at"] > 30 or video.poll() is not None:
            raise RuntimeError("bounded calibration window or original video failed before firing")
        result["aim_fire_attempt_started_at"] = time.time()
        run(EXEC + ["python3", SOURCE_GUEST + "/aim_fire_once016.py", "--pid", str(args.pid),
                    "--guardian", str(args.guardian), "--target", str(target),
                    "--baseline", guest + "/target-final-before.json",
                    "--output", guest + "/aim-final.json"], "aim-and-ordinary-R1")
        fire = json.loads((output / "aim-final.json").read_text())
        result["shot_pulses_submitted"] = fire["shot_pulses_submitted"]
        result["shot_submitted_at"] = fire["fire_requested_at"]
        delayed = []
        for index, delay in enumerate((0.4, 1.0, 1.5)):
            time.sleep(delay)
            run(EXEC + ["python3", CONTROL, "screenshot", "--full-screen",
                        guest + f"/after-{index}.png"], f"after-{index}")
            label = f"target-after-{index}"
            run(selected_command + ["--expected-owner", str(target), "--output",
                guest + "/" + label + ".json"], label)
            delayed.append(json.loads((output / (label + ".json")).read_text()))
        after = source("owned-after")
        ammo_after = require_index_source(after, args.guardian, args.phase)
        failures = []
        for observed in delayed:
            try:
                require_nonlethal_hit(final_before, observed, ammo_before, ammo_after)
                break
            except RuntimeError as error:
                failures.append(str(error))
        else:
            raise RuntimeError("all delayed same-owner hit reads refused: " + "; ".join(failures))
        result["status"] = "native_single_round_and_nonlethal_body_observed_needs_original_visual_review"
        result["native_nonlethal_single_round_observed"] = True
        result["limit"] = "Readable original hit evidence must be reviewed separately."
    except Exception as error:
        result.update(status="refused_no_retry", error=str(error))
        raise
    finally:
        fire_receipt = output / "aim-final.json"
        if fire_receipt.exists():
            fire = json.loads(fire_receipt.read_text())
            result["shot_pulses_submitted"] = fire["shot_pulses_submitted"]
            result["shot_submitted_at"] = fire.get("fire_requested_at")
        if video is not None:
            if video.poll() is None:
                try:
                    video.wait(timeout=25)
                except subprocess.TimeoutExpired:
                    video.terminate()
                    video.wait(timeout=5)
            result["video_exit_code"] = video.returncode
        if video_log is not None:
            video_log.close()
        result["finished"] = time.time()
        with (output / "observations.json").open("x") as stream:
            json.dump(result, stream, indent=2)
            stream.write("\n")


if __name__ == "__main__":
    main()
