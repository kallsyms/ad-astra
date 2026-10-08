import json
from pathlib import Path
import sqlite3
import sys
import tempfile
import unittest

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from mission_trial_preflight import inspect_profile, open_readonly


class MissionTrialPreflightTests(unittest.TestCase):
    def setUp(self):
        self.directory = tempfile.TemporaryDirectory()
        self.addCleanup(self.directory.cleanup)
        self.path = Path(self.directory.name) / "trial # profile.sqlite"
        self.db = sqlite3.connect(self.path)
        self.db.row_factory = sqlite3.Row
        self.addCleanup(self.db.close)
        self.db.executescript("""
            CREATE TABLE accounts(id TEXT, display_name TEXT, selected_character_id TEXT,
                                  service_token_hex TEXT, parent_key_hex TEXT);
            CREATE TABLE characters(id TEXT, account_id TEXT, level INTEGER, light INTEGER,
                                    progression_json TEXT);
            CREATE TABLE reward_progressions(character_id TEXT, slot INTEGER, value0 INTEGER);
            CREATE TABLE reward_progression_layouts(character_id TEXT, entry_count INTEGER);
            CREATE TABLE items(id TEXT, owner_account_id TEXT, character_id TEXT,
                               runtime_key_hex TEXT, raw_bap_kind INTEGER, name TEXT,
                               bucket TEXT, container TEXT, power_level INTEGER);
            CREATE TABLE selected_item_references(character_id TEXT,
                                runtime_key_hex TEXT, raw_bap_kind INTEGER);
            INSERT INTO accounts VALUES('account','RPCS3_trial','titan','private','private');
        """)
        initial = [[0, 0, 0] for _ in range(6)]
        initial[5][0] = 346000
        self.db.execute("INSERT INTO characters VALUES(?,?,?,?,?)",
                        ("titan", "account", 40, 8, json.dumps({"initial_progressions": initial})))
        self.db.commit()

    def inspect(self, **kwargs):
        return inspect_profile(self.db, "account", "titan", "RPCS3_trial", **kwargs)

    def codes(self, **kwargs):
        return {issue["code"] for issue in self.inspect(**kwargs)["issues"]}

    def weapon(self, container="backpack", owner="account", item_id="khvostov"):
        self.db.execute("INSERT INTO items VALUES(?,?,?,?,?,?,?,?,?)",
                        (item_id, owner, "titan", "60000019d4579372", 36366,
                         "Khvostov 7G-02", "primary", container, 8))

    def test_backpack_weapon_does_not_satisfy_combat_requirement(self):
        self.weapon()
        report = self.inspect(require_primary=True)
        self.assertFalse(report["ok"])
        self.assertEqual(self.codes(require_primary=True), {"primary_not_equipped"})
        self.assertEqual(len(report["weapons"]["primary"]["owned"]), 1)
        self.assertEqual(report["weapons"]["primary"]["equipped"], [])
        self.db.execute("UPDATE items SET container='equipped'")
        self.assertTrue(self.inspect(require_primary=True)["ok"])
        # An early mission need not have a special or heavy weapon.
        self.assertEqual(self.inspect()["weapons"]["heavy"]["equipped"], [])

    def test_intro_can_have_no_weapons(self):
        self.assertTrue(self.inspect()["ok"])

    def test_changed_item_requires_consistent_selected_reference(self):
        self.weapon("equipped")
        self.db.execute("INSERT INTO selected_item_references VALUES(?,?,?)",
                        ("titan", "60000019d4579372", 37754))
        self.assertEqual(self.codes(), {"item_reference_kind_mismatch"})
        self.db.execute("UPDATE selected_item_references SET raw_bap_kind=36366")
        self.assertTrue(self.inspect()["ok"])
        self.db.execute("INSERT INTO selected_item_references VALUES(?,?,?)",
                        ("other", "60000019d4579372", 37754))
        self.assertTrue(self.inspect()["ok"])

    def test_identity_and_selection_mismatch(self):
        self.db.execute("UPDATE accounts SET display_name='old_trial', selected_character_id='other'")
        self.assertEqual(self.codes(), {"display_identity_mismatch", "selected_character_mismatch"})

    def test_character_and_weapon_ownership(self):
        self.db.execute("UPDATE characters SET account_id='someone_else'")
        self.weapon("equipped", "someone_else")
        self.assertEqual(self.codes(), {"character_owner_mismatch", "weapon_owner_mismatch"})
        self.assertEqual(self.inspect()["weapons"]["primary"]["owned"], [])

    def test_missing_character_and_account_are_reported(self):
        self.db.execute("DELETE FROM characters")
        self.db.execute("DELETE FROM accounts")
        self.assertEqual(self.codes(), {"account_missing", "character_missing"})

    def test_level_override_and_earned_counter_precedence(self):
        report = self.inspect()
        self.assertEqual(report["level_progression"]["native_rank"], 40)
        self.db.execute("INSERT INTO reward_progression_layouts VALUES('titan',37)")
        self.db.execute("INSERT INTO reward_progressions VALUES('titan',5,101696)")
        report = self.inspect()
        self.assertEqual(report["level_progression"]["source"], "reward_progressions")
        self.assertEqual(report["level_progression"]["native_rank"], 14)
        self.assertEqual(self.codes(), {"level_progression_mismatch"})
        self.db.execute("UPDATE characters SET level=14")
        self.assertTrue(self.inspect()["ok"])
        # Orphan counters do not override the full initial profile projection.
        self.db.execute("DELETE FROM reward_progression_layouts")
        self.assertEqual(self.inspect()["level_progression"]["native_rank"], 40)

    def test_new_profile_zero_matches_server_default(self):
        self.db.execute("UPDATE characters SET level=1,progression_json='{}'")
        report = self.inspect()
        self.assertTrue(report["ok"])
        self.assertEqual(report["level_progression"]["source"], "projected_default_zero")
        self.assertEqual(report["level_progression"]["native_rank"], 1)

    def test_duplicate_and_invalid_equipment(self):
        self.weapon("equipped")
        self.weapon("equipped", item_id="duplicate")
        self.db.execute("UPDATE items SET runtime_key_hex='0' WHERE id='duplicate'")
        self.assertEqual(self.codes(), {"duplicate_equipped_bucket", "invalid_equipped_key"})

    def test_readonly_and_no_auth_column_reads(self):
        before = self.path.read_bytes()
        with open_readonly(self.path) as connection:
            def authorize(action, table, column, _database, _trigger):
                if action == sqlite3.SQLITE_READ and column in ("service_token_hex", "parent_key_hex"):
                    return sqlite3.SQLITE_DENY
                return sqlite3.SQLITE_OK
            connection.set_authorizer(authorize)
            report = inspect_profile(connection, "account", "titan", "RPCS3_trial")
            self.assertTrue(report["ok"])
            self.assertNotIn("private", json.dumps(report))
            with self.assertRaises(sqlite3.OperationalError):
                connection.execute("UPDATE accounts SET display_name='changed'")
        self.assertEqual(self.path.read_bytes(), before)
        absent = self.path.parent / "missing.sqlite"
        with self.assertRaises(sqlite3.OperationalError):
            open_readonly(absent)
        self.assertFalse(absent.exists())


if __name__ == "__main__":
    unittest.main()
