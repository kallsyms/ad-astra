"""One prepared SABER health comparison, known safe return and original restore.

Diagnostic source writes stay inside frozen1062. Ordinary attacks provide the
notifier. No optional reads, A2, native getter calls or enemy-state writes.
"""
import argparse
import hashlib
import importlib.util
import json
from pathlib import Path
import signal
import subprocess
import time
from types import SimpleNamespace

from rpcs3ctl import PineClient
from rpcs3_assist_probe import process_identity, player_snapshot

HELPER_SHA = "c5357acd9dad223cf96ec4221851786a31e8fea3f9be4ea8b16e8a37253dd263"
FRAME_SHA = "71cf18be2c03ab5cb5a31b197648c95ff0fc2043f9c3248aa4101b8e4add1b97"
CHARACTER = 0x2000000021F35EC8
FLOOR = [12.0358581543, -234.2887878418, -43.6593208313]
ENTRY = [47.199275970459, -185.191009521484, -32.300903320313]
CTL = ["python3", "/run/tools/rpcs3ctl.py"]


def latest_write_receipt(candidates, errors):
    """The newest attempted phase owns any mixed values left by its batch."""
    latest = None
    for candidate in candidates:
        if not candidate.exists():
            continue
        try:
            phase = json.loads(candidate.read_text())
            if phase.get("write_attempted") or phase.get("journal_created"):
                latest = candidate
        except Exception as error:
            errors.append(str(error))
    return latest


