#!/usr/bin/env python3
"""Existing normal Crota Launch→owned upper platform→one fixed Timer-parent block.

Run only from the qualified green normal Crota card. The host's ordinary
finally block owns native/server/container teardown and config restoration.
"""
import argparse
import importlib.util
import json
import math
from pathlib import Path
import signal
import subprocess
import sys
import time

ROOT = Path("/run/evidence")
NATIVE = ROOT / "native/resume004"
CTL = ["python3", "/run/tools/rpcs3ctl.py"]
VITALITY = ["python3", "/run/tools/rpcs3_vitality_assist.py"]
BINARY = "9794aae6b3294f04c8dce10b5f3584fba29b303bb3d84ee0fff309c4ddba9e57"
POSITION = [-618.5614013671875, 795.8711547851562, -1133.8280029296875]
ANGLES = [5.436011791229248, 6.849212752513267e-08]
sys.path.insert(0, "/run/tools")


def load(name, file):
    spec = importlib.util.spec_from_file_location(name, Path(__file__).with_name(file))
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


runtime = load("timer_runtime", "P23-runtime001.py")
RUNTIME_ENV = runtime.configure()


def save(path, value):
    with path.open("x") as output:
        json.dump(value, output, indent=2)
        output.write("\n")


def checked(command, label):
    started = time.time()
    completed = subprocess.run(command, capture_output=True, text=True, timeout=25, env=RUNTIME_ENV)
    save(NATIVE / (label + ".json"), dict(command=command, started=started,
         ended=time.time(), exit_code=completed.returncode, stdout=completed.stdout, stderr=completed.stderr))
    if completed.returncode:
        raise RuntimeError("owned setup command refused: " + label)
    return completed


def preflight():
    import hashlib
    assert hashlib.sha256(Path("/run/server/d1-v2-server-timer-parent001").read_bytes()).hexdigest() == BINARY
    block_root = ROOT / "probe/resume004"
    assert not (block_root / "requests").exists()
    files = [NATIVE / name for name in ("resumed-world004.json", "vitality-scale.json", "owned-vitality-scale.json",
        "held-assist.jsonl", "assist.stdout", "vitality-restore.json", "owned-vitality-restore.json")]
    files += [ROOT / "client/ffmpeg-resume004.log", ROOT / "setup/recording-process-resume004.json", ROOT / "entry-result004.json"]
    files += [block_root / name for name in ("native-samples.jsonl", "commands.jsonl", "pre-request-player.json",
        "native-binding.json", "native-fast-plan.json", "coalesced-continuous.jsonl", "A-unexpired-birth-settled.png",
        "B-after-publication.png", "after-expiry-child-duration.png", "known-failure-cleanup.json")]
    for path in files:
        assert not path.exists(), "Preserve existing output: " + str(path)
        with path.open("x") as stream:
            stream.write("actual writer preflight\n")
            stream.flush()
            import os
            os.fsync(stream.fileno())
        path.unlink()
    assert not (ROOT / "client/resume003-original.mkv").exists()
    assert not (ROOT / "client/resume003-recording-progress.txt").exists()
    with (ROOT / "server/probe-receipts.jsonl").open("a") as stream:
        stream.flush()
        os.fsync(stream.fileno())
    import rpcs3ctl
    import rpcs3_assist_probe
    import rpcs3_vitality_assist
    import rpcs3_transition_state
    load("reader", "P23-timer-reader-base001.py")
    load("block", "P23-parent-block003.py")
    recorder = load("recorder", "P23-recorder003.py")
    output_proof = runtime.check_outputs(ROOT, require_log=False)
    assert recorder.recording_command()[-1] == str(ROOT / "client/resume003-original.mkv")
    for command in (CTL + ["memory", "actor", "--help"], VITALITY + ["--help"]):
        subprocess.run(command, check=True, stdout=subprocess.DEVNULL, env=RUNTIME_ENV)
    print(json.dumps(dict(preflight=True, native_started=False, imports=True,
                         exact_binary=BINARY, known_floor=POSITION, outputs=output_proof)))


