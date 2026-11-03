"""One bounded read of the exact Boolean-cached player-interaction receiver.

The caller supplies two identities from an independently qualified paired
admission. This module follows the target userdata backlink and its entity's
component list. It does not scan an arena, call guest code, change memory, or
assign a retail name to the interaction or its relationship predicate.
"""

import argparse
import hashlib
import json
from pathlib import Path
import struct
import sys
import time


UUID = "PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a"
KEY = 0x7EA192D2
SOURCE_SHA = "fe34e8796cc6c771bb72f7c5cb05fcf58bbb3472bac246806a925ac14edba073"
ABSENT = 0xFFFFFFFF
ARENA = (0x60000000, 0x68000000)


def require(value, message):
    if not value:
        raise RuntimeError(message)


def bounded(address, size=4, alignment=4, arena=False):
    low, high = ARENA if arena else (0x10000, 0x70000000)
    require(address % alignment == 0 and 0 < size <= 1 << 20
            and low <= address <= high - size, "bounded native pointer required")
    return address


def pool_index(handle):
    # Native signed shift followed by logical shift/OR mask. The negative
    # handle form is wider than the commonly observed positive form.
    signed = handle if handle < 0x80000000 else handle - 0x100000000
    shifted = signed >> 13
    return shifted & (((shifted & 0xFFFFFFFF) >> 18) | 0x3FF)


