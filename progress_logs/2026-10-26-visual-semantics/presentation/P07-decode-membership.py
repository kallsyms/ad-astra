#!/usr/bin/env python3
"""Join one actual C03 to reserved GROUPs using original-ELF schema readers."""
import argparse
import hashlib
import json
from pathlib import Path

from analyze_story_sensors import frames
from decode_bap_schema_bits import ElfImageClient
from offline_schema_record import NativeSchemaReader
from verify_bubble_roundtrip import Bits


def identity(fields):
    hardware = bytes(row[0]["value"] for row in fields[0]["value"])
    unknown = bytes(row[0]["value"] for row in fields[1]["value"])
    account, character, connection = (field["value"] for field in fields[2:5])
    assert len(hardware) == len(unknown) == 8
    return hardware, unknown, account, character, connection


def zero_padding(bits):
    remaining = len(bits.data) * 8 - bits.pos
    assert 0 <= remaining < 8 and (not remaining or bits.u(remaining) == 0), "unexpected schema tail"


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--trace", required=True, type=Path)
    parser.add_argument("--elf", required=True, type=Path)
    parser.add_argument("--conn-index", required=True, type=int)
    parser.add_argument("--character", required=True)
    parser.add_argument("--output", required=True, type=Path)
    args = parser.parse_args()
    assert not args.output.exists(), "preserve prior evidence"
    assert hashlib.sha256(args.elf.read_bytes()).hexdigest() == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    reader = NativeSchemaReader(ElfImageClient(args.elf, 0x10000))
    join = None
    group_identities, identity_frames = {}, {}
    counters, counter_frames = {}, {}
    membership_frames = []
    for _, record in frames(args.trace):
        if record["conn_index"] != args.conn_index:
            continue
        payload = bytes.fromhex(record.get("payload_hex", ""))
        if len(payload) < 17:
            continue
        kind = int.from_bytes(payload[9:13], "big")
        if record["id"] == 8 and record["direction"] == "client_to_server" and kind == 3:
            bits = Bits(payload[21:])  # C08 adds four bytes before schema80800e98.
            tree = reader.read(bits, 0x80800e98)
            consumed = bits.pos
            zero_padding(bits)
            candidate = identity(tree[2]["value"])
            assert f"{candidate[3]:016x}" == args.character, "C03 selected another character"
            join = dict(identity=candidate, frame=record["frame_order"], bits=consumed,
                        payload_sha256=hashlib.sha256(payload).hexdigest())
            group_identities, identity_frames, counters, counter_frames, membership_frames = {}, {}, {}, {}, []
        elif record["id"] == 9 and record["direction"] == "server_to_client" and kind == 0x0b and join is not None:
            bits = Bits(payload[17:])
            assert bits.u(1) == 1, "absent membership authority"
            tree = reader.read(bits, 0x808009ed)
            zero_padding(bits)
            for index, wrapper in enumerate(tree[2]["value"]):
                fields = wrapper[0]["value"]
                if fields[0]["present"]:
                    group_identities[index] = identity(fields[0]["value"])
                    identity_frames[index] = record["frame_order"]
            for field in tree[4:]:
                if field["present"]:
                    counters[field["offset"]] = field["value"]
                    counter_frames[field["offset"]] = record["frame_order"]
            membership_frames.append(record["frame_order"])
    assert join and membership_frames and "5028" in counters and "502c" in counters, "missing actual join/membership evidence"
    connected, reserved = counters["5028"], counters["502c"]
    admitted = [index for index, value in group_identities.items()
                if index < 19 and value[:4] == join["identity"][:4] and connected & reserved & (1 << index)]
    assert len(admitted) == 1, "join does not select exactly one active reserved GROUP"
    group = admitted[0]
    hardware = join["identity"][0]
    duplicate = [index for index, value in group_identities.items()
                 if index < 19 and reserved & (1 << index) and value[0] == hardware]
    assert duplicate == [group], "ambiguous reserved HardwareID"
    result = dict(trace=str(args.trace), trace_sha256=hashlib.sha256(args.trace.read_bytes()).hexdigest(),
                  conn_index=args.conn_index, join_frame=join["frame"], join_schema_bits=join["bits"],
                  join_payload_sha256=join["payload_sha256"], membership_frames=membership_frames,
                  group_identity_frame=identity_frames[group], counter_frames=counter_frames,
                  group=group, group_mask=1 << group, connected=connected, reserved=reserved,
                  character_key_hex=f"{join['identity'][3]:016x}", account_key_hex=f"{join['identity'][2]:016x}",
                  hardware_sha256=hashlib.sha256(hardware).hexdigest(),
                  no_duplicate_reserved_hardware=True,
                  limit="Source/wire identity join only. Native owned-player +04/+08/+18 must independently match; no visual proof from this decoder.")
    with args.output.open("x") as stream:
        json.dump(result, stream, indent=2)
        stream.write("\n")
    print(json.dumps(result))


if __name__ == "__main__":
    main()
