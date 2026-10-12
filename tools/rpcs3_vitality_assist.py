#!/usr/bin/env python3
"""Opt-in Destiny 1.24 vitality-limit probe for local emulator mission tests.

This raises a player-owned component's limits, not a verified invincibility flag.
It requires an exact executable and known baseline, records reversible writes,
and never changes enemies or injects mission progress. Run inside Linux RPCS3's
container through the same PINE control environment as rpcs3ctl.py.
"""
import argparse
import json
import math
import os
from pathlib import Path
import re
import struct
import sys
import time

UUID = 'PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a'
DEFINITION, SCHEMA = 0x80A6A11F, 0x80AABD40
OFFSETS = (0x20, 0x24, 0x98, 0x9C)
BASELINE = (82.5, 82.5, 85.0, 85.0)
BASELINES = (BASELINE, (65.0, 65.0, 85.0, 85.0))  # Level-one Guardian intro.
MAX_PREWRITE_LIMIT_TRANSITIONS = 4


def component_candidates(data, address, owner, definition=DEFINITION, schema=SCHEMA):
    pattern = struct.pack('>I', owner)
    p = data.find(pattern)
    while p >= 0:
        start = p - 0x1C
        if start >= 0 and (address + start) % 16 == 0 and start + 0xA0 <= len(data):
            if (struct.unpack_from('>I', data, start)[0] == definition
                    and struct.unpack_from('>I', data, start+8)[0] == schema):
                yield address + start
        p = data.find(pattern, p + 4)


def component_is_current(client, component):
    """Resolve the component's resource handle, rejecting stale compacted copies."""
    u = lambda a: client.read('read32', a)
    handle = u(component+0x14)
    if handle == 0xffffffff:
        return False
    tables = u(u(0x01896d50))
    if not 0x10000 <= tables < 0x70000000:
        raise RuntimeError('invalid resource table')
    table = tables+((handle >> 13) & 0x3ff)*64
    data, size, mask = u(table+0x10), u(table+0x30), u(table+0x34)
    if not 0x60000000 <= data < 0x68000000 or not 0 < size <= 1 << 20:
        raise RuntimeError('invalid component resource pool')
    slot = data+(handle & 0x1fff)*size
    if not 0x60000000 <= slot < 0x68000000:
        raise RuntimeError('component resource slot outside arena')
    # Native arithmetic is unsigned32. Compacted indirection can wrap here.
    resolved = (slot-(u(slot+8) & mask)) & 0xffffffff
    return resolved == component and u(component+0x14) == handle


def discover_owned_component(client, owner, definition, schema):
    """Read-only arena scan shared by explicitly owned diagnostic probes."""
    from rpcs3ctl import read_pid, rpcs3_runtime_log_path
    pid = read_pid()
    if not pid or Path(f'/proc/{pid}/comm').read_text().strip() != 'rpcs3':
        raise RuntimeError('tracked RPCS3 process required')
    with rpcs3_runtime_log_path().open(errors='replace') as f:
        match = re.search(r'vm::g_base_addr = ([0-9a-fA-F]+)', f.read(1024*1024))
    if not match:
        raise RuntimeError('guest mapping unavailable')
    base = int(match[1], 16)
    found = set()
    fd = os.open(f'/proc/{pid}/mem', os.O_RDONLY)
    try:
        if os.pread(fd, 4, base+0x10000) != struct.pack('>I', client.read('read32', 0x10000)):
            raise RuntimeError('PINE/host mapping mismatch')
        for line in Path(f'/proc/{pid}/maps').read_text().splitlines():
            extent, permissions, *_ = line.split()
            lo, hi = (int(x, 16) for x in extent.split('-'))
            lo, hi = max(lo, base+0x60000000), min(hi, base+0x68000000)
            if 'r' not in permissions:
                continue
            for start in range(lo, hi, 4*1024*1024):
                data = os.pread(fd, min(4*1024*1024+0xA0, hi-start), start)
                found.update(component_candidates(data, start-base, owner, definition, schema))
    finally:
        os.close(fd)
    found = {p for p in found if component_is_current(client, p)}
    if len(found) != 1:
        raise RuntimeError(f'expected unique live owned component, found {sorted(found)}')
    component = found.pop()
    return pid, component


