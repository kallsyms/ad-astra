#!/usr/bin/env python3
"""Bounded, read-only qualification of Moon F28:221 and two native players.

No input, guest call, pause, write, heap scan, or result publication is provided.
This supports one installed Player-Include predicate and the F4:41 Source.
Unknown reference families, callback forms and traversals refuse with evidence.
"""

import argparse
import hashlib
import json
from pathlib import Path
import struct
import sys
import time


INVALID = 0xFFFFFFFF
REGISTRY = 0x25211ADD
UUID = "PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a"
MAX_READS = 8192
MAX_SECONDS = 5.0
MAX_CONTACTS = 64
MAX_NODES = 256
MAX_DEPTH = 8


class Refused(RuntimeError):
    """Fatal ownership, identity, source, or supported-domain refusal."""


class Unsettled(Refused):
    """Discard the entire sample; bounded retry may read a settled state."""


class IdentityChanged(Refused):
    """Fatal even when the same read also has dynamic coherence noise."""


def require(condition, reason):
    if not condition:
        raise Refused(reason)


def identity_require(condition, reason):
    if not condition:
        raise IdentityChanged(reason)


def anchor(sticky, label, value, diagnostic):
    if label in sticky and sticky[label] != value:
        diagnostic.setdefault("anchor_changes", []).append(dict(
            label=label, before=sticky[label], after=value))
        raise IdentityChanged("cross-attempt full identity changed: " + label)
    sticky[label] = value


def pointer(value, size=4):
    require(isinstance(value, int) and value % 4 == 0
            and 0x10000 <= value <= 0x70000000 - size,
            "pointer outside bounded guest domain")
    return value


def signed(value, bits=32):
    return value - (1 << bits) if value & (1 << (bits - 1)) else value


def retained_value(operation, value):
    if operation == "read64":
        return dict(sha256=hashlib.sha256(struct.pack(">Q", value)).hexdigest())
    return value


class Reads:
    def __init__(self, client, diagnostic, monotonic=time.monotonic, deadline=None):
        self.client = client
        self.diagnostic = diagnostic
        self.monotonic = monotonic
        self.started = monotonic()
        self.deadline = min(self.started + MAX_SECONDS, deadline) if deadline is not None else self.started + MAX_SECONDS
        self.count = 0
        self.identity = {}
        self.coherence = {}
        self.entities = {}

    def values(self, requests, mutable=False):
        self.count += len(requests)
        require(self.count <= MAX_READS, "read budget exceeded")
        require(self.monotonic() <= self.deadline,
                "read wall-clock budget exceeded")
        for operation, address in requests:
            width = int(operation[4:]) // 8
            require(address % width == 0 and 0x10000 <= address < 0x70000000 - width,
                    "unaligned or unbounded read")
        values = self.client.read_many(requests)
        require(len(values) == len(requests), "incomplete read batch")
        tail = self.diagnostic.setdefault("tail_reads", [])
        tail.extend(dict(operation=request[0], address=request[1],
                         value=retained_value(request[0], value))
                    for request, value in zip(requests, values))
        del tail[:-64]
        fence = self.coherence if mutable else self.identity
        for request, value in zip(requests, values):
            if request in fence and fence[request] != value:
                self.diagnostic.setdefault("changes", []).append(dict(
                    operation=request[0], address=request[1],
                    before=retained_value(request[0], fence[request]),
                    after=retained_value(request[0], value),
                    kind="coherence" if mutable else "identity"))
                if mutable:
                    raise Unsettled("dynamic snapshot changed during read")
                raise IdentityChanged("identity/source value changed during read")
            fence[request] = value
        return values

    def word(self, address, mutable=False):
        return self.values([("read32", address)], mutable)[0]

    def half(self, address, mutable=False):
        return self.values([("read16", address)], mutable)[0]

    def byte(self, address, mutable=False):
        return self.values([("read8", address)], mutable)[0]

    def words(self, address, count, mutable=False):
        return self.values([("read32", address + index * 4)
                            for index in range(count)], mutable)

    def finish(self):
        # Accumulate coherence failures, then close with the full entity fence.
        # Reading a legal moving contact buffer must not omit the late owners.
        failure = None
        for fence, label in ((self.identity, "identity"),
                             (self.coherence, "coherence")):
            requests = list(fence)
            if not requests:
                continue
            self.count += len(requests)
            require(self.count <= MAX_READS, "final-fence read budget exceeded")
            actual = self.client.read_many(requests)
            changes = [dict(operation=request[0], address=request[1],
                            before=retained_value(request[0], fence[request]),
                            after=retained_value(request[0], value), kind=label)
                       for request, value in zip(requests, actual)
                       if fence[request] != value]
            require(len(actual) == len(requests), "incomplete final fence")
            if changes:
                self.diagnostic.setdefault("changes", []).extend(changes)
                if label == "identity":
                    failure = IdentityChanged("final owner/handle/generation/source fence changed")
                elif failure is None:
                    failure = Unsettled("final dynamic snapshot fence changed")
        if self.entities:
            requests = [(operation, address + offset)
                        for address in self.entities
                        for operation, offset in (("read32", 0x0C), ("read32", 4))]
            self.count += len(requests)
            require(self.count <= MAX_READS, "entity-fence read budget exceeded")
            values = self.client.read_many(requests)
            require(len(values) == len(requests), "incomplete full-entity fence")
            for index, (address, expected) in enumerate(self.entities.items()):
                actual, flags = values[index * 2:index * 2 + 2]
                if actual != expected or flags & 2:
                    self.diagnostic.setdefault("entity_guard_refusals", []).append(
                        dict(address=address, expected=expected, actual=actual,
                             flags=flags, phase="final"))
                    failure = IdentityChanged("final full owner/generation/retirement fence changed")
        require(self.monotonic() <= self.deadline,
                "final read wall-clock budget exceeded")
        self.diagnostic["read_count"] = self.count
        if failure is not None:
            raise failure


