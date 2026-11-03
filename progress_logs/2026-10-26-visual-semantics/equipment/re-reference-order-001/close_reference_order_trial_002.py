#!/usr/bin/env python3
"""Freeze original selected admission evidence and restore the owned order trial."""

import argparse
import hashlib
import json
import os
import shutil
import sqlite3
import subprocess
import sys
from pathlib import Path

from prepare_reference_order_trial_002 import BASELINE, CASE, PAIR, ROOT, SOURCE, SOURCE_SHA, sha, stopped, table_hashes, verify_pair


sys.path[:0] = [str(ROOT.parent / "shared/tools"),
               str(ROOT / "evidence/cases/eq-native-dye-channel-roster-001/audit-tools")]
from inspect_equip_trace import Reader, children
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient


Reader.u = Reader.uint
CLIENT = "d1-visual-semantics-equipment-20261026-client"
SERVER = "d1-visual-semantics-equipment-20261026-server"
ELF = Path("/home/nickgregory/d1c/rpcs3-config/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf")


def copy_new(source, destination):
    with destination.open("xb") as stream:
        stream.write(source.read_bytes())
    shutil.copystat(source, destination)


def inspect_selected(phase):
    folder = CASE / ("phase-" + phase)
    trace = folder / "decrypted_bap.frozen.jsonl"
    frames = [json.loads(line) for line in trace.read_text().splitlines()]
    if sha(ELF) != "81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c":
        raise RuntimeError("exact native ELF required")
    native = NativeSchemaReader(ElfImageClient(ELF, 0x10000))
    selected = []
    full = []
    publication_index = []
    for frame in frames:
        if frame.get("direction") != "server_to_client" or frame.get("id") != 123:
            continue
        for parent, parent_key, sequence, flags, token, key, body in children(bytes.fromhex(frame["payload_hex"])):
            index = {"frame_order": frame["frame_order"], "context": frame["context"],
                     "parent_type": parent, "parent_key": f"{parent_key:016x}", "sequence": sequence,
                     "flags": flags, "token": f"{token:08x}", "key": f"{key:016x}",
                     "body_bytes": len(body), "body_sha256": hashlib.sha256(body).hexdigest()}
            publication_index.append(index)
            if token != 0xEB4B8439 or key != 0x200000000EF35EC8 or not body:
                continue
            reader = Reader(body)
            fields = native.read(reader, 0x80801714)
            record = dict(index, body_hex=body.hex(), native_fields=fields, bits_consumed=reader.position)
            selected.append(record)
            if not fields[3]["present"]:
                continue
            reference = fields[3]["value"]
            if not reference[1]["present"]:
                continue
            entries = reference[1]["value"]
            pair = {}
            for runtime_key, (slot, kind, original, changed) in PAIR.items():
                entry = entries[slot][0]["value"]
                if not all(value["present"] for value in entry):
                    continue
                values = [value["value"] for value in entry]
                expected_order = changed if phase == "B" else original
                if values[:2] != [kind, int(runtime_key, 16)] or values[2:] != [0x80000001, 0x80000000 + expected_order, 0x80000000]:
                    raise RuntimeError("original native target tuple differs")
                pair[runtime_key] = {"slot": slot, "kind": kind, "meta0": 1, "item_order": expected_order, "meta2": 0}
            if reference[0]["present"] and reference[0]["value"] != 0x80000000 + 59:
                raise RuntimeError("original native header differs from 59")
            if len(pair) == 2 and all(fields[index]["present"] for index in (0, 1, 2, 5)):
                if len(entries) != 320 or not reference[0]["present"]:
                    raise RuntimeError("complete ordinary selected reference/header required")
                record["exact_pair"] = pair
                full.append(record)
    if not full:
        raise RuntimeError("no full ordinary selected admission with exact target references")
    canonical = json.dumps(full[0]["native_fields"][3], sort_keys=True)
    if any(json.dumps(row["native_fields"][3], sort_keys=True) != canonical for row in full[1:]):
        raise RuntimeError("reference state changed within one fresh phase")
    forbidden = [frame for frame in frames if frame.get("direction") == "client_to_server"
                 and frame.get("id") == 10 and frame.get("payload_hex", "")[:4] in ("0192", "0193", "0195", "0196", "0321", "0322")]
    if forbidden:
        raise RuntimeError("equip/use/transfer/talent action occurred during read-only order block")
    return {"full_admissions": full, "all_selected_publications": selected,
            "all_resource_children": publication_index, "forbidden_native_actions": [],
            "trace_sha256": sha(trace), "trace_bytes": trace.stat().st_size,
            "native_reference_subtree_sha256": hashlib.sha256(canonical.encode()).hexdigest()}


