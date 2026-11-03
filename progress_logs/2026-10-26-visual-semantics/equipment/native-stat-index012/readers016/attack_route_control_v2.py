"""Bind standard RPCS3 controls to this owned profile and actual runtime log."""
import os
import runpy
import sys

sys.path.insert(0, "/run/tools")

os.environ["XDG_CONFIG_HOME"] = "/run/client"
os.environ["RPCS3_RUNTIME_LOG"] = "/run/client/rpcs3/RPCS3.log"
runpy.run_path("/run/tools/rpcs3ctl.py", run_name="__main__")
