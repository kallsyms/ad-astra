"""Fresh-process whole block proof with actual queued-writer outputs and native fixtures."""
import importlib.util
import json
import os
from pathlib import Path
import subprocess
import sys
import tempfile


def run(directory,uncertain=False):
    base=Path(__file__).parent.resolve()
    spec=importlib.util.spec_from_file_location('team040_fixtures',base/'reader040_test.py')
    fixtures=importlib.util.module_from_spec(spec)
    spec.loader.exec_module(fixtures)
    writer=json.loads((base/'actual-writer040.json').read_text())
    memory_files={}
    for stage,phase,team,active,key in [('mismatch',2,1,False,'A'),('control',3,1,False,'control'),('match',2,0,True,'B'),('cleanup',2,-1,True,'cleanup')]:
        memory,sensors=fixtures.fixture(phase,team,active)
        memory.put(0x44000108,writer[key]['Unknown00'])
        path=directory/(stage+'.memory.json')
        path.write_text(json.dumps(dict(offline_only=True,process=[123,456],sensors=sensors,bytes=memory.bytes)))
        memory_files[stage]=str(path)
    manifest=directory/'fixture.json'
    manifest.write_text(json.dumps(dict(writer=writer,memory=memory_files,uncertain_release=uncertain)))
    env=directory/'runtime.json'
    env.write_text(json.dumps(dict(RPCS3_RUNTIME_LOG='/run/client/rpcs3/RPCS3.log',PYTHONPATH=os.environ.get('PYTHONPATH',os.environ.get('D1_TOOLS',str(Path.cwd()/'tools'))))))
    ctl=directory/'offline_ctl.py'
    ctl.write_text("import pathlib,sys\nassert sys.argv[1:3]==['screenshot','--full-screen']\npathlib.Path(sys.argv[3]).write_bytes(b'offline-only-screenshot-fixture')\n")
    root=directory/'result'
    for path in (root,root/'requests',root/'client',root/'native',directory/'server'):path.mkdir()
    journal=directory/'journal.jsonl'
    journal.touch()
    command=[sys.executable,str(base/'block040.py'),'--root',str(root),'--runtime-env',str(env),
        '--journal',str(journal),'--request',str(directory/'server/request.json'),'--reader',str(base/'reader040.py'),
        '--ctl',str(ctl),'--session-id','offline-team040-session','--pid','123','--start','456','--offline-fixture',str(manifest)]
    result=subprocess.run(command,capture_output=True,text=True,timeout=30)
    outcome=json.loads((root/'block-result040.json').read_text())
    if uncertain:
        assert result.returncode==2 and outcome['uncertain'] and outcome['issued']==['inspect','control','release'] and outcome['acknowledged_writes']==['control'],(result.stderr,outcome)
    else:
        assert result.returncode==0 and outcome['semantic_Team_restored'] and outcome['issued']==['inspect','control','release','cleanup'],(result.stderr,outcome)
        assert len(list((root/'native').glob('*.json')))==5
        assert len(list((root/'client').glob('*.png')))==5
    return dict(status='pass',uncertain_release=uncertain,issued=outcome['issued'],command=command)


def main():
    output=[]
    for uncertain in (False,True):
        with tempfile.TemporaryDirectory(prefix='team040-cli-') as directory:
            output.append(run(Path(directory),uncertain))
    print(json.dumps(dict(status='pass',fresh_whole_block_processes=len(output),checks=output)))


if __name__=='__main__':
    main()
