#!/usr/bin/env python3
"""Compare measured color and stencil populations with PS3-validated results."""
import argparse
import json
import re
from pathlib import Path

parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument("log", type=Path)
args = parser.parse_args()
text = args.log.read_text()
assert "RSX_STENCIL_REPRO version=7" in text and "\nEND\n" in text, "Incomplete or wrong-version test"
failures = []
for case in range(6):
    killed = case in (1, 4)
    color = case >= 3
    expected_first_green = 8192 if color and not killed else 0
    expected_final_green = 0 if killed else 8192
    for stage, expected in (("FIRST", expected_first_green), ("RESULT", expected_final_green)):
        match = re.search(rf"^{stage} case={case} green=(\d+) red=(\d+)", text, re.M)
        assert match, f"Missing {stage} case {case}"
        observed = tuple(map(int, match.groups()))
        if observed != (expected, 8192 - expected):
            failures.append({"case": case, "stage": stage, "green": observed[0], "red": observed[1], "expected_green": expected})
print(json.dumps({"passed": not failures, "failures": failures}, indent=2))
raise SystemExit(bool(failures))
