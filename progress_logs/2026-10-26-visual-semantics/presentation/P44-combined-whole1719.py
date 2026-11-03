#!/usr/bin/env python3
"""Select original complete C/E target envelopes and source retirement evidence."""
import hashlib
import importlib.util
import json
from pathlib import Path
import sqlite3

ROOT=Path('/home/nickgregory/d1-visual-semantics-20261026/presentation/policy-scope1628')
spec=importlib.util.spec_from_file_location('prior1676',ROOT/'local-tools/P44-actual1676.py')
prior=importlib.util.module_from_spec(spec);spec.loader.exec_module(prior)


def sha(path):return hashlib.sha256(path.read_bytes()).hexdigest()


def leg(reader,name,ram,window,closed):
    folder=ram/'evidence'/window
    run=json.loads((folder/'window-result.json').read_text())
    assert run['status']=='captured' and run['expected_native_target_observed'] and run['original_startup_retired']
    initial=run['original_pending'];after=run['original_after_window']
    assert initial['startup']['status']=='pending' and after['startup']['status']=='retired'
    assert {k:v for k,v in initial['startup'].items() if k!='status'}=={k:v for k,v in after['startup'].items() if k!='status'}
    assert initial['scene']=='route-7-0' and after['scene']=='route-6-0'
    frames=[];pins=[]
    for path in sorted((ROOT/f'evidence/server-{name}/traces').glob('connection-*.bap.jsonl')):
        raw=path.read_bytes();assert raw.endswith(b'\n')
        pins.append(dict(path=str(path),bytes=len(raw),sha256=hashlib.sha256(raw).hexdigest()))
        frames.extend(row for row in map(json.loads,raw.splitlines()) if row.get('kind')=='bap_frame')
    assert len({r['frame_order'] for r in frames})==len(frames)
    history=[];whole=[]
    for frame in sorted(frames,key=lambda row:row['frame_order']):
        if frame['id']!=9:continue
        raw=bytes.fromhex(frame['payload_hex'])
        if len(raw)<17 or int.from_bytes(raw[9:13],'big')!=5:continue
        assert len(raw)==17+int.from_bytes(raw[13:17],'big')
        stream=prior.sensor_records(raw[17:],True)
        for target in stream['records']:
            if (target['key'],target['variant'],target['index'])!=('8bd80dbe',5,0):continue
            decoded=prior.decode(reader,target)
            meta=dict(frame=frame['frame_order'],time=frame['frame_ts'],connection=frame['conn_index'],
                      context=frame['context'],epoch=stream['epoch'],sequence=stream['sequence'])
            history.append(dict(meta,**decoded['summary']))
            if decoded['summary']['Marker']==0 or len(history)==1:
                parts=[]
                for part in stream['records']:
                    item=dict(record=part)
                    if (part['key'],part['variant']) in [('8bd80dbe',5),('4786c0e0',15)]:
                        # Non-present2bit F5 placeholders are not authority updates.
                        if part['bits']>2:item['native']=prior.decode(reader,part)
                        else:item['scope']='Retained exact2bit placeholder; not a target authority update.'
                    else:item['scope']='Opaque companion retained with exact framing/bits; no semantic decode claim.'
                    parts.append(item)
                whole.append(dict(meta,envelope_hex=raw.hex(),envelope_sha256=hashlib.sha256(raw).hexdigest(),
                                  stream=stream,decoded_target=decoded,parts=parts))
    positive=[row for row in history if row['Marker']==0]
    assert len(positive)==(0 if name=='C' else 1)
    for row in history:
        assert row['argument_count']==0 and row['Arguments']==[] and row['Source']==[0x811c9dc5,0,32767]
        assert (row['StartTick'],row['Marker'])==(-1,255) or name=='E' and row['StartTick']==positive[0]['StartTick'] and row['Marker']==0
    if positive:
        assert positive[0]['StartTick']<initial['startup']['targetTick']
        assert positive[0]['time']*1000<initial['startup']['deadline']
    with sqlite3.connect('file:'+str(ROOT/f'server/closed-{name}{closed}.sqlite')+'?mode=ro',uri=True) as db:
        state=json.loads(db.execute('select state_json from game_instances where id=?',(initial['instance'],)).fetchone()[0])['state']
        events=[dict(revision=revision,event=json.loads(raw)) for revision,raw in db.execute(
            'select revision,event_json from game_events where instance_id=? order by revision',(initial['instance'],))]
    elapsed,=[r['event']['data'] for r in events if r['event']['type']=='mission.startup.presentation.elapsed']
    assert elapsed==dict(atUnixMilli=initial['startup']['deadline'],cancelled=True,deadline=initial['startup']['deadline'])
    assert state['scopeDiagnostic1623']==dict(first=True,duplicate=False)
    assert state['presentationCues']['presentation/scope-proof']['owner']==('scene' if name=='C' else 'activity')
    native=[]
    for path in sorted(folder.glob('[0-9]*.json')):
        row=json.loads(path.read_text())
        if not row.get('qualified'):continue
        target=row['controllers']['0'];binding=target['binding']
        native.append(dict(path=str(path),sha256=sha(path),start=row['observed_unix'],end=row.get('finished_unix'),
            Current=row['context']['Current'],binding_pair=binding['pair'],receiver=binding['receiver'],
            sensor_handle=target['sensor_handle'],sensor=target['sensor'],StartTick=target['StartTick'],Marker=target['Marker']))
    identities={tuple(row['binding_pair'])+(row['receiver'],row['sensor_handle'],row['sensor']) for row in native}
    assert len(identities)==1 and {row['Current'] for row in native}=={56,48}
    for row in native:
        assert (row['StartTick'],row['Marker'])==(-1,255) or name=='E' and (row['StartTick'],row['Marker'])==(positive[0]['StartTick'],0)
    assert native[-1]['Current']==48
    if name=='E':assert native[-1]['StartTick']==positive[0]['StartTick']
    chosen={'pending-source.png','post-198.png','post-457.png'} if name=='C' else {'pending-source.png','post-180.png','post-419.png'}
    originals=[row for row in run['steps'] if row['kind']=='original' and Path(row['path']).name in chosen]
    assert len(originals)==3 and all(row['both_qualified'] for row in originals)
    paths={Path(row[key]).name for row in originals for key in ('before','after')}
    full=[]
    for path in sorted(folder.glob('[0-9]*.json')):
        if path.name in paths:full.append(dict(path=str(path),sha256=sha(path),sample=json.loads(path.read_text())))
    assert len(full)==6
    return dict(leg=name,run=run,trace_pins=pins,whole_target_envelopes=whole,target_history=history,
        original_startup=initial,after_window=after,source_events=events,scope_intent=state['presentationCues']['presentation/scope-proof'],
        receiver_identity_survives_current_crossing=True,native_timeline=native,selected_originals=originals,selected_full_brackets=full,
        active_child_sampled=False)


