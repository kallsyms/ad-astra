#!/usr/bin/env python3
"""Bounded read-only reproduction of the owned 00581308 interface query.

No inputs, guest calls, writes, scans or retries. The caller supplies the
already-qualified player/context bracket. Unsupported layouts refuse; they do
not prove absence. See effect-identifier-source-review001.json.
"""
import hashlib
import struct
import time

from rpcs3_ammo_pickups import checked_pointer

INVALID = 0xFFFFFFFF
INTERFACE = 0x808027DC
DEFINITION_CLASS = 0x8080255D
DARKNESS = 0xE40065E2
MAX_OBJECTS = 64
MAX_METADATA_BYTES = 1 << 20
MAX_BLOB = 32768


def signed(value, bits=32):
    return value - (1 << bits) if value & (1 << (bits - 1)) else value


def resource_bank(handle):
    if not isinstance(handle, int) or not 0 <= handle < INVALID:
        raise RuntimeError('missing full resource handle')
    shifted = signed(handle) >> 13
    return shifted & (((shifted & INVALID) >> 18) | 0x3FF)


class Reads:
    """Use the standard checked guest-pointer domain, never slot stride as size."""
    def __init__(self, client):
        self.client = client
        self.deadline = time.monotonic() + 10
        self.bytes = 0
        self.held = []
        self.assets = {}

    def words(self, address, count, hold=True):
        checked_pointer(address, count * 4)
        if count < 0 or time.monotonic() > self.deadline or self.bytes + count * 4 > MAX_METADATA_BYTES:
            raise RuntimeError('effect metadata read exceeds 10s/1MiB guard domain')
        self.bytes += count * 4
        values = self.client.read_many([('read32', address + 4 * i) for i in range(count)])
        if hold:
            self.held.append((address, values))
        return values

    def word(self, address):
        return self.words(address, 1)[0]

    def half(self, address):
        if address & 1:
            raise RuntimeError('unaligned source mask halfword')
        value = self.word(address & ~3)
        return (value >> (16 if address & 3 == 0 else 0)) & 0xFFFF

    def resource(self, handle):
        bank = resource_bank(handle)
        wrapper = checked_pointer(self.word(0x01896D50))
        pools = checked_pointer(self.word(wrapper))
        descriptor = checked_pointer(pools + bank * 64, 64)
        storage = checked_pointer(self.word(descriptor + 0x10))
        stride, mask = self.words(descriptor + 0x30, 2)
        if not 0 < stride <= 1 << 20:
            raise RuntimeError('unsupported resource slot stride')
        slot = checked_pointer(storage + (handle & 0x1FFF) * stride, 12)
        word8 = self.word(slot + 8)
        root = checked_pointer((slot - (word8 & mask)) & INVALID)
        return dict(handle=handle, bank=bank, descriptor=descriptor, storage=storage,
                    stride=stride, mask=mask, slot=slot, word8=word8, address=root)

    def blob(self, handle):
        if handle in self.assets:
            return self.assets[handle]
        allocation = self.resource(handle)
        size = self.word(allocation['address'])
        if not 0x30 <= size <= MAX_BLOB or size & 3:
            raise RuntimeError('unsupported self-declared metadata blob extent')
        values = self.words(allocation['address'], size // 4)
        if values[0] != size:
            raise RuntimeError('metadata extent changed while read')
        raw = struct.pack('>' + 'I' * len(values), *values)
        result = dict(allocation=allocation, bytes=size, words=values,
                      sha256=hashlib.sha256(raw).hexdigest())
        self.assets[handle] = result
        return result

    def recheck(self):
        for address, expected in tuple(self.held):
            if self.words(address, len(expected), False) != expected:
                raise RuntimeError('effect object/source/eligibility metadata changed during read')


def export_rows(blob, guid):
    """002049e0 hash probe; parameterized from identity v004's blob parser."""
    words = blob['words']
    size = blob['bytes']
    if words[0] != size or words[2] != 0x80800906:
        raise RuntimeError('unsupported complete entity-definition blob')
    base = 0x28
    seed, capacity, relative, _, export_relative, count = words[10:16]
    if not capacity or capacity & (capacity - 1) or capacity > 4096:
        raise RuntimeError('unsupported interface hash capacity')
    hashes = base + signed(relative) + 0x18
    rows = base + signed(export_relative) + 0x20
    if (hashes < base or hashes + capacity * 8 > size or rows < base
            or rows + count * 28 > size or hashes & 3 or rows & 3):
        raise RuntimeError('interface hash/export extent outside complete definition')
    value = ((guid ^ seed) + (guid << 4)) & INVALID
    value ^= value >> 10
    value = (value + (value << 7)) & INVALID
    value ^= value >> 13
    bucket = value & (capacity - 1)
    for _ in range(capacity):
        found, packed = words[hashes // 4 + bucket * 2:hashes // 4 + bucket * 2 + 2]
        if found == guid:
            first, length = packed >> 16, packed & 0x7FFF
            if first >= 0x8000 or not length or first + length > count:
                raise RuntimeError('matching interface export range outside definition')
            return [dict(offset=rows + i * 28, words=words[rows // 4 + i * 7:rows // 4 + i * 7 + 7])
                    for i in range(first, first + length)]
        if not packed & 0x8000:
            return []
        bucket = (bucket + 1) & (capacity - 1)
    raise RuntimeError('unterminated interface hash probe')


def next_eligible(read, record, start):
    """001fb9cc/001fc554: option1 uses the ADDRESS compact ROOT+14."""
    for index in range(start, len(record['exports'])):
        row = record['exports'][index]['words']
        mask_index, mask = signed(row[0] >> 16, 16), row[0] & 0xFFFF
        # This is an explicit narrow positive-reader domain, not native false.
        if not 0 <= mask_index < 64:
            raise RuntimeError('unsupported signed eligibility-mask index')
        address = record['root'] + 0x14 + 2 * mask_index
        observed = read.half(address)
        masked = bool(observed & mask)
        record['mask_reads'].append(dict(index=index, mask_index=mask_index,
                                         mask=mask, address=address, value=observed, skipped=masked))
        if not masked:
            return index
    return None


def selected_record(records):
    """001fbdb4 mode0: greatest CURRENT signed row+8, strict INT_MIN sentinel."""
    selected, greatest = None, -(1 << 31)
    for index, record in enumerate(records):
        current = record['current']
        if current is not None:
            priority = signed(record['exports'][current]['words'][2])
            if priority > greatest:
                selected, greatest = index, priority
    return selected


def identifier(read, record, export):
    row = export['words']
    if row[3] != DEFINITION_CLASS:
        raise RuntimeError('unsupported Identifier interface receiver class')
    metadata = read.blob(row[6])
    words = metadata['words']
    count, relative = words[3], signed(words[4])
    if words[2] != INTERFACE or not 2 <= count <= 64 or relative < 0 or relative & 3:
        raise RuntimeError('Identifier metadata header differs from declared interface')
    if relative + 0x20 + count * 16 > metadata['bytes']:
        raise RuntimeError('Identifier method rows exceed declared metadata extent')
    table = relative // 4
    if words[table + 3:table + 8] != [0x80800184, count, 0x808005C0, 0, 0]:
        raise RuntimeError('Identifier method-array descriptor differs from source')
    method, adjustment = words[table + 0x38 // 4:table + 0x40 // 4]
    body = read.resource(record['handle'])
    if body['address'] != record['root'] or row[1] > 1 << 20 or abs(signed(adjustment)) > 65536:
        raise RuntimeError('runtime This resource/offset exceeds guarded export domain')
    component = checked_pointer(record['root'] + row[1], 8)
    adjusted = checked_pointer(component + signed(adjustment), 8)
    opd = method
    if method & 1:
        vtable = checked_pointer(read.word(adjusted))
        opd = read.word(checked_pointer(vtable + method - 1))
    if not 0x01800000 <= opd < 0x018A0000:
        raise RuntimeError('Identifier OPD outside qualified executable range')
    code, toc = read.words(opd, 2)
    if (code, toc) != (0x004A0CB4, 0x01891798):
        raise RuntimeError('Identifier callback/TOC differs from exact getter')
    source_handle, offset = read.words(adjusted, 2)
    if source_handle != row[4]:
        raise RuntimeError('adjusted This does not own the exported component definition')
    definition = read.blob(source_handle)
    if offset & 3 or offset + 0x58 > definition['bytes'] or row[5] >= definition['bytes']:
        raise RuntimeError('own definition offset/view exceeds complete source blob')
    if definition['words'][offset // 4 + 2] != DEFINITION_CLASS:
        raise RuntimeError('adjusted This definition root is not embedded8080255d')
    return dict(object_handle=record['handle'], export=export, metadata=metadata,
                body=body, component=component, adjustment=signed(adjustment), adjusted=adjusted,
                method=method, opd=opd, code=code, toc=toc, source_handle=source_handle,
                source_offset=offset, definition=definition,
                definition_root=definition['allocation']['address'] + offset,
                identifier=definition['words'][(offset + 0x54) // 4])


def enumerate_owned(read, guardian, result):
    data, stride, capacity = read.words(0x01A1D9E8, 3)
    if stride != 0xC0 or not 1 <= capacity <= 8192 or guardian & 0x1FFF >= capacity:
        raise RuntimeError('owned entity pool/slot outside qualified domain')
    entity = checked_pointer(data + (guardian & 0x1FFF) * stride, stride)
    actual = read.word(entity + 0x0C)
    current = read.word(entity + 0x3C)
    result['entity'] = dict(data=data, stride=stride, capacity=capacity, row=entity,
                            guardian=actual, object_head=current)
    if actual != guardian or guardian == INVALID:
        raise RuntimeError('full owned entity generation changed')
    query_wrapper = checked_pointer(read.word(0x018F2580))
    query_handle = read.word(query_wrapper)
    if query_handle != INTERFACE:
        raise RuntimeError('installed Identifier query schema differs from808027dc')
    query = read.resource(query_handle)
    guid = read.word(query['address'] + 4)
    if guid in (0, INVALID):
        raise RuntimeError('unsupported installed query GUID')
    result['query'] = dict(wrapper=query_wrapper, handle=query_handle, allocation=query, guid=guid)
    pool = read.words(0x01A21CB0, 10)
    storage, stride, capacity, mask = pool[2], pool[3], pool[4], pool[9]
    if stride != 0x18 or not 1 <= capacity <= 8192:
        raise RuntimeError('unsupported positive object indirection pool')
    checked_pointer(storage, capacity * stride)
    result.update(object_pool=pool, objects=[], selected=[], native_exhausted=False)
    seen, records = set(), []
    while current != INVALID:
        if current in seen or len(seen) >= MAX_OBJECTS or current & 0x1FFF >= capacity:
            raise RuntimeError('owned chain is cyclic or outside bounded object domain')
        seen.add(current)
        slot = checked_pointer(storage + (current & 0x1FFF) * stride, 0x18)
        slot_words = read.words(slot, 6)
        root = checked_pointer((slot - (slot_words[2] & mask)) & INVALID, 0x18)
        header = read.words(root, 6)
        item = dict(handle=current, slot=slot, slot_words=slot_words, root=root, header=header,
                    next_handle=slot_words[5], exports=[], mask_reads=[], current=None)
        result['objects'].append(item)
        if not header[0] & 2:
            if header[2] != 0xC or header[3] != 0x80800906:
                raise RuntimeError('unsupported owned object definition view/class')
            definition = read.blob(header[1])
            item['definition'] = definition
            item['exports'] = export_rows(definition, guid)
            if item['exports']:
                item['current'] = next_eligible(read, item, 0)
                records.append(item)
        current = slot_words[5]  # SLOT+14, never compact ROOT+14.
    while True:
        index = selected_record(records)
        if index is None:
            break
        record = records[index]
        export = record['exports'][record['current']]
        result['selected'].append(identifier(read, record, export))
        record['current'] = next_eligible(read, record, record['current'] + 1)
    result['unselected_current_rows'] = [dict(handle=r['handle'], index=r['current'])
                                          for r in records if r['current'] is not None]
    result['native_exhausted'] = True
    result['identifiers'] = [r['identifier'] for r in result['selected']]
    result['darkness_present'] = DARKNESS in result['identifiers']
    result['zero_absent'] = 0 not in result['identifiers']


def inspect(client, guardian, context_check, result):
    """Always retain raw progress/final owner checks, including on refusal."""
    result.update(qualified=False, ready=False, guardian=guardian)
    read = Reads(client)
    try:
        result['context_before'] = context_check()
        if result['context_before']['guardian'] != guardian or result['context_before']['current'] != 0:
            raise RuntimeError('expected owned Crota context changed')
        enumerate_owned(read, guardian, result)
        result.update(qualified=True, ready=result['darkness_present'] and result['zero_absent'])
    except Exception as error:
        result['refusal'] = type(error).__name__ + ': ' + str(error)
        raise
    finally:
        failures = []
        try:
            read.recheck()
        except Exception as error:
            failures.append('metadata: ' + repr(error))
        try:
            result['context_after'] = context_check()
            if result['context_after'] != result.get('context_before'):
                failures.append('owned context changed')
        except Exception as error:
            failures.append('context: ' + repr(error))
        result['bytes_read'] = read.bytes
        result['assets'] = read.assets
        if failures:
            result.update(qualified=False, ready=False, final_recheck_refusals=failures)
            raise RuntimeError('effect final readback refused: ' + '; '.join(failures))
    return result
