#!/usr/bin/env python3
"""Journal standard RPCS3 controls for this one owned253 client."""

import json
from pathlib import Path
import subprocess
import sys
import time


ENV = {"DISPLAY": ":99", "XDG_CONFIG_HOME": "/run/client", "RPCS3_RUNTIME_LOG": "/run/client/rpcs3/RPCS3.log",
       "QT_QPA_PLATFORM_PLUGIN_PATH": "/usr/plugins/platforms", "PYTHONPATH": "/run/tools:/run/local-tools"}
EVIDENCE = Path("/mnt/nas/srv/tmp/d1-visual-semantics-20261026/presentation/results-team001/runtime001")
command = ["docker", "exec"]
for key, value in ENV.items():
    command.extend(["-e", key + "=" + value])
command.extend(["d1-presentation-results-team001-client", "python3", "/run/tools/rpcs3ctl.py", *sys.argv[1:]])
started = time.time()
result = subprocess.run(command, capture_output=True, text=True)
record = {"kind": "standard_rpcs3_control", "started_unix": started, "finished_unix": time.time(),
          "arguments": sys.argv[1:], "returncode": result.returncode, "stdout": result.stdout, "stderr": result.stderr}
with (EVIDENCE / "control/controller-actions001.jsonl").open("a") as stream:
    stream.write(json.dumps(record) + "\n")
print(result.stdout, end="")
print(result.stderr, end="", file=sys.stderr)
raise SystemExit(result.returncode)
