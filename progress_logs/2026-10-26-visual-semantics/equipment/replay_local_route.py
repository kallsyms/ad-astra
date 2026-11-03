#!/usr/bin/env python3
"""Run the unchanged route guards on their own host through local Docker."""

import os
import socket
import subprocess
import sys


TOOLS = "/home/nickgregory/d1-visual-semantics-20261026/shared/tools"
CONTAINER = "d1-visual-semantics-equipment-20261026-client"
if socket.gethostname().split(".")[0] != "a7950x":
    raise SystemExit("this adapter belongs only to the owned a7950x trial")
sys.path.insert(0, TOOLS)

import rpcs3_mission_route as route
from rpcs3_visual_drive import Remote


class LocalDockerRemote(Remote):
    def command(self, argv, **kwargs):
        if self.host != "a7950x" or self.container != CONTAINER:
            raise RuntimeError("owned host and container required")
        forward_stdin = kwargs.get("input") is not None or kwargs.get("stdin") is not None
        args = ["docker", "exec", *(["-i"] if forward_stdin else []),
                "-e", f"DISPLAY={self.display}", self.container, *argv]
        return subprocess.run(args, check=True, timeout=kwargs.pop("timeout", 45), **kwargs)


def local_ocr(remote, path):
    if remote.host != "a7950x" or remote.container != CONTAINER:
        raise RuntimeError("owned OCR context required")
    result = subprocess.run(["tesseract", "stdin", "stdout", "--psm", "11"],
                            input=path.read_bytes(), capture_output=True, check=True, timeout=25)
    return result.stdout.decode(errors="replace")


route.Remote = LocalDockerRemote
route.ocr = local_ocr
raise SystemExit(route.main())
