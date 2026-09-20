from pathlib import Path
import contextlib
import copy
import io
import json
import sqlite3
import subprocess
import tempfile
from types import SimpleNamespace
import sys
import unittest
from unittest.mock import Mock, patch

sys.path.insert(0,str(Path(__file__).resolve().parents[1]))
from rpcs3_assist_probe import AssistReadRace
from rpcs3_refinery_combat import Backend, Guard, Stop, UUID, supervise, READ_STATE, single_hop_route


def sample(stage='1a',kills=0,deaths=0):
    return dict(pid=7,start=99,uuid=UUID,owner=123,camera=4,revision=1,
        snapshot=dict(instance_id='strike',activity='devils-lair',owner='account/character',
            state=dict(scene='refinery',sceneEpoch=1,phase='reach_blast' if stage=='complete' else 'refinery_wave_'+stage[0],
                stage=stage,stats=dict(kills=kills,deaths=deaths))))


class GuardTests(unittest.TestCase):
    def test_same_instance_lifetime_and_deaths_fail_closed(self):
        changes=[('pid',8),('start',100),('uuid','wrong'),('owner',124),('camera',5)]
        for field,value in changes:
            g=Guard('strike',7,123);g.check(sample());s=sample();s[field]=value
            with self.subTest(field=field),self.assertRaises(Stop):g.check(s)
        for field,value in [('instance_id','different'),('activity','warmind'),('owner','new')]:
            g=Guard('strike',7,123);g.check(sample());s=sample();s['snapshot'][field]=value
            with self.assertRaises(Stop):g.check(s)
        for field,value in [('sceneEpoch',2),('scene','blast'),('interrupted',True),('phase','barrier')]:
            g=Guard('strike',7,123);g.check(sample());s=sample();s['snapshot']['state'][field]=value
            with self.assertRaises(Stop):g.check(s)
        g=Guard('strike',7,123);g.check(sample())
        with self.assertRaisesRegex(Stop,'death'):g.check(sample(deaths=1))

    def test_camera_zero_cannot_bind_but_can_suspend_owner_reads(self):
        g=Guard('strike',7,123);s=sample();s.update(camera=0,owner=None)
        with self.assertRaises(Stop):g.check(s)
        g.check(sample());self.assertEqual(g.check(s),('1a',0))
        s.update(camera=4,owner=124)
        with self.assertRaises(Stop):g.check(s)

    def test_regression_unknown_stage_and_null_stats(self):
        g=Guard('strike',7,123);s=sample();s['snapshot']['state']['stats']=None
        self.assertEqual(g.check(s),('1a',0))
        g.check(sample('3b',20))
        for s in [sample('1a',20),sample('3b',19),sample('4z',20)]:
            with self.assertRaises(Stop):g.check(s)
        self.assertEqual(g.check(sample('complete',20)),('complete',20))


class Clock:
    def __init__(self):self.now=0
    def read(self):return self.now
    def sleep(self,n):self.now+=n


