"""Offline tests: no emulator, subprocess, controller or guest writes."""
import contextlib
import copy
import gzip
import io
import json
from pathlib import Path
import subprocess
import sys
from types import SimpleNamespace
import unittest
from unittest.mock import Mock, patch

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from rpcs3_refinery_combat import (Backend, GATE_NAMES, Guard, READ_HINTS, SQUAD_KEY,
    Stop, UUID, gate_indices, hint_positions, rank_hops, squad_bindings, supervise)
from test_refinery_combat import Clock, sample


def packet(positions=((30,-135,7),(27,-132,7)), index=24):
    return dict(pid=7,start=99,uuid=UUID,owner=123,squads=[dict(key=SQUAD_KEY,
        variant=1,index=index,targets=[dict(owner=200+i,position=list(p),alive=None)
        for i,p in enumerate(positions)],unresolved=[])])


HOPS = [dict(id='far',position=[70,-150,7]),
        dict(id='console',position=[32,-136,6.83]),
        dict(id='wrong-height',position=[30,-135,25])]


class RankingTests(unittest.TestCase):
    def test_remaining_console_cluster_selects_only_measured_pose(self):
        saved=copy.deepcopy(HOPS)
        positions=hint_positions(packet(),sample(),[24],.2)
        ranked=rank_hops(HOPS,positions)
        self.assertIs(ranked[0],HOPS[1])
        self.assertEqual(HOPS,saved)
        self.assertNotIn(ranked[0]['position'],positions)
        self.assertEqual(rank_hops(HOPS,[]),[])

    def test_cluster_coverage_and_height_count_without_life_claim(self):
        hops=[dict(id='single',position=[0,0,0]),dict(id='cluster',position=[40,0,0])]
        self.assertEqual(rank_hops(hops,[[0,0,0],[40,0,0],[41,0,0]])[0]['id'],'cluster')
        self.assertEqual(rank_hops(HOPS,[[30,-135,7]])[0]['id'],'console')
        self.assertEqual(rank_hops(HOPS,[[30,-135,25]])[0]['id'],'wrong-height')

    def test_no_progress_rotates_before_retrying_a_measured_hop(self):
        self.assertNotEqual(rank_hops(HOPS,[[30,-135,7]],{'console'})[0]['id'],'console')

    def test_east_cluster_then_single_central_hint(self):
        # Measured player poses; representative positions within V's observed
        # cluster bounds, not a claimed exact live enemy snapshot.
        hops=[dict(id='central-floor',position=[38.08268,-127.28967,4.687]),
              dict(id='east-floor',position=[52.71157,-128.82581,4.29158]),
              dict(id='console',position=[32.00394,-136.00287,6.83452])]
        cluster=[[48,-128,5],[52,-125,6],[55,-130,6],[49,-129,6],
                 [54,-127,6],[53,-130,7],[51,-124,5],[39.84,-128.18,5.5]]
        self.assertEqual(rank_hops(hops,cluster)[0]['id'],'east-floor')
        self.assertEqual(rank_hops(hops,cluster[-1:])[0]['id'],'central-floor')

    def test_missing_partial_stale_foreign_or_nonfinite_hints_fall_back(self):
        for mutate in [lambda p:p.update(pid=8),lambda p:p.update(start=100),
                       lambda p:p.update(uuid='other'),lambda p:p.update(owner=124),
                       lambda p:p['squads'][0].update(index=25),
                       lambda p:p['squads'][0].update(key='foreign'),
                       lambda p:p['squads'][0].update(variant=2),
                       lambda p:p['squads'][0].update(unresolved=[{'member':2}]),
                       lambda p:p['squads'][0]['targets'][0].update(position=[float('nan'),0,0])]:
            p=packet();mutate(p)
            self.assertEqual(hint_positions(p,sample(),[24],.2),[])
        self.assertEqual(hint_positions(packet(),sample(),[24,25],.2),[])
        self.assertEqual(hint_positions(packet(),sample(),[24],15.1),[])
        s=sample();s.update(camera=0,owner=None)
        self.assertEqual(hint_positions(packet(),s,[24],.2),[])

    def test_catalog_resolves_exact_names_and_3e_gate(self):
        root=Path(__file__).resolve().parents[2]
        with gzip.open(root/'v2/internal/bap/content/devils-lair_sensor_catalog.json.gz', 'rt', encoding='utf-8') as f:
            catalog=json.load(f)
        bindings=squad_bindings(catalog)
        self.assertEqual(gate_indices({'stage':'1a'},bindings),[24,25])
        self.assertEqual(gate_indices({'stage':'3b'},bindings),[48,49])
        self.assertEqual(gate_indices({'stage':'3e'},bindings),[44])
        self.assertEqual(gate_indices({'stage':'1a','squads':{'sq_objective_fallen01a':{'cleared':True}}},bindings),[25])
        scene=next(s for s in catalog['scenario']['scenes'] if s['state_hash']=='aa58dac2')
        entry=next(s for s in scene['sensors'] if s['name']=='sq_objective_fallen03c')
        entry['key']='foreign'
        with self.assertRaises(Stop):squad_bindings(catalog)

    def test_gate_names_match_current_script_contract(self):
        # Keep local policy names synchronized without accepting server-provided indices.
        script=(Path(__file__).resolve().parents[2]/'v2/internal/game/scripts/devils_lair.js').read_text()
        import re
        for stage,names in GATE_NAMES.items():
            line=next(line for line in script.splitlines() if f'"{stage}": {{wave:' in line)
            field='gate' if 'gate:[' in line else 'groups'
            actual=re.search(field+r':\[([^]]+)\]',line).group(1)
            self.assertEqual(re.findall(r'"sq_objective_([^"]+)"',actual),list(names))


