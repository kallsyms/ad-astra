#!/usr/bin/env python3
"""Existing normal Crota Launch→owned upper platform→one fixed Timer block.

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

ROOT = Path("/run/evidence/object-timer006")
NATIVE = ROOT / "native015"
CTL = ["python3", "/run/tools/rpcs3ctl.py"]
VITALITY = ["python3", "/run/tools/rpcs3_vitality_assist.py"]
BINARY = "4770e7b0ba18c51acfd2150d01bb85ffac6c73441a412dd1df54ecfd360e04c5"
POSITION = [-618.5614013671875, 795.8711547851562, -1133.8280029296875]
ANGLES = [5.436011791229248, 6.849212752513267e-08]
sys.path.insert(0, "/run/tools")


def load(name, file):
    spec = importlib.util.spec_from_file_location(name, Path(__file__).with_name(file))
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


runtime = load("timer_runtime", "object-timer-runtime014.py")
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
    import rpcs3ctl
    import rpcs3_assist_probe
    import rpcs3_vitality_assist
    import rpcs3_transition_state
    load("reader", "object-timer-reader010.py")
    load("block", "object-timer-block012.py")
    recorder = load("recorder", "object-timer-recorder009.py")
    output_proof = runtime.check_outputs(ROOT, require_log=True)
    assert recorder.recording_command()[-1] == str(ROOT / "client/normal-original.mkv")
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
        save(ROOT / "entry-result014.json", dict(status="classified pre-input setup refusal",
             error_type=type(error).__name__, error=str(error), owned_native=owned,
             controller_actions=0, field_block_started=False, preserve_healthy_owned_native=True))
        raise
    runtime.owned_native({"process": list(expected)})
    save(NATIVE / "entry-process.json", dict(process=expected, started=time.time()))
    checked(CTL + ["pad", "press", "cross", "--duration", "0.12"], "ordinary-launch-cross")
    deadline = time.monotonic() + 180
    reader = load("reader", "object-timer-reader010.py")
    with (NATIVE / "admission-refusals.jsonl").open("x") as journal:
        while True:
            try:
                if process_identity() != expected:
                    raise RuntimeError("native process replaced")
                actor, owner = player_snapshot(client)
                controller = reader.pointer(client.read("read32", 0x01ABC8AC), 0x94)
                if client.read("read32", controller + 0x90) != 32:
                    raise RuntimeError("waiting for actual Current32")
                break
            except Exception as error:
                journal.write(json.dumps(dict(time=time.time(), type=type(error).__name__, error=str(error))) + "\n")
                journal.flush()
                if process_identity() != expected or time.monotonic() >= deadline:
                    raise
                time.sleep(.25)
    if actor["uuid"] != reader.UUID:
        raise RuntimeError("actual native executable differs before setup input/write")
    first_clock = reader.clock(client)
    checked(CTL + ["pad", "stick", "left", "--x=0.65", "--y=0", "--duration", "0.15"], "ordinary-liveness-walk")
    moved, _ = player_snapshot(client, owner)
    checked(CTL + ["pad", "stick", "left", "--x=-0.65", "--y=0", "--duration", "0.15"], "ordinary-liveness-return")
    checked(CTL + ["pad", "clear", "--all"], "ordinary-neutral")
    settled, _ = player_snapshot(client, owner)
    current_clock = reader.clock(client)
    if math.dist(actor["position"], moved["position"]) <= .03 or current_clock["tick"] <= first_clock["tick"]:
        raise RuntimeError("ordinary motion/native clock liveness failed")
    save(NATIVE / "admission-liveness.json", dict(process=expected, owner=owner,
         before=actor, moved=moved, settled=settled, first_clock=first_clock, last_clock=current_clock))
    if client.read("read32", controller + 0x90) != 32:
        raise RuntimeError("known floor requires actual loaded Current32 before hop")
    fixed = lambda values: [format(x, ".9f") for x in values]
    command = CTL + ["memory", "actor", "--physics-component", "auto", "--expect"] + fixed(settled["position"])
    command += ["--position"] + fixed(POSITION) + ["--expect-angles"] + fixed(settled["angles"])
    command += ["--angles"] + fixed(ANGLES) + ["--output", str(NATIVE / "known-upper-platform-hop.json")]
    checked(command, "known-upper-platform-command")
    hop = json.loads((NATIVE / "known-upper-platform-hop.json").read_text())
    if hop["status"] != "applied" or hop["write_call_returned"] is not True:
        raise RuntimeError("known floor hop lacks applied journal")
    actor, _ = player_snapshot(client, owner)
    if process_identity() != expected or math.dist(actor["position"], POSITION) > .2:
        raise RuntimeError("known floor/current player did not settle")
    recorder = load("recorder", "object-timer-recorder009.py")
    command = recorder.recording_command()
    assert json.loads((ROOT / "setup/recorder-preflight.json").read_text())["command"] == command
    movie, assist = None, None
    outcome = dict(started=time.time(), process=expected, owner=owner, field_block_started=False)
    try:
        checked(VITALITY + ["--scale", "100", "--output", str(NATIVE / "vitality-scale.json")], "owned-vitality-scale")
        with (NATIVE / "assist.stdout").open("x") as log:
            assist = subprocess.Popen(VITALITY + ["--combined-seconds", "180", "--output", str(NATIVE / "held-assist.jsonl")],
                                      stdout=log, stderr=subprocess.STDOUT, env=RUNTIME_ENV)
        with (ROOT / "client/ffmpeg.log").open("x") as log:
            movie = subprocess.Popen(command, stdout=log, stderr=subprocess.STDOUT, env=RUNTIME_ENV)
        save(ROOT / "setup/recording-process.json", dict(pid=movie.pid, started=time.time(), command=command))
        time.sleep(.5)
        if movie.poll() is not None or assist.poll() is not None:
            raise RuntimeError("recorder/held assist exited before first request")
        block = load("block", "object-timer-block012.py")
        io = block.Live(ROOT, BINARY)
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
                           hop=dict(status=hop["status"], write_call_returned=hop["write_call_returned"]))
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
        if (outcome.get("classification") == "rejected_initial_inspection_after_restored_setup"
                and outcome.get("assist_stopped") and outcome.get("recorder_stopped")
                and outcome.get("vitality_restored")):
            try:
                player = json.loads((ROOT / "pre-request-player.json").read_text())["living"]
                guard = dict(process=list(expected), guardian=owner, pose=POSITION, angles=ANGLES,
                             player_identity={key: player[key] for key in reader.PLAYER_KEYS})
                outcome["owned_native"] = runtime.owned_world(guard)
                outcome["preserve_healthy_owned_native"] = True
                outcome["preservation_scope"] = "Read-only investigation only; fixed inspect case was consumed and must not be reissued."
            except Exception as error:
                outcome["preservation_refusal"] = repr(error)
                if hasattr(error, "partial"):
                    outcome["preservation_partial_native"] = error.partial
        outcome["ended"] = time.time()
        save(ROOT / "entry-result014.json", outcome)


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("mode", choices=("preflight", "run"))
    args = parser.parse_args()
    preflight() if args.mode == "preflight" else run()
