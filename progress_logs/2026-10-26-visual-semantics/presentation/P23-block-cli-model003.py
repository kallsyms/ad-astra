#!/usr/bin/env python3
"""CPU-only actual block-main harness; all guest, writer and frame data are fake."""
import hashlib
import importlib.util
import json
import os
from pathlib import Path
import sys
import threading
import time
import types

assert os.environ.get("P23_OFFLINE_CLI_MOCK") == "1"
source = Path(__file__).resolve().parent
mode, output = sys.argv[1], Path(sys.argv[2])
assert mode in ("positive", "pre-B-refusal", "uncertain-B")
output.mkdir()
(output / "server").mkdir()


def load(name, filename):
    spec = importlib.util.spec_from_file_location(name, source / filename)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


fake = load("p23_block_fake", "P23-fake-memory001.py")
client, address, owner, handle, deps, binding = fake.fixture()
lock = threading.RLock()
original_read, original_many = client.read, client.read_many


def read(operation, target):
    with lock:
        if (operation, target) == ("read32", 0x3003000C):
            client.values[(operation, target)] += 10
        return original_read(operation, target)


def read_many(commands):
    with lock:
        return original_many(commands)


client.read, client.read_many = read, read_many


def install(name, **members):
    module = types.ModuleType(name)
    for key, value in members.items():
        setattr(module, key, value)
    sys.modules[name] = module


install("rpcs3ctl", PineClient=lambda port: client)
install("rpcs3_assist_probe", process_identity=deps["identity"], player_snapshot=deps["player_snapshot"],
        resolve_component=deps["resolve"])
install("rpcs3_transition_state", verify_peer=deps["verify_peer"])
install("rpcs3_sensor_catalog", catalog=deps["catalog"])
install("rpcs3_interaction_target", read_target=deps["read_target"])
install("rpcs3_vitality_assist", discover_owned_component=lambda *args: (12, address))
install("rpcs3_vitals", snapshot=deps["cache_snapshot"])
block = load("p23_actual_block", "P23-parent-block003.py")
# The target-image test mounts an isolated directory at this exact path.
assert not block.REQUEST.exists()
block.HISTORY_ROOT = output
(output / "requests").mkdir()
resumed = output / "resumed"
resumed.mkdir()
for action in ("inspect", "capture_original", "setup_u"):
    request = block.request_for(action, "" if action == "inspect" else "modeled-owned-primary")
    blob = (json.dumps(request, indent=2) + "\n").encode()
    (output / "requests" / (action + ".json")).write_bytes(blob)
    result = dict(character="2000000021f35ec8", current=dict(Index=32, Ordinal=32),
                  session_id="modeled-owned-primary", scene="finale", stage="waiting",
                  ordinary_oversoul_deadline=False)
    if action == "setup_u":
        state = dict(generation=8, arguments=[dict(timer=dict(Timer=dict(SampleTick=42)))])
        result.update(committed=state, requested=state)
    row = dict(case_id=request["case_id"], request=request, request_sha256=hashlib.sha256(blob).hexdigest(),
               binary_sha256="a" * 64, source_digest=block.HELPER_SHA,
               status="written" if action == "setup_u" else "observed", result=result)
    with (output / "server/probe-receipts.jsonl").open("a") as stream:
        stream.write(json.dumps(row) + "\n")
    block.REQUEST.write_bytes(blob)
actions, server_errors = [], []
stop = threading.Event()


def writer_model():
    last_digest = hashlib.sha256(block.REQUEST.read_bytes()).hexdigest()
    try:
        while not stop.is_set():
            if not block.REQUEST.exists():
                time.sleep(.005)
                continue
            blob = block.REQUEST.read_bytes()
            digest = hashlib.sha256(blob).hexdigest()
            if digest == last_digest:
                time.sleep(.005)
                continue
            last_digest = digest
            request = json.loads(blob)
            action = request["action"]
            actions.append(action)
            assert request == block.request_for(action, request["expected_session_id"],
                                                now=request["deadline_unix_milli"] / 1000 - 10)
            result = dict(character="2000000021f35ec8", current=dict(Index=32, Ordinal=32),
                          session_id="modeled-owned-primary", scene="finale", stage="waiting",
                          ordinary_oversoul_deadline=False)
            status = "observed" if action in ("inspect", "capture_original") else "written"
            if action in ("setup_u", "b", "cleanup"):
                state = dict(generation=8, arguments=[dict(timer=dict(Timer=dict(SampleTick=42)))])
                result.update(committed=state, requested=state)
            if action == "b":
                if mode == "uncertain-B":
                    status = "publication_error_state_may_be_uncertain"
                else:
                    with lock:
                        client.set(address + 0x30, 300)
                        client.set(address + 0x34, 0)
                        client.set(address + 0xE8, 0x3F800000)
            row = dict(case_id=request["case_id"], request=request, request_sha256=digest,
                       binary_sha256="a" * 64, source_digest=block.HELPER_SHA,
                       status=status, result=result)
            with (output / "server/probe-receipts.jsonl").open("a") as stream:
                stream.write(json.dumps(row) + "\n")
    except Exception as error:
        server_errors.append(str(error))


class ModeledFrame:
    returncode = 0
    stdout = b"CPU-only modeled screenshot; no visible proof"
    stderr = b""


def frame_command(command, **options):
    assert command[:3] == ["python3", "/run/tools/rpcs3ctl.py", "screenshot"]
    assert command[4:] == ["--full-screen"]
    Path(command[3]).write_bytes(b"P23 CPU-only fake frame; never a visual witness\n")
    return ModeledFrame()


block.subprocess.run = frame_command
if mode == "pre-B-refusal":
    def refuse_before_B(self, first, settled):
        raise block.KnownReadOnlyFailure("Modeled read-only sampler preflight refusal")
    block.Live.arm_sampler = refuse_before_B
thread = threading.Thread(target=writer_model)
thread.start()
sys.argv = [str(source / "P23-parent-block003.py"), "--root", str(resumed), "--binary-sha", "a" * 64]
error = None
try:
    block.main()
except Exception as caught:
    error = str(caught)
finally:
    stop.set()
    thread.join(timeout=2)
assert not thread.is_alive() and not server_errors, server_errors
assert len(actions) == len(set(actions)), actions
if mode == "positive":
    assert error is None and actions == ["b", "cleanup"], (error, actions)
    result = json.loads((resumed / "block-result.json").read_text())
    assert result["qualified_native_B"], result
elif mode == "pre-B-refusal":
    assert error and actions == ["cleanup"], (error, actions)
else:
    assert error and actions == ["b"], (error, actions)
receipt = dict(status="pass", mode=mode, actions=actions, error=error,
               scope="Fresh actual block main with explicitly fake memory/publication/screenshots; no live or visible proof",
               memory_writes_to_real_guest=0, controller_inputs_to_real_guest=0)
(output / "model-receipt.json").write_text(json.dumps(receipt, indent=2) + "\n")
print(json.dumps(receipt))
