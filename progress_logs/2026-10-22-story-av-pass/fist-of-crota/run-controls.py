"""Run identical registered runtime/tests against isolated source controls.

Only the owned scratch JavaScript changes; the immutable seed, evidence ledger,
test expectations and production workspace are untouched. Always restores final.
"""
import hashlib
import json
import os
import subprocess
from pathlib import Path

source = Path("/tmp/d1-story-av-20261022/fist-of-crota/source")
assets = Path("/mnt/nas/srv/tmp/d1-story-av-20261022/assets/fist-of-crota")
temporary = source.parent / "go-tmp"
temporary.mkdir(exist_ok=True)
cache = Path("/home/nickgregory/.cache/go-build")
target = source / "v2/internal/game/scripts/fist_of_crota.js"
final = target.read_text()
intake = (Path("/tmp/d1-story-av-seed-20261022") / target.relative_to(source)).read_text()
(assets / "final-script.js").write_text(final)
start, end = final.index("    function music("), final.index("    function restoreMusic(")
removed = final[:start] + "    function music(mode, force) { ctx.state.musicMode = mode; }\n" + final[end:]
assert final.count("ctx.state.presentationGrottoPending = true;") == 1
misordered = final.replace("ctx.state.presentationGrottoPending = true;", 'common.presentation(ctx, "grotto");')
variants = [
    ("before", intake, "TestFistOfCrotaAVRuntimeDriver|TestFistOfCrotaRitualLocalAdmission|TestFistOfCrotaTunnelVoice"),
    ("removed-music", removed, "TestFistOfCrotaAVRuntimeDriver|TestFistOfCrotaAVActualWriterRetainsAge"),
    ("early-tunnel", misordered, "TestFistOfCrotaAVRuntimeDriver|TestFistOfCrotaTunnelVoice"),
    ("final", final, "TestFistOfCrota"),
]
receipt = dict(format_version=1, source=str(source), immutable_seed="/tmp/d1-story-av-seed-20261022",
               build_environment=dict(GOMAXPROCS="4", GOCACHE=str(cache), GOTMPDIR=str(temporary)),
               runtime_contract="Same checked-in runtime driver and assertions; synthetic clocks are not video clocks.", runs=[])
try:
    for name, script, pattern in variants:
        target.write_text(script)
        command = ["go", "test", "./v2/internal/game", "./v2/internal/bap", "-run", pattern, "-count=1", "-v"]
        result = subprocess.run(command, cwd=source, env=dict(os.environ, GOMAXPROCS="4", GOTMPDIR=str(temporary), GOCACHE=str(cache)), capture_output=True, text=True)
        log = assets / f"control-{name}.log"
        log.write_text(result.stdout + result.stderr)
        runtimes = [json.loads(line.partition("D1_AUDIO_RUNTIME_JSON=")[2]) for line in result.stdout.splitlines() if "D1_AUDIO_RUNTIME_JSON=" in line]
        if runtimes:
            assert len(runtimes) == 1
            (assets / f"runtime-{name}.json").write_text(json.dumps(runtimes[0], indent=2) + "\n")
        receipt["runs"].append(dict(name=name, command=command, script_sha256=hashlib.sha256(script.encode()).hexdigest(),
                                    exit_code=result.returncode, log=str(log), log_sha256=hashlib.sha256(log.read_bytes()).hexdigest(),
                                    runtime_present=bool(runtimes)))
        (assets / "controls-validation.json").write_text(json.dumps(receipt, indent=2) + "\n")
        print(name, result.returncode, len(runtimes), flush=True)
        if name == "final":
            assert result.returncode == 0, "Final focused check failed; inspect preserved log."
        else:
            assert result.returncode != 0 and runtimes, "Control did not expose intended assertion while completing the independent route."
finally:
    target.write_text(final)
    receipt["restored_script_sha256"] = hashlib.sha256(target.read_bytes()).hexdigest()
    (assets / "controls-validation.json").write_text(json.dumps(receipt, indent=2) + "\n")
