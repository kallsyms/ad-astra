#!/usr/bin/env python3
"""Clone a local test account's characters and inventory for an isolated demo.

Run against an offline test database. Creates distinct runtime keys and preserves
loadout references; does not copy activity sessions or reward-claim history.
Refuses an existing destination. This is test fixture setup, not account signup.
"""
import argparse
import json
import sqlite3
from pathlib import Path


def clone(path, source, destination, name, key_offset):
    if source == destination or key_offset <= 0:
        raise ValueError('a new destination and positive key offset are required')
    con = sqlite3.connect(f'file:{path}?mode=rw', uri=True)
    con.row_factory = sqlite3.Row
    con.execute('PRAGMA foreign_keys=ON')
    try:
        con.execute('BEGIN IMMEDIATE')
        account = con.execute('SELECT * FROM accounts WHERE id=?', (source,)).fetchone()
        if account is None or con.execute('SELECT 1 FROM accounts WHERE id=?', (destination,)).fetchone():
            raise ValueError('source missing or destination already exists')
        characters = con.execute('SELECT * FROM characters WHERE account_id=?', (source,)).fetchall()
        items = con.execute('SELECT * FROM items WHERE owner_account_id=?', (source,)).fetchall()
        ids = {source: destination}
        ids.update({r['id']: destination + ':' + r['id'] for r in [*characters, *items]})
        keys = {}
        for old in [account['parent_key_hex'], *[r['runtime_key_hex'] for r in [*characters, *items]]]:
            value = int(old, 16) + key_offset
            if value >> 56 != int(old, 16) >> 56:
                raise ValueError('offset changes runtime key type')
            keys[old] = f'{value:016x}'
        def insert(table, row):
            row = dict(row)
            for field in ['id', 'account_id', 'owner_account_id', 'character_id', 'selected_character_id', 'item_id']:
                if field in row and row[field] in ids:
                    row[field] = ids[row[field]]
            for field in ['runtime_key_hex', 'parent_key_hex']:
                if field in row:
                    row[field] = keys[row[field]]
            if table == 'accounts':
                row['display_name'] = name
            if table == 'containers':
                row['id'] = destination + ':' + row['id']
            if table == 'item_plugs':
                del row['id']
            # Preserve JSON structure while replacing any embedded fixture IDs.
            for field, value in row.items():
                if field.endswith('_json') and isinstance(value, str):
                    def rewrite(v):
                        if isinstance(v, str): return keys.get(v, ids.get(v, v))
                        if isinstance(v, list): return [rewrite(x) for x in v]
                        if isinstance(v, dict): return {k: rewrite(x) for k, x in v.items()}
                        return v
                    row[field] = json.dumps(rewrite(json.loads(value)))
            if table == 'characters':
                progression = json.loads(row['progression_json'])
                aliases = progression.setdefault('fixture_runtime_key_aliases', {})
                for item in items:
                    if ids.get(item['character_id']) == row['id']:
                        aliases[item['runtime_key_hex']] = keys[item['runtime_key_hex']]
                row['progression_json'] = json.dumps(progression)
            columns = ','.join('"'+k+'"' for k in row)
            con.execute(f'INSERT INTO "{table}" ({columns}) VALUES ({",".join("?" for _ in row)})', tuple(row.values()))
        insert('accounts', account)
        for row in characters: insert('characters', row)
        for row in items: insert('items', row)
        for row in con.execute('SELECT * FROM containers WHERE account_id=?', (source,)).fetchall():
            insert('containers', row)
        for table in ['selected_item_references', 'character_equipment', 'quest_progress', 'reward_progressions', 'reward_progression_layouts']:
            for character in characters:
                for row in con.execute(f'SELECT * FROM {table} WHERE character_id=?', (character['id'],)).fetchall():
                    insert(table, row)
        for item in items:
            for row in con.execute('SELECT * FROM item_plugs WHERE item_id=?', (item['id'],)).fetchall():
                insert('item_plugs', row)
        con.commit()
        return dict(account=destination, characters=len(characters), items=len(items), parent_key=keys[account['parent_key_hex']])
    except BaseException:
        con.rollback()
        raise
    finally:
        con.close()


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument('database', type=Path)
    p.add_argument('--source', default='local-account')
    p.add_argument('--destination', required=True)
    p.add_argument('--name', required=True)
    p.add_argument('--key-offset', type=lambda v: int(v, 0), required=True)
    a = p.parse_args()
    print(json.dumps(clone(a.database, a.source, a.destination, a.name, a.key_offset)))

if __name__ == '__main__':
    main()
