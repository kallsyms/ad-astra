#!/usr/bin/env python3
"""Compact actual logged output; never regenerate expected emissions from policy."""
from collections import Counter
import gzip
import hashlib
import json
from pathlib import Path
import re

out=Path('/mnt/nas/srv/tmp/d1-strike-second-pass-20261022/assets/will-of-crota')
for label,log in [('intake','intake-tests.log'),('final','final-checks.log')]:
    lines=(out/log).read_text().splitlines()
    outputs={name:[] for name in ['STRIKE_AUDIO_RUNTIME_JSON','WILL_MUSIC_RUNTIME','WILL_SECOND_PASS_RECOVERY','WILL_SECOND_PASS_WARNING']}
    for line in lines:
        for name,rows in outputs.items():
            marker=name+' '
            if marker in line:
                rows.append(json.loads(line.split(marker,1)[1]))
    for name,rows in outputs.items():
        if not rows:
            continue
        if name=='WILL_MUSIC_RUNTIME':
            (out/f'runtime-{label}.json').write_text(json.dumps(rows[0],indent=2)+'\n')
        else:
            with gzip.open(out/f'{name.lower()}-{label}.json.gz','wt') as handle:
                json.dump(rows,handle,indent=2)
    if label=='final':
        names=[re.search(r'^--- PASS: ([^( ]+)',line).group(1) for line in lines if line.startswith('--- PASS: ')]
        subcases=[line.strip().split('--- PASS: ',1)[1].split(' ',1)[0] for line in lines if line.startswith('    --- PASS: ')]
        summary=dict(top_level_passes=len(names),test_names=names,subcases=subcases,will_passes=sum('Will' in x for x in names),
                     failures=[line for line in lines if '--- FAIL:' in line or line=='FAIL'],
                     logged_output_counts={name:len(rows) for name,rows in outputs.items()})
        (out/'final-test-summary.json').write_text(json.dumps(summary,indent=2)+'\n')
for log in out.glob('*.log'):
    if log.stat().st_size>20000:
        (out/(log.name+'.gz')).write_bytes(gzip.compress(log.read_bytes(),mtime=0))
print((out/'final-test-summary.json').read_text())
