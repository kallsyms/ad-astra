"""Read-only Guardian carrier observer for the staged-publication trial.

Run in the owned RPCS3 container with the current tools directory on PYTHONPATH.
Re-resolve stable handles before and after every sample; publish no torn samples.
This script never calls guest functions or writes game state.
"""
import argparse
import json
import struct
import time
from rpcs3ctl import PineClient
from rpcs3_sensor_catalog import catalog

c = None
u = lambda addr: c.read('read32', addr)
def words(addr, count):
    return c.read_many([('read32', addr + 4*i) for i in range(count)])
def pointer(addr):
    if not 0x10000 <= addr < 0x80000000:
        raise RuntimeError('guest pointer outside validated range')
    return addr

def resolve(handle):
    if handle == 0xffffffff:
        raise RuntimeError('absent resource')
    index = (handle >> 13) & (0x3fff if handle & 0x80000000 else 0x3ff)
    table = u(u(0x01896d50)) + index*64
    base, stride, mask = c.read_many([('read32', table+16), ('read32', table+48), ('read32', table+52)])
    if not 0 < stride <= 1048576:
        raise RuntimeError('resource stride')
    slot = pointer(base + (handle & 8191)*stride)
    return pointer((slot - (u(slot+8) & mask)) & 0xffffffff)

def authority(entry):
    sensor = entry['sensor_address']
    offset, index = c.read_many([('read32', sensor+0x28), ('read16', sensor+0x2c)])
    start, _, stride = words(0x01917100, 3)
    if not 0 < index <= 1024 or not 0 < stride <= 4096:
        raise RuntimeError('sensor manager')
    return pointer(u(0x01917100 + start + index*stride + 0x30) + offset)

def carrier(actor_handle):
    table, stride = words(0x01a1e168, 2)
    if stride != 0x28e0:
        raise RuntimeError('actor table stride')
    actor = pointer(table + (actor_handle & 8191)*stride)
    full_handle, owner = words(actor+0x2c, 2)
    if full_handle != actor_handle:
        raise RuntimeError('actor generation changed')
    table, stride = words(0x01a1d9e8, 2)
    if stride != 0xc0:
        raise RuntimeError('entity table stride')
    entity = pointer(table + (owner & 8191)*stride)
    if u(entity+12) != owner:
        raise RuntimeError('entity generation changed')
    interface_handle = u(u(0x018e92d0))
    if interface_handle != 0x80801404:
        raise RuntimeError('transport interface changed')
    target_hash = u(resolve(interface_handle)+4)
    base, stride = words(0x01a21cb8, 2)
    mask = u(0x01a21cd4)
    handle = u(entity+0x3c)
    seen = set()
    while handle != 0xffffffff:
        if handle in seen or len(seen) >= 64:
            raise RuntimeError('component chain')
        seen.add(handle)
        slot = pointer(base + (handle & 8191)*stride)
        component = pointer((slot-(u(slot+8)&mask)) & 0xffffffff)
        header = words(component, 4)
        meta = pointer(resolve(header[1]) + header[2] + 0x1c)
        m = words(meta, 6)
        capacity = m[1]
        if not 0 < capacity <= 4096 or capacity & (capacity-1):
            raise RuntimeError('interface map capacity')
        if not header[0] & 2:
            entries = words(meta+m[2]+0x18, capacity*2)
            for index in range(capacity):
                if entries[index*2] != target_hash:
                    continue
                first = entries[index*2+1] >> 16
                count = entries[index*2+1] & 0x7fff
                if first == 65535 or count != 1:
                    raise RuntimeError('ambiguous transport interface')
                record = words(meta+m[4]+0x20+first*28, 7)
                obj = pointer(component+record[1])
                desc = resolve(record[6])
                vm = pointer(desc+u(desc+0x10))
                method, adjustment = words(vm+0x28, 2)
                if method & 1:
                    method = u(pointer(method + u(pointer(obj+adjustment))-1))
                if words(method, 2)[0] != 0x00c962f0:
                    raise RuntimeError('unexpected transport implementation')
                definition_handle, definition_offset = words(obj, 2)
                definition = pointer(resolve(definition_handle)+definition_offset)
                delay_bits = c.read_many([('read32', definition+0x90), ('read32', definition+0xb0)])
                delays = [struct.unpack('>f', v.to_bytes(4, 'big'))[0] for v in delay_bits]
                provider_ref = words(obj+0xe8, 4)
                provider_desc = resolve(provider_ref[0])
                provider_obj = pointer(resolve(provider_ref[1])+provider_ref[2])
                provider_vm = pointer(provider_desc+u(provider_desc+0x10))
                provider_method, adjustment = words(provider_vm+0x78, 2)
                if provider_method & 1:
                    provider_method = u(pointer(provider_method+u(pointer(provider_obj+adjustment))-1))
                return dict(actor=actor, actor_handle=actor_handle, entity=entity, owner=owner,
                            component_handle=handle, component=component, component_header=header, object=obj,
                            definition_ref=[definition_handle, definition_offset],
                            definition=definition, delays=delays, provider_ref=provider_ref,
                            provider_object=provider_obj, provider_method=words(provider_method, 2),
                            provider_words=words(provider_obj, 0x100), provider_definition=words(definition, 0x40))
        handle = u(slot+0x14)
    return None


