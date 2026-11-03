import ast, copy, importlib.util, json, pathlib, sys, time
from types import SimpleNamespace
root=pathlib.Path.cwd();p=root/'progress_logs/2026-10-26-visual-semantics/presentation'
def load(path,name):
 s=importlib.util.spec_from_file_location(name,path);m=importlib.util.module_from_spec(s);s.loader.exec_module(m);return m
images=load(p/'P39-emitter-controls797.py','images797')
base=load(p/'P12-direct-wrapper-read192.py','base192')
utility=load(p/'P36-f5-readiness399.py','utility399')
reader=load(p/'P39-source-readiness794.py','reader794')
node=next(n for n in ast.parse((p/'P39-prearmed-emitter862.py').read_text()).body if isinstance(n,ast.FunctionDef) and n.name=='fast_sample')
ns=dict(time=time,copy=copy,block800=SimpleNamespace(KEY=0x41d61614));exec(compile(ast.Module(body=[node],type_ignores=[]),'<exact-fast-sample862>','exec'),ns)
for mode in ['healthy','foreign_entity_generation','uninitialized_audio','null_event_node','emitter_generation_drift']:
 im=images.Image(mode)
 b=SimpleNamespace(base=base,client=im,utility=utility,reader=reader,source=json.loads((p/'P39-source-emitter795.json').read_text()))
 d=ns['fast_sample'](b,0x60050000,None,None)
 assert d['qualified']==(mode=='healthy'),(mode,d.get('error'))
 print(json.dumps(dict(case=mode,passed=True,qualified=d['qualified'],error=d.get('error'))))
