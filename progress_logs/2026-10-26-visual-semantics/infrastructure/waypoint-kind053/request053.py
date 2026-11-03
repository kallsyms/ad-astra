"""Finite Kind9/1/8 atomic requests; uncertain outcomes never receive a retry."""
import argparse
import copy
import hashlib
import json
import os
from pathlib import Path
import time

ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/infrastructure/waypoint-kind053')
OUT = Path('/mnt/nas/srv/tmp/d1-visual-semantics-20261026/infrastructure/waypoint-kind053/evidence')
SOURCE = '62770864932c0ca5aee9835324a46f4700d12b248e24133eb1baa40c573d2b1a'
TARGET = dict(Registry=0x1200A031, Family=44, Index=42)
NULL = dict(Registry=0x811C9DC5, Family=-1, Index=-1)
LABELS = ('inspect','capture1','publish1','restore1','capture8','publish8','restore8')


def require(condition, message):
    if not condition:
        raise RuntimeError(message)


def context(value):
    require(value['catalog']=='restoration' and value['current']['Index']==56 and value['epoch']==0
            and value['character_key']=='2000000011f35ec8', 'exact fresh Restoration admission required')
    return value


def authority(value, kind):
    point=value['Waypoints'][0]
    require(value['Phase']==3 and point['Kind']==kind and point['Target']==TARGET
            and point['MapBubble']==7 and point['Source']==NULL
            and all(p['Kind']==0 for p in value['Waypoints'][1:]), 'opening objective/held target differs')
    return value


def binary():
    return json.loads((ROOT/'input/binary053.json').read_text())['sha256']


def prior(label):
    value=json.loads((ROOT/'probe/requests-v4'/(label+'.receipt.json')).read_text())
    require(value['binary_sha256']==binary() and value['source_digest']==SOURCE, 'prior package differs')
    return value


def send(label):
    archive=ROOT/'probe/requests-v4'
    archive.mkdir(parents=True,exist_ok=True)
    action='inspect' if label=='inspect' else next(a for a in ('capture','publish','restore') if label.startswith(a))
    kind=int(label[-1]) if label!='inspect' else None
    request=dict(case_id='P01-KIND053D-'+label, action=action, scope='activity',domain='objective',
                 catalog='restoration',registry=0x1200A031,family=32,
                 sensor_name='cosmo_m0_5_phase00_delta_s.obj_m0_5_o1._player_objective')
    baseline=None
    if label!='inspect':
        inspected=context(prior('inspect')['result'])
        request.update(expected_session_id=inspected['session_id'],baseline_id='P01-KIND053D-baseline'+str(kind))
        if label=='capture8':
            authority(prior('restore1')['result']['committed'],9)
        if action!='capture':
            captured=context(prior('capture'+str(kind))['result'])
            require(all(captured[k]==inspected[k] for k in ('session_id','current','generation','occurrence','epoch','character_key')),
                    'captured lifetime differs')
            baseline=authority(captured['baseline'],9)
            native=json.loads((OUT/'client'/('before-'+label+'.json')).read_text())
            expected=9 if action=='publish' else kind
            require(native['mode']=='read-only' and native['before']['waypoint_kind']==expected
                    and native['after']['waypoint_kind']==expected and native['after']['current_ordinal']==56,
                    'fresh native predecessor differs')
            require(0<=time.time()-native['finished_unix']<=3, 'native predecessor is stale')
            if action=='publish': request.update(field='/Waypoints/0/Kind',value=kind)
            else:
                authority(prior('publish'+str(kind))['result']['committed'],kind)
    request['deadline_unix_milli']=int((time.time()+5)*1000)
    blob=(json.dumps(request,indent=2)+'\n').encode()
    digest=hashlib.sha256(blob).hexdigest()
    # This exclusive archive includes refused/uncertain attempts; no replay.
    with (archive/(label+'.json')).open('xb') as stream:
        stream.write(blob);stream.flush();os.fsync(stream.fileno())
    active=ROOT/'server/probe-request053.json'
    active.parent.mkdir(exist_ok=True)
    if active.exists():
        require(any(active.read_bytes()==p.read_bytes() for p in archive.glob('*.json')
                    if not p.name.endswith('.receipt.json')), 'foreign active request')
    pending=active.with_name(label+'.pending')
    with pending.open('xb') as stream:
        stream.write(blob);stream.flush();os.fsync(stream.fileno())
    os.replace(pending,active)
    journal=OUT/'probe/receipt.json'
    while time.time()<request['deadline_unix_milli']/1000+8:
        for line in journal.read_text().splitlines() if journal.exists() else []:
            try: row=json.loads(line)
            except json.JSONDecodeError: continue
            if row.get('request_sha256')!=digest or row.get('status')=='planned': continue
            with (archive/(label+'.receipt.json')).open('x') as stream:
                stream.write(json.dumps(row,indent=2)+'\n')
            echoed=dict(case_id='',action='',scope='',domain='',expected_session_id='',catalog='',registry=0,
                        family=0,sensor_name='',baseline_id='',field='',value=None,setup_state=None,
                        parameters=None,deadline_unix_milli=0)
            echoed.update(request)
            require(row.get('request')==echoed and row.get('binary_sha256')==binary()
                    and row.get('source_digest')==SOURCE, 'receipt package/request differs; never resend')
            require(row.get('status')==('observed' if action in ('inspect','capture') else 'written'),
                    'refused or uncertain request; never resend')
            result=context(row['result'])
            if action=='capture': authority(result['baseline'],9)
            if baseline is not None:
                before=copy.deepcopy(baseline)
                desired=copy.deepcopy(baseline)
                if action=='publish': desired['Waypoints'][0]['Kind']=kind
                else: before['Waypoints'][0]['Kind']=kind
                require(result['before']==before and result['captured_baseline']==baseline
                        and result['requested']==desired and result['committed']==desired,
                        'whole authority/sibling equality refused; never resend')
            if action=='inspect':
                (ROOT/'initial-context.json').write_text(json.dumps(result,indent=2)+'\n')
            print(json.dumps({'label':label,'status':row['status'],'request_sha256':digest}))
            return
        time.sleep(.05)
    raise RuntimeError('terminal receipt absent; preserve outcome and never resend')


if __name__=='__main__':
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument('label',choices=LABELS)
    send(parser.parse_args().label)
