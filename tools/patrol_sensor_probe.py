#!/usr/bin/env python3
"""Prepare one explicit S05 record experiment for -patrol-sensor-probe-file.

No network I/O. Atomically replaces the opt-in server's local request file.
Select records by key:variant:index, using * only for variant/index wildcards.
Capture selection requires an exact connection and frame, and rejects ambiguous
multiple matching S05 bodies. Inventory/ownership rows are never emitted.
"""
import argparse
import hashlib
import json
from pathlib import Path
from analyze_story_sensors import frames, sensor_records


def encode_records(records, stream_start=True):
    chunks = [format(0, '08b'), '0', format(0, '032b'), str(int(stream_start))]
    for r in records:
        value = bytes.fromhex(r['payload_hex'])
        bits = ''.join(format(x, '08b') for x in value)[:r['bits']]
        if len(bits) != r['bits']:
            raise ValueError('short record payload')
        chunks += ['1', format(int(r['key'], 16), '032b'), format(r['variant']+1, '07b'),
                   format(r['index']+32768, '016b'), format(r['bits'], '032b'), bits]
    bits = ''.join(chunks)+'0'
    bits += '0'*(-len(bits) % 8)
    return int(bits, 2).to_bytes(len(bits)//8, 'big')


def set_spinmetal_state(record, counter, enabled):
    """Observed Mothyards family-4 update: change counter and enabled bool.

    The remaining typed reference is invalid and the dynamic argument array
    empty in this supported 93-bit form. Same-counter bool edits did not apply
    to the visible node in the live test; callers must advance the counter.
    """
    if (record['key'] != 'bdf9e3c6' or record['variant'] != 4
            or not 0 <= record['index'] <= 6 or record['bits'] != 93
            or not 1 <= counter <= 0x7ffffffe or type(enabled) is not bool):
        raise ValueError('unsupported Spinmetal state probe')
    raw = bytes.fromhex(record['payload_hex'])
    template = bytes.fromhex('e0000000702393b8a01fffc0')
    if len(raw) != len(template):
        raise ValueError('unexpected Spinmetal state length')
    bits = ''.join(f'{x:08b}' for x in raw)
    expected = ''.join(f'{x:08b}' for x in template)
    if bits[:2] != '11' or bits[35:] != expected[35:]:
        raise ValueError('unsupported Spinmetal reference/argument state')
    bits = bits[:2]+f'{counter+0x80000000:032b}'+str(int(enabled))+bits[35:]
    result = dict(record, payload_hex=int(bits, 2).to_bytes(12, 'big').hex())
    result['sha256'] = hashlib.sha256(int(bits[:93], 2).to_bytes(12, 'big')).hexdigest()
    return result


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument('trace', type=Path)
    p.add_argument('--connection', type=int, required=True)
    p.add_argument('--frame', type=int, required=True)
    p.add_argument('--record', action='append', required=True)
    p.add_argument('--role', type=int, choices=[1, 2, 3], required=True)
    p.add_argument('--id', required=True)
    p.add_argument('--phase', choices=['live', 'scene', 'scene-add', 'bootstrap-choice'], default='live',
                   help='scene replaces destination records; scene-add appends primary records; bootstrap-choice changes field 7 of the three captured family-16 choice records')
    p.add_argument('--change-counter', type=int, help='override observed Spinmetal family-4 change counter')
    p.add_argument('--enabled', choices=['true', 'false'], help='requires --change-counter; live Spinmetal probes only')
    p.add_argument('--output', type=Path, required=True)
    a = p.parse_args()
    if (a.change_counter is None) != (a.enabled is None):
        p.error('--change-counter and --enabled must be supplied together')
    if a.change_counter is not None and (a.phase != 'live' or a.role != 3):
        p.error('Spinmetal state override requires live destination role 3')
    if a.phase == 'scene' and a.role != 3:
        p.error('scene replacement requires destination role 3')
    if a.phase in ['scene-add', 'bootstrap-choice'] and a.role != 1:
        p.error('primary initialization experiments require role 1')
    selectors = [s.lower().split(':') for s in a.record]
    if any(len(s)!=3 for s in selectors):
        p.error('record must be key:variant:index')
    matches = []
    for c, row in frames(a.trace):
        if c != a.connection or row['frame_order'] != a.frame or row['id'] != 9:
            continue
        b = bytes.fromhex(row['payload_hex'])
        if len(b)<17 or int.from_bytes(b[9:13], 'big') != 5:
            continue
        if len(b)!=17+int.from_bytes(b[13:17], 'big'):
            raise ValueError('invalid S05 envelope')
        d = sensor_records(b[17:], True)
        records = [r for r in d['records'] if any(all(s=='*' or s==v for s,v in zip(sel,
                   [r['key'],str(r['variant']),str(r['index'])])) for sel in selectors)]
        if records:
            matches.append((d, records))
    if len(matches)!=1:
        raise ValueError(f'expected exactly one matching S05 body, found {len(matches)}')
    d, records = matches[0]
    if a.change_counter is not None:
        records = [set_spinmetal_state(r, a.change_counter, a.enabled == 'true') for r in records]
    body = encode_records(records, d['stream_start'])
    if sensor_records(body)['records'] != [{k:v for k,v in r.items() if k!='payload_hex'} for r in records]:
        raise ValueError('record roundtrip failed')
    request = dict(id=a.id, role=a.role, bubble=48, body_hex=body.hex())
    if a.phase != 'live':
        request['phase'] = a.phase
    temp = a.output.with_name(a.output.name+'.tmp')
    temp.write_text(json.dumps(request, indent=2)+'\n')
    temp.replace(a.output)
    print(json.dumps(dict(id=a.id, role=a.role, records=[f"{r['key']}:{r['variant']}:{r['index']}" for r in records],
                         source=str(a.trace), frame=a.frame, output=str(a.output))))

if __name__ == '__main__':
    main()