class TornRead(RuntimeError):
    """A sample straddled a relocation or changed identity; discard it."""


def coherent_sample(bind, read, expected_identity):
    before = bind()
    values = read(before)
    after = bind()
    if before['identity'] != expected_identity or after['identity'] != expected_identity:
        raise TornRead('stable sensor identity changed')
    if before['storage'] != after['storage'] or before['carrier_identity'] != after['carrier_identity']:
        raise TornRead('storage or carrier identity changed during sample')
    return before, values


def resolve_sensor(entry, offset):
    resource = pointer(resolve(entry['resource_handle']) + offset)
    sensor_handle = u(resource + 0x104)
    sensor = resolve(sensor_handle)
    current = dict(entry, resource_address=resource, sensor_address=sensor)
    return dict(resource=resource, sensor=sensor, authority=authority(current),
                resource_identity=words(resource, 3) + [sensor_handle],
                sensor_identity=words(sensor, 4) + [u(sensor + 0x3c)])


def bind_current(entries, offsets):
    sensors = [resolve_sensor(entry, offset) for entry, offset in zip(entries, offsets)]
    handle = u(sensors[0]['resource'] + 0x174)
    transport = carrier(handle) if handle != 0xffffffff else None
    carrier_identity = None
    if transport:
        carrier_identity = {name: transport[name] for name in (
            'actor_handle', 'owner', 'component_handle', 'component_header',
            'definition_ref', 'provider_ref', 'provider_method')}
    storage = [[item['resource'], item['sensor'], item['authority']] for item in sensors]
    storage.append(None if not transport else [transport[name] for name in (
        'actor', 'entity', 'component', 'object', 'definition', 'provider_object')])
    return dict(sensors=sensors, transport=transport, carrier_identity=carrier_identity,
                identity=[c.read('read16', 0x01a1dec0)] + [
                    [item['resource_identity'], item['sensor_identity']] for item in sensors],
                storage=storage)


