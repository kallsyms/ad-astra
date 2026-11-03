#!/usr/bin/env python3
"""One source-prepared Body preconditioning and genuine starter-hit window."""
import argparse
import json
from pathlib import Path
import subprocess
import time

ROOT = Path("/mnt/nas/srv/tmp/d1-visual-semantics-20261026/actors/trial-001")
CLIENT = "d1-visual-semantics-actors-20261026-client"
EXEC = ["docker", "exec", "-e", "DISPLAY=:99", "-e",
        "RPCS3_RUNTIME_LOG=/run/client/rpcs3/RPCS3.log", "-e", "XDG_CONFIG_HOME=/run/client", CLIENT]


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--pid", required=True)
    parser.add_argument("--guardian", required=True)
    parser.add_argument("--session", required=True)
    args = parser.parse_args()
    output = ROOT / "probe/b6c-body-hit001"
    output.mkdir(exist_ok=False)
    guest = "/run/evidence/probe/b6c-body-hit001"
    trace = ROOT / "server/traces-build6-body-hit001/decrypted_bap.jsonl"
    common = ["--pid", args.pid, "--guardian", args.guardian]

    def run(command, label, required=True):
        print(label, flush=True)
        with (output / (label + ".stdout")).open("x") as stream:
            result = subprocess.run(command, stdout=stream, stderr=subprocess.STDOUT, timeout=65)
        if required and result.returncode:
            raise RuntimeError(label + " failed; inspect the unique receipt, no automatic mutation retry")
        return result.returncode

    def request(action, case):
        value = {"case_id": case, "action": action, "scope": "activity", "domain": "objective",
                 "expected_session_id": args.session, "catalog": "devils-lair", "registry": 0x3C3EC728,
                 "family": 32, "sensor_name": "phase02.po_repel_fallen01",
                 "baseline_id": "B6C-fixture-anchor-001"}
        if action == "prepare_encounter":
            value["parameters"] = {"fixture": "refinery_shanks_1c"}
        result = subprocess.run(["python3", str(ROOT / "tools/probe_request.py")], input=json.dumps(value),
                                capture_output=True, text=True, check=True, timeout=28)
        with (output / (case + ".json")).open("x") as stream:
            stream.write(result.stdout)
        receipt = json.loads(result.stdout)
        if receipt["status"] not in ("observed", "written"):
            raise RuntimeError("owned source request did not complete")
        if action == "prepare_encounter" and not receipt["result"]["game_snapshot_unchanged"]:
            raise RuntimeError("source preparation changed the original game snapshot")

    run(["python3", str(ROOT / "tools/route_local_docker.py"), "replay",
         str(ROOT / "tools/f1-observation-central-floor.json"), "--host", "a3950x", "--container", CLIENT,
         "--display", ":99", "--control", "/run/tools/rpcs3ctl.py", "--trace", str(trace),
         "--output-dir", str(ROOT / "routes/b6c-central-floor001")], "central-floor")
    run(EXEC + ["python3", "/run/tools/rpcs3ctl.py", "pad", "stick", "left", "--x", "0.3",
                "--y", "0", "--duration", "0.25"], "ordinary-input-before-preparation")
    request("capture", "B6C-FIXTURE-ANCHOR-CAPTURE-001")
    request("prepare_encounter", "B6C-SHANKS-PREPARE-001")
    cohort = EXEC + ["python3", "/run/evidence/tools/shank_body_cohort.py"]
    baseline = None
    for attempt in range(6):
        directory = f"allocation-{attempt:02d}"
        status = run(cohort + ["inspect", *common, "--output-dir", guest + "/" + directory], directory, False)
        if status == 0:
            baseline = directory
            break
        manifest = json.loads((output / directory / "manifest.json").read_text())
        if manifest.get("error") != "source-qualified Shank controller/binding differs":
            raise RuntimeError("allocation observation failed for a different guard")
        time.sleep(10)
    if baseline is None:
        raise RuntimeError("the exact cohort did not warm within the bounded allocation window")
    original = json.loads((output / baseline / "manifest.json").read_text())
    owner = original["targets"]["28"]["binding"]["entity_owner"]
    aim = ["python3", str(ROOT / "tools/aim_local_docker.py"), "--host", "a3950x", "--container", CLIENT,
           "--control", "/run/tools/rpcs3ctl.py", "--trace", str(trace), "--selector",
           "08d0e0f7df0f1087ba8ba80f", "--bubble", "152", "--owner", str(int(owner, 16)),
           "--definition", "80cd0482", "--height", "0.4"]
    run(aim + ["--fire-seconds", "0", "--output-dir", str(ROOT / "aim/b6c-body-before001")], "aim-before")
    time.sleep(2)
    tape = ["python3", str(ROOT / "tools/actor_visual_tape.py"), *common,
            "--expected-owner", "0x" + owner, "--samples", "4"]
    run(tape + ["--output-dir", str(output / "A-full")], "tape-full")
    run(cohort + ["lower", *common, "--baseline", guest + "/" + baseline + "/manifest.json",
                  "--output-dir", guest + "/B-half"], "lower-body")
    time.sleep(2)
    run(tape + ["--output-dir", str(output / "B-half-before-hit")], "tape-half-before-hit")
    run(EXEC + ["python3", "/run/tools/rpcs3_weapon_ammo.py", "--pid", args.pid], "ammo-before-hit")
    with (output / "hit-video.stdout").open("x") as stream:
        video = subprocess.Popen(EXEC + ["ffmpeg", "-nostdin", "-n", "-f", "x11grab", "-framerate", "15",
            "-video_size", "1280x720", "-i", ":99", "-t", "15", "-c:v", "libx264", "-preset", "ultrafast",
            "-crf", "23", "-pix_fmt", "yuv420p", guest + "/ordinary-hit.mp4"], stdout=stream, stderr=subprocess.STDOUT)
        try:
            time.sleep(1)
            hit_status = run(aim + ["--fire-seconds", "0.12", "--output-dir",
                                   str(ROOT / "aim/b6c-body-ordinary-hit001")], "ordinary-hit", False)
            run(EXEC + ["python3", "/run/tools/rpcs3_weapon_ammo.py", "--pid", args.pid], "ammo-after-hit", False)
            for index in range(4):
                run(EXEC + ["python3", "/run/tools/rpcs3ctl.py", "screenshot",
                            guest + f"/hit-after-{index:02d}.png", "--full-screen"], f"hit-after-{index:02d}")
            post_status = run(cohort + ["inspect", *common, "--output-dir", guest + "/C-after-hit"],
                              "inspect-after-hit", False)
            video.wait(timeout=25)
        finally:
            if video.poll() is None:
                video.terminate()
                video.wait(timeout=5)
    with (output / "completed.json").open("x") as stream:
        json.dump({"status": "observations_ready_for_review", "pid": args.pid, "guardian": args.guardian,
                   "session": args.session, "baseline_directory": baseline, "selected_owner": owner,
                   "hit_helper_status": hit_status, "post_hit_read_status": post_status, "finished": time.time(),
                   "restoration_limit": "No enemy pool restoration after ordinary damage. The disposable lifetime will end; expired or damaged owners are never rewritten."}, stream, indent=2)
    print("Hit window complete; preserve and close the owned lifetime before offline work.", flush=True)


if __name__ == "__main__":
    main()
