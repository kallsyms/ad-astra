#!/usr/bin/env python3
"""Standard rpcs3ctl entry with the complete owned runtime environment."""
import runpy
import sys
from runtime019 import TOOLS, apply

apply()
sys.path.insert(0, str(TOOLS))
runpy.run_path(str(TOOLS / 'rpcs3ctl.py'), run_name='__main__')
