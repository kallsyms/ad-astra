"""Disposable setup refusals plus the actual immutable private fixture path."""

import importlib.util
import json
import os
from pathlib import Path
import tempfile
import unittest
from unittest import mock


SPEC = importlib.util.spec_from_file_location("earned_shadow_setup", Path(__file__).resolve().parents[1] / "prepare_earned_shadow_restoration.py")
SETUP = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(SETUP)


class SetupRefusals(unittest.TestCase):
    def test_nonmatching_database_never_opens_or_writes(self):
        with tempfile.TemporaryDirectory() as directory:
            database = Path(directory) / "foreign.sqlite"
            database.write_bytes(b"unrelated database")
            with mock.patch.object(SETUP.sqlite3, "connect") as connect:
                with self.assertRaisesRegex(ValueError, "exact immutable"):
                    SETUP.inspect_database(database)
                connect.assert_not_called()
            self.assertEqual(database.read_bytes(), b"unrelated database")

    def test_missing_or_symlink_source_refused(self):
        with tempfile.TemporaryDirectory() as directory:
            path = Path(directory)
            target = path / "original"
            target.write_bytes(b"original")
            alias = path / "alias"
            alias.symlink_to(target)
            for source in (alias, path / "missing", path):
                with self.subTest(source=source):
                    with self.assertRaisesRegex(ValueError, "regular nonsymlink"):
                        SETUP.regular_file(source)
            self.assertEqual(target.read_bytes(), b"original")


@unittest.skipUnless(os.environ.get("D1_EARNED_SHADOW_SETUP_ROOT"), "private immutable fixture/binary/source required")
class ExactFixtureSetup(unittest.TestCase):
    def setUp(self):
        self.root = Path(os.environ["D1_EARNED_SHADOW_SETUP_ROOT"])
        self.database = self.root / "fixtures/earned-original.sqlite"
        self.binary = self.root / "bin/d1-v2-server.earned-shadow-restore"
        self.manifest = self.root / "metadata/source-manifest.json"
        self.directory = tempfile.TemporaryDirectory()
        self.addCleanup(self.directory.cleanup)
        self.output = Path(self.directory.name) / "new-trial"

    def prepare(self):
        return SETUP.prepare(self.database, self.binary, self.manifest, self.output)

    def test_exact_copy_all_tables_and_original_remain_unchanged(self):
        before = SETUP.inspect_database(self.database.resolve())
        result = self.prepare()
        self.assertEqual(SETUP.inspect_database(Path(result["database"])), before)
        self.assertEqual(SETUP.inspect_database(self.database.resolve()), before)
        self.assertEqual(result["rows_deleted"], 0)
        self.assertFalse(result["native_release"])
        self.assertTrue(result["approval_pending"])
        self.assertTrue(result["review_only"])
        self.assertEqual(result["server_seed"], "none")
        records = [json.loads(row) for row in (self.output / "setup-journal.jsonl").read_text().splitlines()]
        stages = [row["stage"] for row in records]
        self.assertEqual(stages, ["planned", "prepared"])
        self.assertTrue(all(row["approval_pending"] for row in records))
        self.assertTrue(all(row["native_release"] is False for row in records))
        self.assertFalse(any(row.get("user_authorized_exact_snapshot") for row in records))
        self.assertEqual(self.output.stat().st_mode & 0o777, 0o700)
        self.assertEqual(Path(result["database"]).stat().st_mode & 0o777, 0o600)
        self.assertEqual(Path(result["binary"]).stat().st_mode & 0o777, 0o700)

    def test_existing_trial_is_never_replaced(self):
        self.output.mkdir()
        sentinel = self.output / "owned-server.sqlite"
        sentinel.write_bytes(b"active trial placeholder")
        with self.assertRaisesRegex(ValueError, "new directory"):
            self.prepare()
        self.assertEqual(sentinel.read_bytes(), b"active trial placeholder")
        self.assertEqual(list(self.output.iterdir()), [sentinel])

    def test_changed_binary_and_manifest_refused_before_output(self):
        original = self.binary
        changed = Path(self.directory.name) / "changed-binary"
        changed.write_bytes(b"unreviewed executable")
        self.binary = changed
        with self.assertRaisesRegex(ValueError, "pinned isolated"):
            self.prepare()
        self.assertFalse(self.output.exists())
        self.binary = original
        self.manifest = Path(self.directory.name) / "changed-manifest"
        self.manifest.write_text("{}")
        with self.assertRaisesRegex(ValueError, "source manifest"):
            self.prepare()
        self.assertFalse(self.output.exists())

    def test_interrupted_copy_journals_failure_and_never_releases(self):
        with mock.patch.object(SETUP.shutil, "copyfile", side_effect=OSError("bounded simulated copy failure")):
            with self.assertRaisesRegex(OSError, "copy failure"):
                self.prepare()
        records = [json.loads(row) for row in (self.output / "setup-journal.jsonl").read_text().splitlines()]
        self.assertEqual([row["stage"] for row in records], ["planned", "failed"])
        self.assertFalse(records[-1]["native_release"])
        self.assertFalse((self.output / "restoration-provenance.json").exists())
        self.assertEqual(SETUP.sha256(self.database), SETUP.DATABASE_SHA256)


if __name__ == "__main__":
    unittest.main()
