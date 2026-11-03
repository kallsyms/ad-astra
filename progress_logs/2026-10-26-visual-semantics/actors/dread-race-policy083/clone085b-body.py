
import hashlib,json,os,shutil,time
from pathlib import Path
sources=[Path('/src'+str(i)) for i in range(5)];destinations=[Path('/dst/client/rpcs3'),Path('/dst/client/rpcs3/cache'),Path('/dst/client/rpcs3/dev_hdd1'),Path('/dst/cache/client'),Path('/dst/cache/nvidia')]
def inv(root):
 r={}
 for p in sorted(root.rglob('*')):
  if root==sources[0] and p.parent==root and p.name in {'RPCS3.log','RPCS3.log.gz'}:continue
  if p.is_symlink():r[str(p.relative_to(root))]={'symlink':os.readlink(p)}
  elif p.is_file():r[str(p.relative_to(root))]={'bytes':p.stat().st_size,'sha256':hashlib.sha256(p.read_bytes()).hexdigest()}
 return r
before=[inv(p) for p in sources]
for i,(s,d) in enumerate(zip(sources,destinations)):
 d.parent.mkdir(parents=True,exist_ok=True)
 if d.exists():assert i in {1,2};shutil.rmtree(d)
 shutil.copytree(s,d,symlinks=True,ignore=(lambda directory,names: {'RPCS3.log','RPCS3.log.gz'}.intersection(names) if i==0 and Path(directory)==s else set()))
 assert before[i]==inv(s)==inv(d)
assert all(before[i]==inv(s) for i,s in enumerate(sources))
for p in Path('/dst').rglob('*'):
 if p.is_symlink():os.lchown(p,1000,1000)
 else:os.chown(p,1000,1000)
os.chown('/dst',1000,1000)
r={'scope':'Stopped row4 effective mount clone only; networknone/GPUfree helper, original mounts readOnly','donor':'3554a1053080d62779c38c59aa220956cf09ef82f2a2babcfb565a65dfbce460','source_maps':before,'source_after_equal':True,'copies_equal':True,'excluded_profile_logs':['RPCS3.log','RPCS3.log.gz'],'runtime_started':False}
p=Path('/durable/evidence/profile-clone085b.private.json');assert not p.exists();p.write_text(json.dumps(r,indent=2)+'\n');os.chown(p,1000,1000)
print(json.dumps({'receipt':str(p),'sha256':hashlib.sha256(p.read_bytes()).hexdigest(),'entries':[len(x) for x in before],'bytes':[sum(v.get('bytes',0) for v in x.values()) for x in before],'runtime_started':False}))
