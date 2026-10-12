#!/usr/bin/env python3
"""Read a live carry component beside its authored family-4 object controller.

This is a development observation, not a server carrier witness. It performs
no input, guest calls, pauses, or memory writes. Native 004d49b8 owns the carry
state byte at +2b0 and the adjacent three-word context; the context words are
preserved without assigning an unproven player identity to any one field.
"""
import argparse
import json
from pathlib import Path
import struct
import time

UUID = 'PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a'
CARRY_RUNTIME = 0x80802719
CARRY_DEFINITION = 0x80802580


def component_contract(path):
    data = path.read_bytes()
    if len(data) < 96 or struct.unpack_from('>I', data)[0] != len(data):
        raise ValueError('invalid component resource size')
    runtime_offset = 8 + struct.unpack_from('>i', data, 8)[0]
    definition_offset = 12 + struct.unpack_from('>i', data, 12)[0]
    if not 4 <= runtime_offset <= len(data) - 32 or not 4 <= definition_offset < len(data):
        raise ValueError('component views outside resource')
    runtime = struct.unpack_from('>I', data, runtime_offset - 4)[0]
    definition = struct.unpack_from('>I', data, definition_offset - 4)[0]
    resource = struct.unpack_from('>I', data, runtime_offset)[0]
    if runtime != CARRY_RUNTIME or definition != CARRY_DEFINITION:
        raise ValueError('unsupported carry component views')
    if struct.unpack_from('>I', data, runtime_offset + 4)[0] != definition_offset:
        raise ValueError('carry definition reference differs from selected view')
    return dict(resource=resource, runtime=runtime, definition=definition,
                definition_offset=definition_offset)


def read_attachment_parent(client, entity_address, entity_handle):
    """Mirror native00136e58's direct-parent player lookup without writes."""
    roots = client.read_many([('read32', address) for address in
                              (0x01a1d9e8, 0x01a1d9ec, 0x01a1d714, 0x01a1d728, 0x01a1d72c)])
    entity_table, entity_stride, mapping, players, player_stride = roots
    if entity_stride != 0xc0 or not 0x60000000 <= entity_table < 0x68000000:
        raise RuntimeError('unexpected attachment entity table')
    if entity_address != entity_table + (entity_handle & 0x1fff) * entity_stride:
        raise RuntimeError('attachment entity address changed')
    owner, parent = client.read_many([('read32', entity_address + offset) for offset in (0xc, 0x2c)])
    if owner != entity_handle:
        raise RuntimeError('attachment entity generation changed')
    result = dict(parent_handle=f'{parent:08x}', has_parent=parent != 0xffffffff,
                  parent_character_key=None)
    if parent != 0xffffffff:
        parent_address = entity_table + (parent & 0x1fff) * entity_stride
        if client.read('read32', parent_address + 0xc) != parent:
            raise RuntimeError('attachment parent generation changed')
        if (player_stride != 0x1b0 or not 0x60000000 <= players < 0x68000000
                or mapping % 4 or not any(lo <= mapping and mapping + 0x58 <= hi
                                         for lo, hi in ((0x30000000, 0x40000000),
                                                        (0x60000000, 0x70000000)))):
            raise RuntimeError('unexpected attachment player mapping')
        handles = client.read_many([('read32', mapping + 8 + index * 4) for index in range(20)])
        matches = [index for index, handle in enumerate(handles) if handle == parent]
        if len(matches) > 1:
            raise RuntimeError('attachment parent has ambiguous player mapping')
        if matches:
            index = matches[0]
            character = client.read('read64', players + index * player_stride + 0x18)
            if (not character or client.read('read32', mapping + 8 + index * 4) != parent
                    or client.read('read64', players + index * player_stride + 0x18) != character):
                raise RuntimeError('attachment player identity changed')
            result.update(parent_character_key=f'{character:016x}', parent_player_index=index)
        if client.read('read32', parent_address + 0xc) != parent:
            raise RuntimeError('attachment parent generation changed during read')
    if (client.read_many([('read32', entity_address + offset) for offset in (0xc, 0x2c)]) != [owner, parent]
            or roots != client.read_many([('read32', address) for address in
                                         (0x01a1d9e8, 0x01a1d9ec, 0x01a1d714, 0x01a1d728, 0x01a1d72c)])):
        raise RuntimeError('attachment lifetime changed during read')
    return result