class Reader:
    """Record every read; recheck the same addresses before returning evidence."""

    def __init__(self, client):
        self.client = client
        self.reads = []
        self.stage = "source"

    def read(self, operation, address):
        require(len(self.reads) < 8192, "bounded read budget exceeded")
        size = {"read8": 1, "read16": 2, "read32": 4, "read64": 8}[operation]
        bounded(address, size, 1)
        value = self.client.read(operation, address)
        self.reads.append((operation, address, value))
        return value

    def u(self, address):
        return self.read("read32", address)

    def byte(self, address):
        return self.read("read8", address)

    def half(self, address):
        return self.read("read16", address)

    def words(self, address, count):
        bounded(address, count * 4)
        return [self.u(address + 4 * index) for index in range(count)]

    def raw(self, address, size):
        bounded(address, size, 1)
        return bytes(self.byte(address + index) for index in range(size))

    def recheck(self):
        for operation, address, value in self.reads:
            require(self.client.read(operation, address) == value,
                    "source, root, allocation or receiver changed during sample")

    def allocation(self, marker, handle):
        """Native bee188: validate a stored allocation-marker/handle pair."""
        require(handle != ABSENT, "target has no interaction-owner backlink")
        root = bounded(self.u(0x01896D4C), 0x14)
        base, stride = self.u(root), self.u(root + 0x10)
        require(0 < stride <= 4096, "unsupported allocation table stride")
        table = bounded(base + pool_index(handle) * stride, 0x1C)
        metadata = bounded(self.u(table + 0x18), 0x20)
        description, data = self.u(metadata), self.u(metadata + 8)
        capacity = self.half(bounded(description, 0x1E) + 0x1C)
        offset, item_stride = self.u(metadata + 0x18), self.u(metadata + 0x1C)
        require((handle & 0x1FFF) < capacity and 0 < item_stride <= 1 << 20,
                "allocation slot outside actual capacity")
        address = bounded(data + offset + (handle & 0x1FFF) * item_stride,
                          arena=True)
        require(self.u(address) == marker, "interaction-owner allocation marker changed")
        return address

    def resource(self, handle):
        """The native resource resolver; generation is checked at the recipient."""
        require(handle != ABSENT, "absent resource handle")
        root = bounded(self.u(0x01896D50))
        tables = bounded(self.u(root))
        table = bounded(tables + pool_index(handle) * 64, 64)
        data, stride, mask = self.u(table + 0x10), self.u(table + 0x30), self.u(table + 0x34)
        require(0 < stride <= 1 << 20, "unsupported resource pool stride")
        slot = bounded(data + (handle & 0x1FFF) * stride, 12, arena=True)
        return bounded((slot - (self.u(slot + 8) & mask)) & 0xFFFFFFFF,
                       0x20, arena=True)

    def player(self, identity):
        """Join character/hardware to one current logical player and full userdata."""
        table, stride = self.u(0x01A1D728), self.u(0x01A1D72C)
        require(stride == 0x1B0, "native player stride differs")
        bounded(table, 16 * stride, arena=True)
        matches = []
        for index in range(16):
            row = table + index * stride
            character = self.read("read64", row + 0x18)
            if f"{character:016x}" != identity["character_key_hex"]:
                continue
            hardware = self.read("read64", row + 8)
            require(hashlib.sha256(hardware.to_bytes(8, "big")).hexdigest()
                    == identity["hardware_sha256"], "native character has different hardware")
            matches.append((index, row))
        require(len(matches) == 1, "paired identity must join exactly one native player")
        index, row = matches[0]
        datum = self.u(row + 0x4C)
        header = bounded(self.u(0x01B29450), 16)
        data, item_stride, count = self.u(header + 4), self.u(header + 8), self.u(header + 12)
        require(item_stride == 0x2930 and 0 < count <= 16 and (datum & 0xFFFF) < count,
                "userdata pool bounds or stride differ")
        userdata = bounded(data + (datum & 0xFFFF) * item_stride, item_stride)
        generation = self.half(userdata)
        require(datum not in (0, ABSENT) and generation != 0 and generation == datum >> 16,
                "full userdata generation changed")
        return dict(index=index, row=row, datum=datum, userdata=userdata,
                    reference_hex=self.raw(row + 0x18, 8).hex(),
                    avatar=self.u(userdata + 0x644))

    def interface_records(self, description, type_id):
        """Native 284e28/2049e0: exact runtime type hash lookup, no name match."""
        table = bounded(description + 0x1C, 0x20)
        seed, capacity, offset = self.u(table), self.u(table + 4), self.u(table + 8)
        require(0 < capacity <= 4096 and capacity & (capacity - 1) == 0,
                "unsupported type-hash capacity")
        value = ((type_id ^ seed) + (type_id << 4)) & 0xFFFFFFFF
        value ^= value >> 10
        value = (value + (value << 7)) & 0xFFFFFFFF
        value ^= value >> 13
        index = value & (capacity - 1)
        for _ in range(capacity):
            bucket = bounded(table + offset + 0x18 + index * 8, 8)
            key, start, packed_count = self.u(bucket), self.half(bucket + 4), self.half(bucket + 6)
            if key == type_id:
                require(start < 0x8000, "negative type record index")
                count = packed_count & 0x7FFF
                require(0 < count <= 64, "bounded exact interface count required")
                records = table + self.u(table + 0x10) + 0x20 + start * 0x1C
                bounded(records, count * 0x1C)
                return [records + item * 0x1C for item in range(count)]
            if not packed_count & 0x8000:
                return []
            index = (index + 1) & (capacity - 1)
        raise RuntimeError("type hash has no terminating bucket")

    def receiver(self, target):
        marker, owner = self.u(target["userdata"] + 0x3C), self.u(target["userdata"] + 0x40)
        self.allocation(marker, owner)
        data, stride = self.u(0x01A1D9E8), self.u(0x01A1D9EC)
        require(stride == 0xC0, "main entity stride differs")
        entity = bounded(data + (owner & 0x1FFF) * stride, stride, arena=True)
        require(self.u(entity + 0xC) == owner, "interaction entity full generation changed")
        require(self.u(0x018F18B8) == 0x01BCE1D8, "exact interaction type object changed")
        type_id = self.u(0x01BCE1D8)
        require(type_id == self.u(0x018C0330) and type_id != ABSENT,
                "runtime type ID no longer joins registered exact class")
        require(self.words(0x018C0334, 2) == [0x01368230, 17],
                "exact interaction methods changed")
        groups, group_stride, group_mask = (self.u(address) for address in
                                            (0x01A21CB8, 0x01A21CBC, 0x01A21CD4))
        require(0 < group_stride <= 1 << 20, "unsupported entity component-list stride")
        handle = self.u(entity + 0x3C)
        seen, matches = set(), []
        while handle != ABSENT:
            require(handle not in seen and len(seen) < 64, "component list cycle or bound exceeded")
            seen.add(handle)
            slot = bounded(groups + (handle & 0x1FFF) * group_stride, 0x18, arena=True)
            group = bounded((slot - (self.u(slot + 8) & group_mask)) & 0xFFFFFFFF,
                            0x20, arena=True)
            next_handle = self.u(slot + 0x14)
            if not self.u(group) & 2:  # Native1fbbe0 skips this exact group flag.
                definition = self.resource(self.u(group + 4)) + self.u(group + 8)
                for record in self.interface_records(bounded(definition, 0x3C), type_id):
                    component = bounded(self.resource(handle) + self.u(record + 4),
                                        0x280, arena=True)
                    require(self.u(component + 0x14) == handle and self.u(component + 0x1C) == owner,
                            "typed interaction component full generation or owner changed")
                    matches.append((handle, component))
            handle = next_handle
        require(len(matches) == 1, "expected one exact interaction receiver on linked entity")
        handle, component = matches[0]
        require(self.raw(component + 0x1C6, 8).hex() == target["reference_hex"],
                "receiver bound reference differs from target player identity")
        return dict(owner=owner, entity=entity, handle=handle, component=component,
                    allocation_marker=marker, runtime_type=type_id,
                    cached_boolean=self.byte(component + 0x1E0),
                    block=self.byte(component + 0x1D8), delay=self.u(component + 0x1D4))

    def relation_code(self, player):
        row = player["row"]
        if self.u(row + 0x54) != ABSENT:
            value = self.byte(row + 0x90)
        else:
            # Exact158110: follow only the two recorded resource references.
            first = self.u(row + 0x50)
            if first == ABSENT:
                return -1
            first = self.resource(first)
            second, offset = self.u(first + 0x13C), self.u(first + 0x140)
            if second == ABSENT:
                return -1
            value = self.byte(bounded(self.resource(second) + offset, 10, 1) + 9)
        return value - 256 if value & 128 else value

    def effective_boolean(self):
        require(self.u(0x01AA9494) == KEY, "native getter key differs")
        reference = bounded(self.u(0x018F0B70))
        schema = self.u(reference)
        require(schema == 0x80800004, "exact Boolean schema reference differs")
        table = bounded(self.u(0x01ACC260))
        count = self.u(table)
        require(0 <= count <= 256, "effective map exceeds bounded count")
        rows = [self.words(table + 4 + index * 24, 6) for index in range(count)]
        matches = [(index, row) for index, row in enumerate(rows) if row[0] == KEY]
        selected = matches[-1] if matches else None
        typed = selected is not None and selected[1][1] == schema
        value = selected[1][2] >> 24 != 0 if typed else True  # Exact395260 default.
        return dict(count=count, matches=matches, typed=typed, value=value,
                    map_sha256=hashlib.sha256(b"".join(struct.pack(">6I", *row) for row in rows)).hexdigest())


