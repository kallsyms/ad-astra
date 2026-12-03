#!/usr/bin/env python3
"""Read the near-body view pose of the owned build 56578 solo player."""

import argparse
import json
import math
import os
import struct
import time

from assist_memory import ABSENT, Memory
from player_position import PLAYER_TABLE_POINTER


OBSERVER_GLOBALS = 0x2B3C3E0
LOCAL_PLAYERS = 0x2B3EB80
LOCAL_PLAYER_HANDLE = 0xC0
EYE = 0x46C
FORWARD = 0x494

# Named observer allocation, controller-zero accessor, and the pose copier's
# eye, forward and up loads. These fingerprints use the live guest addresses.
FINGERPRINTS = (
    (0xCEEF5C, '488d1d7dd4e401488d3546bcd7004889dfba600a0000'),
    (0xD23750, '30c085ff7516488d0523b4e101488b008b80c000000083f8ff0f95c0'),
    (0xCF264C, '488d058d9de401488b004863cb4869c9580a00004c8db4086c040000'),
    (0xCF4B23, '8b8874040000894f08488b886c04000048890f8b889c040000894e08488b889404000048890e'),
)


class ChangingView(ValueError):
    """The observer updated between two reads of the same player's view."""


def sample(memory, body):
    player = memory.player()
    if body is not None and player['body'] != body:
        raise ValueError('expected owned body changed')
    for address, expected in FINGERPRINTS:
        code = bytes.fromhex(expected)
        if os.pread(memory.fd, len(code), address) != code:
            raise ValueError('unexpected native camera instructions or guest image')

    observer = memory.pointer(OBSERVER_GLOBALS)
    local = memory.pointer(LOCAL_PLAYERS)
    if not all(0x200000000 <= pointer < 0x400000000 for pointer in (observer, local)):
        raise ValueError('native camera or local player binding is unavailable')
    handle = memory.u32(local + LOCAL_PLAYER_HANDLE)
    if handle == ABSENT or handle & 0xFFFF:
        raise ValueError('expected the occupied controller-zero player slot')
    table = memory.pointer(PLAYER_TABLE_POINTER)
    slot = memory.pointer(table + 8)
    serial, = memory.read(slot, 'H')
    if handle >> 16 != serial:
        raise ValueError('controller zero is bound to a different player datum')
    eye = memory.read(observer + EYE, '3f')
    forward_and_up = memory.read(observer + FORWARD, '6f')
    forward, up = forward_and_up[:3], forward_and_up[3:]
    current = memory.guard_player(player)
    if (memory.pointer(OBSERVER_GLOBALS) != observer or memory.pointer(LOCAL_PLAYERS) != local or
            memory.u32(local + LOCAL_PLAYER_HANDLE) != handle or
            memory.pointer(PLAYER_TABLE_POINTER) != table or memory.pointer(table + 8) != slot or
            memory.read(slot, 'H') != (serial,)):
        raise ValueError('owned observer binding changed during the observation')
    if (memory.read(observer + EYE, '3f') != eye or
            memory.read(observer + FORWARD, '6f') != forward_and_up):
        raise ChangingView('native view changed during the observation')
    if not all(math.isfinite(value) for value in (*eye, *forward, *up)):
        raise ValueError('native camera pose is not finite')
    if (any(abs(math.hypot(*axis) - 1) > 0.025 for axis in (forward, up)) or
            abs(sum(a * b for a, b in zip(forward, up))) > 0.025):
        raise ValueError('expected a unit orthogonal camera basis')
    position = current['position']
    height = eye[2] - position[2]
    if math.dist(eye[:2], position[:2]) > 0.45 or not 0.25 <= height <= 2.5:
        raise ValueError('view origin is outside the supported near-body pose')
    horizontal = math.hypot(*forward[:2])
    if horizontal < 0.05:
        raise ValueError('view is nearly vertical')

    return dict(pid=memory.pid, start_ticks=memory.start_ticks, body=f'{player["body"]:08x}',
                position=position, eye=eye, eye_height=height, forward=forward, up=up,
                yaw_degrees=math.degrees(math.atan2(forward[1], forward[0])),
                pitch_degrees=math.degrees(math.atan2(forward[2], horizontal)))


def observe(memory, body=None):
    expected = memory.player()['body'] if body is None else body
    for _ in range(3):
        try:
            return sample(memory, expected)
        except ChangingView:
            time.sleep(0.02)
    return sample(memory, expected)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('pid', type=int, help='host PID of the owned shadPS4 main process')
    parser.add_argument('--body', type=lambda value: int(value, 16), help='expected live body in hexadecimal')
    args = parser.parse_args()
    try:
        memory = Memory(args.pid)
        try:
            print(json.dumps(observe(memory, args.body), allow_nan=False))
        finally:
            memory.close()
    except (OSError, ValueError, struct.error) as exc:
        parser.exit(1, f'{exc}\n')


if __name__ == '__main__':
    main()
