#!/usr/bin/env python3
"""One bounded read-only snapshot of the native registered player-gear entries.

Fixed typed roots only. Every registered row is retained. Type0 entries retain
their component, owned entity and existing material-interface view, without
classifying any entry as the Character avatar. No guest calls or writes.
"""
import argparse
import hashlib
import json
from pathlib import Path
import signal
import struct
import time

ABSENT = 0xFFFFFFFF
REGISTRY = 0x01AB69C0
COMPONENT_POOL = 0x01A21CB0
ENTITY_POOL = 0x01A1D9E0
PLAYER_CACHE_REFERENCE = 0x01AB69A0
REGISTRY_CAPACITY = 79
MAX_CANDIDATES = 32
MAX_ENTITY_ROOTS = 16
MAX_BYTES = 196608
MAX_SECONDS = 3
CODE_GUARDS = {
    0x004C71CC: 0x909D0004,
    0x004C71D4: 0x90BD00AC,
    0x004C84B8: 0x80E3001C,
    0x002D43E0: 0x4BFFD731,
}


def pointer(value, size=4):
    if value % 4 or not 0x10000 <= value <= 0x70000000 - size:
        raise ValueError("unaligned or out-of-range typed pointer")
    return value


def packed(words):
    return b"".join(struct.pack(">I", value) for value in words)


class Read:
    def __init__(self, client):
        self.client = client
        self.deadline = time.monotonic() + MAX_SECONDS
        self.bytes = 0
        self.retained = {}

    def words(self, address, count):
        pointer(address, count * 4)
        if time.monotonic() >= self.deadline or self.bytes + count * 4 > MAX_BYTES:
            raise ValueError("snapshot deadline or byte limit")
        self.bytes += count * 4
        values = self.client.read_many(
            [("read32", address + index * 4) for index in range(count)])
        if len(values) != count:
            raise ValueError("incomplete typed read")
        for index, value in enumerate(values):
            location = address + index * 4
            if location in self.retained and self.retained[location] != value:
                raise ValueError("typed word changed during snapshot")
            self.retained[location] = value
        return values

    def word(self, address):
        return self.words(address, 1)[0]

    def recheck(self):
        items = sorted(self.retained.items())
        for offset in range(0, len(items), 256):
            batch = items[offset:offset + 256]
            if (time.monotonic() >= self.deadline
                    or self.bytes + 4 * len(batch) > MAX_BYTES):
                raise ValueError("final recheck deadline or byte limit")
            self.bytes += 4 * len(batch)
            values = self.client.read_many([("read32", address) for address, _ in batch])
            if values != [value for _, value in batch]:
                raise ValueError("retained typed metadata changed")


def pool(read, root, stride, diagnostic):
    header = read.words(root, 16)
    diagnostic.setdefault("pool_headers", {})[f"{root:08x}"] = header
    data, actual_stride, capacity, mask = header[2], header[3], header[4], header[9]
    if actual_stride != stride or not 1 <= capacity <= 8192:
        raise ValueError("unsupported typed pool metadata")
    if root == COMPONENT_POOL and (capacity != 8192 or header[6:10] != [
            4, 24, ABSENT, ABSENT]):
        raise ValueError("object pool differs from its native constructor")
    pointer(data, stride * capacity)
    return dict(root=root, header=header, data=data, stride=stride,
                capacity=capacity, mask=mask)


def resolve_object(read, metadata, handle, diagnostic, role):
    if handle == ABSENT or handle & 0x1FFF >= metadata["capacity"]:
        raise ValueError("object handle outside typed pool")
    slot = metadata["data"] + (handle & 0x1FFF) * metadata["stride"]
    slot_words = read.words(slot, 6)
    item = dict(role=role, token=handle, slot=slot, slot_words=slot_words)
    diagnostic.setdefault("object_attempts", []).append(item)
    fields = metadata["header"]
    counter_offset, counter_stride = fields[6], fields[7]
    if (counter_stride != metadata["stride"] or counter_offset % 4
            or not 0 <= counter_offset <= metadata["stride"] - 4):
        raise ValueError("unsupported object generation layout")
    counter = read.word(metadata["data"] + counter_offset
                        + (handle & 0x1FFF) * counter_stride)
    expected = registration_handle(fields[12], counter & fields[8], handle & 0x1FFF)
    item.update(counter=counter, pool_identity=fields[12], expected_token=expected)
    if expected != handle:
        raise ValueError("object pool full generation mismatch")
    address = pointer((slot - (slot_words[2] & metadata["mask"])) & ABSENT, 0x20)
    header = read.words(address, 8)
    item.update(resolved=address, prefix_words=header)
    return dict(address=address, header=header, slot=slot, slot_words=slot_words)


