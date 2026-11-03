#!/usr/bin/env python3
"""Consume actual closed selected replies and every complete F37 body."""

import argparse
import hashlib
import json
from pathlib import Path
import sys


HERE = Path(__file__).resolve().parent
REPO = HERE.parents[3]
sys.path.insert(0, str(REPO / "tools"))
from analyze_story_sensors import sensor_records
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient
from verify_bubble_roundtrip import Bits
from read_retained001 import ELF_SHA, reference


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--input", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    raw = args.input.read_bytes()
    proof = json.loads(raw)
    elf = REPO / ".d1/ps3-capture/EBOOT.1.24.ca.elf"
    if hashlib.sha256(elf.read_bytes()).hexdigest() != ELF_SHA:
        raise RuntimeError("canonical native ELF differs")
    native = NativeSchemaReader(ElfImageClient(elf, 0x10000))
    frames, target = [], []
    for ordinal, text in enumerate(proof["written_selected_envelopes"]):
        payload = bytes.fromhex(text)
        if len(payload) != 17 + int.from_bytes(payload[13:17], "big"):
            raise RuntimeError("whole selected reply extent differs")
        kind = int.from_bytes(payload[9:13], "big")
        if kind != 5:
            continue
        stream = sensor_records(payload[17:], include_payload=True)
        frames.append(dict(ordinal=ordinal, sha256=hashlib.sha256(payload).hexdigest(),
                           epoch=stream["epoch"], sequence=stream["sequence"],
                           records=[{k: row[k] for k in ("key", "variant", "index", "bits", "payload_sha256")}
                                    for row in stream["records"]]))
        for row in stream["records"]:
            if (row["key"], row["variant"], row["index"]) != ("634863c2", 37, 21):
                continue
            bits = Bits(bytes.fromhex(row["payload_hex"]))
            reset = bool(bits.u(1))
            authority = native.read(bits, 0x80802213) if bits.u(1) else None
            sensed = None
            if bits.u(1):
                sensed = dict(wrapper_flag=bool(bits.u(1)), reset=bool(bits.u(1)))
                if bits.u(1):
                    sensed["fields"] = native.read(bits, 0x8080228D)
                sensed["sequence"] = bits.u(32)
            if bits.pos != row["bits"]:
                raise RuntimeError("complete F37 body was not consumed")
            target.append(dict(ordinal=ordinal, reset=reset, authority=authority,
                               scalar=authority[0]["value"] if authority else None,
                               passenger=reference(authority) if authority else None,
                               sensed=sensed, bits=bits.pos))
    changes = []
    for row in target:
        value = [row["scalar"], row["passenger"]]
        if row["authority"] and (not changes or value != changes[-1]):
            changes.append(value)
    if [row[0] for row in changes] != [0, 1, 2]:
        raise RuntimeError("ordinary null/attach/release sequence differs: " + repr(changes))
    if changes[1][1] != dict(registry="634863c2", family=2, index=4):
        raise RuntimeError("actual authored passenger differs")
    if any(changes[i][1]["family"] != -1 for i in (0, 2)):
        raise RuntimeError("ordinary null endpoints differ")
    result = dict(id="F37-actual-wire-native209", input_sha256=hashlib.sha256(raw).hexdigest(), actual_trace_sha256=proof["actual_trace_sha256"], actual_selected_metadata=proof["actual_selected_metadata"],
                  native_elf_sha256=ELF_SHA, complete_S05_frames=frames, complete_F37_records=target,
                  changes=changes, all_S05_framing_consumed=True,
                  scope="Actual closed RPCS3 wire; each F37 native body consumed; no physical-parent inference")
    data = (json.dumps(result, indent=2) + "\n").encode()
    args.output.write_bytes(data)
    print(json.dumps(dict(S05=len(frames), F37=len(target), changes=changes,
                          bytes=len(data), sha256=hashlib.sha256(data).hexdigest())))


if __name__ == "__main__":
    main()
