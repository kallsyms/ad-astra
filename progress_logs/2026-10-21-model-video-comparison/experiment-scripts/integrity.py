"""Verify supplied images, tasks, frozen observations and continuation provenance."""
from pathlib import Path
import hashlib
import json
from run_trials import ROOT, WORK


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def main():
    failures = []
    image_files = 0
    attachment_references = 0
    prompts = 0
    continuations = 0
    static_files = 0
    for manifest in (WORK/'assets').glob('*/chunk-*/input-hashes.json'):
        directory = manifest.parent
        for name, expected in json.loads(manifest.read_text()).items():
            if digest(directory/name) != expected:
                failures.append(f'original asset changed: {directory/name}')
            image_files += 1
    for directory in sorted((ROOT/'runs').iterdir()):
        if not (directory/'receipt.json').exists():
            continue
        launch = json.loads((directory/'launch.json').read_text())
        workspace = WORK/'jobs'/directory.name
        if digest(workspace/'TASK.md') != launch['prompt_sha256']:
            failures.append(f'task changed: {directory.name}')
        prompts += 1
        for subtree in ['geometry','surfaces']:
            base = workspace/subtree
            reference = WORK/'assets'/launch['mission']/'geometry' if subtree=='geometry' else WORK/'surface-assets'
            if not base.exists():
                continue
            for supplied in base.rglob('*'):
                if not supplied.is_file():
                    continue
                original = reference/supplied.relative_to(base)
                if not original.exists() or digest(supplied)!=digest(original):
                    failures.append(f'static source differs: {directory.name}/{supplied.relative_to(workspace)}')
                if supplied.stat().st_mtime>launch['started_unix']:
                    failures.append(f'static file modified after launch: {directory.name}/{supplied.relative_to(workspace)}')
                static_files += 1
        for name, expected in launch['image_hashes'].items():
            if digest(workspace/name) != expected:
                failures.append(f'attachment changed: {directory.name}/{name}')
            attachment_references += 1
        if (workspace/'frozen-observations.json').exists():
            original = WORK/'jobs'/directory.name.replace('-locate','-observe')/'answer.json'
            if launch['condition']=='cross_review':
                original = ROOT/'runs'/f"opus-{launch['mission']}-{launch['chunk']:02d}-full-combined"/'answer.json'
            if digest(original) != digest(workspace/'frozen-observations.json'):
                failures.append(f'frozen input differs from prior answer: {directory.name}')
        if (workspace/'previous-context.json').exists():
            chunk = launch['chunk']
            prior = ROOT/'runs'/f"{directory.name.split('-')[0]}-{launch['mission']}-{chunk-1:02d}-full-combined"/'answer.json'
            previous = json.loads(prior.read_text())
            context = json.loads((workspace/'previous-context.json').read_text())
            expected = {'last_location': previous['last_location'], 'recent_events': previous['events'][-8:],
                        'recent_movement': previous['movement'][-3:], 'unresolved': previous['unresolved']}
            for key, value in expected.items():
                if context.get(key) != value:
                    failures.append(f'continuation differs from previous output: {directory.name}/{key}')
            continuations += 1
    result = {'original_asset_files_checked': image_files, 'attachment_references_checked': attachment_references,
              'prompts_checked': prompts, 'continuations_checked': continuations, 'static_files_checked': static_files, 'failures': failures,
              'limit': 'Integrity and delivery checks do not prove all images were perceived or claims are correct.'}
    (ROOT/'input-integrity.json').write_text(json.dumps(result, indent=2)+'\n')
    print(json.dumps(result))


if __name__ == '__main__':
    main()
