#!/usr/bin/env python3
"""Read the exact native candidate/contact comparison; never call guest code."""
import copy
import read_crota_volume_source as source

INVALID = 0xFFFFFFFF
MAX_PARENTS = 8


class UnsupportedMapping(RuntimeError):
    """Guard-domain refusal, not native false membership."""


def pools(client):
    result = dict(entity_data=client.read('read32', 0x01A1D9E8),
                  entity_stride=client.read('read32', 0x01A1D9EC),
                  entity_to_key=client.read('read32', 0x01A203E4),
                  candidate_data=client.read('read32', 0x01A21CB8),
                  candidate_stride=client.read('read32', 0x01A21CBC),
                  candidate_mask=client.read('read32', 0x01A21CD4),
                  contact_data=client.read('read32', 0x01A204A8),
                  contact_stride=client.read('read32', 0x01A204AC))
    for name in ('entity_data', 'entity_to_key', 'candidate_data', 'contact_data'):
        source.pointer(result[name], name)
    if result['entity_stride'] != 0xC0:
        raise UnsupportedMapping('unsupported full-entity table stride')
    for name in ('candidate_stride', 'contact_stride'):
        if not 4 <= result[name] <= 1 << 20 or result[name] & 3:
            raise UnsupportedMapping('unsupported ' + name)
    return result


def candidate_key(client, guardian, pool, path):
    """001b3ddc: full mapped key, with entity-parent fallback."""
    entity, seen = guardian, set()
    for _ in range(MAX_PARENTS):
        if entity == INVALID or entity in seen:
            raise UnsupportedMapping('missing or cyclic candidate parent chain')
        seen.add(entity)
        index = entity & 0x1FFF
        row = source.pointer(pool['entity_data'] + index * pool['entity_stride'], 'candidate entity row')
        actual = client.read('read32', row + 0x0C)
        step = dict(entity=entity, entity_row=row, actual_entity=actual)
        path.append(step)
        if actual != entity:
            raise UnsupportedMapping('full candidate/parent entity generation changed')
        address = source.pointer(pool['entity_to_key'] + index * 4, 'entity key mapping')
        mapped = client.read('read32', address)
        step.update(mapping_address=address, mapped_key=mapped)
        if mapped != INVALID:
            slot = source.pointer(pool['candidate_data'] + (mapped & 0x1FFF) * pool['candidate_stride'], 'mapped candidate slot')
            tagged = client.read('read32', slot + 8)
            displacement = tagged & pool['candidate_mask']
            resolved = source.pointer((slot - displacement) & 0xFFFFFFFF, 'mapped candidate object')
            gate = client.read('read32', source.pointer(resolved + 0x14C, 'mapped candidate gate'))
            step.update(slot=slot, slot_word8=tagged, displacement=displacement, object=resolved, gate14c=gate)
            if gate != INVALID:
                return mapped  # The key is NOT the +14c value or the Guardian ID.
        entity = client.read('read32', row + 0x2C)
        step['parent'] = entity
    raise UnsupportedMapping('candidate parent chain exceeds bounded reader domain')


def contact_key(client, pointer, pool, record):
    """001c0a8c→001b3e9c→001c2de0→001c2d18, big endian."""
    pointer = source.pointer(pointer, 'raw contact record')
    packed = client.read('read32', pointer + 0x0C)
    kind, index = (packed >> 8) & 0xFF, packed >> 16
    record.update(pointer=pointer, packed=packed, kind_byte=kind, short_index=index)
    if kind != 0:
        record['comparison_key'] = INVALID  # Exact native nonmatching branch.
        return INVALID
    if index == 0xFFFF:
        # Native selects reserved row8191; no unobserved sentinel invariant.
        raise UnsupportedMapping('type0/indexffff reserved-row behavior is outside this positive guard domain')
    if index > 0x1FFF:
        raise UnsupportedMapping('contact index exceeds narrow guard domain; native full16 metadata bounds are unqualified')
    slot = index & 0x1FFF
    row = source.pointer(pool['contact_data'] + slot * pool['contact_stride'], 'contact index row')
    key = client.read('read32', row)
    record.update(slot_index=slot, row=row, comparison_key=key)
    return key


def physical_source(client, snapshot):
    values = {}
    for name in ('regular', 'volume'):
        item = snapshot[name]
        pair = source.words(client, item['pair_address'], 3)
        if pair != item['pair']:
            raise RuntimeError('fixed reference triplet changed before resolution')
        allocation = source.resource(client, pair[0])
        if allocation != item['allocation']:
            raise RuntimeError('fixed reference/resource source changed')
        values[name] = dict(pair=pair, allocation=allocation)
    receiver = snapshot['volume']['receiver']
    physical = client.read('read32', receiver + 4)
    if physical != snapshot['physical_handle']:
        raise RuntimeError('fixed volume physical handle changed before resolution')
    allocation = source.resource(client, physical)
    contacts = client.read('read32', allocation['address'] + 0x28)
    if (physical != snapshot['physical_handle'] or allocation != snapshot['physical']
            or contacts != snapshot['contacts_pointer']):
        raise RuntimeError('fixed volume physical source changed')
    values.update(physical_handle=physical, physical=allocation, contacts_pointer=contacts)
    return values


