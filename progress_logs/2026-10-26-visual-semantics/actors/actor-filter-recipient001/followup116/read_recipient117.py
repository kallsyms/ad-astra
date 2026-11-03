#!/usr/bin/env python3
"""Read one Council Actor37 -> Filter61 -> Holder57 recipient list.

This is a read-only prerequisite/observation helper. The caller owns ordinary
travel, publication, traffic freshness and the controller. It must supply the
actual current/hash from its separately qualified Council fixture. No effect,
immunity, render property or independent recipient-generation claim is made.
"""
import argparse
import json
from pathlib import Path
import sys
import time

ABSENT = 0xFFFFFFFF
KEY = 0x51D22AA9
UUID = "PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a"
NULL = [0x811C9DC5, 0xFF00FFFF]
ACTOR = [KEY, 0x02000025]
FILTER = [KEY, 0x2100003D]
HOLDER = [KEY, 0x18000039]
SOURCE_WORDS = {
    0x00C11FA4: 0x4B604071,  # F33 iterator
    0x00C11FD0: 0x4BFFFDF1,  # selected entity -> attachment
    0x00C11AE0: 0x4B6045CD,  # membership recheck
    0x00C11B68: 0x4B52F9D1,  # retirement request
    0x00C11D20: 0x30840024,  # own definition's indexed-list reference
    0x00C11D90: 0x80850108,  # selected target entity
    0x00C11DA8: 0x80A50104,  # next recipient
    0x00C11E54: 0x4B5E5E41,
    0x00C11ECC: 0x4B5E6D51,
    0x00C11EDC: 0x4B5D3185,
    0x00C1218C: 0x38A00060,  # exact authority cache size
    0x00C121A8: 0x4BD8C1D9,
    0x001E5628: 0x839C0FC0,
    0x001E564C: 0x4BFFE771,
    0x001E5660: 0xA0BF0006,
    0x001E5668: 0x4BFFE699,
    0x001E5674: 0x83A30000,
    0x001E3E78: 0x60E50000,  # r5 is zero, not the earlier storage pointer
    0x001E3EE0: 0x80C30000,
    0x001E3EFC: 0x50C3D888,
    0x001E3F14: 0x50C3B850,
    0x001E3F28: 0x547F0024,
    0x001E3D64: 0x80840004,
    0x001E3D9C: 0x7C84302E,
    0x001E3DA0: 0x7C842814,
    0x00255BA8: 0x80840174,
    0x00191960: 0x80840030,
    0x00286C74: 0x307E0014,
}


def require(value, message):
    if not value:
        raise RuntimeError(message)


def pointer(address, size=4):
    require(isinstance(address, int) and address % 4 == 0
            and 0 < size <= 1 << 20 and 0x10000 <= address <= 0x80000000 - size,
            "pointer outside the observer's supported domain")
    return address


def full_handle(index, generation, flags):
    """1E3E78 zeroes r5 before the two 1E3EF0/1E3F10 packing branches."""
    if flags & 0x40000000:
        value = 0x80000000 | ((generation << 27) & 0x38000000) | ((flags << 13) & 0x07FFE000)
    else:
        value = ((generation << 23) & 0x7F800000) | ((flags << 13) & 0x007FE000)
    return (value | (index & 0x1FFF)) & 0xFFFFFFFF


