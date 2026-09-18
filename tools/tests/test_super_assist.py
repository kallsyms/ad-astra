import io
from pathlib import Path
import struct
import sys
import unittest
from unittest.mock import Mock, patch

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from rpcs3_super_assist import DEFINITION, SCHEMA, ENERGY, REFILL, inspect_energy, refill


class SuperAssistTests(unittest.TestCase):
    def state(self, energy=.2):
        return dict(component=0x60001000, owner=123, pid=7, energy=energy, published=energy)

    def test_refill_allows_native_final_tick_and_never_writes_published_copy(self):
        client = Mock()
        client.read_many.return_value = [DEFINITION, SCHEMA, 123]
        self.assertTrue(refill(client, self.state(), io.StringIO()))
        bits = struct.unpack('>I', struct.pack('>f', REFILL))[0]
        self.assertLess(REFILL, 1)
        client.write_many.assert_called_once_with([('write32', 0x60001000+ENERGY, bits)])

    def test_wrong_owner_or_schema_cannot_receive_refill(self):
        for guard in ([DEFINITION, SCHEMA, 456], [DEFINITION, 0, 123]):
            client = Mock()
            client.read_many.return_value = guard
            with self.assertRaises(RuntimeError):
                refill(client, self.state(), io.StringIO())
            client.write_many.assert_not_called()

    def test_full_energy_does_not_overwrite_native_state(self):
        client = Mock()
        client.read_many.return_value = [DEFINITION, SCHEMA, 123]
        self.assertFalse(refill(client, self.state(1), io.StringIO()))
        client.write_many.assert_not_called()

    def test_invalid_component_values_fail_closed(self):
        for limits in ([float('nan'), 0], [-1, 0], [.5, float('inf')], [2, 1]):
            with patch('rpcs3_super_assist.inspect', return_value=dict(limits=limits)):
                with self.assertRaises(RuntimeError):
                    inspect_energy(Mock())


if __name__ == '__main__':
    unittest.main()
