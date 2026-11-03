#!/usr/bin/env python3
"""Two exact Moon F33 bindings, resolved by the retained native registry path."""
import copy


REGISTRY = 0x25211ADD
INDICES = (222, 226)
EXPECTED_MAP = 1
# Installed descriptor triples, independently pinned in source-header-join008.
# Words are config tag / definition offset / definition schema, not C++ class.
SOURCE_HEADERS = {
    222: (0x80D5E328, 0x2E4, 0x8080069E),
    226: (0x80D5E32A, 0x2E4, 0x8080069E),
}


def map_applies(raw, current_map=EXPECTED_MAP):
    """001df644: signed association equals current map or bypasses the filter."""
    if not isinstance(raw, int) or not 0 <= raw <= 0xFFFFFFFF:
        return False
    signed = raw if raw < 0x80000000 else raw - 0x100000000
    return signed == current_map or signed < 0 or signed > 127


class FilterContextRejected(RuntimeError):
    def __init__(self, reason, sample):
        super().__init__(reason)
        self.sample = sample


def words(client, address, count):
    return client.read_many([("read32", address + 4 * index) for index in range(count)])


def pointer(address):
    if address % 4 or not 0x10000 <= address < 0x80000000 - 0x1000:
        raise FilterContextRejected("Moon Filter pointer outside bounded native domain", dict(address=address))
    return address


def registry(client):
    # Existing rpcs3_sensor_catalog:00155c50→00e23548. No full catalog scan.
    index = client.read("read16", 0x01A1DEC0)
    offset, unused, stride = words(client, 0x01917100, 3)
    if not 0 < index <= 1024 or not 0 < stride <= 4096:
        raise FilterContextRejected("invalid current activity registry", dict(index=index, offset=offset, stride=stride))
    address = pointer(client.read("read32", pointer(0x01917100 + offset + index * stride + 0x30)))
    return dict(index=index, offset=offset, stride=stride, address=address)


def qualify(client, entries, resolve):
    namespace = registry(client)
    address = namespace["address"]
    count = client.read("read32", address + 4)
    if not 0 < count <= 64:
        raise FilterContextRejected("invalid registry span count", dict(registry=namespace, count=count))
    matches = []
    for ordinal in range(count):
        span_address = address + ordinal * 20 + 8
        span = words(client, span_address, 3)
        if span[2] == REGISTRY:
            matches.append((span_address, span))
    if len(matches) != 1:
        raise FilterContextRejected("Moon source span missing or ambiguous", dict(registry=namespace, matches=matches))
    span_address, span = matches[0]
    size, start, unused = span
    if not max(INDICES) < size <= 8192 or start + size > 16384:
        raise FilterContextRejected("Moon source span outside native bounds", dict(span=span))
    result = dict(registry=namespace, span_address=span_address, span=span, bindings={})
    for index in INDICES:
        entry, = [entry for entry in entries if
                  (entry["key"], entry["variant"], entry["index"]) == ("25211add", 33, index)]
        pair_address = address + 0x510 + 28 * (start + index)
        pair = words(client, pair_address, 3)
        if pair[0] == 0xFFFFFFFF or pair[0] != entry["resource_handle"]:
            raise FilterContextRejected("Moon source reference is absent or differs from catalog", dict(entry=entry, pair_address=pair_address, pair=pair))
        allocation = resolve(client, pair[0])
        receiver = pointer(allocation["address"] + pair[1])
        sensor_handle = client.read("read32", receiver + 0x104)
        sensor = pointer(resolve(client, sensor_handle)["address"])
        if (entry["resource_handle"] != pair[0] or entry["resource_address"] != receiver or
                entry["sensor_address"] != sensor or not map_applies(entry["activity"]) or
                entry["auth_schema"] != "80800750" or entry["sense_schema"] is not None):
            raise FilterContextRejected("catalog differs from exact resolved Moon source", dict(entry=entry, pair=pair, allocation=allocation, receiver=receiver, sensor=sensor))
        result["bindings"][str(index)] = dict(entry=copy.deepcopy(entry), pair_address=pair_address,
            pair=pair, map_slice=entry["activity"], resource_header=words(client, receiver, 3), sensor_handle=sensor_handle,
            sensor_header=words(client, sensor, 4))
    observe(client, result, resolve)
    return result



