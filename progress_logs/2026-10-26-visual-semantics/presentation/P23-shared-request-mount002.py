#!/usr/bin/env python3
"""Add the fixed shared request directory before this owned client ever starts."""
import copy
import importlib.util
import json
from pathlib import Path
import subprocess
import time

root = Path("/home/nickgregory/d1-visual-semantics-20261026/presentation/object-timer-parent001")
spec = importlib.util.spec_from_file_location("owned_stage", root / "stage-runtime001.py")
stage = importlib.util.module_from_spec(spec)
spec.loader.exec_module(stage)
old_id = "2f744ccf49d164580eb0177a784ad2349870939fbf5d396c2b55387e8fccf2dc"
old = stage.inspect(old_id)
assert old["State"]["Status"] == "created" and old["State"]["Pid"] == 0
config, host = copy.deepcopy(old["Config"]), copy.deepcopy(old["HostConfig"])
assert not any(mount["Target"] == "/run/server" for mount in host["Mounts"])
host["Mounts"].append(dict(Type="bind", Source=str(root / "server"), Target="/run/server"))
config.update(HostConfig=host, NetworkingConfig={"EndpointsConfig": {
    stage.NETWORK: {"IPAMConfig": {"IPv4Address": "172.30.253.20"}}}})
subprocess.run(["docker", "rm", old_id], check=True, stdout=subprocess.DEVNULL)
identifier = stage.create("d1-presentation-timer-parent001-client", config)
actual = stage.inspect(identifier)
assert actual["State"]["Status"] == "created" and actual["State"]["Pid"] == 0
receipt = dict(id="P23-shared-request-mount002", time_unix=time.time(), old_created_client=old_id,
               client_id=identifier, source=str(root / "server"), target="/run/server",
               native_started=False, server_unchanged=True, other_clients_untouched=True)
(root / "runtime-staging002.json").write_text(json.dumps(receipt, indent=2) + "\n")
print(json.dumps(receipt))