def close(phase, observation_path):
    out = CASE / ("phase-" + phase)
    if (out / "closure.json").exists() or (out / "server.closed.sqlite").exists():
        raise RuntimeError("close destination exists; inspect before retry")
    observation = json.loads(observation_path.read_text())
    if observation["phase"] != phase or not isinstance(observation["qualified_pair_readable"], bool):
        raise RuntimeError("explicit supervisor visual observation required")
    images = []
    for relative in observation["original_images"]:
        path = ROOT / "evidence" / relative
        if path.suffix != ".png" or not path.is_file():
            raise RuntimeError("original PNG observation required")
        images.append({"path": relative, "sha256": sha(path), "bytes": path.stat().st_size})
    if len(images) < 3:
        raise RuntimeError("grid and both target tooltips must be preserved")
    status = subprocess.check_output(["docker", "exec", "-e", "XDG_CONFIG_HOME=/run/client", "-e", "DISPLAY=:99",
                                      CLIENT, "python3", "/run/tools/rpcs3ctl.py", "status"])
    identity = json.loads(status)
    if identity.get("pine", {}).get("id") != "NPUB31202" or identity["pine"].get("uuid") != "PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a":
        raise RuntimeError("owned native identity differs")
    (out / "pre-stop-status.json").write_bytes(status)
    stop = subprocess.check_output(["docker", "exec", "-e", "XDG_CONFIG_HOME=/run/client", "-e", "DISPLAY=:99",
                                    CLIENT, "python3", "/run/tools/rpcs3ctl.py", "stop"])
    subprocess.run(["docker", "stop", SERVER, CLIENT], check=True)
    states = stopped()
    (out / "stop-tool-receipt.txt").write_bytes(stop)
    with (out / "server.closed.log").open("xb") as stream:
        subprocess.run(["docker", "logs", "--since", states[SERVER]["StartedAt"], SERVER],
                       stdout=stream, stderr=subprocess.STDOUT, check=True)
    copy_new(out / "traces/decrypted_bap.jsonl", out / "decrypted_bap.frozen.jsonl")
    (out / "decrypted_bap.frozen.jsonl").chmod(0o444)
    copy_new(ROOT / "client/rpcs3/RPCS3.log", out / "RPCS3.closed.log")
    copy_new(ROOT / "client/rpcs3/config.yml", out / "trial-config.closed.yml")
    setup = json.loads((CASE / "setup-receipt.json").read_text())
    database = sqlite3.connect("file:" + str(out / "server.sqlite") + "?mode=ro", uri=True)
    backup = sqlite3.connect(out / "server.closed.sqlite")
    database.backup(backup)
    verify_pair(backup, phase)
    if backup.execute("PRAGMA integrity_check").fetchone() != ("ok",) or backup.execute("PRAGMA foreign_key_check").fetchall():
        raise RuntimeError("closed DB integrity/FK check failed")
    hashes = table_hashes(backup)
    backup.close()
    database.close()
    (out / "server.closed.sqlite").chmod(0o600)
    expected = setup["phases"][phase]["table_hashes"]
    changed = [name for name in hashes if hashes[name] != expected[name]]
    nonlifecycle = set(changed) - {"activity_sessions", "login_sessions", "login_session_keys", "resource_sequences"}
    account_timestamp_changes = []
    if "accounts" in nonlifecycle:
        original = sqlite3.connect("file:" + str(SOURCE) + "?mode=ro&immutable=1", uri=True)
        actual = sqlite3.connect("file:" + str(out / "server.closed.sqlite") + "?mode=ro&immutable=1", uri=True)
        original.row_factory = actual.row_factory = sqlite3.Row
        before = [dict(row) for row in original.execute("SELECT * FROM accounts ORDER BY id")]
        after = [dict(row) for row in actual.execute("SELECT * FROM accounts ORDER BY id")]
        original.close()
        actual.close()
        if len(before) == len(after):
            differences = [{"account_id": old["id"], "column": column,
                            "before": old[column], "after": new[column]}
                           for old, new in zip(before, after) for column in old if old[column] != new[column]]
            if all(row["account_id"] == "local-account" and row["column"] == "updated_at" for row in differences):
                account_timestamp_changes = differences
                nonlifecycle.remove("accounts")
    (out / "closed-table-hashes.json").write_text(json.dumps({"prepared": expected, "closed": hashes, "changed_tables": changed}, indent=2) + "\n")
    evidence = inspect_selected(phase)
    lines = (out / "RPCS3.closed.log").read_text(errors="replace").splitlines()
    config = [line for line in lines if any(text in line for text in ("PPU Decoder:", "SPU Decoder:", "Renderer:", "Backend: Null", "Renderer initialized on device"))]
    evidence.update({"phase": phase, "configuration_lines": config})
    (out / "native-evidence.json").write_text(json.dumps(evidence, indent=2) + "\n")
    record = {"phase": phase, "native_reference_qualified": not nonlifecycle,
              "qualified_pair_readable": observation["qualified_pair_readable"],
              "visual_observation": observation, "original_images": images,
              "changed_tables_from_prepared": changed, "all_nonlifecycle_tables_held": not (set(changed) - {"activity_sessions", "login_sessions", "login_session_keys", "resource_sequences"}),
              "all_nonlifecycle_semantic_fields_held": not nonlifecycle, "account_updated_at_only_changes": account_timestamp_changes,
              "full_admission_frames": [row["frame_order"] for row in evidence["full_admissions"]],
              "native_reference_subtree_sha256": evidence["native_reference_subtree_sha256"],
              "trace_sha256": evidence["trace_sha256"], "trace_bytes": evidence["trace_bytes"],
              "containers_stopped": states, "no_automatic_visual_promotion": True}
    (out / "closure.json").write_text(json.dumps(record, indent=2) + "\n")
    print(json.dumps({key: value for key, value in record.items() if key != "containers_stopped"}, indent=2))


