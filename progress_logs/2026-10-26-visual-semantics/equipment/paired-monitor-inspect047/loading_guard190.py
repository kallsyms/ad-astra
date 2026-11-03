"""Read-only initial remote-allocation readiness; measurement still uses185."""
import argparse
import json
from pathlib import Path
import sys

sys.path[:0] = ['/run/tools', '/run/monitor']
import read_monitor185 as monitor
from rpcs3_assist_probe import player_snapshot, process_identity
from rpcs3_transition_state import verify_peer
from rpcs3ctl import PineClient


def initial_absence(own, other, guardian, handles):
    """Only the retained184 initial absent-owner shape may settle."""
    monitor.identity_require(own['guardian'] == guardian and guardian != monitor.INVALID,
                             'initial own full guardian differs')
    monitor.identity_require(own['index'] != other['index'] and own['character'] != other['character'],
                             'initial selected players alias')
    monitor.identity_require(other['guardian'] == monitor.INVALID
                             and handles[other['index']] == monitor.INVALID,
                             'remote is not the exact initially unallocated owner/mapping')
    return False


def main():
    p = argparse.ArgumentParser()
    p.add_argument('--pid', type=int, required=True)
    p.add_argument('--start', type=int, required=True)
    p.add_argument('--character', type=lambda x:int(x,0), required=True)
    p.add_argument('--other-character', type=lambda x:int(x,0), required=True)
    p.add_argument('--output', type=Path, required=True)
    args = p.parse_args()
    expected = (args.pid,args.start)
    monitor.identity_require(process_identity() == expected, 'process lifetime differs')
    verify_peer(28012,args.pid)
    client = PineClient(28012)
    monitor.identity_require(client.query_string('uuid') == monitor.UUID
                             and client.status()['status'] == 'running', 'native image/state differs')
    read = monitor.Reads(client,{})
    image = monitor.Image(Path('/run/client/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf'),
                          '81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c')
    image.verify_critical(read)
    world = monitor.pointer(read.word(0x01ABC8AC),0x9C)
    current = read.words(world+0x90,3)
    monitor.identity_require(current == [8,0x811C9DC5,8], 'complete cold Moon Current tuple differs')
    pose,guardian = player_snapshot(client)
    try:
        players = monitor.player_rows(read,args.character,args.other_character,guardian)
        own,other = players['own'],players['other']
        ready = True
    except monitor.IdentityChanged as error:
        if str(error) != 'owned/remote guardian identities differ or are not distinct':
            raise
        # player_rows has already checked pool/bitmap/all live full owners.
        # Re-read its exact selected rows; finish() fences all earlier reads.
        mapping = monitor.pointer(read.word(0x01A1D714),88)
        handles = read.words(mapping+8,20)
        pool,stride = read.words(0x01A1D728,2)
        descriptor = monitor.pointer(read.word(0x01A1D720),0x14)
        bitmap_descriptor = monitor.pointer(read.word(descriptor+8),12)
        active = read.word(monitor.pointer(read.word(bitmap_descriptor+8)),True)
        selected = []
        for index in range(20):
            if active & (1 << index):
                row = pool+index*stride
                character = read.values([('read64',row+0x18)])[0]
                if character in (args.character,args.other_character):
                    selected.append(dict(index=index,row=row,character=character,
                        guardian=read.word(row+0x54),bit44=read.word(row+0x44),
                        source_word4c=read.word(row+0x4C)))
        own, = [r for r in selected if r['character']==args.character]
        other, = [r for r in selected if r['character']==args.other_character]
        ready = initial_absence(own,other,guardian,handles)
    read.finish()
    later,later_guardian = player_snapshot(client,guardian)
    monitor.identity_require(later_guardian == guardian and process_identity() == expected,
                             'late own/process lifetime differs')
    monitor.identity_require(client.read('read32',0x01ABC8AC)==world
                             and client.read_many([('read32',world+0x90+i*4) for i in range(3)])==current,
                             'late Current/world differs')
    out = dict(ready=ready,initial_remote_absent=not ready,process=list(expected),world=world,
               current=current,own=own,other=other,read_count=read.count,writes=0)
    args.output.write_text(json.dumps(out,indent=2)+'\n')
    print(json.dumps(out))


if __name__ == '__main__':
    main()
