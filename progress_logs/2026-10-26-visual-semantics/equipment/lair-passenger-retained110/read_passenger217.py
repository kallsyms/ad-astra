#!/usr/bin/env python3
"""Read fixed F37 and F2 actor-backed entity parents; no writes."""

import argparse
import importlib.util
import json
from pathlib import Path
import struct
import sys
import time


ABSENT = 0xFFFFFFFF
UUID = "PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a"
KEY = 0x634863C2
MAX_BYTES = 131072
MAX_SECONDS = 3
COMPONENTS = {
    4: (2, 0x80CB8ED5, 0xA64, 0x80800904, 0x808005D9, 0x80800868),
    6: (2, 0x80CB8ED9, 0xA64, 0x80800904, 0x808005D9, 0x80800868),
    21: (37, 0x80CB8EDA, 0x154, 0x80802B4D, 0x8080228D, 0x80802213),
}


def require(condition, message):
    if not condition:
        raise RuntimeError(message)


def pointer(address, size=4):
    require(address % 4 == 0 and 0x10000 <= address <= 0x80000000 - size,
            "typed pointer outside file/runtime address space")
    return address


def reference(values):
    packed = values[1]
    return dict(registry=f"{values[0]:08x}",
                family=struct.unpack(">b", bytes([packed >> 24]))[0],
                index=struct.unpack(">h", (packed & 0xFFFF).to_bytes(2, "big"))[0])


class Budget:
    def __init__(self, client):
        self.client = client
        self.deadline = time.monotonic() + MAX_SECONDS
        self.bytes = 0

    def __getattr__(self, name):
        return getattr(self.client, name)

    def read_many(self, operations):
        size = sum({"read8": 1, "read16": 2, "read32": 4, "read64": 8}[op] for op, _ in operations)
        require(time.monotonic() < self.deadline and self.bytes + size <= MAX_BYTES,
                "bounded sample byte/time budget exhausted")
        self.bytes += size
        values = self.client.read_many(operations)
        require(len(values) == len(operations), "incomplete typed read")
        return values

    def read(self, operation, address):
        return self.read_many([(operation, address)])[0]


class Read:
    def __init__(self, client):
        self.client = client
        self.guards = {}

    def values(self, operations, stable=True):
        result = self.client.read_many(operations)
        if stable:
            for operation, value in zip(operations, result):
                if operation in self.guards:
                    require(self.guards[operation] == value, "typed identity changed during read")
                self.guards[operation] = value
        return result

    def words(self, address, count, stable=True):
        pointer(address, count * 4)
        return self.values([("read32", address + 4 * i) for i in range(count)], stable)

    def word(self, address, stable=True):
        return self.words(address, 1, stable)[0]

    def recheck(self):
        pairs = list(self.guards.items())
        for start in range(0, len(pairs), 256):
            part = pairs[start:start + 256]
            require(self.client.read_many([op for op, _ in part]) == [value for _, value in part],
                    "retained source/lifetime bracket changed")


def resource(read, handle):
    require(0 <= handle < ABSENT, "invalid resource handle")
    root = pointer(read.word(0x01896D50))
    tables = pointer(read.word(root))
    shifted = ((handle if handle < 0x80000000 else handle - 0x100000000) >> 13) & ABSENT
    bank = shifted & ((shifted >> 18) | 0x3FF)
    require(bank <= 0x3FFF, "resource bank outside signed native range")
    table = pointer(tables + bank * 64, 64)
    data = pointer(read.word(table + 0x10))
    stride, mask = read.words(table + 0x30, 2)
    require(0 < stride <= 1 << 20, "resource slot stride invalid")
    slot = pointer(data + (handle & 0x1FFF) * stride, 12)
    return pointer((slot - (read.word(slot + 8) & mask)) & ABSENT)


