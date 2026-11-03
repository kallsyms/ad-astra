#!/usr/bin/env python3
"""Root-qualified Bronze row oracle, then the unchanged finite B/A2/cleanup."""
from pathlib import Path
import hashlib
import json
import re
import subprocess
import time

from PIL import Image

ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/presentation/nvidia-objective-count001')
EVIDENCE = ROOT / 'evidence/count-run003'
PROBE = ROOT / 'server/visual-probe-objective-count'
receipt_path = EVIDENCE / 'client/Bronze-oracle001.json'
if receipt_path.exists() or (PROBE / 'positive-A.json').exists():
    raise RuntimeError('preserve prior gate and refuse an automatic repeat')
rows = [json.loads(line) for line in (EVIDENCE / 'client/count-batch001.jsonl').read_text().splitlines()]
assert rows[-1]['kind'] == 'awaiting_actual_visual_A'
state = json.loads((PROBE / 'host-state.json').read_text())
assert state['count'] == 1
observations = []
positive = None
for name in ('A-phase3-first.png', 'A-settled.png'):
    original = EVIDENCE / 'client' / name
    digest = hashlib.sha256(original.read_bytes()).hexdigest()
    image_events = [row for row in rows if row['kind'] == 'image' and row['path'] == str(original)]
    assert len(image_events) == 1 and image_events[0]['sha256'] == digest
    derived = EVIDENCE / 'client' / (name[:-4] + '-Bronze-OCR-derived.png')
    assert not derived.exists()
    Image.open(original).crop((550, 190, 760, 245)).resize((840, 220)).save(derived)
    start = time.time()
    result = subprocess.run(['tesseract', str(derived), 'stdout', '--psm', '7'],
                            capture_output=True, text=True, timeout=5)
    normalized = re.sub('[^A-Z]', '', result.stdout.upper())
    observations.append(dict(source_image=name, source_image_sha256=digest,
                             roi=[550, 190, 760, 245], start=start, end=time.time(),
                             exit=result.returncode, stdout=result.stdout,
                             stderr=result.stderr, normalized=normalized))
    if result.returncode == 0 and normalized == 'BRONZETIER':
        positive = dict(source_image=name, source_image_sha256=digest, count=1,
                        actual_visual_oracle=True, oracle='BRONZE TIER row-selector text',
                        limit='Qualified row label; no discrete icon or numeric count claim.')
        break
with receipt_path.open('x') as stream:
    json.dump(dict(time=time.time(), observations=observations, positive=positive), stream, indent=2)
if positive:
    with (PROBE / 'positive-A.json').open('x') as stream:
        json.dump(positive, stream, indent=2)
    stage = 'B-A2'
else:
    stage = 'restore'
result = subprocess.run(['python3', str(PROBE / 'P09-count-batch003.py'), stage],
                        capture_output=True, text=True, timeout=35)
with (EVIDENCE / 'client/automatic-continuation001.json').open('x') as stream:
    json.dump(dict(start=observations[0]['start'], end=time.time(), stage=stage,
                   exit=result.returncode, stdout=result.stdout, stderr=result.stderr), stream, indent=2)
print(json.dumps(dict(stage=stage, exit=result.returncode, positive=positive)), flush=True)
result.check_returncode()
