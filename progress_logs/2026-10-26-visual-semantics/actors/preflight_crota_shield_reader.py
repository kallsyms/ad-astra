#!/usr/bin/env python3
"""Execute the exact Crota reader offline; no native connection or write API."""
import copy, importlib.util, json, sys, tempfile, types
from pathlib import Path
from unittest.mock import patch
sys.path.insert(0, '/tmp/d1-visual-semantics-20261026/actors-source/tools')
from rpcs3_enemy_vitality import damage_contract
HERE = Path('/mnt/nas/srv/tmp/d1-visual-semantics-20261026/actors/trial-001/tools')
TAGS = Path('/mnt/nas/srv/tmp/d1-visual-semantics-20261026/infrastructure/actors-crota-shield-source-001')
CONTRACT = damage_contract(TAGS/'8108e476_ref-80800734_type-10_subtype-00.bin', TAGS/'8108e4b8_ref-80800861_type-10_subtype-00.bin')
R,S,A=0x60800000,0x60a00000,0x61000000
H,O,G=0x11f58001,0x12fb8008,0x20f08009
AA=A+(H&8191)*0x28e0
B=dict(sensor=dict(activity=4,initial_pending=False,update_pending=False,resource_address=R,sensor_address=S,resource_handle=0x1111),resource_header_words=[0x8108e2d9,0xa64,0x80800904],bound=True,bound_actor_handle=f'{H:08x}',entity_owner=f'{O:08x}',actor_address=AA,raw_controller_byte_14c=0)
def exercise(failure=None):
    memory={R:0x8108e2d9,R+4:0xa64,R+8:0x80800904,S:0xcbf226c5,S+4:0x0200000a,S+8:0x808005d9,S+12:0x80800868,R+0x104:0x1111,S+0x3c:4,R+0x174:H,R+0x108:1,R+0x14c:0,R+0x144:0x3f800000,R+0x148:0x3f333333,0x01a1e168:A,0x01a1e16c:0x28e0,AA+0x2c:H,AA+0x30:O,0x01abc8ac:0x60801000,0x60801090:32}
    if failure=='actor-replacement':memory[AA+0x2c]+=1
    if failure=='entity-replacement':memory[AA+0x30]+=1
    if failure=='scene':memory[0x60801090]=24
    calls=dict(pool_reads=0)
    class Pine:
        def __init__(self,port):assert port==28012
        def status(self):return {'status':'running'}
        def query_string(self,key):return {'uuid':'PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a','id':'NPUB31202','game-version':'01.24'}[key]
        def read(self,op,addr):
            assert op in ('read32','read8')
            return memory[addr]
        def read_many(self,items):return [self.read(op,a) for op,a in items]
    class Probe:
        def __init__(self,client,port,pid,owner,contract):assert (port,pid,owner,contract)==(28012,1234,O,CONTRACT)
        def read(self):
            calls['pool_reads']+=1
            if failure=='component-replacement':raise RuntimeError('full damage handle changed')
            if failure=='live-fraction':memory[R+0x148]=0x3f19999a
            if failure=='generation-change':memory[R+0x108]+=1
            return dict(fractions=[1,.7,1,1,1,1,.7,1,1,1],owner=O,handle=0x2222)
    ctl=types.ModuleType('rpcs3ctl');ctl.PineClient=Pine
    assist=types.ModuleType('rpcs3_assist_probe');assist.process_identity=lambda:(1234,99)
    assist.player_snapshot=lambda client,owner:({'position':[0,0,0]},G) if owner==G else (_ for _ in ()).throw(RuntimeError('guardian changed'))
    transition=types.ModuleType('rpcs3_transition_state');transition.verify_peer=lambda port,pid:None
    enemy=types.ModuleType('rpcs3_enemy_vitality');enemy.damage_contract=lambda *args:CONTRACT;enemy.EnemyProbe=Probe
    def discovery(path,**kwargs):
        assert path=='/run/evidence/tools/fixed_actor_snapshot.py'
        return {'result':copy.deepcopy(B)}
    with tempfile.TemporaryDirectory(prefix='crota-reader-offline-',dir=HERE.parent/'fixture/crota-shield001') as tmp:
        output=Path(tmp)/'sample.jsonl'
        argv=['reader','--pid','1234','--start-ticks','99','--guardian',str(G),'--output',str(output)]
        with patch.dict(sys.modules,rpcs3ctl=ctl,rpcs3_assist_probe=assist,rpcs3_transition_state=transition,rpcs3_enemy_vitality=enemy),patch.object(sys,'argv',argv),patch('runpy.run_path',side_effect=discovery):
            spec=importlib.util.spec_from_file_location('shield_reader',HERE/'read_crota_shield.py')
            module=importlib.util.module_from_spec(spec);spec.loader.exec_module(module)
            try:module.main()
            except RuntimeError:
                assert failure not in (None,'live-fraction')
                assert not output.exists() or not output.read_text()
            else:
                assert failure in (None,'live-fraction')
                row=json.loads(output.read_text())
                assert row['mapping']=={'body_indices':[0,5],'shield_indices':[1,6]}
                assert row['controller']['full_actor_handle']==f'{H:08x}'
                assert row['native_writes'] is False
                if failure=='live-fraction':assert row['controller']['body_shield']!=row['controller_after']['body_shield']
    return dict(case=failure or 'positive-readonly-pool-association',passed=True,**calls)
result=dict(native_access=False,write_api_available=False,contract_source_verified=True,cases=[exercise(x) for x in (None,'actor-replacement','entity-replacement','scene','component-replacement','generation-change','live-fraction')])
print(json.dumps(result,indent=2))
