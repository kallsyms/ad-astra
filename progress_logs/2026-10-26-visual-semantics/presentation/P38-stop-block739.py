"""One prepared typed F5 stop block; read guards, images and cleanup stay together."""

import argparse
import hashlib
import importlib.util
import json
import os
from pathlib import Path
import subprocess
import time

from PIL import Image

import rpcs3ctl as ctl
from rpcs3_assist_probe import player_snapshot


ROOT = Path("/run")
EVIDENCE = ROOT / "evidence/client"
REQUEST = ROOT / "server/marker-stop-request.json"
JOURNAL = ROOT / "evidence/server/marker-stop-receipts.jsonl"
NAMES = {14: "seq_d_penthouse_obj_s02", 17: "seq_d_penthouse_sfx01", 15: "seq_d_penthouse_obj_s03"}
CHARACTER = 0x2000000021F35EC8


def load(path, name):
    spec = importlib.util.spec_from_file_location(name, path)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


def save(path, value):
    with path.open("x") as output:
        json.dump(value, output, indent=2)
        output.write("\n")


def request(action, index, label, session="", baseline="", marker=None):
    body = dict(case_id=EVIDENCE.name + "/" + label, action=action, scope="activity", domain="sequence",
                catalog="buried-city", registry=0xC588D132, family=5, sensor_name=NAMES[index],
                expected_session_id=session, baseline_id=EVIDENCE.name + "/" + baseline if baseline else "",
                deadline_unix_milli=int(time.time() * 1000) + 5000)
    if marker is not None:
        body.update(field="/Marker", value=marker)
    encoded = (json.dumps(body, separators=(",", ":")) + "\n").encode()
    pending = REQUEST.with_name(REQUEST.name + "." + label + ".pending")
    with pending.open("xb") as output:
        output.write(encoded)
        output.flush()
        os.fsync(output.fileno())
    os.replace(pending, REQUEST)
    end = time.monotonic() + 7
    while time.monotonic() < end:
        if JOURNAL.exists():
            for line in JOURNAL.read_text().splitlines():
                try:
                    receipt = json.loads(line)
                except json.JSONDecodeError:
                    continue
                if receipt.get("case_id") != body["case_id"] or receipt.get("status") == "planned":
                    continue
                save(EVIDENCE / (label + "-publication.json"), receipt)
                if receipt.get("request_sha256") != hashlib.sha256(encoded).hexdigest():
                    raise RuntimeError("request/receipt digest differs")
                if receipt.get("status") not in ("observed", "written"):
                    raise RuntimeError("publication refused/uncertain: " + str(receipt.get("error")))
                return receipt
        time.sleep(0.025)
    raise RuntimeError("request lacks a final receipt; no automatic resubmission")


