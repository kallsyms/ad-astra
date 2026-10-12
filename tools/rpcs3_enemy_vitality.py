#!/usr/bin/env python3
"""Inspect or nonlethally lower one explicitly identified enemy vitality section.

Requires extracted entity/component resources and the exact live owner/PID.
Body is the default; an explicit audited kind0 section may be selected. Only its
two remaining-fraction fields are writable. Raw writes bypass native
damage responses: subsequent real attacks must validate gates and completion.
This one-shot diagnostic never retries writes or adopts replacement entities.
"""
import argparse
import hashlib
import json
import math
from pathlib import Path
import re
import struct
import time

import package_sensor_catalog as package
from package_component_graph import layout
from rpcs3_assist_probe import player_snapshot, process_identity, resolve_component
from rpcs3_mission_target import UUID, current_target
from rpcs3_transition_state import verify_peer
from rpcs3_vitality_assist import discover_owned_component

BODY_NAME = 0x6DFE676D
DEFINITION_SCHEMA = 0x80AABD40


def resource(path, expected_class):
    match = re.fullmatch(r"([0-9a-f]{8})_ref-([0-9a-f]{8})_.*\.bin", path.name)
    if match is None or int(match[2], 16) != expected_class:
        raise ValueError("expected an extracted resource with matching class in filename")
    blob = path.read_bytes()
    if package.word(blob, 0) != len(blob):
        raise ValueError("resource size mismatch")
    return int(match[1], 16), blob


def damage_contract(entity_path, damage_path):
    entity, entity_blob = resource(entity_path, 0x80800734)
    damage, blob = resource(damage_path, 0x80800861)
    if package.word(entity_blob, 8) != 0x80800906:
        raise ValueError("unsupported entity definition")
    components = [package.word(entity_blob, row)
                  for row in package.array(entity_blob, 16, 0x80800715, 12)]
    if components.count(damage) != 1:
        raise ValueError("damage resource is not uniquely bound to this entity")
    views = layout(blob)
    if (views['runtime'] is None or views['runtime']['schema'] != '80aabd3f'
            or views['definition'] is None or views['definition']['schema'] != '80aabd40'):
        raise ValueError("unsupported damage component layout")
    runtime = views['runtime']['offset']
    definition = views['definition']['offset']
    authority = package.array(blob, runtime + 0x28C, 0x808028DF, 4)
    local = package.array(blob, runtime + 0x2B4, 0x80802C31, 40)
    if not 1 <= len(authority) == len(local) <= 64:
        raise ValueError("inconsistent damage pool counts")
    sections = [(package.word(blob, row + 12), blob[row + 0x6C],
                 package.word(blob, row + 0x70)) for row in
                package.array(blob, definition + 0x110, 0x808029BC, 140)]
    bodies = [pool for name, kind, pool in sections if name == BODY_NAME and kind == 0]
    if len(bodies) != 1 or not 0 <= bodies[0] < len(authority):
        raise ValueError("expected one named body section bound to a valid pool")
    body = bodies[0]
    if any(kind == 1 and pool == body for _, kind, pool in sections):
        raise ValueError("body pool aliases a shield section")
    offsets = [row - runtime for row in authority] + [row + 0x24 - runtime for row in local]
    if (len(set(offsets)) != len(offsets)
            or any(offset < 0x2BC or offset + 4 > definition - runtime for offset in offsets)):
        raise ValueError("remaining storage outside serialized runtime or overlapping")
    guards = {}
    for field in (0x28C, 0x2B4):
        for offset in (field, field + 4):
            guards[offset] = package.word(blob, runtime + offset)
        header = field + 4 + struct.unpack('>i', struct.pack('>I', guards[field + 4]))[0]
        for offset in range(header, header + 16, 4):
            guards[offset] = package.word(blob, runtime + offset)
    return dict(entity=entity, damage=damage, definition_offset=definition,
                pools=len(authority), body=body, offsets=offsets, guards=guards,
                sections=[dict(name=name, kind=kind, pool=pool)
                          for name, kind, pool in sections],
                entity_sha256=hashlib.sha256(entity_blob).hexdigest(),
                damage_sha256=hashlib.sha256(blob).hexdigest())


def fractions(words):
    values = [struct.unpack('>f', struct.pack('>I', word))[0] for word in words]
    if any(not math.isfinite(value) or not 0 <= value <= 1 for value in values):
        raise RuntimeError("invalid remaining vitality fraction")
    return values


