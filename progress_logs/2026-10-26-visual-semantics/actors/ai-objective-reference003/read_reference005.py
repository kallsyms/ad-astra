#!/usr/bin/env python3
"""Read the exact Refinery objective22/20 reference and member goal state.

Content resource roots, large actors, and entity records remain distinct roles.
Only bounded PINE reads; no guest calls, writes, input, or locomotion inference.
"""
import argparse
import importlib.util
import json
from pathlib import Path
import struct
import sys
import time

sys.path.insert(0, "/run/tools")
UUID = "PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a"
ABSENT = 0xFFFFFFFF
KEY = "4c63792c"
PARENTS = {20: (0x80CB9297, 1452, 0x80800688),
           22: (0x80CB9299, 2420, 0x80800688)}
EXPECTED_SETS = {20: (113,), 22: (134, 135)}


class ObservationRefused(RuntimeError):
    def __init__(self, message, partial):
        super().__init__(message)
        self.partial = partial


def require(condition, message):
    if not condition:
        raise RuntimeError(message)


def arena(address, size=4):
    require(address % 4 == 0 and 0x60000000 <= address <= 0x68000000 - size,
            "source-derived address outside component arena")
    return address


def words(client, address, count):
    return client.read_many([("read32", address + 4 * i) for i in range(count)])


def resolve_handle(client, handle):
    """Registered-slot arithmetic shared by the qualified catalog/Count reader.

    A sensor begins with its schema identity, not a component header; do not
    invent a component+14 generation field for that distinct native structure.
    The caller retains and rechecks the full referring handle and typed identity.
    """
    require(0 <= handle < ABSENT, "absent/invalid registered handle")
    root = client.read("read32", 0x01896D50)
    require(root % 4 == 0 and 0x10000 <= root < 0x70000000, "resource root unsupported")
    tables = client.read("read32", root)
    require(tables % 4 == 0 and 0x10000 <= tables < 0x70000000, "resource table unsupported")
    # Native srawi/srwi/or/and preserves signed-bank selection. Runtime
    # storage still has the same arena bound; this does not admit definitions.
    signed = handle if handle < 0x80000000 else handle - 0x100000000
    shifted = (signed >> 13) & ABSENT
    bank = shifted & ((shifted >> 18) | 0x3FF)
    table = tables + bank * 64
    data, size, mask = client.read_many([("read32", table + i) for i in (0x10, 0x30, 0x34)])
    require(0 < size <= 1 << 20, "registered slot size unsupported")
    slot = arena(data + (handle & 0x1FFF) * size, 12)
    return arena((slot - (client.read("read32", slot + 8) & mask)) & ABSENT)


def reference(blob, offset=0):
    return dict(Registry=int.from_bytes(blob[offset:offset + 4], "big"),
                Family=struct.unpack_from(">b", blob, offset + 4)[0],
                Index=struct.unpack_from(">h", blob, offset + 6)[0])


def authority(blob):
    """Native inline124 descriptor offsets; exclude structure padding/tails."""
    require(len(blob) == 0x7C, "complete F1 authority required")
    u = lambda offset: int.from_bytes(blob[offset:offset + 4], "big")
    tags, counts = u(0x10), u(0x2C)
    require(tags <= 6 and counts <= 8, "native inline vector capacity exceeded")
    return dict(AIObjective=reference(blob), Unknown08=reference(blob, 8),
                Unknown10=[u(0x14 + i * 4) for i in range(tags)],
                DesiredMemberCounts=list(struct.unpack_from(">" + "h" * counts, blob, 0x30)),
                MemberSelection=list(struct.unpack_from(">4b", blob, 0x40)),
                Generation=u(0x44), SpawnSeed=u(0x48), Unknown4C=u(0x4C),
                PlacementSource=reference(blob, 0x50), Unknown58=reference(blob, 0x58),
                Unknown60=u(0x60), Unknown64=u(0x64),
                Unknown68=struct.unpack_from(">i", blob, 0x68)[0],
                ObjectiveAttachment=struct.unpack_from(">i", blob, 0x6C)[0],
                Unknown70=u(0x70), Unknown74=struct.unpack_from(">b", blob, 0x74)[0],
                Unknown75=struct.unpack_from(">b", blob, 0x75)[0], Unknown78=u(0x78))


def without_reference(value):
    return {k: v for k, v in value.items() if k != "AIObjective"}


def sample(client, binding, **dependencies):
    raw = dict(start_unix=time.time(), writes=0, inputs=0)
    try:
        return _sample(client, binding, raw=raw, **dependencies)
    except Exception as error:
        raise ObservationRefused(str(error), raw) from error


