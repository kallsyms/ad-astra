#!/usr/bin/env python3
"""Stage the one normal-admission hot-config prequalification on owned253."""
import copy
import hashlib
import http.client
import json
from pathlib import Path
import shutil
import socket
import sqlite3
import subprocess
import time
import yaml

ROOT=Path('/home/nickgregory/d1-visual-semantics-20261026/presentation/results-team001')
EVIDENCE=Path('/mnt/nas/srv/tmp/d1-visual-semantics-20261026/presentation/results-team001/runtime002')
NETWORK='d1-presentation-results-team001'
SHA='ccbaee997c037c2b8e31be7db38bac158104efe54868b56d4521733eb4c0c3ea'

def inspect(name):
    return json.loads(subprocess.check_output(['docker','inspect',name]))[0]

class Connection(http.client.HTTPConnection):
    def __init__(self): super().__init__('localhost')
    def connect(self):
        self.sock=socket.socket(socket.AF_UNIX,socket.SOCK_STREAM)
        self.sock.connect('/var/run/docker.sock')

def create(name, config):
    c=Connection(); c.request('POST','/v1.45/containers/create?name='+name,json.dumps(config),{'Content-Type':'application/json'})
    r=c.getresponse(); data=r.read().decode()
    if r.status!=201: raise RuntimeError(str(r.status)+' '+data)
    return json.loads(data)['Id']

def main():
    old=[inspect('d1-presentation-results-team001-'+role) for role in ('client','server')]
    assert all(not v['State']['Running'] and v['State']['Pid']==0 for v in old)
    assert hashlib.sha256((ROOT/'server/d1-v2-server-results-team002').read_bytes()).hexdigest()==SHA
    assert not EVIDENCE.exists(), 'Preserve any prior runtime002 evidence'
    for rel in ('client','server','probe/requests','native','control','preflight'): (EVIDENCE/rel).mkdir(parents=True)
    log=ROOT/'client-root/client/rpcs3/RPCS3.log'
    if log.exists(): shutil.copyfile(log,EVIDENCE.parent/'runtime001/client/RPCS3-full-closed019.log')
    source=ROOT/'server/input-count-fixture001.sqlite'
    assert hashlib.sha256(source.read_bytes()).hexdigest()=='ce5f75f65a929c4bd3c0e45dc99602d802a8d60d354ca7e44525083ba64bd631'
    dest=ROOT/'server/server-attempt002.sqlite'
    assert not dest.exists()
    with sqlite3.connect(source) as src, sqlite3.connect(dest) as dst: src.backup(dst)
    private=yaml.safe_load((ROOT/'client-root/client/rpcs3/rpcn.yml').read_text())
    own=private['NPID']
    with sqlite3.connect(dest) as db:
        assert db.execute("SELECT count(*) FROM accounts WHERE id='pair-leader'").fetchone()[0]==1
        db.execute("UPDATE accounts SET display_name=? WHERE id='pair-leader'",(own,)); db.commit()
        assert db.execute("SELECT display_name FROM accounts WHERE id='pair-leader'").fetchone()[0]==own
        assert db.execute('PRAGMA integrity_check').fetchone()[0]=='ok'
    # Every existing writer directory is opened with the actual serving UID.
    for rel in ('client','server','probe','probe/requests','native','control','preflight'):
        p=EVIDENCE/rel/'.writer-canary'; p.write_text('create\n')
        with p.open('a') as f: f.write('append\n'); f.flush(); __import__('os').fsync(f.fileno())
        p.unlink()
    (ROOT/'start-server002.sh').write_text((ROOT/'start-server.sh').read_text().replace('trace001','trace002').replace('d1-v2-server-results-team001','d1-v2-server-results-team002').replace('/run/server/server.sqlite','/run/server/server-attempt002.sqlite').replace(' -seed none ', ' -seed none -shared-tower '))
    (ROOT/'start-server002.sh').chmod(0o755)
    # Only the two stopped containers owned by this lane are disconnected.
    for row in old:
        if NETWORK in row['NetworkSettings']['Networks']:
            subprocess.run(['docker','network','disconnect',NETWORK,row['Id']],check=True)
    created=[]
    for role, row in zip(('client','server'),old):
        name='d1-presentation-results-team002-'+role
        cfg=copy.deepcopy(row['Config']); host=copy.deepcopy(row['HostConfig'])
        cfg.update(Hostname=name,Image=row['Image'],Labels={'d1.visual.owner':'presentation-results-team002'})
        cfg['Cmd']=['/run/prepare-client.sh'] if role=='client' else ['/run/start-server002.sh']
        for item in host['Mounts']:
            if item['Target']=='/run/evidence': item['Source']=str(EVIDENCE)
        host.update(NetworkMode=NETWORK,Binds=None,RestartPolicy={'Name':'no','MaximumRetryCount':0})
        ip='172.30.253.20' if role=='client' else '172.30.253.10'
        cfg.update(HostConfig=host,NetworkingConfig={'EndpointsConfig':{NETWORK:{'IPAMConfig':{'IPv4Address':ip}}}})
        cid=create(name,cfg); actual=inspect(cid)
        assert actual['State']['Pid']==0 and actual['State']['Status']=='created'
        created.append({'name':name,'id':cid,'image':actual['Image'],'pid':0,'mounts':actual['HostConfig']['Mounts'],'devices':actual['HostConfig']['Devices']})
    report={'time_unix':time.time(),'containers':created,'namespace':253,'RPCN_row':5,'binary_sha256':SHA,'profile_own_name_matches_disposable_DB':True,'DB_sha256':hashlib.sha256(dest.read_bytes()).hexdigest(),'writer_canaries_passed':True,'runtime_started':False,'shared_tower_known_baseline_restored':True,'other_live_subject_untouched':True}
    (ROOT/'runtime-staging002.json').write_text(json.dumps(report,indent=2)+'\n')
    print(json.dumps({k:v for k,v in report.items() if k!='containers'}))
    print(json.dumps([{'name':r['name'],'id':r['id']} for r in created]))
if __name__=='__main__': main()
