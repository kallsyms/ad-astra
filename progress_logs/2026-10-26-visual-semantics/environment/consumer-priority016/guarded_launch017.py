"""Launch only after effective decoder and every trace registration qualify."""
from pathlib import Path
import subprocess

ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/environment/spawn-selection017')
PCS = (0x3a97a4, 0x3a97b4, 0x3a9ad0, 0x3a9c00, 0x3a9c34, 0x3a9c4c, 0x3a9c54)


def require_static_decoder(boot_log):
    if "invalid enum or integer" in boot_log:
        raise RuntimeError('RPCS3 rejected a configured enum')
    used = boot_log.split('Used configuration:', 1)
    if len(used) != 2:
        raise RuntimeError('effective boot configuration is unavailable')
    config = used[1].split('Boot path:', 1)[0]
    if ('  PPU Decoder: Interpreter (static)\n' not in config
            or '  SPU Decoder: Recompiler (LLVM)\n' not in config):
        raise RuntimeError('effective PPU static/SPU LLVM diagnostic required')


def require_registration(trace_log):
    if 'trace SIGUSR1 trigger armed' not in trace_log or 'Traceback' in trace_log:
        raise RuntimeError('trace registration did not reach its ready boundary')
    if any(marker in trace_log for marker in ('Qd1TraceRemoveAll', 'trace continue timed out',
                                              'trace dump requested', 'remote closed')):
        raise RuntimeError('trace window already ended')
    for pc in PCS:
        line = f'Qd1TraceAdd:{pc:08x} (spawn selection {pc:08x}) -> OK'
        if line not in trace_log:
            raise RuntimeError(f'trace site {pc:08x} was not accepted')
    rules = [line for line in trace_log.splitlines()
             if line.startswith(('Qd1TraceMemAdd:', 'Qd1TraceMemAbsAdd:'))]
    if len(rules) != 55 or any(not line.endswith(' -> OK') for line in rules):
        raise RuntimeError('bounded trace memory registrations are incomplete')


def guarded_launch(boot_log, trace_log, run=subprocess.run):
    # Both dependent checks are in the same call path as the only Launch.
    # A failed assertion cannot fall through to a second shell command.
    require_static_decoder(boot_log)
    require_registration(trace_log)
    # The sole controller has already visually placed the cursor on Launch.
    return run(['python3', str(ROOT / 'control.py'), 'pad', 'press',
                'cross', '--duration', '0.25'], check=True)


def main():
    boot = (ROOT / 'client/client/rpcs3/RPCS3.log').read_text(errors='replace')
    trace = Path('/mnt/nas/srv/tmp/d1-visual-semantics-20261026/environment/spawn-selection017/evidence/client/static-selection-trace.log').read_text()
    guarded_launch(boot, trace)


if __name__ == '__main__':
    main()
