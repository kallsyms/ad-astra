"""Check answer references and execution evidence; does not grade causal truth."""
from pathlib import Path
from collections import Counter
import gzip
import json
import re

ROOT=Path(__file__).resolve().parent
WORK=Path('/private/tmp/d1-model-video-20261021')


def inspect_run(directory):
    launch=json.loads((directory/'launch.json').read_text())
    receipt=json.loads((directory/'receipt.json').read_text())
    workspace=WORK/'jobs'/directory.name
    result={'name':directory.name,'launch':{k:launch[k] for k in
            ('model_requested','effort','condition','stage','mission','chunk','image_attachments')},
            'receipt':receipt,'structural_errors':[],'review_flags':[]}
    errors=result['structural_errors']
    if not receipt.get('valid'):
        return result
    answer=json.loads((directory/'answer.json').read_text())
    manifest=json.loads((workspace/'manifest.json').read_text())
    frame_times={f['seconds'] for f in manifest['frames']}
    first,last=manifest['clip_start_seconds'],manifest['clip_end_seconds']
    graph=json.loads((WORK/'assets'/launch['mission']/'geometry/encounter-graph.json').read_text())
    controllers={f"{c['key']}:{c['variant']}:{c['index']}" for c in graph['controllers']}
    feature_rows=[f for p in (WORK/'assets'/launch['mission']/'geometry').glob('map-*.json')
                  for f in json.loads(p.read_text())]
    features={f['id'] for f in feature_rows}
    resource_keys={f.get('key') for f in feature_rows if f.get('key')}
    required_fields={
        'events': ['id','start_seconds','end_seconds','kind','description','evidence_frames','observed_vs_inferred','uncertainty'],
        'movement': ['start_seconds','end_seconds','description','region','map_bubble','feature_ids','controller_ids','player_xyz','confidence','evidence_frames','uncertainty'],
        'causal_hypotheses': ['effect_event_ids','candidate_cause','cause_event_ids','evidence_frames','feature_ids','controller_ids','support','confidence','alternatives','needed_to_discriminate'],
    }
    for section,fields in required_fields.items():
        for index,record in enumerate(answer[section]):
            missing=[field for field in fields if field not in record]
            if missing:
                errors.append(f'{section}[{index}]: missing required fields {missing}')
    event_ids=[e['id'] for e in answer['events']]
    if len(event_ids)!=len(set(event_ids)):
        errors.append('duplicate event IDs')
    for section in ('events','movement','causal_hypotheses'):
        for index,record in enumerate(answer[section]):
            prefix=f'{section}[{index}]'
            if 'start_seconds' in record:
                a,b=record['start_seconds'],record['end_seconds']
                if not first<=a<=b<=last:
                    errors.append(f'{prefix}: interval {a}–{b} outside {first}–{last}')
            for time in record.get('evidence_frames',[]):
                if time not in frame_times:
                    errors.append(f'{prefix}: unavailable frame {time}')
            for field,known in [('feature_ids',features),('controller_ids',controllers),
                                ('effect_event_ids',set(event_ids)),('cause_event_ids',set(event_ids))]:
                for reference in record.get(field,[]):
                    if field=='controller_ids' and reference not in controllers and reference in resource_keys:
                        result['review_flags'].append(f'{prefix}: {reference} is a known resource key, not a controller row')
                        continue
                    if reference not in known:
                        errors.append(f'{prefix}: unknown {field} reference {reference}')
            if section=='causal_hypotheses':
                overlap=set(record.get('cause_event_ids',[])) & set(record.get('effect_event_ids',[]))
                if overlap:
                    result['review_flags'].append(f'{prefix}: coarse causal record overlaps its cause/effect event IDs {sorted(overlap)}; split before graph use')
            if record.get('player_xyz') is not None:
                result['review_flags'].append(f'{prefix}: player coordinate claim needs independent registration')
    if answer['last_location'].get('player_xyz') is not None:
        result['review_flags'].append('last_location: player coordinate claim needs independent registration')
    if answer['coverage'].get('audio_available') is not False:
        errors.append('claims audio available')
    if receipt.get('observations_preserved') is False:
        errors.append('staged output changed frozen observations')
    if launch['mission']=='spire':
        aliases=json.loads((WORK/'assets/spire/geometry/region-aliases.json').read_text())['aliases']
        def normalized(value):
            return str(value).lower().replace('’', "'").removeprefix('the ').strip()
        lookup={normalized(name):key for key,name in aliases.items()}
        for index,segment in enumerate(answer['movement']):
            expected=lookup.get(normalized(segment.get('region')))
            actual=segment.get('map_bubble')
            if expected is not None and actual is not None and str(actual)!=expected:
                result['review_flags'].append(f'movement[{index}]: supplied region alias expects map {expected}, got {actual}; review boundary wording')
    tool_counts=Counter()
    reads=[]
    commands=[]
    messages=[json.loads(line) for line in gzip.open(directory/'events.jsonl.gz','rt') if line.startswith('{')]
    result['transport_errors']=[m.get('message',m.get('error')) for m in messages if m.get('type')=='error']
    for message in messages:
        if message.get('type')=='item.completed':
            item=message.get('item',{})
            kind=item.get('type','unknown')
            if kind not in ('agent_message','reasoning'):
                tool_counts[kind]+=1
            if item.get('command'):
                commands.append(item['command'])
        body=message.get('message',{})
        for block in body.get('content',[]) if isinstance(body,dict) else []:
            if not isinstance(block,dict) or block.get('type')!='tool_use':
                continue
            name=block.get('name','unknown')
            tool_counts[name]+=1
            arguments=block.get('input',{})
            if name=='Read':
                reads.append(arguments.get('file_path'))
            if name=='Bash':
                commands.append(arguments.get('command',''))
    result['tool_counts']=dict(tool_counts)
    result['direct_read_paths']=reads
    result['shell_commands']=commands
    result['events']=len(answer['events'])
    result['movement_segments']=len(answer['movement'])
    result['hypotheses']=len(answer['causal_hypotheses'])
    result['confidence_counts']=dict(Counter(x['confidence'] for x in answer['causal_hypotheses']))
    result['evidence_limit']='Attachments prove delivery, not exhaustive perception. Codex exec 0.163.0 JSONL omits image-view items, so its logged tool counts and image-read paths are incomplete. Claude Read paths are separately logged. Identifier validity is not causal correctness.'
    return result


if __name__=='__main__':
    reports=[]
    for p in sorted((ROOT/'runs').iterdir()):
        if not (p/'receipt.json').exists():
            continue
        try:
            reports.append(inspect_run(p))
        except (KeyError,TypeError,ValueError) as error:
            reports.append({'name':p.name,
                'launch':json.loads((p/'launch.json').read_text()),
                'receipt':json.loads((p/'receipt.json').read_text()),
                'structural_errors':[f'audit schema failure: {error}'], 'review_flags':[]})
    (ROOT/'audit.json').write_text(json.dumps(reports,indent=2)+'\n')
    for r in reports:
        print(r['name'],r['receipt'].get('seconds'),r.get('events'),
              'errors',len(r['structural_errors']),'flags',len(r['review_flags']))
