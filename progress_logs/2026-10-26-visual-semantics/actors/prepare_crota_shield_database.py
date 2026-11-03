#!/usr/bin/env python3
"""Audit one approved stopped legacy fixture; never open the preserved source writable."""
import argparse
from collections import Counter
import hashlib
import json
from pathlib import Path
import shutil
import sqlite3

SOURCE = Path('/home/nickgregory/d1-crota-completion-20261007/server/pre-shield-stun.sqlite')
SOURCE_SHA = '57af0ee24a677a8a49e0dbdf2deab768ca67238c2e70206062bd3a0cb181d6ef'
TARGET = Path('/home/nickgregory/d1-visual-semantics-20261026/actors/server/actor-crota-shield001.sqlite')
OUT = Path('/mnt/nas/srv/tmp/d1-visual-semantics-20261026/actors/trial-001/fixture/crota-shield001')
ACCOUNT = 'generated-destination'
CHARACTER = 'generated-destination:titan-light8'


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def save(name, value):
    with (OUT / name).open('x') as stream:
        json.dump(value, stream, indent=2)
        stream.write('\n')


def connect(path):
    return sqlite3.connect(path.as_uri() + '?mode=ro&immutable=1', uri=True)


def quoted(value):
    return '"' + value.replace('"', '""') + '"'


def encode(value):
    if isinstance(value, bytes):
        return {'blob_bytes': len(value), 'sha256': hashlib.sha256(value).hexdigest()}
    return value


def signature(row):
    return hashlib.sha256(json.dumps(row, sort_keys=True).encode()).hexdigest()


def tables(connection):
    return {row[0] for row in connection.execute("SELECT name FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%'")}


def columns(connection, table):
    return list(connection.execute('PRAGMA table_info(' + quoted(table) + ')'))


def rows(connection, table, names, keys):
    query = 'SELECT ' + ','.join(map(quoted, names)) + ' FROM ' + quoted(table)
    result = {}
    for values in connection.execute(query):
        row = dict(zip(names, map(encode, values)))
        key = json.dumps([row[name] for name in keys], sort_keys=True) if keys else signature(row)
        if key in result:
            raise RuntimeError('ambiguous row identity in ' + table)
        result[key] = row
    return result


def change_value(value, column):
    if value is None or isinstance(value, (int, float, bool)):
        return value
    if isinstance(value, str) and len(value) <= 256 and not any(x in column.lower() for x in ('token', 'secret', 'key_hex', 'password')):
        return value
    return {'sha256': signature(value), 'length': len(value)}