class Reader:
    def __init__(self, client, clock=time.monotonic):
        self.client, self.clock = client, clock
        self.deadline = clock() + 5
        self.calls = self.values = 0
        self.fixed = {}

    def words(self, address, count, stable=True):
        pointer(address, count * 4)
        require(self.clock() < self.deadline and self.calls < 2048
                and self.values + count <= 8192, "bounded one-read budget exhausted")
        self.calls += 1
        self.values += count
        result = self.client.read_many([("read32", address + index * 4) for index in range(count)])
        require(len(result) == count and self.clock() < self.deadline,
                "short read or bounded one-read deadline expired")
        if stable:
            for index, value in enumerate(result):
                key = address + index * 4
                require(key not in self.fixed or self.fixed[key] == value,
                        "source or recipient changed during observation")
                self.fixed[key] = value
        return result

    def u(self, address):
        return self.words(address, 1)[0]

    def recheck(self):
        # Fixed reads only; no countdown, input clocks or positions are frozen.
        expected = list(self.fixed.items())
        for start in range(0, len(expected), 64):
            chunk = expected[start:start + 64]
            require(self.clock() < self.deadline and self.calls < 2048
                    and self.values + len(chunk) <= 8192, "recheck budget exhausted")
            self.calls += 1
            self.values += len(chunk)
            actual = self.client.read_many([("read32", address) for address, _ in chunk])
            require(actual == [value for _, value in chunk],
                    "source, allocation or linked recipient changed on recheck")
        require(self.clock() < self.deadline, "one-read deadline expired on recheck")

    def resource(self, handle):
        require(0 <= handle < ABSENT, "absent resource")
        signed = handle if handle < 0x80000000 else handle - 0x100000000
        shifted = signed >> 13
        bank = shifted & (((shifted & 0xFFFFFFFF) >> 18) | 0x3FF)
        tables = pointer(self.u(pointer(self.u(0x01896D50))))
        descriptor = pointer(tables + 64 * bank, 64)
        data = self.u(descriptor + 0x10)
        stride, mask = self.words(descriptor + 0x30, 2)
        require(0 < stride <= 1 << 20, "unsupported resource stride")
        slot = pointer(data + (handle & 0x1FFF) * stride, 12)
        return pointer((slot - (self.u(slot + 8) & mask)) & 0xFFFFFFFF)

    def context(self):
        # 155C50/E23548: current native registry, then one exact named key.
        packed = self.u(0x01A1DEC0)  # aligned read; native selector is the high16
        selected = packed >> 16
        offset, reserved, stride = self.words(0x01917100, 3)
        require(0 < selected <= 1024 and 0 < stride <= 4096,
                "uninitialized current sensor registry")
        row = pointer((0x01917100 + offset + selected * stride) & 0xFFFFFFFF, 0x34)
        registry = pointer(self.u(row + 0x30), 0x16D60)
        count = self.u(registry + 4)
        require(0 < count <= 64, "unsupported current key count")
        matches = []
        for index in range(count):
            size, start, key = self.words(registry + 8 + index * 20, 3)
            if key == KEY:
                matches.append((size, start))
        require(len(matches) == 1, "Council key is missing or ambiguous")
        size, start = matches[0]
        require(61 < size <= 8192 and start + size <= 16384,
                "Council source span does not contain all three exact references")
        return dict(selected=selected, header=[offset, reserved, stride], registry=registry,
                    size=size, start=start)

    def controller(self, context, index, header, sensor_words, map_word):
        address = context["registry"] + 0x510 + 28 * (context["start"] + index)
        triplet = self.words(address, 3)
        receiver = pointer(self.resource(triplet[0]) + triplet[1], 0x2A0)
        require(self.words(receiver, 3) == header, "wrong installed Council controller")
        sensor_handle = self.u(receiver + 0x104)
        sensor = self.resource(sensor_handle)
        require(self.words(sensor, 4) == sensor_words and self.u(sensor + 0x3C) == map_word,
                "Council source/schema/map association differs")
        # Bytes15 and42 are initial/dirty flags; aligned words preserve the exact
        # original rows and exclude a sample while the authority setter is pending.
        require((self.u(sensor + 0x14) >> 16) & 255 == 0
                and (self.u(sensor + 0x40) >> 8) & 255 == 0,
                "Council authority dispatch is pending")
        return dict(triplet=triplet, receiver=receiver, sensor_handle=sensor_handle, sensor=sensor)

    def actor(self, controller):
        receiver = controller["receiver"]
        generation = self.u(receiver + 0x108)
        handle = self.u(receiver + 0x174)
        require(generation > 0 and handle not in (0, ABSENT)
                and self.u(receiver + 0x14C) >> 24 == 0, "Council actor is absent or retired")
        data, stride = self.words(0x01A1E168, 2)
        require(stride == 0x28E0 and 0x60000000 <= data < 0x68000000,
                "wrong actor allocation table")
        actor = pointer(data + (handle & 0x1FFF) * stride, 0x34)
        actual, entity = self.words(actor + 0x2C, 2)
        require(actual == handle and entity not in (0, ABSENT), "actor full allocation changed")
        entities, entity_stride = self.words(0x01A1D9E8, 2)
        require(entity_stride == 0xC0, "unsupported entity stride")
        entity_row = pointer(entities + (entity & 0x1FFF) * entity_stride, entity_stride)
        require(self.u(entity_row + 0xC) == entity, "bound entity full generation changed")
        require(self.u(0x01A21138 + ((entity & 0x1FFF) // 32) * 4) & (1 << (entity & 31)),
                "bound entity is absent from the holder's native active bitmap")
        return dict(generation=generation, actor_handle=handle, actor=actor,
                    entity=entity, entity_row=entity_row)

    def indexed_head(self):
        """1E5604/1E3DBC/1E3D00, for exact installed self-reference24:57."""
        root = pointer(self.u(0x01A20FC0), 0xC188)
        pool = 0x01A21050
        manager, _, generation_data = self.words(pool, 3)
        capacity = self.u(pool + 0x10)
        generation_offset, generation_stride, generation_mask = self.words(pool + 0x18, 3)
        flags = self.u(pool + 0x30)
        require(0 < capacity <= 256 and 0 < generation_stride <= 4096,
                "group pool exceeds this reader's bounded qualification")
        data = self.u(pointer(manager, 0x14))
        stride = self.u(manager + 0x10)
        require(8 <= stride <= 4096, "unsupported group row stride")
        bitmap = pointer(self.u(pointer(self.u(manager + 8), 12) + 8))
        masks = self.words(bitmap, (capacity + 31) // 32)
        matches = []
        for index in range(capacity):
            if masks[index // 32] & (1 << (index % 32)):
                row = pointer(data + index * stride, 8)
                if self.u(row) == KEY:
                    generation = self.u(pointer(generation_data + generation_offset + index * generation_stride)) & generation_mask
                    handle = full_handle(index, generation, flags)
                    require(self.resource(handle) == row, "current group handle does not resolve to its exact pool row")
                    matches.append(dict(index=index, row=row, generation=generation, handle=handle))
        require(len(matches) == 1, "exact indexed-list group is absent or ambiguous")
        group = matches[0]
        ordinal = self.u(group["row"] + 4)
        # Conservative limits for this one observer, not asserted native capacity.
        require(ordinal < 32, "indexed group ordinal exceeds supported descriptor window")
        count, base = self.words(root + 0x8004 + 12 * ordinal, 2)
        require(57 < count <= 4096 and base + 57 < 4096, "holder57 head is outside supported list bounds")
        cell = root + 0x8188 + 4 * (base + 57)
        return dict(root=root, group=group, ordinal=ordinal, count=count, base=base,
                    cell=cell, head=self.u(cell))

    def recipients(self, head):
        handle, rows, seen = head["head"], [], set()
        while handle != ABSENT:
            require(handle not in seen and len(rows) < 16, "recipient cycle or bounded list limit")
            seen.add(handle)
            node = pointer(self.resource(handle), 0x10C)
            next_handle, target_entity = self.words(node + 0x104, 2)
            rows.append(dict(handle=handle, node=node, next_handle=next_handle, target_entity=target_entity))
            handle = next_handle
        return rows


def observe(reader, expected_reference):
    require(all(reader.u(address) == word for address, word in SOURCE_WORDS.items()),
            "canonical recipient/source instructions differ")
    context = reader.context()
    actor_source = reader.controller(context, 37, [0x8108E2BD, 0xA64, 0x80800904],
                                     [KEY, 0x02000025, 0x808005D9, 0x80800868], 4)
    filter_source = reader.controller(context, 61, [0x8108E2AE, 0x2E4, 0x8080069E],
                                      [KEY, 0x2100003D, ABSENT, 0x80800750], ABSENT)
    holder_source = reader.controller(context, 57, [0x8108E2C0, 0x9E4, 0x80800740],
                                      [KEY, 0x18000039, 0x8080048A, 0x8080065C], 4)
    actor = reader.actor(actor_source)
    source = filter_source["receiver"]
    require(reader.u(source + 0x110) == 1 and reader.u(source + 0x120) == 0x8080091D,
            "exact one-Actor-predicate program required")
    require(reader.u(source + 0x130) >> 24 == 0, "Actor predicate operation must remain include0")
    # Reference storage is registry32, family8, pad8, index16; normalize padding.
    reference = reader.words(source + 0x134, 2)
    require([reference[0], reference[1] & 0xFF00FFFF] == expected_reference,
            "received Actor reference differs from the requested phase")
    holder = holder_source["receiver"]
    held = reader.words(holder + 0x110, 5)
    require(held[0] >> 24 == 0 and held[1] == 0 and held[2:] == [KEY, 0x2100003D, ABSENT],
            "holder operation, revision, filter or explicit-target selector changed")
    definition = pointer(reader.resource(0x8108E2C0) + 0x9E4, 0x48)
    require(reader.words(definition + 0x24, 2) == HOLDER and reader.u(definition + 0x44) == 0x8108E350,
            "installed holder self-reference or attached definition changed")
    head = reader.indexed_head()
    recipients = reader.recipients(head)
    reader.recheck()
    return dict(context=context, actor_source=actor_source, filter_source=filter_source,
                holder_source=holder_source, actor=actor, filter_reference=reference,
                holder_words=held, indexed_head=head, recipients=recipients,
                target_member=any(row["target_entity"] == actor["entity"] for row in recipients),
                limits="Actual holder-linked target membership only; no pixels, attached-effect semantics or independent recipient-generation assertion.")


def integer(value):
    return int(value, 0)


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__)
    for name in ("pid", "start-ticks", "guardian", "character", "current-index", "current-hash"):
        parser.add_argument("--" + name, required=True, type=integer)
    parser.add_argument("--phase", choices=("actor", "null"), required=True)
    parser.add_argument("--output", required=True, type=Path)
    args = parser.parse_args(argv)
    require(args.output.parent.is_dir() and not args.output.exists() and not args.output.is_symlink(),
            "exclusive output in existing owned directory required")
    sys.path[:0] = ["/run/tools", str(Path(__file__).resolve().parents[2])]
    from rpcs3_assist_probe import player_snapshot, process_identity
    from rpcs3_transition_state import verify_peer
    from rpcs3ctl import PineClient
    from read_lair_player_reference import read_player_candidates
    report = dict(time=time.time(), qualified=False, phase=args.phase,
                  process=[args.pid, args.start_ticks], observations=[])
    try:
        identity = (args.pid, args.start_ticks)
        require(process_identity() == identity, "owned process changed before PINE")
        verify_peer(28012, args.pid)
        client = PineClient(28012)
        require((client.query_string("uuid"), client.query_string("id"), client.query_string("game-version"))
                == (UUID, "NPUB31202", "01.24"), "wrong game executable")
        require(client.status()["status"] == "running", "native is not running")
        def owner():
            require(process_identity() == identity, "owned process changed")
            _, guardian = player_snapshot(client, args.guardian)
            player = read_player_candidates(client, guardian, args.character)
            root = pointer(client.read("read32", 0x01ABC8AC), 0x9C)
            current = client.read_many([("read32", root + offset) for offset in (0x90, 0x94, 0x98)])
            require(current[1:] == [args.current_hash, args.current_index], "actual Current hash/index changed")
            native_state = pointer(client.read("read32", 0x01A1DC80), 0x1110)
            packed_map = client.read("read32", native_state + 0x110C)
            require(packed_map != ABSENT and (packed_map >> 3) & 0x3F == 4,
                    "actual native map is outside Council's installed map4")
            result = dict(guardian=guardian, player=player, director=root, current=current,
                          native_state=native_state, packed_map=packed_map)
            report["observations"].append(result)
            return result
        before = owner()
        reader = Reader(client)
        report["native"] = observe(reader, ACTOR if args.phase == "actor" else NULL)
        require(owner() == before, "owned player or Current changed during read")
        report.update(qualified=True, calls=reader.calls, values=reader.values)
    except Exception as error:
        report["refusal"] = str(error)
    with args.output.open("x") as stream:
        json.dump(report, stream, indent=2)
        stream.write("\n")
    print(json.dumps(dict(qualified=report["qualified"], output=str(args.output))))
    return 0 if report["qualified"] else 1


if __name__ == "__main__":
    raise SystemExit(main())