def weak(read, address, diagnostic, preactivation=False):
    """Exact00bee188: counter plus full handle, independent of object body+14."""
    counter, handle = read.words(address, 2)
    row = dict(address=address, counter=counter, handle=handle)
    diagnostic.setdefault("weak_attempts", []).append(row)
    if handle == ABSENT:
        return ABSENT
    root = pointer(read.word(0x01896D4C), 0x14)
    base = pointer(read.word(root))
    stride = read.word(root + 0x10)
    bank = (handle >> 13) & (0x3FFF if handle & 0x80000000 else 0x3FF)
    require(0 < stride <= 4096, "weak registry stride unsupported")
    facade = pointer(read.word(pointer(base + bank * stride, 0x1C) + 0x18), 0x20)
    metadata = pointer(read.word(facade), 0x20)
    capacity = read.values([("read16", metadata + 0x1C)])[0]
    index = handle & 0x1FFF
    data = pointer(read.word(facade + 8))
    offset, counter_stride = read.words(facade + 0x18, 2)
    require(index < capacity <= 8192 and 0 < counter_stride <= 1 << 20,
            "weak reference capacity/stride unsupported")
    actual = read.word(pointer(data + offset + index * counter_stride))
    row.update(bank=bank, facade=facade, capacity=capacity, actual_counter=actual)
    if actual != counter and preactivation:
        row["resolver_absent"] = "native full generation mismatch; no entity resolved"
        return ABSENT
    require(actual == counter, "weak full generation counter differs")
    return handle


def f2_entity_owner(read, controller, diagnostic, preactivation=False):
    """Reuse route071's fixed F2+174 -> full actor+2c -> entity+30 path."""
    actor_handle = read.word(controller + 0x174)
    generation = read.word(controller + 0x108)
    retired = read.values([("read8", controller + 0x14C)])[0]
    row = dict(controller=controller, actor_handle=actor_handle,
               controller_generation=generation, retired=retired)
    diagnostic.setdefault("f2_actor_attempts", []).append(row)
    require(retired == 0, "F2 controller is retired")
    if actor_handle == ABSENT:
        require(preactivation, "active F2 actor is absent")
        row["resolver_absent"] = "native actor handle FFFFFFFF before activation"
        return ABSENT
    data, stride = read.words(0x01A1E168, 2)
    require(stride == 0x28E0, "F2 large actor stride differs")
    actor = pointer(data + (actor_handle & 0x1FFF) * stride, 0x34)
    actual, owner = read.words(actor + 0x2C, 2)
    row.update(actor=actor, actual_actor_handle=actual, entity_owner=owner)
    require(actual == actor_handle, "F2 full actor generation differs")
    require(owner != ABSENT, "F2 actor has no engine entity")
    return owner


def component_handle(read, body, diagnostic):
    """Exact0020f468: compact component metadata index to full resource token."""
    compact = read.word(body + 0x10)
    data, stride = read.words(0x01A1D588, 2)
    attempt = dict(component=body, compact=compact, data=data, stride=stride)
    diagnostic.setdefault("component_metadata_attempts", []).append(attempt)
    require(0x18 <= stride <= 1 << 20, "component metadata stride unsupported")
    # Native clrlwi limits this index to8192 entries; no occupancy/capacity claim.
    row = pointer(data + (compact & 0x1FFF) * stride, 0x18)
    token = read.word(row + 0x14)
    attempt.update(row=row, full_resource_token=token)
    return token


def registry_entries(read, saved=None):
    index = read.values([("read16", 0x01A1DEC0)])[0]
    header = read.words(0x01917100, 3)
    require(0 < index <= 1024 and 0 < header[2] <= 4096, "activity registry metadata invalid")
    registry = pointer(read.word(pointer(0x01917100 + header[0] + index * header[2], 0x34) + 0x30), 0x510)
    count = read.word(registry + 4)
    require(0 < count <= 64, "activity key capacity invalid")
    matches = [(i, read.words(registry + 8 + i * 20, 3)) for i in range(count)]
    matches = [(i, row) for i, row in matches if row[2] == KEY]
    require(len(matches) == 1, "one exact Walker registry required")
    key_index, key = matches[0]
    require(21 < key[0] <= 8192 and key[1] + key[0] <= 16384, "Walker resource span invalid")
    slots = {str(i): read.words(registry + 0x510 + (key[1] + i) * 28, 3) for i in COMPONENTS}
    result = dict(index=index, header=header, count=count, key_index=key_index, key=key, slots=slots)
    if saved is not None:
        require(result == saved, "exact registered Walker lifetime changed")
    return result


