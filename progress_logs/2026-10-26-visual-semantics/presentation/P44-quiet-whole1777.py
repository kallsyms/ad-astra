#!/usr/bin/env python3
"""Decode complete quiet F/G target envelopes and exact child/source evidence."""
import hashlib
import importlib.util
import json
from pathlib import Path
import sqlite3

ROOT=Path('/home/nickgregory/d1-visual-semantics-20261026/presentation/quiet-scope1753')
PRIOR=ROOT.parent/'policy-scope1628/local-tools/P44-actual1676.py'
assert hashlib.sha256(PRIOR.read_bytes()).hexdigest()=='3eb38ec20c7121dd092d7db0d845b9086cab87b9c49d4058af8c8bd497f8bd5f'
spec=importlib.util.spec_from_file_location('prior1676',PRIOR)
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
    assert len(positive)==(0 if name=='F' else 1)
    for row in history:
        assert row['argument_count']==0 and row['Arguments']==[] and row['Source']==[0x811c9dc5,0,32767]
        assert (row['StartTick'],row['Marker'])==(-1,255) or name=='G' and row['StartTick']==positive[0]['StartTick'] and row['Marker']==0
    if positive:
        assert positive[0]['StartTick']==positive[0]['sequence']-1
        assert positive[0]['time']*1000>initial['startup']['deadline']
    with sqlite3.connect('file:'+str(ROOT/f'server/closed-{name}{closed}.sqlite')+'?mode=ro',uri=True) as db:
        state=json.loads(db.execute('select state_json from game_instances where id=?',(initial['instance'],)).fetchone()[0])['state']
        events=[dict(revision=revision,event=json.loads(raw)) for revision,raw in db.execute(
            'select revision,event_json from game_events where instance_id=? order by revision',(initial['instance'],))]
    elapsed,=[r['event']['data'] for r in events if r['event']['type']=='mission.startup.presentation.elapsed']
    assert set(elapsed)=={'atUnixMilli','cancelled','deadline'}
    assert elapsed['cancelled'] is True and elapsed['deadline']==initial['startup']['deadline']
    assert elapsed['atUnixMilli']>=elapsed['deadline']
    assert state['scopeDiagnostic1623']==dict(first=True,duplicate=False)
    assert state['presentationCues']['presentation/scope-proof']['owner']==('scene' if name=='F' else 'activity')
    native=[]
    phase1=[]
    for path in sorted(folder.glob('[0-9]*.json')):
        row=json.loads(path.read_text())
        if not row.get('qualified'):continue
        target=row['controllers']['0'];binding=target['binding']
        child=target['child_observation']
        if child.get('phase1_callback_eligible'):
            phase1.append(dict(path=str(path),sha256=sha(path),sample=row))
        native.append(dict(path=str(path),sha256=sha(path),start=row['observed_unix'],end=row.get('finished_unix'),
            Current=row['context']['Current'],binding_pair=binding['pair'],receiver=binding['receiver'],
            sensor_handle=target['sensor_handle'],sensor=target['sensor'],StartTick=target['StartTick'],Marker=target['Marker']))
    identities={tuple(row['binding_pair'])+(row['receiver'],row['sensor_handle'],row['sensor']) for row in native}
    assert len(identities)==1 and {row['Current'] for row in native}=={56,48}
    for row in native:
        assert (row['StartTick'],row['Marker'])==(-1,255) or name=='G' and (row['StartTick'],row['Marker'])==(positive[0]['StartTick'],0)
    assert native[-1]['Current']==48
    if name=='G':assert native[-1]['StartTick']==positive[0]['StartTick']
    chosen={'post-314.png'} if name=='F' else {'post-301.png','post-307.png'}
    originals=[row for row in run['steps'] if row['kind']=='original' and Path(row['path']).name in chosen]
    assert len(originals)==len(chosen) and all(row['both_qualified'] for row in originals)
    paths={Path(row[key]).name for row in originals for key in ('before','after')}
    full=[]
    for path in sorted(folder.glob('[0-9]*.json')):
        if path.name in paths:full.append(dict(path=str(path),sha256=sha(path),sample=json.loads(path.read_text())))
    assert len(full)==2*len(chosen)
    assert bool(phase1)==(name=='G')
    for item in full:
        target=item['sample']['controllers']['0']
        child=target['child_observation']
        assert item['sample']['context']['Current']==48
        assert child['state']==(0 if name=='F' else 2)
        assert bool(child.get('phase1_callback_eligible'))==(name=='G')
    run_summary={key:value for key,value in run.items() if key!='steps'}
    summary=dict(qualified_samples=len(native),first=native[0],last=native[-1],
                 current_counts={str(current):sum(row['Current']==current for row in native) for current in (56,48)},
                 phase1_samples=len(phase1),first_phase1=phase1[0] if phase1 else None)
    return dict(leg=name,run=run_summary,run_pin=dict(path=str(folder/'window-result.json'),sha256=sha(folder/'window-result.json')),
        trace_pins=pins,whole_target_envelopes=whole,target_history=history,
        original_startup=initial,after_window=after,
        source_events=[row for row in events if row['event']['type']=='mission.startup.presentation.elapsed'],
        scope_intent=state['presentationCues']['presentation/scope-proof'],
        startup_timer_processing_lateness_ms=elapsed['atUnixMilli']-elapsed['deadline'],
        receiver_identity_survives_current_crossing=True,native_check_summary=summary,
        selected_originals=originals,selected_full_brackets=full)


def main():
    elf=Path('/home/nickgregory/d1c/rpcs3-config/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.ca.elf')
    assert sha(elf)=='c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8'
    reader=prior.NativeSchemaReader(prior.ElfImageClient(elf,0x10000))
    f=leg(reader,'F',Path('/dev/shm/d1-p44-quiet1753-234/F'),'window-F1764',1765)
    g=leg(reader,'G',Path('/dev/shm/d1-p44-quiet1753-234/G'),'window-G1774',1775)
    result=dict(id='P44-quiet-whole1777',canonical_ELF_sha256=sha(elf),F=f,G=g,
        limits=['Original complete target envelopes and canonical fields are decoded, including fresh sequence-minus-one StartTick after the common20s pre-planner wait.',
                'All qualified samples preserve exact per-leg receiver/sensor identity across56-to48; samples are not a continuous lifetime claim.',
                'Full-generation child/kind5 phase1 and raw returned dialogue pair support the selected originals; a raw pair alone is not an active-manager entry proof.',
                'selectedDuration9.302 is authored duration, never elapsed age. No calibrated photon onset, audio, pan, gain or reconnect proof.',
                'Caption reading is independently reviewed from unaltered selected originals. Cold runs differ in natural daylight; no exact-render/pixel ratio claim.'])
    out=ROOT/'evidence/quiet-whole1777.json';out.write_text(json.dumps(result,indent=2)+'\n')
    print(json.dumps(dict(status='pass',path=str(out),bytes=out.stat().st_size,sha256=sha(out),
        F_target_history=len(f['target_history']),G_target_history=len(g['target_history']),
        G_active=[row for row in g['target_history'] if row['Marker']==0],
        F_native=f['native_check_summary']['qualified_samples'],G_native=g['native_check_summary']['qualified_samples'],
        G_phase1=g['native_check_summary']['phase1_samples'])))


if __name__=='__main__':main()
