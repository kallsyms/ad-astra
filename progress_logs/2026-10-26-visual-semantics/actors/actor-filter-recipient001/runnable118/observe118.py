#!/usr/bin/env python3
"""Build the exact original observer argv from a fresh owned runtime binding."""
import argparse
import json
from pathlib import Path
import sys


def argv(config, phase, output):
    native = config['native']
    if (phase not in ('actor', 'null') or native['current_index'] != 32
            or not isinstance(native['pid'], int) or native['pid'] <= 0
            or not isinstance(native['start_ticks'], int) or native['start_ticks'] <= 0
            or not isinstance(native['guardian'], int) or native['guardian'] in (0, 0xFFFFFFFF)
            or not 0 <= native['current_hash'] <= 0xFFFFFFFF):
        raise ValueError('fresh bounded Council binding required')
    character = native['character']
    if not isinstance(character, str) or len(character) != 16:
        raise ValueError('exact sixteen-digit opaque character hex required')
    character_value = int(character, 16)
    return ['--pid', str(native['pid']), '--start-ticks', str(native['start_ticks']),
            '--guardian', hex(native['guardian']), '--character', hex(character_value),
            '--current-index', '32', '--current-hash', hex(native['current_hash']),
            '--phase', phase, '--output', str(output)]


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--config', required=True, type=Path)
    parser.add_argument('--phase', required=True, choices=('actor', 'null'))
    parser.add_argument('--output', required=True, type=Path)
    parser.add_argument('--print-argv', action='store_true', help='CPU-only exact argument preflight; no PINE')
    args = parser.parse_args()
    command = argv(json.loads(args.config.read_text()), args.phase, args.output)
    if args.print_argv:
        print(json.dumps(['python3', '/run/observer/read_recipient117.py', *command]))
        return 0
    sys.path.insert(0, '/run/observer')
    from read_recipient117 import main as observe
    return observe(command)


if __name__ == '__main__':
    raise SystemExit(main())
