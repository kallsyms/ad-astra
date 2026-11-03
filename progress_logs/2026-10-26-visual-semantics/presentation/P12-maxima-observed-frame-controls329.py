"""Reuse the exact native fixture, then run the complete read-only frame CLI."""

from pathlib import Path
import runpy
import sys


frame, controls = sys.argv[1:3]
sys.argv = [controls] + sys.argv[3:]
fixture = Path(controls).read_text()
marker = '\nsys.argv = [str(control.writer), "--reader",'
if fixture.count(marker) != 1:
    raise ValueError("frame controls require the frozen full-main fixture shape")
exec(compile(fixture.split(marker, 1)[0], controls, "exec"), globals())

# These modes inject a change during the ordered tuple read. No writer executes.
if mode.startswith("post-"):
    FakePine.did_write = True


def forbid_write(self, requests):
    raise AssertionError("read-only frame helper attempted a native write")


FakePine.write_many = forbid_write
if receipt is None:
    raise ValueError("frame control requires a successful prior phase")
sys.argv = [frame, "--writer", str(control.writer), "--reader", str(control.reader),
            "--receipt", str(receipt), "--output", str(control.output)]
runpy.run_path(frame, run_name="__main__")
