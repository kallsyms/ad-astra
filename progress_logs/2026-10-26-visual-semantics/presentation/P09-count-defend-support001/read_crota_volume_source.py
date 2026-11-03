#!/usr/bin/env python3
"""Read only Crota's fixed landing-volume reference domain.

The caller must separately bracket its owned process, Current 0, pose and
positive Shielded view. This metadata helper is not a live publication guard,
does not invoke native code and does not infer membership from coordinates.
"""

FILTER = ("f72adf7f", 33, 94)
VOLUME_REGISTRY = 0x446CBBEE
VOLUME_INDEX = 7


class VolumeSourceUnready(RuntimeError):
    def __init__(self, message, observation):
        super().__init__(message)
        self.observation = observation


class ContactReadUnready(VolumeSourceUnready):
    """The same fixed list changed storage while its raw entries were read."""


def pointer(address, label):
    if not isinstance(address, int) or address & 3 or not 0x10000 <= address < 0x70000000 - 32:
        raise RuntimeError("unsupported " + label + " pointer")
    return address


def words(client, address, count):
    return client.read_many([("read32", address + index * 4) for index in range(count)])


def resource(client, handle):
    if not isinstance(handle, int) or not 0 <= handle < 0xFFFFFFFF:
        raise RuntimeError("missing resource handle")
    signed = handle if handle < 0x80000000 else handle - 0x100000000
    shifted = signed >> 13
    bank = shifted & (((shifted & 0xFFFFFFFF) >> 18) | 0x3FF)
    root = pointer(client.read("read32", 0x01896D50), "resource root")
    tables = pointer(client.read("read32", root), "resource tables")
    descriptor = tables + bank * 64
    storage = pointer(client.read("read32", descriptor + 0x10), "resource storage")
    stride, mask = words(client, descriptor + 0x30, 2)
    if not 0 < stride <= 1 << 20:
        raise RuntimeError("unsupported resource stride")
    slot = pointer((storage + (handle & 0x1FFF) * stride) & 0xFFFFFFFF, "resource slot")
    displacement = client.read("read32", slot + 8) & mask
    address = pointer((slot - displacement) & 0xFFFFFFFF, "resolved resource")
    return dict(handle=handle, bank=bank, descriptor=descriptor, storage=storage,
                stride=stride, mask=mask, slot=slot, displacement=displacement, address=address)


def source_pair(client, registry, key, index, static):
    count = client.read("read32", registry + 4)
    if not 0 < count <= 64:
        raise RuntimeError("unsupported reference registry count")
    matches = []
    for ordinal in range(count):
        size, start, candidate = words(client, registry + ordinal * 20 + 8, 3)
        if candidate == key:
            matches.append((size, start))
    if len(matches) != 1:
        raise RuntimeError("fixed reference registry is missing or ambiguous")
    size, start = matches[0]
    if not 0 <= index < size <= 8192 or start + size > 16384:
        raise RuntimeError("fixed reference is outside its source span")
    # 00e23548: flag 0 selects +510; kind58's flag 1 selects +51c.
    address = registry + 0x510 + 28 * (start + index) + (12 if static else 0)
    handle, adjustment, auxiliary = words(client, address, 3)
    if handle == 0xFFFFFFFF:
        raise VolumeSourceUnready("fixed reference has no initialized source", dict(pair_address=address, pair=[handle, adjustment, auxiliary]))
    allocation = resource(client, handle)
    receiver = pointer((allocation["address"] + adjustment) & 0xFFFFFFFF, "adjusted receiver")
    return dict(pair_address=address, pair=[handle, adjustment, auxiliary], allocation=allocation, receiver=receiver)


def stable_snapshot(value):
    """Keep raw contents and identity; exclude only list storage observations."""
    result = {name: item for name, item in value.items() if name not in ("contact_data", "list_recheck")}
    if value.get("membership", {}).get("qualified"):
        result.pop("contact_count")
        result.pop("raw_contacts")
        result["membership"] = value["membership"]["held"]
    return result


def stable_observation(value):
    result = dict(value)
    result["before"] = stable_snapshot(value["before"])
    result["after"] = stable_snapshot(value["after"])
    return result


def observe(client, catalog, membership_reader=None):
    entry, = [item for item in catalog["sensors"]
              if (item["key"], item["variant"], item["index"]) == FILTER]
    if entry["auth_schema"] != "80800750" or entry["sense_schema"] is not None:
        raise RuntimeError("wrong fixed F33 schema")
    registry = pointer(catalog["registry_address"], "qualified activity registry")

    def snapshot():
        regular = source_pair(client, registry, 0xF72ADF7F, 94, False)
        if regular["pair"][0] != entry["resource_handle"] or regular["receiver"] != entry["resource_address"]:
            raise RuntimeError("reference context does not own the exact live F33 resource")
        sensor = pointer(entry["sensor_address"], "F33 controller")
        if words(client, sensor, 4) != [0xF72ADF7F, 0x2100005E, 0xFFFFFFFF, 0x80800750]:
            raise RuntimeError("fixed controller key/schema changed")
        volume = source_pair(client, registry, VOLUME_REGISTRY, VOLUME_INDEX, True)
        physical_handle = client.read("read32", volume["receiver"] + 4)
        result = dict(regular=regular, volume=volume, physical_handle=physical_handle)
        if physical_handle == 0xFFFFFFFF:
            raise VolumeSourceUnready("volume has no physical instance", result)
        physical = resource(client, physical_handle)
        contacts = client.read("read32", physical["address"] + 0x28)
        result["physical"] = physical
        result["contacts_pointer"] = contacts
        if not contacts:
            raise VolumeSourceUnready("volume contact cache is not initialized", result)
        pointer(contacts, "volume contacts")
        data, count = words(client, contacts + 0x14, 2)
        if count > 64:
            raise RuntimeError("unsupported volume contact count")
        if count:
            pointer(data, "volume contact data")
        raw = words(client, data, count) if count else []
        recheck = words(client, contacts + 0x14, 2)
        result.update(contact_data=data, contact_count=count, raw_contacts=raw, list_recheck=recheck)
        if recheck != [data, count]:
            raise ContactReadUnready("contact list changed storage during the compact raw read", result)
        if membership_reader is not None:
            result["membership"] = {}
            membership_reader(client, result, result["membership"])
        return result

    before = snapshot()
    after = snapshot()
    first, last = stable_snapshot(before), stable_snapshot(after)
    member_stable = True
    if membership_reader is not None:
        first = dict(first)
        last = dict(last)
        a, b = first.pop("membership"), last.pop("membership")
        member_stable = a == b
        # Valid true/false membership is state, not source identity. The caller
        # may await a coherent positive baseline; its measured guard is strict.
        a, b = dict(a), dict(b)
        a.pop("member")
        b.pop("member")
        if a != b:
            raise RuntimeError("owned comparison key, path or source pool changed within observation")
    if first != last:
        raise RuntimeError("fixed source, allocation or physical volume changed within observation")
    return dict(qualified_source_domain=True, before=before, after=after,
                owned_membership_derived=membership_reader is not None,
                membership_stable=member_stable,
                limit="Exact source metadata; when supplied, native owned-candidate comparison is derived independently. Raw entries are not Guardian IDs; visual Shielded remains independent evidence.")
