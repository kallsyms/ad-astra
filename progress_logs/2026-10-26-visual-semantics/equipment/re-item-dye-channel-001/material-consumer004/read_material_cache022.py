#!/usr/bin/env python3
"""One read-only continuation from a reviewed registered player-gear candidate.

Follows only its exact primary small-reference service, the known player-cache
cell, one owned inner-pool entry and the cached material setter. No guest calls,
writes, traversal of unrelated pools, or automatic avatar/part ownership label.
"""
import argparse
import json
from pathlib import Path
import signal

import read_player_gear_registry021 as gear

ABSENT = gear.ABSENT
REFERENCE_SERVICE = 0x019F2E38
CACHE_CELL = 0x01AB69A0
RESOURCE_ROOT = 0x01896D50
EXPECTED_METADATA = 0x80AA9A13
EXPECTED_CLASS = 0x80801B4F
MAX_PARTS = 16  # Diagnostic reader bound, not a universal native capacity.
CODE_GUARDS = {
    0x00116A98: 0x80631034,
    0x00116AA4: 0x8084FFF0,
    0x002D30D0: 0x38A00013,
    0x004C5F68: 0x38C00120,
    0x004C6830: 0x4BC421AD,
    0x004C6970: 0x80A3001C,
    0x00292FC0: 0x80C70038,
    0x0066D15C: 0x813E0020,
}


def arena(address, extent=4):
    gear.pointer(address, extent)
    if not 0x60000000 <= address <= 0x68000000 - extent:
        raise ValueError("typed allocation outside qualified arena")
    return address


def resource_bank(handle):
    if not 0 <= handle < ABSENT:
        raise ValueError("invalid resource handle")
    signed = handle - 0x100000000 if handle & 0x80000000 else handle
    shifted = (signed >> 13) & ABSENT
    return shifted & ((shifted >> 18) | 0x3FF)


def resource(read, handle, result):
    tables = read.word(gear.pointer(read.word(RESOURCE_ROOT)))
    table = gear.pointer(tables + resource_bank(handle) * 64, 64)
    data, stride, mask = (read.word(table + offset) for offset in (0x10, 0x30, 0x34))
    attempt = dict(handle=handle, table=table, data=data, stride=stride, mask=mask)
    result.setdefault("resource_attempts", []).append(attempt)
    if not 12 <= stride <= 0x100000 or stride % 4:
        raise ValueError("unsupported resource indirection stride")
    slot = arena(data + (handle & 0x1FFF) * stride, 16)
    words = read.words(slot, 4)
    resolved = arena((slot - (words[2] & mask)) & ABSENT, 0x20)
    attempt.update(slot=slot, slot_words=words, resolved=resolved)
    return attempt


def resource_type(read, item, result):
    flags = item["slot_words"][1] >> 16
    if flags & 0x4000:
        return ABSENT
    if flags & 0x10:
        return item["slot_words"][3]
    if flags & 0x80:
        klass = resource(read, item["slot_words"][3], result)
        return read.word(klass["resolved"] + 8)
    return ABSENT


def palette(read, handle, types, result):
    item = dict(input_handle=handle)
    if handle == ABSENT:
        return dict(**item, status="native_skip_absent")
    source = resource(read, handle, result)
    kind = resource_type(read, source, result)
    item.update(input_resource=source, input_type=kind)
    if kind == types["wrapper"]:
        child = read.word(source["resolved"] + 8)
        item["wrapper_child"] = child
        if child == ABSENT:
            return dict(**item, status="native_skip_empty_wrapper")
        source = resource(read, child, result)
        kind = resource_type(read, source, result)
        handle = child
    if kind != types["palette"]:
        return dict(**item, status="native_skip_other_type")
    prefix = read.words(source["resolved"], 3)
    category = prefix[2] >> 24
    if category >= 4:
        raise ValueError("palette category outside qualified four-entry consumer")
    return dict(**item, status="actual_palette", palette_handle=handle,
                palette_resource=source, palette_prefix=prefix, category=category)


