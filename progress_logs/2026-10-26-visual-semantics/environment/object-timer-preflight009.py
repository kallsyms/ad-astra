#!/usr/bin/env python3
"""No-GPU/network/native offline execution in the actual cached client image."""
import hashlib
import importlib
import importlib.util
import json
from pathlib import Path
import subprocess
import sys
import time

ROOT = Path("/run/evidence/object-timer006")
TOOLS = Path("/run/tools")
CAPSULE = Path("/run/probe")
sys.path[:0] = [str(CAPSULE), str(TOOLS)]


def main():
    before = time.time()
    modules = ("PIL", "yaml", "rpcs3ctl", "rpcs3_assist_probe", "rpcs3_memory",
               "rpcs3_transition_state", "rpcs3_sensor_catalog", "rpcs3_interaction_target",
               "rpcs3_vitality_assist", "rpcs3_vitals", "analyze_story_sensors",
               "offline_schema_record", "resolve_bap7b_descriptors")
    imports = {name: str(importlib.import_module(name).__file__) for name in modules}
    checks = []
    for filename in ("object-timer-reader009-test.py", "object-timer-block009-test.py"):
        result = subprocess.run([sys.executable, str(CAPSULE / filename)], capture_output=True)
        for suffix, blob in (("stdout", result.stdout), ("stderr", result.stderr)):
            (ROOT / "setup" / (filename + "." + suffix)).write_bytes(blob)
        checks.append(dict(command=result.args, exit_code=result.returncode,
                           stdout_sha256=hashlib.sha256(result.stdout).hexdigest(),
                           stderr_sha256=hashlib.sha256(result.stderr).hexdigest()))
        if result.returncode:
            raise RuntimeError("actual runtime Python check failed: " + filename)
    display = subprocess.Popen(["Xvfb", ":99", "-screen", "0", "1280x720x24"],
                               stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
    try:
        deadline = time.monotonic() + 5
        while not Path("/tmp/.X11-unix/X99").exists() and time.monotonic() < deadline:
            if display.poll() is not None:
                raise RuntimeError("owned offline Xvfb exited")
            time.sleep(.05)
        spec = importlib.util.spec_from_file_location("recorder", CAPSULE / "object-timer-recorder009.py")
        recorder = importlib.util.module_from_spec(spec)
        spec.loader.exec_module(recorder)
        recorder.recorder_preflight()
    finally:
        display.terminate()
        display.wait(timeout=5)
    result = dict(status="offline exact Python/import/recorder chain passed", started=before,
                  ended=time.time(), python=sys.version, imports=imports, checks=checks,
                  source_sha256={p.name: hashlib.sha256(p.read_bytes()).hexdigest()
                                 for p in sorted(CAPSULE.iterdir()) if p.is_file()},
                  native_started=False, gpu_access=False, network=False,
                  limit="Synthetic memory/visual callbacks only; real Go writer results and file transport are exercised, not native readiness or a field outcome.")
    path = ROOT / "setup/actual-image-preflight009.json"
    with path.open("x") as f:
        json.dump(result, f, indent=2)
        f.write("\n")
    print(json.dumps(dict(path=str(path), sha256=hashlib.sha256(path.read_bytes()).hexdigest(), status=result["status"])))


if __name__ == "__main__":
    main()
