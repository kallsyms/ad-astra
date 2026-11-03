#!/usr/bin/env python3
"""Inventory story control traffic and strictly parse known sensor record framing.

Record keys identify replicated resources, not proven sensor-class names or
enemy types. Payload bits remain opaque. Unknown framing is reported, not guessed.
"""
import argparse
from collections import Counter
import hashlib
import json
from pathlib import Path

from verify_bubble_roundtrip import Bits, authority


def first_sense_record(data):
    """Decode only the first record identifier of the observed C06 stream.

    The 10 prefix bits and variable payload/tail are not interpreted here.
    Unlike S05, C06 does not have the same 32-bit record-length field.
    """
    b = Bits(data)
    prefix = b.u(10)
    if not b.u(1):
        return None
    return dict(prefix=prefix, key=f"{b.u(32):08x}",
                variant=b.u(7)-1, index=b.u(16)-32768,
                payload_start_bit=b.pos)


def sensor_records(data, include_payload=False):
    b = Bits(data)
    epoch = b.u(8)
    owners = []
    enabled = None
    count = None
    if b.u(1):
        enabled = [bool(b.u(1)) for _ in range(65)]
        if b.u(1):
            # Optional biased signed32; it does not control the fixed65 slots.
            count = b.u(32) - 0x80000000 if b.u(1) else None
            for slot in range(65):
                owner = b.u(64) if b.u(1) else None
                generation = b.u(16) if b.u(1) else None
                ready = bool(b.u(1))
                if owner is not None or generation is not None or ready:
                    owners.append(dict(slot=slot, enabled=enabled[slot], owner=owner,
                                       generation=generation, ready=ready))
    sequence, stream_start = b.u(32), bool(b.u(1))
    records = []
    while b.u(1):
        key, variant, index = b.u(32), b.u(7)-1, b.u(16)-32768
        length = b.u(32)
        if length > len(data)*8-b.pos:
            raise ValueError("record length exceeds body")
        value = b.u(length)
        # Preserve the legacy digest of the right-aligned integer for existing
        # summaries. payload_sha256 below hashes the emitted MSB-aligned bytes.
        records.append(dict(key=f"{key:08x}", variant=variant, index=index,
                            bits=length, sha256=hashlib.sha256(
                                value.to_bytes((length+7)//8, 'big')).hexdigest()))
        if include_payload:
            payload = (value << (-length % 8)).to_bytes((length+7)//8, 'big')
            records[-1]['payload_hex'] = payload.hex()
            records[-1]['payload_sha256'] = hashlib.sha256(payload).hexdigest()
    remaining = len(data)*8-b.pos
    if remaining > 7 or b.u(remaining):
        raise ValueError("unrecognized sensor tail")
    return dict(epoch=epoch, sequence=sequence, stream_start=stream_start, enabled=enabled, owner_count=count, owners=owners,
                records=records)


def frames(path):
    connection = -1
    text = path.read_text()
    lines = text.splitlines()
    for index, line in enumerate(lines):
        try:
            row = json.loads(line)
        except json.JSONDecodeError:
            if index == len(lines)-1 and not text.endswith('\n'):
                break  # The live trace writer may be partway through a row.
            raise
        if row.get('kind') == 'bap_connection':
            connection += 1
        if row.get('kind') == 'bap_frame':
            yield row.get('conn_index', connection), row


def analyze(path, connections):
    result = {'capture': str(path), 'connections': {}}
    for connection, r in frames(path):
        if connection not in connections or r['id'] not in (8, 9):
            continue
        c = result['connections'].setdefault(str(connection), dict(
            counts=Counter(), sensors=[], sense_first_records=[], authority=[], malformed_envelopes=[],
            record_keys=Counter(), record_payload_versions={}))
        p = bytes.fromhex(r['payload_hex'])
        client = r['id'] == 8
        if len(p) < 17:
            c['malformed_envelopes'].append(r['frame_order']); continue
        kind, size = int.from_bytes(p[9:13], 'big'), int.from_bytes(p[13:17], 'big')
        if len(p) != 17+size+(4 if client else 0):
            c['malformed_envelopes'].append(r['frame_order']); continue
        c['counts'][f"{'C>S' if client else 'S>C'}:{kind:02x}"] += 1
        event = dict(frame=r['frame_order'], time=r['frame_ts'], bytes=size)
        if client and kind == 6 and p[17:21] == bytes(4):
            try:
                first = first_sense_record(p[21:])
                if first:
                    c['sense_first_records'].append({**event, **first})
            except ValueError:
                pass
        # Request selector precedes the real schema body; the historical
        # envelope's trailing word is the last four bytes of that schema.
        if client and kind == 0x15 and p[17:21] == bytes(4):
            try:
                c['authority'].append({**event, **authority(p[21:])})
            except ValueError:
                pass
        if not client and kind == 5:
            try:
                parsed = sensor_records(p[17:])
                records = parsed.pop('records')
                event.update(parsed, record_count=len(records),
                             keys=dict(Counter(x['key'] for x in records)))
                for rec in records:
                    c['record_keys'][rec['key']] += 1
                    ident = f"{rec['key']}:{rec['variant']}:{rec['index']}"
                    versions = c['record_payload_versions'].setdefault(ident, [])
                    digest = f"{rec['bits']}:{rec['sha256']}"
                    if digest not in versions:
                        versions.append(digest)
            except ValueError as exc:
                event['unparsed'] = str(exc)
                event['body_sha256'] = hashlib.sha256(p[17:]).hexdigest()
            c['sensors'].append(event)
    return result


def main():
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument('capture', type=Path)
    ap.add_argument('--connection', type=int, action='append', required=True)
    ap.add_argument('--output', type=Path, required=True)
    args = ap.parse_args()
    result = analyze(args.capture, set(args.connection))
    args.output.write_text(json.dumps(result, indent=2)+'\n')
    for conn, c in result['connections'].items():
        print(json.dumps(dict(connection=conn, counts=c['counts'],
              sensors_parsed=sum('unparsed' not in s for s in c['sensors']),
              sensors_total=len(c['sensors']), record_keys=c['record_keys'])))


if __name__ == '__main__':
    main()
