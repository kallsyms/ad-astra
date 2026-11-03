#!/usr/bin/env python3
"""Use the handed native's exact PINE runtime directory for standard controls."""
import os
import runpy
import sys

os.environ['XDG_RUNTIME_DIR'] = '/tmp/runtime-root'
sys.path.insert(0, '/run/tools')
sys.argv[0] = '/run/tools/rpcs3ctl.py'
runpy.run_path(sys.argv[0], run_name='__main__')