def entity(read, owner):
    require(owner != ABSENT, "missing entity owner")
    data, stride, capacity = read.words(0x01A1D9E8, 3)
    require(stride == 0xC0 and 0 < capacity <= 8192 and owner & 0x1FFF < capacity,
            "entity pool metadata differs")
    address = pointer(data + (owner & 0x1FFF) * stride, stride)
    flags = read.word(address + 4, stable=False)
    require(read.word(address + 12) == owner and not flags & 2, "entity full generation or retirement differs")
    parent = read.word(address + 0x2C, stable=False)
    position = read.words(address + 0x90, 3, stable=False)
    return dict(owner=owner, address=address, flags=flags, parent=parent, position_bits=position)


def sample(client, identity, source, saved=None):
    diagnostic = dict(writes=0, guest_calls=0, start_unix=time.time())
    budget = Budget(client)
    read = Read(budget)
    try:
        before = identity(budget)
        diagnostic["identity"] = before
        for address, expected in source["code_words"].items():
            require(read.word(int(address, 16)) == expected, "native source code word differs")
        registry = registry_entries(read, saved)
        diagnostic["registry"] = registry
        components = {}
        for index, expected in COMPONENTS.items():
            family, tag, definition_offset, definition_schema, sense_schema, auth_schema = expected
            handle, offset, _ = registry["slots"][str(index)]
            require(offset <= 1 << 20, "component view offset outside declared bound")
            body = pointer(resource(read, handle) + offset, 0x114 if index == 21 else 0xA24)
            prefix = read.words(body, 3)
            require(prefix == [tag, definition_offset, definition_schema], "exact installed component prefix differs")
            require(component_handle(read, body, diagnostic) == handle,
                    "component full resource generation differs")
            sensor_handle = read.word(body + 0x104)
            sensor = resource(read, sensor_handle)
            require(read.words(sensor, 4) == [KEY, family << 24 | index, sense_schema, auth_schema],
                    "exact sensor schema/key differs")
            require(read.word(sensor + 0x3C) == 2, "map association differs from installed Blast2")
            require(read.values([("read8", sensor + 0x15)], stable=False)[0] == 0, "initial authority still pending")
            components[str(index)] = dict(handle=handle, component=body, sensor_handle=sensor_handle, sensor=sensor)
        f37 = components["21"]
        body, sensor = f37["component"], f37["sensor"]
        definition = pointer(resource(read, 0x80CB8EDA) + 0x154, 0x50)
        carrier = read.words(definition + 0x44, 2)
        require(carrier == [KEY, 0x02000006], "separate authored carrier reference differs")
        offset = read.word(sensor + 0x28)
        bank = read.values([("read16", sensor + 0x2C)])[0]
        header = registry["header"]
        require(bank <= 1024 and offset < 1 << 20, "selected authority bank extent invalid")
        bank_pointer = pointer(0x01917100 + header[0] + bank * header[2], 0x34)
        authority_address = pointer(read.word(bank_pointer + 0x30) + offset, 12)
        authority = read.words(authority_address, 3, stable=False)
        cached = read.words(body + 0x108, 3, stable=False)
        diagnostic.update(components=components, definition_carrier=reference(carrier),
                          authority_address=authority_address, authority_words=authority,
                          cached_words=cached, authority_ref=reference(authority[1:]),
                          cached_ref=reference(cached[1:]), scalar_applied=authority[0] == cached[0])
        preactivation = (authority[0] == 0 and cached[0] == 0
                         and reference(authority[1:])["family"] == -1
                         and reference(cached[1:])["family"] == -1)
        diagnostic["preactivation_only"] = preactivation
        actors = {}
        for index in (4, 6):
            target = components[str(index)]["component"]
            requested = read.words(target + 0xA18, 2, stable=False)
            owner = f2_entity_owner(read, target, diagnostic, preactivation=preactivation)
            row = dict(component=target, requested_carrier=reference(requested),
                       requested_words=requested, entity_absent=owner == ABSENT)
            if owner != ABSENT:
                row["entity"] = entity(read, owner)
            actors[str(index)] = row
        diagnostic["actors"] = actors
        for row in actors.values():
            if "entity" in row:
                item = row["entity"]
                if item["parent"] != ABSENT:
                    row["parent_entity"] = entity(read, item["parent"])
        if not actors["4"]["entity_absent"] and not actors["6"]["entity_absent"]:
            diagnostic["engine_parent_matches_carrier"] = actors["4"]["entity"]["parent"] == actors["6"]["entity"]["owner"]
        require(read.words(authority_address, 3, stable=False) == authority
                and read.words(body + 0x108, 3, stable=False) == cached,
                "F37 authority/cache changed during observation")
        for index, row in actors.items():
            require(read.words(row["component"] + 0xA18, 2, stable=False) == row["requested_words"],
                    "F2 requested reference changed")
            if "entity" in row:
                require(read.word(row["entity"]["address"] + 0x2C, stable=False) == row["entity"]["parent"],
                        "engine parent changed during observation")
                require(not read.word(row["entity"]["address"] + 4, stable=False) & 2,
                        "observed actor entity retired during sample")
            if "parent_entity" in row:
                require(not read.word(row["parent_entity"]["address"] + 4, stable=False) & 2,
                        "observed parent entity retired during sample")
        # Fence all stable full tokens/counters after the last dynamic read.
        # A replacement after the first metadata bracket must refuse too.
        read.recheck()
        require(identity(budget) == before, "native process/player/current identity changed")
        diagnostic.update(qualified=True, bytes=budget.bytes, end_unix=time.time())
        return diagnostic
    except Exception as error:
        diagnostic.update(qualified=False, error=str(error), bytes=budget.bytes, end_unix=time.time(),
                          retained_typed_words=[dict(operation=op, address=address, value=value)
                                                for (op, address), value in read.guards.items()])
        return diagnostic


