#!/usr/bin/env python3
"""Bounded read-only clock/player journal across one genuine checkpoint reset."""
import json
import sys
import time
from pathlib import Path

sys.path.insert(0, '/run/tools')
from rpcs3ctl import PineClient
from rpcs3_assist_probe import player_snapshot, process_identity
from rpcs3_memory import pose_snapshot

CHARACTER = 0x200000000EF35EC8
UUID = 'PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a'


def sample(client, process):
    start = time.time()
    assert process_identity() == process and client.query_string('uuid') == UUID
    camera = pose_snapshot(client)
    assert camera['player_index'] == 0
    clock = client.read('read32', 0x01AB6710)
    assert clock % 4 == 0 and 0x10000 <= clock < 0x70000000 - 16
    values = client.read_many([('read32', clock + offset) for offset in (4, 8, 12)])
    out = dict(start=start, camera=camera, clock_pointer=clock, hz=values[0],
               seconds_per_tick_word=values[1], tick=values[2], non_atomic=True)
    assert 1 <= out['hz'] <= 240
    if camera['camera_mode'] == 4:
        actor, owner = player_snapshot(client)
        mapping, rows, stride = client.read_many([('read32', a) for a in (0x01A1D714, 0x01A1D728, 0x01A1D72C)])
        assert stride == 0x1B0 and 0x60000000 <= rows < 0x68000000
        assert 0x10000 <= mapping < 0x70000000 - 88
        handles = client.read_many([('read32', mapping + 8 + 4 * i) for i in range(20)])
        matches = [i for i, value in enumerate(handles) if value == owner]
        assert len(matches) == 1 and matches[0] < 16
        row = rows + matches[0] * stride
        character = client.read('read64', row + 0x18)
        assert character == CHARACTER
        assert client.read('read32', mapping + 8 + 4 * matches[0]) == owner
        assert client.read('read64', row + 0x18) == character
        out.update(actor=actor, owner=owner, native_player_row=row,
                   character_hex=f'{character:016x}', qualified_living_owner=True)
    assert client.read('read32', 0x01AB6710) == clock and process_identity() == process
    out['end'] = time.time()
    return out


def main():
    output = Path(sys.argv[1])
    seconds = float(sys.argv[2])
    assert 0 < seconds <= 600
    client = PineClient(28012)
    process = process_identity()
    deadline = time.monotonic() + seconds
    with output.open('x') as journal:
        while time.monotonic() < deadline:
            row = dict(time=time.time(), process=process, memory_writes=0, inputs=0)
            try:
                row['sample'] = sample(client, process)
            except Exception as exc:
                row.update(refusal_type=type(exc).__name__, refusal=str(exc))
            journal.write(json.dumps(row) + '\n')
            journal.flush()
            time.sleep(.1)


if __name__ == '__main__':
    main()
