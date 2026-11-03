#!/usr/bin/env python3
"""Run the actual wrapper main, positive confirmation and teardown with stubs."""
import copy
import hashlib
import json
from pathlib import Path
import tempfile
from types import SimpleNamespace
from unittest.mock import patch
import sys
import run_crota_volume_inside as host

BASE = Path(__file__).parent
ORIGINAL_SHA = hashlib.sha256


def run_case(source, scenario="success", secondary=None):
    native = json.loads(source.read_text())
    alternate = json.loads(secondary.read_text()) if secondary else None
    actual = json.loads((BASE / 'volume-inside-actual-api-json001.json').read_text())['rows']
    captured = copy.deepcopy(actual[0]['result'])
    captured['baseline'] = copy.deepcopy(captured['before'])
    session = captured['session_id']
    state = dict(inside=False, requests=[], stopped=[], written=0, confirmed=0, observations=0)
    with tempfile.TemporaryDirectory(prefix='inside-main-stub-') as temporary:
        root = Path(temporary);out = root/'probe';out.mkdir();server=root/'host';server.mkdir()
        qualification=root/'qualified.json';qualification.write_text(json.dumps(native))
        manifest={}
        for name in ('start-server.sh','start-game.sh'):
            before,after=(name+' baseline').encode(),(name+' active').encode()
            (out/(name+'.baseline')).write_bytes(before);(server/name).write_bytes(after)
            manifest[name]=dict(before=ORIGINAL_SHA(before).hexdigest(),after=ORIGINAL_SHA(after).hexdigest())
        (out/'fixture-launcher.json').write_text(json.dumps(dict(launchers=manifest)))
        (server/'server').mkdir();(server/'server/server.sqlite').write_bytes(b'stub DB hash branch')

        def sha(value):
            if value==b'stub DB hash branch':
                return SimpleNamespace(hexdigest=lambda:'380c4073acf966154d2d75dba9fe03954526415df6143dc7d362aca8ba3ef0ab')
            return ORIGINAL_SHA(value)

        def docker(command):
            if 'read_crota_volume_inside.py' in ' '.join(command):
                use_alternate = ((scenario == 'actual002-settle' and state['observations'] >= 2)
                                 or (scenario == 'measured-contact-drift' and state['written'] >= 1))
                value=copy.deepcopy(alternate if use_alternate else native)
                state['observations'] += 1
                value['expected_inside']=state['inside'];value['ready']=scenario != 'never-ready'
                if scenario == 'source-refusal':
                    value['qualified']=False;value['refusal']='RuntimeError: changed owned source'
                else:value['qualified']=True
                for observation in value['observations']:
                    f=observation['filter'];f['predicates']['inside']=int(state['inside'])
                    if scenario == 'never-ready':f['pending']=True
                    f['cache_words'][20]=(f['cache_words'][20]&0xFF00FFFF)|(int(state['inside'])<<16)
                value['before']=value['observations'][0];value['after']=value['observations'][1]
                Path(command[command.index('--output')+1]).write_text(json.dumps(value))
            elif 'screenshot' in command:
                Path(command[command.index('screenshot')+1]).write_bytes(b'stub original image')
            else: raise AssertionError(command)
            return SimpleNamespace(returncode=(1 if scenario == 'source-refusal' else 0),stdout='',stderr='')

        def subprocess_run(command,**kwargs):
            if 'probe_request.py' in ' '.join(command):
                request=json.loads(kwargs['input']);state['requests'].append(request)
                if request['action']=='capture': result=copy.deepcopy(captured);status='observed'
                else:
                    result=copy.deepcopy(actual[state['written']]['result']);state['written']+=1;status='written'
                    state['inside']=result['committed']['Predicates'][1]['Inside']
                json.dump(dict(status=status,binary_sha256=host.BINARY,result=result),kwargs['stdout'])
            else:state['stopped'].append(command)
            return SimpleNamespace(returncode=0,stdout='',stderr='')

        def acknowledge():
            state['confirmed']+=1
            if scenario == 'actual001-EOF':raise EOFError('replayed original non-interactive EOF')
            return 'positive'

        with patch.object(host,'ROOT',root),patch.object(host,'HOST',server),patch.object(host,'OUT',out),\
             patch.object(host.common,'docker',docker),patch.object(host.common,'guest',lambda path:str(path)),\
             patch.object(host.subprocess,'run',subprocess_run),patch.object(host.time,'sleep',lambda _:None),\
             patch.object(host.hashlib,'sha256',sha),patch('builtins.input',acknowledge),\
             patch.object(sys,'argv',['wrapper','--session',session,'--qualification',str(qualification)]):
            try:host.main()
            except RuntimeError:
                assert scenario in ('measured-contact-drift','source-refusal')
            else:
                assert scenario not in ('measured-contact-drift','source-refusal')
        preserved = scenario in ('actual001-EOF','never-ready')
        if preserved:
            continuation=json.loads((out/'case001/healthy-setup-continuation.json').read_text())
            assert continuation['status']=='setup_not_ready' and not state['stopped'] and not state['requests']
            assert all((server/name).read_bytes()==(name+' active').encode() for name in manifest)
            codes=[]
        else:
            closure=json.loads((out/'automatic-closure.json').read_text())
            assert len(state['stopped'])==4 and all(row['code']==0 for row in closure['teardown'])
            for name in manifest:assert (server/name).read_bytes()==(out/(name+'.baseline')).read_bytes()
            codes=[row['code'] for row in closure['teardown']]
            if scenario in ('success','actual002-settle'):
                assert [r['action'] for r in state['requests']]==['capture','publish','publish','publish','restore']
                assert state['inside'] is False and closure['status']=='completed'
                cleanup=json.loads((out/'case001/authority-cleanup.json').read_text());assert cleanup['native_original_ready']
                measured=json.loads((out/'case001/measured-baseline.json').read_text())
                if scenario=='actual002-settle':assert measured['after']['volume']['after']['contact_count']==2
            else:
                assert closure['status']=='failed'
                assert all('C-false-restored' not in r['case_id'] for r in state['requests'])
                if scenario=='source-refusal':assert not state['requests']
        return dict(case=scenario,requests=len(state['requests']),observations=state['observations'],
                    teardown_codes=codes,healthy_runtime_preserved=preserved,
                    actual_confirmation_branch_exercised=bool(state['confirmed']))



def main():
    original001=Path(sys.argv[1]);source=Path(sys.argv[2]);secondary=Path(sys.argv[3]);output=Path(sys.argv[4])
    scenarios=('success','actual001-EOF','actual002-settle','never-ready','measured-contact-drift','source-refusal')
    results=[run_case(original001 if scenario == "actual001-EOF" else source,scenario,secondary) for scenario in scenarios]
    output.write_text(json.dumps(dict(status='passed',cases=results,
        actual001_native_fixture_sha256=ORIGINAL_SHA(original001.read_bytes()).hexdigest(),
        actual002_native_fixture_sha256=ORIGINAL_SHA(source.read_bytes()).hexdigest(),
        actual_contact_transition_fixture_sha256=ORIGINAL_SHA(secondary.read_bytes()).hexdigest(),
        actual_writer_fixture='volume-inside-actual-api-json001.json',
        limit='Exact wrapper main/input/settling/receipt/cleanup/launcher branches with all external commands stubbed. Actual002 count1→2 transition is allowed only before fresh stable qualification; post-publication contact drift still stops and tears down. No native action or Guardian-contact interpretation.'),indent=2)+'\n')
    print(json.dumps(dict(cases=len(results),output=str(output))))


if __name__=='__main__':main()
