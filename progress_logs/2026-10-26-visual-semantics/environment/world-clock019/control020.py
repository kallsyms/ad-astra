#!/usr/bin/env python3
"""Standard rpcs3ctl with all environment values for fresh234."""
import runpy
import sys
from runtime020 import TOOLS, apply

apply()
sys.path.insert(0, str(TOOLS))
runpy.run_path(str(TOOLS / 'rpcs3ctl.py'), run_name='__main__')
