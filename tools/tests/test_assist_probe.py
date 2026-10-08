import json
from pathlib import Path
import struct
import sys
import tempfile
import unittest
from unittest.mock import Mock, patch

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from rpcs3_assist_probe import AssistReadRace, AssistSuspended, OwnedComponentProbe, player_snapshot
from rpcs3_vitality_assist import UUID, DEFINITION, SCHEMA, OFFSETS, combined_assistance
from rpcs3_memory import PlayerReferenceDisagreement


def word(value):
    return struct.unpack('>I', struct.pack('>f', value))[0]


class ProbeTests(unittest.TestCase):
    def setUp(self):
        self.component, self.handle = 0x60388db0, 0x25facd24
        tables, data, size = 0x60100000, 0x60200000, 24
        table = tables+((self.handle >> 13)&1023)*64
        self.slot = data+(self.handle&8191)*size
        self.memory = {0x01896d50:0x60000100, 0x60000100:tables,
                       table+0x10:data, table+0x30:size, table+0x34:0xffffffff}
        self.move(self.component)
        self.client = Mock()
        self.client.read.side_effect = lambda op, address: self.memory[address]
        self.client.read_many.side_effect = lambda ops: [self.memory[a] for _, a in ops]
        self.client.status.return_value = dict(status='running')
        self.client.query_string.side_effect = {'uuid':UUID, 'id':'NPUB31202', 'game-version':'01.24'}.__getitem__
        self.actor = dict(uuid=UUID, camera=dict(camera_mode=4))
        self.camera = patch('rpcs3_assist_probe.camera_mode',side_effect=lambda c:self.actor['camera']['camera_mode']).start()
        self.process = patch('rpcs3_assist_probe.process_identity', return_value=(7, 1234)).start()
        self.player = patch('rpcs3_assist_probe.player_snapshot', side_effect=lambda c,owner:(self.actor, 123)).start()
        self.addCleanup(patch.stopall)
        self.initial = dict(uuid=UUID, pid=7, owner=123, component=self.component)
        self.probe = OwnedComponentProbe(self.client, self.initial, DEFINITION, SCHEMA, OFFSETS)

    def move(self, component):
        self.memory[self.slot+8] = (self.slot-component)&0xffffffff
        for offset, value in ((0,DEFINITION),(8,SCHEMA),(0x14,self.handle),(0x1c,123)):
            self.memory[component+offset] = value
        for offset, value in zip(OFFSETS, (65,65,85,85)):
            self.memory[component+offset] = word(value)

    def test_resource_compaction_follows_handle_not_stale_copy(self):
        self.move(0x60400000)
        self.assertEqual(self.probe.read()['component'],0x60400000)
        with self.assertRaisesRegex(RuntimeError,'moved before write'):
            self.probe.guard(dict(component=self.component))
        self.client.write_many.assert_not_called()

    def test_handle_generation_owner_schema_pid_and_pid_reuse_fail_closed(self):
        for offset, value in ((0x14,self.handle+0x800000),(0x1c,456),(8,0),(0,0)):
            old=self.memory[self.component+offset]
            self.memory[self.component+offset]=value
            with self.assertRaises(RuntimeError): self.probe.read()
            self.memory[self.component+offset]=old
        for identity in ((8,1234),(7,5678)):
            self.process.return_value=identity
            with self.assertRaisesRegex(RuntimeError,'emulator lifetime'):self.probe.read()
        self.client.write_many.assert_not_called()

    def test_camera_zero_does_not_require_actor_caches_and_resume_never_adopts_owner(self):
        self.actor['camera']['camera_mode']=0
        self.player.side_effect=RuntimeError('player entity references do not agree')
        self.player.reset_mock()
        with self.assertRaises(AssistSuspended):self.probe.read()
        self.player.assert_not_called()
        self.actor['camera']['camera_mode']=4
        self.player.side_effect=None;self.player.return_value=(self.actor,456)
        with self.assertRaisesRegex(RuntimeError,'player lifetime'):self.probe.read()
        self.client.write_many.assert_not_called()

    def test_player_generation_executable_and_camera_guards(self):
        self.player.side_effect=None; self.player.return_value=(self.actor,456)
        with self.assertRaisesRegex(RuntimeError,'player lifetime'):self.probe.read()
        self.player.return_value=(self.actor,123)
        self.client.query_string.side_effect=lambda key:'wrong'
        with self.assertRaisesRegex(RuntimeError,'executable'):self.probe.read()

    def test_camera_zero_and_pause_suspend_but_death_camera_fails(self):
        self.actor['camera']['camera_mode']=0
        with self.assertRaises(AssistSuspended):self.probe.read()
        self.memory[self.component+8]=0
        self.player.reset_mock()
        with self.assertRaises(AssistSuspended):self.probe.read()
        self.player.assert_not_called()
        self.actor['camera']['camera_mode']=4
        with self.assertRaisesRegex(RuntimeError,'schema'):self.probe.read()
        self.memory[self.component+8]=SCHEMA
        self.actor['camera']['camera_mode']=5
        with self.assertRaises(RuntimeError) as caught:self.probe.read()
        self.assertNotIsInstance(caught.exception,AssistSuspended)
        self.client.status.return_value=dict(status='paused')
        with self.assertRaises(AssistSuspended):self.probe.read()
        self.process.return_value=(8,1234)
        with self.assertRaisesRegex(RuntimeError,'emulator lifetime'):self.probe.read()

    def test_same_owner_torn_read_retries_without_any_write(self):
        self.player.side_effect=[AssistReadRace('torn'),(self.actor,123)]
        with patch('rpcs3_assist_probe.time.sleep') as sleep:
            self.assertEqual(self.probe.read()['read_attempts'],2)
            sleep.assert_called_once_with(.05)
        self.client.write_many.assert_not_called()

    def test_recheck_relocation_restarts_full_probe_before_returning(self):
        self.player.side_effect = player_snapshot
        old, moved, player = 0x60000090, 0x60001090, 0x60110000
        self.memory.update({0x01b28210:player, old-0x90+0xc:123, moved-0x90+0xc:123})
        with patch('rpcs3_memory.pose_snapshot', return_value=dict(player_index=0, camera_mode=4)), \
             patch('rpcs3_memory.actor_snapshot', return_value=self.actor), \
             patch('rpcs3_memory.referenced_player_transform', side_effect=[old, RuntimeError('player entity references do not agree'), moved, moved, moved]), \
             patch('rpcs3_assist_probe.time.sleep') as sleep:
            self.assertEqual(self.probe.read()['read_attempts'], 2)
            sleep.assert_called_once_with(.05)
        self.client.write_many.assert_not_called()

    def test_super_camera_transition_suspends_without_accepting_failed_pose(self):
        self.player.side_effect = player_snapshot
        address, player = 0x60000090, 0x60110000
        self.memory.update({0x01b28210: player, address-0x90+0xc: 123})
        failure = RuntimeError('transform does not match the following camera owner')
        with patch('rpcs3_memory.pose_snapshot', return_value=dict(player_index=0, camera_mode=4)), \
             patch('rpcs3_memory.actor_snapshot', side_effect=failure), \
             patch('rpcs3_memory.referenced_player_transform', return_value=address):
            self.camera.side_effect = [4, 0]
            with self.assertRaises(AssistSuspended):
                self.probe.read()
            self.client.write_many.assert_not_called()

            # An unchanged first-person camera does not excuse the mismatch.
            self.camera.side_effect = [4, 4]
            with self.assertRaises(RuntimeError) as caught:
                self.probe.read()
            self.assertNotIsInstance(caught.exception, AssistSuspended)

            # Nor may a changed player lifetime be hidden by the camera switch.
            self.camera.side_effect = [4, 0]
            self.memory[address-0x90+0xc] = 456
            with self.assertRaisesRegex(RuntimeError, 'player lifetime changed'):
                self.probe.read()
            self.client.write_many.assert_not_called()

    def test_retry_revalidates_uuid_and_pid_start_before_rediscovery(self):
        for changed in ('uuid', 'pid-start'):
            with self.subTest(changed=changed):
                self.player.side_effect = AssistReadRace('same-owner recheck raced')
                self.player.reset_mock()
                self.process.return_value = (7, 1234)
                self.client.query_string.side_effect = {'uuid':UUID, 'id':'NPUB31202', 'game-version':'01.24'}.__getitem__
                def change(_):
                    if changed == 'uuid':
                        self.client.query_string.side_effect = lambda key:'changed'
                    else:
                        self.process.return_value = (7, 5678)
                with patch('rpcs3_assist_probe.time.sleep', side_effect=change):
                    with self.assertRaisesRegex(RuntimeError, 'executable|emulator lifetime'):
                        self.probe.read()
                self.assertEqual(self.player.call_count, 1)
                self.client.write_many.assert_not_called()

    def test_torn_read_retry_is_bounded_and_revalidates_pid(self):
        self.player.side_effect=AssistReadRace('torn')
        self.player.reset_mock()
        with patch('rpcs3_assist_probe.time.sleep') as sleep:
            with self.assertRaises(AssistReadRace):self.probe.read()
            self.assertEqual(self.player.call_count,4)
            self.assertEqual(sleep.call_count,3)
        self.player.reset_mock()
        self.process.side_effect=[(7,1234),(8,1234)]
        with patch('rpcs3_assist_probe.time.sleep'):
            with self.assertRaisesRegex(RuntimeError,'emulator lifetime'):self.probe.read()
        self.assertEqual(self.player.call_count,1)
        self.client.write_many.assert_not_called()

    def test_retry_does_not_adopt_new_owner_or_ignore_bad_schema(self):
        self.player.side_effect=[AssistReadRace('torn'),(self.actor,456)]
        with patch('rpcs3_assist_probe.time.sleep'):
            with self.assertRaisesRegex(RuntimeError,'player lifetime'):self.probe.read()
        self.player.side_effect=None;self.player.return_value=(self.actor,123)
        self.memory[self.component+8]=0
        with patch('rpcs3_assist_probe.time.sleep') as sleep:
            with self.assertRaisesRegex(RuntimeError,'schema'):self.probe.read()
            sleep.assert_not_called()

    def test_bound_initial_and_actor_resolution_disagreement_suspend_without_write(self):
        for where in ('initial','actor','persistent-recheck'):
            with self.subTest(where=where):
                self.player.side_effect=player_snapshot
                address,player=0x60000090,0x60110000
                self.memory.update({0x01b28210:player,address-0x90+0xc:123})
                mismatch=PlayerReferenceDisagreement(123,0)
                resolutions=([mismatch] if where=='initial' else
                             [address,mismatch,mismatch] if where=='persistent-recheck' else [address])
                actors=([mismatch,self.actor] if where=='actor' else [self.actor,self.actor])
                with patch('rpcs3_memory.pose_snapshot',return_value=dict(player_index=0,camera_mode=4)), \
                     patch('rpcs3_memory.actor_snapshot',side_effect=actors), \
                     patch('rpcs3_memory.referenced_player_transform',side_effect=resolutions+[address,address]):
                    with self.assertRaises(AssistSuspended):self.probe.read()
                    self.assertEqual(self.probe.read()['owner'],123)
                self.client.write_many.assert_not_called()

    def test_suspension_never_binds_or_adopts_another_owner(self):
        self.player.side_effect=PlayerReferenceDisagreement(123,0)
        with self.assertRaises(PlayerReferenceDisagreement):
            OwnedComponentProbe(self.client,self.initial,DEFINITION,SCHEMA,OFFSETS)
        self.player.side_effect=PlayerReferenceDisagreement(456,789)
        with self.assertRaisesRegex(RuntimeError,'player lifetime') as caught:self.probe.read()
        self.assertNotIsInstance(caught.exception,AssistSuspended)
        self.player.side_effect=PlayerReferenceDisagreement(123,456)
        with self.assertRaises(AssistSuspended):self.probe.read()
        self.player.side_effect=None;self.player.return_value=(self.actor,456)
        with self.assertRaisesRegex(RuntimeError,'player lifetime'):self.probe.read()
        self.client.write_many.assert_not_called()

    def test_resuming_cache_suspension_rechecks_all_guards(self):
        for changed in ('pid','start','uuid','schema','generation'):
            with self.subTest(changed=changed):
                self.process.return_value=(7,1234)
                self.client.query_string.side_effect={'uuid':UUID,'id':'NPUB31202','game-version':'01.24'}.__getitem__
                self.move(self.component)
                self.player.side_effect=PlayerReferenceDisagreement(123,0)
                with self.assertRaises(AssistSuspended):self.probe.read()
                self.player.side_effect=None;self.player.return_value=(self.actor,123)
                if changed=='pid':self.process.return_value=(8,1234)
                elif changed=='start':self.process.return_value=(7,1235)
                elif changed=='uuid':self.client.query_string.side_effect=lambda key:'wrong'
                elif changed=='schema':self.memory[self.component+8]=0
                else:self.memory[self.component+0x14]=self.handle+1
                with self.assertRaises(RuntimeError) as caught:self.probe.read()
                self.assertNotIsInstance(caught.exception,AssistSuspended)
                self.client.write_many.assert_not_called()