def restoration_candidates(root):
    # Chronological journal order, including a failed quiet restoration.
    return tuple(root / name for name in (
        'notifier-A-prepare.json', 'notifier-A-observe.json',
        'quiet-original-restore.json', 'health-A-prepare.json',
        'health-A-observe.json', 'health-B.json'))


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--original", type=Path, required=True)
    parser.add_argument("--output-dir", type=Path, required=True)
    parser.add_argument("--video", type=Path, required=True)
    args = parser.parse_args()
    assert args.video.parent.is_dir() and not args.video.exists()
    original = json.loads(args.original.read_text())
    assert original["status"] == "qualified_original"
    assert original["lifetime"]["character"] == CHARACTER
    identity = tuple(original["lifetime"][key] for key in ("pid", "start_ticks"))
    owner = original["lifetime"]["owner"]
    for name, expected in [("P12-health-recovery1213.py", HELPER_SHA),
                           ("P12-health-dual-frame1007.py", FRAME_SHA),
                           ("P12-health-aim940.py", "20ef36be6a7c5a4472e783c7f9b3b44d83f7bd12463c7be1d1c5b15b03ee540f")]:
        assert hashlib.sha256((Path("/run/private") / name).read_bytes()).hexdigest() == expected
    args.output_dir.mkdir(exist_ok=False)
    root = args.output_dir
    result = {"id": "P12-health-dual-quiet-block1160", "started_unix": time.time(),
              "lifetime": original["lifetime"], "stages": []}
    writer = ["python3", "/run/private/P12-health-recovery1213.py", "--reader",
              "/run/private/P12-direct-wrapper-read192.py", "--pid", str(identity[0]),
              "--start-ticks", str(identity[1]), "--owner", str(owner),
              "--character", f"{CHARACTER:016x}"]

    def run(argv, timeout=15):
        started = time.time()
        call = subprocess.run(argv, capture_output=True, text=True, timeout=timeout)
        result["stages"].append({"argv": argv, "started_unix": started,
                                 "finished_unix": time.time(), "returncode": call.returncode,
                                 "stdout": call.stdout, "stderr": call.stderr})
        return call

    def require(call):
        if call.returncode:
            raise ValueError(f"prepared stage refused: {call.args}")
        return call

    def move(position, label):
        client = PineClient(28012)
        assert process_identity() == identity
        outer = client.read("read32", 0x01ABC8AC)
        assert 0x10000 <= outer < 0x80000000 - 0x94
        assert client.read("read32", outer + 0x90) == 40
        _, current_owner = player_snapshot(client, owner)
        assert current_owner == owner
        actor = json.loads(require(run(CTL + ["memory", "actor", "--physics-component", "auto"])).stdout)
        assert actor["physics"]["owner"] == owner and actor["camera"]["camera_mode"] == 4
        assert client.read("read32", 0x01ABC8AC) == outer
        assert client.read("read32", outer + 0x90) == 40
        require(run(CTL + ["memory", "actor", "--physics-component", "auto", "--expect",
                           *map(str, actor["position"]), "--position", *map(str, position),
                           "--output", str(root / (label + ".json"))]))

    spec = importlib.util.spec_from_file_location("health930", "/run/private/P12-health-recovery1213.py")
    helper = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(helper)
    reader = helper.load_reader(Path("/run/private/P12-direct-wrapper-read192.py"))
    native_args = SimpleNamespace(**original["lifetime"])
    native_client = PineClient(28012, timeout=3)

    def frame(receipt, prefix):
        # Record exact unchanged full guards, then select from continuous video
        # after restoration. No one-second screenshot/PNG encoding in this window.
        prior = json.loads(receipt.read_text())
        assert prior["status"] == "observed_coherent_endpoint"
        window = {"id": "P12-health-fast-frame990", "phase": prefix,
                  "lifetime": original["lifetime"], "started_unix": time.time(),
                  "samples": [], "atomic": False}
        try:
            for _ in range(8):
                row = {"original": original["original"]}
                helper.observed_endpoint(native_client, native_args, reader, row, prior["expected"])
                cache = row["observed_sample"]["cache_values"]
                if not 0 < cache[0] < cache[1] or abs(cache[2]) > 0.002:
                    raise ValueError("fast frame requires exposed partial health with zero shield")
                window["samples"].append(row)
                if len(window["samples"]) >= 2:
                    first = window["samples"][0]["observed_sample"]["finished_unix"]
                    last = window["samples"][-1]["observed_sample"]["started_unix"]
                    if last - first >= 0.15:
                        window.update(status="qualified_native_window", frame_pts_interval=[first,last])
                        return
            raise ValueError("native bracket is too short for a30fps frame")
        finally:
            window["finished_unix"] = time.time()
            (root / (prefix + "-brackets.json")).open("x").write(json.dumps(window, indent=2) + "\n")


    notifier_prepare = root / 'notifier-A-prepare.json'
    notifier_observe = root / 'notifier-A-observe.json'
    quiet_restore = root / 'quiet-original-restore.json'
    quiet_original = root / 'quiet-original.json'
    prepare_path = root / "health-A-prepare.json"
    a_path = root / "health-A-observe.json"
    b_path = root / "health-B.json"
    recorder = None
    recorder_log = None
    floor_attempted = False
    at_entry = False
    try:
        # Revalidate the original immediately before recording/dose.
        require(run(writer + ["--phase", "inspect", "--output", str(root / "original-recheck.json")]))
        assert process_identity() == identity
        recorder_log = (root / "recorder.stderr").open("x")
        record_argv = ["ffmpeg", "-hide_banner", "-nostdin", "-use_wallclock_as_timestamps", "1", "-f", "x11grab", "-framerate", "30",
                       "-video_size", "1280x720", "-i", ":99.0+0,0", "-copyts", "-vsync", "0", "-an",
                       "-c:v", "libx264", "-threads", "2", "-preset", "ultrafast", "-crf", "24",
                       str(args.video)]
        recorder = subprocess.Popen(record_argv, stdout=subprocess.DEVNULL, stderr=recorder_log)
        result["recorder"] = {"pid": recorder.pid, "argv": record_argv, "started_unix": time.time()}
        time.sleep(0.3)
        assert recorder.poll() is None
        # All helpers and outputs are staged before entering the measured floor.
        require(run(writer + ["--phase", "health-A-prepare", "--receipt", str(args.original),
                              "--output", str(notifier_prepare)]))
        floor_attempted = True
        move(FLOOR, "known-floor")
        require(run(["python3", "/run/private/P12-health-aim940.py", "--original", str(args.original),
                     "--output-dir", str(root)]))
        require(run(CTL + ["flow", "/run/private/engage590.yml", "--full-screen",
                           "--output-dir", str(root / "ordinary-engage")]))
        result["exposed_started_unix"] = time.time()
        require(run(writer + ["--phase", "health-A-observe", "--receipt", str(notifier_prepare),
                              "--notifier-timeout", "8", "--output", str(notifier_observe)]))
        # Leave incoming projectiles before measuring pixels. The retained
        # return takes about1.2s, so do not depend on its earlier current value.
        move(ENTRY, "quiet-return")
        at_entry = True
        result["safe_returned_unix"] = time.time()
        require(run(writer + ["--phase", "restore", "--receipt", str(notifier_prepare),
                              "--output", str(quiet_restore)]))
        require(run(writer + ["--phase", "inspect", "--output", str(quiet_original)]))
        quiet = json.loads(quiet_original.read_text())
        if (quiet["lifetime"] != original["lifetime"]
                or quiet["original"] != original["original"]):
            raise ValueError("quiet original changed lifetime, generation or original values")
        # Same reviewed A math, now at the quiet measured floor. Ordinary
        # recovery/update must produce a fresh coherent cache; otherwise stop.
        require(run(writer + ["--phase", "health-A-prepare", "--receipt", str(quiet_original),
                              "--output", str(prepare_path)]))
        require(run(writer + ["--phase", "health-A-observe", "--receipt", str(prepare_path),
                              "--notifier-timeout", "0.5", "--output", str(a_path)]))
        frame(a_path, "A")
        require(run(writer + ["--phase", "health-B", "--receipt", str(a_path),
                              "--output", str(b_path)]))
        frame(b_path, "B")
        result["B_native_window_recorded"] = True
    except Exception as error:
        result["error"] = f"{type(error).__name__}: {error}"
    finally:
        if floor_attempted and not at_entry:
            try:
                move(ENTRY, "safe-return")
                result["safe_returned_unix"] = time.time()
            except Exception as error:
                result["return_error"] = f"{type(error).__name__}: {error}"
        # Even a partially applied dose keeps its original journal; no blind retry.
        restore_receipt = latest_write_receipt(
            restoration_candidates(root), result.setdefault("restore_receipt_errors", []))
        if restore_receipt is not None:
            result["restore_receipt"] = str(restore_receipt)
            try:
                restored = run(writer + ["--phase", "restore", "--receipt", str(restore_receipt),
                                         "--output", str(root / "original-restore.json")])
                result["restore_returncode"] = restored.returncode
            except Exception as error:
                result["restore_error"] = f"{type(error).__name__}: {error}"
        try:
            run(CTL + ["pad", "clear", "--all"])
        except Exception as error:
            result["pad_clear_error"] = str(error)
        if recorder is not None:
            if recorder.poll() is None:
                recorder.send_signal(signal.SIGINT)
                try:
                    recorder.wait(timeout=8)
                except subprocess.TimeoutExpired:
                    recorder.terminate()
                    recorder.wait(timeout=3)
            result["recorder"]["returncode"] = recorder.returncode
            result["recorder"]["finished_unix"] = time.time()
        if recorder_log:
            recorder_log.close()
        result["finished_unix"] = time.time()
        (root / "quiet-block1160.json").write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps({key: value for key, value in result.items() if key != "stages"}))
    return 0 if result.get("B_native_window_recorded") and result.get("restore_returncode") == 0 else 2


if __name__ == "__main__":
    raise SystemExit(main())