def main():
    global EVIDENCE
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--pid", required=True, type=int)
    parser.add_argument("--start-ticks", required=True, type=int)
    parser.add_argument("--label", default="trial690")
    args = parser.parse_args()
    if not args.label.replace("-", "").isalnum():
        raise ValueError("simple unique evidence label required")
    EVIDENCE = EVIDENCE / args.label
    EVIDENCE.mkdir(exist_ok=False)
    result = dict(id="P38-stop-block739", started_unix=time.time(), pid=args.pid,
                  start_ticks=args.start_ticks, status="prepared", steps=[], native_writes=0,
                  guest_calls=0, limit="One coherent typed stop; no immediate audio mute or continuous lifetime claim.")
    reader = load(ROOT / "private/P38-f5-stop-read738.py", "p38_read738")
    base = reader.load(ROOT / "private/P12-direct-wrapper-read192.py", reader.BASE_SHA, "base192")
    binding = reader.load(ROOT / "private/read_binding001.py", reader.BINDING_SHA, "binding060")
    utility_path = ROOT / "private/P36-f5-readiness399.py"
    utility = reader.load(utility_path, hashlib.sha256(utility_path.read_bytes()).hexdigest(), "utility399")
    utility.KEY = reader.KEY
    source_path = ROOT / "private/P38-marker255-source615.json"
    liveness_path = ROOT / "private/P38-trigger-domain-correction687.json"
    if hashlib.sha256(source_path.read_bytes()).hexdigest() != reader.SOURCE_SHA:
        raise RuntimeError("frozen controller source differs")
    if hashlib.sha256(liveness_path.read_bytes()).hexdigest() != reader.LIVENESS_SHA:
        raise RuntimeError("frozen trigger source differs")
    source, liveness = json.loads(source_path.read_text()), json.loads(liveness_path.read_text())
    client = ctl.PineClient(28012)
    recorder = None
    session = ""
    captured = []
    serial = 0

    def observe(phase, label, prior=None):
        nonlocal serial
        serial += 1
        sample = dict(pid=args.pid, start_ticks=args.start_ticks, observed_unix=time.time(),
                      qualified=False, read_only=True, guest_calls=0, data_writes=0)
        read_args = argparse.Namespace(pid=args.pid, start_ticks=args.start_ticks, guardian=args.guardian,
                                       character=CHARACTER, prior=prior, phase=phase)
        path = EVIDENCE / f"{label}-{serial:02d}.json"
        try:
            reader.observe(client, read_args, base, binding, utility, source, liveness, sample)
        except Exception as error:
            sample.update(error_type=type(error).__name__, error=str(error), finished_unix=time.time())
        save(path, sample)
        result["steps"].append(dict(kind="read", phase=phase, path=str(path), qualified=sample["qualified"],
                                    started_unix=sample["observed_unix"], finished_unix=time.time()))
        return path, sample

    def wait_phase(phase, label, seconds, prior=None):
        end = time.monotonic() + seconds
        last = None
        while time.monotonic() < end:
            path, last = observe(phase, label, prior)
            if last["qualified"]:
                return path, last
            # Expected callback/retirement latency may require another read.
            # Lifetime/build/source/ownership refusals do not authorize retry.
            if last.get("stage") in ("process_and_selected_owner", "code_and_activity_context", "same_owner_source_and_phase_bracket") and last.get("error"):
                raise RuntimeError("guard refusal: " + last["error"])
            time.sleep(0.025)
        raise RuntimeError("bounded phase not observed: " + phase + "; " + str(last.get("error") if last else "no sample"))

    def image(label, phase, prior):
        before_path, _ = wait_phase(phase, label + "-before", 2, prior)
        path = EVIDENCE / (label + ".png")
        started = time.time()
        ctl.screenshot(path, full_screen=True, pid=args.pid, require_window=False)
        finished = time.time()
        after_path, _ = wait_phase(phase, label + "-after", 2, before_path)
        result["steps"].append(dict(kind="original", path=str(path), bytes=path.stat().st_size,
                                    sha256=hashlib.sha256(path.read_bytes()).hexdigest(),
                                    started_unix=started, finished_unix=finished,
                                    before=str(before_path), after=str(after_path)))
        return after_path

    try:
        # Every file/module/observer is loaded before the native sequence starts.
        # This quiet-entry wait is bounded and performs no field or pad writes.
        deadline = time.monotonic() + 100
        while True:
            base.process_guard(args.pid, args.start_ticks)
            if client.query_string("uuid") != base.UUID:
                raise RuntimeError("owned game UUID differs")
            outer = client.read("read32", 0x01ABC8AC)
            director = client.read("read32", 0x01B27FE8)
            if (0x10000 <= outer < 0x80000000 and 0x10000 <= director < 0x80000000
                    and client.read("read32", outer + 0x90) == 144
                    and client.read("read32", director + 0x3D8) == 4):
                try:
                    _, args.guardian = player_snapshot(client)
                    binding.snapshot(client, CHARACTER, args.guardian)
                    break
                except ValueError:
                    if time.monotonic() >= deadline:
                        raise
            if time.monotonic() >= deadline:
                raise RuntimeError("Current144/camera4 prerequisite did not arrive within100s")
            time.sleep(0.25)
        quiescent, _ = wait_phase("quiescent", "quiescent", 3)
        result["guardian"] = args.guardian
        inspect = request("inspect", 17, "inspect")
        session = inspect["result"]["session_id"]
        for index in (14, 17, 15):
            request("prime", index, f"prime{index}", session)
            request("capture", index, f"capture{index}", session, f"original{index}")
            captured.append(index)
        baseline, baseline_sample = wait_phase("baseline", "baseline", 3, quiescent)
        video = EVIDENCE / "continuous690.mkv"
        video_log = (EVIDENCE / "recorder690.log").open("xb")
        video_argv = ["ffmpeg", "-hide_banner", "-nostdin", "-f", "x11grab", "-framerate", "15",
                      "-video_size", "1280x720", "-i", ":99.0+0,0", "-t", "90", "-an",
                      "-c:v", "libx264", "-threads", "2", "-preset", "ultrafast", "-crf", "24", str(video)]
        recorder = subprocess.Popen(video_argv, stdout=video_log, stderr=subprocess.STDOUT)
        result["recorder"] = dict(pid=recorder.pid, argv=video_argv, started_unix=time.time(), cap_seconds=90)
        # A fresh activity lifetime must establish14 through its ordinary
        # authored start and natural retirement. A freshly observed prior
        # stopped-attempt14 may otherwise serve as the exact prerequisite.
        if baseline_sample["controllers"]["14"]["start_attempt_latched"] == 0:
            request("publish", 14, "start14", session, "original14", 0)
            active14, _ = wait_phase("14-active", "active14", 3, baseline)
            prerequisite14, _ = wait_phase("14-prerequisite", "retired14", 10, active14)
        else:
            prerequisite14, _ = wait_phase("14-prerequisite", "prerequisite14", 2, baseline)
        # Drain the actual setup dialogue before the independent17/15 block.
        # Caption absence is an image readiness check, not a queue/audio proof.
        drain_start = time.monotonic()
        time.sleep(20)
        clear_count = 0
        while True:
            drain_prior = image("drain" + str(serial), "14-prerequisite", prerequisite14)
            last_image = next(step for step in reversed(result["steps"]) if step["kind"] == "original")
            with Image.open(last_image["path"]) as shot:
                pixels = shot.convert("RGB").crop((340, 570, 970, 670)).getdata()
                yellow = sum(r >= 200 and g >= 200 and b <= 80 and abs(r - g) <= 25
                             for r, g, b in pixels)
            result["steps"].append(dict(kind="caption_readiness", original=last_image["path"],
                                       yellow_pixels=yellow, maximum=20,
                                       limit="Fixed subtitle ROI; absence does not establish audio or queue emptiness."))
            clear_count = clear_count + 1 if yellow <= 20 else 0
            if clear_count == 3:
                prerequisite14 = drain_prior
                break
            if time.monotonic() - drain_start >= 30:
                raise RuntimeError("setup captions did not clear inside the bounded drain window")
            time.sleep(0.5)
        request("publish", 17, "start17", session, "original17", 0)
        active17, _ = wait_phase("17-active", "active17", 3, prerequisite14)
        request("capture", 17, "capture-active17", session, "active17")
        request("publish", 15, "arm15", session, "original15", 0)
        time.sleep(0.2)  # Ordinary typed delivery settle; every native guard below remains required.
        pending15, _ = wait_phase("15-pending", "pending15", 3, active17)
        before_stop = image("A-pending690", "15-pending", pending15)
        result["stop_publication"] = request("publish", 17, "stop17", session, "active17", 255)
        released, _ = wait_phase("released", "released15", 3, before_stop)
        time.sleep(0.4)  # Allow ordinary caption presentation; no timing/effect claim from this delay.
        image("B-released690", "released", released)
        time.sleep(1.5)
        later = image("B-later739", "post-stop", released)
        # Keep continuous originals for at least12seconds after stop receipt.
        # Native15 may retire naturally; do not call that a stop255 action.
        remaining = result["stop_publication"]["finished_unix_milli"] / 1000 + 12 - time.time()
        if remaining > 0:
            time.sleep(remaining)
        wait_phase("post-stop", "poststop-tail", 3, later)
        result["status"] = "native_and_originals_captured_requires_review"
    except Exception as error:
        result.update(status="refused_or_incomplete", error_type=type(error).__name__, error=str(error))
    finally:
        result["cleanup"] = []
        for index in (15, 17, 14):
            if index not in captured:
                continue
            try:
                receipt = request("restore", index, f"restore{index}", session, f"original{index}")
                result["cleanup"].append(dict(index=index, status=receipt["status"]))
            except Exception as error:
                result["cleanup"].append(dict(index=index, status="refused_or_uncertain", error=str(error)))
        if captured:
            try:
                path, sample = wait_phase("cleanup", "cleanup", 3)
                result["cleanup_native"] = dict(path=str(path), qualified=sample["qualified"])
            except Exception as error:
                result["cleanup_native"] = dict(qualified=False, error=str(error))
        if recorder is not None:
            if recorder.poll() is None:
                recorder.terminate()
            try:
                result["recorder"]["exit_code"] = recorder.wait(timeout=10)
            except subprocess.TimeoutExpired:
                result["recorder"]["still_running"] = True
        result["finished_unix"] = time.time()
        save(EVIDENCE / "block690.json", result)
        print(json.dumps(dict(status=result["status"], error=result.get("error"), result=str(EVIDENCE / "block690.json"))))
    return 0 if result["status"] == "native_and_originals_captured_requires_review" else 2


if __name__ == "__main__":
    raise SystemExit(main())
