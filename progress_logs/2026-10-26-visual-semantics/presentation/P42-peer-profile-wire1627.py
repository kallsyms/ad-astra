#!/usr/bin/env python3
"""Read one actual495 Inspect request/reply; keep raw bodies and names remote."""
import hashlib
import json
from pathlib import Path
import sqlite3
import struct
import sys

ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/identity/paired-public-inspect495')
OUT = Path('/home/nickgregory/d1-visual-semantics-20261026/presentation/pair495-wire1627')
sys.path.insert(0, '/home/nickgregory/d1-visual-semantics-20261026/shared/tools')
from analyze_bap7b_capture import parse_bap7b_payload
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient
from verify_bubble_roundtrip import Bits
import yaml

ACCOUNT = 0x400000001abad13f
CHARACTER = 0x2000000021f35ec8


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def field(fields, offset):
    row, = [entry for entry in fields if entry['offset'] == offset]
    return row['value'] if row['present'] else None


def metadata(row):
    return {key: row[key] for key in ['conn_index', 'frame_order', 'frame_ts', 'context']}


def read_body(reader, body, schema):
    bits = Bits(body)
    fields = reader.read(bits, schema)
    consumed = bits.pos
    padding = len(body) * 8 - consumed
    assert 0 <= padding <= 7 and bits.u(padding) == 0
    return dict(schema=f'{schema:08x}', fields=fields, consumed_bits=consumed,
                zero_padding_bits=padding, bytes=len(body), body_sha256=sha(body))