def _sample(client, binding, *, catalog, resolve, read_squad, process_identity,
            verify_peer, player_snapshot, cache_snapshot, living_reader, raw):
    pid = binding["pid"]
    identity = tuple(binding["process"]) if "process" in binding else process_identity()
    require(identity[0] == pid, "owned native PID differs")
    guardian = binding.get("guardian")

    def context():
        nonlocal guardian
        verify_peer(28012, pid)
        require(process_identity() == identity and client.query_string("uuid") == UUID
                and client.status()["status"] == "running", "native process/executable changed")
        outer = client.read("read32", 0x01ABC8AC)
        require(0x10000 <= outer < 0x70000000 and outer % 4 == 0,
                "unsupported native Current root")
        require(client.read("read32", outer + 0x90) == 152, "Refinery Current152 required")
        if guardian is None:
            _, guardian = player_snapshot(client)
        who = living_reader.living(client, guardian,
                                   player_snapshot=player_snapshot, cache_snapshot=cache_snapshot)
        return outer, who

    outer, who = context()
    raw.update(process=list(identity), guardian=who["owner"], living=who)
    if "player_identity" in binding:
        require({k: who[k] for k in living_reader.PLAYER_KEYS} == binding["player_identity"],
                "native player/HID/body lifetime changed")
    if "entry" in binding:
        entry, parent_entries, registry = binding["entry"], binding["parent_entries"], binding["activity_registry"]
    else:
        loaded = catalog(client)
        candidates = [e for e in loaded["sensors"]
                      if (e["key"], e["variant"], e["index"]) == (KEY, 1, 24)]
        require(len(candidates) == 1, "exactly one authored Refinery squad24 required")
        entry, registry = candidates[0], loaded["activity_registry"]
        parent_entries = {}
        for index in PARENTS:
            candidates = [e for e in loaded["sensors"]
                          if (e["key"], e["variant"], e["index"]) == (KEY, 3, index)]
            require(len(candidates) == 1, "both exact installed objective parents required")
            parent_entries[str(index)] = candidates[0]

    guards, changing_assignment_guards = [], []

    def guarded(address, count, *, assignment=False):
        value = words(client, address, count)
        target = changing_assignment_guards if assignment else guards
        target.append((address, value))
        return value

    def f1_handle(resource):
        # Exact0020f468: component compact index+10 -> component metadata
        # table01a1d580+8/+c -> full registered handle at entry+14.
        compact = guarded(resource + 0x10, 1)[0]
        data, stride = guarded(0x01A1D588, 2)
        require(0 < stride <= 1 << 20, "component metadata stride unsupported")
        row = arena(data + (compact & 0x1FFF) * stride, 0x18)
        return guarded(row + 0x14, 1)[0]

    def entry_guard(e, family, sense, auth):
        require(e["variant"] == family and e["sense_schema"] == sense and e["auth_schema"] == auth,
                "source sensor schema differs")
        base = resolve(client, e["resource_handle"])
        component_offset = e.get("component_offset", e["resource_address"] - base)
        require(0 <= component_offset <= 0x10000, "component offset outside bounded resource")
        resource = arena(base + component_offset, 0x108)
        sensor_handle = guarded(resource + 0x104, 1)[0]
        if "sensor_handle" in e:
            require(sensor_handle == e["sensor_handle"], "sensor full generation changed")
        sensor = resolve(client, sensor_handle)
        if "component_offset" not in e:
            require(sensor == e["sensor_address"], "catalog sensor moved during initial discovery")
        e.update(resource_address=resource, sensor_address=sensor,
                 component_offset=component_offset, sensor_handle=sensor_handle)
        header = guarded(resource, 3)
        if family == 1:
            require(f1_handle(resource) == e["resource_handle"], "full F1 resource generation changed")
        expected = [int(e["key"], 16), family << 24 | e["index"], int(sense, 16), int(auth, 16)]
        require(guarded(sensor, 4) == expected, "sensor full identity changed")
        require(guarded(sensor + 0x3C, 1) == [e["activity"]], "sensor map association changed")
        require(not client.read("read8", sensor + 0x15), "initial authority still pending")
        return resource, sensor, base, sensor_handle, header

    resource, sensor, base, sensor_handle, header = entry_guard(entry, 1, "80800357", "8080071e")
    require(header[1:] == [0x3E4, 0x808005A7], "F1 runtime class changed")
    bank_root = guarded(0x01917100, 3)
    offset = guarded(sensor + 0x28, 1)[0]
    bank = client.read("read16", sensor + 0x2C)
    require(0 <= bank <= 1024 and 0 < bank_root[2] <= 4096, "authority bank/stride unsupported")
    bank_address = (0x01917100 + bank_root[0] + bank * bank_root[2]) & ABSENT
    require(0x10000 <= bank_address < 0x70000000 - 0x34, "authority bank address unsupported")
    bank_pointer = guarded(bank_address + 0x30, 1)[0]
    address = arena((bank_pointer + offset) & ABSENT, 0x7C)
    native_words = words(client, address, 0x7C // 4)
    for index, value in enumerate(native_words):
        target = changing_assignment_guards if index * 4 in (0, 4) else guards
        target.append((address + index * 4, [value]))
    native_blob = b"".join(v.to_bytes(4, "big") for v in native_words)
    state = authority(native_blob)
    raw.update(entry=entry, authority_address=address, authority_raw_hex=native_blob.hex(), authority=state)
    ref = state["AIObjective"]
    require(ref["Registry"] == int(KEY, 16) and ref["Family"] == 3 and ref["Index"] in PARENTS,
            "foreign or undeclared AI objective reference")
    require(set(parent_entries) == {str(index) for index in PARENTS},
            "both captured parent lifetimes required")
    parents = {}
    for index, expected_header in PARENTS.items():
        e = parent_entries[str(index)]
        require((e["key"], e["variant"], e["index"]) == (KEY, 3, index)
                and e["activity"] == entry["activity"], "parent source/map binding changed")
        parent, parent_sensor, parent_base, parent_handle, parent_header = entry_guard(
            e, 3, "80800830", "808004fa")
        require(parent_header == list(expected_header), "objective definition changed")
        parents[index] = dict(resource=parent, sensor=parent_sensor, base=parent_base,
                              sensor_handle=parent_handle, header=parent_header)
    cached_words = guarded(resource + 0x340, 2, assignment=True)
    cached_words += guarded(resource + 0x348, 2)
    cached_blob = b"".join(v.to_bytes(4, "big") for v in cached_words)
    cached_ref = reference(cached_blob)
    selector, cached_attachment = struct.unpack_from(">ii", cached_blob, 8)
    require(cached_ref["Registry"] == int(KEY, 16) and cached_ref["Family"] == 3
            and cached_ref["Index"] in PARENTS, "foreign cached objective reference")
    require(selector == state["Unknown68"] == 6, "held authored selector6 differs")
    require(state["ObjectiveAttachment"] == cached_attachment == 4,
            "held attachment4 changed")
    if "authority" in binding:
        require(without_reference(state) == without_reference(binding["authority"]),
                "uncontrolled squad authority changed")
    require(state["DesiredMemberCounts"] == [5, 0], "qualified five-Dreg quota required")

    row_chains = {}
    own_pair = [entry["resource_handle"], resource - base]
    for index, metadata in parents.items():
        parent = metadata["resource"]
        relative = guarded(parent + 0x120, 1)[0]
        row_address = arena((parent + relative + 0x130 + 8 * 4) & ABSENT, 8)
        pair = guarded(row_address, 2, assignment=True)
        chain, seen = [], set()
        while pair[0] != ABSENT:
            require(len(chain) < 64 and tuple(pair) not in seen,
                    "objective row list cycle/cap exceeded")
            seen.add(tuple(pair))
            current_base = resolve(client, pair[0])
            require(pair[1] <= 0x10000, "objective member subobject offset unsupported")
            current = arena((current_base + pair[1]) & ABSENT, 0x3E4)
            member_header = guarded(current, 3)
            require(member_header[1:] == [0x3E4, 0x808005A7],
                    "objective row member is not F1")
            require(f1_handle(current) == pair[0],
                    "objective row member full generation changed")
            chain.append(dict(handle=pair[0], offset=pair[1], resource=current))
            pair = guarded(current + 0x394, 2, assignment=True)
        matches = [item for item in chain if item["resource"] == resource]
        require(len(matches) <= 1, "squad occurs repeatedly in objective row")
        if matches:
            require([matches[0]["handle"], matches[0]["offset"]] == own_pair,
                    "row membership differs from full squad handle/subobject")
        row_chains[str(index)] = dict(address=row_address, chain=chain, linked=bool(matches))
    raw.update(parent_entries=parent_entries, parents=parents,
               cached_ref=cached_ref, cached_selector=selector,
               cached_attachment=cached_attachment, row_chains=row_chains)

    # 00212520 requests mode1 in00155c50. E23548 uses the selected key's
    # (start+reference.Index)*28 slot and mode1's additional12-byte tuple.
    registry_header = guarded(0x01917100, 3)
    registry_location = (0x01917100 + registry_header[0] +
                         registry * registry_header[2] + 0x30) & ABSENT
    registry_pointer = guarded(registry_location, 1)[0]
    require(0x10000 <= registry_pointer < 0x70000000 - 0x80000,
            "selected registry pointer unsupported")
    key_count = guarded(registry_pointer + 4, 1)[0]
    require(0 < key_count <= 64, "selected registry key count unsupported")
    keys = [guarded(registry_pointer + 8 + i * 20, 3) for i in range(key_count)]
    matching_keys = [item for item in keys if item[2] == int(KEY, 16)]
    require(len(matching_keys) == 1, "exact area-set registry key required")
    key_size, key_start, _ = matching_keys[0]
    require(135 < key_size <= 8192 and key_start + key_size <= 16384,
            "area-set source span unsupported")
    area_sets = {}
    for index in (113, 134, 135):
        location = registry_pointer + 0x510 + 28 * (key_start + index) + 12
        slot = guarded(location, 3)
        require(slot[0] != ABSENT and slot[1] <= 0x10000,
                "authored area-set mode1 binding unavailable")
        address = resolve(client, slot[0])
        area_sets[str(index)] = dict(slot=slot, address=address)
    selected_set = guarded(resource + 0x1D4, 1, assignment=True)[0]
    selected_slot = guarded(resource + 0x350, 1, assignment=True)[0]
    selected_indices = [int(index) for index, value in area_sets.items()
                        if value["slot"][0] == selected_set]
    require(len(selected_indices) == 1 or selected_set == ABSENT,
            "selected set does not match an exact declared objective area set")
    require(selected_slot in (ABSENT, 0, 1), "selected area slot outside exact two-set rows")
    selected_index = selected_indices[0] if selected_indices else None
    expected_indices = EXPECTED_SETS[cached_ref["Index"]]
    assignment_matches_row = (cached_ref == ref and 0 <= selected_slot < len(expected_indices) and
                              selected_index == expected_indices[selected_slot])
    raw.update(area_sets=area_sets, selected_area_set_handle=selected_set,
               selected_area_set_index=selected_index, selected_area_slot=selected_slot,
               assignment_matches_cached_row=assignment_matches_row)
    members = read_squad(client, entry)
    require(members["member_count"] == 5 and not members["unresolved"] and len(members["targets"]) == 5,
            "exact five-member allocation required")
    handles = sorted((t["actor_handle"], t["owner"]) for t in members["targets"])
    if "members" in binding:
        require(handles == [tuple(e) for e in binding["members"]], "same cohort lifetime changed")
    member_goals = []
    for target in members["targets"]:
        actor = arena(target["actor_address"], 0x28E0)
        # 00226008 receives actor+2280 and writes u16+68. 00223c2c
        # gates on substate+40. Accepted00225b4c writes actor+22c4/+22c8.
        request_and_pair = words(client, actor + 0x22C0, 3)
        companions = words(client, actor + 0x22CC, 5)
        flags = client.read("read16", actor + 0x22E8)
        target_bytes = [client.read("read8", actor + 0x22E0 + offset) for offset in range(3)]
        member_goals.append(dict(actor_handle=target["actor_handle"], owner=target["owner"],
                                 actor_address=actor, position=target["position"],
                                 outstanding_request=request_and_pair[0],
                                 accepted_target_pair=request_and_pair[1:],
                                 companions=companions, target_bytes=target_bytes,
                                 flags=flags, notification_mask4=bool(flags & 0x4)))
    raw["member_goals"] = member_goals
    clock = guarded(0x01AB6710, 1)[0]
    require(0x10000 <= clock < 0x70000000 - 0x20 and clock % 4 == 0,
            "native gameplay clock root unsupported")
    tick, label = client.read_many([("read32", clock + 12), ("read32", 0x0189B33C)])

    after_outer, after_who = context()
    require(after_outer == outer and all(after_who[k] == who[k] for k in living_reader.PLAYER_KEYS),
            "final native player/body/Current changed")
    member_goal_changed = False
    for target in member_goals:
        actor = target["actor_address"]
        actual = dict(outstanding_request=words(client, actor + 0x22C0, 1)[0],
                      accepted_target_pair=words(client, actor + 0x22C4, 2),
                      companions=words(client, actor + 0x22CC, 5),
                      target_bytes=[client.read("read8", actor + 0x22E0 + i) for i in range(3)],
                      flags=client.read("read16", actor + 0x22E8))
        member_goal_changed |= any(actual[key] != target[key] for key in actual)
    final_members = read_squad(client, entry)
    require(sorted((t["actor_handle"], t["owner"]) for t in final_members["targets"]) == handles,
            "late cohort lifetime changed")
    # All metadata, clocks, membership and late player reads precede these guards.
    for location, expected in guards:
        require(words(client, location, len(expected)) == expected, "non-atomic guarded read changed")
    require(client.read("read16", sensor + 0x2C) == bank and
            client.read("read16", 0x01A1DEC0) == registry,
            "authority bank/activity registry changed")
    require(resolve(client, entry["resource_handle"]) == base and
            resolve(client, sensor_handle) == sensor and
            all(resolve(client, parent_entries[str(index)]["resource_handle"]) == metadata["base"]
                and resolve(client, metadata["sensor_handle"]) == metadata["sensor"]
                for index, metadata in parents.items()),
            "resource compaction changed during complete observation")
    require(process_identity() == identity, "final process lifetime changed")
    verify_peer(28012, pid)
    # Ownership/generation/transport failures above always win. Only a failed
    # bracket of the known changing assignment/goal fields is discardable.
    require(all(words(client, location, len(expected)) == expected
                for location, expected in changing_assignment_guards),
            "assignment changed during observation")
    require(not member_goal_changed, "member goal changed during observation")
    raw.update(end_unix=time.time(), entry=entry, parent_entries=parent_entries,
               activity_registry=registry, authority_address=address,
               authority_raw_hex=native_blob.hex(), authority=state,
               cached_ref=cached_ref, cached_selector=selector, cached_attachment=cached_attachment,
               parents=parents, row_chains=row_chains,
               members=handles, member_positions=members, member_goals=member_goals,
               tick=tick, completed_buffer_sequence=label >> 16, living_after=after_who)
    return raw


def main():
    from rpcs3ctl import PineClient
    from rpcs3_assist_probe import player_snapshot, process_identity
    from rpcs3_sensor_catalog import catalog
    from rpcs3_squad_targets import read_squad
    from rpcs3_transition_state import verify_peer
    from rpcs3_vitals import snapshot as cache_snapshot
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--pid", required=True, type=int)
    parser.add_argument("--character", required=True)
    parser.add_argument("--binding", type=Path)
    parser.add_argument("--output", type=Path, required=True)
    parser.add_argument("--prepare", type=Path)
    args = parser.parse_args()
    require(not args.output.exists(), "preserve existing observation")
    binding = json.loads(args.binding.read_text()) if args.binding else {"pid": args.pid}
    require(binding["pid"] == args.pid, "binding PID differs")
    source = Path(__file__).with_name("object-timer-reader010.py")
    spec = importlib.util.spec_from_file_location("retained_living_reader", source)
    living_reader = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(living_reader)
    living_reader.CHARACTER = int(args.character, 16)
    try:
        result = sample(PineClient(28012), binding, catalog=catalog, resolve=resolve_handle,
                        read_squad=read_squad, process_identity=process_identity,
                        verify_peer=verify_peer, player_snapshot=player_snapshot,
                        cache_snapshot=cache_snapshot, living_reader=living_reader)
    except ObservationRefused as error:
        with args.output.open("x") as stream:
            json.dump(dict(qualified=False, error=str(error), partial=error.partial), stream, indent=2)
            stream.write("\n")
        raise
    with args.output.open("x") as stream:
        json.dump(result, stream, indent=2)
        stream.write("\n")
    if args.prepare:
        require(result["authority"]["AIObjective"] == result["cached_ref"] ==
                dict(Registry=int(KEY, 16), Family=3, Index=22) and
                result["authority"]["ObjectiveAttachment"] == result["cached_attachment"] == 4 and
                result["row_chains"]["22"]["linked"] and not result["row_chains"]["20"]["linked"],
                "prepare requires applied original objective22/row4 membership")
        binding = {k: result[k] for k in ("process", "guardian", "entry", "parent_entries",
                                         "activity_registry", "authority", "members")}
        binding.update(pid=args.pid, character=args.character,
                       player_identity={k: result["living"][k] for k in living_reader.PLAYER_KEYS})
        with args.prepare.open("x") as stream:
            json.dump(binding, stream, indent=2)
            stream.write("\n")
    print(json.dumps({"output": str(args.output), "objective": result["authority"]["AIObjective"],
                      "attachment": result["authority"]["ObjectiveAttachment"],
                      "cached_attachment": result["cached_attachment"], "linked": result["row_chains"],
                      "member_count": len(result["members"]), "tick": result["tick"]}))


if __name__ == "__main__":
    main()
