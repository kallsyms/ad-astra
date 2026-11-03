#!/usr/bin/env python3
"""Private environment adapter; all control remains in the standard tool."""
import os
import sys

os.environ["XDG_CONFIG_HOME"] = "/run/client"
os.environ["RPCS3_RUNTIME_LOG"] = "/run/client/rpcs3/RPCS3.log"
os.execv(sys.executable, [sys.executable, "/run/tools/rpcs3ctl.py", *sys.argv[1:]])