class EnemyProbe:
    def __init__(self, client, port, pid, owner, contract):
        self.client, self.port, self.owner, self.contract = client, port, owner, contract
        self.identity = process_identity()
        if self.identity[0] != pid:
            raise RuntimeError("tracked emulator PID differs from requested PID")
        self.player_owner = None
        self.guard_process()
        current_target(client, owner, contract['entity'])
        found_pid, component = discover_owned_component(client, owner, contract['damage'], DEFINITION_SCHEMA)
        if found_pid != pid:
            raise RuntimeError("emulator changed during discovery")
        self.handle = client.read('read32', component + 0x14)
        if resolve_component(client, self.handle) != component:
            raise RuntimeError("component moved during discovery; inspect again")

    def guard_process(self):
        client = self.client
        if process_identity() != self.identity:
            raise RuntimeError("emulator lifetime changed")
        verify_peer(self.port, self.identity[0])
        if (client.status()['status'] != 'running' or client.query_string('uuid') != UUID
                or client.query_string('id') != 'NPUB31202'
                or client.query_string('game-version') != '01.24'):
            raise RuntimeError("unsupported executable or emulator state")
        _, player = player_snapshot(client, self.player_owner)
        if player == self.owner:
            raise RuntimeError("enemy probe cannot target the player")
        self.player_owner = player

    def read(self):
        self.guard_process()
        client, contract = self.client, self.contract
        target = current_target(client, self.owner, contract['entity'])
        component = resolve_component(client, self.handle)
        if component + max(contract['offsets']) + 4 > 0x68000000:
            raise RuntimeError("damage storage outside arena")
        offsets = (0, 4, 8, 0x14, 0x1C)
        expected = [contract['damage'], contract['definition_offset'], DEFINITION_SCHEMA,
                    self.handle, self.owner]
        if client.read_many([('read32', component + offset) for offset in offsets]) != expected:
            raise RuntimeError("damage component identity changed")
        guards = contract['guards']
        if client.read_many([('read32', component + offset) for offset in guards]) != list(guards.values()):
            raise RuntimeError("damage pool layout differs from extracted resource")
        words = client.read_many([('read32', component + offset) for offset in contract['offsets']])
        values = fractions(words)
        if (resolve_component(client, self.handle) != component
                or current_target(client, self.owner, contract['entity']) != target):
            raise RuntimeError("target moved during observation")
        return dict(pid=self.identity[0], starttime=self.identity[1], owner=self.owner,
                    component=component, handle=self.handle, target=target,
                    words=words, fractions=values)


def selected_section(contract, name=None):
    """Explicit sections must uniquely own an audited ordinary vitality pool."""
    if name is None:
        return contract['body'], BODY_NAME
    if not 0 <= name <= 0xFFFFFFFF:
        raise ValueError("section name must be a32-bit hash")
    matches = [section for section in contract['sections'] if section['name'] == name]
    if len(matches) != 1:
        raise ValueError("section name is missing or ambiguous")
    section = matches[0]
    pool = section['pool']
    if section['kind'] != 0 or not 0 <= pool < contract['pools']:
        raise ValueError("section must bind a valid kind0 vitality pool")
    if sum(other['pool'] == pool for other in contract['sections']) != 1:
        raise ValueError("section pool aliases another section")
    return pool, name


def lower_section(client, probe, contract, remaining, log, section_name=None):
    pool, name = selected_section(contract, section_name)
    if not math.isfinite(remaining) or not 0 < remaining < 1:
        raise ValueError("remaining fraction must be strictly between zero and one")
    word = struct.unpack('>I', struct.pack('>f', remaining))[0]
    rounded = fractions([word])[0]
    if rounded == 0:
        raise ValueError("remaining fraction rounds to zero")
    before = probe.read()
    indices = (pool, contract['pools'] + pool)
    body_indices = (contract['body'], contract['pools'] + contract['body'])
    if any(before['fractions'][index] <= 0 for index in body_indices):
        raise RuntimeError("target body must still be alive")
    if any(not 0 < rounded < before['fractions'][index] for index in indices):
        raise RuntimeError("selected section must be alive and both storages must decrease")
    writes = [('write32', before['component'] + contract['offsets'][index], word) for index in indices]
    def record(**fields):
        log.write(json.dumps(dict(time=time.time(), **fields)) + '\n')
        log.flush()
    record(status='planned', contract=contract, before=before, writes=writes,
           section_name=f'{name:08x}', selected_pool=pool)
    if probe.read() != before:
        raise RuntimeError("target or vitality changed before write; no write made")
    print(json.dumps(dict(status='writing', writes=writes)), flush=True)
    try:
        client.write_many(writes)
        after = probe.read()
        expected = list(before['words'])
        for index in indices:
            expected[index] = word
        identity_fields = ('component', 'target', 'pid', 'starttime', 'owner', 'handle')
        if (after['words'] != expected or any(after.get(field) != before[field]
                for field in identity_fields if field in before)):
            raise RuntimeError("post-write target or pool mismatch; inspect journal")
        record(status='written', after=after)
    except Exception as exc:
        record(status='failed', reason=str(exc))
        raise


def lower_body(client, probe, contract, remaining, log):
    lower_section(client, probe, contract, remaining, log)


def main():
    from rpcs3ctl import PineClient
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--entity-tag', type=Path, required=True)
    parser.add_argument('--damage-tag', type=Path, required=True)
    parser.add_argument('--owner', type=lambda value: int(value, 0), required=True)
    parser.add_argument('--pid', type=int, required=True)
    parser.add_argument('--ipc-port', type=int, default=28012)
    parser.add_argument('--remaining', type=float)
    parser.add_argument('--section', type=lambda value: int(value, 16),
                        help='opt-in exact authored kind0 section name hash; default is body')
    parser.add_argument('--output', type=Path)
    args = parser.parse_args()
    if args.remaining is not None and args.output is None:
        parser.error('writes require a new --output journal')
    if args.section is not None and args.remaining is None:
        parser.error('--section requires a positive --remaining write request')
    contract = damage_contract(args.entity_tag, args.damage_tag)
    client = PineClient(args.ipc_port)
    probe = EnemyProbe(client, args.ipc_port, args.pid, args.owner, contract)
    print(json.dumps(dict(contract=contract, observation=probe.read())), flush=True)
    if args.remaining is not None:
        with args.output.open('x') as log:
            lower_section(client, probe, contract, args.remaining, log, args.section)


if __name__ == '__main__':
    main()
