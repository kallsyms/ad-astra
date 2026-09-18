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


class LimitMaintenanceTests(unittest.TestCase):
    def test_fixed_policy_never_compounds_or_adopts_respawn(self):
        from rpcs3_vitality_assist import maintained_values
        for baseline in ([65,65,85,85],list(BASELINE)):
            boosted=[v*100 for v in baseline]
            self.assertEqual(maintained_values(dict(owner=123,limits=baseline),123),boosted)
            self.assertIsNone(maintained_values(dict(owner=123,limits=boosted),123))
            with self.assertRaises(RuntimeError):maintained_values(dict(owner=456,limits=baseline),123)
            with self.assertRaises(RuntimeError):maintained_values(dict(owner=123,limits=[v*100 for v in boosted]),123)

    def probe(self, next_state=None, verification=None):
        import tempfile,json
        from unittest.mock import Mock,patch
        from rpcs3_vitality_assist import maintain_limits,OFFSETS
        state=dict(pid=7,owner=123,component=0x60001000,limits=[65,65,85,85])
        desired=[struct.unpack('>I',struct.pack('>f',v))[0] for v in [6500,6500,8500,8500]]
        c=Mock();c.read_many.side_effect=[[DEFINITION,SCHEMA,123],desired if verification is None else verification]
        with tempfile.TemporaryDirectory() as d, patch('rpcs3_vitality_assist.inspect',side_effect=[state,next_state or state]), patch('rpcs3_vitality_assist.time.monotonic',side_effect=[0,0,2]), patch('rpcs3_vitality_assist.time.sleep'):
            path=Path(d)/'receipt.jsonl'
            try:maintain_limits(c,1,path)
            finally:
                self.client=c
                self.receipts=[json.loads(x) for x in path.read_text().splitlines()] if path.exists() else []
        return c

    def test_verified_player_only_write_is_recorded(self):
        c=self.probe()
        self.assertEqual([x['status'] for x in self.receipts],['started','planned','applied'])
        self.assertEqual([x[1] for x in c.write_many.call_args.args[0]],[0x60001020,0x60001024,0x60001098,0x6000109c])

    def test_owner_or_camera_change_exits_without_write(self):
        for state in (dict(pid=7,owner=456,component=0x60001000,limits=[65,65,85,85]),dict(pid=8,owner=123,component=0x60001000,limits=[65,65,85,85]),RuntimeError('playable camera required')):
            with self.assertRaises(RuntimeError):self.probe(next_state=state)
            self.client.write_many.assert_not_called()

    def test_failed_verification_never_claims_applied(self):
        with self.assertRaisesRegex(RuntimeError,'post-write'):self.probe(verification=[0]*4)
        self.assertEqual([x['status'] for x in self.receipts],['started','planned'])

    def test_already_boosted_does_not_write(self):
        self.probe(next_state=dict(pid=7,owner=123,component=0x60001000,limits=[6500,6500,8500,8500]))
        self.client.write_many.assert_not_called()

    def test_read_only_compaction_retries_same_owner_before_writing(self):
        import tempfile,json
        from unittest.mock import Mock,patch
        from rpcs3_vitality_assist import maintain_limits
        first=dict(pid=7,owner=123,component=0x60001000,limits=[65,65,85,85])
        moved=dict(first,component=0x60002000)
        c=Mock();desired=[struct.unpack('>I',struct.pack('>f',v))[0] for v in [6500,6500,8500,8500]]
        c.read_many.side_effect=[[DEFINITION,SCHEMA,123],desired]
        with tempfile.TemporaryDirectory() as d,patch('rpcs3_vitality_assist.inspect',side_effect=[first,RuntimeError('component moved while scanning'),moved]),patch('rpcs3_vitality_assist.time.monotonic',side_effect=[0,0,.2,2]),patch('rpcs3_vitality_assist.time.sleep'):
            p=Path(d)/'receipt.jsonl';maintain_limits(c,1,p)
            self.assertEqual([json.loads(x)['status'] for x in p.read_text().splitlines()],['started','scan_moved','planned','applied'])
        self.assertEqual(c.write_many.call_args.args[0][0][1],0x60002020)
        self.assertEqual(c.write_many.call_count,1)

    def test_repeated_compaction_and_changed_owner_after_retry_never_write(self):
        import tempfile
        from unittest.mock import Mock,patch
        from rpcs3_vitality_assist import maintain_limits
        first=dict(pid=7,owner=123,component=0x60001000,limits=[65,65,85,85])
        for states in ([first]+[RuntimeError('component moved while scanning')]*9,[first,RuntimeError('component moved while scanning'),dict(first,owner=456)]):
            c=Mock()
            with tempfile.TemporaryDirectory() as d,patch('rpcs3_vitality_assist.inspect',side_effect=states),patch('rpcs3_vitality_assist.time.monotonic',return_value=0),patch('rpcs3_vitality_assist.time.sleep'):
                with self.assertRaises(RuntimeError):maintain_limits(c,1,Path(d)/'receipt.jsonl')
            c.write_many.assert_not_called()
