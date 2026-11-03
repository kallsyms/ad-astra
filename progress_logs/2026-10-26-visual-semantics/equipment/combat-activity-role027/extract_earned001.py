"""Read the exact immutable earned native4 snapshot; never open it writable."""
import hashlib
import json
from pathlib import Path
import sqlite3

DB = Path('/home/nickgregory/d1-scattered-pack-native1-20261014-native/metadata/native4-earned-four-shiplinks.sqlite')
SHA = '5ced4bb7b19a06a1fe44bf5e71906d9c45b09dacea136572f0ef440554fe3f46'
INSTANCE = 'venus-patrol-fb4004e4669d4ca4a10de966088bd23f'
CID = 'generated-destination:titan-light8'


def main():
    with DB.open('rb') as stream:
        digest = hashlib.file_digest(stream, 'sha256').hexdigest()
    assert digest == SHA and DB.stat().st_size == 48336896
    connection = sqlite3.connect(DB.as_uri() + '?mode=ro&immutable=1', uri=True)
    connection.row_factory = sqlite3.Row
    try:
        assert connection.execute('PRAGMA integrity_check').fetchone()[0] == 'ok'
        assert not connection.execute('PRAGMA foreign_key_check').fetchall()
        instance = dict(connection.execute('SELECT * FROM game_instances WHERE id=?', (INSTANCE,)).fetchone())
        state = json.loads(instance['state_json'])
        assert state['instance_id'] == INSTANCE
        assert state['activity'] == 'venus-patrol' and state['activity_hash'] == 2045385030
        assert state['revision'] == instance['revision'] == 1
        allocation = dict(connection.execute('SELECT * FROM quest_loot_allocations WHERE character_id=? AND allocation_id=2', (CID,)).fetchone())
        assert allocation['instance_id'] == INSTANCE and allocation['pickup_json'] is not None
        binding = json.loads(allocation['binding_json'])
        assert binding['allocation']['source_serial'] == 0x6862f5bf
        assert binding['allocation']['source_character'] == 0x2000000011f35ec8
        assert binding['policy_id'] == 'scattered-pack-shiplinks-vandal'
        assert binding['quest_key'] == '6f53ca7150de903c'
        facts = [dict(row) for row in connection.execute('SELECT * FROM quest_fact_receipts WHERE character_id=?', (CID,))]
        facts = [row for row in facts if json.loads(row['request_json']).get('instance_id') == INSTANCE]
        pickups = [dict(row) for row in connection.execute('SELECT * FROM quest_loot_pickups WHERE character_id=?', (CID,))]
        pickups = [row for row in pickups if json.loads(row['request_json']).get('instance_id') == INSTANCE]
        assert len(facts) == len(pickups) == 1
        for row in (facts[0], pickups[0]):
            request = json.loads(row['request_json'])
            assert request['lifetime_id'] == allocation['lifetime_id']
            assert request['source_serial'] == 0x6862f5bf
            assert request['source_character'] == 0x2000000011f35ec8
        assert json.loads(facts[0]['request_json'])['payload_sha256'] == binding['source_payload_sha256']
        quest = dict(connection.execute('SELECT * FROM quest_progress WHERE character_id=? AND runtime_key_hex=?', (CID, '6f53ca7150de903c')).fetchone())
        assert json.loads(quest['values_json']) == [4] + [0] * 7 and quest['revision'] == 2
    finally:
        connection.close()
    with DB.open('rb') as stream:
        assert hashlib.file_digest(stream, 'sha256').hexdigest() == SHA
    result = {'id': 'combat-activity-role027-earned001', 'DB_path': 'a3950x:' + str(DB),
              'bytes': DB.stat().st_size, 'sha256': digest, 'read_only_immutable': True,
              'integrity_FK_pass': True, 'hash_reread_after_read_equal': True,
              'game_instance': instance, 'allocation2': allocation, 'fact': facts[0],
              'pickup': pickups[0], 'quest': quest,
              'joined': {'instance': INSTANCE, 'lifetime': allocation['lifetime_id'],
                         'source_serial': '6862f5bf', 'source_character': '2000000011f35ec8',
                         'actual_stored_activity': state['activity'], 'actual_stored_activity_hash': state['activity_hash']},
              'limits': ['Historical earned native4 only; no current gameplay replay or selector intervention.',
                         'Activity tuple is read from exact stored row, not inferred from instance prefix.',
                         'Lifetime is joined from original fact/allocation/pickup, not invented as an instance-row field.']}
    print(json.dumps(result, indent=2))


if __name__ == '__main__':
    main()
