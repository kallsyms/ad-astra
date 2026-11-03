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


def run_case(source, eof=False):
    native = json.loads(source.read_text())
    actual = json.loads((BASE / 'volume-inside-actual-api-json001.json').read_text())['rows']
    captured = copy.deepcopy(actual[0]['result'])
    captured['baseline'] = copy.deepcopy(captured['before'])
    session = captured['session_id']
    state = dict(inside=False, requests=[], stopped=[], written=0, confirmed=0)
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
                value=copy.deepcopy(native)
                value['expected_inside']=state['inside'];value['ready']=True
                for observation in value['observations']:
                    f=observation['filter'];f['predicates']['inside']=int(state['inside'])
                    f['cache_words'][20]=(f['cache_words'][20]&0xFF00FFFF)|(int(state['inside'])<<16)
                value['before']=value['observations'][0];value['after']=value['observations'][1]
                Path(command[command.index('--output')+1]).write_text(json.dumps(value))
            elif 'screenshot' in command:
                Path(command[command.index('screenshot')+1]).write_bytes(b'stub original image')
            else: raise AssertionError(command)
            return SimpleNamespace(returncode=0,stdout='',stderr='')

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
            if eof:raise EOFError('replayed original non-interactive EOF')
            return 'positive'

        with patch.object(host,'ROOT',root),patch.object(host,'HOST',server),patch.object(host,'OUT',out),\
             patch.object(host.common,'docker',docker),patch.object(host.common,'guest',lambda path:str(path)),\
             patch.object(host.subprocess,'run',subprocess_run),patch.object(host.time,'sleep',lambda _:None),\
             patch.object(host.hashlib,'sha256',sha),patch('builtins.input',acknowledge),\
             patch.object(sys,'argv',['wrapper','--session',session,'--qualification',str(qualification)]):
            try:host.main()
            except EOFError:
                assert eof
            else:assert not eof
        closure=json.loads((out/'automatic-closure.json').read_text())
        assert len(state['stopped'])==4 and all(row['code']==0 for row in closure['teardown'])
        assert state['confirmed']==1
        for name in manifest:assert (server/name).read_bytes()==(out/(name+'.baseline')).read_bytes()
        if eof:
            assert not state['requests'] and closure['status']=='failed'
        else:
            assert [r['action'] for r in state['requests']]==['capture','publish','publish','publish','restore']
            assert state['inside'] is False and closure['status']=='completed'
            cleanup=json.loads((out/'case001/authority-cleanup.json').read_text());assert cleanup['native_original_ready']
        return dict(case='original-EOF-before-any-request' if eof else 'whole-main-confirm-publish-restore-teardown',requests=len(state['requests']),teardown_codes=[r['code'] for r in closure['teardown']],actual_confirmation_branch_exercised=True)


def main():
    source=Path(sys.argv[1]);results=[run_case(source),run_case(source,True)]
    output=Path(sys.argv[2]);output.write_text(json.dumps(dict(status='passed',cases=results,actual_native_fixture_sha256=ORIGINAL_SHA(source.read_bytes()).hexdigest(),actual_writer_fixture='volume-inside-actual-api-json001.json',transport_rehearsal='Actual ssh -tt plus exec tty true accepted positive and returned confirmed before any second startup.',limit='All external commands and time are stubbed; actual wrapper main/input/receipt/cleanup/launcher restore branches execute. No native action.'),indent=2)+'\n')
    print(json.dumps(dict(cases=len(results),output=str(output))))


if __name__=='__main__':main()
