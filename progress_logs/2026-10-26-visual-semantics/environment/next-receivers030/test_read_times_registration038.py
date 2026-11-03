"""Fresh-process controls for tiny030's tuple fix and unchanged bounded reads."""

from contextlib import redirect_stdout
import io
import json
from pathlib import Path
import tempfile
import unittest
from unittest.mock import patch

import read_times_registration038 as observer


PLAN = Path(__file__).with_name("times-tiny-read030.json")
DATA = json.loads(PLAN.read_text())
EXPECTED = [int(row["expected"], 16) for row in DATA["source_guard_words"]]
READS = [("read32", int(row["address"], 16)) for row in DATA["source_guard_words"]]


class Client:
    def __init__(self, mode, word):
        self.mode = mode
        self.word = word
        self.source_calls = []
        self.metadata_calls = []

    def snapshot(self):
        return {"id": "other" if self.mode == "title" else "NPUB31202",
                "game-version": "01.24"}

    def read_many(self, reads):
        self.source_calls.append(reads)
        words = list(EXPECTED)
        if self.mode == "source-before" or (self.mode == "source-after" and len(self.source_calls) == 2):
            words[0] ^= 1
        return words

    def read(self, operation, address):
        self.metadata_calls.append((operation, address))
        number = len(self.metadata_calls)
        if number in (1, 3):
            return 0x01BC1854 if self.mode == f"pointer{number // 2 + 1}" else 0x01BC1850
        return self.word ^ 1 if self.mode == "schema2" and number == 4 else self.word


class ObserverTests(unittest.TestCase):
    def run_observation(self, mode="good", word=0, existing=False):
        client = Client(mode, word)
        lifetime = {"process": (746 if mode == "pid" else 745,
                                 511182921 if mode == "start" else 511182920),
                    "uuid": "wrong" if mode == "uuid" else observer.UUID}

        def lifetime_read(native_client, expected=None):
            self.assertIs(native_client, client)
            if expected is not None:
                self.assertEqual(expected, lifetime)
                if mode == "process-after":
                    raise RuntimeError("native lifetime changed")
            return lifetime, None

        with tempfile.TemporaryDirectory() as directory:
            output = Path(directory) / "observation.json"
            if existing:
                output.write_text("retained original partial")
            with patch.object(observer, "PineClient", return_value=client) as factory, \
                    patch.object(observer, "relocation_lifetime", side_effect=lifetime_read), \
                    patch.object(observer, "verify_peer") as peer, redirect_stdout(io.StringIO()):
                argv = ["--pid", "745", "--start-ticks", "511182920",
                        "--plan", str(PLAN), "--output", str(output)]
                if existing:
                    with self.assertRaises(FileExistsError):
                        observer.main(argv)
                    factory.assert_not_called()
                    self.assertEqual(output.read_text(), "retained original partial")
                    return None, None, client
                code = observer.main(argv)
                proof = json.loads(output.read_text())
                factory.assert_called_once_with(28012)
                if code == 0:
                    self.assertEqual(peer.call_count, 2)
            return code, proof, client

    def test_native_tuple_accepts_both_zero_and_selected_schema_word(self):
        self.assertNotEqual((745, 511182920), [745, 511182920])
        for word in (0, 0x80801714):
            with self.subTest(word=word):
                code, proof, client = self.run_observation(word=word)
                self.assertEqual(code, 0)
                self.assertEqual(proof["schema_words"], [f"{word:08x}"] * 2)
                self.assertEqual(client.source_calls, [READS, READS])
                self.assertEqual(client.metadata_calls, [("read32", 0x018EB698), ("read32", 0x01BC1850)] * 2)

    def test_changed_process_uuid_or_title_refuses_before_source_and_pointer_reads(self):
        for mode in ("pid", "start", "uuid", "title"):
            with self.subTest(mode=mode):
                code, proof, client = self.run_observation(mode)
                self.assertEqual(code, 2)
                self.assertEqual(client.source_calls, [])
                self.assertEqual(client.metadata_calls, [])
                self.assertIn("refusal_stage", proof)

    def test_source_pointer_and_recheck_refusals_preserve_partial_reads(self):
        for mode in ("source-before", "pointer1", "pointer2", "schema2", "source-after", "process-after"):
            with self.subTest(mode=mode):
                code, proof, client = self.run_observation(mode)
                self.assertEqual(code, 2)
                self.assertEqual(proof["refusal_stage"], mode)
                self.assertIn("source_words_before", proof)
                if mode == "source-before":
                    self.assertEqual(client.metadata_calls, [])
                elif mode not in ("pointer1", "pointer2"):
                    self.assertIn("schema_word1", proof)

    def test_existing_partial_is_never_overwritten_or_read_again(self):
        self.run_observation(existing=True)


if __name__ == "__main__":
    unittest.main()
