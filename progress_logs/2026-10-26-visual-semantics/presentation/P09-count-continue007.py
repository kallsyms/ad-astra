#!/usr/bin/env python3
"""Continue the finite block using the already root-qualified Count1 surface.

Retain current A originals for independent review. A briefly obscured current
image does not invalidate the prior exact-recipient Bronze sensitivity witness.
No field acceptance is made by this caller.
"""
from pathlib import Path
import hashlib
import json
import subprocess
import time

ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/presentation/nvidia-objective-count001')
EVIDENCE = ROOT / 'evidence/count-run007'
PROBE = ROOT / 'server/visual-probe-objective-count'
original = ROOT / 'evidence/count-run003/client/A-phase3-first.png'
prior_digest = '7403349d30a06aad4a0090a8220587fa5ac5095a121ec86266fda8c398b3e39f'
assert hashlib.sha256(original.read_bytes()).hexdigest() == prior_digest
rows = [json.loads(line) for line in (EVIDENCE / 'client/count-batch001.jsonl').read_text().splitlines()]
assert rows[-1]['kind'] == 'awaiting_actual_visual_A'
state = json.loads((PROBE / 'host-state.json').read_text())
assert state['count'] == 1
current = EVIDENCE / 'client/A-phase3-first.png'
qualified = [row for row in rows if row['kind'] == 'native' and row.get('label') == 'A-phase3']
assert len(qualified) == 1
native = json.loads(Path(qualified[0]['path']).read_text())
prior_native = json.loads((ROOT / 'evidence/count-run003/client/native-004-A-phase3.json').read_text())
# Keep native source/schema selection exact, while the owner and generation
# must independently qualify for this fresh event in the unchanged reader.
for key in ('key', 'variant', 'index', 'auth_schema'):
    assert native['entry'][key] == prior_native['entry'][key], key
assert native['native_f32']['objective_count_signed'] == 1
assert native['native_f32']['phase'] == 3
positive = dict(source_image=current.name,
                source_image_sha256=hashlib.sha256(current.read_bytes()).hexdigest(),
                count=1, actual_visual_oracle=True,
                oracle='Prior root-viewed exact Count1 BRONZE TIER sensitivity; current A pending original review',
                qualified_prior_original=str(original), qualified_prior_sha256=prior_digest,
                limit='Current image may be briefly obscured. This gates a controlled comparison, not field acceptance.')
with (PROBE / 'positive-A.json').open('x') as stream:
    json.dump(positive, stream, indent=2)
started = time.time()
result = subprocess.run(['python3', str(PROBE / 'P09-count-batch007.py'), 'B-A2'],
                        capture_output=True, text=True, timeout=35)
with (EVIDENCE / 'client/automatic-continuation007.json').open('x') as stream:
    json.dump(dict(start=started, end=time.time(), exit=result.returncode,
                   stdout=result.stdout, stderr=result.stderr, authorization=positive), stream, indent=2)
print(json.dumps(dict(stage='B-A2', exit=result.returncode)), flush=True)
result.check_returncode()
