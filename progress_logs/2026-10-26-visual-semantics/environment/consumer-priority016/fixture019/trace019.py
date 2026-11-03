"""Reuse qualified017 RSP observer without its high-volume polling sites."""
import importlib.util
from pathlib import Path

spec = importlib.util.spec_from_file_location(
    'selection017', Path(__file__).with_name('trace-selection017.py'))
selection = importlib.util.module_from_spec(spec)
spec.loader.exec_module(selection)

selection.PCS = (0x003a9ad0, 0x003a9c00, 0x003a9c34, 0x003a9c4c, 0x003a9c54,
                 0x00c0f804, 0x00c0d400, 0x00c0d4ac,
                 0x003a8740, 0x003a8764, 0x003a8768)


def arguments():
    args = ['spawn-selection017', '--trace-only', '--trace-no-default-memory',
            '--trace-dump-on-sigusr1', '--wait-timeout', '150', '--timeout-ok',
            '--resume-target-on-exit']
    for pc in selection.PCS:
        for root in selection.ROOTS:
            args.extend(['--trace-memory-abs', f'{pc:#x}:{root:#x}:4'])
    for pc in selection.PCS[:5]:
        args.extend(['--trace-memory-rule', f'{pc:#x}:r19:0:0x10'])
        args.extend(['--trace-memory-rule', f'{pc:#x}:r25:0x5d0:4'])
    args.extend(['--trace-memory-rule', '0x3a9ad0:r4:0:0x50'])
    for pc in selection.PCS[1:5]:
        args.extend(['--trace-memory-rule', f'{pc:#x}:r1:0x1c8:0x18'])
    args.extend(['--trace-memory-rule', '0x3a9c4c:r3:0x580:4'])
    for rule in ('0xc0f804:r30:0:0x20', '0xc0f804:r30:0x108:0x10',
                 '0xc0f804:r30:0x5cc:0x18'):
        args.extend(['--trace-memory-rule', rule])
    for pc in (0xc0d400, 0xc0d4ac):
        args.extend(['--trace-memory-rule', f'{pc:#x}:r31:0:0x24'])
        args.extend(['--trace-memory-rule', f'{pc:#x}:r1:0x78:4'])
    args.extend(['--trace-memory-rule', '0x3a8740:r3:0:0x50'])
    args.extend(['--trace-memory-rule', '0x3a8740:r4:0:4'])
    for pc in (0x3a8764, 0x3a8768):
        args.extend(['--trace-memory-rule', f'{pc:#x}:r3:0x580:4'])
    return args


if __name__ == '__main__':
    selection.trace_arguments = arguments
    selection.main()
