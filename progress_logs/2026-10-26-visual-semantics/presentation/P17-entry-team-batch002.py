#!/usr/bin/env python3
"""One finite typed Salvage-bonus perspective comparison in ordinary Playing."""

import argparse
import copy
import hashlib
import importlib.util
import json
from pathlib import Path
import subprocess
import time

ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/presentation/entry-team001")
EVIDENCE = Path("/mnt/nas/srv/tmp/d1-visual-semantics-20261026/presentation/entry-team001/runtime001/attempt002")
BASE = EVIDENCE / "probe"
PREFIX = "P17-ENTRY-002"
CLIENT = "d1-presentation-entry001-client"
BINARY_SHA = "b44cb25e2117b59629787c5f0102fbad53b32dc23a150cf5b5d3a78fb4683b5a"
ENV = {"DISPLAY": ":99", "XDG_CONFIG_HOME": "/run/client",
       "RPCS3_RUNTIME_LOG": "/run/client/rpcs3/RPCS3.log",
       "QT_QPA_PLATFORM_PLUGIN_PATH": "/usr/plugins/platforms",
       "PYTHONPATH": "/run/tools:/run/local-tools"}


def docker(*arguments):
    command = ["docker", "exec"]
    for key, value in ENV.items():
        command.extend(["-e", key + "=" + value])
    return subprocess.run([*command, CLIENT, *arguments], check=True,
                          capture_output=True, text=True).stdout


def load_helper():
    path = ROOT / "P04-rewards-batch003-wait030.py"
    assert hashlib.sha256(path.read_bytes()).hexdigest() == "b92c2a5e2e477558a2ffe6c30761f5e8988411a8bbc3d6e676e1f4566c54d36a"
    spec = importlib.util.spec_from_file_location("retained_typed_helper", path)
    helper = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(helper)
    helper.BASE, helper.MEDIA, helper.CLIENT = BASE, EVIDENCE / "client", CLIENT
    helper.PREFIX, helper.JOURNAL = PREFIX, BASE / "host-batch.jsonl"
    helper.SERVER_SHA, helper.docker = BINARY_SHA, docker
    context = BASE / "initial-context.json"
    helper.SESSION = json.loads(context.read_text())["session_id"] if context.exists() else ""
    def screenshot(label):
        destination = EVIDENCE / "client" / (PREFIX + "-" + label + ".png")
        assert not destination.exists()
        started = time.time()
        docker("python3", "/run/tools/rpcs3ctl.py", "screenshot",
               "/run/evidence/attempt002/client/" + destination.name, "--full-screen")
        helper.record("capture", label=label, path=str(destination),
                      sha256=hashlib.sha256(destination.read_bytes()).hexdigest(),
                      capture_started_unix=started, capture_finished_unix=time.time(),
                      file_mtime_unix=destination.stat().st_mtime)
    helper.screenshot = screenshot
    return helper


def request(helper, suffix, action, baseline="", **extra):
    return helper.request(suffix, action, baseline, domain="scoreboard",
                          catalog="pvp_anomaly", registry=0xC2DACAF7,
                          field="/Unknown4438/0/Team", **extra)


def native(helper, label, expected=None, predecessors=(), message=None):
    binding = json.loads((BASE / "subject001.json").read_text())
    deadline = time.monotonic() + 6
    attempt = 0
    while True:
        attempt += 1
        name = f"{label}-{attempt:02d}.json"
        command = ["python3", "/run/local-tools/P17-read-entry-team001.py",
                   "--pid", str(binding["pid"]), "--start-ticks", str(binding["start_ticks"]),
                   "--character", "2000000021f35ec8", "--phase", "3",
                   "--admission", "/run/evidence/attempt002/probe/admission001.json",
                   "--output", "/run/evidence/attempt002/native/" + name]
        try:
            docker(*command)
        except subprocess.CalledProcessError as error:
            (EVIDENCE / "native" / (name + ".failure.txt")).write_text(error.stderr)
            transient = ("non-clock F15 bytes changed during the bounded read",
                         "HUD bonus model changed during bounded read")
            if not any(reason in error.stderr for reason in transient):
                raise
            helper.record("native_transition_pending", label=label, attempt=attempt)
        else:
            row = json.loads((EVIDENCE / "native" / name).read_text())
            applied = expected is None or row["entries"] == expected
            shown = message is None or any(value["message_key"] == message for value in row["hud_bonus_rows"])
            if applied and shown:
                helper.record("native_qualified", label=label, path="native/" + name,
                              entries=row["entries"], hud_bonus_rows=row["hud_bonus_rows"])
                return row
            if not applied and row["entries"] not in predecessors:
                raise RuntimeError("unplanned entry state; refuse publication")
            helper.record("native_application_or_model_pending", label=label,
                          path="native/" + name, entries=row["entries"],
                          hud_bonus_rows=row["hud_bonus_rows"])
        if time.monotonic() >= deadline:
            raise TimeoutError("bounded native/model polling expired; no write retry")
        time.sleep(0.15)


