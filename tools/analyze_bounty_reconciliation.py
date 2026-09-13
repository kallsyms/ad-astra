#!/usr/bin/env python3
"""Correlate native bounty counter updates, C12 incidents, and menu redemption.

Defaults to the July 30 Invincible! trial. Records exact frame identities,
including connection and payload (frame_order alone is not unique). This does
not infer arbitrary incident payload fields or execute any game actions.
"""
import argparse
import json
from pathlib import Path

from analyze_collection_trial import incident
from diff_bap_capture import load_frames
from verify_bubble_roundtrip import Bits


def selected_progressions(data):
    """Bounded sparse 80801714 prefix; returns None for other variants."""
    b = Bits(data)
    if any(b.u(1) for _ in range(3)):
        return None
    if b.u(1):
        if b.u(1):
            b.u(32)
        if b.u(1):
            for _ in range(320):
                for width in (16, 64, 32, 32, 32):
                    if b.u(1):
                        b.u(width)
    if b.u(1):  # 808019ff
        for _ in range(2):
            if b.u(1):
                b.u(16)
        if b.u(1):
            for _ in range(16):
                for width in (16, 32, 4, 2):
                    if b.u(1):
                        b.u(width)
    if b.u(1):  # root.5 remains unsupported.
        return None
    if b.u(1):  # root.6: activity status 808017b9, ending in one bool.
        for width in (16, 16, 32, 32, 64, 1):
            b.u(width)
    if b.u(1) or not b.u(1):
        return None
    count = b.u(7)
    entries = {}
    for slot in range(127):
        values = [b.u(width)-(1 << (width-1)) if b.u(1) else None
                  for width in (32, 32, 32, 16)]
        if any(v is not None for v in values):
            entries[slot] = values
    return count, entries


def analyze(path, key):
    frames = sorted(load_frames(path), key=lambda f: (f.frame_ts or 0, f.frame_order or 0))
    incidents, updates, claims = [], [], []
    progression_state = {}
    for f in frames:
        ref = dict(connection=f.conn_index, frame_order=f.frame_order, time=f.frame_ts)
        if f.id == 8 and len(f.payload) > 21 and int.from_bytes(f.payload[9:13], 'big') == 0x12:
            try:
                d = incident(f.payload[21:])
            except (ValueError, IndexError):
                continue
            if {606, 1484, 1893, 3044} <= set(d['events']):
                incidents.append(dict(**ref, **d, envelope_hex=f.payload[21:].hex()))
        if f.id == 10 and len(f.payload) == 17 and f.payload[:2] == b'\x01\x92':
            b = Bits(f.payload)
            b.u(17)
            if b.u(64) == key:
                claims.append(dict(**ref, request_hex=f.payload.hex(), raw_kind=b.u(16), count=b.u(32)-0x80000000,
                                   before_progressions=json.loads(json.dumps(progression_state.get(f.conn_index, {})))))
        for p in f.parents:
            for c in p.children:
                if c.token == 0xeb4b8439:
                    try:
                        decoded = selected_progressions(c.payload)
                    except (IndexError, ValueError):
                        decoded = None
                    if decoded:
                        count, entries = decoded
                        state = progression_state.setdefault(f.conn_index, {})
                        for slot, values in entries.items():
                            prior = state.setdefault(slot, [None]*4)
                            for i, value in enumerate(values):
                                if value is not None:
                                    prior[i] = value
                        for claim in claims:
                            if claim['connection'] == f.conn_index and 'after_progressions' not in claim:
                                claim['after_progressions'] = json.loads(json.dumps(state))
                                claim['progression_response_frame'] = f.frame_order
                                claim['progression_count'] = count
                if c.token == 0x0eb6ac38 and c.key == key and len(c.payload) == 33:
                    b = Bits(c.payload)
                    if b.u(7) == 1:
                        updates.append(dict(**ref, value=b.u(32)-0x80000000, counter_hex=c.payload.hex()))
    # Match each increment to one preceding, distinct report. Coalesced TCP
    # packets can carry multiple incidents sharing frame_order/time.
    consumed = set()
    for u in updates:
        candidates = [(i, e) for i, e in enumerate(incidents)
                      if i not in consumed and 0 <= u['time'] - e['time'] < 1]
        if candidates:
            i, e = candidates[0]
            consumed.add(i)
            u['incident'] = e
            u['delay_seconds'] = round(u['time'] - e['time'], 6)
    return dict(source=str(path), runtime_key_hex=f'{key:016x}',
                updates=updates, claims=claims,
                claim_delay_after_last_counter_seconds=(round(claims[0]['time']-updates[-1]['time'], 6)
                                                       if claims and updates else None),
                scope='C12 envelope and capture-correlated kill family; event-specific fields remain opaque')


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument('capture', type=Path)
    p.add_argument('--runtime-key', default='60000019d7d7bb09')
    p.add_argument('--output', required=True, type=Path)
    args = p.parse_args()
    result = analyze(args.capture, int(args.runtime_key, 16))
    args.output.parent.mkdir(parents=True, exist_ok=True)
    args.output.write_text(json.dumps(result, indent=2) + '\n')
    print(json.dumps(dict(updates=len(result['updates']), matched=sum('incident' in u for u in result['updates']),
                          claims=result['claims'], claim_delay=result['claim_delay_after_last_counter_seconds']), indent=2))


if __name__ == '__main__':
    main()