def restore():
    states = stopped()
    setup = json.loads((CASE / "setup-receipt.json").read_text())
    if (CASE / "restoration-receipt.json").exists():
        raise RuntimeError("restoration already recorded")
    active = [phase for phase in ("A", "B", "A2") if (CASE / ("phase-" + phase) / "activation-receipt.json").exists()]
    if not active or not (CASE / ("phase-" + active[-1]) / "closure.json").exists():
        raise RuntimeError("last active phase must be closed")
    if sha(ROOT / "client/rpcs3/config.yml") != setup["trial_config_sha256"] or sha(ROOT / "start-server.sh") != setup["phases"][active[-1]]["launcher_sha256"]:
        raise RuntimeError("held trial configuration/launcher differs")
    for relative, saved, mode in (("client/rpcs3/config.yml", "original-config.yml", 0o644),
                                  ("start-server.sh", "original-start-server.sh", 0o755)):
        target = ROOT / relative
        if sha(CASE / saved) != BASELINE[relative]:
            raise RuntimeError("exact restoration source differs")
        temporary = target.with_name(target.name + ".restore-order002.tmp")
        with temporary.open("xb") as stream:
            stream.write((CASE / saved).read_bytes())
        temporary.chmod(mode)
        temporary.replace(target)
    restored = {relative: sha(ROOT / relative) for relative in BASELINE}
    if restored != BASELINE or sha(SOURCE) != SOURCE_SHA:
        raise RuntimeError("exact baseline/source restoration differs")
    record = {"status": "Owned containers stopped; exact original DB/config/launchers/expired request held or restored.",
              "last_phase": active[-1], "containers": states, "restored_hashes": restored,
              "immutable_source_sha256": sha(SOURCE), "no_private_server_hook_or_request": True}
    (CASE / "restoration-receipt.json").write_text(json.dumps(record, indent=2) + "\n")
    print(json.dumps(record, indent=2))


if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    parser.add_argument("action", choices=("close", "restore"))
    parser.add_argument("--phase", choices=("A", "B", "A2"))
    parser.add_argument("--observation", type=Path)
    args = parser.parse_args()
    if args.action == "restore":
        restore()
    elif args.phase and args.observation:
        close(args.phase, args.observation)
    else:
        parser.error("close requires phase and original visual observation")
