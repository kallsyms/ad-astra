#!/usr/bin/env python3
"""Read or persist generic quest objectives through the local v2 debug API.

The file contains mode and objective_hash/value pairs. Event IDs are stable
award identifiers: reuse for retries, change for a genuinely different award.
"""
import argparse
import json
from pathlib import Path
import urllib.parse
import urllib.request


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument('spec', nargs='?', type=Path)
    p.add_argument('--character', required=True)
    p.add_argument('--runtime-key')
    p.add_argument('--event-id')
    p.add_argument('--base-url', default='http://127.0.0.1:8080')
    p.add_argument('--send', action='store_true')
    p.add_argument('--output', type=Path, required=True)
    a = p.parse_args()
    url = a.base_url.rstrip('/') + '/debug/quests/progress'
    if a.spec:
        if not a.runtime_key or not a.event_id:
            p.error('--runtime-key and --event-id required for a mutation')
        spec = json.loads(a.spec.read_text())
        if set(spec) - {'mode', 'objectives', 'expected_revision'}:
            p.error('spec supports mode, objectives, expected_revision only')
        request = dict(spec, character_id=a.character, runtime_key_hex=a.runtime_key, event_id=a.event_id)
        result = {'request': request, 'sent': a.send}
        if a.send:
            req = urllib.request.Request(url, data=json.dumps(request).encode(), headers={'Content-Type': 'application/json'})
            with urllib.request.urlopen(req, timeout=30) as response:
                result['response'] = json.load(response)
    else:
        with urllib.request.urlopen(url + '?' + urllib.parse.urlencode({'character_id': a.character}), timeout=30) as response:
            result = json.load(response)
    a.output.write_text(json.dumps(result, indent=2) + '\n')
    print(json.dumps(result))


if __name__ == '__main__':
    main()