def load(path):
    spec = importlib.util.spec_from_file_location("f37_living014", path)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


def main():
    sys.path.insert(0, "/run/tools")
    from rpcs3ctl import PineClient
    from rpcs3_assist_probe import process_identity, player_snapshot
    from rpcs3_transition_state import verify_peer
    from rpcs3_vitals import snapshot as cache_snapshot
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--pid", required=True, type=int)
    parser.add_argument("--source", required=True, type=Path)
    parser.add_argument("--living-reader", required=True, type=Path)
    parser.add_argument("--binding", type=Path)
    parser.add_argument("--output", required=True, type=Path)
    args = parser.parse_args()
    process = process_identity()
    require(process[0] == args.pid, "owned process differs")
    living = load(args.living_reader)
    client = PineClient(28012)
    guardian = None
    saved = json.loads(args.binding.read_text()) if args.binding else None
    if saved:
        require(saved["identity"]["process"] == list(process), "binding process differs")
        guardian = saved["identity"]["guardian"]

    def identity(reader):
        nonlocal guardian
        verify_peer(28012, args.pid)
        require(process_identity() == process and reader.query_string("uuid") == UUID
                and reader.status()["status"] == "running", "native process/executable differs")
        current = pointer(reader.read("read32", 0x01ABC8AC), 0x94)
        require(reader.read("read32", current + 0x90) == 16, "owned Blast Current16 required")
        if guardian is None:
            guardian = player_snapshot(reader)[1]
        who = living.living(reader, guardian, player_snapshot=player_snapshot, cache_snapshot=cache_snapshot)
        return dict(process=list(process), guardian=guardian, current=current,
                    player={key: who[key] for key in living.PLAYER_KEYS})

    result = sample(client, identity, json.loads(args.source.read_text()), saved["registry"] if saved else None)
    with args.output.open("x") as output:
        json.dump(result, output, indent=2)
        output.write("\n")
    if not result["qualified"]:
        raise SystemExit(1)


if __name__ == "__main__":
    main()
