#!/usr/bin/env python3
"""Close approved native Channel phases and restore the exact owned baseline."""

import argparse
import hashlib
import json
import os
import shutil
import sqlite3
import struct
import subprocess
from pathlib import Path

from prepare_native_channel_trial_002 import (
    BASELINE, CASE, DISABLED, JOURNAL, REQUEST, ROOT, stopped, table_hashes,
)


CLIENT = "d1-visual-semantics-equipment-20261026-client"
SERVER = "d1-visual-semantics-equipment-20261026-server"
EXPECTED = {
    "A": "55eee2a71b428392a5a1aad3b0183e0a20e3ea77fe1f60b829cde05a8c6effaf",
    "B": "bff44c4fccdba800e20ea640c9e5b6e88b56858775cc562337736d5cffc9b41c",
    "A2": "55eee2a71b428392a5a1aad3b0183e0a20e3ea77fe1f60b829cde05a8c6effaf",
}


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def copy_new(source, target):
    with target.open("xb") as stream:
        stream.write(source.read_bytes())
    shutil.copystat(source, target)


def roster(payload):
    value = int.from_bytes(payload, "big")
    position = 0

    def u(width):
        nonlocal position
        result = (value >> (len(payload)*8-position-width)) & ((1 << width)-1)
        position += width
        return result

    if u(16) != 200 or u(16) != 0x00ce or u(5) != 3:
        raise RuntimeError("actual successful native roster response required")
    count = u(16)
    raw = bytes(u(8) for _ in range(count))
    if u(3) != 0:
        raise RuntimeError("nonzero native roster padding")
    offset = 4
    rows = []
    for _ in range(struct.unpack_from(">I", raw)[0]):
        parent, parent_key, sequence, flags, count = struct.unpack_from(">IQIBI", raw, offset)
        offset += 21
        for _ in range(count):
            token, key, length = struct.unpack_from(">IQI", raw, offset)
            offset += 16
            body = raw[offset:offset+length]
            offset += length
            rows.append({"parent_type": parent, "parent_key": f"{parent_key:016x}",
                         "sequence": sequence, "flags": flags, "token": f"{token:08x}",
                         "key": f"{key:016x}", "body_bytes": len(body),
                         "body_sha256": hashlib.sha256(body).hexdigest(), "body_hex": body.hex()})
    if offset != len(raw):
        raise RuntimeError("unconsumed native resource bytes")
    return rows


def close_phase(phase, observation, image):
    out = CASE / ("phase-" + phase)
    if (out / "closure.json").exists() or (out / "server.closed.sqlite").exists():
        raise RuntimeError("phase close destination exists; inspect before retry")
    request = json.loads(REQUEST.read_text())
    if request["phase"] != phase or request["case_id"] != "eq-native-dye-channel-002-" + phase.lower():
        raise RuntimeError("exact active phase request differs")
    original = ROOT / "evidence" / image
    if not original.is_file() or original.suffix != ".png":
        raise RuntimeError("observed original PNG required")
    status = subprocess.check_output([
        "docker", "exec", "-e", "XDG_CONFIG_HOME=/run/client", "-e", "DISPLAY=:99", CLIENT,
        "python3", "/run/tools/rpcs3ctl.py", "status"])
    state = json.loads(status)
    if state.get("pine", {}).get("id") != "NPUB31202" or state["pine"].get("uuid") != "PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a":
        raise RuntimeError("owned native game identity is unqualified")
    (out / "pre-stop-status.json").write_bytes(status)
    stop = subprocess.check_output([
        "docker", "exec", "-e", "XDG_CONFIG_HOME=/run/client", "-e", "DISPLAY=:99", CLIENT,
        "python3", "/run/tools/rpcs3ctl.py", "stop"])
    subprocess.run(["docker", "stop", SERVER, CLIENT], check=True)
    states = stopped()
    (out / "stop-tool-receipt.txt").write_bytes(stop)
    with (out / "server.closed.log").open("xb") as stream:
        subprocess.run(["docker", "logs", "--since", states[SERVER]["StartedAt"], SERVER],
                       stdout=stream, stderr=subprocess.STDOUT, check=True)
    copy_new(out / "traces/decrypted_bap.jsonl", out / "decrypted_bap.frozen.jsonl")
    os.chmod(out / "decrypted_bap.frozen.jsonl", 0o444)
    copy_new(ROOT / "client/rpcs3/RPCS3.log", out / "RPCS3.closed.log")
    copy_new(ROOT / "client/rpcs3/config.yml", out / "trial-config.closed.yml")
    copy_new(JOURNAL, out / "fixture-journal.closed-prefix.jsonl")
    setup = json.loads((CASE / "setup-receipt.json").read_text())
    connection = sqlite3.connect("file:" + str(out / "server.sqlite") + "?mode=ro", uri=True)
    backup = sqlite3.connect(out / "server.closed.sqlite")
    connection.backup(backup)
    if backup.execute("PRAGMA integrity_check").fetchone()[0] != "ok":
        raise RuntimeError("closed DB integrity failed")
    actual = table_hashes(backup)
    backup.close()
    connection.close()
    os.chmod(out / "server.closed.sqlite", 0o600)
    changed = [name for name, value in actual.items() if setup["source_table_hashes"][name] != value]
    (out / "closed-table-hashes.json").write_text(json.dumps({
        "source_table_hashes": setup["source_table_hashes"], "closed_table_hashes": actual,
        "changed_tables_from_source": changed}, indent=2)+"\n")
    frames = [json.loads(line) for line in (out / "decrypted_bap.frozen.jsonl").read_text().splitlines()]
    responses = [f for f in frames if f.get("direction") == "server_to_client" and f.get("id") == 11
                 and f.get("payload_hex", "").startswith("00c800ce")]
    if len(responses) != 1:
        raise RuntimeError("exactly one original native roster response required")
    response = responses[0]
    children = roster(bytes.fromhex(response["payload_hex"]))
    card = next(row for row in children if row["token"] == "7d473c17" and row["key"] == "200000000ef35ec8")
    if card["body_sha256"] != EXPECTED[phase] or card["body_bytes"] != 950:
        raise RuntimeError("actual native phase card differs from the independent oracle")
    journal = [json.loads(line) for line in JOURNAL.read_text().splitlines()]
    own = [row for row in journal if row.get("case_id") == request["case_id"]]
    if len(own) != 2 or [row["status"] for row in own] != ["planned", "written"]:
        raise RuntimeError("one planned and acknowledged response required")
    if own[-1]["response_context"] != response["context"] or own[-1]["returned_card_sha256"] != card["body_sha256"]:
        raise RuntimeError("actual trace and writer acknowledgement differ")
    if own[-1]["item_database_commit"] or not own[-1]["whole_response_write_completed"]:
        raise RuntimeError("unexpected commit/write receipt")
    nonlifecycle = set(changed) - {"activity_sessions", "login_sessions", "login_session_keys", "resource_sequences"}
    record = {
        "phase": phase, "native_response_qualified": not nonlifecycle,
        "qualified_white_upper_plate": observation == "white",
        "observed_upper_plate": observation, "original_image": image,
        "original_image_sha256": sha(original), "observed_by_supervisor": True,
        "frame_order": response["frame_order"], "conn_index": response["conn_index"],
        "response_context": response["context"], "session_id": own[-1]["session_id"],
        "body_sha256": card["body_sha256"], "children": children,
        "trace_sha256": sha(out / "decrypted_bap.frozen.jsonl"),
        "trace_bytes": (out / "decrypted_bap.frozen.jsonl").stat().st_size,
        "changed_tables_from_source": changed, "all_nonlifecycle_tables_held": not nonlifecycle,
        "containers_stopped": states,
        "limit": "Original image observation and exact native response are distinct from writer acknowledgement. Full independent ELF field comparison follows after the block; no role or region effect is assigned from the schema alone.",
    }
    (out / "closure.json").write_text(json.dumps(record, indent=2)+"\n")
    print(json.dumps({key: value for key, value in record.items() if key not in ("children", "containers_stopped")}, indent=2))


