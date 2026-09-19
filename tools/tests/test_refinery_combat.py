from pathlib import Path
import contextlib
import io
import json
import sqlite3
import tempfile
from types import SimpleNamespace
import sys
import unittest
from unittest.mock import Mock, patch

sys.path.insert(0,str(Path(__file__).resolve().parents[1]))
from rpcs3_refinery_combat import Guard, Stop, UUID, supervise, READ_STATE, single_hop_route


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
        hop=dict(id='known',position=[1,2,3],angles=[1,0],prealign_view=True,actions=[])
        route=dict(hops=[hop],selector_hex='owned')
        selected=single_hop_route(route,hop)
        self.assertTrue(selected['hops'][0]['preserve_view'])
        self.assertNotIn('prealign_view',selected['hops'][0])
        self.assertEqual(selected['hops'][0]['position'],hop['position'])
        self.assertTrue(hop['prealign_view'])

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
            'rpcs3_assist_probe':SimpleNamespace(process_identity=lambda:(7,99),camera_mode=lambda c:4,player_snapshot=lambda c,o:({},o)),
            'rpcs3ctl':SimpleNamespace(PineClient=lambda port:client),
            'rpcs3_transition_state':SimpleNamespace(verify_peer=lambda port,pid:None),
        }
        with tempfile.TemporaryDirectory() as d:
            path=Path(d)/'db.sqlite'
            with sqlite3.connect(path) as db:
                db.execute('CREATE TABLE game_instances(id TEXT,revision INTEGER,state_json TEXT)')
                db.execute('INSERT INTO game_instances VALUES(?,?,?)',('strike',1,json.dumps(sample()['snapshot'])))
                db.execute('INSERT INTO game_instances VALUES(?,?,?)',('other',2,'{}'))
            out=io.StringIO();namespace={}
            with patch.dict(sys.modules,modules),patch.object(sys,'argv',['probe',str(path),'strike',d,'7','123']),contextlib.redirect_stdout(out):
                exec(READ_STATE,namespace)
            self.assertEqual(json.loads(out.getvalue())['snapshot']['instance_id'],'strike')
            with self.assertRaises(sqlite3.OperationalError):
                namespace['db'].execute('DELETE FROM game_instances')
            with sqlite3.connect(path) as db:self.assertEqual(db.execute('SELECT count(*) FROM game_instances').fetchone()[0],2)

    def test_readonly_query_contract_uses_bound_instance(self):
        self.assertIn("?mode=ro",READ_STATE)
        self.assertIn('PRAGMA query_only=ON',READ_STATE)
        self.assertIn('WHERE id=?',(READ_STATE))
        self.assertNotIn('write',READ_STATE)


if __name__=='__main__':unittest.main()