def sample(client, binding, source, reader=None):
    reader = reader or Reader(client)
    for span in source["spans"]:
        start = int(span["start"], 16)
        raw = bytes.fromhex(span["raw_hex"])
        require(reader.words(start, len(raw) // 4) ==
                list(struct.unpack(">" + "I" * (len(raw) // 4), raw)), "native source span changed")
    reader.stage = "paired logical identities"
    target, observer = reader.player(binding["target"]), reader.player(binding["observer"])
    require(target["datum"] != observer["datum"] and target["avatar"] == ABSENT
            and observer["avatar"] != ABSENT, "actual absent target and living observer required")
    owner_map = bounded(reader.u(0x01A1D714), 88)
    owner_rows = [index for index in range(20)
                  if reader.u(owner_map + 8 + index * 4) == binding["observer_owner"]]
    require(owner_rows == [observer["index"]],
            "alive observer body does not join the supplied logical identity")
    context = bounded(reader.u(0x01A1DC80), 0x1110)
    require(reader.u(context + 0x110C) == binding["current_index"], "native Current differs")
    reader.stage = "linked exact receiver"
    receiver = reader.receiver(target)
    require(receiver["cached_boolean"] in (0, 1), "cached Boolean representation differs")
    require(receiver["block"] == 0 and receiver["delay"] == 0,
            "independent block or delay prerequisite is closed")
    reader.stage = "relationship direct equality"
    codes = [reader.relation_code(player) for player in (target, observer)]
    require(codes[0] == codes[1] and codes[0] not in (-1, -2, -3),
            "native relationship predicate1 not established by direct equality")
    reader.stage = "effective map"
    effective = reader.effective_boolean()
    require(effective["typed"], "explicit effective typed Boolean required for a future contrast")
    require(bool(receiver["cached_boolean"]) == effective["value"],
            "constructor cached Boolean differs from current effective value")
    reader.recheck()
    return dict(target=target, observer=observer, receiver=receiver, effective=effective,
                relationship_codes=codes, relationship_result=1,
                independent_guards_open=receiver["block"] == 0 and receiver["delay"] == 0,
                reads=len(reader.reads), writes=0, guest_calls=0)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--binding", type=Path, required=True)
    parser.add_argument("--source", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    parser.add_argument("--tools", type=Path, required=True)
    args = parser.parse_args()
    require(not args.output.exists(), "preserve prior evidence")
    binding = json.loads(args.binding.read_text())
    require(hashlib.sha256(args.source.read_bytes()).hexdigest() == SOURCE_SHA,
            "frozen source receipt changed")
    source = json.loads(args.source.read_text())
    sys.path.insert(0, str(args.tools))
    from rpcs3_assist_probe import process_identity
    from rpcs3_memory import relocation_lifetime
    from rpcs3_transition_state import verify_peer
    from rpcs3ctl import PineClient

    expected_process = tuple(binding["process"])
    require(process_identity() == expected_process, "leased emulator process changed")
    client = PineClient(28012)
    verify_peer(28012, expected_process[0])
    lifetime, _ = relocation_lifetime(client)
    require(lifetime["process"] == expected_process and lifetime["uuid"] == UUID
            and lifetime["owner"] == binding["observer_owner"], "owned observer lifetime differs")
    started = time.time()
    reader = Reader(client)
    try:
        result = sample(client, binding, source, reader)
        relocation_lifetime(client, expected=lifetime)  # Keep fresh tuple shape.
        verify_peer(28012, expected_process[0])
        result["qualified"] = True
    except (RuntimeError, ValueError, KeyError) as exc:
        result = dict(qualified=False, refusal=str(exc), stage=reader.stage,
                      reads=[dict(operation=operation, address=f"{address:08x}", value=value)
                             for operation, address, value in reader.reads],
                      writes=0, guest_calls=0)
    result.update(started_unix=started, completed_unix=time.time(), lifetime=lifetime,
                  binding_sha256=hashlib.sha256(args.binding.read_bytes()).hexdigest(),
                  source_sha256=hashlib.sha256(args.source.read_bytes()).hexdigest(),
                  scope="Read-only exact receiver prerequisite; no UI/action/retail-label claim.")
    args.output.write_text(json.dumps(result, indent=2) + "\n")
    if not result["qualified"]:
        raise SystemExit(2)


if __name__ == "__main__":
    main()