def inspect(client, definition=DEFINITION, schema=SCHEMA, offsets=OFFSETS):
    from rpcs3_memory import actor_snapshot, discover_actor_address
    if sys.platform != 'linux' or client.status()['status'] != 'running':
        raise RuntimeError('running custom Linux RPCS3 required')
    actor = actor_snapshot(client, discover_actor_address(client))
    if actor['uuid'] != UUID or actor['camera']['camera_mode'] != 4:
        raise RuntimeError('expected supported executable and first-person player')
    owner = client.read('read32', actor['address'] - 0x90 + 0xC)
    if owner == 0xFFFFFFFF:
        raise RuntimeError('player owner invalid')
    pid, component = discover_owned_component(client, owner, definition, schema)
    words = client.read_many([('read32', component+i) for i in (0, 8, 0x1C, *offsets)])
    if words[:3] != [definition, schema, owner]:
        raise RuntimeError('component moved while scanning')
    values = [struct.unpack('>f', struct.pack('>I', w))[0] for w in words[3:]]
    return dict(uuid=UUID, pid=pid, owner=owner, component=component, limits=values, actor=actor)


def planned_values(state, scale=None, receipt=None):
    values = state['limits']
    if receipt is None:
        if not isinstance(scale, (int, float)) or not math.isfinite(scale) or not 1 < scale <= 100:
            raise ValueError('scale must be greater than1 and at most100')
        if tuple(values) not in BASELINES:
            raise RuntimeError('refusing nonbaseline or already modified vitality limits')
        return [v*scale for v in values]
    if (receipt.get('status') != 'applied' or receipt.get('uuid') != UUID
            or receipt.get('pid') != state['pid'] or receipt.get('owner') != state['owner']
            or values != receipt.get('requested') or tuple(receipt.get('limits', [])) not in BASELINES):
        raise RuntimeError('restore receipt does not match current player and limits')
    return receipt['limits']



def refresh_damage(client, seconds, output):
    """Bounded diagnostic regeneration; only the current player's two pools.

    A baseline grenade changes shield damage to50/82.5. These are damage
    fractions, not remaining health. Re-resolve after every possible compaction.
    """
    if not 0 < seconds <= 600:
        raise ValueError('refresh duration must be in(0,600] seconds')
    deadline = time.monotonic()+seconds
    last_valid = time.monotonic()
    expected_owner = None
    offsets = (0x4E0, 0x4EC, 0x508, 0x514)
    with output.open('x') as log:
        while time.monotonic() < deadline:
            if client.status()['status'] == 'paused':
                time.sleep(.2)
                continue
            try:
                state = inspect(client)
            except RuntimeError:
                if time.monotonic()-last_valid > 8:
                    raise
                time.sleep(.2)
                continue
            last_valid = time.monotonic()
            if expected_owner is not None and state['owner'] != expected_owner:
                raise RuntimeError('player respawned; damage refresh stopped')
            expected_owner = state['owner']
            base = state['component']
            guards = client.read_many([('read32', base+i) for i in (0,8,0x1C,0x4D0,0x4D4)])
            if guards != [DEFINITION,SCHEMA,state['owner'],4,0x80802C31]:
                raise RuntimeError('damage pool ownership/layout changed')
            words = client.read_many([('read32',base+i) for i in offsets])
            values = [struct.unpack('>f',struct.pack('>I',v))[0] for v in words]
            if any(not math.isfinite(v) or not 0 <= v <= 1 for v in values):
                raise RuntimeError('unexpected damage fraction')
            if any(words):
                if client.read('read32',base+0x1C) != state['owner']:
                    raise RuntimeError('player changed before damage refresh')
                event = dict(time=time.time(),pid=state['pid'],owner=state['owner'],component=base,
                             previous=values,writes=[('write32',base+i,0) for i in offsets])
                log.write(json.dumps(event)+'\n');log.flush()
                client.write_many(event['writes'])
            time.sleep(.2)


def maintained_values(state, owner):
    """Fixed100x policy: never compound an existing boost or adopt a respawn."""
    if state['owner'] != owner:
        raise RuntimeError('player changed; limit maintenance stopped')
    current = tuple(state['limits'])
    if current in tuple(tuple(v*100 for v in baseline) for baseline in BASELINES):
        return None
    return planned_values(state, 100)


def known_limit_transition(previous, current):
    """Only a known baseline and its own fixed100x counterpart may alternate.

    A mismatch never authorizes a write. The caller must discard the complete
    observation and reacquire every lifetime, ownership and layout guard.
    """
    pair = {tuple(previous), tuple(current)}
    return any(pair == {tuple(baseline), tuple(v*100 for v in baseline)}
               for baseline in BASELINES)


