import io
from pathlib import Path
import struct
import sys
import unittest
from unittest.mock import Mock, patch

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from rpcs3_super_assist import DEFINITION, SCHEMA, ENERGY, REFILL, inspect_energy, refill


class SuperAssistTests(unittest.TestCase):
    def setUp(self):
        self.current = patch('rpcs3_super_assist.component_is_current', return_value=True)
        self.current.start()
        self.addCleanup(self.current.stop)

    def test_stale_compacted_copy_cannot_receive_refill(self):
        client = Mock()
        client.read_many.return_value = [DEFINITION, SCHEMA, 123]
        with patch('rpcs3_super_assist.component_is_current', return_value=False):
            with self.assertRaises(RuntimeError):
                refill(client, self.state(), io.StringIO())
        client.write_many.assert_not_called()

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

    def test_float32_refill_value_does_not_repeat_write(self):
        client = Mock()
        client.read_many.return_value = [DEFINITION, SCHEMA, 123]
        rounded = struct.unpack('>f', struct.pack('>f', .9999))[0]
        self.assertFalse(refill(client, self.state(rounded), io.StringIO()))
        client.write_many.assert_not_called()

    def test_long_following_camera_wait_is_bounded_and_does_not_write(self):
        import tempfile
        from rpcs3_assist_probe import AssistSuspended
        from rpcs3_super_assist import run_refills
        now = [0]
        def sleep(seconds):now[0] += seconds
        probe = Mock()
        probe.read.side_effect = AssistSuspended('camera0')
        client = Mock()
        with tempfile.TemporaryDirectory() as d, patch('rpcs3_assist_probe.OwnedComponentProbe', return_value=probe), patch('rpcs3_super_assist.time.monotonic', side_effect=lambda:now[0]), patch('rpcs3_super_assist.time.sleep', side_effect=sleep):
            run_refills(client, self.state(), 15, Path(d)/'super.jsonl')
        self.assertEqual(now[0], 15)
        client.write_many.assert_not_called()

    def test_invalid_cached_guard_is_not_retried_as_animation(self):
        import tempfile
        from rpcs3_super_assist import run_refills
        probe = Mock(); probe.read.side_effect = RuntimeError('player lifetime changed')
        client = Mock()
        with tempfile.TemporaryDirectory() as d, patch('rpcs3_assist_probe.OwnedComponentProbe', return_value=probe):
            with self.assertRaisesRegex(RuntimeError, 'lifetime changed'):
                run_refills(client, self.state(), 15, Path(d)/'super.jsonl')
        self.assertEqual(probe.read.call_count, 1)
        client.write_many.assert_not_called()

    def test_cache_suspension_before_refill_keeps_deadline(self):
        import tempfile
        from rpcs3_assist_probe import AssistSuspended
        from rpcs3_super_assist import run_refills
        now=[0]
        probe=Mock()
        probe.read.side_effect=lambda:dict(**self.state(),limits=[.2,.2])
        probe.guard.side_effect=AssistSuspended('player reference caches disagree')
        client=Mock()
        with tempfile.TemporaryDirectory() as d, patch('rpcs3_assist_probe.OwnedComponentProbe',return_value=probe), patch('rpcs3_super_assist.time.monotonic',side_effect=lambda:now[0]), patch('rpcs3_super_assist.time.sleep',side_effect=lambda seconds:now.__setitem__(0,now[0]+seconds)):
            run_refills(client,self.state(),.5,Path(d)/'receipt.jsonl')
        self.assertEqual(now[0],.5)
        client.write_many.assert_not_called()

    def test_cache_suspension_resumes_only_with_fresh_observation(self):
        import tempfile
        from rpcs3_assist_probe import AssistSuspended
        from rpcs3_super_assist import run_refills
        now=[0]
        probe=Mock();probe.read.side_effect=[AssistSuspended('cache'),dict(**self.state(),limits=[.2,.2])]
        client=Mock();client.read_many.return_value=[DEFINITION,SCHEMA,123]
        with tempfile.TemporaryDirectory() as d, patch('rpcs3_assist_probe.OwnedComponentProbe',return_value=probe), patch('rpcs3_super_assist.time.monotonic',side_effect=lambda:now[0]), patch('rpcs3_super_assist.time.sleep',side_effect=lambda seconds:now.__setitem__(0,now[0]+seconds)):
            run_refills(client,self.state(),.5,Path(d)/'receipt.jsonl')
        self.assertEqual(probe.read.call_count,2)
        self.assertEqual(probe.guard.call_count,1)
        self.assertEqual(client.write_many.call_count,1)

    def test_failure_after_refill_begins_is_never_suspended_or_retried(self):
        import tempfile
        from rpcs3_assist_probe import AssistSuspended
        from rpcs3_super_assist import run_refills
        for failure in ('write-suspended','postwrite-owner'):
            with self.subTest(failure=failure):
                probe=Mock();probe.read.side_effect=lambda:dict(**self.state(),limits=[.2,.2])
                client=Mock();client.read_many.return_value=[DEFINITION,SCHEMA,123]
                if failure=='write-suspended':client.write_many.side_effect=AssistSuspended('write entered')
                checks=[True,True] if failure=='write-suspended' else [True,False]
                with tempfile.TemporaryDirectory() as d, patch('rpcs3_assist_probe.OwnedComponentProbe',return_value=probe), patch('rpcs3_super_assist.component_is_current',side_effect=checks), patch('rpcs3_super_assist.time.sleep') as sleep:
                    with self.assertRaises(RuntimeError):run_refills(client,self.state(),15,Path(d)/'receipt.jsonl')
                    sleep.assert_not_called()
                self.assertEqual(client.write_many.call_count,1)

class ResourceHandleTests(unittest.TestCase):
    def test_compacted_resource_uses_unsigned_slot_offset_and_rejects_copy(self):
        from rpcs3_vitality_assist import component_is_current
        current, stale, handle = 0x60388db0, 0x60490890, 0x25facd24
        tables, data, size = 0x60100000, 0x60200000, 24
        table = tables+((handle >> 13)&1023)*64
        slot = data+(handle&8191)*size
        memory = {0x01896d50:0x60000100,0x60000100:tables,
                  current+0x14:handle,stale+0x14:handle,
                  table+0x10:data,table+0x30:size,table+0x34:0xffffffff,
                  slot+8:(slot-current)&0xffffffff}
        client = Mock()
        client.read.side_effect = lambda op,a: memory[a]
        self.assertTrue(component_is_current(client,current))
        self.assertFalse(component_is_current(client,stale))


if __name__ == '__main__':
    unittest.main()
