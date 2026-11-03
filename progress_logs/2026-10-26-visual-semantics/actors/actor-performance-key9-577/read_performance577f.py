"""Qualify one installed key9 task recipient; no calls, controls or writes.

The task cache is joined through the exact authored input binding, not by
searching for a matching hash or accepting another component with the same type.
"""
import argparse
import hashlib
import json
from pathlib import Path
import struct
import sys
import time

sys.path.insert(0, "/run/tools")
import read_pilot577 as pilot

ABSENT = 0xFFFFFFFF
SOURCE_SHA = "e57a6c2757659cce38fbae6752753fe8b7ff315ff21cbb758307d51d3a3dd1b5"
UUID = pilot.UUID


def require(value, message):
    if not value:
        raise RuntimeError(message)


def signed(value):
    return value if value < 0x80000000 else value - 0x100000000


class ReadCoherenceMiss(RuntimeError):
    def __init__(self, mismatch):
        self.mismatch = mismatch
        super().__init__("transient task observation changed at " + hex(mismatch["address"]))


class Read(pilot.Read):
    def __init__(self, client):
        super().__init__(client)
        self.active_guards = []
        self.command_clocks = []
        self.transient_addresses = set()
        self.mismatches = []

    def u(self, address):
        return self.words(address, 1)[0]

    def transient_u(self, address):
        self.transient_addresses.add(address)
        return self.u(address)

    def transient_scalar(self, kind, address):
        self.transient_addresses.add(address)
        return self.scalar(kind, address)

    def active_word(self, owner):
        address = 0x01A21138 + ((owner & 8191) // 32) * 4
        mask = 1 << (owner & 31)
        value = self.words(address, 1, identity=False)[0]
        self.active_guards.append((address, mask, value))
        require(value & mask, "pilot entity is not active")
        return value

    def command_interface(self, address):
        raw = self.words(address, 6, identity=False)
        # Native287c88/94 initializes +4/+8 from12fc8c/2b9de8.
        # Keep those clock words as diagnostics. The key9 identity consists
        # of its vtable, full actor handle, and full payload handle/offset.
        identity = self.words(address, 1) + self.words(address + 0xC, 3)
        require(identity == [raw[0], *raw[3:]], "command identity changed during read")
        self.command_clocks.append((address + 4, raw[1:3]))
        return identity

    def recheck(self):
        # Full identity/source comparisons remain exact. Only the named task
        # observations can cause a bounded whole read-only requalification.
        guards = [(kind, address, value) for kind, address, value in self.scalar_guards]
        guards += [("words", address, value) for address, value in self.guards]
        for kind, address, expected in guards:
            observed = (pilot.words(self.client, address, len(expected)) if kind == "words"
                        else self.client.read(kind, address))
            if observed != expected:
                mismatch = dict(kind=kind, address=address, expected=expected, observed=observed)
                self.mismatches.append(mismatch)
                if address in self.transient_addresses:
                    raise ReadCoherenceMiss(mismatch)
                raise RuntimeError("identity/source changed at " + hex(address))
        for address, mask, before in self.active_guards:
            after = pilot.words(self.client, address, 1)[0]
            self.journal.append(dict(kind="active_bitmap_recheck", address=address,
                                     mask=mask, before=before, after=after))
            # Native C9B70C consumes this allocation's bit. Neighboring
            # allocations share the word and are not this identity predicate.
            require(before & mask == after & mask and after & mask,
                    "pilot target active bit changed at " + hex(address))
        for address, before in self.command_clocks:
            after = pilot.words(self.client, address, 2)
            self.journal.append(dict(kind="command_clock_diagnostic", address=address,
                                     before=before, after=after, identity_guard=False))

    def half(self, address):
        return self.scalar("read16", address)

    def byte(self, address):
        return self.scalar("read8", address)

    def resource(self, handle, *, installed=False):
        require(handle not in (0, ABSENT), "absent full resource reference")
        root = pilot.pointer(self.u(0x01896D50), installed=True)
        tables = pilot.pointer(self.u(root), installed=True)
        shifted = signed(handle) >> 13
        bank = shifted & (((shifted & ABSENT) >> 18) | 0x3FF)
        table = pilot.pointer(tables + bank * 64, 64, installed=True)
        data, stride, mask = [self.u(table + n) for n in (0x10, 0x30, 0x34)]
        require(0 < stride <= 1 << 20, "resource pool stride differs")
        slot = pilot.pointer(data + (handle & 8191) * stride, 12, installed=installed)
        return pilot.pointer((slot - (self.u(slot + 8) & mask)) & ABSENT,
                             installed=installed)

    def interface_records(self, definition, guid):
        # Native284e28/2049e0. This is the authored interface GUID namespace.
        table = pilot.pointer(definition + 0x1C, 0x20, installed=True)
        seed, capacity, relative = self.words(table, 3)
        require(0 < capacity <= 4096 and not capacity & (capacity - 1),
                "interface hash capacity differs")
        value = ((guid ^ seed) + (guid << 4)) & ABSENT
        value ^= value >> 10
        value = (value + (value << 7)) & ABSENT
        value ^= value >> 13
        index = value & (capacity - 1)
        for _ in range(capacity):
            bucket = pilot.pointer(table + relative + 0x18 + index * 8, 8, installed=True)
            key = self.u(bucket)
            first, packed = self.half(bucket + 4), self.half(bucket + 6)
            if key == guid:
                count = packed & 0x7FFF
                require(first < 0x8000 and 0 < count <= 64,
                        "interface export range differs")
                start = table + self.u(table + 0x10) + 0x20 + first * 28
                pilot.pointer(start, count * 28, installed=True)
                return [start + n * 28 for n in range(count)]
            if not packed & 0x8000:
                return []
            index = (index + 1) & (capacity - 1)
        raise RuntimeError("interface hash did not terminate")


def linked_component(read, entity, owner, global_cell, type_object, guid, expected_definition):
    require(read.u(global_cell) == type_object, "runtime class object global changed")
    type_id = read.u(type_object)
    require(type_id not in (0, ABSENT), "runtime class is not initialized")
    data, stride, mask = [read.u(n) for n in (0x01A21CB8, 0x01A21CBC, 0x01A21CD4)]
    require(0 < stride <= 1 << 20, "component group stride differs")
    handle = read.u(entity + 0x3C)
    seen, matches = set(), []
    while handle != ABSENT:
        require(handle not in seen and len(seen) < 64, "component group cycle/bound")
        seen.add(handle)
        slot = pilot.pointer(data + (handle & 8191) * stride, 0x18)
        group = pilot.pointer((slot - (read.u(slot + 8) & mask)) & ABSENT, 0x20)
        following = read.u(slot + 0x14)
        if not read.u(group) & 2:
            definition = read.resource(read.u(group + 4), installed=True) + read.u(group + 8)
            for record in read.interface_records(definition, guid):
                if read.u(record + 0xC) != type_id:
                    continue
                address = pilot.pointer(read.resource(handle) + read.u(record + 4), 0x20)
                if read.words(address, 3) != expected_definition:
                    continue
                self_handle = read.u(address + 0x14)
                require(self_handle not in (0, ABSENT) and read.resource(self_handle) == address
                        and read.u(address + 0x1C) == owner,
                        "component full self-reference/address/owner changed")
                matches.append((self_handle, address))
        handle = following
    require(len(matches) == 1, "exact installed component absent or ambiguous")
    return dict(handle=matches[0][0], address=matches[0][1], runtime_type_id=type_id)


def pending_graph(read, actor):
    require(read.u(actor + 0x1C) == 0x80D1A832, "actual actor AI interface differs")
    selected = read.u(actor + 0x20)
    result = dict(actor_selector=selected, loaded_global=None)
    if selected == 0x811C9DC5:
        root = read.u(0x01A1DF60)
        selected = None
        if root:
            handle = read.u(pilot.pointer(root, 8) + 4)
            if handle != ABSENT:
                base = read.resource(handle, installed=True)
                selected = read.u(base + 0xA8)
                result["loaded_global"] = dict(root=root, handle=handle, address=base)
        if selected is None:
            selected = read.u(0x01A1DF68 + 0xA8)
            result["default_global"] = 0x01A1DF68
    require(selected == 0xCBFDCA32, "effective pending-command input differs")
    result["effective_selector"] = selected
    # Installed source577 pins this exact interface/name/graph and native predicate.
    interface = read.resource(0x80D1A832, installed=True)
    require(read.half(interface + 0x10) == 116 and read.u(interface + 0x40) == 0x80D1AD6D,
            "installed AI fallback/compiled graph differs")
    return result


def recipient(read, actuator, mode):
    actor, owner = actuator["actor"], actuator["entity_owner"]
    entity = actuator["root"]["chain"][0]["address"]
    graph = pending_graph(read, actor)
    parent = linked_component(read, entity, owner, 0x018F2358, 0x01BD8938,
                              0xF14A44EC, [0x809DCB91, 0x39C, 0x80802639])
    child = linked_component(read, entity, owner, 0x018F1B6C, 0x01BD0338,
                             0x4061480D, [0x809DC5FB, 0x67C, 0x808020D9])
    task = linked_component(read, entity, owner, 0x018DF4E8, 0x01AB4EC0,
                            0xA5A47448, [0x809DCA9A, 0x350, 0x80800610])
    require(read.u(0x018C1170) == parent["runtime_type_id"]
            and read.u(0x018C06C0) == child["runtime_type_id"],
            "performance parent/child registry alignment changed")
    p, c = parent["address"], child["address"]
    require(read.u(p + 0x2AC) == 1, "pilot performance category count differs")
    category = pilot.pointer(p + signed(read.u(p + 0x2B0)) + 0x2D0, 24)
    binding = read.words(category, 6)
    require(binding[2] == 0x809DD80E
            and read.resource(binding[3]) + binding[4] == c,
            "actual category0 does not bind exact child")
    metadata = read.resource(binding[2], installed=True)
    methods = metadata + signed(read.u(metadata + 0x10))
    require(read.words(methods + 0x28, 2) == [0x01885E98, 0]
            and read.words(0x01885E98, 2) == [0x00C9B70C, 0x01891798],
            "actual child method2/adjustment differs")
    count, relative = read.words(c + 0x254, 2)
    require(count == 13, "installed task count differs")
    task_row = pilot.pointer(c + signed(relative) + 0x268 + 6 * 56, 56)
    cache = read.words(task_row + 0x2C, 2)
    require(cache[0] not in (0, ABSENT) and read.resource(cache[0]) + cache[1] == task["address"],
            "task6 initialized cache differs from exact authored object")
    current_task = signed(read.transient_u(c + 0x31C))
    active = read.active_word(owner)
    require(current_task == (-1 if mode == "idle" else 6), "current task is not the required idle/task6 state")
    processing_mask = read.transient_scalar("read64", actor + 0x1E70)
    if mode == "active":
        require(processing_mask & 1, "effective graph input0 is not admitted")
        runtime = actuator["controller"] + 0x180
        cursor, total = read.transient_u(runtime + 8), read.transient_u(runtime + 0x10)
        require(cursor == 0 and total == 1, "single executable key9 is not current")
        interface_words = read.command_interface(runtime + 0x820)
        require(interface_words[0] == 0x013E7478 and interface_words[1] == actuator["actor_handle"],
                "current command key9 vtable/full actor differs")
        payload = read.resource(interface_words[2]) + interface_words[3] + 0x10
        require(read.words(payload, 3) == [0x07EBF354, 0x5783B29A, 0x811C9DC5],
                "actual native key9 category/task body differs")
    result = dict(parent=parent, child=child, task=task, category_binding=binding,
                task_row=task_row, task_cache=cache, current_task=current_task,
                active_word=active, graph=graph, processing_mask=processing_mask)
    if mode == "active":
        result["command_identity"] = interface_words
    return result


def sample(client, binding, generation, source, mode="idle", partial=None):
    from rpcs3_assist_probe import process_identity, player_snapshot
    from rpcs3_transition_state import verify_peer
    from read_lair_player_reference import read_player_candidates
    identity = tuple(binding["process"])
    require(process_identity() == identity, "owned native process changed")
    verify_peer(28012, identity[0])
    require(client.query_string("uuid") == UUID and client.status()["status"] == "running",
            "supported running native required")
    started = time.time()
    read = Read(client)
    partial = {} if partial is None else partial
    partial["reads"] = read.journal
    partial["coherence_mismatches"] = read.mismatches
    for row in source["native_spans"]:
        address = int(row["start"], 16)
        raw = bytes.fromhex(row["raw_hex"])
        expected = list(struct.unpack(">" + "I" * (len(raw) // 4), raw))
        observed = read.words(address, len(expected))
        # These two registry IDs are initialized at startup; compare each to
        # its actual type object in recipient(), preserving other source words.
        for index, (actual, word) in enumerate(zip(observed, expected)):
            if address + index * 4 not in (0x018C06C0, 0x018C1170):
                require(actual == word, "native task consumer source differs")
    player, guardian = player_snapshot(client, binding.get("guardian"))
    candidates = read_player_candidates(client, guardian, int(binding["character"], 16))
    f12 = read.resource(read.u(candidates["player_row"] + 0x50))
    require(read.u(f12 + 8) == 0x8080295E
            and read.scalar("read64", f12 + 0x180) == int(binding["character"], 16),
            "received selected character differs")
    director = read.u(0x01ABC8AC)
    require(read.u(pilot.pointer(director) + 0x90) == 144, "actual Current144 required")
    registry, slot = pilot.selected_registry(read)
    actuator = pilot.pilot(read, slot, registry, 0, generation, "present",
                           command_count=0 if mode == "idle" else 1)
    found = recipient(read, actuator, mode)
    partial["first_walk_diagnostic_only"] = dict(actuator=actuator, recipient=found)
    read.recheck()
    # Reconstruct all recipient/lifetime joins after the complete dynamic reads.
    final = Read(client)
    partial["final_reads"] = final.journal
    partial["final_coherence_mismatches"] = final.mismatches
    last_registry, last_slot = pilot.selected_registry(final)
    require(last_registry == registry, "late selected registry changed")
    last_actuator = pilot.pilot(final, last_slot, last_registry, 0, generation, "present",
                                command_count=0 if mode == "idle" else 1)
    last = recipient(final, last_actuator, mode)
    require(all(last_actuator[k] == actuator[k] for k in
                ("actor_handle", "entity_owner", "actor", "controller", "sensor_handle", "generation"))
            and last_actuator["root"]["chain"] == actuator["root"]["chain"]
            and all(last[k] == found[k] for k in found if k != "active_word"),
            "late pilot/task/interface lifetime changed")
    final.recheck()
    require(process_identity() == identity and player_snapshot(client, guardian)[1] == guardian,
            "final native/player lifetime changed")
    finished = time.time()
    result = dict(qualified=True, source_sha256=SOURCE_SHA, started_unix=started,
                  finished_unix=finished, finished_unix_milli=int(finished * 1000),
                  process=list(identity), character=binding["character"],
                  character_key=int(binding["character"], 16), generation=generation,
                  actor_handle=actuator["actor_handle"], owner=actuator["entity_owner"],
                  task_owner=actuator["entity_owner"], effective_graph=found["graph"]["effective_selector"],
                  task_index=6, current_task=found["current_task"], mode=mode,
                  actuator=actuator, recipient=found, player=player, registry=registry,
                  writes=0, controls=0, reads=read.journal + final.journal)
    return result


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--binding", type=Path, required=True)
    parser.add_argument("--source", type=Path, required=True)
    parser.add_argument("--generation", type=int, required=True)
    parser.add_argument("--mode", choices=("idle", "active"), default="idle")
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args(argv)
    require(args.output.parent.is_dir() and not args.output.exists(),
            "new output in a prepared directory required")
    from rpcs3ctl import PineClient
    result = dict(qualified=False, started_unix=time.time(), writes=0, controls=0)
    try:
        require(hashlib.sha256(args.source.read_bytes()).hexdigest() == SOURCE_SHA,
                "frozen native source577 changed")
        result = sample(PineClient(28012), json.loads(args.binding.read_text()), args.generation,
                        json.loads(args.source.read_text()), args.mode, result)
    except Exception as error:
        result["error"] = str(error)
        if isinstance(error, ReadCoherenceMiss):
            result["retryable_read_coherence"] = True
            result["coherence_mismatch"] = error.mismatch
    with args.output.open("x") as stream:
        json.dump(result, stream, indent=2)
        stream.write("\n")
    print(json.dumps({key: result.get(key) for key in ("qualified", "error", "finished_unix")}))
    return 0 if result["qualified"] else 1


if __name__ == "__main__":
    raise SystemExit(main())
