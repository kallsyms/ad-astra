#!/usr/bin/env python3
"""Send a controlled Essential Elements counter probe to a local v2 server.

This does not grant a rare drop, persist progress, or listen for harvests.
The server validates quest ownership and allocates the live BAP sequences.
"""
import argparse
import json
from pathlib import Path
import time
import urllib.request


def request(spec, runtime_key, session):
    if set(spec) != {'materials', 'arc_kills'}:
        raise ValueError('spec must contain only materials and arc_kills')
    for name, maximum in [('materials', 10), ('arc_kills', 500)]:
        if type(spec[name]) is not int or not 0 <= spec[name] <= maximum:
            raise ValueError(f'{name} must be an integer in 0..{maximum}')
    key = int(runtime_key, 16)
    if not 0 < key < 1 << 64 or not session:
        raise ValueError('a runtime item key and explicit main session are required')
    return dict(type='quest_objective_probe', session_id=session,
                payload=dict(runtime_key_hex=f'{key:016x}', **spec))


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument('spec', type=Path)
    p.add_argument('--runtime-key', required=True)
    p.add_argument('--session', required=True)
    p.add_argument('--base-url', default='http://127.0.0.1:8080')
    p.add_argument('--send', action='store_true', help='dispatch; otherwise print the request')
    p.add_argument('--output', type=Path, required=True)
    args = p.parse_args()
    event = request(json.loads(args.spec.read_text()), args.runtime_key, args.session)
    result = dict(time=time.time(), diagnostic=True, persisted=False, request=event)
    if args.send:
        req = urllib.request.Request(args.base_url.rstrip('/') + '/debug/events',
                                     data=json.dumps(event).encode(),
                                     headers={'Content-Type': 'application/json'})
        with urllib.request.urlopen(req, timeout=15) as response:
            result['response'] = json.load(response)
    args.output.write_text(json.dumps(result, indent=2) + '\n')
    print(json.dumps(result))


if __name__ == '__main__':
    main()
