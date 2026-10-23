#!/usr/bin/env python3
"""Execute immutable presentation controls in the owned remote source copy.

Run on a3950x. Use a new output namespace for a subsequent run; the original
artifacts are retained. Only the owned scratch JavaScript is replaced, and its
final bytes are restored even when a subprocess fails.
"""

import argparse
import hashlib
import json
import os
from pathlib import Path
import subprocess


ROOT = Path("/tmp/d1-story-av-20261022/first-firewall/source")
OUT = Path("/mnt/nas/srv/tmp/d1-story-av-20261022/assets/first-firewall")
SCRIPT = ROOT / "v2/internal/game/scripts/first_firewall.js"
INTAKE = Path("/tmp/d1-story-av-seed-20261022/v2/internal/game/scripts/first_firewall.js")
EXPECTED_INTAKE_SHA256 = "7ff7068b6ee6106c52620e8ff8bc49b3b32df3742bff0e1108e9e187b1fc83f6"


def digest(body):
    return hashlib.sha256(body).hexdigest()


def main():
    global OUT
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--output-dir", type=Path, default=OUT)
    args = parser.parse_args()
    OUT = args.output_dir
    OUT.mkdir(parents=True, exist_ok=True)
    final = SCRIPT.read_bytes()
    before = INTAKE.read_bytes()
    assert digest(before) == EXPECTED_INTAKE_SHA256
    text = final.decode()
    music = '        effect(enabled ? "music/rasputin" : "music/stop");'
    light = '        common.presentation(ctx, "lights-restored");'
    console = '            ctx.state.phase = "waves";'
    assert text.count(music) == text.count(light) == text.count(console) == 1
    variants = {
        "before": before,
        "removed-music": text.replace(music, "        // Removed-music control.").encode(),
        "early-light": text.replace(light, "        // Early-light control.").replace(
            console, console + "\n" + light).encode(),
        "final": final,
    }
    saved = OUT / "source-controls"
    saved.mkdir(exist_ok=False)
    environment = dict(os.environ, GOMAXPROCS="4", GOCACHE="/home/nickgregory/.cache/go-build",
                       GOTMPDIR="/tmp/d1-story-av-20261022/first-firewall/go-tmp")
    command = ["go", "test", "./v2/internal/bap", "-run",
               "TestFirstFirewallAVMusicRetainsCompleteSpatialMaskAndReplacementAge|"
               "TestFirstFirewallAVOnlyQualifiedTerminalPublishesPowerSoundAndEnding|"
               "TestFirstFirewallAVRuntimeDriver", "-count=1", "-v"]
    runs = []
    try:
        for name, body in variants.items():
            (saved / (name + ".js")).write_bytes(body)
            SCRIPT.write_bytes(body)
            log = OUT / ("control-" + name + ".log")
            assert not log.exists()
            with log.open("w") as stream:
                result = subprocess.run(command, cwd=ROOT, env=environment, stdout=stream, stderr=stream)
            output = log.read_text()
            runtimes = [line.split("D1_AUDIO_RUNTIME_JSON=", 1)[1] for line in output.splitlines()
                        if "D1_AUDIO_RUNTIME_JSON=" in line]
            assert len(runtimes) == 1, (name, "real runtime driver did not run")
            runtime = json.loads(runtimes[0])
            assert all(runtime["gameplay_checks"].values()), name
            runtime_path = OUT / ("runtime-" + name + ".json")
            runtime_path.write_text(json.dumps(runtime, indent=2) + "\n")
            assert (result.returncode == 0) == (name == "final"), (name, result.returncode)
            if name in ("before", "removed-music"):
                assert "selected writer omitted expected Firewall sequence" in output
            if name == "early-light":
                assert "FAIL: TestFirstFirewallAVOnlyQualifiedTerminalPublishesPowerSoundAndEnding" in output
            runs.append(dict(variant=name, script_sha256=digest(body), command=command,
                             returncode=result.returncode, log=str(log), log_sha256=digest(log.read_bytes()),
                             runtime=str(runtime_path), runtime_sha256=digest(runtime_path.read_bytes()),
                             gameplay_checks=runtime["gameplay_checks"]))
            print(name, result.returncode, runtime["gameplay_checks"], flush=True)
    finally:
        SCRIPT.write_bytes(final)
    tested = ROOT / "v2/internal/bap/first_firewall_av_test.go"
    supporting = ["v2/internal/game/first_firewall_definition.go", "v2/internal/bap/first_firewall.go",
                  "v2/internal/bap/first_firewall_av_native_test.go",
                  "v2/internal/bap/retail_presentation_harness_test.go"]
    receipt = dict(format_version=1, source_root=str(ROOT), runs=runs,
                   test_source_sha256=digest(tested.read_bytes()),
                   supporting_source_hashes={name: digest((ROOT / name).read_bytes()) for name in supporting},
                   final_source_restored=SCRIPT.read_bytes() == final,
                   limits=["Presentation controls share the unchanged actual registered gameplay driver.",
                           "Cohort/boss inputs are declared decoder-boundary contracts; synthetic clocks have no video registration."])
    (OUT / "controls-validation.json").write_text(json.dumps(receipt, indent=2) + "\n")


if __name__ == "__main__":
    main()
