"""Read one owned Exclusion fixed pilot, installed table and engine root.

No guest calls, writes, controls, or inference of a visible model. Full resource
references, large-actor handles and engine entity handles are separate domains.
"""
import argparse
import json
import math
from pathlib import Path
import struct
import sys
import time

sys.path.insert(0, '/run/tools')
ABSENT = 0xFFFFFFFF
UUID = 'PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a'
KEY = 0x420903E4
POSITIONS = ([499.1221618652344, -461.207275390625, 15.102352142333984],
             [472.89154052734375, -475.79534912109375, 22.684906005859375])


def require(value, message):
    if not value:
        raise RuntimeError(message)


def pointer(address, size=4, *, installed=False):
    low, high = (0x10000, 0x80000000) if installed else (0x30000000, 0x68000000)
    require(address % 4 == 0 and low <= address <= high - size,
            'address outside the explicit resource domain')
    return address


def words(client, address, count):
    return client.read_many([('read32', address + 4 * i) for i in range(count)])


def resource(client, handle, *, installed=False):
    require(isinstance(handle, int) and 0 <= handle < ABSENT, 'absent resource handle')
    root = pointer(client.read('read32', 0x01896D50), installed=True)
    tables = pointer(client.read('read32', root), installed=True)
    signed = handle if handle < 0x80000000 else handle - 0x100000000
    shifted = (signed >> 13) & ABSENT
    bank = shifted & ((shifted >> 18) | 0x3FF)
    table = pointer(tables + bank * 64, 64, installed=True)
    data, stride, mask = client.read_many([('read32', table + n) for n in (0x10, 0x30, 0x34)])
    require(0 < stride <= 1 << 20, 'resource stride outside bounded domain')
    slot = pointer(data + (handle & 8191) * stride, 12, installed=installed)
    return pointer((slot - (client.read('read32', slot + 8) & mask)) & ABSENT,
                   installed=installed)


class Read:
    def __init__(self, client):
        self.client, self.guards, self.journal = client, [], []
        self.scalar_guards = []

    def words(self, address, count, *, identity=True):
        value = words(self.client, address, count)
        self.journal.append(dict(address=address, words=value))
        if identity:
            self.guards.append((address, value))
        return value

    def scalar(self, kind, address):
        value = self.client.read(kind, address)
        self.journal.append(dict(kind=kind, address=address, value=value))
        self.scalar_guards.append((kind, address, value))
        return value

    def recheck(self):
        for kind, address, value in self.scalar_guards:
            require(self.client.read(kind, address) == value,
                    'identity/source scalar changed at ' + hex(address))
        for address, value in self.guards:
            require(words(self.client, address, len(value)) == value,
                    'identity/source changed at ' + hex(address))


def selected_registry(read):
    client = read.client
    index = read.scalar('read16', 0x01A1DEC0)
    header = read.words(0x01917100, 3)
    offset, _, stride = header
    require(0 < index <= 1024 and 0 < stride <= 4096, 'selected registry bounds differ')
    address = (0x01917100 + offset + index * stride + 0x30) & ABSENT
    registry = pointer(read.words(address, 1)[0], 0x80000)
    count = read.words(registry + 4, 1)[0]
    require(0 < count <= 64, 'selected key count differs')
    rows = [(i, read.words(registry + 8 + i * 20, 3)) for i in range(count)]
    matches = [(i, row) for i, row in rows if row[2] == KEY]
    require(len(matches) == 1, 'exact Exclusion mission registry is missing/ambiguous')
    row_index, (size, start, _) = matches[0]
    context_handle = read.words(registry + row_index * 20 + 0x14, 1)[0]
    context = resource(client, context_handle)
    require(67 < size <= 8192 and start + size <= 16384, 'required slot span is absent')

    def slot(number):
        pair = read.words(registry + 0x510 + 28 * (start + number), 3)
        require(pair[1] <= 0x10000, 'resource offset exceeds the installed component bound')
        address = pointer(resource(client, pair[0]) + pair[1])
        return pair, address

    return dict(index=index, header=header, registry=registry, row_index=row_index,
                context_handle=context_handle, context=context), slot


