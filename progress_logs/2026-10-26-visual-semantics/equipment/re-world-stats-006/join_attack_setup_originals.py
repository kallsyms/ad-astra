"""Independently join the closed setup World body to the exact guarded cache."""

import hashlib
import json
from pathlib import Path

from inspect_equip_trace import Reader, children
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient


CASE = Path("/home/nickgregory/d1-visual-semantics-20261026/equipment/evidence/"
            "cases/eq-world-attack-native-001/phase-A")
ELF = Path("/home/nickgregory/d1c/rpcs3-config/dev_hdd0/game/NPUB31202/USRDIR/"
           "EBOOT.1.24.ca.elf")


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def main():
    if sha(ELF) != "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8":
        raise RuntimeError("wrong pristine native schema source")
    trace = CASE / "traces/decrypted_bap.jsonl"
    sample = json.loads((CASE / "tower-owned-source.json").read_text())
    Reader.u = Reader.uint
    native = NativeSchemaReader(ElfImageClient(ELF, 0x10000))
    publications = []
    for line in trace.open():
        frame = json.loads(line)
        if frame.get("direction") != "server_to_client" or frame.get("id") != 123:
            continue
        for parent, parent_key, sequence, flags, token, key, body in children(
                bytes.fromhex(frame["payload_hex"])):
            if token != 0x30D274D2 or key != 0x200000000EF35EC8:
                continue
            reader = Reader(body)
            fields = native.read(reader, 0x808017FD)
            entry = dict(frame_order=frame["frame_order"], conn_index=frame["conn_index"],
                         parent=parent, parent_key=f"{parent_key:016x}", sequence=sequence,
                         flags=flags, bytes=len(body), sha256=hashlib.sha256(body).hexdigest(),
                         bits_consumed=reader.position,
                         fields_present=[i for i, field in enumerate(fields) if field["present"]],
                         loadout_present=fields[3]["present"])
            if fields[3]["present"]:
                if entry["sha256"] != "7397777f5b406c7b2dda423c46ce5c8782765093c644ad02dea667c2a0c0d08d":
                    raise RuntimeError("actual full World differs from independently checked A output")
                vector = [pair[0]["value"] for pair in fields[3]["value"][13]["value"]]
                decoded = [dict(index=pair[0]["value"] - 128,
                                value=pair[1]["value"] - 0x80000000) for pair in vector]
                if decoded != sample["world_source"]["world_primary_stats"]:
                    raise RuntimeError("original World and guarded native vector differ")
                entry["primary_stats"] = decoded
                with (CASE / f"original-world-frame-{frame['frame_order']}.bin").open("xb") as stream:
                    stream.write(body)
            publications.append(entry)
    full = [row for row in publications if row["loadout_present"]]
    if len(full) != 1:
        raise RuntimeError("expected one exact full World plus disclosed sparse siblings")
    result = dict(trace_sha256=sha(trace), pristine_elf_sha256=sha(ELF),
                  publications=publications, exact_offline_A_body_delivered=True,
                  primary_key=sample["item_runtime_key"],
                  materialized_rating=sample["item_rating"], provider_rating=sample["provider_rating"],
                  active_slot=sample["weapon_snapshot"]["active_slot"],
                  source_sample_sha256=sha(CASE / "tower-owned-source.json"),
                  scope="Closed Tower setup source/cache association. No active weapon, shot, "
                        "target context, visible Attack or damage effect is qualified.")
    with (CASE / "original-world-cache-join.json").open("x") as stream:
        stream.write(json.dumps(result, indent=2) + "\n")
    print(json.dumps(result, indent=2))


if __name__ == "__main__":
    main()
