"""Inspect native little-endian RRCv6 capture data without replaying a frame.

The serializer is pinned to RPCS3's frame_capture_data/native container layout.
This reads captured registered blocks only, with finite counts and byte limits.
It does not decode a game mesh or infer a rendered region from a byte match.
"""
import argparse
import gzip
import hashlib
import json
from pathlib import Path
import struct

MAX_BYTES = 512 * 1024 * 1024
MAX_ENTRIES = 1_000_000
STATE_BYTES = (544 * 4 + 0x10000 // 4) * 4


class Reader:
    def __init__(self, data):
        self.data = memoryview(data)
        self.pos = 0

    def take(self, count):
        if not 0 <= count <= MAX_BYTES or self.pos + count > len(self.data):
            raise ValueError("RRC range exceeds file or finite byte cap")
        result = self.data[self.pos:self.pos + count]
        self.pos += count
        return result

    def number(self, size):
        return int.from_bytes(self.take(size), "little")

    def count(self, maximum=MAX_ENTRIES):
        value = 0
        for shift in range(0, 35, 7):
            byte = self.number(1)
            value |= (byte & 127) << shift
            if not byte & 128:
                if value > maximum:
                    raise ValueError("RRC container exceeds finite entry cap")
                return value
        raise ValueError("oversized RRC variable-length count")


def unique_insert(table, key, value):
    if key in table:
        raise ValueError("duplicate serialized RRC map value")
    table[key] = value


def parse(data):
    reader = Reader(data)
    if bytes(reader.take(12)) != b"RRC\0\x06\0\0\0\x01\0\0\0":
        raise ValueError("requires native little-endian RRC version6")
    tiles = reader.count()
    for _ in range(tiles):
        reader.take(15 * 16 + 8 * 24 + 8)
    blocks = {}
    for _ in range(reader.count()):
        offset, location, data_state, state = struct.unpack("<IIQQ", reader.take(24))
        unique_insert(blocks, state, dict(offset=offset, location=location, data_state=data_state))
    contents = {}
    for _ in range(reader.count()):
        length = reader.count(MAX_BYTES)
        start = reader.pos
        reader.take(length)
        unique_insert(contents, reader.number(8), (start, length))
    displays = reader.count()
    for _ in range(displays):
        reader.take(8 * 16 + 4 + 8)
    commands = []
    for _ in range(reader.count()):
        command, value = struct.unpack("<II", reader.take(8))
        states = [reader.number(8) for _ in range(reader.count())]
        reader.take(16)  # tile/display state identifiers
        if any(state not in blocks for state in states):
            raise ValueError("draw references an absent memory state")
        commands.append((command, value, states))
    if len(data) - reader.pos != STATE_BYTES:
        raise ValueError("RRC initial state extent differs from pinned native capture serializer")
    transform = list(struct.unpack("<2176I", reader.take(544 * 16)))
    registers = list(struct.unpack("<16384I", reader.take(0x10000)))
    if any(block["data_state"] not in contents for block in blocks.values()):
        raise ValueError("memory state references an absent captured block")
    return dict(tile_states=tiles, display_states=displays, blocks=blocks,
                contents=contents, commands=commands, transform=transform, registers=registers)


def sha(data):
    return hashlib.sha256(data).hexdigest()


def inspect(data, parsed, matches):
    candidates = {}
    for state, block in parsed["blocks"].items():
        start, length = parsed["contents"][block["data_state"]]
        if length < 64:
            continue
        sample = bytes(memoryview(data)[start:start + length])
        for label, original in matches.items():
            if length > len(original):
                continue
            where = original.find(sample)
            if where < 0 or original.find(sample, where + 1) >= 0:
                continue
            candidates.setdefault(state, []).append(dict(source=label, source_offset=where,
                bytes=length, captured_block_sha256=sha(sample)))
    registers = parsed["registers"].copy()
    selected = []
    pending = None
    for index, (command, value, states) in enumerate(parsed["commands"]):
        # thread::flip inserts one native enum-valued no-op solely to retain
        # initial tile/display state. Ordinary FIFO commands carry counts.
        if index == 0 and command == 0x40 and value == 0 and not states:
            continue
        if command:
            if pending is not None:
                raise ValueError("new captured method before prior arguments completed")
            method = (command & 0xFFFC) // 4
            count = (command >> 18) & 0x7FF
            if count < 1:
                raise ValueError("invalid captured method count")
            pending = [method, count, bool(command & 0x40000000)]
        elif pending is None:
            raise ValueError("orphan captured continuation argument")
        method, remaining, same_method = pending
        registers[method] = value
        pending = None if remaining == 1 else [method if same_method else method + 1, remaining - 1, same_method]
        found = [dict(memory_state=f"{state:016x}", block=parsed["blocks"][state], matches=candidates[state])
                 for state in states if state in candidates]
        if found:
            selected.append(dict(command_index=index, method=f"{method * 4:04x}", value=f"{value:08x}",
                memory_matches=found, vertex_input_mask=f"{registers[0x1ff0 // 4]:08x}",
                vertex_formats=[f"{v:08x}" for v in registers[0x1740 // 4:0x1740 // 4 + 16]],
                vertex_offsets=[f"{v:08x}" for v in registers[0x1680 // 4:0x1680 // 4 + 16]],
                index_address=f"{registers[0x181c // 4]:08x}", index_dma=f"{registers[0x1820 // 4]:08x}",
                base_offset=f"{registers[0x1738 // 4]:08x}", base_index=f"{registers[0x173c // 4]:08x}"))
    if pending:
        raise ValueError("incomplete captured continuation arguments")
    return selected


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("capture", type=Path)
    parser.add_argument("output", type=Path)
    parser.add_argument("--match", action="append", type=Path, default=[])
    args = parser.parse_args()
    if args.output.exists():
        raise FileExistsError("exclusive result required")
    with gzip.open(args.capture, "rb") as source:
        data = source.read(MAX_BYTES + 1)
    if len(data) > MAX_BYTES:
        raise ValueError("capture exceeds finite512MiB decompression cap")
    parsed = parse(data)
    matches = {str(p): p.read_bytes() for p in args.match}
    result = dict(capture=str(args.capture), compressed_sha256=sha(args.capture.read_bytes()),
        uncompressed_sha256=sha(data), bytes=len(data), version=6,
        tile_states=parsed["tile_states"], display_states=parsed["display_states"],
        memory_states=len(parsed["blocks"]), memory_contents=len(parsed["contents"]),
        replay_commands=len(parsed["commands"]), initial_state_bytes=STATE_BYTES,
        original_match_files={label: dict(bytes=len(blob), sha256=sha(blob)) for label, blob in matches.items()},
        matching_command_states=inspect(data, parsed, matches),
        limits=["Exact captured registered memory association only; a match is not an active mesh/UV/visible-region proof.",
                "No replay, shader rewrite, guessed game vertex decode, controller input or guest memory operation."])
    args.output.open("x").write(json.dumps(result, indent=2) + "\n")
    print(json.dumps({key: result[key] for key in ("bytes", "memory_states", "replay_commands")}))


if __name__ == "__main__":
    main()
