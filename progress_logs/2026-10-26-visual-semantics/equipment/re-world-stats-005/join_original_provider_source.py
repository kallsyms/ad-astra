"""Join original World publications to the unchanged owned-provider sample."""

import hashlib
import json
from pathlib import Path

from inspect_equip_trace import Reader, children
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient


def main():
    case = Path(__file__).resolve().parent.parent
    trace = case / "traces/decrypted_bap.jsonl"
    output = case / "original-provider-source-join.json"
    if output.exists():
        raise RuntimeError("refuse existing original join")
    elf = Path("/home/nickgregory/d1c/rpcs3-config/dev_hdd0/game/NPUB31202/USRDIR/"
               "EBOOT.1.24.signon8443.signedmanifest.elf")
    native = NativeSchemaReader(ElfImageClient(elf, 0x10000))
    Reader.u = Reader.uint
    sample_path = case / "owned-provider-sample-002.json"
    sample = json.loads(sample_path.read_text())
    world = sample["world_source"]
    character = int(world["character_key"], 16)
    primary = int(world["primary_runtime_key"], 16)
    publications = []
    for line in trace.open():
        row = json.loads(line)
        if row.get("direction") != "server_to_client" or row.get("id") != 123:
            continue
        for parent, parent_key, sequence, flags, token, key, body in children(
                bytes.fromhex(row["payload_hex"])):
            if token != 0x30D274D2 or key != character:
                continue
            reader = Reader(body)
            fields = native.read(reader, 0x808017FD)
            entry = {
                "frame_order": row["frame_order"], "frame_ts": row["frame_ts"],
                "conn_index": row["conn_index"], "parent": parent,
                "parent_key": f"{parent_key:016x}", "sequence": sequence, "flags": flags,
                "token": f"{token:08x}", "key": f"{key:016x}",
                "body_bytes": len(body), "body_sha256": hashlib.sha256(body).hexdigest(),
                "bits_consumed": reader.position,
                "fields_present": [index for index, field in enumerate(fields) if field["present"]],
                "loadout_present": fields[3]["present"],
            }
            if fields[3]["present"]:
                loadout = fields[3]["value"]
                equipped = loadout[6]["value"][6][0]["value"]
                if equipped[0]["value"] != primary or equipped[1]["value"] != 0x8E17:
                    raise RuntimeError("ordinary World Primary key/kind differs from sample")
                vector = [pair[0]["value"] for pair in loadout[13]["value"]]
                decoded = [{"index": pair[0]["value"] - 128,
                            "value": pair[1]["value"] - 0x80000000} for pair in vector]
                if decoded != world["world_primary_stats"]:
                    raise RuntimeError("original wire vector differs from native World vector")
                entry.update(primary_key=f"{primary:016x}", primary_kind=0x8E17,
                             original_primary_stats=decoded,
                             wire_matches_guarded_world_vector=True)
                (case / f"world-frame-{row['frame_order']}.body.bin").write_bytes(body)
            publications.append(entry)
    full = [entry for entry in publications if entry["loadout_present"]]
    if len(full) != 1:
        raise RuntimeError("require one full original World loadout; disclose sparse siblings")
    if full[0]["frame_ts"] > sample["timestamp"]:
        raise RuntimeError("original loadout was published after the read-only sample")
    record = {
        "trace_sha256": hashlib.sha256(trace.read_bytes()).hexdigest(),
        "sample_sha256": hashlib.sha256(sample_path.read_bytes()).hexdigest(),
        "boot_elf_sha256": hashlib.sha256(elf.read_bytes()).hexdigest(),
        "publications": publications,
        "received_and_assembled_vectors_equal": world["world_and_assembled_vectors_equal"],
        "item_runtime_key": sample["item_runtime_key"],
        "item_rating_word": sample["item_rating_word"],
        "provider_rating_word": sample["provider_rating_word"],
        "provider_cache_state": sample["provider_cache_state"],
        "provider_base_method_references": sample["provider_base_method_references"],
        "active_slot": sample["weapon_snapshot"]["active_slot"],
        "scope": "Original wire and guarded owned cache/configuration association only. "
                 "The weapon is stowed and provider cache mode 3 has a separate inherited-output "
                 "path. No callback execution, stat causality, visible Attack or damage effect.",
    }
    output.write_text(json.dumps(record, indent=2) + "\n")
    print(json.dumps(record, indent=2))


if __name__ == "__main__":
    main()
