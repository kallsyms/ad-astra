import struct
import sys
from pathlib import Path
import unittest
sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from rpcs3_vitality_assist import BASELINE, DEFINITION, SCHEMA, UUID, component_candidates, planned_values


class VitalityAssistTests(unittest.TestCase):
    def test_discovery_rejects_enemy_and_wrong_schema(self):
        data = bytearray(0x600)
        for offset, owner, schema in [(0, 123, SCHEMA), (0x200, 456, SCHEMA), (0x400, 123, 0)]:
            for i, v in [(0, DEFINITION), (8, schema), (0x1c, owner)]:
                struct.pack_into('>I', data, offset+i, v)
        self.assertEqual(list(component_candidates(data, 0x60000000, 123)), [0x60000000])
        self.assertEqual(list(component_candidates(data[:0x40], 0x60000000, 123)), [])

    def test_scale_is_bounded_and_cannot_stack(self):
        state = dict(limits=list(BASELINE))
        self.assertEqual(planned_values(state, 100), [8250, 8250, 8500, 8500])
        for scale in (0, 1, 101, float('nan'), float('inf')):
            with self.assertRaises(ValueError): planned_values(state, scale)
        with self.assertRaises(RuntimeError): planned_values(dict(limits=[8250]*4), 2)

    def test_level_one_intro_baseline_and_restore(self):
        baseline = [65,65,85,85]
        boosted = planned_values(dict(limits=baseline),100)
        self.assertEqual(boosted,[6500,6500,8500,8500])
        receipt = dict(status='applied',uuid=UUID,pid=1,owner=123,limits=baseline,requested=boosted)
        self.assertEqual(planned_values(dict(pid=1,owner=123,limits=boosted),receipt=receipt),baseline)
        with self.assertRaises(RuntimeError): planned_values(dict(limits=[66,65,85,85]),100)

    def test_restore_requires_same_lifetime_owner_and_current_limits(self):
        receipt = dict(status='applied', uuid=UUID, pid=1, owner=123, limits=list(BASELINE), requested=[8250,8250,8500,8500])
        state = dict(pid=1, owner=123, limits=receipt['requested'])
        self.assertEqual(planned_values(state, receipt=receipt), list(BASELINE))
        for field, value in [('pid',2), ('owner',456), ('limits',list(BASELINE))]:
            with self.assertRaises(RuntimeError): planned_values(dict(state, **{field:value}), receipt=receipt)


class DamageRefreshTests(unittest.TestCase):
    def run_probe(self, guards, floats, owner=123):
        import tempfile
        from unittest.mock import Mock, patch
        from rpcs3_vitality_assist import refresh_damage
        client=Mock()
        client.status.return_value={'status':'running'}
        client.read_many.side_effect=[guards,[struct.unpack('>I',struct.pack('>f',v))[0] for v in floats]]
        client.read.return_value=owner
        state=dict(component=0x60001000,owner=123,pid=7)
        with tempfile.TemporaryDirectory() as d, patch('rpcs3_vitality_assist.inspect',return_value=state), patch('rpcs3_vitality_assist.time.monotonic',side_effect=[0,0,0,0,2]), patch('rpcs3_vitality_assist.time.sleep'):
            try:
                refresh_damage(client,1,Path(d)/'writes.jsonl')
            finally:
                self.client=client
        return client

    def test_only_known_player_damage_pools_are_zeroed(self):
        c=self.run_probe([DEFINITION,SCHEMA,123,4,0x80802C31],[50/82.5,50/82.5,0,0])
        c.write_many.assert_called_once_with([('write32',0x60001000+i,0) for i in (0x4e0,0x4ec,0x508,0x514)])

    def test_bad_layout_or_nonfinite_damage_never_writes(self):
        for guards,floats in [([DEFINITION,SCHEMA,456,4,0x80802C31],[0]*4),([DEFINITION,SCHEMA,123,4,0x80802C31],[float('nan'),0,0,0])]:
            with self.assertRaises(RuntimeError):self.run_probe(guards,floats)
            self.client.write_many.assert_not_called()

    def test_owner_changed_between_read_and_write_is_rejected(self):
        with self.assertRaises(RuntimeError):self.run_probe([DEFINITION,SCHEMA,123,4,0x80802C31],[.5,.5,0,0],owner=456)
        self.client.write_many.assert_not_called()