def restore():
    states = stopped()
    setup = json.loads((CASE / "setup-receipt.json").read_text())
    if (CASE / "restoration-receipt.json").exists():
        raise RuntimeError("restoration already recorded")
    request = json.loads(REQUEST.read_text())
    phase = request["phase"]
    if phase not in EXPECTED or not (CASE / ("phase-" + phase) / "closure.json").is_file():
        raise RuntimeError("last active phase must be sealed before restoration")
    config = ROOT / "client/rpcs3/config.yml"
    launcher = ROOT / "start-server.sh"
    if sha(config) != setup["trial_config_sha256"] or sha(launcher) != setup["phases"][phase]["launcher_sha256"]:
        raise RuntimeError("trial config/launcher differs before restoration")
    old_request = ROOT / "server/visual-probe/equipment-lock-request.json"
    if old_request.exists() or sha(DISABLED) != BASELINE["server/visual-probe/equipment-lock-request.json"]:
        raise RuntimeError("original disabled request differs")
    for source_name, expected in (("original-config.yml", BASELINE["client/rpcs3/config.yml"]),
                                  ("original-start-server.sh", BASELINE["start-server.sh"])):
        if sha(CASE / source_name) != expected:
            raise RuntimeError("original restoration source differs")
    for name in ("private-request.closed.json", "private-journal.closed.jsonl"):
        if (CASE / name).exists():
            raise RuntimeError("private seal destination exists")
    for target in (config, launcher):
        if target.with_name(target.name + ".restore-channel-002.tmp").exists():
            raise RuntimeError("restoration temporary path exists")
    copy_new(REQUEST, CASE / "private-request.closed.json")
    copy_new(JOURNAL, CASE / "private-journal.closed.jsonl")
    REQUEST.unlink()
    JOURNAL.unlink()
    DISABLED.rename(old_request)
    for source_name, target, mode in (("original-config.yml", config, 0o644),
                                      ("original-start-server.sh", launcher, 0o755)):
        temporary = target.with_name(target.name + ".restore-channel-002.tmp")
        copy_new(CASE / source_name, temporary)
        os.chmod(temporary, mode)
        temporary.replace(target)
    restored = {relative: sha(ROOT / relative) for relative in BASELINE}
    if restored != BASELINE:
        raise RuntimeError("exact original restoration hash differs")
    record = {"status": "Owned containers stopped; original DB/config/launchers/expired request restored exactly.",
              "containers": states, "last_phase": phase, "restored_hashes": restored,
              "candidate_request_and_journal_removed_after_sealing": not REQUEST.exists() and not JOURNAL.exists()}
    (CASE / "restoration-receipt.json").write_text(json.dumps(record, indent=2)+"\n")
    print(json.dumps(record, indent=2))


if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    parser.add_argument("action", choices=("close", "restore"))
    parser.add_argument("--phase", choices=("A", "B", "A2"))
    parser.add_argument("--observed-upper-plate", choices=("white", "dark", "inconclusive"))
    parser.add_argument("--image", help="Original PNG path relative to the owned evidence directory.")
    args = parser.parse_args()
    if args.action == "restore":
        restore()
    elif args.phase and args.observed_upper_plate and args.image:
        close_phase(args.phase, args.observed_upper_plate, args.image)
    else:
        parser.error("close requires --phase, --observed-upper-plate and --image")
