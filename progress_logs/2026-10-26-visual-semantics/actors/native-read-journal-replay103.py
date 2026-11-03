"""Replay captured decoder substages; this does not qualify a whole live sample."""

import argparse
import importlib.util
import json
from pathlib import Path


HERE = Path(__file__).resolve().parent
LANES = HERE.parent


def load(name, path):
    spec = importlib.util.spec_from_file_location(name, path)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


def run(taniks, source):
    tests = load("existing_taniks_memory103", LANES / "environment/taniks-expression039/test_read_taniks_ui041.py")
    reader = load("taniks050_replay103", LANES / "environment/taniks-expression039/read_taniks_ui050.py")
    source_reader = load("source923_replay103", LANES / "presentation/P39-source-readiness923.py")
    widths = {"read8": 1, "read16": 2, "read32": 4, "read64": 8}

    class CapturedMemory(tests.Memory):
        """Reuse the existing byte image, refusing absent or conflicting bytes."""

        def __init__(self, reads):
            super().__init__()
            self.conflicts = set()
            self.used = set()
            for operation, address, value in reads:
                raw = value.to_bytes(widths[operation], "big")
                for offset, byte in enumerate(raw):
                    location = address + offset
                    if location in self.data and self.data[location] != byte:
                        self.conflicts.add(location)
                    self.data[location] = byte

        def read(self, operation, address):
            locations = set(range(address, address + widths[operation]))
            if not locations.issubset(self.data) or locations & self.conflicts:
                raise ValueError("missing or conflicting captured native bytes")
            self.used.add((operation, address))
            return super().read(operation, address)

    diagnostic = taniks["diagnostic"]
    assert not taniks["qualified"] and diagnostic["stage"] == "full_binding_recheck"
    memory = CapturedMemory(diagnostic["reads"])
    linked = tests.LINKED.Reader(memory)
    target = diagnostic["target"]
    expression = reader.expression_binding(linked, target["entity"], target["owner"])
    request = reader.request_binding(linked, target["entity"], target["owner"], expression)
    assert expression == diagnostic["expression"]
    assert request == diagnostic["request"]
    taniks_used = len(memory.used)
    node_class = memory.read("read32", request["node"] + 20)

    # The captured authored GUID and runtime class occupy different namespaces.
    registry = 0x018993C8
    original = memory.read("read32", registry)
    memory.put(registry, memory.read("read32", 0x01179D38))
    try:
        reader.expression_binding(tests.LINKED.Reader(memory), target["entity"], target["owner"])
    except ValueError as error:
        assert "runtime class registration" in str(error)
    else:
        raise AssertionError("authored GUID accepted as runtime class")
    memory.put(registry, original)
    handle_address = expression["address"] + 0x14
    captured_handle = memory.read("read32", handle_address)
    memory.put(handle_address, 0)
    try:
        reader.expression_binding(tests.LINKED.Reader(memory), target["entity"], target["owner"])
    except ValueError as error:
        assert "self-handle" in str(error)
    else:
        raise AssertionError("absent self-handle accepted")
    memory.put(handle_address, captured_handle)

    assert source["qualified"] and source["stage"] == "complete"
    source_memory = CapturedMemory([
        ("read32", int(address), value)
        for address, value in source["retained_words"].items()
    ])
    source_read = tests.HUD.Read(source_memory)
    selected = source_reader.source_pair(source_read, tests.HUD, source["context"]["registry"], 104, True)
    transform = source_reader.transform(source_read, tests.HUD, selected["receiver"])
    assert selected == source["source104"] and transform == source["transform104"]
    assert selected["receiver"] > 0x68000000
    try:
        reader.runtime_pointer(selected["receiver"], 4)
    except ValueError:
        pass
    else:
        raise AssertionError("installed Source104 unexpectedly fits runtime arena")
    for image in (memory, source_memory):
        try:
            image.read("read32", 0)
        except ValueError:
            pass
        else:
            raise AssertionError("missing captured bytes were zero-filled")
    conflicting = CapturedMemory([("read32", 4, 1), ("read32", 4, 2)])
    try:
        conflicting.read("read32", 4)
    except ValueError:
        pass
    else:
        raise AssertionError("conflicting captured bytes accepted")
    return dict(
        passed=True, taniks_recorded_reads=len(diagnostic["reads"]),
        taniks_substage_reads=taniks_used, source_retained_words=len(source["retained_words"]),
        source_substage_reads=len(source_memory.used),
        actual_request_node_class=f"{node_class:08x}",
        checks=["actual expression/request joins", "GUID/class separation", "absent self-handle refuses", "actual installed Source104 resolution/transform", "resource/runtime domain separation", "missing/conflicting bytes refuse"],
        scope="Decoder substages only. No current_target, ordered rereads, full lifetime, created-emitter, submission, audio or field grade.",
    )


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--taniks-json", type=Path, required=True)
    parser.add_argument("--source-json", type=Path, required=True)
    args = parser.parse_args()
    print(json.dumps(run(json.loads(args.taniks_json.read_text()), json.loads(args.source_json.read_text())), indent=2))


if __name__ == "__main__":
    main()