def cache_entry(read, candidate, result):
    reference = candidate["common_cache_reference"]
    primary_count = read.word(REFERENCE_SERVICE + 0x30)
    result["reference"] = dict(id=reference, primary_count=primary_count)
    # The primary descriptor block ends at +1034; fallback indices start100.
    if not 1 <= reference <= primary_count <= 0x100:
        raise ValueError("small reference outside supported primary segment")
    slot = REFERENCE_SERVICE + 0x1034 + 8 * (reference - 1)
    pointer_cell, slot_aux = read.words(slot, 2)
    result["reference"].update(slot=slot, pointer_cell=pointer_cell, slot_aux=slot_aux)
    if pointer_cell != CACHE_CELL:
        raise ValueError("small reference is not the exact player-cache pointer cell")
    cache = arena(read.word(pointer_cell), 0xA0)
    prefix = read.words(cache - 16, 4)
    result["reference"].update(cache=cache, allocation_prefix=prefix)
    if prefix[0] + 1 != reference:
        raise ValueError("cache allocation reference index differs")
    header = read.words(cache + 0x10, 16)
    result["cache_pool"] = dict(header=header)
    facade, data, stride, capacity = header[0], header[2], header[3], header[4]
    counter_offset, counter_stride = header[6], header[7]
    if (capacity != 19 or not 0x124 <= stride <= 0x140 or stride % 4
            or counter_stride != stride or counter_offset < 0x120
            or counter_offset % 4 or counter_offset + 4 > stride
            or header[9] != 0):
        raise ValueError("player cache inner pool differs from native payload/capacity")
    arena(data, stride * capacity)
    facade_words = read.words(gear.pointer(facade), 8)
    free_count, facade_capacity = facade_words[6] >> 16, facade_words[6] & 0xFFFF
    if (facade_words[0] != data or facade_words[4] != stride
            or facade_capacity != capacity or not 0 <= free_count <= capacity):
        raise ValueError("inner-pool facade differs")
    bitmap_descriptor = read.words(gear.pointer(facade_words[2]), 3)
    bitmap = read.word(gear.pointer(bitmap_descriptor[2]))
    if bitmap >> capacity or bitmap.bit_count() != capacity - free_count:
        raise ValueError("inner-pool occupancy count differs")
    handle = candidate["common_model_handle"]
    index = handle & 0x1FFF
    if handle == ABSENT or index >= capacity or not bitmap & (1 << index):
        raise ValueError("model entry is absent or unoccupied")
    counter = read.word(data + counter_offset + index * counter_stride)
    expected = gear.registration_handle(header[12], counter & header[8], index)
    result["cache_pool"].update(facade_words=facade_words,
        bitmap_descriptor=bitmap_descriptor, bitmap=bitmap, handle=handle,
        index=index, counter=counter, expected_handle=expected)
    if handle != expected:
        raise ValueError("model entry full inner-pool generation differs")
    address = arena(data + index * stride, 0x120)
    words = read.words(address, 0x120 // 4)
    result["cache_entry"] = dict(address=address, words=words)
    return words


def receiver(read, candidate, result):
    view = candidate["material_interface"]["view_words"]
    if (candidate["material_interface"]["status"] != "cached_root_in_owned_entity_chain"
            or view[2] != EXPECTED_METADATA or view[5] != EXPECTED_CLASS):
        raise ValueError("unsupported exact cached material interface")
    root = resource(read, view[3], result)
    if root["resolved"] != candidate["material_interface"]["object_address"]:
        raise ValueError("generic resource and owned root resolution differ")
    metadata = resource(read, view[2], result)
    relative = read.word(metadata["resolved"] + 0x10)
    if relative != 16:
        raise ValueError("exact loaded metadata relative offset differs")
    interface = gear.pointer(metadata["resolved"] + relative, 0x40)
    method, adjustment = read.words(interface + 0x38, 2)
    component = arena(root["resolved"] + view[4])
    adjusted = arena((component + adjustment) & ABSENT, 0x24)
    opd = method
    if method & 1:
        opd = read.word(gear.pointer(read.word(adjusted) + method - 1))
    if not 0x01800000 <= opd < 0x018A0000:
        raise ValueError("setter OPD outside qualified executable descriptors")
    code, toc = read.words(opd, 2)
    result["receiver"] = dict(view=view, root=root, metadata=metadata,
        interface=interface, method=method, adjustment=adjustment,
        component=component, adjusted_component=adjusted, opd=opd, code=code, toc=toc)
    if code != 0x0066D028 or toc != 0x01891798:
        raise ValueError("cached material setter differs from exact qualified method")
    prefix = read.words(adjusted, 9)
    count = prefix[8]
    result["receiver"]["prefix_words"] = prefix
    if not 0 <= count <= MAX_PARTS:
        raise ValueError("receiver part count exceeds diagnostic bound")
    records = []
    result["receiver"]["part_records"] = records
    for index in range(count):
        address = adjusted + 0x24 + 0x24 * index
        words = read.words(address, 9)
        records.append(dict(index=index, address=address, words=words))


def observe(client, identity, expected, result):
    # Reuse all reviewed021 registry/child/entity/root guards, retaining all rows.
    initial = gear.snapshot(client, identity)
    result["registry_snapshot"] = initial
    matches = [item for item in initial["player_candidates"] if
        all(item[key] == expected[key] for key in
            ("component_token", "entity_owner", "registration_handle"))]
    if len(matches) != 1:
        raise ValueError("exact qualified candidate not unique")
    candidate = matches[0]
    read = gear.Read(client)
    read.bytes = initial["bytes_read"]  # One combined byte budget.
    for address, value in CODE_GUARDS.items():
        if read.word(address) != value:
            raise ValueError("continuation native code differs")
    registry = initial["registry_words"]
    if (read.words(gear.REGISTRY, 16) != registry
            or read.words(registry[0], 8) != initial["facade_words"]
            or read.words(initial["facade_words"][2], 3) != initial["bitmap_descriptor"]
            or read.words(initial["bitmap_descriptor"][2], 3) != initial["bitmap_words"]):
        raise ValueError("gear registration metadata changed")
    for metadata in (initial["component_pool"], initial["entity_pool"]):
        if read.words(metadata["root"], 16) != metadata["header"]:
            raise ValueError("owned pool metadata changed")
    index = candidate["registry_index"]
    row = registry[2] + index * registry[3]
    if read.words(row, 2) != [0, candidate["component_token"]]:
        raise ValueError("qualified registration row changed")
    counter = read.word(registry[2] + registry[6] + index * registry[7])
    if gear.registration_handle(registry[12], counter, index) != candidate["registration_handle"]:
        raise ValueError("qualified registration generation changed")
    # Retain typed owners and all previously qualified root/prefix words again.
    if read.words(candidate["component_address"], len(candidate["component_words"])) != candidate["component_words"]:
        raise ValueError("candidate body changed after registry qualification")
    if read.words(candidate["entity_address"], 4) != candidate["entity_header"]:
        raise ValueError("entity changed after registry qualification")
    if read.word(candidate["entity_address"] + 0x3C) != candidate["entity_object_head"]:
        raise ValueError("owned root head changed")
    for item in candidate["entity_root_objects"]:
        if (read.words(item["slot"], 6) != item["slot_words"]
                or read.words(item["address"], 8) != item["header"]):
            raise ValueError("owned root generation or prefix changed")
    words = cache_entry(read, candidate, result)
    types = {name: read.word(gear.pointer(read.word(address))) for name, address in
             (("wrapper", 0x0190E440), ("palette", 0x018EEFC8))}
    result["palette_types"] = types
    models = []
    result["model_records"] = models
    common = candidate["component_words"][0x148 // 4:]
    for index in range(8):
        selector = common[(0xC + 8 * index) // 4]
        handles = words[(0xC + 0x18 * index) // 4:(0xC + 0x18 * index) // 4 + 5]
        # Keep unused slots and every later palette; no last-wins exclusion by assumption.
        models.append(dict(index=index, selector=selector, handles=handles,
            palettes=([palette(read, handle, types, result) for handle in handles]
                      if selector != ABSENT else [])))
    receiver(read, candidate, result)
    read.recheck()
    if identity() != initial["before"]:
        raise ValueError("native lifetime changed during continuation")
    result.update(status="stable_exact_cache_and_material_receiver_snapshot_only",
        bytes_read=read.bytes, writes=0, native_calls=0, inputs=0,
        limits="No automatic visible-avatar/part label, final draw or Channel visual acceptance.")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--qualification", type=Path, required=True)
    parser.add_argument("--candidate", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    expected = json.loads(args.qualification.read_bytes())
    candidate = json.loads(args.candidate.read_bytes())
    with args.output.open("x") as stream:
        result = dict(status="refused_diagnostic_only", writes=0, native_calls=0, inputs=0)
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
                    version=client.query_string("game-version"), uuid=client.query_string("uuid"),
                    state=client.status()["status"])
                if (actual["title"] != "NPUB31202" or actual["version"] != "01.24"
                        or actual["uuid"] != expected["uuid"] or actual["state"] != "running"):
                    raise ValueError("native identity differs")
                return dict(pid=expected["pid"], start_ticks=expected["start_ticks"], **actual)

            def expired(_signal, _frame):
                raise TimeoutError("bounded continuation expired")
            signal.signal(signal.SIGALRM, expired)
            signal.setitimer(signal.ITIMER_REAL, 3)
            observe(client, identity, candidate, result)
        except Exception as error:
            result["refusal"] = f"{type(error).__name__}: {error}"
        finally:
            signal.setitimer(signal.ITIMER_REAL, 0)
        stream.write(json.dumps(result, indent=2) + "\n")
    print(json.dumps({key: result.get(key) for key in ("status", "refusal", "bytes_read")}))


if __name__ == "__main__":
    main()
