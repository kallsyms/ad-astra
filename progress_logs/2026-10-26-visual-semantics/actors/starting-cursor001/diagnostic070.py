"""Preserve computed read-only state from an exact pre-publication refusal."""
import json
from pathlib import Path
import sys
import read_cursor001 as reader

sys.argv = [reader.__file__, 'prepare', '--pid', '67', '--start-ticks', '509889199',
            '--guardian', '905674752', '--binding', '/run/evidence/client001/unused-binding070.json',
            '--output', '/run/evidence/client001/unused-prepare070.json']
try:
    reader.main()
except RuntimeError as error:
    tb = error.__traceback__
    state = None
    while tb:
        if tb.tb_frame.f_code is reader.main.__code__:
            state = tb.tb_frame.f_locals.get('result')
        tb = tb.tb_next
    target = Path('/run/evidence/client001/prepare-refusal070.json')
    with target.open('x') as output:
        json.dump({'status': 'refused_read_only', 'error': str(error), 'computed_state': state}, output, indent=2)
    print(target.read_text())
