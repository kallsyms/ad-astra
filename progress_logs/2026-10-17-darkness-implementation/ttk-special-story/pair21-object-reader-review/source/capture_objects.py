#!/usr/bin/env python3
"""Orchestrate two read-only snapshots now, or at fresh native Extra0.

Uses maintained ELF schema decoding and existing private own-F12 watcher.
Does not boot/login, drive, pause, write memory, or retry a failed snapshot.
"""
import argparse
from concurrent.futures import ThreadPoolExecutor
import hashlib
import json
from pathlib import Path
import shlex
import subprocess
import sys
import time

sys.path.insert(0, 'tools')
sys.path.insert(0, '.d1/darkness-implementation-20261017/pair-harness/bounded')
from decode_bap_schema_bits import ElfImageClient
from offline_schema_record import NativeSchemaReader
from pair_watch import Wire
from verify_bubble_roundtrip import Bits

ELF_SHA256 = 'c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8'


def field(value, offset):
    return next((r['value'] for r in value or []
                 if r['offset'] == offset and r['present']), None)


def extra0(reader, row):
    if row.get('kind') != 'bap_frame' or row.get('id') != 8:
        return None
    payload = bytes.fromhex(row['payload_hex'])
    if len(payload) < 21 or int.from_bytes(payload[9:13], 'big') != 0x15:
        return None
    bits = Bits(payload[21:])
    if bits.u(1) != 1:
        raise RuntimeError('missing native C15 root')
    authority = reader.read(bits, 0x80800c56)
    remaining = (len(payload) - 21) * 8 - bits.pos
    if not 0 <= remaining <= 7 or bits.u(remaining):
        raise RuntimeError('nonzero or oversized native C15 tail')
    extra = field(authority, '200')
    if extra and field(extra, '0') == 1:
        return dict(frame=row['frame_order'], time=row['frame_ts'],
                    epoch=field(extra, '1'), phase=0)
    return None


def command(config, args, timeout=15):
    return subprocess.run(['ssh', '-o', 'BatchMode=yes', config['host'],
                           shlex.join(args)], capture_output=True, text=True,
                          timeout=timeout)


def scope(wires):
    for wire in wires.values():
        wire.poll()
    return {name: dict(current=w.current, epoch=w.epoch, own_player=w.player,
                       left=w.left, last_client=w.last_client)
            for name, w in wires.items()}


def require_scope(config, wires, triggers):
    for name, client in config['clients'].items():
        epoch = (triggers[name]['epoch'] if name in triggers
                 else client['snapshot_baseline_epoch'])
        wire = wires[name]
        if (not wire.admitted(client['current']) or wire.epoch != epoch
                or wire.player['raw_0a']):
            raise RuntimeError(name + ': primary/current/life scope changed; snapshot invalid')


