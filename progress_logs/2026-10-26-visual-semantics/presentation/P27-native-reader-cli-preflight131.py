"""Fresh-process mocked CLI execution of the finite resource6 reader."""
import json
import os
from pathlib import Path
import runpy
import struct
import sys
import types
import hashlib

reader, source, mode, output = sys.argv[1:]
proof = json.loads(Path(source).read_text())
manager, key = 0x10000000, 0x4000000007bad13f
target_key = 0x200000000ef35ec8
memory = {}
def put(address, data):
    memory.update((address + i, value) for i, value in enumerate(data))
put(0x01ad5fa4, struct.pack('>I', manager))
for span in proof['spans']:
    if span['label'] in ('resource getter', 'kind/class lookup'):
        put(int(span['start'], 16), bytes.fromhex(span['raw_hex'])[:16])
for slot, values in enumerate(((0x157b8, 1, 16, 0x808018dc), (0x157c8, 1, 1000, 0x8080188a))):
    if mode == 'bad-schema' and slot == 1:
        values = (*values[:3], 0x80801810)
    put(manager + 0x49398 + 6 * 0x60 + slot * 0x10, struct.pack('>4I', *values))
put(manager + 0x19858, struct.pack('>QQ', key if mode != 'bad-key' else key + 1, target_key if mode != 'bad-target' else key))
row = bytearray(1000)
row[:8] = struct.pack('>Q', target_key)
row[8:16] = struct.pack('>Q', key)
row[18:52] = 'P27 ALPHA'.encode('utf-16-be').ljust(34, b'\0')
put(manager + 0x19868, row)
class FakePine:
    def __init__(self, *args, **kwargs): pass
    def query_string(self, name): return {'id': 'NPUB31202', 'uuid': 'mock-native131'}[name]
    def status(self): return {'status': 'running'}
    def read(self, kind, address):
        assert kind == 'read32'
        return int.from_bytes(bytes(memory[address + i] for i in range(4)), 'big')
    def read_many(self, requests):
        assert all(kind == 'read8' for kind, _ in requests)
        return [memory[address] for _, address in requests]
module = types.ModuleType('rpcs3ctl')
module.PineClient = FakePine
module.ipc_socket_path = lambda port: '/tmp/mock-native131.sock'
sys.modules['rpcs3ctl'] = module
import socket
class PeerSocket:
    def __init__(self, *args): pass
    def __enter__(self): return self
    def __exit__(self, *args): pass
    def settimeout(self, timeout): pass
    def connect(self, path): assert path == '/tmp/mock-native131.sock'
    def getsockopt(self, *args): return struct.pack('3i', os.getpid(), os.getuid(), os.getgid())
socket.socket = PeerSocket
original_bytes = Path.read_bytes
def read_bytes(path):
    if str(path) == f'/proc/{os.getpid()}/cmdline': return b'/run/rpcs3\0'
    return original_bytes(path)
Path.read_bytes = read_bytes
start = int(Path(f'/proc/{os.getpid()}/stat').read_text().rsplit(')', 1)[1].split()[19])
sys.argv = [reader, '--pid', str(os.getpid()), '--start-ticks', str(start), '--key', f'{key:016x}', '--target-key', f'{target_key:016x}',
            '--source', source, '--source-sha256', hashlib.sha256(Path(source).read_bytes()).hexdigest(), '--output', output]
runpy.run_path(reader, run_name='__main__')
