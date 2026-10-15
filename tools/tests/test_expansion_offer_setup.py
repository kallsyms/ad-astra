import importlib.util
import json
from pathlib import Path
import sqlite3
import tempfile
import unittest


ROOT = Path(__file__).resolve().parents[2]
spec = importlib.util.spec_from_file_location(
    "expansion_setup", ROOT / "tools/strike_trials/prepare_expansion_offers.py"
)
setup = importlib.util.module_from_spec(spec)
spec.loader.exec_module(setup)


class ExpansionOfferSetupTest(unittest.TestCase):
    def test_exact_mapping_and_isolated_clone(self):
        fixture_path = ROOT / "testdata/research/ps3/analysis/20261008-strike-inventory/account-expansion-offer-join.json"
        fixture = json.loads(fixture_path.read_text())
        self.assertEqual(
            set(setup.EXPANSION_OFFERS), {entry["slot"] for entry in fixture["entries"]}
        )
        self.assertTrue(all(entry["enabled_packed_value"] == 3 for entry in fixture["entries"]))
        with tempfile.TemporaryDirectory() as directory:
            source = Path(directory) / "source.sqlite"
            output = Path(directory) / "unlocked.sqlite"
            connection = sqlite3.connect(source)
            connection.executescript("""
                CREATE TABLE accounts(id TEXT PRIMARY KEY);
                CREATE TABLE account_offers(
                    account_id TEXT PRIMARY KEY REFERENCES accounts(id), state_hex TEXT
                );
                CREATE TABLE retained_items(id INTEGER, payload BLOB);
            """)
            for table in setup.CLEAN_RUNTIME_TABLES:
                connection.execute("CREATE TABLE " + table + "(id INTEGER)")
            own = bytearray([2] * 256)
            own[222] = own[248] = 3
            other = bytes([1] * 256)
            connection.executemany("INSERT INTO accounts VALUES(?)", [("own",), ("other",)])
            connection.executemany(
                "INSERT INTO account_offers VALUES(?,?)",
                [("own", own.hex()), ("other", other.hex())],
            )
            connection.execute("INSERT INTO retained_items VALUES(7,?)", (b"unchanged",))
            connection.commit()
            connection.close()
            original_bytes = source.read_bytes()
            receipt = setup.prepare(source, output, "own", True)
            self.assertEqual(receipt["changed_slots"], [223])
            self.assertEqual(source.read_bytes(), original_bytes)
            result = sqlite3.connect(output)
            got = bytes.fromhex(result.execute(
                "SELECT state_hex FROM account_offers WHERE account_id='own'"
            ).fetchone()[0])
            expected = bytearray(own)
            expected[223] = 3
            self.assertEqual(got, expected)
            self.assertEqual(result.execute(
                "SELECT state_hex FROM account_offers WHERE account_id='other'"
            ).fetchone()[0], other.hex())
            self.assertEqual(
                result.execute("SELECT * FROM retained_items").fetchall(),
                [(7, b"unchanged")],
            )
            result.close()
            with self.assertRaises(ValueError):
                setup.prepare(source, output, "own", True)
            invalid = Path(directory) / "invalid.sqlite"
            with self.assertRaisesRegex(ValueError, "absent"):
                setup.prepare(source, invalid, "missing", True)
            self.assertFalse(invalid.exists())


if __name__ == "__main__":
    unittest.main()
