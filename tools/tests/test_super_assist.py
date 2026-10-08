import json
from pathlib import Path
import sys
import tempfile
import unittest
from unittest.mock import Mock, patch

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
import rpcs3_super_assist as assist


class SuperAssistanceTests(unittest.TestCase):
    def test_ongoing_out_of_range_read_suspends_without_writing_then_recovers(self):
        client, probe = Mock(), Mock()
        identity = dict(owner=123, component=0x60300000)
        probe.read.side_effect = [
            dict(identity, limits=[1.2, 1.0]),
            dict(identity, limits=[0.5, 0.5]),
        ]
        client.read_many.return_value = [assist.DEFINITION, assist.SCHEMA, 123]
        with tempfile.TemporaryDirectory() as directory:
            output = Path(directory) / 'writes.jsonl'
            with patch('rpcs3_assist_probe.OwnedComponentProbe', return_value=probe), \
                 patch.object(assist, 'component_is_current', return_value=True), \
                 patch.object(assist.time, 'monotonic', side_effect=[0, .1, .2, .6]), \
                 patch.object(assist.time, 'sleep'):
                assist.run_refills(client, identity, .5, output)
            records = [json.loads(line) for line in output.read_text().splitlines()]
        self.assertEqual([record['status'] for record in records],
                         ['suspended', 'planned', 'written'])
        self.assertIn('1.2', records[0]['reason'])
        client.write_many.assert_called_once()
        self.assertEqual(records[1]['before']['energy'], .5)
        probe.guard.assert_called_once()

    def test_initial_discovery_rejects_out_of_range_energy(self):
        with patch.object(assist, 'inspect', return_value=dict(limits=[1.2, 1.0])):
            with self.assertRaisesRegex(RuntimeError, 'outside supported range'):
                assist.inspect_energy(Mock())

    def test_nonfinite_energy_is_fatal_even_during_maintenance(self):
        probe = Mock()
        probe.read.return_value = dict(limits=[float('nan'), .5])
        with self.assertRaisesRegex(RuntimeError, 'non-finite'):
            assist.inspect_energy(Mock(), probe)


if __name__ == '__main__':
    unittest.main()
