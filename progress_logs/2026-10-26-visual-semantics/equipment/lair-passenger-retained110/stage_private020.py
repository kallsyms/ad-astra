#!/usr/bin/env python3
"""Materialize one private F37 source closure; never edit shared source inodes."""
import base64
import hashlib
import json
from pathlib import Path
import shlex
import subprocess

HERE = Path(__file__).resolve().parent
REPO = HERE.parents[3]
BASE = "/tmp/d1-mission-local-lease071/source071b"
MANIFEST = "/tmp/d1-mission-local-lease071/evidence/source071b.json"
STAGE = "/tmp/d1-f37-walker111/source020"
EXPECTED = "5c409b7aa807489be3798dab2cdecdca747854e7bddffd6c0c898f435942d063"


def digest(data):
    return hashlib.sha256(data).hexdigest()


def main():
    raw = subprocess.check_output(["ssh", "epyc2", "cat", MANIFEST])
    assert digest(raw) == EXPECTED
    original = json.loads(raw)
    current = []
    for row in original["files"]:
        path = REPO / row["path"]
        data = path.read_bytes()
        if digest(data) != row["sha256"]:
            current.append(dict(path=row["path"], data=base64.b64encode(data).decode()))
    assert len(current) == 7, "recapture changed production inputs before staging"
    additions = []
    for source, target in [
        ("visual_f37_continuation015.go.txt", "v2/internal/bap/visual_f37_continuation.go"),
        ("visual_f37_timing016.go.txt", "v2/internal/bap/visual_f37_timing.go"),
        ("visual_f37_caller019_test.go.txt", "v2/internal/bap/visual_f37_caller_test.go"),
    ]:
        additions.append(dict(path=target, data=base64.b64encode((HERE / source).read_bytes()).decode()))
    request = dict(base=BASE, manifest=original, current=current, additions=additions, stage=STAGE)
    code = r'''
import base64,difflib,hashlib,json,subprocess,sys
from pathlib import Path
request=json.load(sys.stdin)
base=Path(request['base']);stage=Path(request['stage'])
assert not stage.exists()
for row in request['manifest']['files']:
 assert hashlib.sha256((base/row['path']).read_bytes()).hexdigest()==row['sha256'],row['path']
stage.parent.mkdir(parents=True,exist_ok=True)
subprocess.run(['cp','-al',str(base)+'/.',str(stage)],check=True)
before={}
def replace_file(path,data):
 p=stage/path
 before.setdefault(path,p.read_bytes() if p.exists() else b'')
 if p.exists():p.unlink()
 p.parent.mkdir(parents=True,exist_ok=True)
 p.write_bytes(data)
for row in request['current']+request['additions']:
 replace_file(row['path'],base64.b64decode(row['data']))
def patch(path,old,new):
 data=(stage/path).read_text()
 assert data.count(old)==1,(path,old,data.count(old))
 replace_file(path,data.replace(old,new).encode())
patch('v2/internal/bap/activity.go',
 '\tstoryPending                  map[string]*storyDeliveryPlan\n',
 '\tstoryPending                  map[string]*storyDeliveryPlan\n\tf37Timing *f37TimingScope\n')
patch('v2/internal/bap/activity.go',
 '\t\tid := kind + "-" + hex.EncodeToString(nonce[:])\n',
 '\t\tid := kind + "-" + hex.EncodeToString(nonce[:])\n\t\tcontinuedID, continuationErr := f37ContinuationID(ctx, s, kind, id, owner)\n\t\tif continuationErr != nil { return continuationErr }\n\t\tid = continuedID\n')
patch('v2/internal/bap/activity.go',
 'func (a *activityInstance) deliverMissionCommand(ctx context.Context, c game.Command, state map[string]any) error {\n',
 'func (a *activityInstance) deliverMissionCommand(ctx context.Context, c game.Command, state map[string]any) error {\n\tif err := f37GateCommand(a,c); err != nil { return err }\n')
patch('v2/internal/bap/selected_account_core.go',
 '\tglobal, err := definition.State(ActivityGlobalInputs{',
 '\tif err := f37ContinuationDefinition(s,selection,join.Identity,&definition); err != nil { return nil,err }\n\tglobal, err := definition.State(ActivityGlobalInputs{')
patch('v2/internal/bap/selected_account_core.go',
 '\tgrant, err := allocateWorldEntities(&core.Allocated, [3]int{initialPlayerEntityGrant, 0, 0})',
 '\tif err := f37ContinuationCore(s,core); err != nil { return nil,err }\n\tgrant, err := allocateWorldEntities(&core.Allocated, [3]int{initialPlayerEntityGrant, 0, 0})')
patch('v2/internal/bap/devils_lair_projection.go',
 '\treturn a.projectMissionPresentationCommands(ctx, c, state, commands, devilsLairPresentationScenes)\n',
 '\tcommands,err = f37GuardCommands(ctx,a,effect+"/"+c.ID,commands)\n\tif err != nil { return err }\n\treturn a.projectMissionPresentationCommands(ctx, c, state, commands, devilsLairPresentationScenes)\n')
patch('v2/internal/bap/server.go',
 '\tln, err := net.Listen("tcp", s.Addr)\n',
 '\tgo s.watchF37Timing(ctx)\n\tln, err := net.Listen("tcp", s.Addr)\n')
changed=sorted(before)
subprocess.run(['gofmt','-w']+[str(stage/p) for p in changed if p.endswith('.go')],check=True)
for row in request['current']:
 assert (stage/row['path']).read_bytes()==base64.b64decode(row['data']),row['path']
files=[]
for path in sorted({r['path'] for r in request['manifest']['files']}|{r['path'] for r in request['additions']}):
 b=(stage/path).read_bytes();files.append(dict(path=path,bytes=len(b),sha256=hashlib.sha256(b).hexdigest()))
assert len(files)==2575
diff=[]
for path in changed:
 diff.extend(difflib.unified_diff(before[path].decode().splitlines(True),(stage/path).read_text().splitlines(True),fromfile='base/'+path,tofile='private/'+path))
(stage.parent/'private-overlay020.diff').write_text(''.join(diff))
receipt=dict(id='F37-private-physical-source020',stage=str(stage),base=request['base'],files=files,current_production_deltas=[r['path'] for r in request['current']],private_paths=[p for p in changed if p not in {r['path'] for r in request['current']}],archived_engine_in_serving_stage=False)
(stage.parent/'source020.json').write_text(json.dumps(receipt,indent=2)+'\n')
print(json.dumps(dict(files=len(files),stage=str(stage),current_production_deltas=receipt['current_production_deltas'],private_paths=receipt['private_paths'])))
'''
    output = subprocess.check_output(["ssh", "epyc2", "python3 -c " + shlex.quote(code)],
                                     input=json.dumps(request).encode(), timeout=60)
    print(output.decode(), end="")
    for name in ("source020.json", "private-overlay020.diff"):
        data = subprocess.check_output(["ssh", "epyc2", "cat", "/tmp/d1-f37-walker111/" + name])
        (HERE / name).write_bytes(data)
    subprocess.run(["ssh", "epyc2", "cat > /tmp/d1-f37-walker111/retained-drop-input018.json"],
                   input=(HERE / "retained-drop-input018.json").read_bytes(), check=True)


if __name__ == "__main__":
    main()
