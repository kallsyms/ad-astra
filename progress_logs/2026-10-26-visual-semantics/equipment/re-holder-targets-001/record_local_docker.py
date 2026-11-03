#!/usr/bin/env python3
"""Use the standard recorder through the owned host's Docker transport."""
import subprocess
import sys

sys.path.insert(0, "/home/nickgregory/d1-visual-semantics-20261026/shared/tools")
import rpcs3_recording as recording
from rpcs3_visual_drive import Remote


class LocalDockerRemote(Remote):
    def command(self, argv, **kwargs):
        forward = kwargs.get("input") is not None or kwargs.get("stdin") is not None
        command = ["docker", "exec", *(["-i"] if forward else []),
                   "-e", f"DISPLAY={self.display}",
                   "-e", "RPCS3_RUNTIME_LOG=/run/client/rpcs3/RPCS3.log",
                   "-e", "XDG_CONFIG_HOME=/run/client", self.container, *argv]
        return subprocess.run(command, check=True, timeout=kwargs.pop("timeout", 45), **kwargs)


recording.Remote = LocalDockerRemote
recording.main()