class PlayerReferenceTests(unittest.TestCase):
    def test_cached_player_still_requires_both_handles_and_table_generation(self):
        from rpcs3_assist_probe import player_snapshot
        client=Mock()
        player, table, handle=0x60100000,0x60200000,0x123
        row=table+(handle&8191)*0xc0
        memory={0x01b28210:player,0x01a1d9e8:table,0x01a1d9ec:0xc0,
                player+0xdc:handle,player+0x440:handle,row+0xc:handle}
        client.read.side_effect=lambda op,a:memory[a]
        client.read_many.side_effect=lambda ops:[memory[a] for _,a in ops]
        with patch('rpcs3_memory.pose_snapshot',return_value=dict(player_index=0,camera_mode=4)), patch('rpcs3_memory.actor_snapshot',return_value={'uuid':UUID}):
            self.assertEqual(player_snapshot(client)[1],handle)
            memory[player+0x440]=handle+1
            with self.assertRaisesRegex(RuntimeError,'references'):player_snapshot(client)
            memory[player+0x440]=handle
            memory[row+0xc]=handle+0x2000
            with self.assertRaisesRegex(RuntimeError,'generation'):player_snapshot(client)

    def test_only_exact_root_mismatch_with_same_generation_is_retryable(self):
        from rpcs3_assist_probe import player_snapshot
        client=Mock(); client.read.side_effect=lambda op,a:123 if a==0x6000000c else 0x60100000
        with patch('rpcs3_memory.pose_snapshot',return_value=dict(player_index=0,camera_mode=4)), patch('rpcs3_memory.referenced_player_transform',return_value=0x60000090), patch('rpcs3_memory.actor_snapshot') as snapshot:
            snapshot.side_effect=RuntimeError("transform does not match the local player's root")
            with self.assertRaises(AssistReadRace):player_snapshot(client,123)
            with self.assertRaisesRegex(RuntimeError,'player lifetime') as caught:player_snapshot(client,456)
            self.assertNotIsInstance(caught.exception,AssistReadRace)
            snapshot.side_effect=RuntimeError('actor transform signature mismatch')
            with self.assertRaisesRegex(RuntimeError,'signature') as caught:player_snapshot(client,123)
            self.assertNotIsInstance(caught.exception,AssistReadRace)

    def test_reference_recheck_retry_requires_strict_same_owner_resolution(self):
        from rpcs3_assist_probe import player_snapshot
        for changed in ('none', 'owner', 'table', 'generation', 'persistent'):
            with self.subTest(changed=changed):
                client = Mock()
                old, moved, player = 0x60000090, 0x60001090, 0x60100000
                reads = iter([player, player, player+4 if changed == 'table' else player])
                def read(op, address):
                    if address == 0x01b28210:
                        return next(reads)
                    return 456 if changed == 'owner' and address == moved-0x90+0xc else 123
                client.read.side_effect = read
                last = (RuntimeError('player entity generation changed') if changed == 'generation'
                        else RuntimeError('player entity references do not agree') if changed == 'persistent'
                        else moved)
                with patch('rpcs3_memory.pose_snapshot', return_value=dict(player_index=0, camera_mode=4)), \
                     patch('rpcs3_memory.actor_snapshot', return_value={'uuid':UUID}), \
                     patch('rpcs3_memory.referenced_player_transform', side_effect=[old, RuntimeError('player entity references do not agree'), last]) as resolve:
                    with self.assertRaises(RuntimeError) as caught:
                        player_snapshot(client, 123)
                    self.assertEqual(isinstance(caught.exception, AssistReadRace), changed == 'none')
                    self.assertEqual(resolve.call_count, 3)
                client.write_many.assert_not_called()

    def test_initial_reference_mismatch_is_not_retryable(self):
        from rpcs3_assist_probe import player_snapshot
        client = Mock()
        with patch('rpcs3_memory.pose_snapshot', return_value=dict(player_index=0, camera_mode=4)), \
             patch('rpcs3_memory.referenced_player_transform', side_effect=RuntimeError('player entity references do not agree')) as resolve:
            with self.assertRaises(RuntimeError) as caught:
                player_snapshot(client, 123)
            self.assertNotIsInstance(caught.exception, AssistReadRace)
            self.assertEqual(resolve.call_count, 1)

    def test_changed_generation_during_root_mismatch_is_not_retryable(self):
        from rpcs3_assist_probe import player_snapshot
        client=Mock(); client.read.side_effect=lambda op,a:123 if a==0x6000000c else 0x60100000
        with patch('rpcs3_memory.pose_snapshot',return_value=dict(player_index=0,camera_mode=4)), patch('rpcs3_memory.referenced_player_transform',side_effect=[0x60000090,RuntimeError('player entity generation changed')]), patch('rpcs3_memory.actor_snapshot',side_effect=RuntimeError("transform does not match the local player's root")):
            with self.assertRaisesRegex(RuntimeError,'generation changed') as caught:player_snapshot(client,123)
            self.assertNotIsInstance(caught.exception,AssistReadRace)


