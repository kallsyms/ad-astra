#!/usr/bin/env python3
"""Decode one bounded original membership prefix into a Ready target witness.

No PINE, game input or source defaults. The caller independently owns and joins
the supplied activity connection/group to its complete C03/account/character.
"""
import argparse
import copy
import hashlib
import json
from pathlib import Path
import sys

MAX_BYTES = 32 << 20
MAX_ROWS = 50000


def field(tree, offset):
    matches = [row for row in tree if row["offset"] == offset]
    if len(matches) != 1 or not matches[0]["present"]:
        raise ValueError("required native field has no explicit source: " + offset)
    return matches[0]["value"]


def merge_value(previous, incoming):
    if not isinstance(incoming, list):
        return copy.deepcopy(incoming)
    if incoming and isinstance(incoming[0], dict):
        old = {row["offset"]: row for row in previous or []}
        result = []
        for row in incoming:
            prior = old.get(row["offset"])
            if row["present"]:
                merged = copy.deepcopy(row)
                merged["value"] = merge_value(prior["value"] if prior and prior["present"] else None,
                                               row["value"])
                result.append(merged)
            else:
                result.append(copy.deepcopy(prior if prior is not None else row))
        return result
    if previous is not None and len(previous) != len(incoming):
        # NativeSchemaReader has already checked the descriptor capacity.
        # Variable arrays (for example a member name) replace their contents;
        # the projected fixed20/fixed40 arrays are checked separately below.
        return copy.deepcopy(incoming)
    return [merge_value(previous[index] if previous is not None else None, row)
            for index, row in enumerate(incoming)]


def project(tree, group, requested_index):
    groups = field(tree, "8")
    if len(groups) != 20:
        raise ValueError("native group array is not complete20")
    authority = field(field(groups[group], "250"), "28")
    world = field(authority, "b8")
    requested = field(world, "a0")
    index = field(requested, "8") ^ 0x80000000
    generation = field(world, "140")
    if index != requested_index or not 1 <= generation <= 255:
        raise ValueError("requested Index/generation does not match target")
    members = field(field(tree, "2e48"), "0")
    if len(members) != 40:
        raise ValueError("native member array is not complete40")
    selected = []
    for slot, record in enumerate(members):
        member = field(record, "d8")
        if field(member, "0") ^ 0x80000000 == requested_index:
            selected.append((slot, member))
    if len(selected) != 1:
        raise ValueError("requested member is absent or ambiguous")
    slot, member = selected[0]
    flags = field(member, "8")
    states = field(field(member, "28"), "10")
    if len(states) != 20 or field(states[group], "1") != generation:
        raise ValueError("requested member group-generation does not match")
    return dict(group_selector=group, requested_index=index, generation=generation,
                member_slot=slot, member_owner=field(flags, "1") - 1,
                member_group=field(flags, "2") - 1, ready=bool(field(flags, "11")),
                requested=dict(Ordinal=field(requested, "0") - 1,
                               Hash=field(requested, "4"), Index=index,
                               Kind=field(requested, "c") - 1, Mode=field(requested, "d") - 1))


def decode_body(schema, payload, reader_type):
    if len(payload) < 17 or int.from_bytes(payload[9:13], "big") != 11:
        raise ValueError("not an original server membership resource")
    if int.from_bytes(payload[13:17], "big") != len(payload) - 17:
        raise ValueError("server membership envelope length differs")
    # Server S09 resource bodies begin+17. C08 has a different envelope;
    # byte8 remains opaque and is not assigned a guessed fixed-value guard.
    reader = reader_type(payload[17:])
    if reader.u(1) != 1:
        raise ValueError("native membership root is absent")
    tree = schema.read(reader, 0x808009ED)
    remaining = reader.remaining()
    if remaining >= 8 or reader.u(remaining):
        raise ValueError("native membership has trailing data/nonzero padding")
    return tree, reader.nbit, remaining


def collect(path, connection, group, target, schema, reader_type, through=None):
    state = None
    prefix = hashlib.sha256()
    size = rows = decoded = 0
    selected = None
    with path.open("rb") as stream:
        for line in stream:
            size += len(line)
            rows += 1
            if size > MAX_BYTES or rows > MAX_ROWS:
                raise ValueError("original trace prefix exceeds bounded CPU budget")
            prefix.update(line)
            record = json.loads(line)
            frame = record.get("frame_order")
            if frame is not None and through is not None and frame > through:
                break
            if (record.get("conn_index") == connection and record.get("direction") == "server_to_client"
                    and record.get("id") == 9):
                payload = bytes.fromhex(record["payload_hex"])
                if len(payload) >= 13 and int.from_bytes(payload[9:13], "big") == 11:
                    tree, bits, padding = decode_body(schema, payload, reader_type)
                    state = merge_value(state, tree)
                    decoded += 1
                    try:
                        target_state = project(state, group, target)
                    except ValueError:
                        # A later source update can retire this target. Never
                        # return an older matching witness as the current one.
                        selected = None
                    else:
                        selected = dict(schema="ready107-trigger-v1", **target_state,
                                        frame_order=frame, connection=connection,
                                        unix=record["frame_ts"], membership_payload_sha256=hashlib.sha256(payload).hexdigest(),
                                        trace_prefix_sha256=prefix.hexdigest(), prefix_bytes=size,
                                        decoded_memberships=decoded, complete_bits_with_padding=bits,
                                        padding_zero_bits=padding,
                                        caller_required="Complete C03/account/character/group ownership join remains the owning trial's existing guard; this CPU decoder does not infer it.")
            if frame is not None and frame == through:
                break
    if selected is None:
        raise ValueError("no explicitly sourced matching requested member in this prefix")
    return selected


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--tools", type=Path, required=True)
    parser.add_argument("--elf", type=Path, required=True)
    parser.add_argument("--trace", type=Path, required=True)
    parser.add_argument("--connection", type=int, required=True)
    parser.add_argument("--group", type=int, required=True)
    parser.add_argument("--target-index", type=int, required=True)
    parser.add_argument("--through-frame", type=int)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    if not 0 <= args.group < 20 or args.connection < 0 or args.target_index < 0:
        raise ValueError("owned connection/group/target required")
    if hashlib.sha256(args.elf.read_bytes()).hexdigest() != "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8":
        raise ValueError("pristine descriptor ELF differs")
    sys.path.insert(0, str(args.tools))
    from offline_schema_record import NativeSchemaReader
    from resolve_bap7b_descriptors import ElfImageClient
    from decode_bap_schema_bits import BitReader

    class Reader(BitReader):
        def u(self, width):
            return self.read_uint(width) if width <= 64 else (self.read_uint(width - 64) << 64) | self.read_uint(64)

    schema = NativeSchemaReader(ElfImageClient(args.elf, 0x10000))
    result = collect(args.trace, args.connection, args.group, args.target_index,
                     schema, Reader, args.through_frame)
    with args.output.open("x") as stream:
        json.dump(result, stream, indent=2)
        stream.write("\n")


if __name__ == "__main__":
    main()
