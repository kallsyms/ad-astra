from pathlib import Path
import hashlib
import json
import struct
import sys

sys.path.insert(0, 'tools')
from analyze_story_sensors import sensor_records
from verify_bubble_roundtrip import Bits
from offline_schema_record import NativeSchemaReader
from decode_bap_schema_bits import ElfImageClient

ROOT = Path('.d1/darkness-implementation-20261017/ttk-pair14c-review')
ELF = Path('.d1/ps3-capture/EBOOT.1.24.elf')
raw = (ROOT / 'reset-prefix.jsonl').read_bytes()
rows = [json.loads(line) for line in raw.splitlines()]
native = NativeSchemaReader(ElfImageClient(ELF, 0x10000))

def field(values, offset, default=None):
    return next((v['value'] for v in values if v['offset'] == offset and v['present']), default)

def signed(value):
    value ^= 0x80000000
    return value - 0x100000000 if value & 0x80000000 else value

def tail(reader, size):
    remaining = size * 8 - reader.pos
    if remaining > 7 or remaining < 0 or reader.u(remaining):
        raise ValueError('nonzero or oversized schema tail')

hardware, characters, tokens = {}, {}, {}
for row in rows:
    if row.get('kind') != 'bap_frame' or row.get('id') != 8:
        continue
    payload = bytes.fromhex(row['payload_hex'])
    if int.from_bytes(payload[9:13], 'big') != 3:
        continue
    conn = row['conn_index']
    b = Bits(payload[21:])
    joined = native.read(b, 0x80800e98)
    tail(b, len(payload[21:]))
    hardware[conn] = int.from_bytes(payload[33:41], 'big')
    characters[conn] = field(field(joined, '10'), '18')
    tokens[int.from_bytes(payload[:8], 'big')] = conn

def world(body):
    b = Bits(body)
    d = {}
    if not b.u(1):
        raise ValueError('absent world authority')
    if b.u(1):
        for n in range(9):
            if b.u(1):
                b.u(1024 if n == 1 else 64 if n == 8 else 4 if n == 0 else 32 if n in (6, 7) else 64)
    if b.u(1):
        for name in ('current', 'requested'):
            if b.u(1):
                v = dict(ordinal=b.u(10)-1, hash=f'{b.u(32):08x}', index=b.u(32)-0x80000000, kind=b.u(2)-1, mode=b.u(2)-1)
                if b.u(1):
                    v['extra'] = b.u(8)
                if b.u(1):
                    flags, role, count = b.u(8), b.u(2)-1, b.u(8)
                    if count > 128:
                        raise ValueError('peer array capacity')
                    b.u(count * 8)
                    owner = b.u(64)
                    v['peer'] = dict(flags=flags, role=role, owner_connection=tokens.get(owner), owner_present=bool(owner))
                d[name] = v
        for name, width, bias in [('flags', 8, 0), ('other_flags', 8, 0), ('state', 3, 1)]:
            if b.u(1):
                d[name] = b.u(width)-bias
    if b.u(1):
        d['reset'] = dict(phase=b.u(3)-1, unknown01=b.u(8), start_tick_wire=b.u(32))
    if b.u(1):
        d['goal'] = dict(phase=b.u(3)-1, unknown00=b.u(8), index=b.u(10)-1, hash=f'{b.u(32):08x}', start_tick_wire=b.u(32))
    tail(b, len(body))
    return d

