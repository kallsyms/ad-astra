#!/usr/bin/env python3
"""Audit the reused typed checkpoint helper on the independent owned copy."""
from pathlib import Path
import base64
import hashlib
import json
import sqlite3
import shutil
HOST = Path('/home/nickgregory/d1-visual-semantics-20261026/equipment/holder-targets001/runtime001')
SOURCE = HOST / 'fixture/source.sqlite'
TARGET = HOST / 'fixture/actor-volume-inside001.sqlite'
OUT = HOST / 'evidence/case001'
SHA = '380c4073acf966154d2d75dba9fe03954526415df6143dc7d362aca8ba3ef0ab'

def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def snapshot(path):
    connection = sqlite3.connect('file:' + str(path) + '?mode=ro&immutable=1', uri=True)
    connection.row_factory = sqlite3.Row
    result = {}
    for row in connection.execute("SELECT name FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%' ORDER BY name"):
        table = row[0]
        columns = [dict(value) for value in connection.execute('PRAGMA table_info(' + table + ')')]
        records = []
        for item in connection.execute('SELECT * FROM ' + table):
            records.append({name: ({'blob': value.hex()} if isinstance(value, bytes) else value)
                            for name, value in dict(item).items()})
        records.sort(key=lambda value: json.dumps(value, sort_keys=True))
        result[table] = dict(columns=columns, rows=records)
    assert connection.execute('PRAGMA integrity_check').fetchone()[0] == 'ok'
    assert not connection.execute('PRAGMA foreign_key_check').fetchall()
    connection.close()
    return result



def main():
    assert sha(SOURCE) == SHA
    ancillary = {suffix: Path(str(TARGET) + suffix).stat().st_size
                 for suffix in ('-wal', '-journal') if Path(str(TARGET) + suffix).exists()}
    assert not any(ancillary.values()), ancillary
    execution = json.loads((OUT / 'offline-fixture-run001.json').read_text())
    journal = [json.loads(line) for line in (OUT / 'offline-checkpoint-fixture001.jsonl').read_text().splitlines()]
    assert execution['exit_code'] == 0 and journal[-1]['phase'] == 'closed'
    assert journal[-1]['db_sha256'] == sha(TARGET)
    before = snapshot(SOURCE)
    after = snapshot(TARGET)
    assert before.keys() == after.keys()
    changes = {name: dict(before=before[name], after=after[name]) for name in before if before[name] != after[name]}
    (OUT / 'full-table-diff.json').write_text(json.dumps(changes, indent=2) + '\n')
    expected = {'account_offers', 'characters', 'game_instances', 'game_events', 'activity_awards', 'activity_checkpoints'}
    assert set(changes) <= expected, list(changes)
    for table in ('items', 'item_talent_state', 'character_equipment', 'reward_progressions', 'accounts'):
        assert before[table] == after[table], table
    for table in before:
        assert before[table]['columns'] == after[table]['columns'], table
    bchars = {value['id']: value for value in before['characters']['rows']}
    achars = {value['id']: value for value in after['characters']['rows']}
    assert bchars.keys() == achars.keys()
    leaf = {}
    for ident, original in bchars.items():
        actual = achars[ident]
        assert all(original[name] == actual[name] for name in original if name not in ('progression_json', 'updated_at'))
        bp, ap = json.loads(original['progression_json']), json.loads(actual['progression_json'])
        assert bp.keys() == ap.keys() and all(bp[name] == ap[name] for name in bp if name not in ('native_history', 'unlock_flags'))
        assert bp['unlock_flags'] == {}
        assert ap['unlock_flags'] == {'477': 3, '478': 7, '479': 3, '480': 3, '481': 3, '482': 3}
        bh, ah = base64.b64decode(bp['native_history']), base64.b64decode(ap['native_history'])
        assert len(bh) == len(ah)
        delta = {str(index): [x, y] for index, (x, y) in enumerate(zip(bh, ah)) if x != y}
        leaf[ident] = delta
        assert delta == {'296': [1, 3], '478': [1, 3]}, delta
    bo = bytes.fromhex(before['account_offers']['rows'][0]['state_hex'])
    ao = bytes.fromhex(after['account_offers']['rows'][0]['state_hex'])
    offers = {str(index): [x, y] for index, (x, y) in enumerate(zip(bo, ao)) if x != y}
    assert offers == {'222': [2, 3]}, offers
    assert sha(SOURCE) == SHA
    receipt = dict(source=str(SOURCE), source_sha256=SHA, source_ancillary_sizes=ancillary,
                   fixture=str(TARGET), fixture_sha256=sha(TARGET), changed_tables=list(changes),
                   native_history_leaf_changes=leaf, account_offer_changes=offers,
                   typed_checkpoint_legacy_projection={'477': 3, '478': 7, '479': 3, '480': 3, '481': 3, '482': 3},
                   legacy_projection_source='v2/internal/db/activity_checkpoints.go::checkpointHistoryJSON, policy slots 477 through 482',
                   all_other_character_profile_fields_unchanged=True, all_other_table_rows_unchanged=True,
                   items_talents_equipment_reward_progressions_accounts_unchanged=True,
                   schema_unchanged=True, integrity='ok', foreign_key_issues=0, earned_progression=False,
                   checkpoint=after['activity_checkpoints']['rows'], serving_runtime_started=False)
    (OUT / 'fixture-preparation001.json').write_text(json.dumps(receipt, indent=2) + '\n')
    print(json.dumps(receipt, indent=2))

    live = OUT / 'server.sqlite'
    assert not live.exists()
    shutil.copy2(TARGET, live)
    assert sha(live) == sha(TARGET)

if __name__ == '__main__':
    main()
