"""Publish immutable candidate outputs and readable views, not bulk source media."""
from pathlib import Path
import hashlib
import gzip
import json
import shutil

ROOT=Path(__file__).resolve().parent
WORK=Path('/private/tmp/d1-model-video-20261021')
DEST=Path('progress_logs/2026-10-21-model-video-comparison')
URLS={'guardian':'https://www.youtube.com/watch?v=ZPjk3nulFu8',
      'spire':'https://www.youtube.com/watch?v=6z7JGuC9hj8'}


def clock(seconds):
    return f'{int(seconds)//60:02d}:{int(seconds)%60:02d}'


def safe(value):
    return str(value).replace('|','\\|').replace('\n',' ')


def write_candidate(report):
    name=report['name']
    source=ROOT/'runs'/name
    workspace=WORK/'jobs'/name
    output=DEST/'candidates'/name
    output.mkdir(parents=True,exist_ok=True)
    for filename in ('answer.json','receipt.json','launch.json','receipt-before-wrapper-extraction.json'):
        if (source/filename).exists():
            shutil.copy2(source/filename,output/filename)
    for filename in ('TASK.md','manifest.json','frozen-observations.json','previous-context.json','input-hashes.json'):
        if (workspace/filename).exists():
            shutil.copy2(workspace/filename,output/filename)
    if not report['receipt'].get('valid'):
        return
    if report['receipt'].get('format_recovery'):
        if name.startswith('opus-'):
            messages=[json.loads(line) for line in gzip.open(source/'events.jsonl.gz','rt') if line.startswith('{')]
            original=next(m for m in reversed(messages) if m.get('type')=='result')['result']
        else:
            original=(workspace/'final.txt').read_text()
        expected=report['receipt']['format_recovery']['original_result_sha256']
        assert hashlib.sha256(original.encode()).hexdigest()==expected
        (output/'original-final-response.txt').write_text(original)
    answer=json.loads((source/'answer.json').read_text())
    video=URLS[report['launch']['mission']]
    events=['# Event and causal narrative','',
            'Unmodified model observations are in [answer.json](answer.json). This readable view is not a verified trigger specification. Audio was not supplied; dialogue observations refer to visible subtitles. Review warnings and limitations are in the comparison report.','',
            '[Movement narrative](movement.md) · [Actual task](TASK.md)','',
            '| Video time | Kind | Model observation | Evidence frames |',
            '| --- | --- | --- | --- |']
    for event in sorted(answer['events'],key=lambda e:(e['start_seconds'],e['end_seconds'],e['id'])):
        interval=f"{clock(event['start_seconds'])}–{clock(event['end_seconds'])}"
        link=f"{video}&t={int(event['start_seconds'])}s"
        description=event['description']
        if event['uncertainty']:
            description+=' Uncertainty: '+'; '.join(event['uncertainty'])
        events.append(f"| [{interval}]({link}) ({event['id']}) | {safe(event['kind'])} | {safe(description)} | {safe(', '.join(map(str,event['evidence_frames'])))} |")
    events+=['','## Candidate causal relationships','',
             'These are hypotheses. A source resource existing or referencing a volume does not prove the original server activation time.','']
    for i,hypothesis in enumerate(answer['causal_hypotheses'],1):
        events += [f"### {i}. Effects: {', '.join(hypothesis['effect_event_ids'])}",'',
                   hypothesis['candidate_cause'],'',
                   f"Model confidence: **{hypothesis['confidence']}**; support label: `{hypothesis['support']}`.",'',
                   f"Cause candidates: {', '.join(hypothesis['cause_event_ids']) or 'unresolved'}. Features: {', '.join(hypothesis['feature_ids']) or 'none'}. Controller/resource references: {', '.join(hypothesis['controller_ids']) or 'none'}.",'',
                   'Alternatives: '+('; '.join(hypothesis['alternatives']) or 'None listed.'),'',
                   'Evidence needed: '+hypothesis.get('needed_to_discriminate','[Not supplied by model.]'),'']
    if answer['unresolved']:
        events += ['## Remaining unknowns', '']
        for unknown in answer['unresolved']:
            if isinstance(unknown, str):
                events += ['- '+unknown, '']
            else:
                events += ['```json', json.dumps(unknown, indent=2), '```', '']
    (output/'narrative.md').write_text('\n'.join(events)+'\n')
    movement=['# Movement and candidate location narrative','',
              'These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.','',
              '[Event and causal narrative](narrative.md) · [Raw output](answer.json)','']
    for segment in answer['movement']:
        interval=f"{clock(segment['start_seconds'])}–{clock(segment['end_seconds'])}"
        movement += [f"## {interval}",'',segment['description'],'',
                     f"Proposed region: {segment['region'] or 'unknown'}; native map: {segment['map_bubble']}; confidence: {segment['confidence']}.",'',
                     f"Source feature candidates: {', '.join(segment['feature_ids']) or 'none'}.",
                     f"Controller/resource references: {', '.join(segment['controller_ids']) or 'none'}.",'',
                     'Uncertainty: '+('; '.join(segment['uncertainty']) or 'None listed.'),'']
    movement += ['## Final visible location','', '```json',json.dumps(answer['last_location'],indent=2),'```','']
    (output/'movement.md').write_text('\n'.join(movement)+'\n')


