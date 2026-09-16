#!/usr/bin/env python3
"""Build a private runtime fixture directory without pcaps or transport keys.
Scans capture file literals in non-test v2 Go sources. JSONL fixtures retain
only the fields read by the runtime decoder. Payloads still contain historical
game state: keep the output private and mount it read-only, never serve it.
"""
import argparse
import hashlib
import json
from pathlib import Path
import re
import shutil


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('output', type=Path)
    args = parser.parse_args()
    root = Path(__file__).resolve().parents[1]
    if args.output.resolve() == root:
        parser.error('output must not be the repository root')
    args.output.mkdir(mode=0o700, parents=True, exist_ok=True)
    args.output.chmod(0o700)
    paths = {'captures/ps3/content/cdn-manifest-51273.pb'}
    for source in (root / 'v2').rglob('*.go'):
        if source.name.endswith('_test.go'):
            continue
        paths.update(re.findall(r'"(captures/[^"\n]+\.(?:jsonl|pb))"', source.read_text()))
    fields = ('kind', 'direction', 'conn_index', 'id', 'context', 'frame_order', 'payload_hex')
    manifest = []
    for name in sorted(paths):
        src, dst = root / name, args.output / name
        if src.resolve() == dst.resolve():
            raise SystemExit(f'output would overwrite source: {name}')
        if not src.is_file():
            raise SystemExit(f'missing runtime fixture: {name}')
        dst.parent.mkdir(parents=True, exist_ok=True)
        if src.suffix == '.jsonl':
            with src.open() as inp, dst.open('w') as out:
                for line in inp:
                    row = json.loads(line)
                    if row.get('kind') == 'bap_frame':
                        out.write(json.dumps({k: row[k] for k in fields if k in row}, separators=(',', ':'))+'\n')
        else:
            shutil.copyfile(src, dst)
        manifest.append({'path': name, 'bytes': dst.stat().st_size,
                         'sha256': hashlib.sha256(dst.read_bytes()).hexdigest()})
    (args.output / 'fixtures.json').write_text(json.dumps(manifest, indent=2)+'\n')
    print(f'{len(manifest)} files; {sum(r["bytes"] for r in manifest)} bytes')


if __name__ == '__main__':
    main()
