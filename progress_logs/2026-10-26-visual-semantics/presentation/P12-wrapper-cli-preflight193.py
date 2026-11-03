"""Fresh-process full-main P12 reader controls using an explicitly synthesized native layout."""

import os
from pathlib import Path
import runpy
import socket
import struct
import sys
import types


reader, mode, output = sys.argv[1:]
OWNER = 0x12345001
CHARACTER = 0x200000000EF35EC8
UUID = "PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a"
memory = {}


def words(address, values):
    memory.update((address + 4 * index, value) for index, value in enumerate(values))


for address, value in {0x00733300: 0x839A25BC, 0x00733340: 0x4BBA89C5,
                       0x00292690: 0x80C500E8, 0x00292694: 0x80A500EC,
                       0x002DB10C: 0xC0250010, 0x002DB13C: 0xC0250024}.items():
    words(address, [value])
if mode == "bad-code":
    words(0x00733340, [0])
mapping, players, local = 0x62001000, 0x62002000, 0x62003000
for address, value in [(0x01A1D714, mapping), (0x01A1D728, players),
                       (0x01A1D72C, 0x1B0), (0x01B294F0, local),
                       (0x01B29450, 0x62004000), (0x62004004, 0x63000000)]:
    words(address, [value])
words(mapping + 8, [OWNER] + [0xFFFFFFFF] * 19)
character = CHARACTER + (mode == "bad-character")
words(players + 0x18, [character >> 32, character & 0xFFFFFFFF])
words(players + 0x4C, [0x00120001])
words(local + 0xCC, [0x00120001])
unit = 0x63002930
HUD_TOKEN = 0x03806005  # Independently calculated pool3/generation7/index5.
words(unit + 0x25BC, [HUD_TOKEN])
pool = {8: 0x64000000, 12: 24, 16: 8192, 24: 4, 28: 24,
        32: 0xFFFFFFFF, 36: 0xFFFFFFFF, 48: 3}
for offset, value in pool.items():
    words(0x01A21CB0 + offset, [value])
slot = 0x64000078
hud, component = 0x65000000, 0x65002000
words(slot + 4, [8 if mode == "bad-generation" else 7, (slot - hud) & 0xFFFFFFFF])
# Runtime+14 deliberately differs from the token. Own-pool generation is the guard.
words(hud, [0x80A6BB00, 0x100, 0x80AA0001, 0, 0x12345678, 0xDEADBEEF, 0, OWNER])
words(hud + 0x250, [0x80A6A11F, 0x00002002, 0x40, 0])
words(0x01896D50, [0x62005000])
words(0x62005000, [0x62010000])
# Negative asset80a6a11f uses literal extended bank535; positive body uses bank1.
for table, data, stride, slot, resolved in [
        (0x62024D40, 0x66000000, 16, 0x660011F0, 0x65001000),
        (0x62010040, 0x66100000, 32, 0x66100040, component)]:
    words(table + 0x10, [data])
    words(table + 0x30, [stride, 0xFFFFFFFF])
    words(slot + 8, [(slot - resolved) & 0xFFFFFFFF])
words(0x65001010, [0x20])
words(0x65001108, [5 if mode == "virtual" else 0x01850000, 0x20])
words(component + 0x60, [0x01860000])
words(0x01860004, [0x01850000])
words(0x01850000, [0x00456000, 0x01BA0000])
words(0x00456000, [0x7C0802A6, 0xF821FF91, 0x60000000, 0x4E800020])
words(component + 0x20, [0x42820000, 0x42820000])
words(component + 0x98, [0x42AA0000, 0x42AA0000])
words(0x6100000C, [OWNER])


class FakePine:
    def __init__(self, *args, **kwargs):
        self.counts = {}

    def query_string(self, name):
        return {"id": "NPUB31202", "uuid": UUID}[name]

    def status(self):
        return {"status": "running"}

    def read(self, kind, address):
        assert kind == "read32"
        return memory[address]

    def read_many(self, requests):
        result = []
        for kind, address in requests:
            assert kind == "read32"
            self.counts[address] = self.counts.get(address, 0) + 1
            value = memory[address]
            if mode == "changed-wrapper" and address == unit + 0x25BC and self.counts[address] > 1:
                value += 1
            result.append(value)
        return result


native = types.ModuleType("rpcs3ctl")
native.PineClient = FakePine
native.ipc_socket_path = lambda port: "/tmp/mock-p12.sock"
sys.modules["rpcs3ctl"] = native
vitality = types.ModuleType("rpcs3_vitality_assist")
vitality.UUID = UUID
vitality.OFFSETS = (0x20, 0x24, 0x98, 0x9C)
vitality.component_is_current = lambda client, address: mode != "retired-vitality"
vitality.inspect = lambda client: {"pid": os.getpid(), "owner": OWNER + (mode == "bad-owner"),
                                   "component": component, "limits": [65.0, 65.0, 85.0, 85.0],
                                   "actor": {"address": 0x61000090}}
sys.modules["rpcs3_vitality_assist"] = vitality


class PeerSocket:
    def __init__(self, *args):
        pass

    def __enter__(self):
        return self

    def __exit__(self, *args):
        pass

    def settimeout(self, timeout):
        pass

    def connect(self, path):
        assert path == "/tmp/mock-p12.sock"

    def getsockopt(self, *args):
        return struct.pack("3i", os.getpid(), os.getuid(), os.getgid())


socket.socket = PeerSocket
original_bytes = Path.read_bytes


def read_bytes(path):
    if str(path) == f"/proc/{os.getpid()}/cmdline":
        return b"/run/rpcs3\0"
    return original_bytes(path)


Path.read_bytes = read_bytes
start = int(Path(f"/proc/{os.getpid()}/stat").read_text().rsplit(")", 1)[1].split()[19])
sys.argv = [reader, "--pid", str(os.getpid()), "--start-ticks", str(start),
            "--owner", hex(OWNER), "--character", f"{CHARACTER:016x}", "--output", output]
runpy.run_path(reader, run_name="__main__")