def run():
    from rpcs3ctl import PineClient
    from rpcs3_assist_probe import process_identity, player_snapshot
    from rpcs3_transition_state import verify_peer
    client = PineClient(28012)
    expected = process_identity()
    verify_peer(28012, expected[0])
    owned = runtime.owned_native()
    if owned["process"] != list(expected):
        raise RuntimeError("native changed before the pre-input prerequisite check")
    try:
        preflight()
    except (runtime.SetupPrerequisiteMissing, ModuleNotFoundError) as error:
        # No input, helper, relocation or request has occurred. A separate host
        # recheck must still confirm this same owned native before preserving it.
        save(ROOT / "entry-result004.json", dict(status="classified pre-input setup refusal",
             error_type=type(error).__name__, error=str(error), owned_native=owned,
             controller_actions=0, field_block_started=False, preserve_healthy_owned_native=True))
        raise
    runtime.owned_native({"process": list(expected)})
    reader = load("reader", "P23-timer-reader-base001.py")
    prior = json.loads((ROOT / "native/entry-process.json").read_text())
    if list(expected) != prior["process"]:
        raise RuntimeError("Resume requires the exact preserved native lifetime")
    actor, owner = player_snapshot(client)
    if owner != 1090224128 or actor["uuid"] != reader.UUID or math.dist(actor["position"], POSITION) > .5:
        raise RuntimeError("Resume requires the same owned player on the qualified upper floor")
    controller = reader.pointer(client.read("read32", 0x01ABC8AC), 0x94)
    if client.read("read32", controller + 0x90) != 32:
        raise RuntimeError("Resume requires actual Current32")
    save(NATIVE / "resumed-world004.json", dict(process=expected, owner=owner, actor=actor,
        prior_context="native/ordinary-backstep-liveness002.json", current=32,
        setup_replayed=False, diagnostic_relocation=False))
    recorder = load("recorder", "P23-recorder003.py")
    command = recorder.recording_command()
    assert json.loads((ROOT / "setup/recorder-preflight003.json").read_text())["command"] == command
    movie, assist = None, None
    outcome = dict(started=time.time(), process=expected, owner=owner, field_block_started=False)
    try:
        checked(VITALITY + ["--scale", "100", "--output", str(NATIVE / "vitality-scale.json")], "owned-vitality-scale")
        with (NATIVE / "assist.stdout").open("x") as log:
            assist = subprocess.Popen(VITALITY + ["--combined-seconds", "180", "--output", str(NATIVE / "held-assist.jsonl")],
                                      stdout=log, stderr=subprocess.STDOUT, env=RUNTIME_ENV)
        with (ROOT / "client/ffmpeg-resume004.log").open("x") as log:
            movie = subprocess.Popen(command, stdout=log, stderr=subprocess.STDOUT, env=RUNTIME_ENV)
        save(ROOT / "setup/recording-process-resume004.json", dict(pid=movie.pid, started=time.time(), command=command))
        time.sleep(.5)
        if movie.poll() is not None or assist.poll() is not None:
            raise RuntimeError("recorder/held assist exited before first request")
        block = load("block", "P23-parent-block003.py")
        io = block.Live(ROOT / "probe/resume004", BINARY)
        outcome["field_block_started"] = True
        try:
            outcome["block"] = block.execute(io)
            outcome["status"] = "completed; visual/wire review pending"
        finally:
            io.observations.close()
            io.command_journal.close()
        if movie.poll() is not None or assist.poll() is not None:
            raise RuntimeError("recorder/held assist exited during block")
    except Exception as error:
        outcome.update(status="refused or partial; no automatic private retry", error_type=type(error).__name__, error=str(error))
        if ("io" in locals() and isinstance(error, block.ReadOnlyInspectionRejected)
                and io.used == {"inspect"}):
            outcome.update(classification="rejected_initial_inspection_after_restored_setup",
                           timer_mutations=0, issued_private_actions=["inspect"],
                           inspection_rejection=dict(validated_identity=True, receipt=error.receipt),
                           hop=dict(status="not repeated", write_call_returned=False))
        if hasattr(error, "partial"):
            outcome["partial_native"] = error.partial
        if hasattr(error, "known_failure_cleanup"):
            outcome["known_failure_cleanup"] = error.known_failure_cleanup
        raise
    finally:
        if assist is not None:
            assist.terminate()
            outcome["assist_exit"] = assist.wait(timeout=8)
            outcome["assist_stopped"] = assist.poll() is not None
        scale = NATIVE / "vitality-scale.json"
        if scale.exists():
            try:
                checked(VITALITY + ["--restore", str(scale), "--output", str(NATIVE / "vitality-restore.json")], "owned-vitality-restore")
                outcome["vitality_restored"] = json.loads((NATIVE / "vitality-restore.json").read_text())["status"] == "restored"
            except Exception as error:
                outcome["vitality_restore_refusal"] = repr(error)
        if movie is not None:
            movie.send_signal(signal.SIGINT)
            outcome["recorder_exit"] = movie.wait(timeout=15)
            outcome["recorder_stopped"] = movie.poll() is not None
        outcome["ended"] = time.time()
        save(ROOT / "entry-result004.json", outcome)


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("mode", choices=("preflight", "run"))
    args = parser.parse_args()
    preflight() if args.mode == "preflight" else run()
