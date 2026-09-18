import json
import sqlite3
from pathlib import Path
import sys
import tempfile
import unittest

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from verify_guardian_weapon import evidence, pickup_incident
from analyze_story_sensors import frames


class GuardianWeaponEvidenceTest(unittest.TestCase):
    def test_capture_and_missing_cue(self):
        source = Path(__file__).resolve().parents[2] / 'captures/ps3/analysis/guardian-intro/reassembled-through-first-weapon.jsonl'
        self.assertTrue(evidence(source)['grant_verified'])
        rows = []
        for connection, row in frames(source):
            if row['frame_order'] in (1199, 1202):
                rows.append({**row, 'conn_index': connection})
        with tempfile.TemporaryDirectory() as tmp:
            path = Path(tmp)/'trace.jsonl'
            def write(values):
                path.write_text(''.join(json.dumps(x)+'\n' for x in values))
            write(rows)
            self.assertTrue(evidence(path)['grant_verified'])
            write([x for x in rows if x['id'] == 0x7b])
            self.assertFalse(evidence(path)['grant_verified'])
            write([{**x, 'frame_ts': x['frame_ts']-10} if x['id'] == 0x7b else x for x in rows])
            self.assertFalse(evidence(path)['grant_verified'])

    def test_database_item_id_need_not_equal_runtime_key(self):
        source = Path(__file__).resolve().parents[2] / 'captures/ps3/analysis/guardian-intro/reassembled-through-first-weapon.jsonl'
        with tempfile.TemporaryDirectory() as tmp:
            database = Path(tmp)/'server.sqlite'
            with sqlite3.connect(database) as db:
                db.executescript("""
                    CREATE TABLE characters(id TEXT, runtime_key_hex TEXT);
                    CREATE TABLE items(id TEXT, runtime_key_hex TEXT, character_id TEXT,
                                       container TEXT, bucket TEXT, public_hash INTEGER);
                    CREATE TABLE character_equipment(character_id TEXT, bucket TEXT, item_id TEXT);
                    INSERT INTO characters VALUES('guardian', '200000000ef35ec8');
                    INSERT INTO items VALUES('owned-rifle', '60000019d4579372', 'guardian',
                                             'equipped', 'primary', 481987224);
                    INSERT INTO character_equipment VALUES('guardian', 'primary', 'owned-rifle');
                """)
            self.assertTrue(evidence(source, database)['grant_verified'])

    def test_strict_pickup_incident(self):
        raw = bytes.fromhex('0d3486214cb883a8800000003bcd7b20800000003bcd7b2030000f1346a30c87f07b6044fa8f275ee2664aed1c4f4011c08e4ee280')
        self.assertTrue(pickup_incident(raw))
        for n in range(len(raw)):
            self.assertFalse(pickup_incident(raw[:n]))
        bad = bytearray(raw)
        bad[-1] |= 1
        self.assertFalse(pickup_incident(bad))


if __name__ == '__main__':
    unittest.main()
