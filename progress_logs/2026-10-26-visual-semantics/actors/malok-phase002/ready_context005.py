"""Run the frozen native reader with the freshly assisted player identity."""
import json
from pathlib import Path
import sys

from rpcs3_assist_probe import process_identity
import native_reader001


def main():
    output = Path('/run/evidence/client001')
    original = json.loads((output / 'assist004-scale.json').read_text())
    pid, start_ticks = process_identity()
    if original['status'] != 'applied' or original['pid'] != pid:
        raise RuntimeError('fresh same-native assistance receipt required')
    sys.argv = ['native_reader001.py', 'prepare', '--pid', str(pid),
                '--start-ticks', str(start_ticks), '--guardian', str(original['owner']),
                '--binding', str(output / 'binding005.json'),
                '--output', str(output / 'native005.json')]
    native_reader001.main()


if __name__ == '__main__':
    main()