class SupervisorTests(unittest.TestCase):
    def run_supervisor(self, rows, children, **kwargs):
        self.backend=Mock();self.backend.observe.side_effect=rows
        self.backend.start.side_effect=children
        self.clock=Clock()
        return supervise(self.backend,[{'id':'measured-a'},{'id':'measured-b'}],Guard('strike',7,123),clock=self.clock.read,sleep=self.clock.sleep,**kwargs)

    def test_sweep_stops_for_aim_fallback_without_repeating(self):
        child=Mock();child.poll.return_value=0
        with self.assertRaisesRegex(Stop,'sweep made no progress'):
            self.run_supervisor([sample()]*3,[child,child])
        self.assertEqual(self.backend.start.call_count,2)
        self.backend.cancel.assert_not_called()

    def test_death_or_disconnect_cancels_once_never_replays(self):
        child=Mock();child.poll.return_value=None
        for bad in [sample(deaths=1),Stop('activity disconnected')]:
            with self.assertRaises(Stop):self.run_supervisor([sample(),bad],[child])
            self.backend.cancel.assert_called_once_with(child)
            self.assertEqual(self.backend.start.call_count,1)

    def test_hard_hop_timeout_cancels_and_no_further_hop(self):
        child=Mock();child.poll.return_value=None
        with self.assertRaisesRegex(Stop,'timeout'):
            self.run_supervisor([sample()]*20,[child],hop_timeout=1)
        self.backend.cancel.assert_called_once_with(child)

    def test_stage_completion_stops_running_combat_not_mission_claim(self):
        child=Mock();child.poll.return_value=None
        result=self.run_supervisor([sample('3e',80),sample('complete',82)],[child])
        self.assertEqual(result['status'],'refinery_cleared')
        self.assertFalse(result['mission_completion_verified'])
        self.backend.cancel.assert_called_once_with(child)

    def test_helper_failure_cannot_be_treated_as_progress(self):
        child=Mock();child.poll.return_value=1
        self.backend=Mock();self.backend.observe.return_value=sample()
        self.backend.start.return_value=child;self.backend.finish.side_effect=Stop('guarded hop failed')
        with self.assertRaisesRegex(Stop,'guarded hop failed'):
            supervise(self.backend,[{'id':'known'}],Guard('strike',7,123))
        self.assertEqual(self.backend.start.call_count,1)

    def test_temporary_hop_preserves_view_and_measured_coordinates(self):
        actions=[dict(kind='press',control='super',x=0,y=0,seconds=.3),
                 dict(kind='wait',control='none',x=0,y=0,seconds=3)]*2
        hop=dict(id='known',position=[1,2,3],angles=[1,0],prealign_view=True,actions=actions)
        route=dict(hops=[hop],selector_hex='owned')
        original=copy.deepcopy(route)
        selected=single_hop_route(route,hop)
        self.assertTrue(selected['hops'][0]['preserve_view'])
        self.assertNotIn('prealign_view',selected['hops'][0])
        self.assertEqual(selected['hops'][0]['position'],hop['position'])
        self.assertTrue(hop['prealign_view'])
        self.assertEqual(route,original)
        actual=selected['hops'][0]['actions']
        self.assertEqual(len(actual),4)
        self.assertEqual(actual[0],dict(kind='press',control='square',x=0,y=0,seconds=.3))
        self.assertEqual(actual[2],dict(kind='press',control='super',x=0,y=-1,seconds=.3))
        self.assertEqual(actual[1],actions[1])
        self.assertEqual(actual[3],actions[3])
        from rpcs3_visual_drive import validate
        validate(dict(status='continue',actions=actual),press_limit=8,allow_face=True)

    def test_unexpected_combat_template_cannot_silently_change_inputs(self):
        for actions in [[],[dict(kind='press',control='square')],
                        [dict(kind='wait',control='none')]*4]:
            hop=dict(id='known',actions=actions)
            before=copy.deepcopy(hop)
            with self.assertRaisesRegex(Stop,'combat template'):
                single_hop_route(dict(hops=[hop]),hop)
            self.assertEqual(hop,before)

    def test_east_step_retains_measured_stick_with_reload_and_one_super(self):
        actions=[dict(kind='stick',control='left',x=0,y=-1,seconds=1),
                 dict(kind='press',control='super',x=0,y=0,seconds=.3),
                 dict(kind='wait',control='none',x=0,y=0,seconds=3)]
        hop=dict(id='east-step',actions=actions)
        before=copy.deepcopy(hop)
        result=single_hop_route(dict(hops=[hop]),hop)['hops'][0]['actions']
        self.assertEqual(len(result),4)
        self.assertEqual(result[0]['control'],'square')
        self.assertEqual(result[1],actions[0])
        self.assertEqual(result[2],dict(kind='press',control='super',x=0,y=-1,seconds=.3))
        self.assertEqual(result[3],actions[2])
        self.assertEqual(hop,before)

    def test_north_spawn_stationary_hold_does_not_extend_new_forward_motion(self):
        actions=[dict(kind='press',control='super',x=0,y=0,seconds=.8),
                 dict(kind='wait',control='none',x=0,y=0,seconds=4)]*2
        hop=dict(id='north-spawn',actions=actions)
        before=copy.deepcopy(hop)
        result=single_hop_route(dict(hops=[hop]),hop)['hops'][0]['actions']
        self.assertEqual(result[2]['seconds'],.3)
        self.assertEqual(result[1]['seconds'],4)
        self.assertEqual(result[3]['seconds'],4)
        self.assertEqual(hop,before)

    def test_in_place_fallback_is_bounded_real_casts_then_stop(self):
        child=Mock();child.poll.return_value=0
        with self.assertRaisesRegex(Stop,'sweep made no progress'):
            self.run_supervisor([sample()]*6,[child,child],in_place_fallback=True)
        self.assertEqual(self.backend.cast.call_count,2)
        self.assertEqual(self.backend.start.call_count,2)

    def test_death_during_in_place_fallback_prevents_second_cast(self):
        child=Mock();child.poll.return_value=0
        with self.assertRaisesRegex(Stop,'death'):
            self.run_supervisor([sample(),sample(),sample(),sample(),sample(deaths=1)],[child,child],in_place_fallback=True)
        self.backend.cast.assert_called_once()

    def test_actual_remote_read_script_selects_exact_instance_readonly(self):
        client=Mock();client.query_string.return_value=UUID;client.status.return_value={'status':'running'}
        modules={
            'rpcs3_assist_probe':SimpleNamespace(AssistReadRace=AssistReadRace,process_identity=lambda:(7,99),camera_mode=lambda c:4,player_snapshot=lambda c,o:({},o)),
            'rpcs3ctl':SimpleNamespace(PineClient=lambda port:client),
            'rpcs3_transition_state':SimpleNamespace(verify_peer=lambda port,pid:None),
        }
        with tempfile.TemporaryDirectory() as d:
            path=Path(d)/'db.sqlite'
            with contextlib.closing(sqlite3.connect(path)) as db, db:
                db.execute('CREATE TABLE game_instances(id TEXT,revision INTEGER,state_json TEXT)')
                db.execute('INSERT INTO game_instances VALUES(?,?,?)',('strike',1,json.dumps(sample()['snapshot'])))
                db.execute('INSERT INTO game_instances VALUES(?,?,?)',('other',2,'{}'))
            out=io.StringIO();namespace={}
            with patch.dict(sys.modules,modules),patch.object(sys,'argv',['probe',str(path),'strike',d,'7','123']),contextlib.redirect_stdout(out):
                exec(READ_STATE,namespace)
            self.assertEqual(json.loads(out.getvalue())['snapshot']['instance_id'],'strike')
            with self.assertRaises(sqlite3.ProgrammingError):
                namespace['db'].execute('DELETE FROM game_instances')  # closed after read
            with contextlib.closing(sqlite3.connect(path.absolute().as_uri()+'?mode=ro',uri=True)) as readonly:
                with self.assertRaises(sqlite3.OperationalError):readonly.execute('DELETE FROM game_instances')
            with contextlib.closing(sqlite3.connect(path)) as db, db:self.assertEqual(db.execute('SELECT count(*) FROM game_instances').fetchone()[0],2)

    def test_readonly_query_contract_uses_bound_instance(self):
        self.assertIn("?mode=ro",READ_STATE)
        self.assertIn('PRAGMA query_only=ON',READ_STATE)
        self.assertIn('WHERE id=?',(READ_STATE))
        self.assertNotIn('write',READ_STATE)


