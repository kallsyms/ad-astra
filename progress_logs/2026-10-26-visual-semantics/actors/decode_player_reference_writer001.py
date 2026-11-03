#!/usr/bin/env python3
"""Independently decode actual offline F33 writer output with native ELF metadata."""
import argparse
import hashlib
import json
from pathlib import Path
import re
import sys


def field(fields, offset):
    match, = [item for item in fields if item["offset"] == offset]
    if not match["present"]:
        raise ValueError("required native field absent")
    return match["value"]


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--tools", required=True, type=Path)
    parser.add_argument("--elf", required=True, type=Path)
    parser.add_argument("--log", required=True, type=Path)
    parser.add_argument("--output", required=True, type=Path)
    args = parser.parse_args()
    sys.path.insert(0, str(args.tools))
    from analyze_story_sensors import sensor_records
    from offline_schema_record import NativeSchemaReader
    from resolve_bap7b_descriptors import ElfImageClient
    from verify_bubble_roundtrip import Bits

    elf_sha = hashlib.sha256(args.elf.read_bytes()).hexdigest()
    if elf_sha != "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8":
        raise ValueError("unqualified native ELF")
    text = args.log.read_text()
    if "\nPASS\n" not in text or "--- FAIL:" in text:
        raise ValueError("focused checks did not pass")
    lines = [line.split("PLAYER_REFERENCE_WRITER ", 1)[1]
             for line in text.splitlines() if "PLAYER_REFERENCE_WRITER " in line]
    if len(lines) != 5:
        raise ValueError("expected setup/null-control/owned/null-restore/original-restore")
    native = NativeSchemaReader(ElfImageClient(args.elf, 0x10000))
    decoded = []
    for line in lines:
        values = dict(re.findall(r"(\w+)=([^ ]+)", line))
        stream = sensor_records(bytes.fromhex(values["body_hex"]), True)
        target, = [r for r in stream["records"]
                   if (r["key"], r["variant"], r["index"]) == ("4c63792c", 33, 67)]
        if any(r["variant"] not in (33, 15) for r in stream["records"]):
            raise ValueError("uncontrolled sensor publication")
        if target["payload_hex"] != values["record_hex"] or target["bits"] != int(values["bits"]):
            raise ValueError("Go record receipt differs from independently extracted S05")
        bits = Bits(bytes.fromhex(target["payload_hex"]))
        if (bits.u(1), bits.u(1)) != (1, 1):
            raise ValueError("full filter reset/authority framing missing")
        fields = native.read(bits, 0x80800750)
        if bits.pos != target["bits"]:
            raise ValueError("native decoder did not consume exact record")
        vector = field(fields, "0")
        count = field(vector, "0")
        entries = [field(entry, "30") for entry in field(vector, "10")]
        if count != len(entries) or count not in (1, 2):
            raise ValueError("predicate vector outside disclosed states")
        if entries[0]["handle"] != "80800952" or field(entries[0]["fields"], "0") != 1 or field(entries[0]["fields"], "4") != 0x1C450A3D:
            raise ValueError("first original Hash predicate changed")
        player = None
        if count == 2:
            if entries[1]["handle"] != "808005f2" or field(entries[1]["fields"], "0") != 2:
                raise ValueError("appended predicate is not fixed Exclude player-reference")
            reference = field(entries[1]["fields"], "4")
            player = (field(reference, "0"), field(reference, "4") - 1,
                      field(reference, "6") - 32768)
        decoded.append(dict(stage=values["stage"], original_stream=stream,
                            native_fields=fields, player=player,
                            record=target, actual_writes=int(values["actual_writes"])))
    null, owned = (0x811C9DC5, -1, -1), (0x4786C0E0, 12, 5)
    if [row["player"] for row in decoded] != [null, null, owned, null, None]:
        raise ValueError("actual output did not follow the qualified reference sequence")
    a, b, restored = [bytes.fromhex(decoded[i]["record"]["payload_hex"]) for i in (1, 2, 3)]
    changed = [bit for bit in range(163)
               if ((a[bit // 8] ^ b[bit // 8]) >> (7 - bit % 8)) & 1]
    if a != restored or not changed or not all(108 <= bit < 163 for bit in changed):
        raise ValueError("actual measured output is not a sole-Player-reference exact restore")
    result = dict(elf_sha256=elf_sha, test_log_sha256=hashlib.sha256(args.log.read_bytes()).hexdigest(),
                  decoder_sha256=hashlib.sha256(Path(__file__).read_bytes()).hexdigest(),
                  changed_measured_bits=changed, full_scaffold_restore=True, records=decoded,
                  limit="Offline actual guarded writer evidence only; no native UI or reference-resolution result yet.")
    with args.output.open("x") as output:
        json.dump(result, output, indent=2)
        output.write("\n")
    print(json.dumps(dict(records=len(decoded), players=[r["player"] for r in decoded],
                          changed_bits=changed, original_restore_bits=decoded[-1]["record"]["bits"])))


if __name__ == "__main__":
    main()
