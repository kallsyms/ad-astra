#!/usr/bin/env python3
"""Run the same RPCN ticket helper distributed by the account website."""
from pathlib import Path
import runpy

if __name__ == '__main__':
    script = Path(__file__).resolve().parents[1] / 'v2/internal/accountservice/downloads/rpcn_link_ticket.py'
    runpy.run_path(str(script), run_name='__main__')
