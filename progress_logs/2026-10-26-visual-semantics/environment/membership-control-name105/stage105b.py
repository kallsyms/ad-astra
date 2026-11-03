"""Reuse qualified pure101 into isolated pre/post Counter-name check snapshots."""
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
root=Path('/tmp/d1-membership-control-name105b');assert not root.exists()
base=Path('/tmp/d1-activity-times-name101/source-after')
manifest_path=Path('/tmp/d1-activity-times-name101/evidence/source-after101.json')
manifest_bytes=manifest_path.read_bytes();manifest=json.loads(manifest_bytes)
assert len(manifest['files'])==2574
for entry in manifest['files']:
 assert hashlib.sha256((base/entry['path']).read_bytes()).hexdigest()==entry['sha256'],entry['path']
assert set(request['files'])=={'v2/internal/bap/world_load_state.go','v2/internal/bap/checkpoint.go','v2/internal/bap/activity_service_reconnect_test.go','v2/internal/bap/checkpoint_acquisition_state_test.go','v2/internal/bap/devils_lair_global_lifetime_test.go'}
for name,item in request['files'].items():
 before=base64.b64decode(item['before']);after=base64.b64decode(item['after'])
 assert hashlib.sha256(before).hexdigest()==item['before_sha256']
 assert hashlib.sha256(after).hexdigest()==item['after_sha256']
 assert (base/name).read_bytes()==before,name
root.mkdir();evidence=root/'evidence';evidence.mkdir();output={}
helper=base64.b64decode(request['helper'])
for label in ('before','after'):
 target=root/('source-'+label)
 shutil.copytree(base,target,copy_function=os.link,symlinks=True,ignore=shutil.ignore_patterns('.times101'))
 if label=='after':
  for name,item in request['files'].items():
   path=target/name;temporary=path.with_name(path.name+'.counter105-tmp')
   with temporary.open('xb') as stream:stream.write(base64.b64decode(item['after']))
   os.chmod(temporary,0o644);os.replace(temporary,path)
 support=target/'v2/.counter105';support.mkdir();(support/'serialize105.go').write_bytes(helper)
 files=[]
 for original in manifest['files']:
  path=target/original['path'];data=path.read_bytes()
  files.append(dict(path=original['path'],bytes=len(data),sha256=hashlib.sha256(data).hexdigest()))
 receipt=dict(source=str(target),base_source=str(base),base_manifest_sha256=hashlib.sha256(manifest_bytes).hexdigest(),
  files=files,support_file=dict(path='v2/.counter105/serialize105.go',sha256=hashlib.sha256(helper).hexdigest(),bytes=len(helper)),
  scope='Qualified pure101 snapshot with exact five affected current files only; before files byte-equal to base. No other current owner drafts.')
 out=evidence/('source-'+label+'105b.json');out.write_text(json.dumps(receipt,indent=2)+'\n')
 output[label]=dict(source=str(target),manifest=str(out),manifest_sha256=hashlib.sha256(out.read_bytes()).hexdigest())
before=json.loads(Path(output['before']['manifest']).read_text())['files'];after=json.loads(Path(output['after']['manifest']).read_text())['files']
changed=[a['path'] for a,b in zip(after,before) if a!=b];assert sorted(changed)==sorted(request['files'])
for entry in manifest['files']:
 assert hashlib.sha256((base/entry['path']).read_bytes()).hexdigest()==entry['sha256']
print(json.dumps(dict(snapshots=output,physical_files=2574,exact_pre_post_delta=changed,base_unchanged=True)))
'''


def main():
    change = json.loads((HERE / 'source-change105b.json').read_text())
    request = {'files': {}}
    for entry in change['files']:
        before = Path(entry['before_path']).read_bytes()
        after = Path(entry['path']).read_bytes()
        assert hashlib.sha256(before).hexdigest() == entry['before_sha256']
        assert hashlib.sha256(after).hexdigest() == entry['after_sha256']
        request['files'][entry['path']] = dict(before=base64.b64encode(before).decode(),
            after=base64.b64encode(after).decode(), before_sha256=entry['before_sha256'],
            after_sha256=entry['after_sha256'])
    request['helper'] = base64.b64encode((HERE / 'serialize105.go.txt').read_bytes()).decode()
    result = json.loads(subprocess.check_output(['ssh', 'epyc2', shlex.join([
        'python3', '-c', REMOTE])], input=json.dumps(request), text=True))
    for entry in change['files']:
        assert hashlib.sha256(Path(entry['path']).read_bytes()).hexdigest() == entry['after_sha256']
    output = HERE / 'staging105b.json'
    assert not output.exists()
    output.write_text(json.dumps(result, indent=2) + '\n')
    print(json.dumps(dict(output=str(output), sha256=hashlib.sha256(output.read_bytes()).hexdigest(), **result)))


if __name__ == '__main__':
    main()