cutoff = 1792263325.0
maps, ever_enabled, current, last, events, errors = {}, {}, {}, {}, [], []
counts = {}
for row in rows:
    conn = row.get('conn_index')
    if row.get('kind') != 'bap_frame' or row.get('id') not in (8, 9):
        continue
    payload = bytes.fromhex(row['payload_hex'])
    client = row['id'] == 8
    kind = int.from_bytes(payload[9:13], 'big')
    body = payload[21:] if client else payload[17:]
    point = dict(frame=row['frame_order'], time=row['frame_ts'], connection=conn, direction='C' if client else 'S', kind=f'{kind:02x}')
    try:
        if client and kind == 0x15:
            d = world(body)
            if 'current' in d:
                current[conn] = d['current']
            if conn in (6, 7) and row['frame_ts'] >= cutoff:
                events.append(point | {'authority': d})
        elif not client and kind == 5:
            parsed = sensor_records(body, True)
            state = maps.setdefault(conn, {})
            if parsed['enabled'] is not None:
                for slot, enabled in enumerate(parsed['enabled']):
                    state.setdefault(slot, {})['enabled'] = enabled
                    if enabled:
                        ever_enabled.setdefault(conn, set()).add(slot)
                for value in parsed['owners']:
                    state[value['slot']].update({k:value[k] for k in ('owner', 'generation', 'ready') if value[k] is not None})
                if conn in (6, 7) and row['frame_ts'] >= cutoff:
                    owner = state[8]
                    view = {k:v for k,v in owner.items() if k != 'owner'} | {'owner_is_host': owner.get('owner') == hardware[6], 'owner_is_recipient': owner.get('owner') == hardware[conn]}
                    if last.get((conn, 'ownership')) != view:
                        events.append(point | {'epoch':parsed['epoch'], 'ownership8':view})
                        last[(conn, 'ownership')] = view
            if conn not in (6, 7) or row['frame_ts'] < cutoff:
                continue
            for rec in parsed['records']:
                fam = rec['variant']
                if fam not in (16, 34):
                    continue
                b = Bits(bytes.fromhex(rec['payload_hex']))
                reset, present = b.u(1), b.u(1)
                if not present:
                    continue
                if fam == 16:
                    value = dict(phase=b.u(4)-1, unknown01=b.u(3)-1, unknown02=bool(b.u(1)), phase_index=signed(b.u(32)), phase_hash=f'{b.u(32):08x}', map_bubble=signed(b.u(32)))
                else:
                    value = dict(restricted=bool(b.u(1)), boolean1=bool(b.u(1)), enum=b.u(2)-1, running=bool(b.u(1)))
                    for name in ['minimum', 'maximum', 'elapsed', 'remaining', 'sample_tick']:
                        value[name] = signed(b.u(32))
                    value['rate'] = struct.unpack('>f', b.u(32).to_bytes(4, 'big'))[0]
                identity = (conn, rec['key'], fam, rec['index'])
                compare = {k:v for k,v in value.items() if k not in ('sample_tick', 'elapsed')}
                if last.get(identity) != compare:
                    events.append(point | dict(epoch=parsed['epoch'], sequence=parsed['sequence'], record=f"{rec['key']}:{fam}:{rec['index']}", reset=reset, value=value))
                    last[identity] = compare
        elif client and kind in (0x19, 0x20):
            b = Bits(body)
            slot = b.u(8)
            mask = bytes(b.u(8) for _ in range(1536))
            unknown_kind = b.u(3)-1 if kind == 0x19 else None
            tail(b, len(body))
            owner = maps.get(conn, {}).get(slot, {})
            events.append(point | dict(source_slot=slot, mask_bits=sum(x.bit_count() for x in mask), mask_sha256=hashlib.sha256(mask).hexdigest(), unknown_kind=unknown_kind, current=current.get(conn), enabled_before=owner.get('enabled'), ever_enabled_before=slot in ever_enabled.get(conn,set()), owner_is_host=owner.get('owner') == hardware.get(6), owner_is_recipient=owner.get('owner') == hardware.get(conn), generation=owner.get('generation'), same_hardware_as_host=hardware.get(conn) == hardware.get(6), same_hardware_as_guest=hardware.get(conn) == hardware.get(7)))
        elif client and kind == 6 and conn in (6, 7):
            b = Bits(body)
            prefix = b.u(10)
            if not b.u(1):
                continue
            key, fam, idx = b.u(32), b.u(7)-1, b.u(16)-32768
            if fam != 12 or key != 0x4786c0e0 or idx != conn-1 or not b.u(1):
                continue
            values = native.read(b, 0x80802c30)
            core = field(values, '0')
            value = dict(epoch=(prefix>>1)&255, sequence=b.u(32), ordinal=signed(field(core,'0')), ready=bool(field(core,'8')), started=bool(field(core,'9')), dead=bool(field(core,'a')))
            if b.u(1):
                raise ValueError('additional sensed record not consumed')
            tail(b,len(body))
            compare = {k:v for k,v in value.items() if k != 'sequence'}
            if row['frame_ts'] >= cutoff and last.get((conn,'player')) != compare:
                events.append(point | {'own_player':value})
                last[(conn,'player')] = compare
            counts[f'F12_{conn}'] = counts.get(f'F12_{conn}',0)+1
        elif not client and kind == 11 and conn in (6,7) and row['frame_ts'] >= cutoff:
            b = Bits(body)
            assert b.u(1)
            membership = native.read(b,0x808009ed)
            tail(b,len(body))
            data = field(membership,'2e48',[])
            load, goal = field(data,'21c0'), field(data,'21c8')
            value = {}
            if load:
                value['load'] = dict(epoch=field(load,'0'),phase=field(load,'1')-1,counter=signed(field(load,'4')))
            if goal:
                ref=field(goal,'4')
                value['goal'] = dict(phase=field(goal,'0')-1,unknown00=field(ref,'0'),index=field(ref,'4')-1,hash=f"{field(ref,'8'):08x}")
            if value and last.get((conn,'load')) != value:
                events.append(point | dict(revision=field(membership,'0'), **value))
                last[(conn,'load')] = value
    except Exception as exc:
        errors.append(point | {'error':str(exc)})

out = dict(trace_sha256=hashlib.sha256(raw).hexdigest(), trace_bytes=len(raw), elf_sha256=hashlib.sha256(ELF.read_bytes()).hexdigest(), cutoff=cutoff, primary_connections={'host':6,'guest':7}, counts=counts, events=events, errors=errors)
(ROOT/'joined.json').write_text(json.dumps(out,indent=2)+'\n')
print(json.dumps({'event_count':len(events),'errors':errors,'postarm_releases':[e for e in events if e['kind'] in ('19','20') and e['time']>=cutoff],'primary_late_events':[e for e in events if e['connection'] in (6,7) and e['time']>=cutoff and ('authority' not in e or e['time']>=1792263330)]},indent=2))