def compare(before, after):
    result = {'tables': {}, 'summary': Counter()}
    for table in sorted(tables(before) | tables(after)):
        old_exists, new_exists = table in tables(before), table in tables(after)
        old_cols = columns(before, table) if old_exists else []
        new_cols = columns(after, table) if new_exists else []
        names = [x[1] for x in old_cols if x[1] in {c[1] for c in new_cols}]
        if not old_exists:
            names = [x[1] for x in new_cols]
        if not new_exists:
            names = [x[1] for x in old_cols]
        keys = [x[1] for x in sorted(old_cols or new_cols, key=lambda x: x[5]) if x[5] and x[1] in names]
        old = rows(before, table, names, keys) if old_exists else {}
        new = rows(after, table, names, keys) if new_exists else {}
        inserted = [{'key': key, 'row_sha256': signature(new[key])} for key in sorted(new.keys() - old.keys())]
        deleted = [{'key': key, 'row_sha256': signature(old[key]),
                    'target_reference': ACCOUNT in old[key].values() or CHARACTER in old[key].values()}
                   for key in sorted(old.keys() - new.keys())]
        modified = []
        for key in sorted(old.keys() & new.keys()):
            if old[key] != new[key]:
                changed = {name: {'before': change_value(old[key][name], name), 'after': change_value(new[key][name], name)}
                           for name in names if old[key][name] != new[key][name]}
                modified.append({'key': key, 'columns': changed, 'before_sha256': signature(old[key]), 'after_sha256': signature(new[key])})
        schema = old_cols != new_cols
        if inserted or deleted or modified or schema:
            result['tables'][table] = {'before_count': len(old), 'after_count': len(new),
                                      'inserted': inserted, 'deleted': deleted, 'modified': modified,
                                      'schema_changed': schema,
                                      'before_columns': old_cols, 'after_columns': new_cols}
        result['summary'].update(inserted=len(inserted), deleted=len(deleted), modified=len(modified), schema_changed=int(schema))
    result['summary'] = dict(result['summary'])
    return result


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('phase', choices=('clone', 'audit-migration', 'extract', 'audit-checkpoint'))
    args = parser.parse_args()
    if digest(SOURCE) != SOURCE_SHA or Path(str(SOURCE) + '-wal').exists():
        raise RuntimeError('preserved source changed or is not a closed standalone snapshot')
    if args.phase == 'clone':
        OUT.mkdir(exist_ok=False)
        with TARGET.open('xb') as destination, SOURCE.open('rb') as source:
            shutil.copyfileobj(source, destination)
        assert digest(TARGET) == SOURCE_SHA
        save('clone.json', {'source': str(SOURCE), 'source_sha256': SOURCE_SHA, 'target': str(TARGET), 'target_sha256': digest(TARGET), 'inventory_mutations': 0})
    elif args.phase == 'audit-migration':
        with connect(SOURCE) as old, connect(TARGET) as new:
            difference = compare(old, new)
        save('migration-diff.json', difference)
        protected = {'accounts', 'characters', 'items', 'item_talent_state', 'character_equipment', 'selected_item_references', 'reward_progressions', 'quest_progress', 'account_currencies'}
        if any(difference['tables'][name]['modified'] or difference['tables'][name]['deleted']
               for name in protected & difference['tables'].keys()):
            raise RuntimeError('migration changed preserved target-capable rows; review before extraction')
        save('migration-audit.json', {'db_sha256': digest(TARGET), 'summary': difference['summary'], 'preserved_source_sha256': digest(SOURCE)})
    elif args.phase == 'extract':
        expected = json.loads((OUT / 'migration-audit.json').read_text())['db_sha256']
        if digest(TARGET) != expected:
            raise RuntimeError('audited migrated copy changed')
        before = OUT / 'before-account-subset.sqlite'
        if before.exists():
            if digest(before) != expected:
                raise RuntimeError('preserved pre-refusal backup differs')
        else:
            with before.open('xb') as destination, TARGET.open('rb') as source:
                shutil.copyfileobj(source, destination)
        connection = sqlite3.connect(TARGET)
        connection.execute('PRAGMA foreign_keys=ON')
        try:
            connection.execute('BEGIN IMMEDIATE')
            accounts = connection.execute('SELECT id FROM accounts ORDER BY id').fetchall()
            if len(accounts) != 4 or (ACCOUNT,) not in accounts:
                raise RuntimeError('unexpected preserved accounts')
            # These two copied identity rows use NO ACTION rather than CASCADE.
            # Delete only unrelated-account rows; preserve the selected account.
            removed = connection.execute('DELETE FROM rpcn_identities WHERE account_id<>?', (ACCOUNT,)).rowcount
            if removed != 2:
                raise RuntimeError('unexpected unrelated copied identity count')
            connection.execute('DELETE FROM accounts WHERE id<>?', (ACCOUNT,))
            if connection.execute('PRAGMA foreign_key_check').fetchall():
                raise RuntimeError('subset violates foreign keys')
            connection.commit()
        except BaseException:
            connection.rollback()
            raise
        finally:
            connection.close()
        with connect(before) as old, connect(TARGET) as new:
            difference = compare(old, new)
        save('subset-diff.json', difference)
        if difference['summary']['modified'] or difference['summary']['inserted'] or difference['summary']['schema_changed']:
            raise RuntimeError('subset modified a retained cell')
        if any(row['target_reference'] for table in difference['tables'].values() for row in table['deleted']):
            raise RuntimeError('subset deleted a target-account row')
        before_checkpoint = OUT / 'before-checkpoint.sqlite'
        with before_checkpoint.open('xb') as destination, TARGET.open('rb') as source:
            shutil.copyfileobj(source, destination)
        save('subset-audit.json', {'db_sha256': digest(TARGET), 'summary': difference['summary'], 'all_retained_cells_unchanged': True, 'target_reward_and_progression_rows_retained': True, 'source_sha256': digest(SOURCE)})
    else:
        with connect(OUT / 'before-checkpoint.sqlite') as old, connect(TARGET) as new:
            difference = compare(old, new)
        save('checkpoint-diff.json', difference)
        allowed = {'game_instances', 'game_events', 'game_event_receipts', 'activity_awards', 'activity_checkpoints', 'characters'}
        if difference['tables'].keys() - allowed:
            raise RuntimeError('checkpoint changed an unexpected table')
        for row in difference['tables'].get('characters', {}).get('modified', []):
            if set(row['columns']) - {'progression_json', 'updated_at'}:
                raise RuntimeError('checkpoint changed an unexpected character cell')
        save('checkpoint-audit.json', {'db_sha256': digest(TARGET), 'summary': difference['summary'], 'source_sha256': digest(SOURCE), 'inventory_and_reward_progressions_unchanged': True, 'earned_progression': False})
    print(args.phase, 'complete', digest(TARGET))


if __name__ == '__main__':
    main()
