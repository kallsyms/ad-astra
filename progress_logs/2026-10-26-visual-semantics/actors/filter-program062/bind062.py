"""Bind the fresh selected Crota player before the read-only filter qualifier."""
import argparse
import json
from pathlib import Path
import sys
import time

sys.path.insert(0, '/run/tools')
from rpcs3_assist_probe import player_snapshot, process_identity
from rpcs3_transition_state import verify_peer
from rpcs3ctl import PineClient
from read_lair_player_reference import read_player_candidates


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--character', required=True)
    parser.add_argument('--output', type=Path, required=True)
    args = parser.parse_args()
    identity = process_identity()
    verify_peer(28012, identity[0])
    client = PineClient(28012)
    _, owner = player_snapshot(client)
    candidate = read_player_candidates(client, owner, int(args.character, 16))
    if process_identity() != identity or player_snapshot(client, owner)[1] != owner:
        raise RuntimeError('owned process or selected player changed')
    value = dict(pid=identity[0], start_ticks=identity[1], guardian=owner,
                 character=args.character, candidate=candidate, completed_unix=time.time(),
                 limit='Binding only; full source/member/filter/UI qualification is separate.')
    with args.output.open('x') as output:
        json.dump(value, output, indent=2)
        output.write('\n')
    print(json.dumps(dict(pid=identity[0], start_ticks=identity[1], guardian=owner)))


if __name__ == '__main__':
    main()