def capture_pair(config, wires, output, phase, triggers):
    before = scope(wires)
    require_scope(config, wires, triggers)
    actual = command(config, ['sudo', 'sha256sum', config['server_binary']])
    if actual.returncode or actual.stdout.split()[0] != config['binary_sha256']:
        raise RuntimeError('released server binary mismatch')

    def one(item):
        name, client = item
        result = command(config, ['sudo', 'docker', 'exec', client['container'],
                                  'python3', '/run/tools/pair_object_snapshot.py',
                                  '--pid', str(client['pid'])])
        record = dict(phase=phase, client=name, trigger=triggers.get(name),
                      received_at=time.time(), returncode=result.returncode,
                      stderr=result.stderr, native=json.loads(result.stdout))
        (output / f'{phase}-{name}.json').write_text(json.dumps(record, indent=2) + '\n')
        if result.returncode:
            raise RuntimeError(name + ': native snapshot guard failed; inspect saved record')
        return record

    records, capture_error = None, None
    try:
        with ThreadPoolExecutor(max_workers=2) as pool:
            records = list(pool.map(one, config['clients'].items()))
    except Exception as error:
        capture_error = str(error)
        raise
    finally:
        after = scope(wires)
        context = dict(phase=phase, before=before, after=after,
                       native_capture_error=capture_error, valid=False)
        try:
            require_scope(config, wires, triggers)
            context['valid'] = True
        except RuntimeError as error:
            context['scope_error'] = str(error)
        (output / 'primary-life-scope.json').write_text(json.dumps(context, indent=2) + '\n')
    if not context['valid']:
        raise RuntimeError(context['scope_error'])
    return records


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--config', type=Path, required=True)
    parser.add_argument('--trace', type=Path, required=True)
    parser.add_argument('--phase', choices=('before-death', 'after-extra0'), required=True)
    parser.add_argument('--output-dir', type=Path, required=True)
    parser.add_argument('--elf', type=Path, default=Path('.d1/ps3-capture/EBOOT.1.24.elf'))
    args = parser.parse_args()
    config = json.loads(args.config.read_text())
    if (config.get('host') != 'a7950x' or len(config.get('binary_sha256') or '') != 64
            or any(not isinstance(c.get('pid'), int) or c['pid'] <= 0
                   or not isinstance(c.get('connection'), int)
                   or not isinstance(c.get('snapshot_baseline_epoch'), int)
                   for c in config['clients'].values())):
        raise SystemExit('unbound actual trial: refusing before SSH/native calls')
    wires = {name: Wire(c['trace'], c['connection'], c['player_sensor'])
             for name, c in config['clients'].items()}
    for name, wire in wires.items():
        wire.poll()
        if (not wire.admitted(config['clients'][name]['current'])
                or wire.epoch != config['clients'][name]['snapshot_baseline_epoch']
                or wire.player['raw_0a']):
            raise SystemExit('fresh own admitted live baseline required before arming')
    args.output_dir.mkdir(parents=True, exist_ok=False)
    if args.phase == 'before-death':
        capture_pair(config, wires, args.output_dir, args.phase, {})
        return
    if hashlib.sha256(args.elf.read_bytes()).hexdigest() != ELF_SHA256:
        raise SystemExit('native descriptor ELF hash mismatch; refusing decode')
    reader = NativeSchemaReader(ElfImageClient(args.elf, 0x10000))
    offset, pending, triggers, inode = 0, b'', {}, None
    deadline = time.monotonic() + 600
    while time.monotonic() < deadline:
        stat = args.trace.stat()
        if inode is not None and (stat.st_ino != inode or stat.st_size < offset):
            raise RuntimeError('canonical append-only trace replaced/truncated')
        inode = stat.st_ino
        with args.trace.open('rb') as stream:
            stream.seek(offset)
            data = pending + stream.read()
            offset = stream.tell()
        lines = data.split(b'\n')
        pending = lines.pop()
        for line in lines:
            if not line:
                continue
            row = json.loads(line)
            for name, client in config['clients'].items():
                if row.get('conn_index') == client['connection']:
                    observed = extra0(reader, row)
                    if observed and observed['epoch'] > client['snapshot_baseline_epoch']:
                        triggers.setdefault(name, observed)
        for wire in wires.values():
            wire.poll()
        if all(name in triggers and wires[name].admitted(client['current'])
               and wires[name].epoch == triggers[name]['epoch']
               and not wires[name].player['raw_0a']
               for name, client in config['clients'].items()):
            (args.output_dir / 'trigger.json').write_text(json.dumps(dict(
                triggers=triggers, observed_at=time.time(),
                elf_sha256=hashlib.sha256(args.elf.read_bytes()).hexdigest()), indent=2) + '\n')
            capture_pair(config, wires, args.output_dir, args.phase, triggers)
            print('BOTH_FRESH_EXTRA0_OBJECT_SNAPSHOTS_SAVED', flush=True)
            return
        time.sleep(.2)
    raise SystemExit('600s observation deadline; no synthesized Extra0 or snapshot retry')


if __name__ == '__main__':
    main()
