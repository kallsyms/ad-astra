"""Capture exact live source hashes or publish one guarded private selector."""

import argparse
import hashlib
import json
from pathlib import Path
import re
import sqlite3
import time

from inspect_equip_trace import Reader, children
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient


ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/equipment")
CASE = ROOT / "evidence/cases/eq-selected-grenade-001/trial-001"
ACTIVE = CASE.parent / "request.json"
JOURNAL = CASE.parent / "probe-receipts.jsonl"
ELF = Path("/home/nickgregory/d1c/rpcs3-config/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.ca.elf")


def sha(data):
    return hashlib.sha256(data).hexdigest()


def write_new(path, value):
    with path.open("x") as file:
        json.dump(value, file, indent=2)
        file.write("\n")


def capture():
    if (CASE / "source-hashes.json").exists():
        raise RuntimeError("source capture already exists")
    connection = sqlite3.connect("file:" + str(CASE / "server.sqlite") + "?mode=ro", uri=True)
    keys = ["id", "owner_account_id", "character_id", "runtime_key_hex", "public_hash",
            "raw_bap_kind", "name", "bucket", "container", "power_level", "stack_count",
            "locked", "created_at", "updated_at"]
    row = connection.execute("SELECT " + ",".join(keys) + " FROM items WHERE runtime_key_hex='60000019d42416a9'").fetchone()
    if row is None:
        raise RuntimeError("owned item is absent")
    item = dict(zip(keys, row))
    item["character_id"] = item["character_id"] or ""
    item["locked"] = bool(item["locked"])
    visual = connection.execute("SELECT state_json FROM item_visual_state WHERE item_id=?", (item["id"],)).fetchone()
    dyes = json.loads(visual[0]) if visual else []
    if dyes:
        item = {"dyes": [{"channel": dye["channel"], "color": dye["color"]} for dye in dyes], **item}
    raw = connection.execute("SELECT state_json FROM item_talent_state WHERE item_id=?", (item["id"],)).fetchone()[0]
    parsed = json.loads(raw)
    order = ["itemLevel", "requiredLevel", "qualityLevel", "grid", "progression", "xp", "nodes", "rolls", "abilities"]
    talents = {key: parsed[key] for key in order}
    if item["owner_account_id"] != "local-account" or item["character_id"] != "titan-light8" or \
            item["bucket"] != "subclass" or item["container"] != "equipped" or item["raw_bap_kind"] != 0x82C6 or \
            talents["grid"] != 132 or talents["xp"] != [31000, 0, 0] or \
            talents["abilities"][0] != [15, 0, 0] or talents["nodes"][15:17] != [1, 1]:
        raise RuntimeError("exact current prepared source differs")
    connection.close()
    if sha(ELF.read_bytes()) != "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8":
        raise RuntimeError("wrong pristine ELF")
    Reader.u = Reader.uint
    native = NativeSchemaReader(ElfImageClient(ELF, 0x10000))
    trace = CASE / "traces/decrypted_bap.jsonl"
    data = trace.read_bytes()
    data = data[:data.rfind(b"\n") + 1]
    found = {}
    for line in data.splitlines():
        frame = json.loads(line)
        if frame.get("direction") != "server_to_client" or frame.get("id") != 123:
            continue
        for parent_type, parent_key, sequence, flags, token, key, body in children(bytes.fromhex(frame["payload_hex"])):
            family = None
            if token == 0x0EB6AC38 and key == 0x60000019D42416A9 and len(body) == 155:
                family, schema = "item", 0x80801732
            elif token == 0x30D274D2 and key == 0x200000000EF35EC8 and len(body) >= 1500:
                family, schema = "world", 0x808017FD
            if family is None:
                continue
            reader = Reader(body)
            fields = native.read(reader, schema)
            if not fields[0]["present"] or fields[0]["value"] != key:
                continue
            if family == "item":
                selected = fields[4]["value"][1]["value"][0][0]["value"][0]["value"][0][0]["value"]
                if selected != 143:
                    raise RuntimeError("original item does not select native node15")
            else:
                patterns = [entry[0]["value"][0]["value"] - 128 for entry in fields[3]["value"][4]["value"]]
                if patterns != [32, -1, 7, 9, 13]:
                    raise RuntimeError("ordinary full World patterns differ")
            padding = len(body) * 8 - reader.position
            if not 0 <= padding < 8 or reader.uint(padding) != 0:
                raise RuntimeError("original native body is incomplete")
            found[family] = {"body": body, "record": {"frame_order": frame["frame_order"],
                "frame_ts": frame["frame_ts"], "context": frame["context"],
                "parent_type": parent_type, "parent_key": f"{parent_key:016x}",
                "sequence": sequence, "token": f"{token:08x}", "key": f"{key:016x}",
                "body_bytes": len(body), "body_sha256": sha(body),
                "native_bits": len(body) * 8 - padding}}
    if set(found) != {"item", "world"}:
        raise RuntimeError("complete original item/World admission is not yet qualified")
    for family, value in found.items():
        with (CASE / ("source-" + family + ".body.bin")).open("xb") as file:
            file.write(value["body"])
    result = {"parameters": {
        "expected_item_sha256": sha(json.dumps(item, separators=(",", ":"), ensure_ascii=False).encode()),
        "expected_talent_sha256": sha(json.dumps(talents, separators=(",", ":")).encode()),
        "expected_source_world_body_sha256": found["world"]["record"]["body_sha256"]},
        "originals": {name: value["record"] for name, value in found.items()},
        "item": item, "talents": talents,
        "method": "Read-only live owned DB plus complete original native admission bodies, pristine schema; no private request or native write."}
    write_new(CASE / "source-hashes.json", result)
    print(json.dumps(result["parameters"], indent=2))


