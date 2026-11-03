#!/usr/bin/env python3
"""Copy only the explicitly released successful row2 donor; never start it."""
import hashlib
import json
from pathlib import Path
import subprocess

DONOR = Path('/home/nickgregory/d1-visual-semantics-20261026/actors/crota-cursor001')
ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/actors/filter-program062')
DONOR_IDS = ('be1879e02c7e7c6541742c33db6c63ab9da3546bd081bb84558521c806adaeec',
             '95aa271cdf74626ce3c4205bad6f62d1d40e053971060b4738d57d6e1c7baa15')
IMAGE = 'e88baa9144f352c44072cc0a2cb5d119f65dee9f46f10140ae2b92e43b6ef328'


def overlaps(first, second):
    return first == second or first in second.parents or second in first.parents


def main():
    donors = json.loads(subprocess.check_output(['docker', 'inspect', *DONOR_IDS]))
    assert all(not item['State']['Running'] and item['State']['Pid'] == 0 for item in donors)
    client = donors[0]
    assert client['Image'].removeprefix('sha256:') == IMAGE
    mounts = {item['Destination']: item for item in client['Mounts']}
    assert Path(mounts['/run']['Source']) == DONOR
    assert Path(mounts['/root/.cache/rpcs3']['Source']) == DONOR / 'cache'
    assert mounts['/run/tools']['RW'] is False and mounts['/run/rpcs3']['RW'] is False
    network = client['HostConfig']['NetworkMode']
    assert not subprocess.check_output(['docker', 'ps', '-q', '--filter', 'network=' + network]).strip()
    active = subprocess.check_output(['docker', 'ps', '-q'], text=True).split()
    running = json.loads(subprocess.check_output(['docker', 'inspect', *active])) if active else []
    protected = [DONOR / 'client/rpcs3', DONOR / 'cache']
    for item in running:
        for mount in item['Mounts']:
            if mount['RW']:
                assert not any(overlaps(Path(mount['Source']).resolve(), path.resolve()) for path in protected), 'donor has a live mount writer'
    assert not (ROOT / 'client').exists() and not (ROOT / 'cache').exists()
    script = r'''
from pathlib import Path
import fnmatch,hashlib,json,os,shutil,stat
old,new=Path('/donor'),Path('/new')
def ignore(path,names):
 result=[]
 for name in names:
  p=Path(path,name)
  if fnmatch.fnmatch(name,'RPCS3.log*') or name=='TTY.log' or name.endswith(('.log','.log.gz','.sock','.buf')):
   result.append(name)
  elif (Path(path).name=='dev_hdd0' and name=='game') or name=='exdata':
   result.append(name)
  elif not p.is_symlink() and not (p.is_file() or p.is_dir()):
   result.append(name)
 return result
shutil.copytree(old/'client/rpcs3',new/'client/rpcs3',symlinks=True,ignore=ignore)
shutil.copytree(old/'cache',new/'cache',symlinks=True,ignore=ignore)
files=[]
for sub in ('client/rpcs3','cache'):
 for p in sorted((new/sub).rglob('*')):
  relative=p.relative_to(new); source=old/relative
  if p.is_symlink():
   target=os.readlink(p)
   assert target==os.readlink(source)
   # Guest-absolute aliases remain guest-absolute. Private host-absolute
   # aliases must point to the new copy rather than write the old donor.
   prefix='/home/nickgregory/d1-visual-semantics-20261026/actors/crota-cursor001'
   if target==prefix or target.startswith(prefix+'/'):
    rewritten=target.replace(prefix,'/home/nickgregory/d1-visual-semantics-20261026/actors/filter-program062',1)
    p.unlink();p.symlink_to(rewritten,target_is_directory=source.is_dir())
    files.append(dict(path=str(relative),old_link=target,new_link=rewritten))
   else:files.append(dict(path=str(relative),link=target))
  elif p.is_file():
   a=hashlib.sha256(source.read_bytes()).hexdigest();b=hashlib.sha256(p.read_bytes()).hexdigest()
   assert a==b
   files.append(dict(path=str(relative),bytes=p.stat().st_size,sha256=b))
  if not p.is_symlink():os.chown(p,1000,1000)
for p in (new/'client',new/'client/rpcs3',new/'cache'):os.chown(p,1000,1000)
(new/'evidence/profile-copy062-private.json').write_text(json.dumps(files,indent=2)+'\n')
print(json.dumps(dict(entries=len(files),file_bytes=sum(x.get('bytes',0) for x in files),symlinks=sum('link'in x or 'old_link'in x for x in files))))
'''
    process = subprocess.run(['docker', 'run', '--rm', '--network', 'none', '--cpus', '2',
                              '--memory', '1g', '-v', str(DONOR) + ':/donor:ro',
                              '-v', str(ROOT) + ':/new', IMAGE, 'python3', '-c', script],
                             text=True, capture_output=True, timeout=120)
    assert process.returncode == 0, process.stderr
    profile = ROOT / 'client/rpcs3'
    config = (profile / 'config.yml').read_text()
    assert config.count('PPU Decoder: Recompiler (LLVM)') == 1
    assert config.count('SPU Decoder: Recompiler (LLVM)') == 1
    for override in (profile / 'custom_configs').glob('*.yml'):
        text = override.read_text()
        assert 'PPU Decoder:' not in text or 'PPU Decoder: Recompiler (LLVM)' in text
        assert 'SPU Decoder:' not in text or 'SPU Decoder: Recompiler (LLVM)' in text
    private_manifest = ROOT / 'evidence/profile-copy062-private.json'
    result = dict(status='clone-only; no client/server/native started', donor=str(DONOR),
                  donors_closed=True, no_running_mount_writers=True,
                  source='successful Crota cursor native67, not failed GPU081 clone',
                  root=str(ROOT), namespace=233, network=network, summary=json.loads(process.stdout),
                  private_manifest_sha256=hashlib.sha256(private_manifest.read_bytes()).hexdigest(),
                  decoder='LLVM/LLVM', source_profile_cache_preserved=True)
    (ROOT / 'evidence/profile-clone062.json').write_text(json.dumps(result, indent=2) + '\n')
    print(json.dumps(result, indent=2))


if __name__ == '__main__':
    main()
