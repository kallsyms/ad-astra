#!/usr/bin/env python3
"""Read the loaded Destiny 1.24 sensor-key registry through PINE.

Run beside rpcs3ctl.py on the emulator host. This reads metadata only; it does
not call guest functions or modify state. Keys and schema handles are content
identifiers, not inferred human-readable class names.
"""
import argparse
import json
from pathlib import Path
import sys
from rpcs3ctl import PineClient


def catalog(client):
    if client.query_string('id') != 'NPUB31202' or client.query_string('game-version') != '01.24':
        raise RuntimeError('expected Destiny NPUB31202 01.24')
    if client.status()['status'] != 'running':
        raise RuntimeError('game is not running')
    def u(address):
        return client.read('read32', address)
    def words(address, count):
        return client.read_many([('read32', address+4*i) for i in range(count)])
    # 0x155c50 -> 0xe23548: current activity registry, 20-byte key entries.
    index = client.read('read16', 0x01a1dec0)
    base = 0x01917100
    offset, _, stride = words(base, 3)
    if not index or index > 1024 or not 0 < stride <= 4096:
        raise RuntimeError('invalid current activity registry')
    registry = u(base+offset+index*stride+0x30)
    count = u(registry+4)
    if not 0 < count <= 64:
        raise RuntimeError('invalid sensor-key count')
    tables = u(u(0x01896d50))
    def resolve(handle):
        if handle == 0xffffffff:
            return None
        table = tables+((handle >> 13) & 0x3ff)*64
        data = u(table+0x10)
        size, mask = words(table+0x30, 2)
        if not size or size > 1 << 20:
            raise RuntimeError('invalid resource slot stride')
        slot = data+(handle & 0x1fff)*size
        return slot-(u(slot+8) & mask)
    result = dict(game_uuid=client.query_string('uuid'), activity_registry=index,
                  registry_address=registry, sensors=[], unresolved=[])
    for i in range(count):
        size, start, key = words(registry+i*20+8, 3)
        if size > 8192 or start+size > 16384:
            raise RuntimeError('invalid sensor resource span')
        for slot in range(size):
            handle, offset, _ = words(registry+0x510+28*(start+slot), 3)
            obj = resolve(handle)
            if obj is None:
                continue
            # 0x27a1f8 -> 0x20f368: resource +0x104 gives sensor handle.
            sensor_handle = u(obj+offset+0x104)
            sensor = resolve(sensor_handle)
            if sensor is None:
                continue
            skey, ident, sense, auth = words(sensor, 4)
            variant, sensor_index = ident >> 24, ident & 0xffff
            if skey != key or sensor_index != slot:
                result['unresolved'].append(dict(key=f'{key:08x}', index=slot, reason='resource has no matching live sensor'))
                continue
            result['sensors'].append(dict(key=f'{key:08x}', variant=variant,
                index=slot, sensor_address=sensor, resource_address=obj+offset,
                resource_handle=handle,
                sense_schema=None if sense == 0xffffffff else f'{sense:08x}',
                auth_schema=None if auth == 0xffffffff else f'{auth:08x}',
                # Legacy key: map slice-set association, not Director activity ID.
                # 001df644 compares the signed word with the current map;
                # negative or >127 values bypass that filter. Keep the raw word.
                # Not every constructor or possible association value is known.
                activity=u(sensor+0x3c),
                # 1df358 gates application while any applicable initial
                # record is missing; 1e0a94 clears dirty after dispatch.
                initial_pending=bool(client.read('read8', sensor+0x15)),
                update_pending=bool(client.read('read8', sensor+0x42))))
    return result


def main():
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument('--ipc-port', type=int, default=28012)
    ap.add_argument('--output', type=Path)
    ap.add_argument('--require-initialized', action='store_true',
                    help='fail after saving the survey if any loaded sensor still awaits initial authority')
    args = ap.parse_args()
    result = catalog(PineClient(args.ipc_port))
    text = json.dumps(result, indent=2)+'\n'
    if args.output:
        args.output.write_text(text)
    else:
        print(text, end='')
    pending = [sensor for sensor in result['sensors'] if sensor['initial_pending']]
    if args.require_initialized and pending:
        print(f"{len(pending)} loaded sensors await initial authority; "
              "the native initialization barrier may block gameplay updates", file=sys.stderr)
        return 1
    return 0


if __name__ == '__main__':
    raise SystemExit(main())