def main():
    elf=Path('/home/nickgregory/d1c/rpcs3-config/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.ca.elf')
    assert sha(elf)=='c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8'
    reader=prior.NativeSchemaReader(prior.ElfImageClient(elf,0x10000))
    c=leg(reader,'C',Path('/dev/shm/d1-presentation-policy1680-234-C'),'window-C1692',1693)
    e=leg(reader,'E',Path('/dev/shm/d1-presentation-policy1707-234-E'),'window-E1717',1718)
    result=dict(id='P44-combined-whole1719',canonical_ELF_sha256=sha(elf),C=c,E=e,
        limits=['Original full envelopes/framing and target fields are exact; mixed startup companions are explicitly opaque where labelled.',
                'Stable controller receiver/sensor identities establish retained authority lifetime, not active child execution.',
                'No specific Skywatch subtitle, audio, silence or absence result from this decoder.',
                'C used original1679 setup; E added only the bounded zero-target read-only settling1706. Native policy/binary/fixtures are held.',
                'Same-occurrence reconnect remains pending.'])
    out=ROOT/'evidence/combined-whole1719.json';out.write_text(json.dumps(result,indent=2)+'\n')
    print(json.dumps(dict(status='pass',path=str(out),bytes=out.stat().st_size,sha256=sha(out),
        C_target_history=len(c['target_history']),E_target_history=len(e['target_history']),
        E_active=[r for r in e['target_history'] if r['Marker']==0])))


if __name__=='__main__':main()
