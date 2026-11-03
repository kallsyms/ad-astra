#!/usr/bin/env python3
"""Bounded original X11 recording for the owned entry comparison."""
import json
from pathlib import Path
import subprocess
import time

root = Path("/run/evidence/attempt002")
output = root / "client/EntryTeam002-original.mp4"
log = root / "client/EntryTeam002-original.ffmpeg.log"
receipt = root / "preflight/recording-start001.json"
assert not output.exists() and not log.exists() and not receipt.exists()
arguments = ["ffmpeg", "-hide_banner", "-nostdin", "-f", "x11grab",
             "-framerate", "15", "-video_size", "1280x720", "-i", ":99.0",
             "-t", "180", "-c:v", "libx264", "-threads", "2",
             "-preset", "ultrafast", "-crf", "23", "-pix_fmt", "yuv420p",
             "-an", str(output)]
started = time.time()
with log.open("x") as stream:
    process = subprocess.Popen(arguments, stdin=subprocess.DEVNULL, stdout=stream,
                               stderr=subprocess.STDOUT, start_new_session=True)
record = {"pid": process.pid, "started_unix": started, "args": arguments,
          "bounded_seconds": 180, "output": str(output), "log": str(log)}
with receipt.open("x") as stream:
    stream.write(json.dumps(record, indent=2) + "\n")
print(json.dumps(record))