def read_state(binding):
    actor, squad = binding['sensors']
    ar, aa, sr, sa = actor['resource'], actor['authority'], squad['resource'], squad['authority']
    fields = {}

    def add(name, address, count=1, op='read32'):
        stride = {'read32': 4, 'read16': 2, 'read8': 1}[op]
        fields[name] = [(op, address + i * stride) for i in range(count)]

    add('actor_auth', aa, 2)
    add('actor_commands', aa + 0xb0, 3)
    add('cohort_count', aa + 0x8c0)
    add('cohort_refs', aa + 0x8c4, 4)
    add('cohort_generation', aa + 0x904)
    add('actor_runtime', ar + 0x108, 14)
    add('actor_handle', ar + 0x174)
    add('cohort_stage', ar + 0xa14, op='read8')
    add('squad_auth_count', sa + 0x2c)
    add('squad_auth_demand', sa + 0x30, 8, 'read16')
    add('squad_auth_routing', sa + 0x60, 6)
    add('squad_demand', sr + 0x384, 8, 'read16')
    add('squad_reserved', sr + 0x128, 8)
    add('squad_members', sr + 0x1d8, 17)
    transport = binding['transport']
    if transport:
        obj = transport['object']
        add('carrier_actor_identity', transport['actor'] + 0x2c, 2)
        add('carrier_entity_identity', transport['entity'] + 12)
        add('carrier_component_header', transport['component'], 4)
        add('carrier_phases', obj + 0xf8, 2, 'read8')
        add('carrier_deadline', obj + 0xfc)
        add('carrier_squads', obj + 0x100, 17)
        add('carrier_members', obj + 0x144, 0x90)
        add('provider_state', transport['provider_object'], 0x100)
    values = c.read_many([op for group in fields.values() for op in group])
    row = {}
    offset = 0
    for name, group in fields.items():
        row[name] = values[offset:offset + len(group)]
        offset += len(group)
    if transport and (row['carrier_actor_identity'] != [transport['actor_handle'], transport['owner']]
                      or row['carrier_entity_identity'] != [transport['owner']]
                      or row['carrier_component_header'] != transport['component_header']):
        raise TornRead('carrier changed during state read')
    if row['cohort_count'][0] > 8 or row['squad_auth_count'][0] > 8 or row['squad_members'][0] > 32:
        raise TornRead('native vector bound')
    return row


def emit(**row):
    print(json.dumps(dict(time=time.time(), **row)), flush=True)


def main():
    global c
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--seconds', type=float, default=240)
    parser.add_argument('--wait-seconds', type=float, default=1800)
    parser.add_argument('--interval', type=float, default=.04)
    args = parser.parse_args()
    c = PineClient()
    if c.query_string('uuid') != 'PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a':
        raise RuntimeError('unsupported executable UUID')
    deadline = time.monotonic() + args.wait_seconds
    while time.monotonic() < deadline:
        try:
            snap = catalog(c)
            found = {(e['variant'], e['index']): e for e in snap['sensors'] if e['key'] == '9243dffb'}
            if (2, 5) in found and (1, 14) in found:
                break
        except RuntimeError as error:
            emit(status='waiting', reason=str(error))
        time.sleep(2)
    else:
        raise RuntimeError('Divide never bound')
    entries = [found[(2, 5)], found[(1, 14)]]
    if [(e['auth_schema'], e['sense_schema']) for e in entries] != [
            ('80800868', '808005d9'), ('8080071e', '80800357')]:
        raise RuntimeError('sensor schemas changed')
    offsets = [e['resource_address'] - resolve(e['resource_handle']) for e in entries]
    if any(offset < 0 or offset > 1048576 for offset in offsets):
        raise RuntimeError('invalid resource component offset')
    bind = lambda: bind_current(entries, offsets)
    initial = bind()
    expected_identity = initial['identity']
    emit(status='bound', entries=entries, binding=initial, interval=args.interval)
    storage = None
    carrier_identity = None
    epoch = 0
    failures = 0
    samples = 0
    carrier_seen = False
    while time.monotonic() < deadline:
        started = time.monotonic()
        try:
            binding, row = coherent_sample(bind, read_state, expected_identity)
        except RuntimeError as error:
            failures += 1
            emit(status='rejected-sample', reason=str(error), consecutive=failures)
            if failures >= 5:
                raise RuntimeError('five consecutive guarded sample failures') from error
            time.sleep(args.interval)
            continue
        failures = 0
        if carrier_identity is not None and binding['carrier_identity'] != carrier_identity:
            raise RuntimeError('carrier lifetime changed between samples')
        if binding['carrier_identity'] is not None:
            carrier_identity = binding['carrier_identity']
            if not carrier_seen:
                deadline = time.monotonic() + args.seconds
                carrier_seen = True
        if binding['storage'] != storage:
            epoch += 1
            storage = binding['storage']
            emit(status='storage-epoch', epoch=epoch, binding=binding)
        emit(status='sample', epoch=epoch, duration=time.monotonic() - started, **row)
        samples += 1
        interval = args.interval if binding['transport'] else .25
        time.sleep(max(0, interval - (time.monotonic() - started)))
    emit(status='complete', samples=samples, storage_epochs=epoch)


if __name__ == '__main__':
    main()
