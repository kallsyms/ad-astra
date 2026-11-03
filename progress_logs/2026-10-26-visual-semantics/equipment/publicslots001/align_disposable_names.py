#!/usr/bin/env python3
"""Align only the leased disposable accounts with their RPCN online names.

Names and profile contents stay private. The later live identity preflight must
independently confirm each actual C17/S18 account mapping before any treatment.
"""
import json
from pathlib import Path
import sqlite3
import subprocess
import time
import yaml


ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/equipment/publicslots001')
EVIDENCE = Path('/mnt/nas/srv/tmp/d1-visual-semantics-20261026/equipment/publicslots001/runtime001')


def main():
    client = json.loads(subprocess.check_output(
        ['docker', 'exec', 'd1-equipment-publicslots001-subject', 'env',
         'XDG_CONFIG_HOME=/run/client', 'python3', '/run/tools/rpcs3ctl.py', 'status'], text=True))
    if client['processes'] or client['tracked_pid'] is not None:
        raise ValueError('owned subject must be stopped before the setup correction')
    rows = [json.loads(line) for line in
            (EVIDENCE / 'server/trace001/decrypted_bap.jsonl').read_text().splitlines()]
    query = next(row for row in rows if row.get('conn_index') == 0 and
                 row.get('frame_order') == 61 and row.get('id') == 0x17)
    body = bytes.fromhex(query['payload_hex'])
    if len(body) != 40 or int.from_bytes(body[:2], 'big') != 1:
        raise ValueError('exact retained one-name C17 required')
    captured = body[4:20].rstrip(b'\0').decode('ascii')
    names = {}
    for role, account in [('subject', 'local-account'), ('observer', 'presentation-shared')]:
        profile = yaml.safe_load((ROOT / role / 'client/rpcs3/rpcn.yml').read_text())
        name = profile['NPID']
        if len(name) != 16 or not name.isascii():
            raise ValueError('expected leased sixteen-byte online name')
        names[account] = name
    if names['local-account'] != captured or len(set(names.values())) != 2:
        raise ValueError('host captured query/profile mismatch or duplicate identities')
    database = ROOT / 'server/server.sqlite'
    before_path = ROOT / 'server/before-name-alignment001.sqlite'
    if before_path.exists():
        raise ValueError('fresh backup required; do not repeat a correction blindly')
    with sqlite3.connect(database) as connection:
        with sqlite3.connect(before_path) as backup:
            connection.backup(backup)
        before_path.chmod(0o600)
        before = {table: list(connection.execute('SELECT * FROM "' + table + '"'))
                  for (table,) in connection.execute(
                      "SELECT name FROM sqlite_master WHERE type='table'")}
        columns = [row[1] for row in connection.execute('PRAGMA table_info(accounts)')]
        for account, name in names.items():
            changed = connection.execute('UPDATE accounts SET display_name=? WHERE id=?',
                                         (name, account)).rowcount
            if changed != 1:
                raise ValueError('exact account row not found')
        after = {table: list(connection.execute('SELECT * FROM "' + table + '"'))
                 for table in before}
        changed_tables = [table for table in before if before[table] != after[table]]
        if changed_tables != ['accounts']:
            raise ValueError('unexpected non-name table mutation')
        changed_columns = []
        for old, new in zip(before['accounts'], after['accounts']):
            fields = [key for key, a, b in zip(columns, old, new) if a != b]
            if fields != ['display_name']:
                raise ValueError('only display_name may change')
            changed_columns.append({'account': old[0], 'changed_columns': fields})
        connection.commit()
    record = {'time_unix': time.time(), 'database': str(database),
              'initial_fixtures_unchanged': True, 'changed_tables': changed_tables,
              'account_changes': changed_columns, 'subject_stopped_before_update': True,
              'subject_C17_frame': {key: query[key] for key in
                                    ('conn_index', 'frame_order', 'context', 'frame_ts')},
              'subject_C17_equals_leased_profile_name': True,
              'observer_setup_name_from_its_distinct_leased_profile': True,
              'actual_fresh_identity_preflight_required_for_both': True,
              'names_credentials_or_name_hashes_exported': False,
              'gameplay_keys_progressions_inventory_profiles_changed': False}
    (ROOT / 'name-alignment001.json').write_text(json.dumps(record, indent=2) + '\n')
    print(json.dumps(record))


if __name__ == '__main__':
    main()
