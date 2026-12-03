#!/usr/bin/env python3
"""Sample the owned build 56578 shadPS4 controller state without sending input."""

import argparse
import json
import math
import os
from pathlib import Path
import struct
import sys
import time

from assist_memory import Memory


# Copybuf64 renderer trial binary. Link-time addresses are relative to its PIE base.
BUILD_ID = bytes.fromhex('bce4e1c4da487da7142838331b9622b28e8d4fcf')
BUILD_ID_NOTE = 0x1894
CONTROLLERS = 0x42AA258
CONTROLLERS_VTABLE = 0x4039030
CONTROLLER_VTABLE = 0x4039298
HANDLE_MAP = 0x42D8040
INTERCEPT_COUNT = 0x42AA060
STATE_REPORT = 0xB8
STATE_REPORT_FORMAT = 'I4xQ6i'
STATE_CONNECTED = 0x120


class Controller:
    build_id = BUILD_ID
    controllers = CONTROLLERS
    controllers_vtable = CONTROLLERS_VTABLE
    controller_vtable = CONTROLLER_VTABLE
    handle_map = HANDLE_MAP
    intercept_count = INTERCEPT_COUNT
    fingerprints = (
        (0x2708228, '488b1d2920ba01'),
        (0x26F4939, 'c787b80000000000000048c787c000000000000000'),
        (0x26F4B71, '80bb2001000000'),
        (0x2B2BEB5, '498b450849894650'),
        (0x2B2BF04, '418b4500c5e957d2418906'),
        (0x2B2BF0F, '418b451041884604418b451441884605'),
        (0x26A7014, '8b054630c00185c00f95c0c3'),
    )

    def __init__(self, memory):
        self.memory = memory
        exe = (memory.proc / 'exe').stat()
        exe_device = os.major(exe.st_dev), os.minor(exe.st_dev)
        matches = []
        for line in (memory.proc / 'maps').read_text().splitlines():
            address, flags, offset, device, inode, *_ = line.split()
            if flags == 'r--p' and int(offset, 16) == 0 and int(inode) == exe.st_ino:
                if tuple(int(part, 16) for part in device.split(':')) == exe_device:
                    matches.append(int(address.split('-')[0], 16))
        self.base, = matches
        if memory.read(self.base + BUILD_ID_NOTE, 'III4s20s') != (4, 20, 3, b'GNU\0', self.build_id):
            raise ValueError('unsupported shadPS4 build ID')
        # Singleton, snapshot layout, pad copy, and overlay capture branch.
        for offset, expected in self.fingerprints:
            code = bytes.fromhex(expected)
            if os.pread(memory.fd, len(code), self.base + offset) != code:
                raise ValueError('emulator controller instruction fingerprint changed')

    def native_pointer(self, pointer, expected_vtable):
        if not 0x10000000000 <= pointer < 0x800000000000 or pointer % 8:
            raise ValueError('expected an aligned native controller pointer')
        if self.memory.pointer(pointer) != self.base + expected_vtable:
            raise ValueError('native controller object changed')

    def open_pad(self):
        singleton = self.memory.pointer(self.base + self.controllers)
        self.native_pointer(singleton, self.controllers_vtable)
        slots = self.memory.read(singleton + 8, '5Q')
        if len(set(slots)) != len(slots):
            raise ValueError('unexpected shared emulator controller slots')
        for pad in slots:
            self.native_pointer(pad, self.controller_vtable)
        node, count = self.memory.read(self.base + self.handle_map + 0x10, 'QQ')
        if not 1 <= count <= 8:
            raise ValueError('expected one to eight open emulator pad handles')
        opened = []
        for _ in range(count):
            if not 0x10000000000 <= node < 0x800000000000 or node % 8:
                raise ValueError('unexpected emulator pad handle node')
            node, handle, pad = self.memory.read(node, 'Qi4xQ')
            if pad not in slots or handle <= 0:
                raise ValueError('invalid emulator pad handle')
            if self.memory.read(pad + STATE_CONNECTED, 'B') == (1,):
                opened.append((handle, slots.index(pad), pad))
        if node or len(opened) != 1:
            raise ValueError('expected exactly one connected open pad handle')
        return opened[0]

    def sample(self, pad):
        for _ in range(4):
            before = self.memory.u32(self.base + self.intercept_count)
            report = self.memory.read(pad + STATE_REPORT, STATE_REPORT_FORMAT)
            connected, = self.memory.read(pad + STATE_CONNECTED, 'B')
            confirmed = self.memory.read(pad + STATE_REPORT, STATE_REPORT_FORMAT)
            after = self.memory.u32(self.base + self.intercept_count)
            if before == after and report == confirmed:
                break
        else:
            raise ValueError('emulator pad snapshot did not settle')
        buttons, report_time_us, *axes = report
        if connected != 1 or not all(0 <= axis <= 255 for axis in axes):
            raise ValueError('controller connection or axes changed unexpectedly')
        state = dict(buttons=f'{buttons:08x}', left=axes[:2], right=axes[2:4],
                     triggers=axes[4:], intercepted=bool(after))
        return report_time_us, state


def watch(memory, seconds, stream):
    def record(event, **values):
        print(json.dumps(dict(event=event, time=time.time(), **values)), file=stream, flush=True)

    player = memory.player()
    controller = Controller(memory)
    handle, slot, pad = controller.open_pad()
    record('start', pid=memory.pid, body=f'{player["body"]:08x}', handle=handle, slot=slot,
           build_id=BUILD_ID.hex())
    previous = None
    first_report_time_us = None
    last_report_time_us = None
    report_advances = 0
    samples = 0
    deadline = time.monotonic() + seconds
    try:
        while True:
            report_time_us, state = controller.sample(pad)
            samples += 1
            if last_report_time_us is None:
                first_report_time_us = report_time_us
            elif report_time_us < last_report_time_us:
                raise ValueError('emulator pad report timestamp regressed')
            elif report_time_us > last_report_time_us:
                report_advances += 1
            last_report_time_us = report_time_us
            if state != previous:
                record('state', report_time_us=report_time_us, **state)
                previous = state
            remaining = deadline - time.monotonic()
            if remaining <= 0:
                break
            time.sleep(min(0.02, remaining))
        memory.guard_player(player)
        if controller.open_pad() != (handle, slot, pad):
            raise ValueError('owned controller handle changed during sampling')
        record('complete', samples=samples, first_report_time_us=first_report_time_us,
               last_report_time_us=last_report_time_us, report_advances=report_advances)
    except (OSError, ValueError, struct.error) as exc:
        record('stop', samples=samples, reason=str(exc))
        raise


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('pid', type=int, help='host PID of the owned shadPS4 main process')
    parser.add_argument('--seconds', type=float, default=3, help='observation window in (0, 20]')
    parser.add_argument('--output', type=Path, help='new JSONL receipt, or stdout when omitted')
    args = parser.parse_args()
    if not math.isfinite(args.seconds) or not 0 < args.seconds <= 20:
        parser.error('--seconds must be in (0, 20]')
    try:
        memory = Memory(args.pid)
        try:
            if args.output:
                with args.output.open('x') as stream:
                    watch(memory, args.seconds, stream)
            else:
                watch(memory, args.seconds, sys.stdout)
        finally:
            memory.close()
    except (OSError, ValueError, struct.error) as exc:
        parser.exit(1, f'{exc}\n')


if __name__ == '__main__':
    main()
