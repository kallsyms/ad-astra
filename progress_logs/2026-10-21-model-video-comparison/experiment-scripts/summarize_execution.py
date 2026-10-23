"""Summarize completed runs, input coverage, and separately retained attempts."""
from collections import Counter
from pathlib import Path
import gzip
import hashlib
import json
from run_trials import ROOT, WORK, MODELS


def expected_tags():
    tags = []
    for model in MODELS:
        for mission in ['guardian', 'spire']:
            for condition in ['numeric', 'rendered', 'dense']:
                tags.append(f'{model}-{mission}-04-{condition}-combined')
            for stage in ['observe', 'locate']:
                tags.append(f'{model}-{mission}-04-staged-{stage}')
            for chunk in range(15 if mission == 'guardian' else 12):
                tags.append(f'{model}-{mission}-{chunk:02d}-full-combined')
        tags += [f'{model}-spire-04-surfaces-combined', f'{model}-spire-11-cross_review-locate']
    return sorted(tags)


def main():
    completed = []
    pending = []
    recoveries = []
    for tag in expected_tags():
        directory = ROOT/'runs'/tag
        path = directory/'receipt.json'
        if not path.exists():
            pending.append(tag)
            continue
        receipt = json.loads(path.read_text())
        launch = json.loads((directory/'launch.json').read_text())
        if receipt.get('valid'):
            completed.append({'name': tag, 'launch': launch, 'receipt': receipt})
        else:
            pending.append(tag)
        if receipt.get('format_recovery'):
            recoveries.append({'name': tag, 'recovery': receipt['format_recovery']})
    attempts = []
    for path in sorted((ROOT/'runs').glob('*/attempt-*/receipt.json')):
        directory = path.parent
        errors = []
        stream = directory/'events.jsonl.gz'
        if stream.exists():
            for line in gzip.open(stream, 'rt'):
                if not line.startswith('{'):
                    continue
                message = json.loads(line)
                if message.get('type')=='error':
                    errors.append(message.get('message'))
        attempts.append({'path': str(directory.relative_to(ROOT/'runs')),
                         'receipt': json.loads(path.read_text()), 'stream_errors': errors,
                         'artifact_hashes': {p.name: hashlib.sha256(p.read_bytes()).hexdigest()
                                             for p in directory.iterdir() if p.is_file() and p.name!='pid'}})
    lanes = []
    for model in MODELS:
        for mission in ['guardian', 'spire']:
            selected = [r for r in completed if r['name'].startswith(f'{model}-{mission}-')
                        and r['launch']['condition']=='full']
            covered = set()
            for r in selected:
                manifest = json.loads((WORK/'jobs'/r['name']/'manifest.json').read_text())
                covered.update(frame['seconds'] for frame in manifest['frames']
                               if manifest['core_start_seconds'] <= frame['seconds'] < manifest['core_end_seconds'])
            duration = 1414 if mission=='guardian' else 1157
            first = min((r['launch']['started_unix'] for r in selected), default=None)
            last = max((r['launch']['started_unix']+r['receipt']['seconds'] for r in selected), default=None)
            lanes.append({'model':model, 'mission':mission, 'completed_chunks':len(selected),
                          'expected_chunks':15 if mission=='guardian' else 12,
                          'delivered_core_samples':len(covered), 'expected_core_samples':duration,
                          'missing_core_samples':sorted(set(range(duration))-covered),
                          'successful_call_seconds':round(sum(r['receipt']['seconds'] for r in selected),2),
                          'first_launch_to_last_completion_seconds':round(last-first,2) if first is not None else None})
    result = {'expected_executions':len(expected_tags()), 'completed_executions':len(completed),
              'pending_or_failed':pending, 'condition_counts':dict(Counter(r['launch']['condition'] for r in completed)),
              'lanes':lanes, 'format_recoveries':recoveries, 'retained_unsuccessful_attempts':attempts,
              'limits':'Delivery, timing and artifact checks do not establish exhaustive perception or semantic correctness. Reported token usage is cumulative across tool calls and may include repeated cached context. Provider list-price metadata is not an account bill.'}
    (ROOT/'execution-summary.json').write_text(json.dumps(result,indent=2)+'\n')
    print('Completed',len(completed),'of',len(expected_tags()),'executions;',len(pending),'pending; retained attempts',len(attempts))
    for lane in lanes:
        print(lane['model'],lane['mission'],lane['completed_chunks'],'chunks;',lane['delivered_core_samples'],'core samples')


if __name__ == '__main__':
    main()