def read_carry(client, entry, config, contract):
    from rpcs3_assist_probe import process_identity, resolve_component
    from rpcs3_interaction_target import read_target
    from rpcs3_vitality_assist import discover_owned_component

    identity = process_identity()
    target = read_target(client, entry, config)
    owner = int(target['entity_handle'], 16)
    pid, component = discover_owned_component(client, owner, contract['resource'], contract['definition'])
    if pid != identity[0]:
        raise RuntimeError('emulator changed during carry discovery')
    handle = client.read('read32', component + 0x14)
    if resolve_component(client, handle) != component:
        raise RuntimeError('carry component moved during discovery')
    offsets = (0, 4, 8, 0x14, 0x1c)
    expected = [contract['resource'], contract['definition_offset'], contract['definition'], handle, owner]
    if client.read_many([('read32', component + offset) for offset in offsets]) != expected:
        raise RuntimeError('carry component definition or ownership changed')
    state = client.read('read8', component + 0x2b0)
    context = client.read_many([('read32', component + offset) for offset in (0x2b4, 0x2b8, 0x2bc)])
    related = client.read_many([('read32', component + offset) for offset in (0x2f4, 0x2f8)])
    parent = read_attachment_parent(client, target['entity_address'], owner)
    after = read_target(client, entry, config)
    if (process_identity() != identity or resolve_component(client, handle) != component
            or client.read_many([('read32', component + offset) for offset in offsets]) != expected
            or after['entity_handle'] != target['entity_handle']
            or after['sensor_address'] != target['sensor_address']):
        raise RuntimeError('carry lifetime changed during observation')
    return dict(pid=identity[0], process_starttime=identity[1], target=after,
                component_address=component, component_handle=handle, entity=parent,
                state_byte=state, context_words=context,
                context_hex=[f'{word:08x}' for word in context],
                related_offsets=['2f4', '2f8'], related_words=related,
                related_hex=[f'{word:08x}' for word in related])


def main():
    from rpcs3ctl import PineClient, read_pid
    from rpcs3_sensor_catalog import catalog
    from rpcs3_transition_state import verify_peer

    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--key', required=True, type=lambda value: int(value, 16))
    parser.add_argument('--index', required=True, type=int)
    parser.add_argument('--expected-config', required=True, type=lambda value: int(value, 16))
    parser.add_argument('--component-tag', required=True, type=Path)
    parser.add_argument('--pid', type=int)
    parser.add_argument('--port', type=int, default=28012)
    parser.add_argument('--label', required=True)
    parser.add_argument('--output', type=Path)
    args = parser.parse_args()
    args.pid = args.pid or read_pid()
    if (not args.pid or args.pid <= 0 or not 0 <= args.key <= 0xffffffff
            or not 0 <= args.index <= 65535 or not 0 <= args.expected_config <= 0xffffffff):
        parser.error('require positive PID and valid sensor identity and config')
    if args.output is not None and args.output.exists():
        parser.error('output must be a new evidence file')
    verify_peer(args.port, args.pid)
    client = PineClient(args.port)
    if client.query_string('uuid') != UUID:
        raise RuntimeError('unsupported executable')
    contract = component_contract(args.component_tag)
    snapshot = catalog(client)
    matches = [entry for entry in snapshot['sensors']
               if int(entry['key'], 16) == args.key and entry['variant'] == 4 and entry['index'] == args.index]
    if len(matches) != 1:
        raise RuntimeError(f'expected one loaded carry object, found {len(matches)}')
    observation = read_carry(client, matches[0], args.expected_config, contract)
    verify_peer(args.port, args.pid)
    if (observation['pid'] != args.pid or client.query_string('uuid') != UUID
            or client.status()['status'] != 'running'
            or client.read('read16', 0x01a1dec0) != snapshot['activity_registry']):
        raise RuntimeError('emulator or activity changed during carry observation')
    result = dict(time=time.time(), label=args.label, uuid=UUID, mode='read-only',
                  server_carrier_witness=False, atomic_guest_snapshot=False,
                  contract=contract, observation=observation)
    encoded = json.dumps(result, indent=2) + '\n'
    if args.output is None:
        print(encoded, end='')
    else:
        with args.output.open('x') as output:
            output.write(encoded)


if __name__ == '__main__':
    main()
