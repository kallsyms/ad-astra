"""Submit one explicitly selected leg to the already guarded private fixture."""
import argparse
import json
from pathlib import Path
import re
import subprocess
import time


ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/identity-contact030')
CONTROL = ROOT / 'evidence/server/contact030-control'


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('case_id')
    parser.add_argument('baseline_id')
    parser.add_argument('action', choices=['capture', 'publish', 'restore'])
    parser.add_argument('field', choices=['level', 'light'])
    parser.add_argument('expected', type=int)
    parser.add_argument('--value', type=int)
    args = parser.parse_args()
    if args.action == 'publish' and args.value is None:
        parser.error('publish requires an explicit value')
    if args.action != 'publish' and args.value is not None:
        parser.error('only publish accepts value')
    container = 'd1-identity-contact030-server'
    state = json.loads(subprocess.check_output(['docker', 'inspect', container], text=True))[0]['State']
    if not state['Running'] or state['Pid'] <= 0:
        raise RuntimeError('owned server is not running')
    result = subprocess.run(['docker', 'logs', '--since', state['StartedAt'], container],
                            capture_output=True, text=True, check=True)
    sessions = {}
    pattern = r'session_id=((?:main|activity)-[0-9a-f-]+) role=(main|activity) remote=(172\.30\.254\.(?:20|21)):'
    for session, role, host in re.findall(pattern, result.stdout + result.stderr):
        sessions.setdefault((host, role), set()).add(session)
    names = {}
    for label, host in [('subject', '172.30.254.20'), ('observer', '172.30.254.21')]:
        for role in ['main', 'activity']:
            values = sessions.get((host, role), set())
            if len(values) != 1:
                raise RuntimeError('exact current session mapping is not unique')
            names[label + '_' + role] = next(iter(values))
    request = dict(case_id=args.case_id, baseline_id=args.baseline_id,
        action=args.action, field=args.field, expected_value=args.expected,
        account_key='4000000007bad13f', character_key='200000000ef35ec8',
        deadline_unix_milli=int(time.time() * 1000) + 15000, **names)
    if args.value is not None:
        request['value'] = args.value
    old = [json.loads(line) for line in (CONTROL / 'receipts.jsonl').read_text().splitlines()]
    if any(row.get('case_id') == args.case_id for row in old):
        raise RuntimeError('case ID already consumed; no retry')
    stage = CONTROL / ('request-' + args.case_id + '.tmp')
    with stage.open('x') as output:
        output.write(json.dumps(request) + '\n')
    stage.replace(CONTROL / 'request.json')
    until = time.monotonic() + 16
    while time.monotonic() < until:
        for line in (CONTROL / 'receipts.jsonl').read_text().splitlines():
            row = json.loads(line)
            if row.get('case_id') == args.case_id:
                if row.get('status') in ['planned', 'whole_write_completed']:
                    continue
                print(json.dumps({key: row[key] for key in
                    ['case_id', 'status', 'error'] if key in row}))
                return 0 if row['status'] in ['observed', 'written'] else 2
        time.sleep(.25)
    raise RuntimeError('receipt deadline; preserve request and do not retry')


if __name__ == '__main__':
    raise SystemExit(main())
