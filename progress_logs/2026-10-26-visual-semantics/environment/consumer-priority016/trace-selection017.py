"""Observe actual spawn selection registers with existing nonstopping traces.

The native player does not exist in Orbit. Capture its identity at the actual
consumer, then qualify those original hits before interpreting any result.
"""
import argparse
import json
from pathlib import Path
import sys
import time

UUID = 'PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a'
ROOTS = (0x01a1d714, 0x01a1d728, 0x01a1d72c, 0x01b29450, 0x01b294f0)
PCS = (0x003a97a4, 0x003a97b4, 0x003a9ad0,
       0x003a9c00, 0x003a9c34, 0x003a9c4c, 0x003a9c54)


def source_binding(client):
    from rpcs3_assist_probe import process_identity
    before = process_identity()
    if (client.query_string('uuid') != UUID or client.query_string('id') != 'NPUB31202'
            or client.query_string('game-version') != '01.24'
            or client.status()['status'] != 'running'):
        raise RuntimeError('exact running Destiny executable required')
    if process_identity() != before:
        raise RuntimeError('process generation changed during source binding')
    return dict(process=list(before), uuid=UUID)


def trace_arguments():
    args = ['spawn-selection017', '--trace-only', '--trace-no-default-memory',
            '--trace-dump-on-sigusr1', '--wait-timeout', '240', '--timeout-ok',
            '--resume-target-on-exit']
    for pc in PCS:
        args.extend(['--trace-memory-rule', f'{pc:#x}:r19:0:0x10'])
        for address in ROOTS:
            args.extend(['--trace-memory-abs', f'{pc:#x}:{address:#x}:4'])
    # Entry row includes character+18 and full datum+4c; the later row at9ad0
    # must agree. r24 is the full native player handle at both source sites.
    args.extend(['--trace-memory-rule', '0x3a97a4:r3:0:0x50'])
    args.extend(['--trace-memory-rule', '0x3a97b4:r3:0:8'])
    args.extend(['--trace-memory-rule', '0x3a9ad0:r4:0:0x50'])
    for pc in PCS[2:]:
        # r25 is the native-computed datum record base, not a cached address.
        args.extend(['--trace-memory-rule', f'{pc:#x}:r25:0x5d0:4'])
    for pc in PCS[3:]:
        args.extend(['--trace-memory-rule', f'{pc:#x}:r1:0x1c8:0x18'])
    args.extend(['--trace-memory-rule', '0x3a9c4c:r3:0x580:4'])
    return args


def main():
    from rpcs3ctl import PineClient
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('mode', choices=('bind', 'trace'))
    parser.add_argument('--binding', required=True, type=Path)
    args = parser.parse_args()
    current = source_binding(PineClient(28012))
    if args.mode == 'bind':
        with args.binding.open('x') as stream:
            json.dump(dict(current, bound_unix=time.time()), stream, indent=2)
            stream.write('\n')
        print(json.dumps({'mode': 'source-bound-read-only', **current}))
        return
    binding = json.loads(args.binding.read_text())
    if any(current[k] != binding[k] for k in current):
        raise RuntimeError('process/source lifetime changed before trace start')
    from guarded_launch017 import require_static_decoder
    require_static_decoder(Path('/run/client/rpcs3/RPCS3.log').read_text(errors='replace'))
    sys.path.insert(0, str(Path(__file__).parent))
    import rpcs3_rsp_probe as rsp
    rsp.PROBES['spawn-selection017'] = [
        rsp.Breakpoint(pc, f'spawn selection {pc:08x}', lambda *unused: None)
        for pc in PCS]
    raise SystemExit(rsp.main(trace_arguments()))


if __name__ == '__main__':
    main()
