"""Qualify one selected local F12 state; never call or write guest code."""

import math
import struct


UUID = "PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a"
POOL = 0x01A1D720
POOL_FIELDS = (0, 8, 12, 16, 24, 28, 32, 48)
CODE = {
    0x002FBA10: 0x7C0802A6,
    0x00136A3C: 0x7C0802A6,
    0x0015823C: 0x80C60050,
    0x001582A0: 0x80860134,
    0x001582C0: 0x80A60138,
    0x001582FC: 0x60A30000,
    0x005AE46C: 0x7C0802A6,
    0x005AE474: 0xF821FF71,
    0x005AE478: 0xF80100A0,
    0x005AE49C: 0x38210090,
}


def pointer(value, size=4):
    if value & 3 or not 0x10000 <= value < 0xC0000000 or value + size >= 0xC0000000:
        raise ValueError("native pointer extent is outside the qualified domain")
    return value


def bank(handle):
    signed = handle - 0x100000000 if handle & 0x80000000 else handle
    shifted = (signed >> 13) & 0xFFFFFFFF
    return shifted & ((shifted >> 18) | 0x3FF)


class Reader:
    def __init__(self, client):
        self.client = client
        self.saved = {}
        self.bytes = 0

    def words(self, addresses):
        addresses = list(addresses)
        self.bytes += len(addresses) * 4
        if self.bytes > 2048:
            raise ValueError("fixed binding read exceeded 2048 bytes")
        for address in addresses:
            pointer(address)
        result = self.client.read_many([("read32", address) for address in addresses])
        if len(result) != len(addresses):
            raise ValueError("native read returned an incomplete word vector")
        for address, value in zip(addresses, result):
            if address in self.saved and self.saved[address] != value:
                raise ValueError("native binding changed during its observation")
            self.saved[address] = value
        return result

    def word(self, address):
        return self.words([address])[0]

    def key(self, address):
        high, low = self.words([address, address + 4])
        return (high << 32) | low

    def resolve(self, handle):
        if handle == 0xFFFFFFFF:
            raise ValueError("resource handle is absent")
        owner = pointer(self.word(0x01896D50))
        tables = pointer(self.word(owner))
        table = pointer(tables + bank(handle) * 64, 64)
        data, stride, mask = self.words(table + offset for offset in (0x10, 0x30, 0x34))
        if not 0 < stride <= 0x100000 or stride & 3:
            raise ValueError("resource slot stride is invalid")
        slot = pointer(pointer(data) + (handle & 0x1FFF) * stride, 12)
        return pointer((slot - (self.word(slot + 8) & mask)) & 0xFFFFFFFF)


def snapshot(client, character, guardian):
    read = Reader(client)
    if read.words(CODE) != list(CODE.values()):
        raise ValueError("loaded native code differs from the exact source")
    singleton, inputs = read.words([0x01897C44, 0x01B294F0])
    if singleton != 0x01AB9D7C or read.word(singleton) != 0x013E7CF0:
        raise ValueError("selected-player singleton differs")
    if read.words([0x013E7CF0 + 0x98, 0x01853EC8]) != [0x01853EC8, 0x002FBA10]:
        raise ValueError("selected-player callback differs")
    selected = read.word(pointer(inputs, 0xD0) + 0xCC)
    if selected == 0xFFFFFFFF or selected & 0xFFFF:
        raise ValueError("selected local player is not ordinal 0")
    pool = read.words(POOL + offset for offset in POOL_FIELDS)
    manager, players, stride, capacity, gen_offset, gen_stride, gen_mask, flags = pool
    if stride != 0x1B0 or not 1 <= capacity <= 20:
        raise ValueError("selected-player pool shape differs")
    pointer(players, stride * capacity)
    bitmap_owner = pointer(read.word(pointer(manager, 12) + 8), 12)
    bitmap = pointer(read.word(bitmap_owner + 8))
    if not read.word(bitmap) & 1:
        raise ValueError("selected player is inactive")
    if read.key(players + 0x18) != character:
        raise ValueError("selected native character key differs")
    handle, actual_guardian = read.words([players + 0x50, players + 0x54])
    if actual_guardian != guardian or guardian in (0, 0xFFFFFFFF):
        raise ValueError("selected physical guardian differs")
    generation = read.word(pointer((players + gen_offset) & 0xFFFFFFFF)) & gen_mask
    if flags & 0x40000000:
        full_player = 0x80000000 | ((generation << 27) & 0x38000000) | ((flags << 13) & 0x07FFE000)
    else:
        full_player = ((generation << 23) & 0x7F800000) | ((flags << 13) & 0x007FE000)
    full_player &= 0xFFFFFFFF
    resource = read.resolve(handle)
    pointer(resource, 0x27C)
    header = read.words(resource + offset for offset in (4, 8, 0x14, 0x1C, 0x130))
    if header != [0x27C, 0x8080295E, 0x80802236, handle, full_player]:
        raise ValueError("F12 class, handle or full player-datum binding differs")
    if read.key(resource + 0x180) != character:
        raise ValueError("received F12 character key differs")
    state_handle, state_offset = read.words([resource + 0x134, resource + 0x138])
    if state_handle != handle:
        raise ValueError("full-state getter uses a different resource owner")
    state = pointer(read.resolve(state_handle) + state_offset, 0x74)
    if state == resource + 0x144:
        mode = "received_authority"
    elif state == resource + 0x1B8:
        mode = "local_sensed_state"
    else:
        raise ValueError("full-state getter does not select its qualified F12 buffer")
    metric_word = read.word(state + 0x34)
    metric = struct.unpack(">f", struct.pack(">I", metric_word))[0]
    if not math.isfinite(metric):
        raise ValueError("selected LevelMetric is not finite")
    read.words(list(read.saved))
    return {
        "character": f"{character:016x}", "guardian": guardian,
        "metadata_row": players, "full_player_handle": full_player,
        "F12_handle": handle, "F12_resource": resource,
        "selected_handle": state_handle, "selected_offset": state_offset,
        "selected_state": state, "selected_mode": mode,
        "LevelMetric_word": f"{metric_word:08x}", "LevelMetric": metric,
        "pool_words": pool, "generation_stride": gen_stride,
        "retained_words": {f"{address:08x}": f"{value:08x}"
                           for address, value in read.saved.items()},
        "guest_bytes_read": read.bytes, "guest_calls": 0, "guest_data_writes": 0,
    }