def bootstrap(helper):
    assert not (BASE / "initial-context.json").exists()
    helper.JOURNAL.open("x").close()
    context = request(helper, "bootstrap-inspect", "inspect")
    assert context["catalog"] == "pvp_anomaly" and context["character_key"] == "2000000021f35ec8"
    assert context["current"]["Index"] == 0 and context["epoch"] == 0
    with (BASE / "initial-context.json").open("x") as stream:
        stream.write(json.dumps(context, indent=2) + "\n")
    helper.SESSION = context["session_id"]
    subprocess.run(["python3", str(ROOT / "P17-read-admission002.py")], check=True)
    status = json.loads(docker("python3", "/run/tools/rpcs3ctl.py", "status"))
    pid = status["tracked_pid"]
    code = f'from pathlib import Path;print(Path("/proc/{pid}/stat").read_text().rsplit(")",1)[1].split()[19])'
    start = int(docker("python3", "-c", code).strip())
    with (BASE / "subject001.json").open("x") as stream:
        stream.write(json.dumps({"pid": pid, "start_ticks": start}) + "\n")
    native(helper, "original-playing")
    helper.screenshot("original-playing")


def compare(helper):
    before = native(helper, "pre-setup")
    original = request(helper, "original-capture", "capture", PREFIX + "-original")["baseline"]
    state = copy.deepcopy(original)
    assert len(state["Players"]) == 1 and state["Players"][0]["CharacterKey"] == 0x2000000021F35EC8
    a = [{"Unknown00": 0x1333F055, "Unknown08": 0, "Team": 16}]
    b = [{**a[0], "Team": 17}]
    state["Unknown4438"] = a
    with (BASE / "fixture001.json").open("x") as stream:
        stream.write(json.dumps({"original": original, "setup": state}, indent=2) + "\n")
    request(helper, "A-setup", "setup", PREFIX + "-original", setup_state=state)
    first = native(helper, "A", a, (before["entries"],), "9f7635d3")
    helper.screenshot("A-friendly")
    request(helper, "A-capture", "capture", PREFIX + "-A")
    request(helper, "B", "publish", PREFIX + "-A", value=17)
    second = native(helper, "B", b, (a,), "f03ab45a")
    controls(helper, "B", first, second)
    helper.screenshot("B-other")
    request(helper, "A2", "publish", PREFIX + "-A", value=16)
    third = native(helper, "A2", a, (b,), "9f7635d3")
    controls(helper, "A2", first, third)
    helper.screenshot("A2-friendly")
    cleanup(helper)


def controls(helper, label, first, row):
    left, right = bytearray.fromhex(first["F15_native_hex"]), bytearray.fromhex(row["F15_native_hex"])
    masked = [8 + 0x4448, *range(8 + 0x4460, 8 + 0x4464)]
    for offset in masked:
        left[offset] = right[offset] = 0
    assert left == right, "Uncontrolled native F15 bytes changed"
    helper.record("full_native_control_comparison", label=label,
                  allowed_offsets=masked,
                  ordinary_dirty_byte_outside_capture=[first["F15_dirty_flag"], row["F15_dirty_flag"]])


def cleanup(helper):
    state = json.loads((BASE / "fixture001.json").read_text())
    request(helper, "cleanup", "restore", PREFIX + "-original")
    expected = state["original"]["Unknown4438"] or []
    native(helper, "cleanup", expected, (state["setup"]["Unknown4438"],))
    helper.screenshot("cleanup-playing")
    helper.record("semantic_cleanup_completed", scope="Original active entries restored; ordinary current world clock retained")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("mode", choices=("bootstrap", "compare", "cleanup"))
    args = parser.parse_args()
    helper = load_helper()
    try:
        {"bootstrap": bootstrap, "compare": compare, "cleanup": cleanup}[args.mode](helper)
    except Exception as error:
        helper.record("stage_failed", mode=args.mode, error=str(error),
                      policy="No uncertain write retry; retain healthy native for guarded recovery")
        raise
    finally:
        docker("python3", "/run/tools/rpcs3ctl.py", "pad", "clear", "--all")
        helper.record("ordinary_pad_cleared")


if __name__ == "__main__":
    main()
