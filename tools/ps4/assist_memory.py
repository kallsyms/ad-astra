#!/usr/bin/env python3
"""Guarded access to the owned build 56578 solo player's component pool."""

import os
from pathlib import Path
import struct

from player_position import ACCESSORS, OBJECTS, PLAYER_TABLE_POINTER, solo_player

ABSENT = 0xFFFFFFFF


class PlayerChanged(ValueError):
    """The guarded local-player identity changed within an observation."""


class Memory:
    def __init__(self, pid, writable=False):
        self.pid = pid
        self.proc = Path('/proc') / str(pid)
        self.start_ticks = self.process_identity()
        self.fd = os.open(self.proc / 'mem', os.O_RDWR if writable else os.O_RDONLY)
        self.writable = writable

    def process_identity(self):
        if (self.proc / 'comm').read_text().strip() != 'shadPS4:Main':
            raise ValueError('expected the owned shadPS4 main process')
        # The command field can contain spaces or parentheses.
        return int((self.proc / 'stat').read_text().rsplit(')', 1)[1].split()[19])

    def check_process(self):
        if self.process_identity() != self.start_ticks:
            raise ValueError('emulator process lifetime changed')

    def close(self):
        os.close(self.fd)

    def read(self, address, fmt):
        layout = struct.Struct('<' + fmt)
        data = os.pread(self.fd, layout.size, address)
        if len(data) != layout.size:
            raise ValueError('short guest memory read')
        return layout.unpack(data)

    def u32(self, address):
        return self.read(address, 'I')[0]

    def pointer(self, address):
        return self.read(address, 'Q')[0]

    def resolve(self, handle):
        if handle == ABSENT or self.u32(ACCESSORS + 0x10) != 0x20:
            raise ValueError('invalid component pool or handle')
        slot = self.pointer(ACCESSORS + 8) + (handle & 0x1FFF) * 0x20
        mask = self.read(ACCESSORS + 0x28, 'i')[0]
        component = (slot - (self.pointer(slot + 8) & mask)) % (1 << 64)
        if not 0x200000000 <= component < 0x400000000:
            raise ValueError('component outside the supported guest arena')
        if self.u32(component + 0x24) != handle:
            raise ValueError('component handle retired or reused')
        return component

    def player(self):
        self.check_process()
        state = solo_player(self.fd)  # Exact native instructions and solo body guards.
        body = int(state['body'], 16)
        component = self.resolve(body)
        owner = self.u32(component + 0x2C)
        if owner == ABSENT:
            raise ValueError('local player has no owner')
        obj = self.pointer(OBJECTS + 8) + (owner & 0x1FFF) * 0xF0
        if self.read(obj + 8, 'B') != (9,):
            raise ValueError('owned object is not a player body')
        table = self.pointer(PLAYER_TABLE_POINTER)
        player = self.pointer(table + 8)
        if self.u32(player + 0x644) != body:
            raise PlayerChanged('local player changed during observation')
        return dict(pid=self.pid, start_ticks=self.start_ticks, body=body, owner=owner,
                    position=state['position'])

    def guard_player(self, expected):
        current = self.player()
        for field in ('pid', 'start_ticks', 'body', 'owner'):
            if current[field] != expected[field]:
                raise PlayerChanged(f'owned player {field} changed')
        return current

    def owned_components(self, player):
        """Enumerate the native handle pool, rejecting templates and stale copies."""
        self.guard_player(player)
        result = []
        pool = self.pointer(ACCESSORS + 8)
        if self.u32(ACCESSORS + 0x10) != 0x20:
            raise ValueError('component pool stride changed')
        mask = self.read(ACCESSORS + 0x28, 'i')[0]
        slots = os.pread(self.fd, 8192 * 0x20, pool)
        if len(slots) != 8192 * 0x20:
            raise ValueError('short component pool read')
        for index in range(8192):
            slot = pool + index * 0x20
            indirect = struct.unpack_from('<Q', slots, index * 0x20 + 8)[0]
            component = (slot - (indirect & mask)) % (1 << 64)
            if not 0x200000000 <= component < 0x400000000:
                continue
            try:
                if self.u32(component + 0x2C) != player['owner']:
                    continue
                handle = self.u32(component + 0x24)
                if handle == ABSENT or handle & 0x1FFF != index:
                    continue
                if self.resolve(handle) != component:
                    continue
                result.append(dict(component=component, handle=handle,
                                   definition=self.u32(component),
                                   view=self.pointer(component + 8),
                                   schema=self.u32(component + 0x10)))
            except (OSError, ValueError):
                continue
        self.guard_player(player)
        return result

    def component(self, expected, player):
        self.guard_player(player)
        base = self.resolve(expected['handle'])
        if (self.u32(base) != expected['definition'] or
                self.pointer(base + 8) != expected['view'] or
                self.u32(base + 0x10) != expected['schema'] or
                self.u32(base + 0x2C) != player['owner']):
            raise ValueError('owned component identity changed')
        return base

    def write(self, address, data):
        if not self.writable:
            raise ValueError('memory was opened read-only')
        if os.pwrite(self.fd, data, address) != len(data):
            raise ValueError('short guest memory write; inspect the journal')
