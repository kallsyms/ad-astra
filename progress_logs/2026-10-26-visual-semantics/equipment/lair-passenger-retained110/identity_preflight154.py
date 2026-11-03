#!/usr/bin/env python3
"""Qualify actual self-lookup/account/session-page bindings without exporting names."""
import argparse
import json
from pathlib import Path
import sqlite3
import sys
import time
import re

ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/equipment/lair-passenger111')
TRACE = ROOT / 'evidence/server154/traces'
sys.path.insert(0, '/run/user/1000/d1-f37-walker111-234/tools')
from analyze_bap7b_capture import parse_bap7b_payload


def metadata(row):
    return {key: row[key] for key in ('conn_index', 'frame_order', 'context', 'frame_ts')}


def qualify(role):
    account, address, parent_key, character_key = {
        'subject': ('local-account', '172.30.234.20', 0x4000000007bad13f, 0x200000000ef35ec8),
        'observer': ('pair-leader', '172.30.254.21', 0x400000001abad13f, 0x2000000021f35ec8),
    }[role]
    online_name = re.search(r'^\s*NPID:\s*(.*?)\s*$', (Path('/run/user/1000/d1-f37-walker111-234/client/rpcs3/rpcn.yml')).read_text(), re.M).group(1).strip("\"'")
    with sqlite3.connect('file:' + str(ROOT / 'server' / 'working154.sqlite') + '?mode=ro', uri=True) as db:
        row = db.execute('SELECT display_name,parent_key_hex,selected_character_id FROM accounts WHERE id=?',
                         (account,)).fetchone()
        assert row[0] == online_name and int(row[1], 16) == parent_key
        selected = db.execute('SELECT runtime_key_hex FROM characters WHERE id=?', (row[2],)).fetchone()[0]
        assert int(selected, 16) == character_key
    connections = []
    for path in TRACE.glob('connection-*.bap.jsonl'):
        rows = [json.loads(line) for line in path.read_text().splitlines()]
        header = rows[0]
        if header.get('client', '').rsplit(':', 1)[0] == address and header.get('server') == '172.30.234.10:10000':
            connections.append((int(path.name.split('-')[1].split('.')[0]), rows))
    index, rows = max(connections, key=lambda value: value[0])
    queries = []
    selections = []
    subscriptions = {}
    own_pages = {}
    for row in rows:
        body = bytes.fromhex(row.get('payload_hex', ''))
        if row.get('direction') == 'client_to_server' and row.get('id') == 0x17:
            if len(body) == 40 and int.from_bytes(body[:2], 'big') == 1 and body[4:20].rstrip(b'\0').decode() == online_name:
                answer = next(candidate for candidate in rows if candidate.get('id') == 0x18 and
                              candidate.get('direction') == 'server_to_client' and
                              candidate.get('context') == row['context'])
                answer_body = bytes.fromhex(answer['payload_hex'])
                assert len(answer_body) == 50 and answer_body[:2] == b'\x00\xc8'
                assert answer_body[2:42] == body and int.from_bytes(answer_body[42:], 'big') == parent_key
                queries.append({'query': metadata(row), 'answer': metadata(answer),
                                'actual_name_equals_profile_and_DB': True,
                                'returned_account_key': f'{parent_key:016x}'})
        if row.get('direction') == 'client_to_server' and row.get('id') == 0x0a and body[:2] == b'\x01\xf8':
            # internal/bapwire/generated.go ParseSelectCharacterRequest:
            # token, complete big-endian uint64 key, one-byte tail.
            assert len(body) == 11 and body[10] == 0
            assert int.from_bytes(body[2:10], 'big') == character_key
            selections.append(metadata(row))
        if row.get('direction') == 'client_to_server' and row.get('id') == 0x0c and len(body) == 9:
            if body[0] in (0, 2) and int.from_bytes(body[1:], 'big') == parent_key:
                subscriptions[body[0]] = metadata(row)
        if row.get('direction') == 'server_to_client' and row.get('id') == 0x7b:
            for parent in parse_bap7b_payload(row, body):
                if parent.parent_type in (0, 2) and parent.parent_key == parent_key and parent.flags & 1:
                    assert any(child.key == character_key for child in parent.children)
                    own_pages[parent.parent_type] = metadata(row)
    if not (queries and selections and set(subscriptions) == {0, 2} and set(own_pages) == {0, 2}):
        raise RuntimeError(json.dumps(dict(queries=len(queries), selections=len(selections),
                                          subscriptions=sorted(subscriptions), full_own_pages=sorted(own_pages))))
    return {'role': role, 'account': account, 'connection_index': index,
            'character_key': f'{character_key:016x}', 'actual_self_lookup': queries,
            'selected_character_requests': selections,
            'actual_own_subscriptions': subscriptions, 'actual_full_own_pages': own_pages,
            'names_credentials_or_name_hashes_exported': False}


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument('--role', choices=('subject', 'observer', 'both'), required=True)
    parser.add_argument('--output', type=Path, required=True)
    args = parser.parse_args()
    if args.output.exists():
        raise ValueError('fresh preflight output required')
    roles = ('subject', 'observer') if args.role == 'both' else (args.role,)
    result = {'time_unix': time.time(), 'identity_preflight_passed': True,
              'roles': [qualify(role) for role in roles]}
    args.output.write_text(json.dumps(result, indent=2) + '\n')
    print(json.dumps(result))


if __name__ == '__main__':
    main()
