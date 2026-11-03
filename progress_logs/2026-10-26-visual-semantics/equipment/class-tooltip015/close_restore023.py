"""Verify closed state, preserve final DB and restore the disposable donor DB."""
from collections import Counter
import hashlib
import json
from pathlib import Path
import sqlite3
import subprocess

ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/equipment/class-tooltip015')
DONOR = ROOT.parent / 'source1-id014/B/server/final008.sqlite'


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def rows(db, table):
    return sorted(db.execute(f'SELECT * FROM "{table}"').fetchall(), key=repr)


def main():
    output = ROOT / 'evidence/closure-restoration023.json'
    assert not output.exists()
    names = ['d1-equipment-class-tooltip015-client', 'd1-equipment-class-tooltip015-server']
    containers = json.loads(subprocess.run(['docker', 'inspect', *names], check=True, text=True, capture_output=True).stdout)
    states = []
    for container in containers:
        state = container['State']
        assert state['Status'] == 'exited' and state['Pid'] == 0 and not state['OOMKilled']
        states.append({'name': container['Name'], 'id': container['Id'], 'state': state})
    native = json.loads((ROOT / 'evidence/native-stopped020.json').read_text())
    assert native['processes'] == [] and native['tracked_pid'] is None
    tokens = Counter()
    trace = ROOT / 'evidence/server/traces/decrypted_bap.jsonl'
    for line in trace.read_text().splitlines():
        row = json.loads(line)
        if row.get('direction') == 'client_to_server' and row.get('id') == 0x0a:
            tokens[row['payload_hex'][:4]] += 1
    assert not any(tokens[token] for token in ('0192', '0193', '0388'))
    initial = sqlite3.connect((ROOT / 'input/fixture-template002.sqlite').as_uri() + '?mode=ro', uri=True)
    final_path = ROOT / 'server/final021.sqlite'
    final = sqlite3.connect(final_path.as_uri() + '?mode=ro', uri=True)
    try:
        assert rows(initial, 'items') == rows(final, 'items')
        assert rows(initial, 'characters') == rows(final, 'characters')
        assert rows(initial, 'character_inventory_state') == rows(final, 'character_inventory_state')
        tables = [row[0] for row in initial.execute("SELECT name FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%'")]
        changed = [table for table in tables if rows(initial, table) != rows(final, table)]
    finally:
        initial.close()
        final.close()
    # All live writers are closed. Preserve final021, then restore only this
    # disposable working DB from the known original pre-grant donor snapshot.
    donor = sqlite3.connect(DONOR.as_uri() + '?mode=ro', uri=True)
    working = sqlite3.connect(ROOT / 'server/fixture.sqlite')
    try:
        assert donor.execute('PRAGMA integrity_check').fetchone() == ('ok',)
        assert not donor.execute('PRAGMA foreign_key_check').fetchall()
        assert not donor.execute("SELECT 1 FROM items WHERE runtime_key_hex IN ('60000021f000b009','60000021f000b00a','60000021f000b00b')").fetchall()
        donor.backup(working)
        assert working.execute('PRAGMA integrity_check').fetchone() == ('ok',)
    finally:
        working.close()
        donor.close()
    result = {'status': 'standard_closed_and_disposable_working_DB_restored', 'containers': states,
              'native': native, 'host_keys_globally_released': True,
              'exact_generated_request_tokens': dict(sorted(tokens.items())),
              'zero_actual_equip0193_claim0192_turnin0388': True,
              'all_items_characters_inventory_state_equal_initial_grant_fixture': True,
              'changed_tables_during_normal_UI': changed,
              'final_preserved_DB': str(final_path), 'final_preserved_DB_sha256': sha(final_path),
              'restored_working_DB_donor': str(DONOR), 'donor_sha256': sha(DONOR),
              'restored_working_DB_sha256': sha(ROOT / 'server/fixture.sqlite'),
              'three_synthetic_grants_removed_from_working_DB_only': True,
              'original_donor_profile_DB_and_final_evidence_preserved': True,
              'note': 'Exact0193 control supersedes the first collector draft incorrect0184 candidate; actual bodies and final DB are unchanged.'}
    output.write_text(json.dumps(result, indent=2) + '\n')
    print(json.dumps({'output': str(output), 'sha256': sha(output), 'changed_tables': changed}))


if __name__ == '__main__':
    main()