def main():
    OUT.mkdir(exist_ok=False)
    trace = ROOT / 'server/active-traces495/connection-004.bap.jsonl'
    raw = trace.read_bytes()
    prefix = raw[:raw.rfind(b'\n') + 1]
    rows = list(map(json.loads, prefix.splitlines()))
    assert rows[0]['client'].rsplit(':', 1)[0] == '172.31.195.21'
    assert rows[0]['server'] == '172.31.195.10:10000'
    native_path = ROOT / 'evidence/observer/keyed558.json'
    native_raw = native_path.read_bytes()
    native = json.loads(native_raw)
    assert native['status'] == 'observed' and native['parent_key'] == f'{ACCOUNT:016x}'
    assert native['target_key'] == f'{CHARACTER:016x}' and native['read_only']
    requests = [row for row in rows if row.get('id') == 0x0c and row.get('direction') == 'client_to_server'
                and bytes.fromhex(row['payload_hex']) == b'\x01' + ACCOUNT.to_bytes(8, 'big')]
    request, = requests
    ack, = [row for row in rows if row.get('id') == 0x0d and row.get('direction') == 'server_to_client'
            and row['context'] == request['context'] and row['frame_order'] > request['frame_order']]
    assert bytes.fromhex(ack['payload_hex']) == b'\x00\xc8'
    candidates = []
    for row in rows:
        if row.get('id') != 0x7b or row.get('direction') != 'server_to_client' or row['frame_order'] < request['frame_order']:
            continue
        packet = bytes.fromhex(row['payload_hex'])
        parents = parse_bap7b_payload(row, packet)
        for parent in parents:
            if parent.parent_type == 1 and parent.parent_key == ACCOUNT and parent.flags & 1:
                if any(child.token == 0x58c09878 and child.key == CHARACTER for child in parent.children):
                    candidates.append((row, packet, parents, parent))
    row, packet, parents, parent = candidates[0]
    assert row['frame_order'] == 2448 and request['frame_order'] == 2446
    elf = Path('/home/nickgregory/d1c/rpcs3-config/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.ca.elf')
    assert sha(elf.read_bytes()) == 'c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8'
    reader = NativeSchemaReader(ElfImageClient(elf, 0x10000))
    link_child, = [child for child in parent.children if child.token == 0x536956f0 and child.key == ACCOUNT]
    profile_child, = [child for child in parent.children if child.token == 0x58c09878 and child.key == CHARACTER]
    link = read_body(reader, link_child.payload, 0x8080191c)
    profile = read_body(reader, profile_child.payload, 0x808017a5)
    assert field(link['fields'], '0') == ACCOUNT and field(link['fields'], '8') == CHARACTER
    assert field(link['fields'], '10') is None and field(profile['fields'], '0') == CHARACTER
    link_native = bytes.fromhex(native['native']['link']['raw_hex'])
    profile_native = bytes.fromhex(native['native']['profile']['raw_hex'])
    assert int.from_bytes(link_native[:8], 'big') == ACCOUNT
    assert int.from_bytes(link_native[8:16], 'big') == CHARACTER
    assert int.from_bytes(profile_native[:8], 'big') == CHARACTER
    identity = field(profile['fields'], '8')
    identity_bytes = [field(identity, offset) ^ 0x80 for offset in ['0', '1', '2']]
    assert identity_bytes == list(profile_native[8:11]) == native['native']['identity_bytes']
    build = field(profile['fields'], 'b60')
    level = field(build, '0') - 0x80000000
    light_word = field(build, 'c')
    light = struct.unpack('>f', light_word.to_bytes(4, 'big'))[0]
    assert level == int.from_bytes(profile_native[0xb60:0xb64], 'big', signed=True) == 40
    assert light_word == int.from_bytes(profile_native[0xb6c:0xb70], 'big') and light == 300.0
    equipped = [field(entry, '8') for entry in field(profile['fields'], 'ab0')]
    native_equipped = [int.from_bytes(profile_native[0xab0 + i*8:0xab8 + i*8], 'big') for i in range(20)]
    assert equipped == native_equipped and len(equipped) == 20
    items, private_items = [], []
    for child in parent.children:
        if child.token != 0x0eb6ac38:
            continue
        decoded = read_body(reader, child.payload, 0x80801732)
        assert field(decoded['fields'], '0') == child.key
        items.append(dict(key=f'{child.key:016x}', **{key: value for key, value in decoded.items() if key != 'fields'}))
        private_items.append(dict(key=f'{child.key:016x}', body_hex=child.payload.hex(), decoded=decoded))
    assert {int(item['key'], 16) for item in items} == {key for key in equipped if key}
    native_items = {int(item['key'], 16) if isinstance(item['key'], str) else item['key'] for item in native['native']['items']}
    assert native_items == {key for key in equipped if key}
    with sqlite3.connect('file:' + str(ROOT / 'server/working.sqlite') + '?mode=ro', uri=True) as database:
        label, = database.execute('select display_name from accounts where parent_key_hex=?', (f'{ACCOUNT:016x}',)).fetchone()
    online = yaml.safe_load((ROOT / 'subject/client/rpcs3/rpcn.yml').read_text())['NPID']
    assert label == online
    private = OUT / 'whole-profile1627.private.json'
    private.write_text(json.dumps(dict(request=request,ack=ack,reply=row,link=link,profile=profile,items=private_items),indent=2)+'\n')
    (OUT / 'observer-main004-complete.private.jsonl').write_bytes(prefix)
    result = dict(id='P42-peer-profile-wire1627',status='pass',request=metadata(request),ack=metadata(ack),reply=metadata(row),
                  trace=dict(path=str(trace),complete_prefix_bytes=len(prefix),complete_prefix_sha256=sha(prefix)),
                  parent=dict(type=parent.parent_type,key=f'{ACCOUNT:016x}',flags=parent.flags,children=len(parent.children),whole_parent_count=len(parents)),
                  link={key:value for key,value in link.items() if key!='fields'},
                  fullprofile={key:value for key,value in profile.items() if key!='fields'},
                  keyed_join=dict(account=f'{ACCOUNT:016x}',character=f'{CHARACTER:016x}',identity_bytes=identity_bytes,level=level,light_f32=light,equipped_slots=20,nonzero_equipped=len(items),all_equipped_native_keys_equal=True),
                  items=items,native_pin=dict(path=str(native_path),bytes=len(native_raw),sha256=sha(native_raw)),
                  private_original=dict(path=str(private),bytes=private.stat().st_size,sha256=sha(private.read_bytes())),
                  actual_DB_label_equals_profile_online_name=True,names_credentials_or_individual_name_hashes_exported=False,
                  limits=['Fullprofile contains no name field. This equality cannot identify the visible label source.','ownedParticipationRoster prefers session.localOnlineName, with Account.DisplayName fallback only when empty.','No kind6/member-name join or Account.DisplayName fallback causality is inferred here.','No avatar assembly/format/effect grade or new PINE/controller/input/source action.'])
    output=OUT/'wire1627.json';output.write_text(json.dumps(result,indent=2)+'\n')
    print(json.dumps(dict(path=str(output),sha256=sha(output.read_bytes()),reply=row['frame_order'],items=len(items),level=level,light=light)))


if __name__ == '__main__':
    main()
