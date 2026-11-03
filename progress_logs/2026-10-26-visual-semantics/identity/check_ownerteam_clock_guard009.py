#!/usr/bin/env python3
"""Execute only the entry's generated read-only guard with late mutations."""
import ast
import contextlib
import hashlib
import io
import json
from pathlib import Path
import struct
import sys
from types import ModuleType, SimpleNamespace
from unittest.mock import patch


def generated_guard(path):
    tree = ast.parse(path.read_text())
    function = next(node for node in tree.body
                    if isinstance(node, ast.FunctionDef) and node.name == "execute")
    assignment = next(node for node in function.body
                      if isinstance(node, ast.Assign)
                      and any(isinstance(target, ast.Name) and target.id == "guard"
                              for target in node.targets))
    expression = ast.Expression(assignment.value)
    return eval(compile(expression, str(path), "eval"), {
        "DOCKER": [], "args": SimpleNamespace(pid=11, start_ticks=22)})[-1]


def exercise(source, mutation):
    state = dict(current=8, owner=0x12340001, uuid="qualified-uuid")
    module = ModuleType("read_moon_capture")
    module.UUID = "qualified-uuid"
    module.process_identity = lambda: (11, 22)
    module.verify_peer = lambda port, pid: None

    def player_snapshot(client, expected_owner=None):
        if expected_owner is not None and state["owner"] != expected_owner:
            raise RuntimeError("player lifetime changed")
        return {"address": 0x20000}, state["owner"]

    class Client:
        def __init__(self, port):
            assert port == 28012

        def query_string(self, name):
            assert name == "uuid"
            return state["uuid"]

        def read(self, kind, address):
            assert kind == "read32"
            return {0x01ABC8AC: 0x30000, 0x30090: state["current"],
                    0x01AB6710: 0x40000}[address]

        def read_many(self, requests):
            assert requests == [("read32", 0x40000 + offset)
                                for offset in (4, 8, 12)]
            if mutation == "late-current":
                state["current"] = 9
            elif mutation == "late-owner":
                state["owner"] += 1
            elif mutation == "late-uuid":
                state["uuid"] = "replacement-uuid"
            scale = struct.unpack(">I", struct.pack(">f", 1 / 30))[0]
            return [30, scale, 1200]

    module.PineClient = Client
    module.player_snapshot = player_snapshot
    output = io.StringIO()
    error = None
    with patch.dict(sys.modules, {"read_moon_capture": module}):
        with contextlib.redirect_stdout(output):
            try:
                exec(source, {})
            except (AssertionError, RuntimeError) as rejected:
                error = type(rejected).__name__ + ": " + str(rejected)
    lines = [json.loads(line) for line in output.getvalue().splitlines() if line]
    return dict(case=mutation, accepted=error is None, refusal=error,
                raw_clock_retained=any("native_clock" in line for line in lines))


if __name__ == "__main__":
    path = Path(sys.argv[1])
    source = generated_guard(path)
    cases = [exercise(source, case) for case in (
        "unchanged", "late-current", "late-owner", "late-uuid")]
    print(json.dumps(dict(
        source=str(path), sha256=hashlib.sha256(path.read_bytes()).hexdigest(),
        cases=cases,
        limit="Mocked generated guard only; no subprocess, PINE or native access."
    ), indent=2))
