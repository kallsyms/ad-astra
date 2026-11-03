"""Read-only deployed Source70 scope, native binding and actual-journal replay.

Normal login/launch and measured player views remain the controller owner's work.
This command neither publishes a field nor creates a reviewed-view assertion.
"""
import argparse
import hashlib
import json
from pathlib import Path
import re
import subprocess
import sys
import time

from call_support009 import exchange


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    for name in ("root", "tools", "native-elf", "source-receipt", "trace", "host-observation"):
        parser.add_argument("--" + name, type=Path, required=True)
    for name in ("client", "server", "container-observation"):
        parser.add_argument("--" + name, required=True)
    parser.add_argument("--pid", type=int, required=True)
    parser.add_argument("--start", type=int, required=True)
    parser.add_argument("--guardian", type=lambda value: int(value, 0), required=True)
    parser.add_argument("--character", required=True)
    args = parser.parse_args()
    if args.character.removeprefix("0x").lower() != "2000000021f35ec8":
        raise RuntimeError("private exact owned character required")
    sys.path.insert(0, str(args.tools.resolve(strict=True)))
    from analyze_story_sensors import sensor_records
    source = json.loads(args.source_receipt.read_text())
    if (source["binary_sha256"] != "5744d5df5a01a7a6d6ad5998cb130b65adab1d9130e38acf87964fa680be73f7"
            or source["source_digest"] != "545fb73cfc21758f8df62032651835e9c7e5878a4ae89d13b83d224e1cec9698"):
        raise RuntimeError("exact frozen283 private build required")
    observer = "/run/observers/actors/object-source275"
    pythonpath = "/run/tools:" + observer
    environment = json.loads((args.root / "runtime-env.json").read_text())
    environment["PYTHONPATH"] = pythonpath
    guest = ["docker", "exec"]
    for key, value in sorted(environment.items()):
        guest += ["-e", key + "=" + value]
    guest += [args.client]
    directory = args.host_observation
    directory.mkdir(exist_ok=True)
    native, binding, replay = [directory / name for name in ("prepare289.json", "binding289.json", "replay289.json")]
    if any(path.exists() for path in (native, binding, replay, directory / "proof289.json")):
        raise RuntimeError("fresh immutable preparation output paths required")
    container = args.container_observation.rstrip("/")
    subprocess.run(guest + ["python3", observer + "/read_source284.py", "prepare", "--tools", "/run/tools",
        "--pid", str(args.pid), "--start", str(args.start), "--guardian", str(args.guardian),
        "--character", args.character, "--binding", container + "/binding289.json",
        "--output", container + "/prepare289.json"], check=True, capture_output=True, timeout=12)
    subprocess.run(guest + ["python3", observer + "/replay_source286.py", "--tools", "/run/tools",
        "--sample", container + "/prepare289.json", "--binding", container + "/binding289.json",
        "--output", container + "/replay289.json"], check=True, capture_output=True, timeout=8)
    replay_result = json.loads(replay.read_text())
    if replay_result.get("status") != "PASS":
        raise RuntimeError("actual captured controller/prop positive-substage replay failed")
    connections = set()
    with args.trace.open() as stream:
        for line in stream:
            row = json.loads(line)
            if (row.get("kind") != "bap_frame" or row.get("direction") != "server_to_client" or row.get("id") != 9):
                continue
            payload = bytes.fromhex(row["payload_hex"])
            if len(payload) < 17 or int.from_bytes(payload[9:13], "big") != 5:
                continue
            if len(payload) != 17 + int.from_bytes(payload[13:17], "big"):
                raise RuntimeError("incomplete original whole S05 envelope")
            state = sensor_records(payload[17:])
            if any((record["key"], record["variant"], record["index"]) == ("cbf226c5", 4, 1)
                   for record in state["records"]):
                connections.add(row["conn_index"])
    if len(connections) != 1:
        raise RuntimeError("one actual chalice activity connection required")
    connection = connections.pop()
    with (args.trace.parent / f"connection-{connection:03}.bap.jsonl").open() as stream:
        header = json.loads(stream.readline())
    if header.get("server") != "172.30.185.10:30001" or not header.get("client", "").startswith("172.30.185.20:"):
        raise RuntimeError("actual selected activity connection differs from complete deployed scope")
    logs = subprocess.check_output(["docker", "logs", args.server], text=True, stderr=subprocess.STDOUT)
    sessions = re.findall(r"session_id=(activity-[\w-]+) role=activity remote=" + re.escape(header["client"]) + r"\b", logs)
    if len(set(sessions)) != 1:
        raise RuntimeError("one exact session/connection join required")
    proof = dict(binding_file=str(binding), container_binding=container + "/binding289.json",
                 environment_file=str(args.root / "runtime-env.json"), native_elf=str(args.native_elf),
                 client_container=args.client, observer_directory=observer, observer_pythonpath=pythonpath,
                 session_id=sessions[0], activity_connection=connection, trace_path=str(args.trace),
                 binary_sha256=source["binary_sha256"], source_digest=source["source_digest"],
                 host_observation_directory=str(directory), container_observation_directory=container,
                 actual_journal_replay=dict(path=str(replay), sha256=hashlib.sha256(replay.read_bytes()).hexdigest(), **replay_result))
    request = dict(case_id="ACTORS-OBJECT-SOURCE-scope-" + str(args.pid), action="inspect", scope="activity",
                   domain="object", catalog="crotas-end", registry=0xCBF226C5, family=4, sensor_name="o_health_chalice",
                   expected_session_id=sessions[0], deadline_unix_milli=int((time.time() + 5) * 1000))
    receipt = exchange(args.root, proof, request, directory)
    context = receipt["result"]
    state = context.get("states", {}).get("cbf226c5:4:1", {})
    if (context.get("session_id") != sessions[0] or context.get("character_key") != "2000000021f35ec8"
            or context.get("catalog") != "crotas-end" or context.get("current", {}).get("Index") != 32
            or context.get("current", {}).get("Ordinal") != 32 or state.get("Generation") != 1
            or not state.get("Enabled") or state.get("Source") is not None or state.get("Arguments")):
        raise RuntimeError("deployed scope/current/exact baseline differs from native fixture")
    proof["deployment_full_scope_inspect"] = receipt
    (directory / "proof289.json").write_text(json.dumps(proof, indent=2) + "\n")
    print(json.dumps(dict(status="native_and_deployed_scope_ready_views_still_required", proof=str(directory / "proof289.json"))))


if __name__ == "__main__":
    main()
