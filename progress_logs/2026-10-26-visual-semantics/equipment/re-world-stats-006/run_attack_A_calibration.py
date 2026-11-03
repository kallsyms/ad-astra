"""One continuous guarded A setup and one ordinary R1 pulse; never run B."""

import argparse
import json
import os
from pathlib import Path
import subprocess
import time


ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/equipment")
CASE = ROOT / "evidence/cases/eq-world-attack-native-001/lair-baseline-003"
PHASE = CASE / "phase-A"
NATIVE = "/run/evidence/cases/eq-world-attack-native-001/lair-baseline-003"
CLIENT = "d1-visual-semantics-equipment-20261026-client"
EXEC = ["docker", "exec", "-e", "DISPLAY=:99", "-e", "PYTHONPATH=/run/tools",
        "-e", "XDG_CONFIG_HOME=/run/client", "-e",
        "RPCS3_RUNTIME_LOG=/run/client/rpcs3/RPCS3.log", CLIENT]
CONTROL = NATIVE + "/source/attack_route_control_v2.py"


def require_A_source(row, guardian):
    world = row["world_source"]
    vectors = (world["world_primary_stats"], world["assembled_primary_stats"])
    if (row["player_owner"] != guardian or row["item_runtime_key"] != "60000019d4484597"
            or row["weapon_snapshot"]["active_slot"] != 0
            or not world["world_and_assembled_vectors_equal"]
            or any([p for p in vector if p["index"] == 11] != [dict(index=11, value=5)]
                   for vector in vectors)
            or any(value != 1.0 for value in (
                world["materialized_attack_rating"], row["item_rating"], row["provider_rating"]))
            or (row["provider_output_words"][8] >> 8) & 255 != 1):
        raise RuntimeError("exact active Marshal A source, guardian, or rating differs")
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
    parser.add_argument("--pid", required=True, type=int)
    parser.add_argument("--guardian", required=True, type=int)
    parser.add_argument("--session", required=True)
    args = parser.parse_args()
    output = PHASE / "calibration"
    output.mkdir(exist_ok=False)
    guest = NATIVE + "/phase-A/calibration"
    result = dict(status="started", pid=args.pid, guardian=args.guardian,
                  session=args.session, started=time.time(), shot_pulses_submitted=0,
                  B_ran=False, qualified_nonlethal_single_round=False)
    video = None
    video_log = None

    def run(command, label, timeout=20):
        print(label, flush=True)
        with (output / (label + ".log")).open("x") as stream:
            environment = dict(os.environ, PYTHONPATH=str(ROOT.parent / "shared/tools"))
            completed = subprocess.run(command, stdout=stream, stderr=subprocess.STDOUT,
                                       timeout=timeout, env=environment)
        if completed.returncode:
            raise RuntimeError(label + " refused; no mutation retry")

    def source(label):
        run(EXEC + ["python3", NATIVE + "/source/read_owned_weapon_provider.py",
                    "--pid", str(args.pid), "--output", guest + "/" + label + ".json"], label)
        return json.loads((output / (label + ".json")).read_text())

    try:
        before = source("owned-before")
        ammo_before = require_A_source(before, args.guardian)
        run(EXEC + ["python3", NATIVE + "/source/read_attack_scaling_source.py",
                    "--pid", str(args.pid), "--output", guest + "/scaling-before.json"],
            "scaling-before")
        overrides = json.loads((output / "scaling-before.json").read_text())["runtime_overrides"]["overrides"]
        if any(overrides[key]["effective_value"] != expected for key, expected in (
                ("f958f59e", 0.0), ("015902f0", 0.0), ("0dfed454", -10.0))):
            raise RuntimeError("current scaling overrides differ from the held baseline")
        run(["python3", str(CASE / "source/guard_original_attack_A.py"),
             "--phase", str(PHASE)], "original-A-guard")
        for action in ("capture", "prepare_encounter"):
            run(["python3", str(CASE / "source/submit_attack_shanks_request.py"),
                 action, "--session-id", args.session], "target-" + action, timeout=28)
        result["prepared_at"] = time.time()
        video_log = (output / "video.log").open("x")
        video = subprocess.Popen(EXEC + ["ffmpeg", "-nostdin", "-n", "-f", "x11grab",
            "-framerate", "15", "-video_size", "1280x720", "-i", ":99", "-t", "24",
            "-c:v", "libx264", "-preset", "ultrafast", "-crf", "23", "-pix_fmt",
            "yuv420p", guest + "/ordinary-A.mp4"], stdout=video_log, stderr=subprocess.STDOUT)
        time.sleep(3)
        selected_command = EXEC + ["python3", NATIVE + "/source/read_attack_shank28.py",
                                   "--pid", str(args.pid), "--guardian", str(args.guardian)]
        run(selected_command + ["--require-full-body", "--output", guest + "/target-before.json"],
            "target-before")
        selected = json.loads((output / "target-before.json").read_text())
        target = selected["targets"]["28"]["owner"]
        result["target_owner"] = target
        immediate = source("owned-immediate")
        ammo_before = require_A_source(immediate, args.guardian)
        run(EXEC + ["python3", NATIVE + "/source/aim_attack_shank28.py", "--pid", str(args.pid),
                    "--guardian", str(args.guardian), "--target", str(target),
                    "--baseline", guest + "/target-before.json", "--output", guest + "/aim.json"],
            "aim-only")
        if time.time() - result["prepared_at"] > 20 or video.poll() is not None:
            raise RuntimeError("bounded calibration window or original video failed before firing")
        # Exactly one ordinary controller pulse. Its result must be verified
        # by native ammo and target Body; there is no automatic second shot.
        result["shot_pulses_submitted"] = 1
        result["shot_submitted_at"] = time.time()
        run(EXEC + ["python3", CONTROL, "pad", "press", "r1", "--duration", "0.04"], "ordinary-R1")
        time.sleep(0.3)
        for index in range(3):
            run(EXEC + ["python3", CONTROL, "screenshot", "--full-screen",
                        guest + f"/after-{index}.png"], f"after-{index}")
        run(selected_command + ["--expected-owner", str(target), "--output", guest + "/target-after.json"],
            "target-after")
        after = source("owned-after")
        ammo_after = require_A_source(after, args.guardian)
        require_nonlethal_hit(selected, json.loads((output / "target-after.json").read_text()),
                              ammo_before, ammo_after)
        result["status"] = "native_single_round_and_nonlethal_body_observed_needs_original_visual_review"
        result["native_nonlethal_single_round_observed"] = True
        result["limit"] = "This is not the B activation receipt. Readable original hit evidence must be reviewed separately."
    except Exception as error:
        result.update(status="refused_no_retry_no_B", error=str(error))
        raise
    finally:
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
