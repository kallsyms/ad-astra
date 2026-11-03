#!/usr/bin/env python3
"""Thin owned-context callback for the private effect-Identifier reader.

Bindings come from the same fresh catalog used by the existing Crota reader.
This holds independent Darkness producers, never the changing Shielded list.
No input, writes, discovery scan or process control is performed here.
"""
import read_crota_volume_source as volume
from read_lair_player_reference import read_player_candidates
from rpcs3_assist_probe import player_snapshot, process_identity
from rpcs3_interaction_target import UUID
from rpcs3_transition_state import verify_peer


DARKNESS_HOLDER = ('f72adf7f', 24, 52)
DARKNESS_FILTER = ('f72adf7f', 33, 93)


def bindings(survey):
    result = dict(registry=survey['registry_address'], entries={})
    for key in (DARKNESS_HOLDER, DARKNESS_FILTER):
        entry, = [e for e in survey['sensors']
                  if (e['key'], e['variant'], e['index']) == key]
        result['entries'][str(key)] = {
            name: value for name, value in entry.items()
            if name not in ('initial_pending', 'update_pending')
        }
    return result


def independent_source(client, binding, key):
    entry = binding['entries'][str(key)]
    holder = key == DARKNESS_HOLDER
    auth, sense = ('8080065c', '8080048a') if holder else ('80800750', None)
    if entry['auth_schema'] != auth or entry['sense_schema'] != sense:
        raise RuntimeError('independent Darkness controller schema changed')
    pair = volume.source_pair(client, binding['registry'], 0xF72ADF7F, key[2], False)
    resource, sensor = entry['resource_address'], entry['sensor_address']
    if pair['pair'][0] != entry['resource_handle'] or pair['receiver'] != resource:
        raise RuntimeError('independent Darkness full resource/source binding changed')
    header = volume.words(client, resource, 3)
    extent = 0x17D if holder else 0x2A0
    expected = [0xF72ADF7F, (key[1] << 24) | key[2],
                0x8080048A if holder else 0xFFFFFFFF, int(auth, 16)]
    if not extent <= header[1] <= 0x10000 or volume.words(client, sensor, 4) != expected:
        raise RuntimeError('independent Darkness native header/extent changed')
    if volume.resource(client, client.read('read32', resource + 0x104))['address'] != sensor:
        raise RuntimeError('independent Darkness resource/controller link changed')
    offsets = (0x17C,) if holder else ()
    before = [client.read('read8', resource + off) for off in offsets]
    if not holder:
        before = [client.read('read8', sensor + off) for off in (0x15, 0x42)]
    cache = volume.words(client, resource + 0x110, 24 if holder else 0x190 // 4)
    after = ([client.read('read8', resource + off) for off in offsets] if holder else
             [client.read('read8', sensor + off) for off in (0x15, 0x42)])
    if any(before + after):
        raise RuntimeError('independent Darkness authority dispatch is pending')
    if holder:
        if cache[:5] != [0, 0, 0xF72ADF7F, 0x2100005D, 0xFFFFFFFF]:
            raise RuntimeError('independent Darkness holder lost exact filter93/absent Targets')
    elif cache[0] != 1 or cache[4] != 0x808008F2 or cache[8] >> 24 != 0:
        raise RuntimeError('independent Darkness filter is not the single PlayerInclude predicate')
    return dict(entry=entry, source=pair, header=header, cache_words=cache,
                pending_before=before, pending_after=after)


def context(client, expected, binding):
    """Use as inspect(..., lambda: context(...), ...), with fresh own PID/key."""
    identity = tuple(expected['process'])
    if process_identity() != identity:
        raise RuntimeError('owned emulator process lifetime changed')
    verify_peer(28012, identity[0])
    if (client.query_string('uuid'), client.query_string('id'), client.query_string('game-version')) != (
            UUID, 'NPUB31202', '01.24') or client.status()['status'] != 'running':
        raise RuntimeError('owned game identity/readiness changed')
    _, guardian = player_snapshot(client, expected['guardian'])
    director = volume.pointer(client.read('read32', 0x01ABC8AC), 'director')
    current = client.read('read32', director + 0x90)
    if guardian != expected['guardian'] or current != 0:
        raise RuntimeError('owned Guardian/Crota Current0 changed')
    candidates = read_player_candidates(client, guardian, expected['character'])
    sources = {str(key): independent_source(client, binding, key)
               for key in (DARKNESS_HOLDER, DARKNESS_FILTER)}
    if process_identity() != identity:
        raise RuntimeError('owned process changed during independent source read')
    return dict(process=list(identity), guardian=guardian, current=current,
                director=director, candidates=candidates, independent_darkness_sources=sources)
