"""Prepare the exact deployed Patrol97 scope and an unreviewed prompt view."""
import argparse
import hashlib
import json
from pathlib import Path
import re
import subprocess
import sys
import time

from call_support009 import exchange, json_lines


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    for name in ("root", "tools", "native-elf", "source-receipt", "trace", "host-observation"):
        parser.add_argument("--" + name, type=Path, required=True)
    for name in ("client", "server", "container-observation"):
        parser.add_argument("--" + name, required=True)
    for name in ("pid", "start", "guardian"):
        parser.add_argument("--" + name, type=lambda value: int(value, 0), required=True)
    parser.add_argument("--character", required=True)
    args = parser.parse_args()
    if int(args.character, 16) != 0x2000000021F35EC8:
        raise RuntimeError("exact private selected character required")
    source = json.loads(args.source_receipt.read_text())
    if (source["source_digest"] != "40275164baa4ef509d7f5d3f5716e7903107b463ea1cb5cdd00274a3af01d41f"
            or source["binary_sha256"] != "e511146003e673f8f98043ae54180a5c5a95db34703b09edcaec4c8b6f4cf300"):
        raise RuntimeError("exact immutable private308 build required")
    sys.path.insert(0, str(args.tools.resolve(strict=True)))
    from analyze_story_sensors import sensor_records
    from decode_patrol312 import RecordDecoder
    decoder = RecordDecoder(args.native_elf)
    environment = json.loads((args.root / "runtime-env.json").read_text())
    observer = "/run/observers/actors/patrol-reference270"
    pythonpath = "/run/tools:" + observer
    environment["PYTHONPATH"] = pythonpath
    guest = ["docker", "exec"]
    for key, value in sorted(environment.items()):
        guest += ["-e", key + "=" + value]
    guest += [args.client]
    directory = args.host_observation
    directory.mkdir(exist_ok=True)
    names = ("native314.json", "binding314.json", "replay314.json", "proof314.json", "view314-draft.json")
    if any((directory / name).exists() for name in names):
        raise RuntimeError("fresh preparation output paths required")
    container = args.container_observation.rstrip("/")

    def observe(action, name):
        subprocess.run(guest + ["python3", observer + "/read_patrol307.py", action, "--tools", "/run/tools",
            "--pid", str(args.pid), "--start", str(args.start), "--guardian", str(args.guardian),
            "--character", args.character, "--binding", container + "/binding314.json", "--output", container + "/" + name],
            check=True, capture_output=True, timeout=12)
        return json.loads((directory / name).read_text())

    native = observe("prepare", "native314.json")
    binding = json.loads((directory / "binding314.json").read_text())
    subprocess.run(guest + ["python3", observer + "/replay_patrol311.py", "--tools", "/run/tools",
        "--sample", container + "/native314.json", "--binding", container + "/binding314.json",
        "--output", container + "/replay314.json"], check=True, capture_output=True, timeout=8)
    replay = json.loads((directory / "replay314.json").read_text())
    if replay.get("status") != "PASS":
        raise RuntimeError("actual ordered native substage replay failed")
    selected = []
    for row in json_lines(args.trace):
        if row.get("kind") != "bap_frame" or row.get("direction") != "server_to_client" or row.get("id") != 9:
            continue
        payload = bytes.fromhex(row["payload_hex"])
        if len(payload) < 17 or int.from_bytes(payload[9:13], "big") != 5:
            continue
        if len(payload) != 17 + int.from_bytes(payload[13:17], "big"):
            raise RuntimeError("incomplete original S05 envelope")
        state = sensor_records(payload[17:], include_payload=True)
        for record in state["records"]:
            if (record["key"], record["variant"], record["index"]) == ("639c0b08", 4, 1):
                selected.append(dict(conn=row["conn_index"], order=row["frame_order"], record=record,
                                     whole_envelope_hex=payload.hex(), body_sha256=hashlib.sha256(payload[17:]).hexdigest()))
    if len({row["conn"] for row in selected}) != 1:
        raise RuntimeError("one actual selected terminal activity connection required")
    last = max(selected, key=lambda row: row["order"])
    baseline = decoder.decode(last["record"])
    if baseline["generation"] != binding["generation"] or baseline["reference_native"] != [0x811C9DC5, 0, 32767]:
        raise RuntimeError("actual native/wire prepared baseline differs")
    with (args.trace.parent / f"connection-{last['conn']:03}.bap.jsonl").open() as stream:
        header = json.loads(stream.readline())
    if header.get("server") != "172.30.185.10:30001" or not header.get("client", "").startswith("172.30.185.20:"):
        raise RuntimeError("actual activity endpoint differs from full private scope")
    logs = subprocess.check_output(["docker", "logs", args.server], text=True, stderr=subprocess.STDOUT)
    sessions = re.findall(r"session_id=(activity-[\w-]+) role=activity remote=" + re.escape(header["client"]) + r"\b", logs)
    if len(set(sessions)) != 1:
        raise RuntimeError("one exact native/writer session join required")
    proof = dict(binding_file=str(directory / "binding314.json"), container_binding=container + "/binding314.json",
        environment_file=str(args.root / "runtime-env.json"), native_elf=str(args.native_elf), client_container=args.client,
        observer_directory=observer, observer_pythonpath=pythonpath, session_id=sessions[0], activity_connection=last["conn"],
        trace_path=str(args.trace), binary_sha256=source["binary_sha256"], source_digest=source["source_digest"],
        host_observation_directory=str(directory), container_observation_directory=container,
        actual_journal_replay=dict(path=str(directory / "replay314.json"), sha256=hashlib.sha256((directory / "replay314.json").read_bytes()).hexdigest(), **replay),
        baseline_native=baseline, baseline_original=last)
    request = dict(case_id="ACTORS-PATROL-REFERENCE-scope-" + str(args.pid), action="inspect", scope="activity",
        domain="object", catalog="patrol", registry=0x639C0B08, family=4, sensor_name="patrol_terminal_1._terminal",
        expected_session_id=sessions[0], deadline_unix_milli=int((time.time() + 5) * 1000))
    receipt = exchange(args.root, proof, request, directory)
    context = receipt["result"]
    state = context.get("states", {}).get("639c0b08:4:1", {})
    patrol = [row["patrol"] for row in state.get("Arguments", []) if row.get("patrol") is not None]
    if (context.get("session_id") != sessions[0] or context.get("character_key") != "2000000021f35ec8"
            or context.get("catalog") != "patrol" or context.get("current", {}).get("Index") != 56
            or context.get("current", {}).get("Ordinal") != 56 or state.get("Generation") != binding["generation"]
            or not state.get("Enabled") or state.get("Source") is not None or len(patrol) != 1
            or not patrol[0].get("Available") or patrol[0].get("Reference") is not None):
        raise RuntimeError("deployed selected scope/full terminal baseline differs")
    proof["deployment_full_scope_inspect"] = receipt
    (directory / "proof314.json").write_text(json.dumps(proof, indent=2) + "\n")
    image = directory / "view314-original.png"
    subprocess.run(guest + ["python3", "/run/tools/rpcs3ctl.py", "screenshot", container + "/" + image.name, "--full-screen"],
                   check=True, capture_output=True, timeout=5)
    after = observe("sample", "view314-after.json")
    view = dict(process=binding["process"], guardian=binding["guardian"], terminal_owner=binding["terminal_owner"],
        observed_unix=after["end_unix"], image=str(image), image_sha256=hashlib.sha256(image.read_bytes()).hexdigest(),
        position=after["living"]["actor"]["position"], angles=after["living"]["actor"]["angles"],
        before=native, after=after, get_mission_reviewed=False,
        review_limit="Draft only: owner must identify actual Get Mission prompt in the original. No UI conclusion from native cache or coordinates.")
    (directory / "view314-draft.json").write_text(json.dumps(view, indent=2) + "\n")


if __name__ == "__main__":
    main()
