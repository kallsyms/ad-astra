"""Bind the actual Moon ambient owner from complete original native records."""

from pathlib import Path
import hashlib
import json
import os
import re
import sqlite3
import subprocess
import sys
import time

SOURCE = Path('/tmp/d1-visual-semantics-20261026/presentation-mode3-source')
sys.path.insert(0, str(SOURCE / 'tools'))
from analyze_story_sensors import frames, sensor_records
from verify_bubble_roundtrip import Bits, authority
from decode_bap_schema_bits import ElfImageClient
from offline_schema_record import NativeSchemaReader

ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/presentation')
BASE = ROOT / 'server/visual-probe-map-mode3-005'
EVIDENCE = Path('/mnt/srv/tmp/d1-visual-semantics-20261026/presentation/trial-001/server')
ELF = Path('/mnt/srv/tmp/d1-visual-semantics-20261026/infrastructure/re-source/EBOOT.1.24.ca.elf')
SERVER = 'd1-visual-semantics-presentation-20261026-waypointmode3005-server'


def field(fields, offset):
    value, = [entry for entry in fields if entry['offset'] == offset]
    assert value['present'], (offset, fields)
    return value['value']


def main():
    prefix = BASE / 'prepublication-prefix005.jsonl'
    raw = (EVIDENCE / 'traces-waypoint-mode3-005/decrypted_bap.jsonl').read_bytes()
    raw = raw[:raw.rfind(b'\n') + 1]
    with prefix.open('xb') as stream:
        stream.write(raw)
    assert hashlib.sha256(ELF.read_bytes()).hexdigest() == 'c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8'
    native = NativeSchemaReader(ElfImageClient(ELF, 0x10000))
    objectives, objects, currents = {}, {}, {}
    for connection, frame in frames(prefix):
        packet = bytes.fromhex(frame.get('payload_hex', ''))
        kind = int.from_bytes(packet[9:13], 'big') if len(packet) >= 17 else -1
        if frame['id'] == 8 and frame['direction'] == 'client_to_server' and kind == 0x15:
            current = authority(packet[21:], allow_unparsed_tail=True).get('current', {})
            if current.get('index', -1) >= 0:
                currents[connection] = dict(frame=frame['frame_order'], reference={key: value for key, value in current.items() if key != 'peer'})
        if frame['id'] != 9 or frame['direction'] != 'server_to_client' or kind != 5:
            continue
        parsed = sensor_records(packet[17:], include_payload=True)
        for record in parsed['records']:
            identity = (record['key'], record['variant'], record['index'])
            if identity not in [('25211add', 32, 0), ('25211add', 4, 41)]:
                continue
            bits = Bits(bytes.fromhex(record['payload_hex']))
            reset, present = bits.u(1), bits.u(1)
            if not present:
                continue
            fields = native.read(bits, 0x80802A1B if identity[1] == 32 else 0x808007D9)
            if identity[1] == 4:
                if bits.u(1):
                    native.read(bits, 0x80800387)
                assert bits.pos == record['bits']
                objects[connection] = dict(frame=frame['frame_order'], generation=field(fields, '0') - 0x80000000,
                                           bits=record['bits'], record=record)
            else:
                assert bits.pos == record['bits']
                mask_field, = [entry for entry in fields if entry['offset'] == '2c0']
                objectives[connection] = dict(frame=frame['frame_order'], epoch=parsed['epoch'],
                                              mask=(mask_field['value'] ^ 0x80000000) if mask_field['present'] else None,
                                              record=record)
    eligible = {connection: value for connection, value in objectives.items() if value['mask']}
    assert len(eligible) == 1, ('ambiguous objective owner', eligible)
    connection, objective = next(iter(eligible.items()))
    current, object_state = currents[connection], objects[connection]
    assert current['reference']['index'] == 8 and current['reference']['hash'] == 0x811C9DC5
    assert object_state['generation'] > 0 and objective['epoch'] == 0
    clients, ordinal = {}, -1
    for line in raw.splitlines():
        row = json.loads(line)
        if row.get('kind') == 'bap_connection':
            ordinal += 1
            clients[row.get('conn_index', ordinal)] = row['client']
    logs = subprocess.check_output(['docker', 'logs', SERVER], stderr=subprocess.STDOUT, text=True)
    sessions = re.findall(r'session_id=(activity-[a-z0-9-]+).*remote=' + re.escape(clients[connection]) + r'(?:\s|$)', logs)
    assert len(set(sessions)) == 1, 'actual source socket does not bind one activity session'
    instances = re.findall(r'msg="mission instance created" instance_id=(moon-patrol-[a-z0-9]+) owner=pair-leader/pair-leader:generated-destination:titan-light8', logs)
    assert len(instances) == 1
    database = sqlite3.connect('file:' + str(ROOT / 'server/server-map-mode3-005.sqlite') + '?mode=ro', uri=True)
    snapshot = json.loads(database.execute('select state_json from game_instances where id=?', (instances[0],)).fetchone()[0])
    database.close()
    event = snapshot['state']['public_events']['state']['8']
    assert event['site'] == 'moon_world/1/25211add/pf_event_countdown_dropship[0]'
    assert event['phase'] == 'deploy' and event['deadline'] - time.time() * 1000 >= 30000
    assert event['percent'] == 0 and event['progress_millis'] == 0 and event['wave'] == -1
    assert not event['participated'] and not event['rewarded']
    membership_path = BASE / 'native-membership005.json'
    environment = dict(os.environ, PYTHONPATH=str(SOURCE / 'tools'), PYTHONDONTWRITEBYTECODE='1')
    subprocess.run(['python3', str(BASE / 'P07-decode-membership.py'), '--trace', str(prefix), '--elf', str(ELF),
                    '--conn-index', str(connection), '--character', '2000000021f35ec8', '--output', str(membership_path)],
                   check=True, capture_output=True, text=True, env=environment)
    membership = json.loads(membership_path.read_text())
    assert membership['group'] == 0 and membership['connected'] == membership['reserved'] == objective['mask'] == 1
    expect = dict(session_id=sessions[0], activity_id=instances[0], epoch=objective['epoch'],
                  occurrence=event['occurrence'], deadline=event['deadline'], object_generation=object_state['generation'],
                  group=membership['group'], character_key_hex=membership['character_key_hex'],
                  hardware_sha256=membership['hardware_sha256'], current_hash_hex='811c9dc5')
    binary = ROOT / 'bin/d1-v2-server-waypointmode3-005'
    context = dict(expect=expect, binary_sha256=hashlib.sha256(binary.read_bytes()).hexdigest(), connection=connection,
                   original_object=object_state, original_objective=objective, original_current=current,
                   event=event, membership=membership, prefix=str(prefix), prefix_sha256=hashlib.sha256(raw).hexdigest())
    with (BASE / 'context-active.json').open('x') as stream:
        json.dump(context, stream, indent=2)
    admission = dict(checks_passed=True, current=dict(Index=8), epoch=objective['epoch'],
                     join=dict(character_key_hex=membership['character_key_hex']), scope=context)
    with (BASE / 'native-admission.json').open('x') as stream:
        json.dump(admission, stream, indent=2)
    print(json.dumps(dict(session=sessions[0], connection=connection, deadline=event['deadline'],
                          remaining_millis=event['deadline'] - time.time() * 1000, generation=object_state['generation'])))


if __name__ == '__main__':
    main()
