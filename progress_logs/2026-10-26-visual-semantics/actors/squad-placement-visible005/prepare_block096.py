"""Bind the already-ready owned Lair observation; no field or memory writes."""

import hashlib
import json
from pathlib import Path
import re
import subprocess
import sys


ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/actors/squad-placement-visible005")
RAM = Path("/run/user/1000/d1-lair-visible005-254")
TOOLS = Path("/home/nickgregory/d1-visual-semantics-20261026/environment-tower-state009/tools")
CLIENT = "d1-actors-lair-visible005-client"
sys.path.insert(0, str(TOOLS))
from analyze_story_sensors import sensor_records


def main():
    ready = json.loads((ROOT / "evidence/ready091.json").read_text())
    environment = json.loads((ROOT / "runtime-env.json").read_text())
    guest = ["docker", "exec"]
    for key, value in sorted(environment.items()):
        guest += ["-e", key + "=" + value]
    guest += ["-e", "PYTHONPATH=/run/tools:/run/observers/actors/squad-placement-visible005", CLIENT]
    subprocess.run(guest + ["python3", "/run/observers/actors/squad-placement-visible005/read_placement006.py",
                            "--pid", str(ready["process"][0]), "--character", "2000000021f35ec8",
                            "--output", "/run/evidence/prepared096.json",
                            "--prepare", "/run/evidence/native-binding096.json"], check=True, timeout=20)
    binding = json.loads((ROOT / "evidence/native-binding096.json").read_text())
    trace = ROOT / "evidence/server/traces/decrypted_bap.jsonl"
    connections = set()
    for line in trace.read_text().splitlines():
        row = json.loads(line)
        if row.get("kind") != "bap_frame" or row.get("direction") != "server_to_client" or row.get("id") != 9:
            continue
        payload = bytes.fromhex(row["payload_hex"])
        if len(payload) < 17 or int.from_bytes(payload[9:13], "big") != 5:
            continue
        if len(payload) != 17 + int.from_bytes(payload[13:17], "big"):
            raise RuntimeError("incomplete S05 envelope")
        decoded = sensor_records(payload[17:])
        if any((record["key"], record["variant"], record["index"]) == ("4c63792c", 1, 24)
               for record in decoded["records"]):
            connections.add(row["conn_index"])
    if len(connections) != 1:
        raise RuntimeError("one concrete F1 authority connection required")
    connection = connections.pop()
    header = json.loads((trace.parent / f"connection-{connection:03}.bap.jsonl").open().readline())
    client = header["client"]
    endpoint = client if isinstance(client, str) else str(client)
    logs = subprocess.check_output(["docker", "logs", "d1-actors-lair-visible005-server"],
                                   text=True, stderr=subprocess.STDOUT)
    sessions = re.findall(r'session_id=(activity-[\w-]+) role=activity remote=' + re.escape(endpoint) + r'\b', logs)
    if not sessions or len(set(sessions)) != 1:
        raise RuntimeError("exact activity session/connection join required")
    proof = dict(pid=binding["pid"], start_ticks=binding["process"][1], guardian=binding["guardian"],
                 binding_file=str(ROOT / "evidence/native-binding096.json"),
                 container_binding="/run/evidence/native-binding096.json", environment_file=str(ROOT / "runtime-env.json"),
                 native_elf="/home/nickgregory/d1c/rpcs3-config/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.ca.elf",
                 client_container=CLIENT, observer_directory="/run/observers/actors/squad-placement-visible005",
                 observer_pythonpath="/run/tools:/run/observers/actors/squad-placement-visible005:/run/observers/actors/ai-objective-reference003",
                 session_id=sessions[0], activity_connection=connection, trace_path=str(trace),
                 source_digest="28b4f673cfa69a692c44ac2e8956887a39dd2884ee3534e7ab4114447732238c",
                 binary_sha256="23bedc773b2238d799cc127b2d0d3740c16341b4c36587c51645b69a4f723a2b",
                 host_observation_directory=str(RAM / "observations"), container_observation_directory="/run/observations")
    (ROOT / "evidence/proof096.json").write_text(json.dumps(proof, indent=2) + "\n")
    subprocess.run(["python3", str(ROOT / "control086.py"), "screenshot", "/run/observations/view096.png", "--full-screen"], check=True)
    print(json.dumps(dict(process=binding["process"], guardian=binding["guardian"], connection=connection,
                          session=sessions[0], status="ready_for_original_review")))


if __name__ == "__main__":
    main()
