"""One guarded ordinary L2 pulse, with original full-display video and frames.

The supervisor must first view a full grenade HUD and clear foreground. This
script does not infer readiness from a cache, nor retry a failed action.
"""

import argparse
import json
import os
from pathlib import Path
import re
import subprocess
import time

ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/equipment")
CASE = ROOT / "evidence/cases/eq-selected-grenade-001/trial-001"
NATIVE = "/run/evidence/cases/eq-selected-grenade-001/trial-001"
CLIENT = "d1-visual-semantics-equipment-20261026-client"
EXEC = ["docker", "exec", "-e", "DISPLAY=:99", "-e", "XDG_CONFIG_HOME=/run/client",
        "-e", "RPCS3_RUNTIME_LOG=/run/client/rpcs3/RPCS3.log", "-e",
        "PYTHONPATH=/run/tools:" + NATIVE + "/source", CLIENT]


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--label", required=True)
    parser.add_argument("--pid", required=True, type=int)
    parser.add_argument("--guardian", required=True, type=int)
    parser.add_argument("--pattern", required=True, type=int, choices=(32, 23))
    parser.add_argument("--reviewed-ready-image", required=True)
    args = parser.parse_args()
    if not re.fullmatch(r"[A-Za-z0-9_-]{1,64}", args.label):
        parser.error("bounded label required")
    ready = (CASE / "client" / args.reviewed_ready_image).resolve()
    if ready.parent != (CASE / "client").resolve() or not ready.is_file():
        parser.error("existing owned original readiness image required")
    output = CASE / "throws" / args.label
    output.mkdir(parents=True, exist_ok=False)
    guest = NATIVE + "/throws/" + args.label
    result = {"label": args.label, "started_at": time.time(), "ordinary_L2_pulses": 0,
              "pattern_required": args.pattern, "reviewed_ready_image": str(ready),
              "readiness": "Supervisor observed full HUD and clear foreground; not inferred from native pattern."}

    def run(arguments, label):
        with (output / (label + ".log")).open("x") as stream:
            completed = subprocess.run(arguments, stdout=stream, stderr=subprocess.STDOUT, timeout=20)
        if completed.returncode:
            raise RuntimeError(label + " refused; no action retry")

    def source(label):
        run(EXEC + ["python3", NATIVE + "/source/read_owned_grenade_patterns.py", "--pid", str(args.pid),
                    "--guardian", str(args.guardian), "--output", guest + "/" + label + ".json"], label)
        observed = json.loads((output / (label + ".json")).read_text())
        if observed["patterns"]["owned_materialized"]["patterns"][0] != args.pattern:
            raise RuntimeError("actual materialized grenade pattern differs; no action")
        return observed

    video, video_log = None, None
    try:
        before = source("native-before")
        video_log = (output / "video.log").open("x")
        result["video_started_at"] = time.time()
        video = subprocess.Popen(EXEC + ["ffmpeg", "-nostdin", "-n", "-f", "x11grab", "-framerate", "15",
            "-video_size", "1280x720", "-i", ":99", "-t", "18", "-c:v", "libx264", "-preset", "ultrafast",
            "-crf", "23", "-pix_fmt", "yuv420p", guest + "/ordinary-L2.mp4"],
            stdout=video_log, stderr=subprocess.STDOUT)
        time.sleep(0.5)
        run(EXEC + ["python3", "/run/tools/rpcs3ctl.py", "screenshot", "--full-screen", guest + "/before.png"], "before")
        if video.poll() is not None:
            raise RuntimeError("original recorder exited before action")
        result["ordinary_L2_pulses"] = 1
        result["input_submitted_at"] = time.time()
        run(EXEC + ["python3", "/run/tools/rpcs3ctl.py", "pad", "press", "l2", "--duration", "0.12"], "ordinary-L2")
        result["input_completed_at"] = time.time()
        for index, delay in enumerate((0.2, 1.2, 2.0, 3.0)):
            time.sleep(delay)
            run(EXEC + ["python3", "/run/tools/rpcs3ctl.py", "screenshot", "--full-screen",
                        guest + f"/after-{index}.png"], f"after-{index}")
        after = source("native-after")
        source_before = {key: value for key, value in before["world_source"].items() if key != "timestamp"}
        source_after = {key: value for key, value in after["world_source"].items() if key != "timestamp"}
        if before["guardian"] != after["guardian"] or source_before != source_after:
            raise RuntimeError("owned actor changed during action")
        result["status"] = "one_ordinary_pulse_recorded_pending_original_visual_review"
        result["limits"] = "No gameplay outcome inferred from publication or native cache alone. No energy, enemy, health, AI or encounter write."
    except BaseException as error:
        result.update(status="refused_no_retry", error=str(error))
        raise
    finally:
        if video is not None:
            try:
                video.wait(timeout=22)
            except subprocess.TimeoutExpired:
                video.terminate()
                video.wait(timeout=5)
            result["video_exit_code"] = video.returncode
        if video_log is not None:
            video_log.close()
        result["ended_at"] = time.time()
        with (output / "receipt.json").open("x") as stream:
            json.dump(result, stream, indent=2)
            stream.write("\n")
        print(json.dumps(result, indent=2), flush=True)


if __name__ == "__main__":
    main()