def qualify_with_journal(client, entries, resolve, retain):
    """Preserve the original catalog and comparison values before refusal."""
    selected = [row for row in entries if
                (row["key"], row["variant"], row["index"]) in
                (("25211add", 33, 222), ("25211add", 33, 226))]
    retain("before-filter-context", entries=selected)
    try:
        return qualify(client, entries, resolve)
    except FilterContextRejected as error:
        retain("filter-context-rejected", refusal=str(error), sample=error.sample)
        raise


def observe(client, qualified, resolve):
    result = dict(registry=registry(client), span=words(client, qualified["span_address"], 3), entries=[], bindings={})
    if result["registry"] != qualified["registry"] or result["span"] != qualified["span"]:
        raise FilterContextRejected("current Moon registry/source span changed", result)
    for index in INDICES:
        original = qualified["bindings"][str(index)]
        pair = words(client, original["pair_address"], 3)
        if pair != original["pair"]:
            result["bindings"][str(index)] = dict(pair=pair, expected_pair=original["pair"])
            raise FilterContextRejected("Moon Filter full source pair changed; no replacement traversal", result)
        allocation = resolve(client, pair[0])
        receiver = pointer(allocation["address"] + pair[1])
        header = words(client, receiver, 3)
        sensor_handle = client.read("read32", receiver + 0x104)
        if sensor_handle != original["sensor_handle"]:
            result["bindings"][str(index)] = dict(pair=pair, allocation=allocation, receiver=receiver,
                header=header, sensor_handle=sensor_handle, expected_sensor_handle=original["sensor_handle"])
            raise FilterContextRejected("Moon Filter controller handle changed; no replacement traversal", result)
        linked = resolve(client, sensor_handle)
        sensor = pointer(linked["address"])
        sensor_header = words(client, sensor, 4)
        flags = client.read_many([("read8", sensor + 0x15), ("read8", sensor + 0x42)])
        map_slice = client.read("read32", sensor + 0x3C)
        sample = dict(pair=pair, allocation=allocation, receiver=receiver, header=header,
                      sensor_handle=sensor_handle, linked=linked, sensor_header=sensor_header,
                      pending=flags, map_slice=map_slice)
        result["bindings"][str(index)] = sample
        if (pair != original["pair"] or header != original["resource_header"] or
                header != list(SOURCE_HEADERS[index]) or sensor_handle != original["sensor_handle"] or
                sensor_header != original["sensor_header"] or
                sensor_header != [REGISTRY, (33 << 24) | index, 0xFFFFFFFF, 0x80800750] or
                map_slice != original["map_slice"] or not map_applies(map_slice) or any(flag not in (0, 1) for flag in flags)):
            raise FilterContextRejected("Moon Filter source/full reference changed", result)
        tail = dict(pair=words(client, original["pair_address"], 3),
                    allocation=resolve(client, pair[0]), linked=resolve(client, sensor_handle),
                    header=words(client, receiver, 3), sensor_handle=client.read("read32", receiver + 0x104),
                    sensor_header=words(client, sensor, 4), map_slice=client.read("read32", sensor + 0x3C))
        sample["tail"] = tail
        if (tail["pair"] != pair or tail["allocation"] != allocation or tail["linked"] != linked or
                tail["header"] != header or tail["sensor_handle"] != sensor_handle or
                tail["sensor_header"] != sensor_header or tail["map_slice"] != map_slice):
            raise FilterContextRejected("Moon Filter reference moved during its compact read", result)
        entry = dict(original["entry"], resource_address=receiver, sensor_address=sensor,
                     initial_pending=bool(flags[0]), update_pending=bool(flags[1]))
        result["entries"].append(entry)
    if registry(client) != result["registry"] or words(client, qualified["span_address"], 3) != result["span"]:
        raise FilterContextRejected("Moon Filter namespace changed after read", result)
    return result


def held_identity(value):
    # Physical addresses remain in each original sample. A later coherent
    # relocation of the same full handles is not a predicate change.
    return dict(registry=value["registry"], span=value["span"], bindings={
        index: {key: sample[key] for key in ("pair", "header", "sensor_handle", "sensor_header", "map_slice")}
        for index, sample in value["bindings"].items()})
