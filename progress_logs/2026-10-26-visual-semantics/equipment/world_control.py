#!/usr/bin/env python3
"""Owned profile/log binding for the unchanged guarded RPCS3 control tool."""

import os
import runpy
import sys


os.environ["XDG_CONFIG_HOME"] = "/run/client"
os.environ["RPCS3_RUNTIME_LOG"] = "/run/client/rpcs3/RPCS3.log"
sys.path.insert(0, "/run/tools")
runpy.run_path("/run/tools/rpcs3ctl.py", run_name="__main__")
