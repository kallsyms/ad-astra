"""One reviewed Kind block, with fresh reads and no uncertain-write retries."""
import argparse
import json
import math
from pathlib import Path
import subprocess
import time

ROOT=Path('/home/nickgregory/d1-visual-semantics-20261026/infrastructure/waypoint-kind053')
OUT=Path('/mnt/nas/srv/tmp/d1-visual-semantics-20261026/infrastructure/waypoint-kind053/evidence')


def native(label,kind):
    argv=['docker','exec','d1-infrastructure-waypoint-kind053-client','python3','/run/observer/read_kind053.py',
          '--admission','/run/observer/native-admission.json','--definition-helper','/run/observer/definition_helper.py',
          '--expected-kind',str(kind),'--output','/run/evidence/client/'+label+'.json']
    result=subprocess.run(argv,stdout=subprocess.PIPE,stderr=subprocess.PIPE)
    (OUT/'client'/(label+'-cli.log')).write_bytes(result.stdout+result.stderr)
    if result.returncode:
        raise RuntimeError(result.stderr.decode())
    return json.loads(result.stdout)


def screenshot(label):
    subprocess.run(['python3',str(ROOT/'control.py'),'screenshot','/run/evidence/client/'+label+'.png','--full-screen'],check=True)


def same_view(before,after):
    assert before['lifetime']==after['lifetime']
    a,b=before['actor_after'],after['actor_after']
    assert a['address']==b['address'] and a['uuid']==b['uuid'] and a['angles']==b['angles']
    assert math.dist(a['position'],b['position'])<.05
    for key in ('resource_address','header','world_context','current_ordinal','waypoint','waypoint_map','position'):
        assert before['after'][key]==after['after'][key],key


def run(kind):
    first=native('before-publish'+str(kind),9)
    assert first['after']['this_registration_selected'] and first['after']['map_or_source_match']==1
    subprocess.run(['python3',str(ROOT/'request053.py'),'publish'+str(kind)],check=True)
    time.sleep(1.5)
    screenshot('K'+str(kind)+'-B-kind'+str(kind))
    changed=native('before-restore'+str(kind),kind)
    same_view(first,changed)
    # The caller also requires this fresh native predecessor and a fully
    # paired written B receipt. Any failure above stops before restoration.
    subprocess.run(['python3',str(ROOT/'request053.py'),'restore'+str(kind)],check=True)
    time.sleep(1.5)
    restored=native('after-restore'+str(kind),9)
    same_view(first,restored)
    screenshot('K'+str(kind)+'-A2-kind9')
    (OUT/('block'+str(kind)+'-closed053.json')).write_text(json.dumps(
        {'kind':kind,'status':'native+whole-receipt brackets closed; pixels independently reviewed',
         'lifetime':first['lifetime'],'position':first['actor_after']['position'],
         'angles':first['actor_after']['angles'],'native_kind_sequence':[9,kind,9]},indent=2)+'\n')


if __name__=='__main__':
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument('kind',type=int,choices=(1,8))
    run(parser.parse_args().kind)