class Image:
    """Use the repository's existing VA mapper, never raw ELF VA slices."""

    def __init__(self, path, expected_sha256):
        from analyze_selected_account_state_rows import load_elf_lookup
        from ps3_self_patch_in_place import elf64_program_headers
        self.raw = Path(path).read_bytes()
        require(hashlib.sha256(self.raw).hexdigest() == expected_sha256,
                "frozen serving image hash differs")
        self.lookup = load_elf_lookup(Path(path))
        self.headers = elf64_program_headers(self.raw)

    def verify_critical(self, read):
        proof = json.loads(Path(__file__).with_name("native-source185.json").read_text())
        for span in proof["critical_windows"]:
            address = int(span["start"], 16)
            expected = list(struct.unpack(">" + "I" * (span["bytes"] // 4),
                                          bytes.fromhex(span["raw_hex"])))
            identity_require(self.words(address, len(expected)) == expected,
                             "frozen image differs from qualified native source")
            identity_require(read.words(address, len(expected)) == expected,
                             "guest critical native code differs from frozen source")

    def words(self, address, count):
        end = address + count * 4
        matches = [row for row in self.headers if row["type"] == 1
                   and row["vaddr"] <= address
                   and end <= row["vaddr"] + row["filesz"]]
        require(len(matches) == 1, "image range lacks one file-backed PT_LOAD")
        row = matches[0]
        offset = row["offset"] + address - row["vaddr"]
        require(self.lookup.offset_for_va(address) == offset,
                "shared image mapper disagrees with PT_LOAD")
        return list(struct.unpack(">" + "I" * count, self.raw[offset:offset + count * 4]))


def resource(read, handle):
    require(isinstance(handle, int) and 0 <= handle < INVALID,
            "missing full resource handle")
    shifted = signed(handle) >> 13
    bank = shifted & (((shifted & INVALID) >> 18) | 0x3FF)
    root = pointer(read.word(0x01896D50))
    tables = pointer(read.word(root))
    descriptor = pointer(tables + bank * 64, 0x38)
    data = pointer(read.word(descriptor + 0x10))
    stride, mask = read.words(descriptor + 0x30, 2)
    require(0 < stride <= 1 << 20, "resource stride outside supported domain")
    slot = pointer(data + (handle & 0x1FFF) * stride, 12)
    displacement = read.word(slot + 8)
    address = pointer((slot - (displacement & mask)) & INVALID)
    return address


def node(read, handle):
    require(handle != INVALID, "missing entity-component/contact key")
    data, stride = read.words(0x01A21CB8, 2)
    mask = read.word(0x01A21CD4)
    require(4 <= stride <= 1 << 20 and stride % 4 == 0,
            "node-pool stride outside supported domain")
    slot = pointer(data + (handle & 0x1FFF) * stride, 0x18)
    address = pointer((slot - (read.word(slot + 8) & mask)) & INVALID, 0x20)
    return address, slot


def entity(read, handle):
    require(handle != INVALID, "missing engine entity")
    data, stride, capacity = read.words(0x01A1D9E8, 3)
    require(stride == 0xC0 and 0 < capacity <= 8192
            and (handle & 0x1FFF) < capacity, "unsupported engine entity pool")
    row = pointer(data + (handle & 0x1FFF) * stride, stride)
    actual = read.word(row + 0x0C)
    if actual != handle:
        read.diagnostic.setdefault("entity_guard_refusals", []).append(
            dict(expected=handle, actual=actual, address=row))
        raise IdentityChanged("full engine owner/generation differs")
    flags = read.word(row + 4, True)
    identity_require(not flags & 2, "engine entity retired")
    read.entities[row] = handle
    return row


def registry(read):
    index = read.half(0x01A1DEC0)
    offset, unused, stride = read.words(0x01917100, 3)
    require(0 < index <= 1024 and 0 < stride <= 4096,
            "activity registry metadata unsupported")
    address = pointer(read.word(pointer(0x01917100 + offset + index * stride,
                                        0x34) + 0x30), 0x510)
    count = read.word(address + 4)
    require(0 < count <= 64, "activity registry span count unsupported")
    matches = []
    for ordinal in range(count):
        span = read.words(address + 8 + ordinal * 20, 5)
        if span[2] == REGISTRY:
            matches.append(span)
    require(len(matches) == 1, "Moon source span missing or ambiguous")
    span, = matches
    size, start, key, context_handle, auxiliary = span
    require(222 < size <= 8192 and start + size <= 16384,
            "Moon source span outside supported bounds")
    return dict(index=index, address=address, span=span, start=start,
                context_handle=context_handle)


def binding(read, namespace, index, family, header, sense, authority):
    pair = read.words(namespace["address"] + 0x510
                      + 28 * (namespace["start"] + index), 3)
    body = pointer((resource(read, pair[0]) + pair[1]) & INVALID, 0x130)
    identity_require(read.words(body, 3) == header, "installed component descriptor differs")
    # Reused exact0020f468 compact metadata→full resource-token fence.
    compact = read.word(body + 0x10)
    data, stride = read.words(0x01A1D588, 2)
    require(0x18 <= stride <= 1 << 20, "component metadata stride unsupported")
    metadata = pointer(data + (compact & 0x1FFF) * stride, 0x18)
    identity_require(read.word(metadata + 0x14) == pair[0],
                     "component full resource generation differs")
    sensor_handle = read.word(body + 0x104)
    sensor = pointer(resource(read, sensor_handle), 0x48)
    identity_require(read.words(sensor, 4) == [REGISTRY, (family << 24) | index,
                                             sense, authority], "sensor key/schema differs")
    association = read.word(sensor + 0x3C)
    require(association == 1 or signed(association) < 0 or association > 127,
            "Moon controller map association differs")
    pending = [read.byte(sensor + offset, True) for offset in (0x15, 0x42)]
    require(all(value in (0, 1) for value in pending), "pending flag is not Boolean")
    if any(pending):
        raise Unsettled("native authority dispatch is pending")
    return dict(index=index, family=family, pair=pair, body=body,
                sensor_handle=sensor_handle, sensor=sensor,
                map_association=association)


def player_rows(read, own_character, other_character, guardian):
    mapping = pointer(read.word(0x01A1D714), 88)
    handles = read.words(mapping + 8, 20)
    pool, stride = read.words(0x01A1D728, 2)
    descriptor = pointer(read.word(0x01A1D720), 0x14)
    capacity = read.word(0x01A1D730)
    require(capacity == 20 and stride == 0x1B0
            and read.word(descriptor) == pool
            and read.word(descriptor + 0x10) == stride,
            "cached and registered player pools differ")
    bitmap_descriptor = pointer(read.word(descriptor + 8), 12)
    bitmap = pointer(read.word(bitmap_descriptor + 8))
    active = read.word(bitmap, True)
    rows = []
    for index in range(capacity):
        if not active & (1 << index):
            continue
        row = pointer(pool + index * stride, stride)
        owner = read.word(row + 0x54)
        opaque = read.values([("read64", row + 0x30)])[0]
        bit44 = read.word(row + 0x44)
        source_word4c = read.word(row + 0x4C)
        if owner != INVALID or opaque != 0:
            require(0 <= bit44 < 32, "native player Filter bit outside supported domain")
        character = read.values([("read64", row + 0x18)])[0]
        if owner != INVALID:
            entity(read, owner)
            identity_require(handles[index] == owner, "native iterator and owner mapping differ")
        rows.append(dict(index=index, row=row, guardian=owner, character=character,
                         opaque_nonzero=opaque != 0,
                         opaque_hash=hashlib.sha256(struct.pack(">Q", opaque)).hexdigest(),
                         bit44=bit44, source_word4c=source_word4c))
    own = [item for item in rows if item["character"] == own_character]
    other = [item for item in rows if item["character"] == other_character]
    identity_require(len(own) == len(other) == 1, "two exact active CharacterKeys are required")
    identity_require(own[0]["guardian"] == guardian and other[0]["guardian"] != INVALID
                     and other[0]["guardian"] != guardian,
                     "owned/remote guardian identities differ or are not distinct")
    return dict(mapping=mapping, pool=pool, stride=stride, descriptor=descriptor,
                bitmap=bitmap, active=active, mapping_handles=handles,
                rows=rows, own=own[0], other=other[0])


def player_filter(read, item):
    body = item["body"]
    cache = read.words(body + 0x110, 16, True)
    require(cache[0] == 1 and cache[4] == 0x808008F2
            and cache[8] >> 24 == 0,
            "only one exact Player Include0 predicate is supported")
    require(read.word(0x018DEFC8) == 0x01AAD580
            and read.word(0x01AAD580) == 0x808008F2
            and read.word(0x01852698) == 0x002868D8,
            "registered Player selector or callback differs")
    table = pointer(read.word(0x01AA4858))
    count = read.word(table)
    require(0 < count <= 32, "predicate callback registry count unsupported")
    entries = [read.words(table + 4 + index * 8, 2) for index in range(count)]
    require(entries.count([0x808008F2, 0x01852698]) == 1,
            "Player callback registration missing or ambiguous")
    return cache


def effective_mask(read, namespace, players):
    if namespace["context_handle"] == INVALID:
        q = INVALID  #155e28 returns null;20fac0 retains its literal -1 result.
    else:
        context = pointer(resource(read, namespace["context_handle"]), 0xB74)
        q = read.word(context + 0xB70)
    valid = [row for row in players["rows"] if row["guardian"] != INVALID]
    m0 = 0
    restriction = 0
    own_opaque = read.values([("read64", players["own"]["row"] + 0x30)])[0]
    for row in players["rows"]:
        if row["guardian"] != INVALID:
            m0 |= 1 << row["bit44"]
        opaque = read.values([("read64", row["row"] + 0x30)])[0]
        if opaque != 0 and opaque == own_opaque:
            restriction |= 1 << row["bit44"]
    mask = m0 if q else m0 & restriction
    wanted = (1 << players["own"]["bit44"]) | (1 << players["other"]["bit44"])
    require(players["own"]["bit44"] != players["other"]["bit44"]
            and mask == wanted and mask.bit_count() == 2,
            "actual effective selection does not contain exactly the two eligible bits")
    return dict(Q=q, M0=m0, R=restriction, M=mask, expected_two= wanted,
                valid_guardians=[row["guardian"] for row in valid])


def simple_context_getter(read, image, diagnostic):
    """Only source-pinned pure getters; match image before modeling loads."""
    service = pointer(read.word(0x01897C80))
    vtable = pointer(read.word(service))
    opd = read.word(vtable + 0x1C)
    require([opd] == image.words(vtable + 0x1C, 1),
            "context getter vtable entry differs from frozen image")
    code, toc = read.words(pointer(opd, 8), 2)
    require([code, toc] == image.words(opd, 2),
            "context getter OPD differs from frozen image")
    code_words = read.words(pointer(code, 12), 3)
    require(code_words == image.words(code, 3),
            "context getter code differs from frozen image")
    first, second, third = code_words
    if second == 0x4E800020 and first >> 16 in (0x3063, 0x3863, 0x8063):
        address = (service + signed(first & 0xFFFF, 16)) & INVALID
        result = read.word(pointer(address)) if first >> 16 == 0x8063 else address
    elif first >> 16 == 0x3C60 and third == 0x4E800020 and second >> 16 in (0x3063, 0x3863, 0x8063):
        address = (((first & 0xFFFF) << 16) + signed(second & 0xFFFF, 16)) & INVALID
        result = read.word(pointer(address)) if second >> 16 == 0x8063 else address
    elif code == 0x0057C174 and code_words == [0x3C6001AD, 0x3063C25C, 0x80630004]:
        # Actual213e58 ->15616c virtual+1c; canonical and signed81d agree.
        # lis/addic form the global base, then lwz+4 returns the context table.
        fourth = read.word(code + 12)
        require(fourth == 0x4E800020 and [fourth] == image.words(code + 12, 1),
                "exact four-instruction context getter return differs")
        code_words.append(fourth)
        address = (((first & 0xFFFF) << 16) + signed(second & 0xFFFF, 16)
                   + signed(third & 0xFFFF, 16)) & INVALID
        result = read.word(pointer(address))
    else:
        raise Refused("actual context getter is outside supported exact-image forms")
    diagnostic["source_context_getter"] = dict(service=service, vtable=vtable,
        opd=opd, code=code, words=code_words, result=result)
    return pointer(result)


def source_mode(read, image, diagnostic):
    table = simple_context_getter(read, image, diagnostic)
    count = read.word(table, True)
    require(0 <= count <= 32, "source contextual registry count unsupported")
    target = read.word(0x01A1DF00)
    matches = []
    for index in range(count):
        row = pointer(table + 4 + index * 24, 12)
        key, scope_word = read.words(row, 2, True)
        flag = read.byte(row + 8, True)
        if key == target:
            matches.append(dict(index=index, key=key, scope_word=scope_word, flag=flag))
    actual = matches[-1] if matches else None  #00286404 selects last equal key.
    world = pointer(read.word(0x018F0B70))
    scope_word = read.word(world)
    alternate = actual is not None and actual["scope_word"] == scope_word and actual["flag"] != 0
    diagnostic["source_mode"] = dict(table=table, count=count, key=target,
        matches=matches, scope_word=scope_word, alternate=alternate)
    require(not alternate, "source15839c alternate virtual conversion is unsupported")


def query_entry(read, table, key):
    seed, capacity, relative = read.words(table, 3)
    require(0 < capacity <= 128 and capacity & (capacity - 1) == 0,
            "interface hash-table capacity unsupported")
    value = ((key ^ seed) + (key << 4)) & INVALID
    value ^= value >> 10
    value = (value + (value << 7)) & INVALID
    value ^= value >> 13
    index = value & (capacity - 1)
    for _ in range(capacity):
        row = pointer((table + relative + 0x18 + index * 8) & INVALID, 8)
        candidate = read.word(row)
        first, flags = read.half(row + 4), read.half(row + 6)
        if candidate == key:
            first = signed(first, 16)
            count = flags & 0x7FFF
            require(0 <= first < 256 and 0 < count <= 64 and first + count <= 256,
                    "interface matching entry range unsupported")
            return first, count
        if not flags & 0x8000:
            return None
        index = (index + 1) & (capacity - 1)
    raise Refused("interface hash-table probe exceeded its bounded capacity")


def physical_source(read, source_owner, diagnostic):
    owner_row = entity(read, source_owner)
    require(read.word(0x018DEF50) == 0x01AACF20,
            "native Source interface descriptor slot differs")
    interface_handle = read.word(0x01AACF20)
    query_key = read.word(resource(read, interface_handle) + 4)
    handle = read.word(owner_row + 0x3C)
    visited = []
    diagnostic["source_component_nodes"] = visited
    for _ in range(64):
        require(handle != INVALID, "Source entity has no supported physical interface")
        require(handle not in [item["handle"] for item in visited],
                "Source component-node chain is cyclic")
        body, slot = node(read, handle)
        require(resource(read, handle) == body,
                "dedicated and generic component-node resolution differ")
        record = dict(handle=handle, slot=slot, body=body)
        visited.append(record)
        flags = read.word(body, True)
        asset_handle, adjustment = read.words(body + 4, 2)
        identity_require(read.word(body + 0x1C) == source_owner,
                         "Source component-node full owner differs")
        if not flags & 2:
            definition = pointer((resource(read, asset_handle) + adjustment) & INVALID, 0x30)
            table = definition + 0x1C
            match = query_entry(read, table, query_key)
            record.update(query_key=query_key, definition=definition, match=match)
            if match:
                first, count = match
                relative = read.word(table + 0x10)
                entry = pointer((table + relative + 0x20 + first * 28) & INVALID, 28)
                record["matched_type_entry_words"] = read.words(entry, 7)
                #147340 passes r6=0 to1fc408:1fb910 skips its activation
                #bit filter. Do not apply that other mode to this F4 query.
                record["query_activation_filter"] = False
                physical_handle = read.word(body + 0x14)
                physical = pointer(resource(read, physical_handle), 0x2C)
                result = dict(source_owner=source_owner, component_handle=handle,
                    interface_handle=interface_handle, query_key=query_key,
                    physical_handle=physical_handle, physical=physical)
                diagnostic["physical_source"] = result
                return result
        handle = read.word(slot + 0x14)
    raise Refused("Source component-node chain exceeds64")


def contact_entities(read, physical, diagnostic):
    contacts = pointer(read.word(physical + 0x28, True), 0x1C)
    data, count = read.words(contacts + 0x14, 2, True)
    require(count <= MAX_CONTACTS, "contact list exceeds supported64 entries")
    raw = read.words(pointer(data, count * 4), count, True) if count else []
    diagnostic["contacts"] = dict(pointer=contacts, data=data, count=count,
                                   raw=raw, converted=[])
    roots = []
    contact_pool, contact_stride = read.words(0x01A204A8, 2)
    require(4 <= contact_stride <= 1 << 20 and contact_stride % 4 == 0,
            "contact mapping stride unsupported")
    for contact in raw:
        packed = read.word(pointer(contact, 16) + 0x0C, True)
        kind, index = (packed >> 8) & 255, packed >> 16
        record = dict(contact=contact, packed=packed, kind=kind, index=index)
        diagnostic["contacts"]["converted"].append(record)
        require(kind == 0 and index <= 0x1FFF,
                "contact kind/reserved index outside supported mapping")
        key = read.word(pointer(contact_pool + index * contact_stride), True)
        body, slot = node(read, key)
        owner = read.word(body + 0x1C)
        row = entity(read, owner)
        kind_byte = read.byte(row + 8)
        record.update(key=key, node=body, entity=owner, entity_kind=kind_byte)
        require(kind_byte in (8, 9, 11, 12, 13),
                "contact root entity kind outside supported emitted set")
        roots.append(owner)
    # Exact013da70/84/f0 iterator; links keep their source offsets here.
    result = []
    for root in roots:
        require(len(result) < MAX_NODES, "contact expansion exceeds256 handles")
        result.append(root)
        row = entity(read, root)
        current = read.word(row + 0x34, True)
        if current == INVALID:
            continue
        depth = 1
        seen = {root}
        while current != root:
            require(depth <= MAX_DEPTH and current not in seen,
                    "contact expansion depth/cycle outside supported domain")
            require(len(result) < MAX_NODES, "contact expansion exceeds256 handles")
            seen.add(current)
            result.append(current)
            row = entity(read, current)
            link34 = read.word(row + 0x34, True)
            if link34 != INVALID:
                current, depth = link34, depth + 1
                continue
            while True:
                link30 = read.word(row + 0x30, True)
                if link30 != INVALID:
                    current = link30
                    break
                current = read.word(row + 0x2C, True)
                depth -= 1
                if current == root:
                    break
                require(0 <= depth <= MAX_DEPTH, "contact expansion escaped its root")
                row = entity(read, current)
    diagnostic["source_contact_entities"] = result
    return result


def slw_one(operand):
    """Exact32-bit PPC slw with left operand1; not a sourceword ordinal."""
    require(isinstance(operand, int) and 0 <= operand <= INVALID,
            "Source slw operand is not a32-bit word")
    shift6 = operand & 63
    return (1 << shift6) if shift6 < 32 else 0


def source_mask(read, roots, players, diagnostic):
    by_owner = {row["guardian"]: row for row in players["rows"]
                if row["guardian"] != INVALID}
    observed = {}
    reserved = set()

    def convert(owner, stack):
        if owner == INVALID:
            return 0
        require(owner not in stack and len(stack) <= MAX_DEPTH,
                "source conversion cycle/depth outside supported domain")
        if owner in observed:
            return observed[owner]["mask"]
        require(len(reserved) < MAX_NODES, "source conversion exceeds256 entities")
        reserved.add(owner)
        row = entity(read, owner)
        link30, link34 = read.words(row + 0x30, 2, True)
        player = by_owner.get(owner)
        #136e58 searches all20 owner-map entries, independently of the active
        #predicate iterator. Do not turn an inactive mapped player into a
        #non-player merely because it did not contribute to Filter M0.
        matching = [index for index, handle in enumerate(players["mapping_handles"])
                    if handle == owner]
        require(len(matching) <= 1, "Source owner mapping is ambiguous")
        source_word = None
        if matching:
            row_address = pointer(players["pool"] + matching[0] * players["stride"],
                                  players["stride"])
            source_word = read.word(row_address + 0x4C)
        #00158470 loads the complete word;00158474 uses PPC slw. High26 bits
        #do not invalidate that operation. Bit5 of its low6 yields zero.
        mask = slw_one(source_word) if source_word is not None else 0
        mask |= convert(link34, stack + [owner])
        mask |= convert(link30, stack + [owner])
        observed[owner] = dict(entity=owner, address=row, link30=link30,
                               link34=link34, active_player=player is not None,
                               source_word4c=source_word,
                               source_shift6=(source_word & 63) if source_word is not None else None,
                               mask=mask)
        return mask

    contributions = [convert(players[label]["guardian"], [])
                     for label in ("own", "other")]
    result = 0
    for owner in roots:
        result |= convert(owner, [])
    diagnostic["source_conversions"] = list(observed.values())
    diagnostic["participant_source_masks"] = contributions
    return result, contributions


def qualify(client, image, context_check, characters, diagnostic, sticky=None, deadline=None):
    read = Reads(client, diagnostic, deadline=deadline)
    sticky = {} if sticky is None else sticky
    failure = None
    result = None
    try:
        before = context_check()
        diagnostic["context_before"] = before
        anchor(sticky, "context", before, diagnostic)
        image.verify_critical(read)
        #Qualify the native context capability before waiting for an event's
        #Monitor authority or spawned Source. This is still not a field result.
        source_mode(read, image, diagnostic)
        namespace = registry(read)
        diagnostic["namespace"] = namespace
        monitor = binding(read, namespace, 221, 28,
            [0x80D5E35C, 0x160, 0x808005B9], 0x808005C3, 0x808006EB)
        filters = binding(read, namespace, 222, 33,
            [0x80D5E328, 0x2E4, 0x8080069E], INVALID, 0x80800750)
        source = binding(read, namespace, 41, 4,
            [0x80D5E3BC, 0x334, 0x808007DD], 0x80800387, 0x808007D9)
        diagnostic["bindings"] = dict(monitor=monitor, filters=filters, source=source)
        for item in (monitor, filters, source):
            anchor(sticky, "binding-" + str(item["index"]),
                   dict(pair=item["pair"], sensor_handle=item["sensor_handle"],
                        family=item["family"], map_association=item["map_association"]), diagnostic)
        definition = resource(read, 0x80D5E35C) + 0x160
        identity_require(read.words(definition + 0x44, 2) == [REGISTRY, 0x04000029],
                         "Monitor authored Source is not exact F4:41")
        authority = read.words(monitor["body"] + 0x108, 3, True)
        require(authority[:2] == [REGISTRY, 0x210000DE],
                "Monitor received Filter is not exact F33:222")
        anchor(sticky, "whole-monitor-authority", authority, diagnostic)
        player_filter(read, filters)
        players = player_rows(read, characters[0], characters[1], before["guardian"])
        diagnostic["players"] = players
        anchor(sticky, "players", [{key: players[label][key] for key in
               ("index", "guardian", "character", "bit44", "source_word4c")}
               for label in ("own", "other")], diagnostic)
        masks = effective_mask(read, namespace, players)
        diagnostic["effective_mask"] = masks
        anchor(sticky, "effective-selection", {key: masks[key]
               for key in ("Q", "M0", "R", "M")}, diagnostic)
        source_owner = read.word(source["body"] + 0x2E4)
        generation = read.word(source["body"] + 0x1F0)
        presence = read.byte(source["body"] + 0x1F4, True)
        anchor(sticky, "source-owner-generation", [source_owner, generation], diagnostic)
        require(generation < 0x80000000 and presence == 1,
                "exact source object is absent or lacks a live generation")
        physical = physical_source(read, source_owner, diagnostic)
        anchor(sticky, "physical-source-handles", {key: physical[key] for key in
               ("source_owner", "component_handle", "interface_handle", "physical_handle")}, diagnostic)
        roots = contact_entities(read, physical["physical"], diagnostic)
        occupancy, contributions = source_mask(read, roots, players, diagnostic)
        selected_contributions = [mask & masks["M"] for mask in contributions]
        require(all(mask.bit_count() == 1 for mask in selected_contributions)
                and selected_contributions[0] & selected_contributions[1] == 0
                and selected_contributions[0] | selected_contributions[1] == masks["M"],
                "Source+4c contributions do not independently cover Filter+44 selection")
        intersection = occupancy & masks["M"]
        predicted = dict(AnyMatched=intersection != 0,
                         AllMatched=intersection == masks["M"],
                         MatchedCount=intersection.bit_count())
        sensed = read.words(monitor["body"] + 0x114, 3, True)
        result = dict(qualified=True, M=masks["M"], S=occupancy, I=intersection,
                      predicted=predicted, authority=authority,
                      cached_sense_words=sensed,
                      cached_sense_is_fresh_wire_proof=False,
                      source_generation=generation,
                      limit="Read-only source/mask qualification. Whole actual C06 freshness and visible/gameplay consumer require independent trial evidence.")
    except BaseException as error:
        failure = error
    finally:
        # Dynamic refusals do not omit late ownership/process/source checks.
        try:
            read.finish()
        except BaseException as error:
            if (failure is None or isinstance(error, IdentityChanged)
                    or isinstance(failure, Unsettled)
                    or isinstance(error, Unsettled) and not isinstance(failure, IdentityChanged)):
                failure = error
        diagnostic["read_count"] = read.count
        try:
            after = context_check()
            diagnostic["context_after"] = after
            if "context_before" in diagnostic:
                identity_require(after == diagnostic["context_before"],
                                 "process/peer/player/current context changed")
        except BaseException as error:
            if (failure is None or isinstance(failure, Unsettled)
                    or not isinstance(error, Unsettled)):
                failure = error
            else:
                diagnostic["secondary_context_refusal"] = dict(
                    type=type(error).__name__, reason=str(error))
        diagnostic["qualified"] = failure is None
    if failure is not None:
        diagnostic["refusal"] = dict(type=type(failure).__name__, reason=str(failure))
        raise failure
    return result


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--tools", type=Path, default=Path("/run/tools"))
    parser.add_argument("--pid", type=int, required=True)
    parser.add_argument("--start-ticks", type=int, required=True)
    parser.add_argument("--character", type=lambda value: int(value, 0), required=True)
    parser.add_argument("--other-character", type=lambda value: int(value, 0), required=True)
    parser.add_argument("--image-elf", type=Path, required=True)
    parser.add_argument("--image-sha256", required=True)
    parser.add_argument("--expect", type=Path,
                        help="hold full identities/selection from an earlier qualified output")
    parser.add_argument("--port", type=int, default=28012)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args(argv)
    require(args.pid > 0 and args.start_ticks > 0 and 0 < args.character < 1 << 64
            and 0 < args.other_character < 1 << 64
            and args.character != args.other_character,
            "exact distinct characters and owned PID/start are required")
    sys.path.insert(0, str(args.tools))
    from rpcs3_assist_probe import AssistReadRace, player_snapshot, process_identity
    from rpcs3_transition_state import verify_peer
    from rpcs3ctl import PineClient
    require(not args.output.exists() and args.output.parent.is_dir(),
            "new output path in an existing owned directory is required")
    reader_sha256 = hashlib.sha256(Path(__file__).read_bytes()).hexdigest()
    proof_sha256 = hashlib.sha256(Path(__file__).with_name("native-source185.json").read_bytes()).hexdigest()
    sticky = {}
    try:
        if args.expect is not None:
            baseline = json.loads(args.expect.read_text())
            required = {"context", "binding-221", "binding-222", "binding-41", "players",
                        "whole-monitor-authority", "effective-selection",
                        "source-owner-generation", "physical-source-handles"}
            require(baseline.get("qualified") is True
                    and isinstance(baseline.get("anchors"), dict)
                    and required <= set(baseline["anchors"])
                    and baseline.get("reader_sha256") == reader_sha256
                    and baseline.get("native_source_proof_sha256") == proof_sha256
                    and baseline.get("image_sha256") == args.image_sha256,
                    "expected baseline must hold qualified anchors from this exact helper/image")
            sticky = baseline["anchors"]
        image = Image(args.image_elf, args.image_sha256)
        client = PineClient(args.port)
    except BaseException as error:
        with args.output.open("x") as stream:
            stream.write(json.dumps(dict(qualified=False, phase="image-or-client-preflight",
                refusal=dict(type=type(error).__name__, reason=str(error)),
                writes=0, controls=0, guest_calls=0), indent=2) + "\n")
        return 2
    expected_process = (args.pid, args.start_ticks)

    def context():
        identity_require(process_identity() == expected_process, "tracked process lifetime differs")
        verify_peer(args.port, args.pid)
        identity_require(client.query_string("uuid") == UUID
                         and client.query_string("id") == "NPUB31202"
                         and client.query_string("game-version") == "01.24"
                         and client.status()["status"] == "running", "actual game image/state differs")
        world = pointer(client.read("read32", 0x01ABC8AC), 0x94)
        identity_require(client.read("read32", world + 0x90) == 8, "exact Moon Current8 required")
        try:
            actor, guardian = player_snapshot(client)
        except AssistReadRace as error:
            #The standard helper raises this only after its same-owner
            #recheck. Restart the whole read; never accept the torn pose.
            raise Unsettled("standard same-owner pose read raced: " + str(error)) from error
        identity_require(client.read("read32", 0x01ABC8AC) == world
                         and client.read("read32", world + 0x90) == 8
                         and process_identity() == expected_process,
                         "owned current context changed within bracket")
        verify_peer(args.port, args.pid)
        return dict(pid=args.pid, start_ticks=args.start_ticks, uuid=UUID,
                    world=world, current=8, guardian=guardian)

    attempts = []
    result = None
    deadline = time.monotonic() + 8
    for ordinal in range(3):
        diagnostic = dict(attempt=ordinal, started=time.time())
        attempts.append(diagnostic)
        try:
            result = qualify(client, image, context,
                             (args.character, args.other_character), diagnostic, sticky,
                             deadline=deadline)
            break
        except Unsettled:
            if ordinal == 2 or time.monotonic() >= deadline:
                break
            time.sleep(0.05)
        except BaseException:
            break
    output = dict(qualified=result is not None, result=result, attempts=attempts,
                  anchors=sticky,
                  reader_sha256=reader_sha256, native_source_proof_sha256=proof_sha256,
                  image_sha256=args.image_sha256,
                  writes=0, controls=0, guest_calls=0,
                  limit="No native gameplay/visual grade or actual wire freshness is supplied.")
    with args.output.open("x") as stream:
        stream.write(json.dumps(output, indent=2) + "\n")
    return 0 if result is not None else 2


if __name__ == "__main__":
    raise SystemExit(main())
