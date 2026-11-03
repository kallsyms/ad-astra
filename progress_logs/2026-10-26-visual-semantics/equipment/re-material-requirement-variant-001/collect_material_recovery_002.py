#!/usr/bin/env python3
"""Independently decode the closed original material-selector publications."""

import hashlib
import json
import sys
from datetime import datetime, timezone
from pathlib import Path


ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/equipment")
CASE = ROOT / "evidence/cases/eq-material-input-recovery-002"
TOOLS = ROOT.parent / "shared/tools"
sys.path[:0] = [str(TOOLS), str(CASE / "audit-tools")]
from collect_scalar_case import differences
from inspect_equip_trace import Reader, children, decode
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient


ELF = Path("/home/nickgregory/d1c/rpcs3-config/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf")
SCHEMA = ROOT / "material-requirement-source/internal/bapwire/schema.json"
ITEM = 0x60000019D457B339
Reader.u = Reader.uint


def digest(data):
    return hashlib.sha256(data).hexdigest()


def main():
    trace = CASE / "decrypted_bap.frozen.jsonl"
    data = trace.read_bytes()
    frames = [json.loads(line) for line in data.splitlines()]
    elf = ElfImageClient(ELF, 0x10000)
    if digest(elf.data) != "81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c":
        raise RuntimeError("exact ELF required")
    native = NativeSchemaReader(elf)
    schema = json.loads(SCHEMA.read_text())
    target = []
    resources = []
    for frame in frames:
        if frame.get("direction") != "server_to_client" or frame.get("id") != 123:
            continue
        for parent_type, parent_key, sequence, flags, token, key, body in children(bytes.fromhex(frame["payload_hex"])):
            record = {key: frame[key] for key in ("frame_order", "frame_ts", "context", "conn_index")}
            record.update(parent_type=parent_type, parent_key=f"{parent_key:016x}", sequence=sequence,
                          flags=flags, token=f"{token:08x}", key=f"{key:016x}",
                          body_bytes=len(body), body_sha256=digest(body))
            resources.append(record)
            if token == 0x0EB6AC38 and key == ITEM and body:
                static_reader = Reader(body)
                native_reader = Reader(body)
                record = dict(record, body_hex=body.hex(),
                              encoded_fields=decode(static_reader, schema, 0x80801732),
                              independent_native_fields=native.read(native_reader, 0x80801732))
                record.update(static_bits_consumed=static_reader.position,
                              native_bits_consumed=native_reader.position)
                if static_reader.position != native_reader.position:
                    raise RuntimeError("independent readers disagree on consumed length")
                target.append(record)
    receipts = [json.loads((CASE / f"eq-mat-{label}-002-receipt.json").read_text()) for label in ("A", "B", "A2")]
    publications = []
    shots = []
    for receipt, label, folder, observed in zip(receipts, ("A", "B", "A2"),
            ("904-material-A-cost-refresh", "906-material-B-cost-refresh", "908-material-A2-cost-refresh"),
            ("Spinmetal", "Relic Iron", "Spinmetal")):
        result = receipt["result"]
        matches = [record for record in target if record["context"] == result["application_context"]
                   and record["sequence"] == result["resource_sequence"]
                   and record["body_sha256"] == result["after_body_sha256"]]
        if len(matches) != 1 or matches[0]["conn_index"] != 0:
            raise RuntimeError("one exact native original per successful receipt required")
        record = matches[0]
        if record["parent_type"] != 4 or record["parent_key"] != "4000000007bad13f":
            raise RuntimeError("actual account-parent binding differs")
        publications.append(dict(record, label=label, case_id=receipt["case_id"]))
        shot = ROOT / "evidence/client" / folder / "002-wait.png"
        timestamp = shot.stat().st_mtime
        previous = [item for item in target if item["frame_ts"] <= timestamp]
        if previous[-1]["frame_order"] != record["frame_order"]:
            raise RuntimeError("target runtime was overwritten before the comparison image")
        shots.append({"label": label, "path": "client/" + folder + "/002-wait.png",
                      "sha256": digest(shot.read_bytes()), "bytes": shot.stat().st_size,
                      "mtime_epoch": timestamp,
                      "mtime_utc": datetime.fromtimestamp(timestamp, timezone.utc).isoformat(),
                      "latest_target_frame": record["frame_order"],
                      "observed_upgrade_title": "UPGRADE DAMAGE",
                      "observed_common_costs": {"Glimmer": "50/750", "Weapon Parts": "3/16"},
                      "observed_selected_cost": {observed: "0/8"}})
    comparisons = []
    for left, right in zip(publications, publications[1:]):
        a, b = bytes.fromhex(left["body_hex"]), bytes.fromhex(right["body_hex"])
        changes = differences(left["encoded_fields"], right["encoded_fields"])
        if changes != [{"path": "/4/5", "before": left["encoded_fields"][4][5], "after": right["encoded_fields"][4][5]}]:
            raise RuntimeError("static encoded delta is not solely MaterialVariant")
        independent_changes = differences(left["independent_native_fields"], right["independent_native_fields"])
        if len(independent_changes) != 1:
            raise RuntimeError("independent ELF reader found additional semantic changes")
        bits = [i for i in range(len(a) * 8) if ((a[i // 8] ^ b[i // 8]) >> (7 - i % 8)) & 1]
        comparisons.append({"before_frame": left["frame_order"], "after_frame": right["frame_order"],
                            "encoded_changes": changes, "independent_native_changes": independent_changes,
                            "changed_body_bits": bits})
    if [record["encoded_fields"][4][5] for record in publications] != [0, 1, 0]:
        raise RuntimeError("actual published values differ")
    if publications[0]["body_hex"] != publications[2]["body_hex"]:
        raise RuntimeError("full A2 body does not restore")
    snapshots = [json.loads((CASE / (label + "-db-state.json")).read_text()) for label in ("pre-A", "A", "B", "A2")]
    database = []
    for label, state in zip(("A", "B", "A2"), snapshots[1:]):
        changed = [name for name, value in state["table_hashes"].items()
                   if snapshots[0]["table_hashes"][name] != value]
        if not set(changed) <= {"activity_sessions", "resource_sequences"}:
            raise RuntimeError("unexpected measured database changes")
        if state["owned_talent_json"] != snapshots[0]["owned_talent_json"]:
            raise RuntimeError("owned talents changed during measurement")
        database.append({"label": label, "changed_tables_from_pre_A": changed,
                         "owned_talents_exactly_held": True, "all_other_tables_exactly_held": True})
    first, last = publications[0]["frame_ts"], shots[-1]["mtime_epoch"]
    methods = []
    for frame in frames:
        if (frame.get("direction") != "client_to_server" or frame.get("id") != 10
                or not first <= frame.get("frame_ts", -1) <= last):
            continue
        payload = bytes.fromhex(frame["payload_hex"])
        if payload[:2] != b"\x02\xbe":
            raise RuntimeError("unexpected native method beyond the ordinary 02be profile telemetry")
        methods.append({key: frame[key] for key in ("frame_order", "frame_ts", "context", "id")}
                      | {"method_hex": payload[:2].hex(), "bytes": len(payload),
                         "payload_sha256": digest(payload)})
    measured_resources = [record for record in resources if first <= record["frame_ts"] <= last]
    if [record["frame_order"] for record in measured_resources] != [record["frame_order"] for record in publications]:
        raise RuntimeError("unexpected resource child in measured block")
    record = {
        "method": "Original native full bodies decoded independently from the exact ELF descriptors and the frozen server schema; receipt contexts and resource sequences are joined to actual trace frames.",
        "semantic_case": "equipment.native.talent.material_requirement_variant",
        "source_ids": ["sym_6fdf5d82988e1dbe753e514b"],
        "trace": {"path": trace.name, "bytes": len(data), "sha256": digest(data)},
        "elf_sha256": digest(elf.data), "server_schema_sha256": digest(SCHEMA.read_bytes()),
        "runtime_publications": publications, "comparisons": comparisons,
        "full_A2_equals_A": True,
        "all_target_runtime_publications": [{key: value for key, value in item.items()
                                              if key not in ("body_hex", "encoded_fields", "independent_native_fields")}
                                             for item in target],
        "measured_resource_children": measured_resources,
        "measured_native_method_requests": methods,
        "database_checks": database, "screenshots": shots,
        "limits": "Only the installed node 3 upgrade-material cost selector is qualified. No purchase, item/talent database mutation, cosmetic material, all-grid/all-value, randomization or persistence-policy claim. XP[0] 12138 is a disclosed pre-baseline prerequisite fixture. Overlay readback is not a guest-button-edge trace.",
        "reader_sources": {str(path.relative_to(ROOT.parent)): digest(path.read_bytes()) for path in (
            TOOLS / "offline_schema_record.py", TOOLS / "resolve_bap7b_descriptors.py",
            TOOLS / "decode_bap_schema_bits.py", CASE / "audit-tools/inspect_equip_trace.py",
            CASE / "audit-tools/collect_scalar_case.py")},
    }
    with (CASE / "material-variant-evidence.json").open("x") as stream:
        stream.write(json.dumps(record, indent=2) + "\n")
    print(json.dumps({"frames": [item["frame_order"] for item in publications],
                      "comparisons": comparisons, "database": database,
                      "full_A2_equals_A": True, "target_frames": [item["frame_order"] for item in target],
                      "trace": record["trace"]}, indent=2))


if __name__ == "__main__":
    main()
