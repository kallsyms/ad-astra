"""Source-contract and key-encoding tests for the explicit local SDK fixture."""

import copy
import json
from contextlib import closing
from pathlib import Path
import sqlite3
import sys
import tempfile
import unittest

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from ps4 import provider_entitlement_config as fixture

CONTRACT = Path(__file__).resolve().parents[2] / "progress_logs/ps4-port/roi-native-ownership-contract.json"
PROJECTION = Path(__file__).resolve().parents[2] / "progress_logs/ps4-port/roi-native-offer-projection.json"


class ProviderEntitlementConfigurationTests(unittest.TestCase):
    def setUp(self):
        self.temporary = tempfile.TemporaryDirectory()
        self.addCleanup(self.temporary.cleanup)
        self.root = Path(self.temporary.name)
        self.database = self.root / "provider.sqlite"
        with closing(sqlite3.connect(self.database)) as db, db:
            db.executescript("""
                CREATE TABLE account(user_id INTEGER PRIMARY KEY,admin INTEGER);
                INSERT INTO account VALUES(1,0);
                CREATE TABLE entitlement(user_id INTEGER,title_id TEXT,service_label INTEGER,
                  label TEXT,entitlement_type TEXT,active_date INTEGER,inactive_date INTEGER,is_consumable INTEGER);
                INSERT INTO entitlement VALUES(1,'CUSA00219',0,'DESTINYRISEIRON1','unified',100,NULL,0);
                CREATE TABLE admin_audit(id INTEGER PRIMARY KEY,action TEXT,target_user_id INTEGER,reason TEXT);
                INSERT INTO admin_audit VALUES(7,'entitlement_grant',1,
                  'DESTINYRISEIRON1 (title CUSA00219, service label 0)');
            """)

    def test_audited_grant_and_independent_native_contract_produce_sdk_configuration(self):
        before = self.database.read_bytes()
        output = self.root / "copied-profile/local_entitlements.json"
        report = fixture.prepare(self.database, 1, CONTRACT, output, now=200)
        document = json.loads(output.read_text())
        self.assertEqual((document["version"], document["title_id"]), (1, "CUSA00219"))
        self.assertEqual(len(document["entitlements"]), 1)
        entry = document["entitlements"][0]
        self.assertEqual((entry["service_label"], entry["label"], entry["status"]), (0, "DESTINYRISEIRON1", 0))
        self.assertEqual(bytes.fromhex(entry["entitlement_key_hex"]), bytes(12) + bytes.fromhex("e010002e"))
        self.assertEqual(report["native_purchase"]["symbol"], "purchase.entitlement_rise_of_iron")
        self.assertFalse(report["retail_protected_key_recovered"])
        self.assertFalse(report["game_server_cache_written"])
        self.assertEqual(output.stat().st_mode & 0o777, 0o600)
        self.assertEqual(self.database.read_bytes(), before)

    def test_ascii_and_little_endian_buffers_do_not_match_the_actual_native_parser(self):
        value = 0xE010002E
        fixture.validate_native_buffer(value.to_bytes(16, "big"), value)
        for wrong in [b"E010002E" + bytes(8), value.to_bytes(16, "little"), bytes.fromhex("e010002e")]:
            with self.subTest(buffer_length=len(wrong)):
                with self.assertRaises(ValueError):
                    fixture.validate_native_buffer(wrong, value)

    def test_upsell_or_unqualified_parser_cannot_replace_the_purchase_contract(self):
        original = json.loads(CONTRACT.read_text())
        for path, value in [(('libc_parser_contract', 'width_bits'), 32),
                            (('libc_parser_contract', 'leading_zero_skip'), False),
                            (('native_contract', 'entitlement', 'status'), 4)]:
            changed = copy.deepcopy(original)
            node = changed
            for key in path[:-1]:
                node = node[key]
            node[path[-1]] = value
            with self.assertRaises(ValueError):
                fixture.purchase_definition(changed)
        changed = copy.deepcopy(original)
        changed['installed_contract']['offers'][0] = changed['installed_contract']['offers'][1]
        with self.assertRaises(ValueError):
            fixture.purchase_definition(changed)

    def test_audit_without_an_active_provider_grant_cannot_write_sdk_state(self):
        with closing(sqlite3.connect(self.database)) as db, db:
            db.execute("DELETE FROM entitlement")
        output = self.root / "local_entitlements.json"
        with self.assertRaises(ValueError):
            fixture.prepare(self.database, 1, CONTRACT, output, now=200)
        self.assertFalse(output.exists())

    def add_taken_king_grant(self):
        with closing(sqlite3.connect(self.database)) as db, db:
            db.execute("INSERT INTO entitlement VALUES(1,'CUSA00219',0,'DESTINYTAKENKING','unified',100,NULL,0)")
            db.execute("INSERT INTO admin_audit VALUES(8,'entitlement_grant',1,?)",
                       ('DESTINYTAKENKING (title CUSA00219, service label 0)',))

    def test_prerequisite_requires_its_own_audited_active_grant_before_writing(self):
        output = self.root / "local_entitlements.json"
        with self.assertRaises(ValueError):
            fixture.prepare(self.database, 1, CONTRACT, output, now=200,
                            include_taken_king=True, projection_path=PROJECTION)
        self.assertFalse(output.exists())
        self.add_taken_king_grant()
        with closing(sqlite3.connect(self.database)) as db, db:
            db.execute("DELETE FROM admin_audit WHERE id=8")
        with self.assertRaises(ValueError):
            fixture.prepare(self.database, 1, CONTRACT, output, now=200,
                            include_taken_king=True, projection_path=PROJECTION)
        self.assertFalse(output.exists())

    def test_both_source_qualified_grants_produce_two_distinct_normal_sdk_rows(self):
        self.add_taken_king_grant()
        before = self.database.read_bytes()
        output = self.root / "local_entitlements.json"
        report = fixture.prepare(self.database, 1, CONTRACT, output, now=200,
                                 include_taken_king=True, projection_path=PROJECTION)
        entries = json.loads(output.read_text())["entitlements"]
        self.assertEqual([row["label"] for row in entries], ["DESTINYRISEIRON1", "DESTINYTAKENKING"])
        self.assertEqual([row["status"] for row in entries], [0, 0])
        self.assertEqual(bytes.fromhex(entries[1]["entitlement_key_hex"]),
                         bytes(12) + bytes.fromhex("e010000c"))
        self.assertEqual(report["prerequisite"]["native_purchase"]["definition_index"], 30)
        self.assertEqual(report["prerequisite"]["grant"]["operator_grant_audit_id"], 8)
        self.assertEqual(self.database.read_bytes(), before)

    def test_prerequisite_contract_rejects_a_different_offer_or_native_flag(self):
        original = json.loads(PROJECTION.read_text())
        for key, value in [("offer_key", "e0100032"), ("public_hash", "1b927010")]:
            changed = copy.deepcopy(original)
            row = next(row for row in changed["offers"]
                       if row["symbol"] == "purchase.entitlement_r1_s4")
            row[key] = value
            with self.assertRaises(ValueError):
                fixture.taken_king_definition(changed)
        changed = copy.deepcopy(original)
        row = next(row for row in changed["offers"]
                   if row["symbol"] == "purchase.entitlement_r1_s4")
        row["account_offer_targets"][0]["source_slot"] = 254
        with self.assertRaises(ValueError):
            fixture.taken_king_definition(changed)


if __name__ == "__main__":
    unittest.main()