def resolve_component(read, metadata, handle, diagnostic):
    item = resolve_object(read, metadata, handle, diagnostic, "registered_player_component")
    header = item["header"]
    if header[5] != handle:
        raise ValueError("child component prefix token mismatch")
    return item


def entity_roots(read, metadata, head, diagnostic):
    result, seen = [], set()
    while head != ABSENT:
        if head in seen or len(result) >= MAX_ENTITY_ROOTS:
            raise ValueError("entity object-chain cycle or bound")
        seen.add(head)
        item = resolve_object(read, metadata, head, diagnostic, "entity_attachment_root")
        result.append(dict(token=head, **item))
        head = item["slot_words"][5]
    return result


def registration_handle(pool_identity, generation, index):
    # Exact00108b00..00108b38. The two forms retain distinct native pool IDs.
    if pool_identity & 0x40000000:
        return (0x80000000 | ((generation & 7) << 27)
                | ((pool_identity & 0x3FFF) << 13) | index)
    return (((generation & 0xFF) << 23)
            | ((pool_identity & 0x3FF) << 13) | index)


def snapshot(client, identity, diagnostic=None):
    diagnostic = {} if diagnostic is None else diagnostic
    before = identity()
    diagnostic['identity_before'] = before
    read = Read(client)
    if read.words(0x004C71CC, 3) != [0x909D0004, 0x38C0007F, 0x90BD00AC]:
        raise ValueError("common updater source differs")
    for address, expected in CODE_GUARDS.items():
        if read.word(address) != expected:
            raise ValueError("native code guard differs")
    registry = read.words(REGISTRY, 16)
    diagnostic['registry_words'] = registry
    facade_address, data, stride, capacity = registry[0], registry[2], registry[3], registry[4]
    counter_offset, counter_stride = registry[6], registry[7]
    if (capacity != REGISTRY_CAPACITY or not 12 <= stride <= 64
            or counter_stride != stride or counter_offset < 8
            or counter_offset + 4 > stride):
        raise ValueError("unsupported registry extent or counter layout")
    pointer(data, capacity * stride)
    facade = read.words(facade_address, 8)
    diagnostic['facade_words'] = facade
    free_count, facade_capacity = facade[6] >> 16, facade[6] & 0xFFFF
    if (facade[0] != data or facade[4] != stride or facade_capacity != capacity
            or not 0 <= free_count <= capacity):
        raise ValueError("registry facade and payload disagree")
    bitset = read.words(facade[2], 3)
    diagnostic['bitmap_descriptor'] = bitset
    bitmap = read.words(bitset[2], (capacity + 31) // 32)
    diagnostic['bitmap_words'] = bitmap
    enabled = [index for index in range(capacity)
               if bitmap[index // 32] & (1 << (index % 32))]
    if (len(enabled) != capacity - free_count
            or bitmap[-1] >> (capacity % 32)):
        raise ValueError("registry count or bitmap mismatch")
    components = pool(read, COMPONENT_POOL, 0x18, diagnostic)
    entities = pool(read, ENTITY_POOL, 0xC0, diagnostic)
    cache_reference = read.word(PLAYER_CACHE_REFERENCE)
    records, candidates, seen, owned_roots = [], [], set(), {}
    for index in enabled:
        location = data + index * stride
        kind, token = read.words(location, 2)
        counter = read.word(data + counter_offset + index * counter_stride)
        record = dict(index=index, address=location, registration_type=kind,
                      token=token, counter=counter)
        records.append(record)
        diagnostic.setdefault("registered_records", []).append(record)
        if kind != 0:
            continue
        if len(candidates) >= MAX_CANDIDATES or token in seen:
            raise ValueError("candidate bound or duplicate registered component")
        seen.add(token)
        component = resolve_component(read, components, token, diagnostic)
        address, header = component["address"], component["header"]
        body = read.words(address, 0x230 // 4)
        expected_registration = registration_handle(registry[12], counter, index)
        if body[:8] != header or body[0x228 // 4] != expected_registration:
            raise ValueError("registration back-reference differs")
        owner = header[7]
        if owner == ABSENT or owner & 0x1FFF >= entities["capacity"]:
            raise ValueError("component entity owner outside typed pool")
        entity_address = entities["data"] + (owner & 0x1FFF) * entities["stride"]
        entity_header = read.words(entity_address, 4)
        if entity_header[3] != owner:
            raise ValueError("entity full generation mismatch")
        object_head = read.word(entity_address + 0x3C)
        if owner not in owned_roots:
            owned_roots[owner] = entity_roots(read, components, object_head, diagnostic)
        roots = owned_roots[owner]
        root_by_token = {item["token"]: item for item in roots}
        if component["slot_words"][3] not in root_by_token:
            raise ValueError("registered component parent is outside owned entity chain")
        if body[(0x148 + 4) // 4] != token:
            raise ValueError("common updater component back-reference differs")
        view = body[(0x148 + 0xB8) // 4:(0x148 + 0xD0) // 4]
        material = dict(view_words=view, source_interface_guid="59deead8")
        initialized = bool((body[0x22C // 4] >> 16) & 0xFF)
        material["initialized_by_player_callback"] = initialized
        if not initialized:
            material["status"] = "uninitialized_cached_view"
        elif view[3] == ABSENT:
            material["status"] = "empty_cached_view"
        else:
            if view[3] not in root_by_token:
                raise ValueError("cached material root is outside owned entity chain")
            root = root_by_token[view[3]]
            if root["header"][0] & 2:
                raise ValueError("cached root fails native interface-query filter")
            material.update(status="cached_root_in_owned_entity_chain",
                            object_address=root["address"],
                            object_header=root["header"],
                            object_slot_words=root["slot_words"])
        candidates.append(dict(
            registry_index=index, registration_handle=body[0x228 // 4],
            component_token=token, component_address=address,
            entity_owner=owner, entity_address=entity_address,
            entity_header=entity_header, entity_object_head=object_head,
            entity_root_objects=roots, component_slot_words=component["slot_words"],
            component_words=body, component_sha256=hashlib.sha256(packed(body)).hexdigest(),
            common_cache_reference=body[(0x148 + 0xAC) // 4],
            common_model_handle=body[(0x148 + 0xB4) // 4],
            material_interface=material))
    read.recheck()
    after = identity()
    if after != before:
        raise ValueError("process or native identity changed")
    return dict(status="stable_registered_player_gear_snapshot_only",
                before=before, after=after, registry_words=registry,
                facade_words=facade, bitmap_descriptor=bitset, bitmap_words=bitmap,
                registered_records=records, player_candidates=candidates,
                component_pool=components, entity_pool=entities,
                global_player_cache_reference=cache_reference,
                bytes_read=read.bytes, writes=0, native_calls=0, inputs=0,
                ownership_limit="Every qualified type0 candidate is retained; none is identified as the Character avatar.")


def compare(before, after):
    if any(item.get("status") != "stable_registered_player_gear_snapshot_only"
           for item in (before, after)):
        raise ValueError("both inputs must be complete stable snapshots")
    if before["before"] != after["before"]:
        raise ValueError("comparison requires the same process/native identity")
    key = lambda item: (item["component_token"], item["entity_owner"],
                        item["registration_handle"])
    old = {key(item): item for item in before["player_candidates"]}
    new = {key(item): item for item in after["player_candidates"]}
    return [
        dict(component_token=item[0], entity_owner=item[1], registration_handle=item[2],
             change=("appeared" if item not in old else
                     "disappeared" if item not in new else
                     "changed" if old[item] != new[item] else "unchanged"))
        for item in sorted(old.keys() | new.keys())]


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--qualification", type=Path, required=True)
    parser.add_argument("--phase", choices=("before_preview", "after_preview"), required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    expected = json.loads(args.qualification.read_bytes())
    with args.output.open("x") as output:
        result = dict(status="refused_diagnostic_only", phase=args.phase,
                      writes=0, native_calls=0, inputs=0)
        try:
            from rpcs3_assist_probe import process_identity
            from rpcs3_transition_state import verify_peer
            from rpcs3ctl import PineClient
            client = PineClient(expected.get("port", 28012), timeout=0.3)

            def identity():
                if list(process_identity()) != [expected["pid"], expected["start_ticks"]]:
                    raise ValueError("tracked process lifetime differs")
                verify_peer(expected.get("port", 28012), expected["pid"])
                actual = dict(title=client.query_string("id"),
                              version=client.query_string("game-version"),
                              uuid=client.query_string("uuid"),
                              state=client.status()["status"])
                if (actual["title"] != "NPUB31202" or actual["version"] != "01.24"
                        or actual["uuid"] != expected["uuid"] or actual["state"] != "running"):
                    raise ValueError("native title/version/UUID/state differs")
                return dict(pid=expected["pid"], start_ticks=expected["start_ticks"], **actual)

            def expired(_signal, _frame):
                raise TimeoutError("bounded snapshot expired")
            signal.signal(signal.SIGALRM, expired)
            signal.setitimer(signal.ITIMER_REAL, MAX_SECONDS)
            result["diagnostic"] = {}
            result.update(snapshot(client, identity, result["diagnostic"]))
        except Exception as error:
            result["refusal"] = f"{type(error).__name__}: {error}"
        finally:
            signal.setitimer(signal.ITIMER_REAL, 0)
        output.write(json.dumps(result, indent=2) + "\n")
    print(json.dumps({key: result.get(key) for key in ("status", "phase", "refusal")}))


if __name__ == "__main__":
    main()