def list_readback(client, snapshot, observed):
    """One compact coherent vector read; no cross-snapshot list invariant."""
    data, count = source.words(client, snapshot['contacts_pointer'] + 0x14, 2)
    observed.update(data=data, count=count)
    if count > 64:
        raise UnsupportedMapping('contact count exceeds bounded reader domain')
    if count:
        source.pointer(data, 'contact list data')
    raw = source.words(client, data, count) if count else []
    observed['raw'] = raw
    after = source.words(client, snapshot['contacts_pointer'] + 0x14, 2)
    observed['metadata_after'] = after
    if after != [data, count] or (count and source.words(client, data, count) != raw):
        raise source.ContactReadUnready('contact vector changed during compact read', snapshot)
    return raw


def first_match(client, raw, key, pool, observed, snapshot):
    observed.update(visited=[], match_index=None)
    for index, pointer in enumerate(raw):
        record = {}
        observed['visited'].append(record)
        if contact_key(client, pointer, pool, record) == key:
            observed['match_index'] = index
            break  # 00156460 never dereferences later raw entries.
    count = len(observed['visited'])
    observed['unvisited_raw'] = raw[count:]
    for record in observed['visited']:
        repeated = {}
        if client.read('read32', record['pointer'] + 0x0C) != record['packed']:
            raise source.ContactReadUnready('visited contact header changed during bracket', snapshot)
        contact_key(client, record['pointer'], pool, repeated)
        if repeated != record:
            raise source.ContactReadUnready('visited contact conversion changed during bracket', snapshot)
    return observed['match_index'] is not None


def inspect(client, guardian, snapshot, context_check, result):
    """One coherent membership bracket, including final checks on refusal."""
    result.update(qualified=False, guardian=guardian, candidate_path=[])
    result['guard_domain'] = 'At most 8 parents/64 contacts, bounded word pointers/strides, type0 short indices above1fff (includingffff) refuse. Compact vector/visited conversion coherence is a reader condition, not native whole-list equality across snapshots.'
    expected_pool = expected_source = None
    try:
        result['context_before'] = context_check()
        expected_pool = pools(client)
        result['pools_before'] = expected_pool
        expected_source = physical_source(client, snapshot)
        result['source_before'] = expected_source
        key = candidate_key(client, guardian, expected_pool, result['candidate_path'])
        if key == INVALID:
            raise UnsupportedMapping('invalid candidate key cannot be a positive comparison witness')
        result['candidate_key'] = key
        members = []
        result['lists'] = []
        for _ in range(2):
            bracket = {}
            result['lists'].append(bracket)
            raw = list_readback(client, snapshot, bracket)
            bracket['member'] = first_match(client, raw, key, expected_pool, bracket, snapshot)
            members.append(bracket['member'])
        if members[0] != members[1]:
            raise source.ContactReadUnready('owned membership changed between coherent vector reads', snapshot)
        result['member'] = members[-1]
        result['held'] = dict(guardian=guardian, candidate_key=key, member=result['member'],
                              candidate_path=copy.deepcopy(result['candidate_path']), pools=expected_pool)
        result['qualified'] = True
    except Exception as error:
        result['refusal'] = type(error).__name__ + ': ' + str(error)
        raise
    finally:
        # Never omit the owned/context/source/pool tail merely because mapping
        # failed. Any failed recheck still refuses; no native false is invented.
        failures = []
        checks = [('pools_after', lambda: pools(client), expected_pool),
                  ('source_after', lambda: physical_source(client, snapshot), expected_source)]
        if 'candidate_key' in result and expected_pool is not None:
            def repeated_candidate():
                path = []
                key = candidate_key(client, guardian, expected_pool, path)
                return dict(key=key, path=path)
            checks.append(('candidate_after', repeated_candidate,
                           dict(key=result['candidate_key'], path=result['candidate_path'])))
        checks.append(('context_after', context_check, result.get('context_before')))
        for name, read, expected in checks:
            try:
                value = read()
                result[name] = value
                if expected is not None and value != expected:
                    failures.append(name + ' changed')
            except Exception as error:
                failures.append(name + ': ' + repr(error))
        if failures:
            result['qualified'] = False
            result['final_recheck_refusals'] = failures
            raise RuntimeError('membership final owner/current/source/pool recheck refused: ' + '; '.join(failures))
    return result
