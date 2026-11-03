"""Retain exact generated replies and complete selected companions after closure."""
import argparse
import hashlib
import json
from pathlib import Path
import sqlite3
import sys

ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/equipment/source1-id014')
sys.path.insert(0, '/home/nickgregory/d1-visual-semantics-20261026/environment-tower-state009/tools')
from analyze_bap7b_capture import parse_bap7b_payload


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument('phase', choices=('A', 'B', 'A2'))
    args = parser.parse_args()
    root = ROOT / args.phase
    output = root / 'evidence/actual-records008.json'
    assert not output.exists()
    trace = root / 'evidence/server/traces/decrypted_bap.jsonl'
    rows = [json.loads(line) for line in trace.read_text().splitlines()]
    generated, selected, accounts, claims = [], [], [], []
    for row in rows:
        if 'id' not in row:
            continue
        raw = bytes.fromhex(row.get('payload_hex', ''))
        metadata = {key: row[key] for key in ('conn_index', 'frame_order', 'context', 'frame_ts')}
        if row.get('direction') == 'client_to_server' and row.get('id') == 0x0a:
            if raw[:2] in (bytes.fromhex('0388'), bytes.fromhex('0192')):
                claims.append({'token': raw[:2].hex(), **metadata})
        if row.get('direction') != 'server_to_client':
            continue
        if row.get('id') == 0x0b and raw[:4] in (bytes.fromhex('00c800cd'), bytes.fromhex('00c801f7')):
            generated.append({**metadata, 'payload_hex': raw.hex()})
        if row.get('id') != 0x7b:
            continue
        parents = parse_bap7b_payload(row, raw)
        if any(parent.parent_type == 4 and any(child.token == 0xeb4b8439 and child.key == 0x2000000021f35ec8
                                             and len(child.payload) > 12000 for child in parent.children)
               for parent in parents):
            selected.append({**metadata, 'payload_hex': raw.hex()})
        if any(parent.parent_type == 4 and parent.flags & 1 and
               any(child.token == 0xb5df2907 and len(child.payload) > 9000 for child in parent.children)
               for parent in parents):
            accounts.append({**metadata, 'payload_hex': raw.hex()})
    assert generated and len(selected) == 1 and len(accounts) == 1 and not claims
    db = sqlite3.connect((root / 'server/fixture.sqlite').as_uri() + '?mode=ro', uri=True)
    try:
        cid = 'pair-leader:generated-destination:titan-light8'
        character = db.execute('SELECT level,light,progression_json FROM characters WHERE id=?', (cid,)).fetchone()
        assert character[:2] == (40, 269)
        progression = json.loads(character[2])
        assert len(progression['native_values']) == 1024 and progression['native_values'][25] == 200 and progression['native_values'][65] == 0
        assert db.execute('SELECT runtime_key_hex,public_hash FROM items WHERE character_id=? AND raw_bap_kind=?',
                          (cid, 0x972d)).fetchall() == [('60000021f000b008', 2186866175)]
        snapshot = root / 'server/final008.sqlite'
        assert not snapshot.exists()
        target = sqlite3.connect(snapshot)
        try:
            db.backup(target)
        finally:
            target.close()
    finally:
        db.close()
    result = {'phase': args.phase, 'generated_replies': generated, 'complete_selected_publications': selected,
              'complete_initial_account_publications': accounts, 'claim_requests_0192_or_0388': claims,
              'final_level': 40, 'final_light': 269, 'stored_source25': 200, 'stored_source65': 0, 'owned_972d_unchanged': True,
              'trace_sha256': hashlib.sha256(trace.read_bytes()).hexdigest(),
              'final_SQLite_backup': str(snapshot), 'final_SQLite_sha256': hashlib.sha256(snapshot.read_bytes()).hexdigest()}
    output.write_text(json.dumps(result, indent=2) + '\n')
    print(json.dumps({'phase': args.phase, 'generated_replies': len(generated), 'selected_publications': len(selected),
                      'claim_requests': len(claims), 'output': str(output), 'sha256': hashlib.sha256(output.read_bytes()).hexdigest()}))


if __name__ == '__main__':
    main()
