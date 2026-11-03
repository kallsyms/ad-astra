#!/usr/bin/env python3
"""Follow only the authored Anomaly destination/player-spawn graph, offline."""
import hashlib
import json
import os
from pathlib import Path
import shutil
import subprocess
import sys

sys.path.insert(0, '/tmp/d1-visual-semantics-20261026/source/tools')
import package_sensor_catalog as package
from package_destination_map import export
from verify_package_tag_blocks import verify

BASE = Path('/home/nickgregory/d1-visual-semantics-20261026/presentation/results-team001/source')
ROOT = BASE / 'team-anomaly-destination006'
VIEW = Path('/tmp/d1-visual-semantics-20261026/presentation-team-anomaly004-view')
TOOL = Path('/home/nickgregory/d1-destination-core-20260926/tool')


def main():
    ROOT.mkdir()
    raw = ROOT / 'tags'
    raw.mkdir()
    original = next((BASE / 'team-anomaly004/raw').glob('80daa002_*.bin'))
    shutil.copyfile(original, raw / original.name)
    stages = []
    for stage in range(1, 9):
        value, missing = export(package.load_tags(raw), 0x80DAA002, selected=(0,))
        (ROOT / f'destination-step{stage:02d}.json').write_text(json.dumps(value, indent=2) + '\n')
        if not missing:
            result = {'destination': value, 'stages': stages, 'runtime': False,
                      'limit': 'Authored spawn resources only; collision/readiness and native Team IDs remain dynamic prerequisites.'}
            (ROOT / 'destination006.json').write_text(json.dumps(result, indent=2) + '\n')
            print(json.dumps({'complete': True, 'stages': len(stages), 'maps': len(value['maps'])}))
            return
        assert len(missing) <= 128, 'destination traversal exceeded its finite batch bound'
        check = verify(VIEW, missing)
        assert not check['issues'], check
        before = set(package.load_tags(raw))
        command = [str(TOOL / 'target/debug/examples/tag_meta'), str(VIEW), *missing,
                   '-v', 'd1_ttk', '-p', 'ps3', '--extract-dir', str(raw)]
        result = subprocess.run(command, cwd=VIEW, env=dict(os.environ, LD_LIBRARY_PATH=str(TOOL),
                                RAYON_NUM_THREADS='2'), capture_output=True, text=True)
        (ROOT / f'extract-step{stage:02d}.log').write_text(result.stdout + result.stderr)
        assert result.returncode == 0, result.stderr
        after = package.load_tags(raw)
        assert set(int(x, 16) for x in missing) <= set(after)
        stages.append({'stage': stage, 'requested': missing, 'compressed_block_verification': check,
                       'new_tags': len(set(after) - before)})
        print(json.dumps({'stage': stage, 'new_tags': len(set(after) - before)}), flush=True)
    raise RuntimeError('destination traversal exceeded eight authored-reference layers')


if __name__ == '__main__':
    main()
