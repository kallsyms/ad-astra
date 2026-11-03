#!/usr/bin/env python3
"""Freeze an owned native equip observation; no serving state is changed."""
import argparse
import contextlib
import hashlib
import io
import json
import shutil
import sqlite3
import sys
from pathlib import Path


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--character-key", required=True)
    parser.add_argument("--item-key", required=True)
    parser.add_argument("--class-name", required=True)
    parser.add_argument("--frames", required=True, help="Comma-separated original native frame orders")
    parser.add_argument("--action-frame", type=int, required=True)
    parser.add_argument("--before-image", required=True)
    parser.add_argument("--after-image", required=True)
    parser.add_argument("--case-dir", type=Path, required=True)
    args = parser.parse_args()
    sys.path.insert(0, "/run/tools")
    from analyze_bap7b_capture import parse_bap7b_payload
    from decode_bap_schema_bits import BitReader, ElfImageClient, decode_schema

    orders = {int(x) for x in args.frames.split(",")}
    trace = Path("/run/evidence/server/identity-rank-exo-001/decrypted_bap.jsonl")
    frames = [json.loads(line) for line in trace.read_text().splitlines()]
    frames = [row for row in frames if row.get("frame_order") in orders]
    assert {row["frame_order"] for row in frames} == orders
    action = next(row for row in frames if row["frame_order"] == args.action_frame)
    assert action["direction"] == "client_to_server" and action["id"] == 10
    assert action["payload_hex"] == "0193" + args.item_key + "00"
    args.case_dir.mkdir(parents=False, exist_ok=False)
    (args.case_dir / "original-native-frames.jsonl").write_text(
        "".join(json.dumps(row) + "\n" for row in frames))
    elf = Path("/run/client/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf")
    client = ElfImageClient(elf, 0x10000)
    rows = []
    decoded = []
    for frame in frames:
        if frame.get("id") != 123 or frame.get("direction") != "server_to_client":
            continue
        for parent in parse_bap7b_payload(frame, bytes.fromhex(frame["payload_hex"])):
            for child in parent.children:
                owned_character = child.key == int(args.character_key, 16) and child.token in (0xeb4b8439, 0x30d274d2)
                owned_item = child.key == int(args.item_key, 16) and child.token == 0x0eb6ac38
                if not (owned_character or owned_item):
                    continue
                handle, _ = client.schema_handle_for_token(child.token)
                output = io.StringIO()
                reader = BitReader(child.payload)
                with contextlib.redirect_stdout(output):
                    decode_schema(client, reader, handle, depth=0, max_depth=32,
                                  path="root", seen=set(), decode_arrays=True,
                                  array_show_empty=False, array_entry_limit=0)
                text = output.getvalue()
                decoded.append(f"frame={frame['frame_order']} token={child.token:08x} key={child.key:016x}\n{text}")
                lines = [line.strip() for line in text.splitlines()
                         if args.item_key in line or ".5[6]" in line or ".3.6[6]" in line
                         or (owned_item and ("root.2" in line or "root.3:" in line))]
                rows.append(dict(frame=frame["frame_order"], token=f"{child.token:08x}",
                                 key=f"{child.key:016x}", parent=parent.parent_type,
                                 handle=f"{handle:08x}", body_hex=child.payload.hex(),
                                 body_sha256=hashlib.sha256(child.payload).hexdigest(),
                                 end_bit=reader.nbit, native_field_lines=lines))
    (args.case_dir / "original-resource-bodies.json").write_text(json.dumps(rows, indent=2) + "\n")
    (args.case_dir / "native-descriptor-decodes.txt").write_text("\n".join(decoded))
    database = sqlite3.connect("file:/run/server/server.sqlite?mode=ro", uri=True)
    database.row_factory = sqlite3.Row
    character = database.execute("SELECT id,class,level,light,power FROM characters WHERE runtime_key_hex=?", (args.character_key,)).fetchone()
    assert character is not None and character["class"] == args.class_name
    items = [dict(row) for row in database.execute(
        "SELECT runtime_key_hex,public_hash,raw_bap_kind,container,bucket,power_level,stack_count FROM items WHERE character_id=? AND bucket='primary'", (character["id"],))]
    equipped = database.execute("SELECT item_id FROM character_equipment WHERE character_id=? AND bucket='primary'", (character["id"],)).fetchone()[0]
    assert equipped == args.item_key
    database.close()
    receipt = dict(case_id=f"equipment.class_any.{args.class_name}.native_equip", status="observational_native_equip_pending_coordinator_review",
                   character=dict(character), item_key=args.item_key, definition="class-any-khv-definition.json: ClassType=3; installed Khvostov public481987224/raw8e0e",
                   native_action=dict(frame=args.action_frame, token="0193", payload_hex=action["payload_hex"]),
                   db_after=dict(primary_items=items, equipped_primary=equipped),
                   resources=[{k: v for k, v in row.items() if k != "body_hex"} for row in rows],
                   elf_sha256=hashlib.sha256(elf.read_bytes()).hexdigest(),
                   limits=["Prepared unearned valid carried item; discovery615=3 and original class fixed.",
                           "ClassAny is an installed definition eligibility sentinel, not a transmitted playable class or wire field.",
                           "Observational native availability/equip context; no single-variable ClassType mutation or causal ClassAny wire claim.",
                           "Preview surface artifacts do not qualify any palette or geometry naming claim."])
    for image in (args.before_image, args.after_image):
        source = Path("/run/evidence/client") / image
        shutil.copyfile(source, args.case_dir / source.name)
    (args.case_dir / "receipt.json").write_text(json.dumps(receipt, indent=2) + "\n")
    manifest = {path.name: hashlib.sha256(path.read_bytes()).hexdigest()
                for path in sorted(args.case_dir.iterdir()) if path.is_file()}
    (args.case_dir / "manifest.json").write_text(json.dumps(manifest, indent=2) + "\n")
    for path in args.case_dir.iterdir():
        path.chmod(0o444)
    print(json.dumps(dict(case_dir=str(args.case_dir), file_count=len(manifest) + 1,
                          action=receipt["native_action"], resources=receipt["resources"]), indent=2))


if __name__ == "__main__":
    main()
