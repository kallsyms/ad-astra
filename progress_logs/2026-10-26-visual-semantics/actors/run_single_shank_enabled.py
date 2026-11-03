#!/usr/bin/env python3
"""Bounded cold-enable and warm false/true observation on one fixed actor."""
import argparse
import json
from pathlib import Path
import subprocess
import time

ROOT = Path("/mnt/nas/srv/tmp/d1-visual-semantics-20261026/actors/trial-001")
CLIENT = "d1-visual-semantics-actors-20261026-client"
EXEC = ["docker", "exec", "-e", "DISPLAY=:99", "-e",
        "RPCS3_RUNTIME_LOG=/run/client/rpcs3/RPCS3.log", "-e", "XDG_CONFIG_HOME=/run/client", CLIENT, "python3"]
INDICES = ("28", "29", "30", "31", "33", "34", "35", "36")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--pid", required=True)
    parser.add_argument("--guardian", required=True)
    parser.add_argument("--session", required=True)
    args = parser.parse_args()
    output = ROOT / "probe/b7-single-shank-enabled001"
    output.mkdir(exist_ok=False)
    guest = "/run/evidence/probe/b7-single-shank-enabled001"
    trace = ROOT / "server/traces-build7-single-shank001/decrypted_bap.jsonl"
    common = ["--pid", args.pid, "--guardian", args.guardian]

    def run(command, label, required=True):
        print(label, flush=True)
        with (output / (label + ".stdout")).open("x") as stream:
            result = subprocess.run(command, stdout=stream, stderr=subprocess.STDOUT, timeout=90)
        if required and result.returncode:
            raise RuntimeError(label + " failed; inspect the retained evidence before any further action")
        return result.returncode

    def request(action, case, baseline, actor=False, field=None, value=None):
        request = {"case_id": case, "action": action, "scope": "activity",
            "domain": "actor" if actor else "objective", "expected_session_id": args.session,
            "catalog": "devils-lair", "registry": 0x4C63792C if actor else 0x3C3EC728,
            "family": 2 if actor else 32,
            "sensor_name": "sq_objective_fallen01d__shank01" if actor else "phase02.po_repel_fallen01",
            "baseline_id": baseline}
        if action == "prepare_encounter":
            request["parameters"] = {"fixture": "refinery_shanks_1c_disabled"}
        if field is not None:
            request.update(field=field, value=value)
        result = subprocess.run(["python3", str(ROOT / "tools/probe_request.py")],
            input=json.dumps(request), capture_output=True, text=True, timeout=28)
        with (output / (case + ".json")).open("x") as stream:
            stream.write(result.stdout)
        if result.stderr:
            with (output / (case + ".stderr")).open("x") as stream:
                stream.write(result.stderr)
        if result.returncode:
            raise RuntimeError("owned request failed; inspect its terminal receipt before further action")
        receipt = json.loads(result.stdout)
        if receipt["status"] not in ("observed", "written"):
            raise RuntimeError("owned request did not complete; no automatic mutation retry")
        if action == "prepare_encounter" and not receipt["result"]["game_snapshot_unchanged"]:
            raise RuntimeError("prepared setup changed the original game snapshot")
        return receipt

    def observe(label):
        run(EXEC + ["/run/evidence/tools/read_shank_bindings.py", *common,
                    "--output", guest + "/" + label + ".json"], label)
        return json.loads((output / (label + ".json")).read_text())

    def single_or_none(observation):
        bindings = observation["bindings"]
        if any(bindings[index]["bound"] for index in INDICES if index != "28"):
            raise RuntimeError("a peer allocated; retain this setup limitation, no single-Shank claim")
        return bindings["28"]

    run(["python3", str(ROOT / "tools/route_local_docker.py"), "replay",
         str(ROOT / "tools/f1-observation-central-floor.json"), "--host", "a3950x", "--container", CLIENT,
         "--display", ":99", "--control", "/run/tools/rpcs3ctl.py", "--trace", str(trace),
         "--output-dir", str(ROOT / "routes/b7-central-floor001")], "central-floor")
    run(EXEC + ["/run/tools/rpcs3ctl.py", "pad", "stick", "left", "--x", "0.3", "--y", "0",
                "--duration", "0.25"], "ordinary-input-before-setup")
    request("capture", "B7-ANCHOR-CAPTURE-001", "B7-anchor-001")
    request("prepare_encounter", "B7-DISABLED-SETUP-001", "B7-anchor-001")

    # Require actual received C06 generations, not reconstructed authority.
    received = None
    for attempt in range(15):
        result = subprocess.run([
            "/home/nickgregory/d1-visual-semantics-20261026/actors/bin/d1-sensor-inspect",
            "-input", str(trace), "-conn", "1", "-key", "4c63792c", "-variant", "2",
            "-native-field", "0", "-history"], capture_output=True, text=True, check=True, timeout=8)
        report = json.loads(result.stdout)
        with (output / f"received-generations-{attempt:02d}.json").open("x") as stream:
            stream.write(result.stdout)
        received = {}
        for row in report.get("changes", []):
            record = row["record"]
            index = str(record["sensor"]["index"])
            if index in INDICES and "0" in record["native_fields"]:
                received[index] = record["native_fields"]["0"]
        if len(received) == 8 and set(received.values()) == {1}:
            break
        time.sleep(2)
    if len(received) != 8 or set(received.values()) != {1}:
        raise RuntimeError("eight actually received generation-1 acknowledgments were not qualified")

    baseline = observe("native-disabled-baseline")
    if any(binding["bound"] for binding in baseline["bindings"].values()):
        raise RuntimeError("disabled setup already has an actor binding")
    request("inspect", "B7-AUTHORITY-DISABLED-001", "B7-inspect-001")
    request("capture", "B7-ACTOR-DISABLED-CAPTURE-001", "B7-actor-disabled-001", actor=True)
    tape = ["python3", str(ROOT / "tools/shank_binding_tape.py"), *common]
    run(tape + ["--output-dir", str(output / "A-disabled")], "tape-disabled")

    request("publish", "B7-SHANK28-COLD-ENABLE-001", "B7-actor-disabled-001",
            actor=True, field="/Enabled", value=True)
    selected = None
    for attempt in range(15):
        selected = single_or_none(observe(f"native-enable-allocation-{attempt:02d}"))
        if selected["bound"] and "entity_owner" in selected:
            break
        time.sleep(2)
    if selected is None or not selected["bound"] or "entity_owner" not in selected:
        raise RuntimeError("one enabled fixed actor did not allocate within the bounded window")
    owner = selected["entity_owner"]

    # The previous controlled source28 route reached this visible room. This
    # waits for native movement; it never moves an enemy or invents a landing.
    approached = False
    for attempt in range(12):
        selected = single_or_none(observe(f"native-approach-{attempt:02d}"))
        if not selected["bound"] or selected["entity_owner"] != owner:
            raise RuntimeError("new allocation changed during visual qualification")
        if selected["position"][1] < -105:
            approached = True
            break
        time.sleep(2)
    if not approached:
        raise RuntimeError("allocation remained outside the qualified visible approach; allocation-only evidence")
    run(EXEC + ["/run/tools/rpcs3_mission_target.py", "--list"], "native-all-units-before-view")
    run(["python3", str(ROOT / "tools/aim_local_docker.py"), "--host", "a3950x", "--container", CLIENT,
        "--control", "/run/tools/rpcs3ctl.py", "--trace", str(trace), "--selector",
        "08d0e0f7df0f1087ba8ba80f", "--bubble", "152", "--owner", str(int(owner, 16)),
        "--definition", "80cd0482", "--height", "0.4", "--fire-seconds", "0",
        "--output-dir", str(ROOT / "aim/b7-single-shank001")], "aim-one-shank")
    time.sleep(2)
    request("inspect", "B7-AUTHORITY-ONE-ENABLED-001", "B7-inspect-002")
    request("capture", "B7-ACTOR-WARM-CAPTURE-001", "B7-actor-warm-001", actor=True)
    run(tape + ["--output-dir", str(output / "B-one-enabled")], "tape-one-enabled")

    request("publish", "B7-SHANK28-WARM-DISABLE-001", "B7-actor-warm-001",
            actor=True, field="/Enabled", value=False)
    time.sleep(2)
    request("inspect", "B7-AUTHORITY-WARM-DISABLED-001", "B7-inspect-003")
    run(tape + ["--output-dir", str(output / "C-warm-disabled")], "tape-warm-disabled")
    request("restore", "B7-SHANK28-WARM-RESTORE-001", "B7-actor-warm-001", actor=True)
    time.sleep(2)
    request("inspect", "B7-AUTHORITY-WARM-RESTORED-001", "B7-inspect-004")
    run(tape + ["--output-dir", str(output / "D-warm-restored")], "tape-warm-restored")
    # Restore the disclosed cold fixture's Boolean before ending the native
    # lifetime. This does not assert that a warm binding becomes unbound.
    request("restore", "B7-SHANK28-FIXTURE-RESTORE-001", "B7-actor-disabled-001", actor=True)
    observe("native-after-fixture-restore")
    with (output / "completed.json").open("x") as stream:
        json.dump({"status": "observations_ready_for_review", "pid": args.pid, "guardian": args.guardian,
            "session": args.session, "cold_enabled_owner": owner, "received_generations": received,
            "final_authority_restored": "All eight source actors disabled; native lifetime teardown follows.",
            "finished": time.time(), "limit": "Native bound/unbound/owner outcomes in the warm tapes are recorded without assuming retention. Enabled remains separate from any Restart/Generation contrast."}, stream, indent=2)
    print("Single-Shank Enabled window complete. Close the owned lifetime before offline receipt work.", flush=True)


if __name__ == "__main__":
    main()
