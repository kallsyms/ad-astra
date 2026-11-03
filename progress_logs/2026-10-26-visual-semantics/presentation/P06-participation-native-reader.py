"""Read exact participation-name resource fields from a frozen private trace.

This dated offline artifact reads only. It does not publish, mutate state or
claim native UI causality. Pass the immutable source tools and qualified ELF.
"""
import argparse
import hashlib
import json
import pathlib
import sys


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("trace", type=pathlib.Path)
    parser.add_argument("output", type=pathlib.Path)
    parser.add_argument("--tools", type=pathlib.Path, required=True)
    parser.add_argument("--elf", type=pathlib.Path, required=True)
    parser.add_argument("--account-key", type=lambda value: int(value, 16), required=True)
    parser.add_argument("--character-key", type=lambda value: int(value, 16), required=True)
    args = parser.parse_args()
    if args.output.exists():
        raise FileExistsError("refusing an existing receipt")
    sys.path.insert(0, str(args.tools))
    from analyze_story_sensors import frames
    from analyze_bap7b_capture import parse_bap7b_payload
    from verify_bubble_roundtrip import Bits
    from decode_bap_schema_bits import ElfImageClient
    from offline_schema_record import NativeSchemaReader

    native = NativeSchemaReader(ElfImageClient(args.elf, 0x10000))
    decoded = []
    for _, row in frames(args.trace):
        if row["id"] != 123 or row["direction"] != "server_to_client":
            continue
        packet = bytes.fromhex(row["payload_hex"])
        for parent in parse_bap7b_payload(row, packet):
            if parent.parent_type != 4 or parent.parent_key != args.account_key:
                continue
            for child in parent.children:
                if child.token != 0xEB4B8439 or child.key != args.character_key:
                    continue
                bits = Bits(child.payload)
                authority = native.read(bits, 0x80801714)
                participation = authority[7]
                if not participation["present"]:
                    continue
                network = participation["value"][1]
                if not network["present"] or not network["value"][1]["present"]:
                    continue
                roster = network["value"][1]["value"]
                members = roster[0]
                if not members["present"]:
                    continue
                found = []
                for slot, wrapper in enumerate(members["value"]):
                    fields = wrapper[0]["value"]
                    key, name = fields[0], fields[2]
                    if not key["present"] or key["value"] != args.account_key:
                        continue
                    if not name["present"]:
                        continue
                    units = [element[0]["value"] ^ 0x8000 for element in name["value"]]
                    if len(units) != 17:
                        raise RuntimeError("name has an unexpected fixed width")
                    text_units = units[:units.index(0)] if 0 in units else units
                    text = b"".join(unit.to_bytes(2, "big") for unit in text_units).decode("utf-16-be")
                    found.append({"slot": slot, "name": text, "utf16_units": units})
                if len(found) != 1:
                    raise RuntimeError("expected exactly one owned named member")
                consumed = bits.pos
                padding = len(child.payload) * 8 - consumed
                if not 0 <= padding <= 7 or (padding and bits.u(padding) != 0):
                    raise RuntimeError("native schema did not consume the exact child")
                decoded.append({
                    "connection": row["conn_index"], "frame_order": row["frame_order"],
                    "frame_ts": row["frame_ts"], "context": row["context"],
                    "parent_type": parent.parent_type, "parent_key": f"{parent.parent_key:016x}",
                    "parent_sequence": parent.sequence, "parent_flags": parent.flags,
                    "child_token": f"{child.token:08x}", "child_key": f"{child.key:016x}",
                    "packet_sha256": hashlib.sha256(packet).hexdigest(),
                    "child_body_hex": child.payload.hex(),
                    "child_body_sha256": hashlib.sha256(child.payload).hexdigest(),
                    "schema": "80801714", "schema_start_bit": 0,
                    "native_consumed_bits": consumed, "zero_padding_bits": padding,
                    "member": found[0], "native_state": authority,
                })
    document = {
        "trace": str(args.trace), "trace_sha256": hashlib.sha256(args.trace.read_bytes()).hexdigest(),
        "elf": str(args.elf), "elf_sha256": hashlib.sha256(args.elf.read_bytes()).hexdigest(),
        "account_key": f"{args.account_key:016x}", "character_key": f"{args.character_key:016x}",
        "records": decoded,
        "limit": "Exact native resource field decoding only; UI effects require independently timed original frames.",
    }
    args.output.open("x").write(json.dumps(document, indent=2) + "\n")
    print(json.dumps({
        "path": str(args.output), "sha256": hashlib.sha256(args.output.read_bytes()).hexdigest(),
        "trace_sha256": document["trace_sha256"],
        "records": [{key: value for key, value in row.items() if key in
                     ("connection", "frame_order", "frame_ts", "context", "member",
                      "child_body_sha256", "native_consumed_bits", "zero_padding_bits")}
                    for row in decoded],
    }, indent=2))


if __name__ == "__main__":
    main()
