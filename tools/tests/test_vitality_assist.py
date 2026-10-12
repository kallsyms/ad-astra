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


class CombinedAssistanceTests(unittest.TestCase):
    def state(self, limits):
        return dict(pid=7, owner=123, component=0x60001000, limits=list(limits))

    def run_assistance(self, observations, guards, *, write_error=None,
                       bad_verification=False):
        import json
        import tempfile
        from unittest.mock import Mock, patch
        from rpcs3_vitality_assist import combined_assistance, OFFSETS

        baseline = self.state([65, 65, 85, 85])
        probe = Mock()
        probe.read.side_effect = observations
        probe.guard.side_effect = guards
        client = Mock()
        clock = [0.0]
        memory = {}
        for offset, value in zip(OFFSETS, baseline['limits']):
            memory[baseline['component']+offset] = struct.unpack(
                '>I', struct.pack('>f', value))[0]
        for offset in (0x4E0, 0x4EC, 0x508, 0x514):
            memory[baseline['component']+offset] = struct.unpack(
                '>I', struct.pack('>f', .25))[0]

        def read_many(requests):
            if requests == [('read32', baseline['component']+offset)
                            for offset in (0x4D0, 0x4D4)]:
                return [4, 0x80802C31]
            if bad_verification and client.write_many.called:
                return [0 for _ in requests]
            return [memory[address] for _, address in requests]

        def write_many(writes):
            if write_error is not None:
                raise write_error
            for _, address, word in writes:
                memory[address] = word
            clock[0] = 2.0

        client.read_many.side_effect = read_many
        client.write_many.side_effect = write_many
        self.client, self.probe = client, probe
        with tempfile.TemporaryDirectory() as directory, \
                patch('rpcs3_vitality_assist.inspect', return_value=baseline), \
                patch('rpcs3_assist_probe.OwnedComponentProbe', return_value=probe), \
                patch('rpcs3_vitality_assist.time.monotonic', side_effect=lambda: clock[0]), \
                patch('rpcs3_vitality_assist.time.sleep', side_effect=lambda delay: clock.__setitem__(0, clock[0]+delay)):
            path = Path(directory)/'receipt.jsonl'
            try:
                combined_assistance(client, 1, path)
            finally:
                self.receipts = [json.loads(line) for line in path.read_text().splitlines()]

    def test_prewrite_native_reset_reacquires_before_one_verified_write(self):
        baseline = self.state([65, 65, 85, 85])
        boosted = self.state([6500, 6500, 8500, 8500])
        self.run_assistance([boosted, baseline], [baseline, baseline, boosted])
        self.client.write_many.assert_called_once()
        self.assertEqual(self.probe.read.call_count, 2)
        self.assertEqual([row['status'] for row in self.receipts],
                         ['started', 'observed', 'prewrite_limits_changed',
                          'observed', 'planned', 'written'])
        changed = self.receipts[2]
        self.assertEqual(changed['previous'], boosted['limits'])
        self.assertEqual(changed['current'], baseline['limits'])
        self.assertEqual(changed['attempt'], 1)
        # The discarded boosted observation proposed damage-only writes;
        # the fresh baseline must instead raise limits and clear damage.
        self.assertEqual(len(self.client.write_many.call_args.args[0]), 8)

    def test_prewrite_boost_is_reacquired_without_compounding(self):
        baseline = self.state([65, 65, 85, 85])
        boosted = self.state([6500, 6500, 8500, 8500])
        self.run_assistance([baseline, boosted], [boosted, boosted, boosted])
        self.client.write_many.assert_called_once()
        self.assertEqual(len(self.client.write_many.call_args.args[0]), 4)
        self.assertTrue(all(word == 0 for _, _, word in self.client.write_many.call_args.args[0]))

    def test_unknown_or_different_baseline_transition_never_writes(self):
        baseline = self.state([65, 65, 85, 85])
        for limits in ([66, 65, 85, 85], [8250, 8250, 8500, 8500],
                       [82.5, 82.5, 85, 85], [float('nan'), 65, 85, 85]):
            with self.subTest(limits=limits):
                with self.assertRaisesRegex(RuntimeError, 'limits changed before write'):
                    self.run_assistance([baseline], [self.state(limits)])
                self.client.write_many.assert_not_called()
                self.assertEqual(self.receipts[-1]['status'], 'failed')

    def test_repeated_known_transitions_are_bounded_without_writes(self):
        from rpcs3_vitality_assist import MAX_PREWRITE_LIMIT_TRANSITIONS
        baseline = self.state([65, 65, 85, 85])
        boosted = self.state([6500, 6500, 8500, 8500])
        attempts = MAX_PREWRITE_LIMIT_TRANSITIONS+1
        with self.assertRaisesRegex(RuntimeError, 'limits kept changing before write'):
            self.run_assistance([boosted]*attempts, [baseline]*attempts)
        self.client.write_many.assert_not_called()
        self.assertEqual(self.probe.read.call_count, attempts)
        self.assertEqual(self.receipts[-1]['status'], 'failed')

    def test_same_probe_suspends_read_only_and_revalidates_before_write(self):
        from rpcs3_assist_probe import AssistSuspended
        baseline = self.state([65, 65, 85, 85])
        boosted = self.state([6500, 6500, 8500, 8500])
        self.run_assistance([AssistSuspended('following camera'), baseline],
                            [baseline, boosted])
        self.client.write_many.assert_called_once()
        self.assertEqual([row['status'] for row in self.receipts],
                         ['started', 'suspended', 'observed', 'planned', 'written'])

    def test_lifetime_change_after_read_only_reset_never_writes(self):
        baseline = self.state([65, 65, 85, 85])
        boosted = self.state([6500, 6500, 8500, 8500])
        with self.assertRaisesRegex(RuntimeError, 'player lifetime changed'):
            self.run_assistance([boosted, RuntimeError('player lifetime changed')],
                                [baseline])
        self.client.write_many.assert_not_called()

    def test_possibly_applied_write_or_failed_verification_is_never_retried(self):
        from rpcs3_assist_probe import AssistSuspended
        baseline = self.state([65, 65, 85, 85])
        boosted = self.state([6500, 6500, 8500, 8500])
        for options, guard in [
                ({'write_error': RuntimeError('uncertain write')}, boosted),
                ({'bad_verification': True}, boosted),
                ({}, AssistSuspended('camera changed after write'))]:
            with self.subTest(options=options, guard=guard):
                with self.assertRaises(RuntimeError):
                    self.run_assistance([baseline], [baseline, guard], **options)
                self.client.write_many.assert_called_once()
                self.assertEqual(self.probe.read.call_count, 1)
                self.assertEqual([row['status'] for row in self.receipts][-2:],
                                 ['planned', 'failed'])
