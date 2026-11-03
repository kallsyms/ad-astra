#!/usr/bin/env python3
"""Owned native context and one bounded genuine-input qualification.

Use inputs only from the reviewed upper-gantry safe floor, with one controller
lease. There are no relocation, vitality, timer or sensor memory writes.
"""
import argparse
import fcntl
import json
import math
from pathlib import Path
import time


def main():
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument('action',choices=('context','inputs'))
    parser.add_argument('--output',type=Path,required=True)
    parser.add_argument('--expected',type=Path)
    parser.add_argument('--lease',type=Path,default=Path('/run/controller.lock'))
    args=parser.parse_args()
    if args.output.exists():raise RuntimeError('fresh output required')
    from rpcs3ctl import PineClient,pad_button_mask
    from rpcs3_assist_probe import process_identity
    from rpcs3_transition_state import verify_peer
    from rpcs3_memory import relocation_lifetime,actor_snapshot,discover_physics_component,physics_snapshot
    from rpcs3_inactivity_probe import inspect,changes
    import read_channels110 as door
    identity=process_identity()
    verify_peer(28012,identity[0])
    client=PineClient(28012)
    life,address=relocation_lifetime(client)
    if life['process']!=identity:raise RuntimeError('process changed during discovery')
    if args.expected:
        expected=json.loads(args.expected.read_text())['lifetime'];expected['process']=tuple(expected['process'])
        relocation_lifetime(client,expected=expected)
    def guard():
        verify_peer(28012,identity[0])
        relocation_lifetime(client,expected=life)
        if client.status()['status']!='running':raise RuntimeError('running game required')
        if client.read_many([('read32',a) for a in door.CODE])!=list(door.CODE.values()):raise RuntimeError('device code changed')
        world=client.read('read32',0x01abc8ac)
        if not 0x10000<=world<0x70000000 or client.read('read32',world+0x90)!=8:raise RuntimeError('Current8 required')
        return actor_snapshot(client,address)
    before=guard()
    initial_end=time.monotonic()+3
    while True:
        before=guard()
        try:
            component=discover_physics_component(client,before)
            break
        except RuntimeError as error:
            if str(error)!='expected one live player physics body, found component targets: {}':raise
            if time.monotonic()>=initial_end:
                raise RuntimeError('initial physics still settling; read-only refusal, preserve healthy client') from error
            time.sleep(.1)
    before['physics']=physics_snapshot(client,before,component)
    result=dict(status='qualified_read_only_context',lifetime=life,actor=before,observed_unix=time.time(),inputs_sent=0,memory_writes=0)
    if args.action=='inputs':
        if args.expected is None:raise RuntimeError('explicit same-lifetime context required')
        anchor=[-256.062347,-505.357178,310.121887]
        if math.dist(before['position'],anchor)>1:
            raise RuntimeError('reviewed upper safe-floor pose required before bounded input')
        feedback=inspect(client,process_identity,input_clocks_only=True)
        with args.lease.open('a') as lease:
            fcntl.flock(lease,fcntl.LOCK_EX|fcntl.LOCK_NB)
            try:
                for values,seconds in ((dict(buttons=pad_button_mask(['r1'])),.15),({},.20),(dict(lx=0),.10),({},.75)):
                    guard()
                    client.d1_pad_set(enabled=True,connected=True,ttl_ms=1000,**values)
                    result['inputs_sent']+=1
                    time.sleep(seconds)
                after=guard()
                after['physics']=physics_snapshot(client,after,component)
                delta=math.dist(before['position'],after['position'])
                update=changes(feedback,inspect(client,process_identity,input_clocks_only=True))
                if not .15<=delta<=1.2 or abs(after['position'][2]-before['position'][2])>.2:
                    raise RuntimeError('bounded movement did not establish supported displacement')
                if not all(update[key] for key in ('digital_advanced','analog_advanced','combined_advanced')):
                    raise RuntimeError('native digital/analog/combined clocks did not all advance')
                result.update(status='qualified_genuine_inputs',after=after,feedback_before=feedback,input_changes=update,
                              displacement=delta,displacement_verified=True,observed_unix=time.time())
            finally:
                # Never clear an emulator belonging to a replacement lifetime.
                guard()
                client.d1_pad_clear()
    guard()
    with args.output.open('x') as stream:json.dump(result,stream,indent=2);stream.write('\n')


if __name__=='__main__':main()
