"""Record one ordinary R1 pulse and full-burst ammo brackets; never retry input."""

import argparse
import hashlib
import json
import os
from pathlib import Path
import subprocess
import time


ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/equipment")
CLIENT = "d1-visual-semantics-equipment-20261026-client"


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--phase", choices=("A", "B", "A2"), required=True)
    parser.add_argument("--pid", type=int, required=True)
    parser.add_argument("--owner", type=int, required=True)
    args = parser.parse_args()
    assert os.geteuid() == 0
    case = ROOT / "evidence/cases/eq-world-weapon-pattern-001" / args.phase
    output = case / "measurement"
    assert output.is_dir() and not (output / "result.json").exists()
    guest = "/run/evidence/cases/eq-world-weapon-pattern-001/" + args.phase + "/measurement"
    source = "/run/evidence/cases/eq-world-weapon-pattern-001/source"
    native = json.loads((case / "native-initial/receipt.json").read_text())
    assert native["phase"] == args.phase
    execute = ["docker", "exec", "-e", "DISPLAY=:99", "-e", "XDG_CONFIG_HOME=/run/client",
               "-e", "RPCS3_RUNTIME_LOG=/run/client/rpcs3/RPCS3.log", "-e", "PYTHONDONTWRITEBYTECODE=1",
               "-e", "PYTHONPATH=" + source + ":/run/tools", CLIENT]
    control = execute + ["python3", "/run/tools/rpcs3ctl.py"]
    result = {"phase": args.phase, "pid": args.pid, "owner": args.owner,
              "started": time.time(), "shot_pulses_submitted": 0,
              "duration_seconds": 0.08, "guest_memory_writes": 0,
              "scope": "One ordinary hip-fire pulse toward the visually qualified empty floor. No target/damage claim."}
    video = None

    def run(command, label, timeout=15):
        with (output / (label + ".stdout")).open("x") as stream:
            subprocess.run(command, stdout=stream, stderr=subprocess.STDOUT, timeout=timeout, check=True)

    def observe(label):
        run(execute + ["python3", source + "/read_weapon_pattern_state.py", "--pid", str(args.pid),
                       "--owner", str(args.owner), "--phase", args.phase,
                       "--output", guest + "/" + label + ".json"], label)
        row = json.loads((output / (label + ".json")).read_text())
        assert row["status"] == "qualified_readonly_observation" and row["owner"] == args.owner
        return row

    try:
        before = observe("before")
        primary = before["weapon_snapshot"]["weapons"][0]
        assert primary["loaded"] >= 6 and primary["loaded"] <= primary["magazine_capacity"]
        run(control + ["pad", "clear", "--all"], "neutral-before")
        run(control + ["pad", "get"], "pad-before")
        assert json.loads((output / "pad-before.stdout").read_text())["buttons"] == 0
        run(control + ["screenshot", guest + "/pre-shot.png", "--full-screen"], "pre-shot")
        log = (output / "video.log").open("x")
        video = subprocess.Popen(execute + ["ffmpeg", "-nostdin", "-n", "-f", "x11grab",
            "-framerate", "30", "-video_size", "1280x720", "-i", ":99", "-t", "30",
            "-c:v", "libx264", "-threads", "2", "-preset", "ultrafast", "-crf", "20",
            "-pix_fmt", "yuv420p", "-progress", guest + "/video-progress.txt",
            guest + "/ordinary-pulse.mp4"], stdout=log, stderr=subprocess.STDOUT)
        result["video_submitted"] = time.time()
        time.sleep(3)
        assert video.poll() is None
        progress = (output / "video-progress.txt").read_text()
        assert any(line.startswith("frame=") and int(line.split("=")[1]) > 0 for line in progress.splitlines())
        final_before = observe("final-before")
        current = final_before["weapon_snapshot"]["weapons"][0]
        for key in ("weapon_owner", "state_handle", "magazine_handle", "loaded", "reserve"):
            assert current[key] == primary[key], "pre-shot owned ammo was not settled"
        primary = current
        run(control + ["screenshot", guest + "/final-pre-shot.png", "--full-screen"], "final-pre-shot")
        # The before sample is close to this one input. No manual deadline or
        # target-motion gate intervenes, and no native camera/physics write occurs.
        result["shot_pulses_submitted"] = 1
        result["R1_submission"] = time.time()
        with (output / "input-intent.json").open("x") as stream:
            json.dump({"status": "planned_not_delivery", "phase": args.phase,
                       "pid": args.pid, "owner": args.owner,
                       "time": result["R1_submission"], "button": "r1", "duration": 0.08,
                       "current_pattern": final_before["world_equipment"]["pattern"],
                       "loaded_before": primary["loaded"], "reserve_before": primary["reserve"]}, stream, indent=2)
            stream.write("\n")
            stream.flush()
            os.fsync(stream.fileno())
        run(control + ["pad", "press", "r1", "--duration", "0.08"], "R1")
        result["R1_return_after_finally_clear"] = time.time()
        run(control + ["pad", "get"], "pad-after")
        pad = json.loads((output / "pad-after.stdout").read_text())
        assert pad["buttons"] == 0 and pad["l2"] == pad["r2"] == 0
        result["injected_overlay_neutral_after_release"] = True
        result["overlay_is_not_guest_edge_trace"] = True
        after = []
        for i, delay in enumerate((0.25, 1.0, 2.0, 3.0)):
            time.sleep(delay)
            after.append(observe("after" + str(i)))
        final = after[-1]["weapon_snapshot"]["weapons"][0]
        identity = ("weapon_owner", "weapon_handle", "state_handle", "magazine_handle", "magazine_offset")
        for row in after:
            weapon = row["weapon_snapshot"]["weapons"][0]
            assert all(weapon[key] == primary[key] for key in identity)
            assert weapon["reserve"] == primary["reserve"]
        assert after[-2]["weapon_snapshot"]["weapons"][0]["loaded"] == final["loaded"]
        result.update(rounds_consumed=primary["loaded"]-final["loaded"],
                      ammo_before=primary, ammo_final=final,
                      delayed_loaded=[row["weapon_snapshot"]["weapons"][0]["loaded"] for row in after],
                      status="one_pulse_recorded_pending_original_video_review")
        run(control + ["screenshot", guest + "/post-shot.png", "--full-screen"], "post-shot")
        video.wait(timeout=35)
        assert video.returncode == 0
        log.close()
        result["video_sha256"] = hashlib.sha256((output / "ordinary-pulse.mp4").read_bytes()).hexdigest()
    except Exception as error:
        result.update(status="refused_or_incomplete_no_input_retry", error=str(error))
        if video is not None and video.poll() is None:
            video.wait(timeout=40)
        raise
    finally:
        result["finished"] = time.time()
        with (output / "result.json").open("x") as stream:
            json.dump(result, stream, indent=2)
            stream.write("\n")
    print(json.dumps({key: value for key, value in result.items() if key not in ("ammo_before", "ammo_final")}, indent=2))


if __name__ == "__main__":
    main()
