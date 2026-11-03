#!/usr/bin/env python3
"""Copy selected files from the stopped owned row1 profile; no credentials output."""
import base64
import json
import subprocess

ROOT = '/home/nickgregory/d1-visual-semantics-20261026/identity/clan-links001'
PROFILE = ROOT + '/client/rpcs3'
SOURCE = '/home/nickgregory/d1-visual-semantics-20261026/identity/client/rpcs3'
STAGE = '/tmp/d1-visual-semantics-20261026/identity-clan-profile001'


def remote(host, code):
    result = subprocess.run(['ssh', host, 'python3', '-'], input=code.encode(), stdout=subprocess.PIPE, stderr=subprocess.PIPE)
    if result.returncode:
        raise RuntimeError(host + ': ' + result.stderr.decode())
    return result.stdout


paths = json.loads(remote('a7950x', '''from pathlib import Path
import json
p=Path('/home/nickgregory/d1-visual-semantics-20261026/infrastructure/lifetime-map001/runtime001/evidence/case001/setup-before-create.json')
print(json.dumps(list(json.loads(p.read_bytes())['profile_copies'])))
'''))
assert len(paths) == 73 and all(not x.startswith('/') and '..' not in x.split('/') for x in paths)
encoded = base64.b64encode(json.dumps(paths).encode()).decode()
source_code = '''from pathlib import Path
import base64,hashlib,json,stat,subprocess
source=Path(SOURCE_LITERAL);stage=Path(STAGE_LITERAL);stage.mkdir()
for name in ['d1-visual-semantics-identity-20261026-client','d1-visual-semantics-identity-20261026-server']:
 assert subprocess.check_output(['docker','inspect','--format','{{.State.Running}} {{.State.Pid}}',name],text=True).strip()=='false 0'
paths=json.loads(base64.b64decode(ENCODED_LITERAL));selected={};missing=[]
for rel in paths:
 p=source/rel
 if not p.exists():missing.append(rel);continue
 assert stat.S_ISREG(p.lstat().st_mode),rel
 selected[rel]=dict(sha256=hashlib.sha256(p.read_bytes()).hexdigest(),bytes=p.stat().st_size,mtime_ns=p.stat().st_mtime_ns,mode=stat.S_IMODE(p.stat().st_mode))
assert all(x in selected for x in ['rpcn.yml','config.yml','uuid','ipc.yml','input_configs/global/Default.yml'])
receipt=dict(source=str(source),owner='identity RPCNrow1 only',selected=selected,missing_optional=missing)
(stage/'profile-source.json').write_text(json.dumps(receipt,indent=2)+'\\n')
(stage/'files0').write_bytes(b'\\0'.join(x.encode() for x in selected)+b'\\0')
print(json.dumps(dict(selected=len(selected),bytes=sum(v['bytes'] for v in selected.values()),missing_optional=missing)))
'''.replace('SOURCE_LITERAL', repr(SOURCE)).replace('STAGE_LITERAL', repr(STAGE)).replace('ENCODED_LITERAL', repr(encoded))
summary = json.loads(remote('a3950x', source_code))
remote('a7950x', '''from pathlib import Path
root=Path(ROOT_LITERAL);assert not root.exists();root.mkdir(parents=True)
for rel in ['client/rpcs3','setup','evidence/client','evidence/shots','experiment','bin/rpcn34','server','cache','profile-cache']:(root/rel).mkdir(parents=True)
'''.replace('ROOT_LITERAL', repr(ROOT)))
sender = subprocess.Popen(['ssh', 'a3950x', 'tar', '-C', SOURCE, '--null', '--verbatim-files-from', '-T', STAGE + '/files0', '-cf', '-'], stdout=subprocess.PIPE)
receiver = subprocess.run(['ssh', 'a7950x', 'tar', '-xf', '-', '-C', PROFILE], stdin=sender.stdout)
sender.stdout.close()
assert receiver.returncode == 0 and sender.wait() == 0
receipt = remote('a3950x', '''from pathlib import Path
import hashlib,json
p=Path(STAGE_LITERAL);d=json.loads((p/'profile-source.json').read_bytes())
for rel,v in d['selected'].items():
 q=Path(d['source'])/rel;assert hashlib.sha256(q.read_bytes()).hexdigest()==v['sha256'] and q.stat().st_mtime_ns==v['mtime_ns'],rel
print(json.dumps(d))
'''.replace('STAGE_LITERAL', repr(STAGE)))
receipt_encoded = base64.b64encode(receipt).decode()
result = remote('a7950x', '''from pathlib import Path
import base64,hashlib,json
root=Path(ROOT_LITERAL);d=json.loads(base64.b64decode(RECEIPT_LITERAL));profile=root/'client/rpcs3'
for rel,v in d['selected'].items():assert hashlib.sha256((profile/rel).read_bytes()).hexdigest()==v['sha256'],rel
(root/'setup/profile-source.json').write_text(json.dumps(d,indent=2)+'\\n')
print(json.dumps(dict(owner='identity RPCNrow1',selected=len(d['selected']),all_copies_match=True,source_unchanged_at_copy=True)))
'''.replace('ROOT_LITERAL', repr(ROOT)).replace('RECEIPT_LITERAL', repr(receipt_encoded)))
print(result.decode().strip())
