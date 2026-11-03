#!/usr/bin/env python3
"""Read one source-rooted vendor context and its fixed value attachment.

Source008/009 and member-addendum001 pin every followed link. Model candidates
are read only when their exact metadata occurs in the bounded component map.
Source010 additionally follows the named b179 component's handler/payload and
private wrapper. Embedded values stay raw; no pointer-shaped value is followed.
"""
import argparse
import hashlib
import json
import math
from pathlib import Path
import struct
import sys
import time

HEAD = 0x01B3A700
SCREEN_NODE = 0x360
ROOT_DESCRIPTOR = 0x018E62B0
HANDLER_DESCRIPTOR = 0x018E81D0
MODEL_DESCRIPTOR = 0x018E7230
RECEIVER_DESCRIPTOR = 0x018E71F0
ATTACHMENT_DESCRIPTOR = 0x018E81F0
VALUE_WRAPPER_DESCRIPTOR = 0x018E80B0
HANDLER_NAME = 0x3C4FBD18
ATTACHMENT_NAME = 0xE45F8C62
UUID = "PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a"
DESCRIPTORS = {
    ROOT_DESCRIPTOR: "0000000093cf0d52",
    HANDLER_DESCRIPTOR: "00000000c505857a",
    MODEL_DESCRIPTOR: "e95c1279eb6cd34a",
    RECEIVER_DESCRIPTOR: "5d257188802bd145",
    ATTACHMENT_DESCRIPTOR: "00000000b1790a3f",
    VALUE_WRAPPER_DESCRIPTOR: "00000000f22b48bf",
}
VTABLES = {
    ROOT_DESCRIPTOR: 0x013EF568,
    HANDLER_DESCRIPTOR: 0x013FA610,
    MODEL_DESCRIPTOR: 0x013F55A0,
    RECEIVER_DESCRIPTOR: 0x013F52D0,
    ATTACHMENT_DESCRIPTOR: 0x013FA690,
    VALUE_WRAPPER_DESCRIPTOR: 0x013EFF50,
}


def address(value, size=4):
    if (not isinstance(value, int) or value % 4 or value < 0x10000
            or size < 0 or value + size > 0xBFFFFE00):
        raise RuntimeError("invalid aligned guest span")
    return value


def signed32(value):
    return value - 0x100000000 if value & 0x80000000 else value


class BoundedMemory:
    def __init__(self, read_many, evidence):
        self.read_many = read_many
        self.evidence = evidence
        self.bytes = 0
        self.critical = {}

    def words(self, base, count=1, *, critical=False):
        address(base, count * 4)
        if not 0 < count <= 256 or self.bytes + count * 4 > 65536:
            raise RuntimeError("read budget exceeded")
        locations = [base + 4 * index for index in range(count)]
        values = self.read_many([("read32", item) for item in locations])
        if len(values) != count:
            raise RuntimeError("short bounded read")
        self.bytes += count * 4
        self.evidence.append(dict(address=base, words=values, critical=critical))
        if critical:
            for location, value in zip(locations, values):
                if location in self.critical and self.critical[location] != value:
                    raise RuntimeError("UI identity changed within observation")
                self.critical[location] = value
        return values

    def word(self, base, *, critical=False):
        return self.words(base, critical=critical)[0]

    def object(self, pointer, *, named=False):
        address(pointer, 24)
        vtable = self.word(pointer, critical=True)
        descriptor = self.word(pointer + 8, critical=True)
        address(vtable)
        address(descriptor, 16)
        high, low = self.words(descriptor + 8, 2, critical=True)
        uid = f"{high:08x}{low:08x}"
        if descriptor in DESCRIPTORS and uid != DESCRIPTORS[descriptor]:
            raise RuntimeError("known descriptor UID differs from pristine source")
        if descriptor in VTABLES and vtable != VTABLES[descriptor]:
            raise RuntimeError("known object vtable differs from native construction")
        result = dict(address=pointer, vtable=vtable, descriptor=descriptor, uid=uid)
        if named:
            result["name_hash"] = f"{self.word(pointer + 0x14, critical=True):08x}"
        return result

    def finish(self):
        # Same structural identities must survive the whole traversal. Values
        # from changing animations/reference counts are deliberately not held.
        items = list(self.critical.items())
        for start in range(0, len(items), 256):
            batch = items[start:start + 256]
            values = self.read_many([("read32", location) for location, _ in batch])
            self.bytes += 4 * len(batch)
            if self.bytes > 65536:
                raise RuntimeError("final identity read budget exceeded")
            self.evidence.append(dict(recheck_addresses=[a for a, _ in batch], words=values))
            if values != [value for _, value in batch]:
                raise RuntimeError("UI identity changed before final recheck")


