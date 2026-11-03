"""Require the exact independently decoded A2 World and held item originals."""

import argparse
import hashlib
import json
from pathlib import Path

from inspect_equip_trace import Reader, children
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--phase", required=True, type=Path)
    args = parser.parse_args()
    phase = args.phase
    elf = Path("/home/nickgregory/d1c/rpcs3-config/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.ca.elf")
    if hashlib.sha256(elf.read_bytes()).hexdigest() != (
            "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"):
        raise RuntimeError("exact pristine native schema source required")
    source = json.loads((phase / "calibration/owned-before.json").read_text())
    raw = (phase / "traces/decrypted_bap.jsonl").read_bytes()
    prefix = raw[:raw.rfind(b"\n") + 1]
    destination = phase / "calibration/original-prefix.jsonl"
    with destination.open("xb") as stream:
        stream.write(prefix)
    Reader.u = Reader.uint
    native = NativeSchemaReader(ElfImageClient(elf, 0x10000))
    worlds, items = [], []
    for line in prefix.splitlines():
        frame = json.loads(line)
        if frame.get("direction") != "server_to_client" or frame.get("id") != 123:
            continue
        for parent, parent_key, sequence, flags, token, key, body in children(
                bytes.fromhex(frame["payload_hex"])):
            digest = hashlib.sha256(body).hexdigest()
            if key == 0x60000019D4484597 and digest == (
                    "9630c9dcfa101f301a535e9dfda982e89ff2881045ee0a7a81d50b8c06a6cf4c"):
                items.append(dict(frame_order=frame["frame_order"], token=f"{token:08x}",
                                  bytes=len(body), sha256=digest))
            if token != 0x30D274D2 or key != 0x200000000EF35EC8:
                continue
            reader = Reader(body)
            fields = native.read(reader, 0x808017FD)
            if not fields[3]["present"]:
                continue
            if digest != "7397777f5b406c7b2dda423c46ce5c8782765093c644ad02dea667c2a0c0d08d":
                raise RuntimeError("original full World is not the exact checked A output")
            pairs = [entry[0]["value"] for entry in fields[3]["value"][13]["value"]]
            stats = [dict(index=pair[0]["value"] - 128,
                          value=pair[1]["value"] - 0x80000000)
                     for pair in pairs]
            if stats != source["world_source"]["world_primary_stats"]:
                raise RuntimeError("original World and native received vector differ")
            worlds.append(dict(frame_order=frame["frame_order"], bytes=len(body),
                               sha256=digest, primary_stats=stats))
    if not worlds or not items:
        raise RuntimeError("exact original full World and held item were not both observed")
    with (phase / "calibration/original-A2-guard.json").open("x") as stream:
        json.dump(dict(status="qualified_original_A2_source_only", worlds=worlds,
                       items=items, prefix_bytes=len(prefix),
                       prefix_sha256=hashlib.sha256(prefix).hexdigest()), stream, indent=2)
        stream.write("\n")


if __name__ == "__main__":
    main()