class ObservationRetryTests(unittest.TestCase):
    def setUp(self):
        self.temp=tempfile.TemporaryDirectory()
        self.addCleanup(self.temp.cleanup)
        self.path=Path(self.temp.name)/'db.sqlite'
        with contextlib.closing(sqlite3.connect(self.path)) as db, db:
            db.execute('CREATE TABLE game_instances(id TEXT,revision INTEGER,state_json TEXT)')
            db.execute('INSERT INTO game_instances VALUES(?,?,?)',('strike',1,json.dumps(sample()['snapshot'])))
        self.client=Mock()
        self.client.query_string.return_value=UUID
        self.client.status.return_value={'status':'running'}
        self.identity=Mock(return_value=(7,99))
        self.player=Mock(return_value=({},123))
        self.peer=Mock()
        self.modules={
            'rpcs3_assist_probe':SimpleNamespace(AssistReadRace=AssistReadRace,process_identity=self.identity,camera_mode=lambda c:4,player_snapshot=self.player),
            'rpcs3ctl':SimpleNamespace(PineClient=lambda port:self.client),
            'rpcs3_transition_state':SimpleNamespace(verify_peer=self.peer),
        }

    def run_read(self):
        out=io.StringIO()
        with patch.dict(sys.modules,self.modules),patch.object(sys,'argv',['probe',str(self.path),'strike',self.temp.name,'7','123']),contextlib.redirect_stdout(out),patch('time.sleep') as sleep:
            self.sleep=sleep
            exec(READ_STATE,{})
        return json.loads(out.getvalue())

    def test_same_owner_read_race_repeats_only_guarded_observation(self):
        self.player.side_effect=[AssistReadRace('same-owner relocation'),({},123)]
        result=self.run_read()
        self.assertEqual(result['read_attempts'],2)
        self.assertEqual(result['owner'],123)
        self.assertEqual(self.player.call_count,2)
        self.player.assert_called_with(self.client,123)
        self.sleep.assert_called_once_with(.05)
        self.assertEqual(self.identity.call_count,4)
        self.assertEqual(self.peer.call_count,4)
        self.assertEqual(self.client.query_string.call_count,4)

    def test_retry_exhaustion_is_four_reads_not_infinite(self):
        self.player.side_effect=AssistReadRace('persistent torn snapshot')
        with self.assertRaisesRegex(AssistReadRace,'persistent'):self.run_read()
        self.assertEqual(self.player.call_count,4)
        self.assertEqual(self.sleep.call_count,3)

    def test_unclassified_schema_owner_camera_errors_never_retry(self):
        for message in ['player lifetime changed','component ownership/schema changed','player entity references do not agree','unsupported player camera/lifetime']:
            self.player.reset_mock()
            self.player.side_effect=RuntimeError(message)
            with self.subTest(message=message),self.assertRaisesRegex(RuntimeError,message):self.run_read()
            self.assertEqual(self.player.call_count,1)
            self.sleep.assert_not_called()

    def test_process_uuid_or_scene_lifetime_change_aborts_retry(self):
        for field,value in [('pid',8),('start',100),('uuid','other'),('sceneEpoch',2),('deaths',1),('owner','other'),('revision',0),('interrupted',True)]:
            with self.subTest(field=field):
                self.setUp()
                def fail_once(*args):
                    if field in ('pid','start'):
                        self.identity.return_value=(value,99) if field=='pid' else (7,value)
                    elif field=='uuid':self.client.query_string.return_value=value
                    else:
                        snapshot=sample()['snapshot'];revision=1
                        if field=='owner':snapshot['owner']=value
                        elif field=='revision':revision=value
                        elif field=='deaths':snapshot['state']['stats']['deaths']=value
                        else:snapshot['state'][field]=value
                        with contextlib.closing(sqlite3.connect(self.path)) as db, db:
                            db.execute('UPDATE game_instances SET revision=?,state_json=? WHERE id=?',(revision,json.dumps(snapshot),'strike'))
                    raise AssistReadRace('same-owner relocation')
                self.player.side_effect=fail_once
                with self.assertRaisesRegex(RuntimeError,'changed'):self.run_read()
                self.assertEqual(self.player.call_count,1)

    def test_backend_preserves_stderr_and_does_not_retry_remote_failure(self):
        backend=Backend.__new__(Backend)
        backend.args=SimpleNamespace(trace=Path('trace'),db='db',instance='strike',control='/run/tools/rpcs3ctl.py',pid=7,player_owner=123)
        backend.launch=backend.connection=None
        backend.remote=Mock();backend.journal=Mock()
        backend.remote.command.side_effect=subprocess.CalledProcessError(1,['private-command'],stderr=b'RuntimeError: player lifetime changed\n')
        now=__import__('time').time()
        module=SimpleNamespace(latest_selection=lambda p:('08d0e0f7df0f1087ba8ba80f',1),primary_activity_connection=lambda s,l:2,analyze=lambda p:{'sessions':{2:{'last_client':now,'events':[]}}})
        with patch.dict(sys.modules,{'rpcs3_mission_route':module}),self.assertRaisesRegex(Stop,'player lifetime changed'):
            backend.observe()
        backend.remote.command.assert_called_once()
        backend.remote.action.assert_not_called()
        self.assertEqual(backend.journal.call_args.args[0]['stderr'],'RuntimeError: player lifetime changed\n')

    def test_disconnect_still_stops_before_read_retry(self):
        backend=Backend.__new__(Backend)
        backend.args=SimpleNamespace(trace=Path('trace'))
        backend.launch=backend.connection=None;backend.remote=Mock()
        module=SimpleNamespace(latest_selection=lambda p:('08d0e0f7df0f1087ba8ba80f',1),primary_activity_connection=lambda s,l:2,analyze=lambda p:{'sessions':{2:{'last_client':0,'events':[]}}})
        with patch.dict(sys.modules,{'rpcs3_mission_route':module}),self.assertRaisesRegex(Stop,'disconnected'):
            backend.observe()
        backend.remote.command.assert_not_called()


if __name__=='__main__':unittest.main()
