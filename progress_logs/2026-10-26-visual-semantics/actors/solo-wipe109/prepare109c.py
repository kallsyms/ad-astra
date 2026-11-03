"""Preserve refused109 and build its finite private109b successor in RAM."""
import hashlib
import json
from pathlib import Path
import shutil
import subprocess

ROOT = Path('/dev/shm/d1-solo-wipe109')
OLD = Path('/tmp/d1-f37-walker111')


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def main():
    prior = ROOT / 'source109.json'
    assert sha(prior) == 'f9fc4ad0031d1907606d83edc00c23bd2975b4227dae18630716f1e4e22e770f'
    manifest = json.loads(prior.read_text())
    source, target = ROOT / 'source109', ROOT / 'source109b'
    assert not target.exists()
    target.mkdir()
    for row in manifest['files']:
        original = source / row['path']
        assert sha(original) == row['sha256'], row['path']
        copied = target / row['path']
        copied.parent.mkdir(parents=True, exist_ok=True)
        shutil.copyfile(original, copied)
    bap = target / 'v2/internal/bap'
    # Remove the refused assumption that Lair uses destinationStartup metadata.
    continuation = bap / 'visual_f37_continuation.go'
    continuation.write_text((OLD / 'source177/v2/internal/bap/visual_f37_continuation.go').read_text().replace('172.30.234.20', '172.31.209.20'))
    projection = bap / 'devils_lair_projection.go'
    code = projection.read_text()
    needle = '\tif effect == "objective.activate/devils_lair_barrier" {\n'
    assert code.count(needle) == 1
    hook = '''\tcommands, err = solo109ReadyCommands(a, effect, state, commands)
\tif err != nil {
\t\treturn err
\t}
'''
    projection.write_text(code.replace(needle, hook + needle))
    helper = bap / 'visual_solo_wipe109.go'
    helper.write_bytes((ROOT / 'input/visual_solo_wipe109.go.txt').read_bytes())
    test = bap / 'solo_wipe109_test.go'
    test.write_bytes((ROOT / 'input/solo_wipe109b_test.go.txt').read_bytes())
    changed = [continuation, projection, helper, test]
    subprocess.run(['/usr/local/go/bin/gofmt', '-w', *map(str, changed)], check=True)
    rows = []
    for path in sorted(target.rglob('*')):
        if path.is_file():
            rows.append({'path': str(path.relative_to(target)), 'bytes': path.stat().st_size, 'sha256': sha(path)})
    receipt = {key: value for key, value in manifest.items() if key != 'files'}
    receipt.update({'supersedes_refused_manifest': str(prior), 'supersedes_refused_sha256': sha(prior),
                    'private109b_delta': [str(path.relative_to(target)) for path in changed],
                    'ordinary_checkpoint_boundary': 'Production insertion160; checkpoint lifecycle reconstruction and transport readmission do not execute this fixture-only cold16 adapter.',
                    'files': rows})
    output = ROOT / 'source109b.json'
    output.write_text(json.dumps(receipt, indent=2) + '\n')
    print('frozen source109b', len(rows), sha(output))


if __name__ == '__main__':
    main()
