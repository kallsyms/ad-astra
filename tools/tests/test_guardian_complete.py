import json
import sys
import tempfile
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from rpcs3_guardian_complete import ship_movie_events

REFERENCE = Path(__file__).resolve().parents[2] / 'captures/ps3/analysis/guardian-intro/ship-movie-events.jsonl'


class GuardianCompletionEvidenceTests(unittest.TestCase):
    def test_native_ship_lifecycle_and_fresh_run_cutoff(self):
        events = ship_movie_events(REFERENCE, 0)
        self.assertEqual(set(events), {'2120', '1393', '734'})
        self.assertEqual(events['2120']['frame'], 3375)
        self.assertEqual(ship_movie_events(REFERENCE, events['734']['time'] + 1), {})

    def test_other_messages_and_incomplete_live_row_are_not_completion(self):
        rows = [json.loads(line) for line in REFERENCE.read_text().splitlines()]
        for row in rows:
            row['id'] = 9
        with tempfile.TemporaryDirectory() as d:
            p = Path(d) / 'trace.jsonl'
            p.write_text(''.join(json.dumps(row) + '\n' for row in rows) + '{"kind":')
            self.assertEqual(ship_movie_events(p, 0), {})


if __name__ == '__main__':
    unittest.main()
