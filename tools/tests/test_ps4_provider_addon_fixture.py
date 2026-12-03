"""Authorization, isolation and no-key boundaries for the local metadata fixture."""

from contextlib import closing
from pathlib import Path
import sqlite3
import struct
import sys
import tempfile
import unittest

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from ps4 import provider_addon_fixture as fixture


class ProviderAddonFixtureTests(unittest.TestCase):
    def setUp(self):
        self.temporary = tempfile.TemporaryDirectory()
        self.addCleanup(self.temporary.cleanup)
        self.root = Path(self.temporary.name)
        self.database = self.root / "provider.sqlite"
        with closing(sqlite3.connect(self.database)) as db, db:
            db.executescript("""
                CREATE TABLE account(user_id INTEGER PRIMARY KEY, admin INTEGER);
                INSERT INTO account VALUES(1,0);
                CREATE TABLE entitlement(user_id INTEGER,title_id TEXT,service_label INTEGER,
                  label TEXT,entitlement_type TEXT,active_date INTEGER,inactive_date INTEGER,
                  is_consumable INTEGER);
                INSERT INTO entitlement VALUES(1,'CUSA00219',0,'DESTINYRISEIRON1','unified',100,NULL,0);
                CREATE TABLE admin_audit(id INTEGER PRIMARY KEY,action TEXT,target_user_id INTEGER,reason TEXT);
                INSERT INTO admin_audit VALUES(7,'entitlement_grant',1,
                  'DESTINYRISEIRON1 (title CUSA00219, service label 0)');
            """)

    def test_active_audited_grant_writes_only_public_metadata(self):
        before = self.database.read_bytes()
        output = self.root / "opted-in-profile" / "virtual-addons"
        report = fixture.prepare(self.database, 1, output, now=200)
        paths = [p for p in output.rglob("*") if p.is_file()]
        self.assertEqual(len(paths), 1)
        self.assertEqual(paths[0].name, "param.sfo")
        blob = paths[0].read_bytes()
        self.assertEqual(blob[:4], b"\0PSF")
        version, keys, data, count = struct.unpack_from("<4I", blob, 4)
        self.assertEqual((version, count), (0x101, 2))
        fields = {}
        for index in range(count):
            offset, kind, length, capacity, value = struct.unpack_from("<HHIII", blob, 20 + 16 * index)
            key = blob[keys + offset:blob.index(0, keys + offset)].decode("ascii")
            self.assertEqual(kind, 0x0204)
            self.assertLessEqual(length, capacity)
            fields[key] = blob[data + value:data + value + length].rstrip(b"\0").decode("ascii")
        self.assertEqual(fields, {"CATEGORY": "ac", "CONTENT_ID": "UP0002-CUSA00219_00-DESTINYRISEIRON1"})
        self.assertEqual(report["grant"]["operator_grant_audit_id"], 7)
        self.assertEqual((report["payload_files"], report["license_files"], report["entitlement_keys"]), (0, 0, 0))
        self.assertEqual(self.database.read_bytes(), before)

    def test_other_namespaces_and_inactive_grants_do_not_create_output(self):
        for column, value in [("title_id", ""), ("title_id", "CUSA05042"), ("service_label", 1),
                              ("label", "OTHER"), ("entitlement_type", "service"),
                              ("active_date", 201), ("inactive_date", 200), ("is_consumable", 1)]:
            with self.subTest(column=column, value=value):
                with closing(sqlite3.connect(self.database)) as db, db:
                    original = db.execute("SELECT " + column + " FROM entitlement").fetchone()[0]
                    db.execute("UPDATE entitlement SET " + column + "=?", (value,))
                output = self.root / "rejected-output"
                with self.assertRaises(ValueError):
                    fixture.prepare(self.database, 1, output, now=200)
                self.assertFalse(output.exists())
                with closing(sqlite3.connect(self.database)) as db, db:
                    db.execute("UPDATE entitlement SET " + column + "=?", (original,))

    def test_missing_operator_audit_cannot_become_metadata(self):
        with closing(sqlite3.connect(self.database)) as db, db:
            db.execute("DELETE FROM admin_audit")
        with self.assertRaisesRegex(ValueError, "audit"):
            fixture.prepare(self.database, 1, self.root / "output", now=200)

    def test_operator_identity_is_not_the_gameplay_fixture(self):
        with closing(sqlite3.connect(self.database)) as db, db:
            db.execute("UPDATE account SET admin=1")
        with self.assertRaisesRegex(ValueError, "non-admin"):
            fixture.prepare(self.database, 1, self.root / "output", now=200)

    def test_existing_addon_tree_is_never_replaced(self):
        output = self.root / "existing"
        output.mkdir()
        payload = output / "retained-user-file"
        payload.write_bytes(b"preserve")
        with self.assertRaisesRegex(ValueError, "new directory"):
            fixture.prepare(self.database, 1, output, now=200)
        self.assertEqual(payload.read_bytes(), b"preserve")


if __name__ == "__main__":
    unittest.main()