def entity_root(read, owner):
    client = read.client
    table, stride = read.words(0x01A1D9E8, 2)
    require(stride == 0xC0, 'engine entity stride differs')
    pointer(table, stride * 8192)
    seen, chain = set(), []
    while True:
        require(owner not in (0, ABSENT) and owner not in seen and len(seen) < 16,
                'entity parent chain is absent/cyclic/unbounded')
        seen.add(owner)
        address = table + (owner & 8191) * stride
        require(read.words(address + 0xC, 1)[0] == owner, 'engine entity generation changed')
        parent = read.words(address + 0x2C, 1)[0]
        chain.append(dict(owner=owner, address=address, parent=parent))
        if parent == ABSENT:
            pose = read.words(address + 0x80, 8, identity=False)
            values = list(struct.unpack('>8f', b''.join(x.to_bytes(4, 'big') for x in pose)))
            require(all(math.isfinite(x) and abs(x) < 10000 for x in values)
                    and abs(sum(x * x for x in values[:4]) - 1) < .02
                    and abs(values[7] - 1) < .001, 'engine root transform is invalid')
            return dict(chain=chain, owner=owner, address=address,
                        quaternion=values[:4], position=values[4:7], raw_pose_words=pose)
        owner = parent


def applicability(read, slot, registry):
    client = read.client
    pair, controller = slot(6)
    definition = read.words(controller, 3)
    require(definition == [0x80D0037B, 0xA64, 0x80800904],
            'exact pilot definition handle/view/schema differs')
    installed = pointer(resource(client, definition[0], installed=True) + definition[1],
                        0x30, installed=True)
    reference = read.words(installed + 0x24, 2)
    require(reference == [KEY, 0x02000006], 'authored activity-context reference differs')
    map_index = read.words(installed + 0x2C, 1)[0]
    require(map_index == 18, 'authored applicability map differs')
    context = resource(client, registry['context_handle'])
    require(context == registry['context'], 'activity-context allocation changed')
    offset, mask = (map_index // 32) * 4, 1 << (map_index & 31)
    active = read.words(pointer(context + 0x844 + offset), 1)[0]
    blocked = read.words(pointer(context + 0x850 + offset), 1)[0]
    require(active & mask and not blocked & mask, 'native map applicability is false')
    return dict(controller=controller, definition=definition, installed_definition=installed,
                reference=reference, map_index=map_index, context_handle=registry['context_handle'],
                context=context, active_mask=active, blocked_mask=blocked, qualified=True)


def pilot(read, slot, registry, expected_index, expected_generation, mode, *, command_count=0):
    client = read.client
    applied_context = applicability(read, slot, registry)
    pair, controller = slot(6)
    sensor_handle = read.words(controller + 0x104, 1)[0]
    sensor = resource(client, sensor_handle)
    require(read.words(sensor, 4) == [KEY, 0x02000006, 0x808005D9, 0x80800868],
            'pilot sensor key/schema differs')
    require(read.words(sensor + 0x3C, 1) == [18], 'pilot map association differs')
    require(not read.scalar('read8', sensor + 0x15)
            and not read.scalar('read8', sensor + 0x42), 'pilot authority is pending')
    generation = read.words(controller + 0x108, 1)[0]
    actor_handle = read.words(controller + 0x174, 1)[0]
    require(generation == expected_generation and generation > 0,
            'cached actor generation differs from the committed publication')
    require(read.scalar('read8', controller + 0x14C) == 0, 'pilot is retired')
    bank_offset = read.words(sensor + 0x28, 1)[0]
    bank = read.scalar('read16', sensor + 0x2C)
    header = read.words(0x01917100, 3)
    require(bank <= 1024, 'pilot authority bank exceeds bounds')
    bank_base = read.words((0x01917100 + header[0] + bank * header[2] + 0x30) & ABSENT, 1)[0]
    authority = pointer((bank_base + bank_offset) & ABSENT, 0x60)
    authority_words = read.words(authority, 0x60 // 4)
    blob = b''.join(x.to_bytes(4, 'big') for x in authority_words)
    require(blob[4:7] == bytes([0, 0, int(mode == 'present')]),
            'held authority enums/Enabled differ')
    require(struct.unpack_from('>I', blob, 0x50)[0] == KEY
            and blob[0x54] == 56 and struct.unpack_from('>h', blob, 0x56)[0] == 67,
            'received route reference differs')
    require(struct.unpack_from('>i', blob, 0x58)[0] == expected_index,
            'received ParameterIndex differs')
    require(authority_words[0] == generation, 'received/applied actor generations differ')
    empty_counts = [read.words(authority + offset, 1)[0] for offset in (0x5C, 0xB8, 0x8C0)]
    require(command_count in (0, 1) and empty_counts == [0, command_count, 0],
            'received named-input/command/passenger vector differs')
    pending = read.words(controller + 0xA08, 3)
    require(pending == [0x811C9DC5, 0xFF00FFFF, ABSENT], 'native route transform is still pending')
    iterator_count = read.words(controller + 0x190, 1)[0]
    require(iterator_count == command_count, 'native executable command iterator count differs')
    result = dict(pair=pair, controller=controller, sensor_handle=sensor_handle, sensor=sensor,
                  generation=generation, actor_handle=actor_handle, mode=mode,
                  authority_address=authority, authority_prefix_hex=blob.hex(),
                  empty_vector_counts=empty_counts, iterator_count=iterator_count, pending_route=pending,
                  parameter_index=expected_index, applicability=applied_context)
    if mode == 'absent':
        require(actor_handle == ABSENT, 'previous actor has not been removed')
        return result
    require(mode == 'present' and actor_handle not in (0, ABSENT), 'new pilot actor is absent')
    actors, stride = read.words(0x01A1E168, 2)
    require(stride == 0x28E0, 'large actor stride differs')
    actor = pointer(actors + (actor_handle & 8191) * stride, 0x34)
    actual, owner = read.words(actor + 0x2C, 2)
    require(actual == actor_handle, 'large actor generation changed')
    root = entity_root(read, owner)
    first_entity = root['chain'][0]['address']
    unit_handle = read.words(first_entity + 0x3C, 1)[0]
    unit = resource(client, unit_handle)
    require(read.words(unit + 4, 1) == [0x80D0BF36]
            and read.words(unit + 0x3C, 1) == [owner], 'pilot body template/owner differs')
    result.update(actor=actor, entity_owner=owner, unit_handle=unit_handle, unit=unit, root=root,
                  distance_to_expected=math.dist(root['position'], POSITIONS[expected_index]))
    return result


def route_table(read, slot):
    pair, wrapper = slot(67)
    handle, offset = read.words(wrapper, 2)
    require(handle == 0x80D00374 and offset == 0x148, 'exact exit67 definition binding differs')
    base = resource(read.client, handle, installed=True)
    tail = pointer(base + offset + 0x44, 0x34, installed=True)
    require(read.words(tail + 0x20, 1) == [2], 'exactly two installed parameters required')
    relative = read.words(tail + 0x24, 1)[0]
    signed = relative if relative < 0x80000000 else relative - 0x100000000
    values = read.words(pointer(tail + signed + 0x34, 8, installed=True), 2)
    require(values == [0, 0x40800000], 'installed exit67 float table differs')
    return dict(pair=pair, wrapper=wrapper, definition_handle=handle, definition_offset=offset,
                definition_base=base, tail=tail, parameter_words=values)


def sample(client, binding, expected_index, source, *, expected_generation=None, mode='present',
           player_only=False, partial=None):
    from rpcs3_assist_probe import process_identity, player_snapshot
    from rpcs3_transition_state import verify_peer
    from read_lair_player_reference import read_player_candidates
    started = time.time()
    identity = tuple(binding['process'])
    require(process_identity() == identity, 'owned native process changed')
    verify_peer(28012, identity[0])
    require(client.query_string('uuid') == UUID and client.status()['status'] == 'running',
            'supported running native required')
    read = Read(client)
    partial = {} if partial is None else partial
    partial['reads'] = read.journal
    for span in source['native_spans']:
        address = int(span['first'], 16)
        raw = bytes.fromhex(span['raw_hex'])
        require(read.words(address, len(raw) // 4) == list(struct.unpack('>' + 'I' * (len(raw) // 4), raw)),
                'canonical route consumer source differs')
    player, guardian = player_snapshot(client, binding.get('guardian'))
    partial.update(process=list(identity), character=binding['character'], guardian=guardian,
                   player=player)
    candidates = read_player_candidates(client, guardian, int(binding['character'], 16))
    selected_f12 = read.words(candidates['player_row'] + 0x50, 1)[0]
    f12 = resource(client, selected_f12)
    require(read.words(f12 + 8, 1) == [0x8080295E], 'selected F12 class differs')
    require(client.read('read64', f12 + 0x180) == int(binding['character'], 16),
            'received selected character differs')
    director = read.words(0x01ABC8AC, 1)[0]
    require(read.words(pointer(director) + 0x90, 1) == [144], 'actual Current144 required')
    registry, slot = selected_registry(read)
    partial['registry'] = registry
    table = route_table(read, slot)
    partial['table'] = table
    context = applicability(read, slot, registry)
    partial['applicability'] = context
    require(player_only or isinstance(expected_generation, int) and expected_generation > 0,
            'committed expected generation is required')
    actuator = None if player_only else pilot(read, slot, registry, expected_index, expected_generation, mode)
    partial['actuator'] = actuator
    read.recheck()
    # Last full tuple read is deliberately after every potentially long source read.
    if not player_only:
        last_actuator = pilot(Read(client), slot, registry, expected_index, expected_generation, mode)
        identity_keys = ('pair', 'controller', 'sensor_handle', 'sensor', 'generation',
                         'actor_handle', 'mode', 'authority_address', 'applicability')
        require(all(last_actuator[key] == actuator[key] for key in identity_keys)
                and (mode == 'absent' or all(last_actuator[key] == actuator[key]
                     for key in ('actor', 'entity_owner', 'unit_handle', 'unit'))
                     and last_actuator['root']['chain'] == actuator['root']['chain']),
                'pilot changed after final reread')
    last, owner = player_snapshot(client, guardian)
    require(process_identity() == identity and owner == guardian
            and last['address'] == player['address'], 'final native/player lifetime changed')
    return dict(qualified=True, started_unix=started, finished_unix=time.time(),
                process=list(identity), character=binding['character'], guardian=guardian,
                current=144, player=player, candidates=candidates, registry=registry,
                table=table, applicability=context, actuator=actuator, reads=read.journal,
                player_only=player_only, visible_model_qualified=False, writes=0, controls=0)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--binding', type=Path, required=True)
    parser.add_argument('--source', type=Path, required=True)
    parser.add_argument('--index', type=int, choices=(0, 1), required=True)
    parser.add_argument('--output', type=Path, required=True)
    parser.add_argument('--player-only', action='store_true')
    parser.add_argument('--generation', type=int)
    parser.add_argument('--mode', choices=('present', 'absent'), default='present')
    args = parser.parse_args()
    from rpcs3ctl import PineClient
    result = dict(qualified=False, started_unix=time.time())
    try:
        result = sample(PineClient(28012), json.loads(args.binding.read_text()), args.index,
                        json.loads(args.source.read_text()), player_only=args.player_only, expected_generation=args.generation,
                        mode=args.mode, partial=result)
    except Exception as error:
        result['error'] = str(error)
    with args.output.open('x') as stream:
        json.dump(result, stream, indent=2)
        stream.write('\n')
    print(json.dumps({key: result.get(key) for key in ('qualified', 'error', 'finished_unix')}))
    return 0 if result['qualified'] else 1


if __name__ == '__main__':
    raise SystemExit(main())