def capture_small_object(memory, pointer, size, role):
    """Preserve a source-sized object without interpreting embedded pointers."""
    before = time.time()
    values = memory.words(address(pointer, size), size // 4)
    return dict(address=pointer, size=size, role=role, before=before,
                after=time.time(), hex=b"".join(struct.pack(">I", word)
                                                for word in values).hex())


def inspect_attachment(memory, result):
    candidates = [item for item in result["component_objects"].values()
                  if item.get("name_hash") == f"{ATTACHMENT_NAME:08x}"]
    if len(candidates) != 1:
        raise RuntimeError("exactly one named vendor attachment required")
    component = candidates[0]
    if component["descriptor"] != ATTACHMENT_DESCRIPTOR:
        raise RuntimeError("vendor attachment name has the wrong class")
    pointer = component["address"]
    handler = memory.word(pointer + 0x54, critical=True)
    if handler != result["vendor_handler"]:
        raise RuntimeError("attachment references a different vendor handler")
    wrapper = memory.word(pointer + 0x5C, critical=True)
    inline_vtable, inline_owner = memory.words(pointer + 0x60, 2, critical=True)
    if (inline_vtable, inline_owner) != (0x013FA708, pointer):
        raise RuntimeError("vendor attachment inline interface differs")
    payload = memory.word(handler + 0x54, critical=True)
    observation = dict(component=component, handler=handler, payload=payload,
                       private_wrapper=wrapper, objects=[],
                       embedded_values_followed=False,
                       numeric_widget_binding_qualified=False)
    result["vendor_attachment"] = observation
    observation["objects"].append(capture_small_object(
        memory, pointer, 104, "b179 attachment; allocation01030d78"))
    observation["objects"].append(capture_small_object(
        memory, handler, 92, "c505 handler; allocation01030d04"))
    if payload:
        if memory.word(address(payload, 552), critical=True) != 0x013FA600:
            raise RuntimeError("vendor payload has the wrong source vtable")
        snapshot = capture_small_object(
            memory, payload, 552, "payload; allocation00880ec4/constructor008736e8")
        observation["objects"].append(snapshot)
        observation["payload_c8_value17_hex"] = snapshot["hex"][0xC8 * 2:0xD9 * 2]
    if wrapper:
        metadata = memory.object(address(wrapper, 108))
        if metadata["descriptor"] != VALUE_WRAPPER_DESCRIPTOR:
            raise RuntimeError("private value wrapper has the wrong class")
        observation["private_wrapper_metadata"] = metadata
        observation["objects"].append(capture_small_object(
            memory, wrapper, 108, "private f22b value wrapper; allocation008711f4"))
    observation["attachment_structure_qualified"] = True


def inspect(memory, result, *, attachment=False):
    roots, objects, handlers = [], {}, set()
    result.update(roots=roots, component_objects=objects)
    first, last = memory.words(HEAD, 2, critical=True)
    current, previous, seen = first, HEAD, set()
    total_components = 0
    while current != HEAD:
        if len(seen) >= 16 or current in seen:
            raise RuntimeError("screen list cycle or cap")
        address(current, 8)
        seen.add(current)
        next_node, prev_node = memory.words(current, 2, critical=True)
        if prev_node != previous:
            raise RuntimeError("screen list predecessor changed")
        screen = memory.object(address(current - SCREEN_NODE, 0x368))
        if screen["descriptor"] != ROOT_DESCRIPTOR:
            raise RuntimeError("screen list object is not the qualified root type")
        row = dict(screen=screen, collections=[], handler_addresses=[])
        roots.append(row)
        collection = memory.word(screen["address"] + 0x34, critical=True)
        collection_seen = set()
        while collection:
            if len(collection_seen) >= 4 or collection in collection_seen:
                raise RuntimeError("named collection cycle or cap")
            address(collection, 0x58)
            collection_seen.add(collection)
            parent = memory.word(collection + 8, critical=True)
            data = memory.word(collection + 0x4C, critical=True)
            count = memory.word(collection + 0x54, critical=True)
            if count > 256 or total_components + count > 512:
                raise RuntimeError("named component extent exceeds finite contract")
            total_components += count
            entries = memory.words(address(data, count * 4), count, critical=True) if count else []
            row["collections"].append(dict(address=collection, parent=parent,
                                           data=data, count=count, entries=entries))
            for pointer in entries:
                item = memory.object(pointer, named=True)
                objects[f"{pointer:08x}"] = item
                if item["name_hash"] == f"{HANDLER_NAME:08x}":
                    if item["descriptor"] != HANDLER_DESCRIPTOR:
                        raise RuntimeError("vendor handler name has the wrong class")
                    handlers.add(pointer)
                    row["handler_addresses"].append(pointer)
            collection = parent
        previous, current = current, next_node
    if previous != last:
        raise RuntimeError("screen list tail changed")
    if len(handlers) != 1:
        raise RuntimeError("exactly one named vendor handler required")
    result["vendor_handler"] = next(iter(handlers))
    candidates = []
    result["model_candidates"] = candidates
    for item in list(objects.values()):
        model = None
        if item["descriptor"] == RECEIVER_DESCRIPTOR:
            pointer = memory.word(item["address"] + 0x50, critical=True)
            if pointer:
                model = memory.object(pointer)
                if model["descriptor"] != MODEL_DESCRIPTOR:
                    raise RuntimeError("receiver model differs from its exact typecheck")
        elif item["descriptor"] == MODEL_DESCRIPTOR:
            model = item
        if model is not None:
            words = memory.words(model["address"] + 0xB0, 4, critical=True)
            values = [struct.unpack(">f", struct.pack(">I", x))[0] for x in words[2:]]
            candidates.append(dict(origin=item, model=model,
                                   validity_word=memory.word(model["address"] + 0x84, critical=True),
                                   rank=signed32(words[0]), maximum=signed32(words[1]),
                                   numeric_words=words[2:],
                                   numeric_floats=[value if math.isfinite(value) else None
                                                   for value in values],
                                   numeric_values_finite=all(math.isfinite(value) for value in values),
                                   role="candidate only; no destination/ownership attribution"))
    if attachment:
        inspect_attachment(memory, result)
    memory.finish()
    result["context_qualified"] = True
    result["numeric_widget_binding_qualified"] = False


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    for name in ("pid", "start-ticks", "guardian", "current", "character"):
        parser.add_argument("--" + name, required=True, type=lambda value: int(value, 0))
    parser.add_argument("--output", type=Path, required=True)
    parser.add_argument("--contract", type=Path, required=True)
    parser.add_argument("--contract-sha256", required=True)
    args = parser.parse_args()
    if args.output.exists() or not args.output.parent.is_dir() or args.output.is_symlink():
        raise RuntimeError("exclusive owned output required")
    sys.path.insert(0, "/run/tools")
    from rpcs3_assist_probe import process_identity
    from rpcs3_memory import referenced_player_transform
    from rpcs3_transition_state import verify_peer
    from rpcs3ctl import PineClient
    result = dict(time=time.time(), context_qualified=False, numeric_widget_binding_qualified=False,
                  process=[args.pid, args.start_ticks], raw_reads=[], owner_checks=[],
                  character_context=f"{args.character:016x}",
                  character_context_origin="external ordinary selected/request proof; native guard pins full Guardian generation")
    try:
        raw = args.contract.read_bytes()
        if hashlib.sha256(raw).hexdigest() != args.contract_sha256:
            raise RuntimeError("owned source contract hash changed")
        contract = json.loads(raw)
        if (contract.get("ELF_sha256") !=
                "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
                or not 32 <= len(contract.get("words", [])) <= 128):
            raise RuntimeError("unexpected native source contract")
        client = PineClient(28012)

        def identity():
            if process_identity() != (args.pid, args.start_ticks):
                raise RuntimeError("owned native process lifetime changed")
            verify_peer(28012, args.pid)
            if (client.query_string("uuid"), client.query_string("id"),
                    client.query_string("game-version"), client.status()["status"]) != (
                    UUID, "NPUB31202", "01.24", "running"):
                raise RuntimeError("native executable/readiness changed")
            actual = client.read_many([("read32", row["address"]) for row in contract["words"]])
            if actual != [row["word"] for row in contract["words"]]:
                raise RuntimeError("loaded native source words differ")
            players = client.read("read32", 0x01B28210)
            address(players, 0xA4C)
            camera_director = client.read("read32", 0x01B27FE8)
            address(camera_director, 0x3DC)
            index, mode = client.read_many([("read32", camera_director + offset)
                                           for offset in (0x348, 0x3D8)])
            camera = dict(director=camera_director, player_index=index, camera_mode=mode)
            result["owner_checks"].append(dict(camera=camera))
            if camera["player_index"] != 0 or camera["camera_mode"] not in (0, 4):
                raise RuntimeError("unsupported owned social/first-person camera context")
            transform = referenced_player_transform(client, players,
                                                    social=camera["camera_mode"] == 0)
            guardian = client.read("read32", transform - 0x90 + 0xC)
            director = client.read("read32", 0x01ABC8AC)
            current = client.read("read32", address(director) + 0x90)
            result["owner_checks"].append(dict(players=players, transform=transform,
                                               guardian=guardian, director=director, current=current))
            if guardian != args.guardian or current != args.current:
                raise RuntimeError("owned player or actual Tower context changed")
            if process_identity() != (args.pid, args.start_ticks):
                raise RuntimeError("native lifetime changed after source/owner reads")
            verify_peer(28012, args.pid)
            if client.query_string("uuid") != UUID or client.status()["status"] != "running":
                raise RuntimeError("native executable/readiness changed after owner read")

        identity()
        memory = BoundedMemory(client.read_many, result["raw_reads"])
        inspect(memory, result, attachment=True)
        identity()
        result["read_bytes"] = memory.bytes
    except Exception as error:
        result.update(context_qualified=False, refusal=type(error).__name__ + ": " + str(error))
    with args.output.open("x") as output:
        json.dump(result, output, indent=2, allow_nan=False)
        output.write("\n")
    print(json.dumps(dict(output=str(args.output), qualified=result["context_qualified"],
                          refusal=result.get("refusal"))))
    return 0 if result["context_qualified"] else 1


if __name__ == "__main__":
    raise SystemExit(main())
