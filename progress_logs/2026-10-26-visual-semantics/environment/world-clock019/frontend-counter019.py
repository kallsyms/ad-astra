#!/usr/bin/env python3
"""Read the already-qualified native clock root while diagnosing bootstrap."""
import json
import sys
import time
from runtime019 import ROOT, TOOLS, apply
apply()
sys.path.insert(0, str(TOOLS))
from rpcs3ctl import PineClient
client = PineClient(28012)
pointer = client.read('read32', 0x01AB6710)
result = {'clock_pointer': pointer, 'metadata': client.status(), 'samples': []}
if pointer % 4 == 0 and 0x10000 <= pointer < 0x70000000 - 16:
    for index in range(2):
        result['samples'].append({'time': time.time(), 'words': client.read_many([
            ('read32', pointer + offset) for offset in (4, 8, 12)])})
        if index == 0:
            time.sleep(1)
result['source_root'] = 'scene-clock reader010:01ab6710, finite metadata read only'
(ROOT / 'setup/frontend-counter019.json').write_text(json.dumps(result, indent=2) + '\n')
print(json.dumps(result))
