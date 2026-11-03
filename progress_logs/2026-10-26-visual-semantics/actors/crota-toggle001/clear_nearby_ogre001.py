#!/usr/bin/env python3
"""Ordinary setup fire at the independently visible, exact nearby Hallowed Ogre.

The retained unit toggles0x9e020/0x9e030 with the same full owner and unit handle.
Only this process accepts the latter flag, and only its one pinned Ogre is read.
This does not classify the flag, prove a living target, or establish a kill.
"""
import argparse
import json
from pathlib import Path
import sys
import time

sys.path.insert(0, '/run/tools')
from rpcs3_assist_probe import player_snapshot, process_identity
import rpcs3_mission_aim as aim
import rpcs3_mission_target as units
from rpcs3_transition_state import verify_peer
from rpcs3ctl import PineClient

DEFINITION = 0x810964E0
PROCESS = (1146, 1116455853)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--output', type=Path, required=True)
    parser.add_argument('--guardian', type=int, required=True)
    parser.add_argument('--target-owner', type=int, required=True)
    parser.add_argument('--unit-handle', type=int, required=True)
    args = parser.parse_args()
    if args.output.exists():
        raise FileExistsError(args.output)
    client = PineClient(28012)
    units.UNIT_FLAGS = units.UNIT_FLAGS | {0x9E030}

    def guard():
        verify_peer(28012, PROCESS[0])
        if process_identity() != PROCESS:
            raise RuntimeError('native process changed')
        player_snapshot(client, args.guardian)
        root = client.read('read32', 0x01ABC8AC)
        if client.read('read32', root + 0x90) != 32:
            raise RuntimeError('Crota Current32 changed')
        table, stride = client.read_many([('read32', 0x01A1D9E8), ('read32', 0x01A1D9EC)])
        if stride != units.STRIDE or not 0x60000000 <= table <= 0x68000000 - stride*8192:
            raise RuntimeError('unit table changed')
        address = table + (args.target_owner & 8191)*stride
        reads = [('read32', address + offset) for offset in (4, 12, 0x3C)]
        flags, owner, handle = client.read_many(reads)
        if flags not in units.UNIT_FLAGS or owner != args.target_owner or handle != args.unit_handle:
            raise RuntimeError('full Ogre allocation changed')
        resource = units.resolve_unit_resource(client, handle)
        header = client.read_many([('read32', resource + 4*i) for i in range(16)])
        if header[1] != DEFINITION or header[15] != owner:
            raise RuntimeError('Ogre definition or resource owner changed')
        after_flags, after_owner, after_handle = client.read_many(reads)
        # Both observed attack-state flags are permitted. Their nonidentity
        # bit may change while owner, full handle, table and unit stay held.
        if (after_flags not in units.UNIT_FLAGS or [after_owner, after_handle] != [owner, handle]
                or client.read('read32', 0x01A1D9E8) != table
                or units.resolve_unit_resource(client, handle) != resource):
            raise RuntimeError('full Ogre identity changed during observation')
        unit = dict(owner=owner, entity=address, unit=resource, unit_handle=handle,
                    definition=DEFINITION)
        return unit

    original = guard()
    target = dict(owner=args.target_owner, address=original['entity'] + 0x90, definition='810964e0')
    read_target = aim.read_aim_target

    def qualified_read(pine, selected):
        if selected != target:
            raise RuntimeError('another target was requested')
        before = guard()
        if before['entity'] != original['entity']:
            raise RuntimeError('Ogre entity table moved; requalification required')
        result = read_target(pine, selected)
        after = guard()
        if before != after:
            raise RuntimeError('Ogre full allocation changed during aim read')
        return result

    aim.read_aim_target = qualified_read
    evidence = args.output.with_suffix('.identity.json')
    evidence.write_text(json.dumps(dict(time=time.time(), original=original,
                                       observed_flag=0x9E030, process=PROCESS, player=args.guardian,
                                       ordinary_fire_cap=12, enemy_writes=0), indent=2) + '\n')
    aim.camera_assist(target, 3.8, 12, args.output)


if __name__ == '__main__':
    main()
