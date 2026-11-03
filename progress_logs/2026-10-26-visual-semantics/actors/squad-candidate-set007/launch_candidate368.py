"""Real host launch boundary: one fixed environment for preflight and execution."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import subprocess
import sys
import time


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('action', choices=('preflight', 'run'))
    parser.add_argument('--root', type=Path, required=True)
    parser.add_argument('--ram', type=Path, required=True)
    parser.add_argument('--view', type=Path, required=True)
    parser.add_argument('--run-id', required=True)
    args = parser.parse_args()
    root, ram = args.root.resolve(strict=True), args.ram.resolve(strict=True)
    working = ram / 'observers/actors/squad-candidate-set007'
    caller = working / 'call_candidate248.py'
    tools = ram / 'tools'
    environment = dict(os.environ)
    environment['PYTHONPATH'] = os.pathsep.join(map(str, (
        tools, working, ram / 'observers/actors/ai-objective-reference003')))
    command = [sys.executable, str(caller), '--root', str(root),
               '--proof', str(root / 'evidence/proof011.json'), '--view', str(args.view),
               '--tools', str(tools), '--run-id', args.run_id]
    # The exact eventual command, cwd and environment are used here. --help
    # exits during the real caller's argparse path, before proof/native/request
    # I/O. A failure here never starts the field block or triggers cleanup.
    check = subprocess.run(command + ['--help'], cwd=working, env=environment,
                           capture_output=True, text=True, timeout=10)
    receipt = dict(command=command, working_directory=str(working),
                   pythonpath=environment['PYTHONPATH'], caller_sha256=hashlib.sha256(caller.read_bytes()).hexdigest(),
                   preflight_command=command + ['--help'], preflight_returncode=check.returncode,
                   preflight_stdout=check.stdout, preflight_stderr=check.stderr,
                   preflight_unix=time.time(), field_entrypoint_started=False)
    output = root / 'evidence' / ('entrypoint368-' + str(time.time_ns()) + '.json')
    if check.returncode or args.action == 'preflight':
        output.write_text(json.dumps(receipt, indent=2) + '\n')
        print(json.dumps(dict(status='pre_io_refusal' if check.returncode else 'actual_cli_imports_and_argparse_pass',
                              receipt=str(output))))
        raise SystemExit(check.returncode)
    receipt['field_entrypoint_started'] = True
    try:
        result = subprocess.run(command, cwd=working, env=environment,
                                capture_output=True, text=True, timeout=105)
        receipt.update(returncode=result.returncode, stdout=result.stdout, stderr=result.stderr)
    finally:
        # This branch can contain real publication, so it is never retried.
        # The standard owned closure follows the frozen caller's own finally.
        receipt['finished_unix'] = time.time()
        output.write_text(json.dumps(receipt, indent=2) + '\n')
        closed = subprocess.run([sys.executable, str(root / 'boundary331.py'), 'close'],
                                capture_output=True, text=True, timeout=30)
        receipt.update(close_returncode=closed.returncode, close_stdout=closed.stdout,
                       close_stderr=closed.stderr)
        output.write_text(json.dumps(receipt, indent=2) + '\n')
    print(json.dumps(dict(returncode=receipt.get('returncode'), receipt=str(output))))
    raise SystemExit(receipt.get('returncode', 1))


if __name__ == '__main__':
    main()
