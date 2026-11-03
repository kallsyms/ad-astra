#!/usr/bin/env python3
"""Expose ordinary bounded Gold1 controls with a fresh guard before each input."""
import json
from pathlib import Path
import sys
import time

sys.dont_write_bytecode = True
from gold_guard102 import Control, sample

RULES = Path('/run/evidence/gold-approach102/rules.json')


def check_command(args):
    if not args:
        raise RuntimeError('missing control')
    if args[:2] in (['pine', 'status'], ['memory', 'pose'], ['memory', 'actor']) or args[0] in ('status', 'screenshot'):
        return False
    if args[:2] in (['pad', 'clear'], ['pad', 'caps']):
        return False
    if len(args) < 2 or args[0] != 'pad' or args[1] not in ('stick', 'press', 'set'):
        raise RuntimeError('only ordinary bounded pad controls are exposed')
    if args[1] == 'press':
        buttons = args[2:args.index('--duration')]
        if not buttons or set(buttons) - {'cross', 'l3'}:
            raise RuntimeError('approach forbids interaction, menu and attack buttons')
    if args[1] in ('stick', 'press'):
        duration = float(args[args.index('--duration') + 1])
        if not 0 < duration <= 4:
            raise RuntimeError('ordinary action exceeds4s')
    else:
        buttons = args[args.index('--buttons') + 1].split(',')
        if not buttons or set(buttons) - {'cross', 'l3'}:
            raise RuntimeError('combined input has an unapproved button')
        if not 0 < int(args[args.index('--ttl-ms') + 1]) <= 4500:
            raise RuntimeError('combined input lifetime exceeds bound')
        for trigger in ('--l2', '--r2'):
            if trigger in args and int(args[args.index(trigger) + 1]) != 0:
                raise RuntimeError('trigger input forbidden')
    return True


def main():
    args = sys.argv[1:]
    guarded = check_command(args)
    if guarded:
        if RULES.with_name('guard-refused.json').exists():
            raise RuntimeError('prior approach lifetime/source refusal is final')
        rules = json.loads(RULES.read_text())
        duration = (int(args[args.index('--ttl-ms') + 1]) / 1000 if args[1] == 'set'
                    else float(args[args.index('--duration') + 1]))
        if time.time() + duration > rules['controls_deadline_unix']:
            raise RuntimeError('bounded approach control deadline expired')
        observed = sample(rules['pid'], Path(rules['trace']), Path(rules['database']), rules['identity'])
        with RULES.with_name('control-guards.jsonl').open('a') as out:
            out.write(json.dumps({'unix': observed['unix'], 'argv': args,
                                  'position': observed['actor']['position'],
                                  'identity': rules['identity']}) + '\n')
    result = Control.ctl(*args)
    sys.stdout.write(result.stdout)
    sys.stderr.write(result.stderr)


if __name__ == '__main__':
    main()