class Clock:
    def __init__(self):self.now=0
    def read(self):return self.now
    def sleep(self,seconds):self.now+=seconds


class CombinedTests(unittest.TestCase):
    def run_assist(self, *, limits=None, damage=None, observations=None, guard_error=None, write_error=None):
        self.clock=Clock()
        self.state=dict(uuid=UUID,pid=7,owner=123,component=0x60300000,
                        limits=limits or [65,65,85,85])
        self.probe=Mock()
        self.probe.read.side_effect=observations
        self.probe.read.return_value=self.state
        self.probe.guard.side_effect=guard_error
        self.probe.guard.return_value=self.state
        self.client=Mock()
        memory={self.state['component']+o:word(v) for o,v in zip(OFFSETS,self.state['limits'])}
        memory.update({self.state['component']+0x4d0:4,self.state['component']+0x4d4:0x80802c31})
        memory.update({self.state['component']+o:word(v) for o,v in zip((0x4e0,0x4ec,0x508,0x514),damage or [0,0,.1,.1])})
        self.client.read_many.side_effect=lambda ops:[memory[a] for _,a in ops]
        self.client.write_many.side_effect=write_error or (lambda ops:memory.update({a:w for _,a,w in ops}))
        with tempfile.TemporaryDirectory() as d, patch('rpcs3_vitality_assist.inspect',return_value=self.state), patch('rpcs3_assist_probe.OwnedComponentProbe',return_value=self.probe), patch('rpcs3_vitality_assist.time.monotonic',side_effect=self.clock.read), patch('rpcs3_vitality_assist.time.sleep',side_effect=self.clock.sleep):
            path=Path(d)/'receipt.jsonl'
            try:combined_assistance(self.client,.5,path)
            finally:self.rows=[json.loads(line) for line in path.read_text().splitlines()]

    def test_combines_fixed_limits_and_damage_with_observation_receipts(self):
        self.run_assist()
        writes=self.client.write_many.call_args_list[0].args[0]
        self.assertEqual([a-self.state['component'] for _,a,_ in writes],[*OFFSETS,0x4e0,0x4ec,0x508,0x514])
        self.assertEqual([w for _,_,w in writes[:4]],[word(v) for v in (6500,6500,8500,8500)])
        observed=[r for r in self.rows if r['status']=='observed']
        self.assertEqual(len(observed),3)
        self.assertIn('inspection_seconds',observed[0])
        self.assertEqual(observed[0]['limits'],[65,65,85,85])

    def test_already_scaled_no_compounding_or_unnecessary_write(self):
        self.run_assist(limits=[6500,6500,8500,8500],damage=[0]*4)
        self.client.write_many.assert_not_called()

    def test_following_camera_skips_until_deadline_without_writes(self):
        self.run_assist(observations=[AssistSuspended('camera0')]*3)
        self.client.write_many.assert_not_called()
        self.assertEqual([r['status'] for r in self.rows],['started']+['suspended']*3)
        self.assertGreaterEqual(self.clock.now,.5)

    def test_prewrite_cache_suspension_expires_without_writes(self):
        self.run_assist(guard_error=AssistSuspended('player reference caches disagree'))
        self.client.write_many.assert_not_called()
        self.assertEqual(len([r for r in self.rows if r['status']=='suspended']),3)
        self.assertGreaterEqual(self.clock.now,.5)

    def test_invalid_guard_is_not_treated_as_transient(self):
        with self.assertRaisesRegex(RuntimeError,'owner changed'):
            self.run_assist(observations=[RuntimeError('owner changed')])
        self.client.write_many.assert_not_called()
        self.assertEqual(self.rows[-1]['status'],'failed')

    def test_unknown_limits_fail_without_write(self):
        with self.assertRaisesRegex(RuntimeError,'nonbaseline'):
            self.run_assist(limits=[650000,650000,850000,850000])
        self.client.write_many.assert_not_called()

    def test_failed_write_is_never_retried(self):
        with self.assertRaisesRegex(RuntimeError,'write failed'):
            self.run_assist(write_error=RuntimeError('write failed'))
        self.assertEqual(self.client.write_many.call_count,1)
        self.assertEqual(self.rows[-1]['status'],'failed')

    def test_suspension_from_write_cannot_repeat_batch(self):
        with self.assertRaisesRegex(RuntimeError,'during write'):
            self.run_assist(write_error=AssistSuspended('disagreement after write entered'))
        self.assertEqual(self.client.write_many.call_count,1)
        self.assertEqual(self.rows[-1]['status'],'failed')

    def test_bad_damage_no_write_and_no_postwrite_retry(self):
        with self.assertRaisesRegex(RuntimeError,'damage fraction'):
            self.run_assist(damage=[float('nan'),0,0,0])
        self.client.write_many.assert_not_called()
        with self.assertRaisesRegex(RuntimeError,'during write'):
            self.run_assist(guard_error=[dict(limits=[65,65,85,85]),AssistSuspended('camera0')])
        self.assertEqual(self.client.write_many.call_count,1)
        self.assertEqual(self.rows[-1]['status'],'failed')


if __name__=='__main__':unittest.main()
