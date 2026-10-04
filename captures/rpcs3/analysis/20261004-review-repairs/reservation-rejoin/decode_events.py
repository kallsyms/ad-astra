#!/usr/bin/env python3
"""Decode nonsecret reservation chronology through a temporary Go overlay."""
import argparse
import json
import os
from pathlib import Path
import subprocess
import tempfile

parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument('input', type=Path)
parser.add_argument('--output', type=Path, required=True)
args = parser.parse_args()
here = Path(__file__).resolve().parent
root = next(p for p in here.parents if (p / 'go.mod').exists())
if args.input.resolve() == args.output.resolve():
    parser.error('output must differ from input')
with tempfile.TemporaryDirectory(prefix='d1-reservation-events-') as temporary:
    overlay = Path(temporary) / 'overlay.json'
    overlay.write_text(json.dumps({'Replace': {str(root / 'v2/internal/bap/offline_reservation_events_test.go'): str(here / 'reservation_events.go.txt')}}))
    env = dict(os.environ, RESERVATION_INPUT=str(args.input.resolve()), RESERVATION_OUTPUT=str(args.output.resolve()))
    subprocess.run(['go', 'test', '-overlay', str(overlay), './v2/internal/bap', '-run', '^TestOfflineReservationEvents$', '-count=1'], cwd=root, env=env, check=True)
