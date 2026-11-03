"""Clone qualified pure434b into isolated pre/post Times-name check snapshots."""
import base64
import hashlib
import json
from pathlib import Path
import shlex
import subprocess

HERE = Path(__file__).resolve().parent
REMOTE = r'''from pathlib import Path
import base64,hashlib,json,os,shutil,sys
request=json.load(sys.stdin)
root=Path('/tmp/d1-activity-times-name101');assert not root.exists()
base=Path('/tmp/d1-public-peer-profile434/source434b')
manifest_path=Path('/tmp/d1-public-peer-profile434/evidence/source434b.json')
manifest_bytes=manifest_path.read_bytes();manifest=json.loads(manifest_bytes)
assert len(manifest['files'])==2574
for entry in manifest['files']:
 assert hashlib.sha256((base/entry['path']).read_bytes()).hexdigest()==entry['sha256'],entry['path']
assert set(request['files'])=={'internal/bapwire/resource_lifecycle.go','v2/internal/bap/activity_resource_state.go'}
for name,item in request['files'].items():
 before=base64.b64decode(item['before']);after=base64.b64decode(item['after'])
 assert hashlib.sha256(before).hexdigest()==item['before_sha256']
 assert hashlib.sha256(after).hexdigest()==item['after_sha256']
 assert (base/name).read_bytes()==before,name
root.mkdir();evidence=root/'evidence';evidence.mkdir();output={}
helper=base64.b64decode(request['helper'])
for label in ('before','after'):
 target=root/('source-'+label)
 shutil.copytree(base,target,copy_function=os.link,symlinks=True)
 if label=='after':
  for name,item in request['files'].items():
   path=target/name;temporary=path.with_name(path.name+'.times101-tmp')
   with temporary.open('xb') as stream:stream.write(base64.b64decode(item['after']))
   os.chmod(temporary,0o644);os.replace(temporary,path)
 support=target/'.times101';support.mkdir();(support/'serialize101.go').write_bytes(helper)
 files=[]
 for original in manifest['files']:
  path=target/original['path'];data=path.read_bytes()
  files.append(dict(path=original['path'],bytes=len(data),sha256=hashlib.sha256(data).hexdigest()))
 receipt=dict(source=str(target),base_source=str(base),base_manifest_sha256=hashlib.sha256(manifest_bytes).hexdigest(),
  files=files,support_file=dict(path='.times101/serialize101.go',sha256=hashlib.sha256(helper).hexdigest(),bytes=len(helper)),
  scope='Pure434b snapshot with exact current affected two-file rename overlay only. Other current owner drafts excluded.')
 out=evidence/('source-'+label+'101.json');out.write_text(json.dumps(receipt,indent=2)+'\n')
 output[label]=dict(source=str(target),manifest=str(out),manifest_sha256=hashlib.sha256(out.read_bytes()).hexdigest())
before=json.loads(Path(output['before']['manifest']).read_text())['files'];after=json.loads(Path(output['after']['manifest']).read_text())['files']
changed=[a['path'] for a,b in zip(after,before) if a!=b];assert sorted(changed)==sorted(request['files'])
for entry in manifest['files']:
 assert hashlib.sha256((base/entry['path']).read_bytes()).hexdigest()==entry['sha256']
print(json.dumps(dict(snapshots=output,physical_files=2574,exact_pre_post_delta=changed,base_unchanged=True)))
'''


def main():
    change = json.loads((HERE / 'source-change101.json').read_text())
    request = {'files': {}}
    for entry in change['files']:
        before = Path(entry['before_path']).read_bytes()
        after = Path(entry['path']).read_bytes()
        assert hashlib.sha256(before).hexdigest() == entry['before_sha256']
        assert hashlib.sha256(after).hexdigest() == entry['after_sha256']
        request['files'][entry['path']] = dict(before=base64.b64encode(before).decode(),
            after=base64.b64encode(after).decode(), before_sha256=entry['before_sha256'],
            after_sha256=entry['after_sha256'])
    request['helper'] = base64.b64encode((HERE / 'serialize101.go.txt').read_bytes()).decode()
    result = json.loads(subprocess.check_output(['ssh', 'epyc2', shlex.join([
        'python3', '-c', REMOTE])], input=json.dumps(request), text=True))
    for entry in change['files']:
        assert hashlib.sha256(Path(entry['path']).read_bytes()).hexdigest() == entry['after_sha256']
    output = HERE / 'staging101.json'
    assert not output.exists()
    output.write_text(json.dumps(result, indent=2) + '\n')
    print(json.dumps(dict(output=str(output), sha256=hashlib.sha256(output.read_bytes()).hexdigest(), **result)))


if __name__ == '__main__':
    main()
