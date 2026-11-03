"""Thin read-only wrapper around the executed018 owned fallback reader."""
import argparse
import importlib.util
import json
from pathlib import Path
import time

from rpcs3_assist_probe import process_identity
from rpcs3_transition_state import verify_peer
from rpcs3ctl import PineClient

spec = importlib.util.spec_from_file_location(
    'fallback018', Path(__file__).with_name('cayde-fallback-reader018.py'))
reader = importlib.util.module_from_spec(spec)
spec.loader.exec_module(reader)
# This trial uses the authored Crota entrance (map2 / Current16).
reader.CURRENT_SLICE = 16


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--pid', type=int, required=True)
    parser.add_argument('--start-ticks', type=int, required=True)
    parser.add_argument('--output', type=Path, required=True)
    parser.add_argument('--fallback', type=lambda x: int(x, 0))
    args = parser.parse_args()
    expected_process = (args.pid, args.start_ticks)
    client = PineClient(28012)
    identity = None
    with args.output.open('x') as output:
        for index in range(3):
            verify_peer(28012, args.pid)
            if process_identity() != expected_process:
                raise RuntimeError('actual tracked process generation differs')
            sample = reader.snapshot(client)
            if tuple(sample['process']) != expected_process:
                raise RuntimeError('reader process changed')
            if args.fallback is not None and sample['fallback_raw'] != args.fallback:
                raise RuntimeError('actual owned fallback does not meet prerequisite')
            current = (sample['owner'], sample['native_player_datum'],
                       sample['character_key_hex'], sample['current_slice_raw'],
                       sample['fallback_raw'])
            if identity is not None and current != identity:
                raise RuntimeError('full owned lifetime/fallback changed')
            identity = current
            output.write(json.dumps(sample) + '\n')
            output.flush()
            if index < 2:
                time.sleep(0.5)


if __name__ == '__main__':
    main()
