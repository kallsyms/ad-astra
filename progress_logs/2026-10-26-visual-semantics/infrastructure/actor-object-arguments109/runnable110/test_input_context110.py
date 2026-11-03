import importlib.util
import json
from pathlib import Path
import sys
import tempfile
import types
import unittest
from unittest.mock import patch

import input_context110 as program
import read_channels110 as door

clock_path=next((parent/'tools/rpcs3_inactivity_probe.py' for parent in Path(__file__).resolve().parents
                 if (parent/'tools/rpcs3_inactivity_probe.py').is_file()),Path('/run/tools/rpcs3_inactivity_probe.py'))
spec=importlib.util.spec_from_file_location('native_clocks110',clock_path)
# Actual native clock comparison is reused, not reimplemented in this test.
clocks=importlib.util.module_from_spec(spec);spec.loader.exec_module(clocks)


class MainControls(unittest.TestCase):
    def run_main(self,root,action,*,stale_digital=False,foreign_after_input=False,empty=0,foreign_body=False):
        state=dict(pads=[],clear=0,x=0,now=0,empty=empty,foreign_body=foreign_body)
        life=dict(process=(21,900),uuid=door.UUID,owner=7)
        def identity():return (22,900) if foreign_after_input and state['pads'] else (21,900)
        class Client:
            def status(self):return dict(status='running')
            def read_many(self,values):return [door.CODE[address] for kind,address in values]
            def read(self,kind,address):return 0x62000000 if address==0x1abc8ac else 8
            def d1_pad_set(self,**values):
                state['pads'].append(values)
                if values.get('lx',128)!=128:state['x']=.25
            def d1_pad_clear(self):state['clear']+=1
        def lifetime(client,expected=None):
            if identity()!=life['process']:raise RuntimeError('game process identity changed')
            return life.copy(),0x61000090
        def actor(client,address):return dict(address=address,uuid=door.UUID,position=[-256.062347+state['x'],-505.357178,310.121887],camera=dict(camera_mode=4))
        def discover(client,before):
            if state['foreign_body']:raise RuntimeError('physics component belongs to another entity')
            if state['empty']:
                state['empty']-=1
                raise RuntimeError('expected one live player physics body, found component targets: {}')
            return 0x61200000
        def feedback(client,process_identity,**kwargs):
            value={key:0 for key in ('process','uuid','selected_user','user_root','controller','config_root','stage','effective_substate','stage_minimum_ms','inactivity_threshold_ms','clock_ready','clock_source')}
            value.update(clock_ms=1000+len(state['pads']),digital_ms=1000+(0 if stale_digital else len(state['pads'])),analog_ms=1000+len(state['pads']),combined_ms=1000+len(state['pads']))
            return value
        modules={
            'rpcs3ctl':types.SimpleNamespace(PineClient=lambda *a:Client(),pad_button_mask=lambda names:32),
            'rpcs3_assist_probe':types.SimpleNamespace(process_identity=identity),
            'rpcs3_transition_state':types.SimpleNamespace(verify_peer=lambda *args:None),
            'rpcs3_memory':types.SimpleNamespace(relocation_lifetime=lifetime,actor_snapshot=actor,discover_physics_component=discover,physics_snapshot=lambda *args:dict(owner=7)),
            'rpcs3_inactivity_probe':types.SimpleNamespace(inspect=feedback,changes=clocks.changes),
        }
        before=root/'expected.json';before.write_text(json.dumps(dict(lifetime=life)))
        argv=['input_context110.py',action,'--output',str(root/'output.json'),'--expected',str(before),'--lease',str(root/'controller.lock')]
        def sleep(seconds):state['now']+=seconds
        with patch.dict(sys.modules,modules),patch.object(sys,'argv',argv),patch.object(program.time,'sleep',sleep),patch.object(program.time,'monotonic',lambda:state['now']):
            try:program.main()
            finally:self.state=state
        return json.loads((root/'output.json').read_text())

    def test_context_actual_main_has_zero_inputs(self):
        with tempfile.TemporaryDirectory() as tmp:
            value=self.run_main(Path(tmp),'context',empty=2)
            self.assertEqual('qualified_read_only_context',value['status'])
            self.assertEqual([],self.state['pads'])

    def test_input_actual_main_fresh_clocks_and_displacement(self):
        with tempfile.TemporaryDirectory() as tmp:
            value=self.run_main(Path(tmp),'inputs')
            self.assertEqual('qualified_genuine_inputs',value['status'])
            self.assertEqual(4,len(self.state['pads']));self.assertEqual(1,self.state['clear'])
            self.assertGreaterEqual(value['displacement'],.15)

    def test_stale_digital_despite_movement_refuses(self):
        with tempfile.TemporaryDirectory() as tmp:
            with self.assertRaisesRegex(RuntimeError,'clocks'):
                self.run_main(Path(tmp),'inputs',stale_digital=True)
            self.assertEqual(1,self.state['clear'])
            self.assertFalse((Path(tmp)/'output.json').exists())

    def test_replacement_has_no_further_input_or_clear(self):
        with tempfile.TemporaryDirectory() as tmp:
            with self.assertRaisesRegex(RuntimeError,'identity changed'):
                self.run_main(Path(tmp),'inputs',foreign_after_input=True)
            self.assertEqual(1,len(self.state['pads']));self.assertEqual(0,self.state['clear'])

    def test_foreign_body_is_not_loading_and_has_zero_inputs(self):
        with tempfile.TemporaryDirectory() as tmp:
            with self.assertRaisesRegex(RuntimeError,'another entity'):
                self.run_main(Path(tmp),'context',foreign_body=True)
            self.assertEqual([],self.state['pads'])


if __name__=='__main__':unittest.main()