def maintain_limits(client, seconds, output):
    if not 0 < seconds <= 600:
        raise ValueError('maintenance duration must be in(0,600] seconds')
    first = inspect(client)  # Requires the current playable player before starting.
    owner, pid = first['owner'], first['pid']
    deadline = time.monotonic()+seconds
    moved_reads = 0
    with output.open('x') as log:
        log.write(json.dumps(dict(status='started', time=time.time(), pid=pid,
                                  owner=owner, seconds=seconds))+'\n')
        log.flush()
        while time.monotonic() < deadline:
            try:
                state = inspect(client)
            except RuntimeError as exc:
                # A read-only scan can race component compaction. Re-resolve,
                # retaining the original player; never retry a write failure.
                if str(exc) != 'component moved while scanning' or moved_reads >= 8:
                    raise
                moved_reads += 1
                log.write(json.dumps(dict(status='scan_moved',time=time.time(),owner=owner))+'\n')
                log.flush();time.sleep(.2)
                continue
            moved_reads = 0
            if state['pid'] != pid:
                raise RuntimeError('emulator changed; limit maintenance stopped')
            values = maintained_values(state, owner)
            if values is not None:
                base = state['component']
                if client.read_many([('read32',base+i) for i in (0,8,0x1c)]) != [DEFINITION,SCHEMA,owner]:
                    raise RuntimeError('player component changed before limit write')
                writes = [('write32',base+off,struct.unpack('>I',struct.pack('>f',v))[0])
                          for off,v in zip(OFFSETS,values)]
                event = dict(status='planned',time=time.time(),pid=pid,owner=owner,
                             component=base,previous=state['limits'],requested=values,writes=writes)
                log.write(json.dumps(event)+'\n');log.flush()
                client.write_many(writes)
                if client.read_many([('read32',address) for _,address,_ in writes]) != [v for _,_,v in writes]:
                    raise RuntimeError('post-write limit verification failed')
                log.write(json.dumps(dict(status='applied',time=time.time(),owner=owner,component=base))+'\n')
                log.flush()
            time.sleep(.2)


def combined_assistance(client, seconds, output):
    """Explicit bounded100x maintenance plus measured damage-pool refresh.

    This cannot prevent a lethal burst between polls or while writes are
    suspended. No new player lifetime is adopted. Every observation is logged,
    including unchanged limits, so write-log gaps are not mistaken for downtime.
    """
    from rpcs3_assist_probe import AssistSuspended, OwnedComponentProbe
    if not 0 < seconds <= 600:
        raise ValueError('combined duration must be in(0,600] seconds')
    first = inspect(client)
    probe = OwnedComponentProbe(client, first, DEFINITION, SCHEMA, OFFSETS)
    deadline = time.monotonic()+seconds
    offsets = (0x4E0, 0x4EC, 0x508, 0x514)
    limit_transitions = 0
    with output.open('x') as log:
        def record(**fields):
            log.write(json.dumps(dict(time=time.time(), **fields))+'\n')
            log.flush()
        record(status='started', pid=first['pid'], owner=first['owner'], seconds=seconds)
        while time.monotonic() < deadline:
            started = time.monotonic()
            try:
                state = probe.read()
                values = maintained_values(state, first['owner'])
                base = state['component']
                if client.read_many([('read32', base+i) for i in (0x4D0, 0x4D4)]) != [4, 0x80802C31]:
                    raise RuntimeError('damage pool layout changed')
                words = client.read_many([('read32', base+i) for i in offsets])
                damage = [struct.unpack('>f', struct.pack('>I', w))[0] for w in words]
                if any(not math.isfinite(v) or not 0 <= v <= 1 for v in damage):
                    raise RuntimeError('unexpected damage fraction')
                record(status='observed', pid=state['pid'], owner=state['owner'],
                       component=base, limits=state['limits'], damage=damage,
                       read_attempts=state.get('read_attempts', 1),
                       inspection_seconds=time.monotonic()-started)
                limit_writes = [] if values is None else [
                    ('write32', base+off, struct.unpack('>I', struct.pack('>f', v))[0])
                    for off, v in zip(OFFSETS, values)]
                writes = limit_writes + ([('write32', base+i, 0) for i in offsets] if any(words) else [])
                if writes:
                    current = probe.guard(state)
                    if current['limits'] != state['limits']:
                        if not known_limit_transition(state['limits'], current['limits']):
                            raise RuntimeError('limits changed before write; inspect again')
                        limit_transitions += 1
                        record(status='prewrite_limits_changed', owner=state['owner'],
                               component=base, previous=state['limits'],
                               current=current['limits'], attempt=limit_transitions)
                        if limit_transitions > MAX_PREWRITE_LIMIT_TRANSITIONS:
                            raise RuntimeError('limits kept changing before write; inspect again')
                        # No planned/write call exists for this observation.
                        # Read again through the same bound probe; never reuse
                        # its damage words, component or proposed writes.
                        time.sleep(.05)
                        continue
                    limit_transitions = 0
                    if client.read_many([('read32', base+i) for i in (0x4D0, 0x4D4)]) != [4, 0x80802C31]:
                        raise RuntimeError('damage pool changed before write')
                    # The process remains running: this PINE batch is not CPU atomic.
                    record(status='planned', owner=state['owner'], component=base, writes=writes)
                    try:
                        client.write_many(writes)
                        probe.guard(state)
                    except AssistSuspended as exc:
                        raise RuntimeError('guard suspended during write; inspect receipt') from exc
                    if limit_writes and client.read_many([('read32', a) for _, a, _ in limit_writes]) != [v for _, _, v in limit_writes]:
                        raise RuntimeError('post-write limit verification failed')
                    record(status='written', owner=state['owner'], component=base)
                else:
                    limit_transitions = 0
            except AssistSuspended as exc:
                record(status='suspended', reason=str(exc))
            except Exception as exc:
                record(status='failed', reason=str(exc))
                raise
            time.sleep(.2)