def main():
    DEST.mkdir(parents=True,exist_ok=True)
    reports=json.loads((ROOT/'audit.json').read_text())
    for report in reports:
        write_candidate(report)
    shutil.copy2(ROOT/'study-plan.md',DEST/'study-plan.md')
    shutil.copy2(ROOT/'audit.json',DEST/'audit.json')
    rows=['# Candidate index and execution measurements','',
          'One completed sample per cell, with separately retained infrastructure attempts. Wall time includes tool/service latency and is not a controlled throughput benchmark. Structural validity and reference counts are not semantic accuracy. Resource/controller field mix-ups and coarse self-referential causal records are review flags, not invented-source counts.','',
          '| Candidate | Status | Seconds | Events / movement / hypotheses | Structural issues | Review flags |',
          '| --- | --- | ---: | --- | ---: | ---: |']
    for r in reports:
        valid=r['receipt'].get('valid')
        label=f"[{r['name']}](candidates/{r['name']}/narrative.md)" if valid else r['name']
        rows.append(f"| {label} | {'complete' if valid else r['receipt']['exit_code']} | {r['receipt']['seconds']} | {r.get('events','–')} / {r.get('movement_segments','–')} / {r.get('hypotheses','–')} | {len(r['structural_errors'])} | {len(r['review_flags'])} |")
    (DEST/'candidate-index.md').write_text('\n'.join(rows)+'\n')
    scripts=DEST/'experiment-scripts'
    scripts.mkdir(exist_ok=True)
    for p in ROOT.glob('*.py'):
        shutil.copy2(p,scripts/p.name)
    shutil.copy2(ROOT/'geometry-source/mars_triangle_reader.py',scripts/'mars_triangle_reader.py')
    surface=DEST/'surface-followup'
    surface.mkdir(exist_ok=True)
    for p in (WORK/'surface-assets').iterdir():
        if p.suffix=='.png' or p.name=='index.json':
            shutil.copy2(p,surface/p.name)
    shutil.copy2(ROOT/'verified-sequence-ambiguity.json',DEST/'verified-sequence-ambiguity.json')
    for mission in ('guardian','spire'):
        source=WORK/'assets'/mission/'geometry'
        target=DEST/'static-inputs'/mission
        target.mkdir(parents=True,exist_ok=True)
        for p in source.iterdir():
            if not p.is_file():
                continue
            if p.suffix=='.json':
                (target/(p.name+'.gz')).write_bytes(gzip.compress(p.read_bytes(),mtime=0))
            elif p.suffix=='.png':
                shutil.copy2(p,target/p.name)
    sources={}
    for mission in ('guardian','spire'):
        geometry=WORK/'assets'/mission/'geometry'
        sources[mission]={str(p.relative_to(geometry)):hashlib.sha256(p.read_bytes()).hexdigest()
                          for p in geometry.rglob('*') if p.is_file()}
    (DEST/'static-input-hashes.json').write_text(json.dumps(sources,indent=2)+'\n')
    artifacts={str(p.relative_to(DEST)):hashlib.sha256(p.read_bytes()).hexdigest()
               for p in DEST.rglob('*') if p.is_file() and p.name!='artifact-hashes.json'}
    (DEST/'artifact-hashes.json').write_text(json.dumps(artifacts,indent=2)+'\n')
    print('Published',len(reports),'candidate execution records')


if __name__=='__main__':
    main()