def publish(args):
    if not re.fullmatch(r"[A-Za-z0-9_-]{1,90}", args.case_id) or not args.session.startswith("main-"):
        raise RuntimeError("exact bounded case and main session required")
    source = json.loads((CASE / "source-hashes.json").read_text())
    body_sha = args.expected_sha or source["originals"][args.field]["body_sha256"]
    if len(bytes.fromhex(body_sha)) != 32:
        raise RuntimeError("exact expected body hash required")
    request = {"scope": "main", "domain": "equipment_selected_grenade", "action": "publish",
               "case_id": args.case_id, "expected_session_id": args.session,
               "baseline_id": "selected-grenade-one", "parameters": source["parameters"],
               "field": "/Talents/Abilities/0/0" if args.field == "item" else "/World/Build/AbilityPatterns/0",
               "value": {"expected_last_published_selector": args.previous, "next_selector": args.next,
                         "expected_last_published_body_sha256": body_sha},
               "deadline_unix_milli": int(time.time() * 1000) + 15000}
    before = JOURNAL.stat().st_size if JOURNAL.exists() else 0
    write_new(CASE / (args.case_id + "-request.json"), request)
    temporary = ACTIVE.with_name("request.json.grenade-tmp")
    write_new(temporary, request)
    temporary.replace(ACTIVE)
    deadline = time.monotonic() + 18
    while time.monotonic() < deadline:
        if JOURNAL.exists():
            with JOURNAL.open() as file:
                file.seek(before)
                for line in file:
                    receipt = json.loads(line)
                    if receipt.get("case_id") != args.case_id or receipt.get("status") == "planned":
                        continue
                    write_new(CASE / (args.case_id + "-receipt.json"), receipt)
                    print(json.dumps(receipt, indent=2))
                    if receipt.get("status") != "written" or not receipt.get("result", {}).get("whole_resource_write_completed"):
                        raise RuntimeError("private whole publication refused or uncertain; inspect before any dependent input")
                    return
        time.sleep(0.1)
    raise RuntimeError("no terminal receipt; no mutation retry or dependent input")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    sub = parser.add_subparsers(dest="action", required=True)
    sub.add_parser("capture")
    command = sub.add_parser("publish")
    command.add_argument("--case-id", required=True)
    command.add_argument("--session", required=True)
    command.add_argument("--field", choices=("item", "world"), required=True)
    command.add_argument("--previous", type=int, required=True)
    command.add_argument("--next", type=int, required=True)
    command.add_argument("--expected-sha")
    args = parser.parse_args()
    capture() if args.action == "capture" else publish(args)
