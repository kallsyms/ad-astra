#!/usr/bin/env python3
"""Replay only retained 74-byte collectible incident bodies and current catalogs."""
import json
import math
from pathlib import Path
import struct
import sys

REPO = Path(__file__).resolve().parents[4]
sys.path.insert(0, str(REPO / 'tools'))
from verify_bubble_roundtrip import Bits


def decode(record):
    if 1504 not in record['events'] or record['arguments']:
        raise ValueError('unsupported incident applicability')
    raw = bytes.fromhex(record['payload_hex'])
    if len(raw) != 74:
        raise ValueError('unsupported observed reference form')
    bits = Bits(raw)
    serial, kind, subject = bits.u(32), bits.u(3) - 1, bits.u(64)
    reference = bits.u(25)
    flags = [bits.u(1) for _ in range(3)]
    unknown_0b = bits.u(2) - 1
    names = [bits.u(32) for _ in range(3)]
    character, team, unknown_28 = bits.u(64), bits.u(6) - 3, bits.u(64)
    unknown_30, unknown_31, unknown_38 = bits.u(3) - 1, bits.u(2) - 1, bits.u(64)
    target = bits.u(32)
    position = [struct.unpack('>f', bits.u(32).to_bytes(4, 'big'))[0] for _ in range(3)]
    map_bubble = bits.u(32) ^ 0x80000000
    consumed = bits.pos
    padding = len(raw) * 8 - consumed
    if consumed != 588 or bits.u(padding) != 0:
        raise ValueError('boundary or padding differs')
    if not all(math.isfinite(v) for v in position) or map_bubble > 255:
        raise ValueError('unsupported position/map')
    if kind != 1 or not subject or subject != character:
        raise ValueError('record does not bind one character')
    return {
        'serial': serial, 'subject_kind': kind,
        'subject_key_hex': f'{subject:016x}',
        'actor_character_hex': f'{character:016x}',
        'actor_reference_observed25': reference,
        'target_hex': f'{target:08x}', 'position': position,
        'map_bubble': map_bubble, 'consumed_bits': consumed,
        'zero_padding_bits': padding,
    }


def main():
    catalog = json.loads((REPO / 'v2/internal/bap/content/patrol_world_collectibles.json').read_text())
    outputs = []
    for name in ['spinmetal-grant', 'ordinary-chest-grant', 'gold-chest-grant']:
        source = REPO / f'captures/rpcs3/analysis/20261005-collectibles/{name}.json'
        data = json.loads(source.read_text())
        record = data['incident'][0]
        result = decode(record)
        matches = []
        if name == 'gold-chest-grant':
            placements = [(None, None, row) for row in catalog['discoveries']]
        else:
            placements = [(controller, i, candidate)
                          for controller in catalog['controllers']
                          for i, candidate in enumerate(controller['candidates'])]
        for controller, index, candidate in placements:
            template = catalog['templates'][candidate['template']]
            scopes = candidate['scopes'] if controller is None else controller['scopes']
            squared = sum((a - b) ** 2 for a, b in zip(candidate['position'], result['position']))
            if template['target'] == result['target_hex'] and squared <= 4 and any(s['map_bubble'] == result['map_bubble'] for s in scopes):
                matches.append({'controller_key': None if controller is None else controller['key'],
                                'controller_index': None if controller is None else controller['index'],
                                'candidate': index, 'template': candidate['template'],
                                'authored_position': candidate['position'],
                                'squared_distance': squared, 'scopes': scopes})
        if not matches:
            raise ValueError(f'{name} has no current authored match')
        outputs.append({'source': str(source.relative_to(REPO)),
                        'frame': record['frame'], 'time': record['time'],
                        'decoded': result, 'current_authored_matches': matches})
    print(json.dumps({'scope': 'Actual retained body re-decode and current authored match only; no current admission/authority execution.',
                      'records': outputs}, indent=2))


if __name__ == '__main__':
    main()
