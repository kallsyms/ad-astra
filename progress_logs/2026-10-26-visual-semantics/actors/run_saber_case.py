#!/usr/bin/env python3
"""One owned typed request, bracketed by guarded native reads and originals."""
import hashlib
import json
from pathlib import Path
import subprocess
import sys
import time

ROOT = Path("/mnt/nas/srv/tmp/d1-visual-semantics-20261026/actors/trial-001")
CLIENT = "d1-visual-semantics-actors-20261026-client"
PREFIX = ["docker", "exec", "-e", "DISPLAY=:99", "-e",
          "RPCS3_RUNTIME_LOG=/run/client/rpcs3/RPCS3.log", "-e",
          "XDG_CONFIG_HOME=/run/client", CLIENT, "python3"]


def main():
    request = json.load(sys.stdin)
    case = request["case_id"]
    if not case.replace("-", "").replace("_", "").isalnum():
        raise RuntimeError("unsafe case ID")
    output = ROOT / "probe" / "saber-f22" / case
    output.mkdir(parents=True, exist_ok=False)
    relative = "/run/evidence/" + str(output.relative_to(ROOT))
    sampler_log = (output / "sampler.log").open("x")
    sampler = subprocess.Popen(PREFIX + ["/run/evidence/tools/sample_saber_hatch.py",
        "--pid", "114628", "--guardian", "83591169", "--seconds", "18",
        "--output", relative + "/native.jsonl", "--ready", relative + "/ready.json"],
        stdout=sampler_log, stderr=subprocess.STDOUT)
    frames = []
    receipt = None

    def shot(name):
        path = output / (name + ".png")
        start = time.time()
        subprocess.run(PREFIX + ["/run/tools/rpcs3ctl.py", "screenshot",
            relative + "/" + path.name, "--full-screen"],
            check=True, stdout=subprocess.DEVNULL)
        frames.append({"path": str(path.relative_to(ROOT)), "started": start,
            "finished": time.time(), "sha256": hashlib.sha256(path.read_bytes()).hexdigest()})

    try:
        deadline = time.monotonic() + 5
        while not (output / "ready.json").exists():
            if sampler.poll() is not None or time.monotonic() >= deadline:
                raise RuntimeError("guarded native sampler did not qualify; no request submitted")
            time.sleep(.05)
        shot("00-before")
        submitted = time.time()
        result = subprocess.run(["python3", str(ROOT / "tools" / "probe_request.py")],
            input=json.dumps(request), text=True, capture_output=True, timeout=28)
        (output / "request-helper.stdout").write_text(result.stdout)
        (output / "request-helper.stderr").write_text(result.stderr)
        if result.returncode:
            raise RuntimeError("typed request failed; inspect original receipt before further action")
        receipt = json.loads(result.stdout)
        if receipt["status"] != "written":
            raise RuntimeError("actual publication receipt required")
        for index, offset in enumerate((0, 1, 2, 4, 7, 10, 14), 1):
            time.sleep(max(0, submitted + offset - time.time()))
            shot(f"{index:02d}-after")
        if sampler.wait(timeout=8):
            raise RuntimeError("guarded native sampler failed; inspect retained samples")
    finally:
        if sampler.poll() is None:
            sampler.terminate()
            sampler.wait(timeout=3)
        sampler_log.close()
        with (output / "frames.json").open("x") as stream:
            json.dump({"case_id": case, "frames": frames, "receipt": receipt}, stream, indent=2)
    samples = [json.loads(line) for line in (output / "native.jsonl").read_text().splitlines()]
    valid = [sample for sample in samples if "physical" in sample]
    print(json.dumps({"case_id": case, "output": str(output), "status": receipt["status"],
        "samples": len(valid), "first": valid[0], "last": valid[-1],
        "motion_range": [min(s["physical"]["motion_current"] for s in valid),
                         max(s["physical"]["motion_current"] for s in valid)]}))


if __name__ == "__main__":
    main()
