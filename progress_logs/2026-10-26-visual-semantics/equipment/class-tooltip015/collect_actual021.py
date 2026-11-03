"""Retain the closed normal publication and exact class fixture state."""
import hashlib
import json
from pathlib import Path
import sqlite3
import sys

ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/equipment/class-tooltip015')
sys.path.insert(0, '/home/nickgregory/d1-visual-semantics-20261026/environment-tower-state009/tools')
from analyze_bap7b_capture import parse_bap7b_payload


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def main():
    output = ROOT / 'evidence/actual-records021.json'
    assert not output.exists()
    trace = ROOT / 'evidence/server/traces/decrypted_bap.jsonl'
    rows = [json.loads(line) for line in trace.read_text().splitlines()]
    publications, actions = [], []
    for row in rows:
        raw = bytes.fromhex(row.get('payload_hex', ''))
        metadata = {key: row[key] for key in ('conn_index', 'frame_order', 'context', 'frame_ts') if key in row}
        if row.get('direction') == 'client_to_server' and row.get('id') == 0x0a:
            if raw[:2] in (bytes.fromhex('0192'), bytes.fromhex('0388'), bytes.fromhex('0193')):
                actions.append({'token': raw[:2].hex(), **metadata})
        if row.get('direction') != 'server_to_client' or row.get('id') != 0x7b:
            continue
        parents = parse_bap7b_payload(row, raw)
        if any(parent.parent_type == 4 and parent.parent_key == 0x400000001abad13f and
               any(child.token == 0xeb4b8439 and child.key == 0x2000000021f35ec8 and len(child.payload) > 12000
                   for child in parent.children) for parent in parents):
            publications.append({**metadata, 'payload_hex': raw.hex()})
    assert len(publications) == 1 and not actions
    database = ROOT / 'server/fixture.sqlite'
    snapshot = ROOT / 'server/final021.sqlite'
    assert not snapshot.exists()
    source = sqlite3.connect(database.as_uri() + '?mode=ro', uri=True)
    target = sqlite3.connect(snapshot)
    try:
        source.backup(target)
    finally:
        target.close()
        source.close()
    db = sqlite3.connect(snapshot.as_uri() + '?mode=ro', uri=True)
    try:
        assert db.execute('PRAGMA integrity_check').fetchone() == ('ok',)
        assert not db.execute('PRAGMA foreign_key_check').fetchall()
        cid = 'pair-leader:generated-destination:titan-light8'
        row = db.execute('SELECT level,light,progression_json FROM characters WHERE id=?', (cid,)).fetchone()
        assert row[:2] == (40, 269)
        state = json.loads(row[2])
        assert len(state['native_values']) == 1024 and state['native_values'][25] == 200 and state['native_values'][65] == 0
        keys = ['60000021f000b009', '60000021f000b00a', '60000021f000b00b', '60000019e72416ab']
        items = []
        for key in keys:
            values = db.execute('SELECT runtime_key_hex,public_hash,raw_bap_kind,name,bucket,container FROM items '
                                'WHERE character_id=? AND runtime_key_hex=?', (cid, key)).fetchone()
            assert values and values[-1] == 'backpack'
            items.append(dict(zip(('runtime_key', 'public_hash', 'raw_kind', 'name', 'bucket', 'container'), values)))
        equipped = db.execute("SELECT runtime_key_hex,raw_bap_kind,bucket FROM items WHERE character_id=? AND container='equipment' ORDER BY bucket", (cid,)).fetchall()
    finally:
        db.close()
    result = {'status': 'closed_originals_retained', 'complete_selected_publications': publications,
              'equip_claim_turnin_requests': actions, 'final_level': 40, 'final_light': 269,
              'native_values_source25': 200, 'native_values_source65': 0, 'target_items': items,
              'equipped_items': equipped, 'trace_sha256': sha(trace),
              'final_sqlite_backup': str(snapshot), 'final_sqlite_sha256': sha(snapshot),
              'identity_preflight': json.loads((ROOT / 'evidence/identity-preflight009.json').read_text())}
    output.write_text(json.dumps(result, indent=2) + '\n')
    print(json.dumps({'output': str(output), 'sha256': sha(output), 'selected_publications': len(publications), 'actions': len(actions)}))


if __name__ == '__main__':
    main()