def main():
    from rpcs3ctl import PineClient
    ap = argparse.ArgumentParser(description=__doc__)
    modes = ap.add_mutually_exclusive_group()
    modes.add_argument('--scale', type=float)
    modes.add_argument('--restore', type=Path)
    modes.add_argument('--combined-seconds', type=float, help='Bounded fixed100x maintenance plus damage refresh; stops on respawn')
    modes.add_argument('--refresh-seconds', type=float, help='Bounded diagnostic player damage-pool refresh')
    modes.add_argument('--maintain-seconds', type=float, help='Bounded fixed100x player-limit maintenance; stops on respawn')
    ap.add_argument('--output', type=Path, help='required new evidence file for writes')
    ap.add_argument('--ipc-port', type=int, default=28012)
    args = ap.parse_args()
    c = PineClient(args.ipc_port)
    if args.combined_seconds is not None:
        if args.output is None: ap.error('combined assistance requires --output')
        combined_assistance(c,args.combined_seconds,args.output)
        return
    if args.maintain_seconds is not None:
        if args.output is None: ap.error("maintenance requires --output")
        maintain_limits(c,args.maintain_seconds,args.output)
        return
    if args.refresh_seconds is not None:
        if args.output is None: ap.error("refresh requires --output")
        refresh_damage(c,args.refresh_seconds,args.output)
        return
    before = inspect(c)
    if args.scale is None and args.restore is None:
        print(json.dumps(before)); return
    if args.output is None:
        ap.error('writes require --output')
    receipt = json.loads(args.restore.read_text()) if args.restore else None
    values = planned_values(before, args.scale, receipt)
    writes = [('write32', before['component']+off, struct.unpack('>I', struct.pack('>f', v))[0])
              for off, v in zip(OFFSETS, values)]
    proof = dict(before, status='planned', requested=values, writes=writes, time=time.time())
    with args.output.open('x') as f:
        json.dump(proof, f, indent=2)
    print(json.dumps(proof), flush=True)
    # Recheck ownership immediately before the single PINE batch. This is not
    # a CPU-atomic operation; any unexpected verification result is a failure.
    if c.read('read32', before['component']+0x1C) != before['owner']:
        raise RuntimeError('player component ownership changed')
    c.write_many(writes)
    actual = c.read_many([('read32', address) for _, address, _ in writes])
    if actual != [word for _, _, word in writes]:
        raise RuntimeError('vitality write verification failed; inspect evidence')
    proof['status'] = 'restored' if receipt else 'applied'
    args.output.write_text(json.dumps(proof, indent=2)+'\n')
    print(json.dumps(proof))


if __name__ == '__main__':
    main()