class SuperviseHintTests(unittest.TestCase):
    def run_hints(self, hints, samples=None):
        self.backend=Mock();self.backend.observe.side_effect=samples or [sample()]*4
        child=Mock();child.poll.return_value=0
        self.backend.start.return_value=child
        self.backend.hints.side_effect=hints
        c=Clock()
        return supervise(self.backend,HOPS,Guard('strike',7,123),squad_hints=True,
                         clock=c.read,sleep=c.sleep)

    def test_opt_in_ranks_rotates_and_still_stops_on_no_progress(self):
        with self.assertRaisesRegex(Stop,'sweep made no progress'):
            self.run_hints([(sample(),[[30,-135,7]])]*3)
        chosen=[call.args[0]['id'] for call in self.backend.start.call_args_list]
        self.assertEqual(chosen[0],'console')
        self.assertEqual(len(set(chosen)),3)
        self.backend.cancel.assert_not_called()

    def test_unresolved_uses_original_sequence(self):
        with self.assertRaisesRegex(Stop,'sweep made no progress'):
            self.run_hints([(sample(),[])]*3)
        self.assertEqual([c.args[0]['id'] for c in self.backend.start.call_args_list],
                         [h['id'] for h in HOPS])

    def test_death_epoch_owner_change_after_hint_prevents_all_inputs(self):
        for field in ('death','epoch','owner','process'):
            bad=sample()
            if field=='death':bad['snapshot']['state']['stats']['deaths']=1
            if field=='epoch':bad['snapshot']['state']['sceneEpoch']=2
            if field=='owner':bad['owner']=124
            if field=='process':bad['start']=100
            with self.subTest(field=field),self.assertRaises(Stop):
                self.run_hints([(bad,[[30,-135,7]])])
            self.backend.start.assert_not_called()
            self.backend.cast.assert_not_called()

    def test_progress_during_hint_discards_old_stage_selection(self):
        new=sample('1b',10)
        with self.assertRaisesRegex(Stop,'sweep made no progress'):
            self.run_hints([(new,[[30,-135,7]])]+[(new,[])]*3,[sample()]+[new]*4)
        self.assertEqual(self.backend.start.call_count,3)
        self.assertEqual(self.backend.start.call_args_list[0].args[0]['id'],'far')


class RemoteHintTests(unittest.TestCase):
    def setUp(self):
        self.client=Mock();self.client.query_string.return_value=UUID
        self.client.status.return_value={'status':'running'};self.client.read.return_value=2
        self.identity=Mock(return_value=(7,99));self.player=Mock(return_value=({},123))
        self.reader=Mock(return_value=packet()['squads'][0])
        self.modules={
            'rpcs3_assist_probe':SimpleNamespace(process_identity=self.identity,camera_mode=lambda c:4,player_snapshot=self.player),
            'rpcs3ctl':SimpleNamespace(PineClient=lambda p:self.client),
            'rpcs3_transition_state':SimpleNamespace(verify_peer=Mock()),
            'rpcs3_sensor_catalog':SimpleNamespace(catalog=lambda c:dict(activity_registry=2,sensors=[dict(key=SQUAD_KEY,variant=1,index=24)])),
            'rpcs3_squad_targets':SimpleNamespace(read_squad=self.reader),
        }

    def read(self):
        identity={k:sample()[k] for k in ('pid','start','uuid','owner')}
        out=io.StringIO()
        with patch.dict(sys.modules,self.modules),patch.object(sys,'argv',['hints','tools',json.dumps(identity),'[24]']),contextlib.redirect_stdout(out):
            exec(READ_HINTS,{})
        return json.loads(out.getvalue())

    def test_script_checks_identity_before_and_after_read(self):
        self.assertEqual(self.read()['squads'][0]['index'],24)
        self.assertEqual(self.player.call_count,2)
        self.player.assert_called_with(self.client,123)
        self.assertEqual(self.identity.call_count,2)
        self.reader.assert_called_once()
        self.client.write.assert_not_called()

    def test_identity_change_after_catalog_is_rejected(self):
        self.identity.side_effect=[(7,99),(7,100)]
        with self.assertRaisesRegex(RuntimeError,'process changed'):self.read()

    def test_player_owner_change_after_read_is_rejected(self):
        self.player.side_effect=[({},123),({},124)]
        with self.assertRaisesRegex(RuntimeError,'player lifetime changed'):self.read()

    def test_unsupported_camera_does_not_scan_members(self):
        self.modules['rpcs3_assist_probe'].camera_mode=lambda c:0
        with self.assertRaisesRegex(RuntimeError,'first-person'):self.read()
        self.reader.assert_not_called()

    def test_member_relocation_is_unavailable_but_player_rechecked(self):
        self.reader.side_effect=RuntimeError('stale actor handle')
        result=self.read()
        self.assertEqual(result['squads'],[])
        self.assertIn('stale actor',result['unavailable'][0]['reason'])
        self.assertEqual(self.player.call_count,2)

    def test_backend_hint_failure_still_rechecks_connection_before_fallback(self):
        backend=Backend.__new__(Backend);backend.args=SimpleNamespace(control='/run/tools/rpcs3ctl.py')
        backend.bindings={'sq_objective_fallen01a':24,'sq_objective_fallen01b':25}
        backend.remote=Mock();backend.journal=Mock();backend.observe=Mock(side_effect=Stop('activity disconnected'))
        backend.remote.command.side_effect=subprocess.CalledProcessError(1,['read'],stderr='stale component')
        with self.assertRaisesRegex(Stop,'disconnected'):backend.hints(sample())
        backend.observe.assert_called_once()
        backend.remote.action.assert_not_called()


if __name__=='__main__':unittest.main()
