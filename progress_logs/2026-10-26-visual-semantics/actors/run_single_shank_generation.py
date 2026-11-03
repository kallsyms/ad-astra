#!/usr/bin/env python3
"""Observe one ordinary fixed-actor restart, keeping Enabled true."""
import argparse
import json
from pathlib import Path
import subprocess
import time


ROOT = Path("/mnt/nas/srv/tmp/d1-visual-semantics-20261026/actors/trial-001")
CLIENT = "d1-visual-semantics-actors-20261026-client"
EXEC = ["docker", "exec", "-e", "DISPLAY=:99", "-e",
        "RPCS3_RUNTIME_LOG=/run/client/rpcs3/RPCS3.log", "-e", "XDG_CONFIG_HOME=/run/client",
        CLIENT, "python3"]
INDICES = ("28", "29", "30", "31", "33", "34", "35", "36")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--pid", required=True)
    parser.add_argument("--guardian", required=True)
    parser.add_argument("--session", required=True)
    args = parser.parse_args()
    output = ROOT / "probe/b8-single-shank-generation001"
    output.mkdir(exist_ok=False)
    guest = "/run/evidence/probe/b8-single-shank-generation001"
    trace = ROOT / "server/traces-build8-generation001/decrypted_bap.jsonl"
    common = ["--pid", args.pid, "--guardian", args.guardian]

    def run(command, label):
        print(label, flush=True)
        with (output / (label + ".stdout")).open("x") as stream:
            result = subprocess.run(command, stdout=stream, stderr=subprocess.STDOUT, timeout=90)
        if result.returncode:
            raise RuntimeError(label + " failed; retain the evidence and do not retry a mutation")

    def request(action, case, baseline, actor=False, field=None, value=None):
        item = {"case_id": case, "action": action, "scope": "activity",
                "domain": "actor" if actor else "objective", "expected_session_id": args.session,
                "catalog": "devils-lair", "registry": 0x4C63792C if actor else 0x3C3EC728,
                "family": 2 if actor else 32,
                "sensor_name": "sq_objective_fallen01d__shank01" if actor else "phase02.po_repel_fallen01",
                "baseline_id": baseline}
        if action == "prepare_encounter":
            item["parameters"] = {"fixture": "refinery_shanks_1c_disabled"}
        if action == "restart_actor":
            item["parameters"] = {"expected_actor_generation": 1}
        if field is not None:
            item.update(field=field, value=value)
        completed = subprocess.run(["python3", str(ROOT / "tools/probe_request.py")],
            input=json.dumps(item), capture_output=True, text=True, timeout=28)
        with (output / (case + ".json")).open("x") as stream:
            stream.write(completed.stdout)
        if completed.stderr:
            with (output / (case + ".stderr")).open("x") as stream:
                stream.write(completed.stderr)
        if completed.returncode:
            raise RuntimeError("request failed; inspect its terminal receipt before any further action")
        receipt = json.loads(completed.stdout)
        if receipt["status"] not in ("observed", "written"):
            raise RuntimeError("request did not commit; no automatic mutation retry")
        if action == "prepare_encounter" and not receipt["result"]["game_snapshot_unchanged"]:
            raise RuntimeError("prepared setup changed the original game snapshot")
        return receipt

    def observe(label):
        run(EXEC + ["/run/evidence/tools/read_shank_generations.py", *common,
                    "--output", guest + "/" + label + ".json"], label)
        result = json.loads((output / (label + ".json")).read_text())
        for index, binding in result["bindings"].items():
            if index != "28" and (binding["bound"] or binding["native_generation"] != 1):
                raise RuntimeError("peer binding/generation changed; no isolated actor-generation claim")
        return result["bindings"]["28"]

    def tape(label):
        run(["python3", str(ROOT / "tools/shank_generation_tape.py"), *common,
             "--output-dir", str(output / label)], label)

    run(["python3", str(ROOT / "tools/route_local_docker.py"), "replay",
         str(ROOT / "tools/f1-observation-central-floor.json"), "--host", "a3950x", "--container", CLIENT,
         "--display", ":99", "--control", "/run/tools/rpcs3ctl.py", "--trace", str(trace),
         "--output-dir", str(ROOT / "routes/b8-central-floor001")], "central-floor")
    run(EXEC + ["/run/tools/rpcs3ctl.py", "pad", "stick", "left", "--x", "0.3", "--y", "0",
                "--duration", "0.25"], "ordinary-input-before-setup")
    request("capture", "B8-ANCHOR-CAPTURE-001", "B8-anchor-001")
    request("prepare_encounter", "B8-DISCLOSED-SETUP-001", "B8-anchor-001")
    disabled = observe("native-setup-disabled")
    if disabled["bound"] or disabled["native_generation"] != 1:
        raise RuntimeError("initial prepared controller is not disabled generation 1")
    request("capture", "B8-ACTOR-SETUP-CAPTURE-001", "B8-setup-001", actor=True)
    # Qualification setup only. Enabled is true throughout the measured
    # generation contrast; this is not a repeated Enabled experiment.
    request("publish", "B8-QUALIFY-WARM-ACTOR-001", "B8-setup-001", actor=True, field="/Enabled", value=True)
    before = None
    for index in range(20):
        before = observe(f"native-warm-approach-{index:02d}")
        if before["native_generation"] != 1:
            raise RuntimeError("baseline native generation changed")
        if before["bound"] and "entity_owner" in before and before["position"][1] < -105:
            break
        time.sleep(1)
    else:
        raise RuntimeError("warm source actor did not reach the already qualified visible room")
    owner, handle = before["entity_owner"], before["bound_actor_handle"]
    run(["python3", str(ROOT / "tools/aim_local_docker.py"), "--host", "a3950x", "--container", CLIENT,
         "--control", "/run/tools/rpcs3ctl.py", "--trace", str(trace), "--selector",
         "08d0e0f7df0f1087ba8ba80f", "--bubble", "152", "--owner", str(int(owner, 16)),
         "--definition", "80cd0482", "--height", "0.4", "--fire-seconds", "0",
         "--output-dir", str(ROOT / "aim/b8-single-shank-generation001")], "aim-baseline-once")
    time.sleep(2)
    request("capture", "B8-GENERATION1-CAPTURE-001", "B8-generation1-001", actor=True)
    request("inspect", "B8-AUTHORITY-BEFORE-001", "B8-inspect-before")
    tape("A-generation1-visible")
    restart = request("restart_actor", "B8-ORDINARY-RESTART-001", "B8-generation1-001", actor=True)
    tape("B-generation2-transition")
    replacement = None
    for index in range(20):
        replacement = observe(f"native-generation2-approach-{index:02d}")
        if replacement["native_generation"] != 2:
            raise RuntimeError("ordinary restart did not settle native generation 2")
        if (replacement["bound"] and "entity_owner" in replacement
                and replacement["bound_actor_handle"] != handle and replacement["entity_owner"] != owner
                and replacement["position"][1] < -105):
            break
        time.sleep(1)
    else:
        raise RuntimeError("no qualified fresh visible-room replacement; retain as inconclusive")
    request("inspect", "B8-AUTHORITY-AFTER-001", "B8-inspect-after")
    tape("C-generation2-replacement")
    final = observe("native-final-generation2")
    if (final["native_generation"] != 2 or final.get("entity_owner") != replacement["entity_owner"]
            or final["bound_actor_handle"] != replacement["bound_actor_handle"]):
        raise RuntimeError("replacement changed during final visual observation")
    with (output / "completed.json").open("x") as stream:
        json.dump({"status": "observations_ready_for_review", "pid": args.pid, "guardian": args.guardian,
                   "session": args.session, "before": before, "replacement": replacement,
                   "ordinary_restart_receipt": restart,
                   "reversion": "End this disposable native lifetime and restore the preserved original DB/launcher; never restore an expired actor identity or raw lower generation.",
                   "limit": "Actual original reset/framing/covariates and rendered identity must still be independently reviewed. No death or earned completion claim."}, stream, indent=2)
        stream.write("\n")
    print(json.dumps({"status": "ready_for_review", "old_handle": handle,
                      "new_handle": replacement["bound_actor_handle"], "output": str(output)}), flush=True)


if __name__ == "__main__":
    main()
