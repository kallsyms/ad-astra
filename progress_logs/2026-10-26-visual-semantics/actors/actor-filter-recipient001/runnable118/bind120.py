#!/usr/bin/env python3
"""Fill one fresh Actor118 binding from existing owned-player read helpers."""
import argparse
import json
from pathlib import Path
import sys

import observe118


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--output', type=Path, required=True)
    args = parser.parse_args(argv)
    if args.output.exists() or args.output.is_symlink() or not args.output.parent.is_dir():
        raise RuntimeError('exclusive owned binding path required')
    sys.path.insert(0, '/run/tools')
    from rpcs3ctl import PineClient
    from rpcs3_assist_probe import player_snapshot, process_identity
    from rpcs3_transition_state import verify_peer
    from read_lair_player_reference import read_player_candidates
    expected = process_identity()
    verify_peer(28012, expected[0])
    client = PineClient(28012)
    if (client.query_string('uuid'), client.query_string('id'), client.query_string('game-version')) != (
            'PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a', 'NPUB31202', '01.24'):
        raise RuntimeError('wrong game executable')
    _, owner = player_snapshot(client)
    player = read_player_candidates(client, owner, 0x2000000011F35EC8)
    root = client.read('read32', 0x01ABC8AC)
    current = client.read_many([('read32', root + offset) for offset in (0x90, 0x94, 0x98)])
    if current[2] != 32 or process_identity() != expected:
        raise RuntimeError('owned Council Current/lifetime not yet qualified')
    config = dict(trial_id='ACTOR118-actual120', probe_dir='/run/probe118',
                  native_dir='/run/evidence/actor118-block',
                  native=dict(pid=expected[0], start_ticks=expected[1], guardian=owner,
                              character='2000000011f35ec8', current_index=32, current_hash=current[1]))
    observe118.argv(config, 'actor', Path(config['native_dir']) / 'preflight-only.json')
    _, after_owner = player_snapshot(client, owner)
    if (after_owner != owner or read_player_candidates(client, owner, 0x2000000011F35EC8) != player
            or process_identity() != expected or client.read('read32', 0x01ABC8AC) != root
            or client.read_many([('read32', root + offset) for offset in (0x90, 0x94, 0x98)]) != current):
        raise RuntimeError('owned player/Current changed during binding')
    with args.output.open('x') as stream:
        json.dump(config, stream, indent=2)
        stream.write('\n')
    print(json.dumps(dict(bound=True, process=list(expected), guardian=owner,
                          character=config['native']['character'], current=current)))
    return 0


if __name__ == '__main__':
    raise SystemExit(main())
