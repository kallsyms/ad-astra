#!/usr/bin/env python3
"""Read two initialized type cells once, under an existing owner's PID/PINE guard.

No avatar, gameplay input, writes, scan or polling. The owner retains its normal
container/image/account guard. This does not qualify a live capture recipient.
"""
import argparse
import json
from pathlib import Path
import sys
import time
from types import SimpleNamespace

UUID = 'PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a'
CELLS = (0x018F0B84, 0x018F0B8C)
SOURCE = {0x00394ADC: 0x80840B84, 0x00394AE4: 0x80840000,
          0x00213B4C: 0x80630B84, 0x00213A48: 0x80630B8C}


def require(value, message):
    if not value:
        raise RuntimeError(message)


def sample(client, process, peer, expected, clock=time.monotonic):
    deadline = clock() + 2
    def guard():
        require(clock() < deadline and process() == expected, 'owned process/deadline changed')
        peer(28012, expected[0])
        require((client.query_string('uuid'), client.query_string('id'), client.query_string('game-version'))
                == (UUID, 'NPUB31202', '01.24') and client.status()['status'] == 'running',
                'expected running native game')
        require(client.read_many([('read32', address) for address in SOURCE]) == list(SOURCE.values()),
                'canonical typed-lookup instructions differ')
    def read(addresses):
        require(clock() < deadline, 'one-read deadline expired')
        value = client.read_many([('read32', address) for address in addresses])
        require(len(value) == len(addresses) and clock() < deadline, 'short or expired read')
        return value
    guard()
    pointers = read(CELLS)
    require(all(isinstance(pointer, int) and pointer % 4 == 0
                and 0x10000 <= pointer <= 0x80000000 - 4 for pointer in pointers),
            'type cell is uninitialized or outside the qualified pointer domain')
    words = read(pointers)
    require(read(CELLS) == pointers and read(pointers) == words, 'type registration changed during read')
    guard()
    return [dict(cell=f'{cell:08x}', pointer=f'{pointer:08x}', words=[words[i]])
            for i, (cell, pointer) in enumerate(zip(CELLS, pointers))]


def dependencies(tools, pid_file):
    sys.path.insert(0, str(tools))
    import rpcs3ctl
    from rpcs3_assist_probe import process_identity
    from rpcs3_transition_state import verify_peer
    rpcs3ctl.PID_FILE = pid_file  # Existing controller state only; never create/modify it.
    return SimpleNamespace(process=process_identity, peer=verify_peer, client=rpcs3ctl.PineClient)


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--tools', type=Path, required=True)
    parser.add_argument('--pid-file', type=Path, required=True)
    parser.add_argument('--pid', type=int, required=True)
    parser.add_argument('--start', type=int, required=True)
    parser.add_argument('--output', type=Path, required=True)
    args = parser.parse_args(argv)
    require(args.output.parent.is_dir() and not args.output.exists() and not args.output.is_symlink(),
            'exclusive output in an existing owned directory required')
    report = dict(time=time.time(), qualified=False, process=[args.pid, args.start], writes=0, inputs=0)
    try:
        expected = (args.pid, args.start)
        require(args.pid > 0 and args.start > 0 and int(args.pid_file.read_text().strip()) == args.pid,
                'existing owned controller PID differs')
        deps = dependencies(args.tools, args.pid_file)
        require(deps.process() == expected, 'owned process differs before PINE')
        deps.peer(28012, args.pid)
        report['rows'] = sample(deps.client(28012, timeout=0.3), deps.process, deps.peer, expected)
        report['qualified'] = True
    except Exception as error:
        report['refusal'] = repr(error)
    report['end'] = time.time()
    with args.output.open('x') as output:
        json.dump(report, output, indent=2)
        output.write('\n')
    print(json.dumps(dict(qualified=report['qualified'], output=str(args.output))))
    return 0 if report['qualified'] else 1


if __name__ == '__main__':
    raise SystemExit(main())
