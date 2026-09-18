#!/usr/bin/env python3
"""Sample bounded PS3 1.24 transition/error fields over read-only PINE.

LLVM compatible: no debugger, guest calls, pause, input, or writes. Linux CLI
requires the expected emulator PID and checks Unix-socket peer credentials.
Raw timestamps/diagnostic words are deliberately not assigned guessed units.
"""
import argparse
import json
import socket
import struct
import sys
import time

UUID = 'PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a'
CONTROLLER_POINTER = 0x01abc89c
LATCH = 0x01abffc8
DIAGNOSTIC = 0x01aa9400


def signed(value, width):
    sign = 1 << (width - 1)
    return (value ^ sign) - sign


def read_snapshot(client):
    if client.query_string('uuid') != UUID:
        raise RuntimeError('unsupported executable UUID')
    status = client.status()['status']
    if status not in ('running', 'paused'):
        raise RuntimeError('game is not running or paused')
    controller = client.read('read32', CONTROLLER_POINTER)
    if controller and (controller < 0x10000 or controller >= 0xbffffe00 or controller % 4):
        raise RuntimeError('invalid controller pointer')
    fields = [
        ('latch_error', 'read16', LATCH + 2),
        ('latch_timestamp_raw', 'read64', LATCH + 8),
        ('latch_previous_error', 'read16', LATCH + 0x40),
        ('latch_count', 'read32', LATCH + 0x44),
        ('diagnostic_timestamp_raw', 'read64', DIAGNOSTIC),
        ('diagnostic_stage', 'read32', DIAGNOSTIC + 8),
        ('diagnostic_error', 'read32', DIAGNOSTIC + 12),
        ('diagnostic_dialog_hash', 'read32', DIAGNOSTIC + 16),
        ('diagnostic_word0', 'read64', DIAGNOSTIC + 24),
        ('diagnostic_word1', 'read64', DIAGNOSTIC + 32),
        ('diagnostic_word2', 'read64', DIAGNOSTIC + 40),
    ]
    if controller:
        fields += [('current_stage', 'read32', controller + 0x118),
                   ('pending_stage', 'read32', controller + 0x128),
                   ('pending_error', 'read32', controller + 0x12c)]
    requests = [(kind, address) for _, kind, address in fields]
    first = client.read_many(requests)
    second = client.read_many(requests)
    after = client.read('read32', CONTROLLER_POINTER)
    if client.query_string('uuid') != UUID or client.status()['status'] not in ('running', 'paused'):
        raise RuntimeError('game lifecycle changed during sample')
    values = dict(zip((name for name, _, _ in fields), second))
    for name in ('latch_error', 'latch_previous_error'):
        values[name] = signed(values[name], 16)
    for name in ('diagnostic_stage', 'diagnostic_error', 'current_stage', 'pending_stage', 'pending_error'):
        if name in values:
            values[name] = signed(values[name], 32)
    for name in ('diagnostic_word0', 'diagnostic_word1', 'diagnostic_word2'):
        values[name] = f'{values[name]:016x}'
    values['diagnostic_dialog_hash'] = f'{values["diagnostic_dialog_hash"]:08x}'
    return dict(timestamp=time.time(), uuid=UUID, emulator_status=status,
                controller_address=controller, stable=controller == after and first == second,
                **values)


def verify_peer(port, pid):
    from rpcs3ctl import ipc_socket_path
    if sys.platform != 'linux':
        raise RuntimeError('PID-scoped CLI requires Linux Unix-socket peer credentials')
    with socket.socket(socket.AF_UNIX, socket.SOCK_STREAM) as connection:
        connection.settimeout(1)
        connection.connect(str(ipc_socket_path(port)))
        peer_pid, _, _ = struct.unpack('3i', connection.getsockopt(socket.SOL_SOCKET, socket.SO_PEERCRED, 12))
    if peer_pid != pid:
        raise RuntimeError(f'PINE peer PID {peer_pid} differs from expected PID {pid}')


def main():
    from rpcs3ctl import PineClient
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--pid', required=True, type=int)
    parser.add_argument('--port', type=int, default=28012)
    parser.add_argument('--interval', type=float, default=1.0)
    parser.add_argument('--samples', type=int, default=1, help='Bounded sample count, maximum 3600')
    args = parser.parse_args()
    if args.pid <= 0 or not 1 <= args.samples <= 3600 or not 0.1 <= args.interval <= 60:
        parser.error('require positive PID, 1..3600 samples and 0.1..60 second interval')
    client = PineClient(port=args.port)
    for index in range(args.samples):
        verify_peer(args.port, args.pid)
        result = read_snapshot(client)
        verify_peer(args.port, args.pid)
        print(json.dumps(dict(pid=args.pid, **result)), flush=True)
        if index + 1 < args.samples:
            time.sleep(args.interval)


if __name__ == '__main__':
    main()
