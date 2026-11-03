#!/usr/bin/env python3
"""Two bounded read-only samples of the qualified native clock."""
import json
from pathlib import Path
import struct
import sys
import time

sys.path.insert(0, '/run/tools')
from rpcs3ctl import PineClient, read_pid


client = PineClient(timeout=3)
identity = client.snapshot()
assert identity['id'] == 'NPUB31202' and identity['game-version'] == '01.24'
assert identity['uuid'] == 'PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a'
assert client.status()['status'] == 'running'
pid = read_pid()
assert pid is not None
process_stat = Path(f'/proc/{pid}/stat').read_text()
start_ticks = process_stat.rsplit(')', 1)[1].split()[19]
words = client.read_many([('read32', 0x2BB3E4), ('read32', 0x2BB3F0), ('read8', 0x1899A1C)])
assert tuple(words[:2]) in ((0x3C6041AD, 0x60697777), (0x3C6040A0, 0x60690000))
assert words[2] in (0, 1)
rows = []
for index in range(2):
    if index:
        time.sleep(3)
    pointer = client.read('read32', 0x1AB6710)
    assert 0x10000 <= pointer <= 0xDFFFFFF0
    values = client.read_many([('read32', pointer + offset) for offset in (4, 8, 12)])
    rows.append({'time_unix': time.time(), 'clock_pointer': f'{pointer:08x}',
                 'raw_words': values, 'ticks': values[2],
                 'tick_step': struct.unpack('>f', struct.pack('>I', values[1]))[0]})
assert rows[0]['clock_pointer'] == rows[1]['clock_pointer']
assert client.snapshot() == identity and client.status()['status'] == 'running'
assert Path(f'/proc/{pid}/stat').read_text().rsplit(')', 1)[1].split()[19] == start_ticks
advances = rows[1]['ticks'] > rows[0]['ticks']
print(json.dumps({'identity': identity, 'tracked_pid': pid, 'patch_words': words,
                  'process_start_ticks': start_ticks,
                  'samples': rows, 'native_clock_advances': advances,
                  'source_contract': 'tools/rpcs3_timing_trial.py: bounded native clock only'}))
