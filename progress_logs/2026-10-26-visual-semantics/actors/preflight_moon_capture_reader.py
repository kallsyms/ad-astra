#!/usr/bin/env python3
"""Exercise the complete bounded capture read with synthetic read-only memory."""
import copy
import hashlib
import importlib.util
import io
import json
from pathlib import Path
import sys
import tempfile
import types
import contextlib


def install_stubs():
    exports = {
        "rpcs3_assist_probe": ["player_snapshot", "process_identity", "resolve_component"],
        "rpcs3_interaction_target": ["read_target"],
        "rpcs3_memory": ["pose_snapshot"],
        "rpcs3_transition_state": ["verify_peer"],
        "rpcs3ctl": ["PineClient"],
        "rpcs3_sensor_catalog": ["catalog"],
        "rpcs3_vitality_assist": ["discover_owned_component"],
    }
    for name, attributes in exports.items():
        module = types.ModuleType(name)
        for attribute in attributes:
            setattr(module, attribute, lambda *args, **kwargs: None)
        sys.modules[name] = module
    sys.modules["rpcs3_interaction_target"].UUID = "offline-reader-fixture"


class Memory:
    def __init__(self):
        self.data = {}
        self.reads = 0

    def put(self, address, value, size=4):
        for index, byte in enumerate(value.to_bytes(size, "big")):
            self.data[address + index] = byte

    def read(self, operation, address):
        self.reads += 1
        size = int(operation[4:]) // 8
        return int.from_bytes(bytes(self.data.get(address + index, 0) for index in range(size)), "big")

    def read_many(self, operations):
        return [self.read(operation, address) for operation, address in operations]


def fixture(reader, held=False, revision=3, elapsed_seconds=2):
    memory = Memory()
    component, resource, sensor, clock = 0x61000000, 0x62000000, 0x63000000, 0x64000000
    handle, owner = 0x19FACB82, 0x6AFB8002
    entry = dict(key="25211add", variant=4, index=41, activity=1,
                 auth_schema="808007d9", sense_schema="80800387", initial_pending=False,
                 update_pending=False, resource_address=resource, sensor_address=sensor)
    for offset, value in zip((0, 4, 8, 0x14, 0x1C), (0x80AA856A, 0x200, 0x808028FB, handle, owner)):
        memory.put(component + offset, value)
    memory.put(resource, 0x80D5E3BC)
    memory.put(resource + 8, 0x808007DD)
    memory.put(resource + 0x104, 0x100300)
    memory.put(resource + 0x110, 1)
    memory.put(resource + 0x114, 1, 1)
    memory.put(component + 0x24, 1)
    memory.put(component + 0x4C, 1)
    memory.put(component + 0x28, 108000 if held else 108000 - elapsed_seconds * 30 * 20)
    memory.put(component + 0x2C, 0 if held else 5, 1)
    memory.put(component + 0x20, 254, 1)
    memory.put(component + 0x21, 255 if held else 0, 1)
    memory.put(component + 0x31, int(held), 1)
    memory.put(component + 0x38, revision)
    memory.put(component + 0x3C, 1)
    memory.put(component + 0x40, 0x25211ADD)
    memory.put(component + 0x44, 33, 1)
    memory.put(component + 0x46, 222, 2)
    memory.put(0x01896D50, 0x100000)
    memory.put(0x100000, 0x200000)
    bank = 0x554
    row = 0x200000 + bank * 64
    data, stride, asset = 0x70000000, 0x1000, 0x70000000
    memory.put(row + 0x10, data)
    memory.put(row + 0x30, stride)
    memory.put(row + 0x34, 0xFFFFFFFF)
    slot = data + (0x80AA856A & 0x1FFF) * stride
    memory.put(slot + 8, slot - asset)
    memory.put(asset + 0x240, 0x43340000)
    for index, value in enumerate([5, 6, 7, 7, 7, 7, 0]):
        memory.put(asset + 0x244 + index, value, 1)
    for index, value in enumerate([0, 0x3DCCCCCD, 0x3E800000, 0x3F000000, 0x3F400000,
                                   0x3F800000, 0x3FA00000, 0x3FC00000, 0x3FE00000, 0x40000000]):
        memory.put(0x012E58C8 + 4 * index, value)
    memory.put(0x01AB6710, clock)
    memory.put(clock + 4, 30)
    target = dict(entity_handle=f"{owner:08x}", sensed_generation=1, sensed_has_live_entity=True)
    reader.read_target = lambda client, source, expected: copy.deepcopy(target)
    reader.resolve_component = lambda client, resource_handle: component
    return memory, entry, handle, owner, component, asset, clock, target


def main():
    install_stubs()
    here = Path(__file__).resolve().parent
    source = here / "read_moon_capture.py"
    spec = importlib.util.spec_from_file_location("moon_capture_reader", source)
    reader = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(reader)
    cases = []
    for held, revision, elapsed in [(False, 3, 2), (False, 4, 6), (True, 5, 0), (False, 6, 8)]:
        memory, entry, handle, owner, *_ = fixture(reader, held, revision, elapsed)
        result = reader.read_capture(memory, entry, handle, owner, 1, 108000, revision, held)
        assert result["native"]["elapsed_seconds"] == elapsed
        assert result["source_asset_bank"]["bank"] == 0x554
        cases.append(dict(kind="positive", held=held, revision=revision, elapsed=elapsed, reads=memory.reads))
    changes = {
        "wrong_controller": lambda m, e, c, a, k, t: e.update(index=42),
        "pending": lambda m, e, c, a, k, t: m.put(e["sensor_address"] + 0x42, 1, 1),
        "target_owner": lambda m, e, c, a, k, t: t.update(entity_handle="6afb8003"),
        "target_generation": lambda m, e, c, a, k, t: t.update(sensed_generation=2),
        "class": lambda m, e, c, a, k, t: m.put(c, 0x80AA856B),
        "full_owner": lambda m, e, c, a, k, t: m.put(c + 0x1C, 0x6AFB8003),
        "authority_generation": lambda m, e, c, a, k, t: m.put(e["resource_address"] + 0x110, 2),
        "duration": lambda m, e, c, a, k, t: m.put(a + 0x240, 0x43350000),
        "authored_rate": lambda m, e, c, a, k, t: m.put(a + 0x244, 6, 1),
        "native_rate": lambda m, e, c, a, k, t: m.put(c + 0x2C, 6, 1),
        "clock_conversion": lambda m, e, c, a, k, t: m.put(k + 4, 60),
        "raw_contact": lambda m, e, c, a, k, t: m.put(c + 0x4C, 0),
        "effective_contact": lambda m, e, c, a, k, t: m.put(c + 0x24, 3),
        "contested": lambda m, e, c, a, k, t: m.put(c + 0x30, 1, 1),
        "elapsed_bound": lambda m, e, c, a, k, t: m.put(c + 0x28, 108000 - 18 * 30 * 20),
        "wrong_reset": lambda m, e, c, a, k, t: m.put(c + 0x38, 4),
        "wrong_latch": lambda m, e, c, a, k, t: m.put(c + 0x31, 1, 1),
        "wrong_filter": lambda m, e, c, a, k, t: m.put(c + 0x46, 223, 2),
    }
    for name, change in changes.items():
        memory, entry, handle, owner, component, asset, clock, target = fixture(reader)
        change(memory, entry, component, asset, clock, target)
        try:
            reader.read_capture(memory, entry, handle, owner, 1, 108000, 3, False)
        except RuntimeError as error:
            cases.append(dict(kind="refusal", name=name, error=str(error)))
        else:
            raise AssertionError("reader accepted " + name)
    # Execute the actual pre-Ghost collector glue and its exclusive outputs.
    # Discovery/PID/PINE are read-only stubs; the complete typed read still
    # runs against the independent memory fixture above.
    memory, entry, handle, owner, component, *_ = fixture(reader, True, 2, 0)
    memory.put(0x01ABC8AC, 0x65000000)
    memory.put(0x65000090, 8)
    memory.query_string = lambda key: reader.UUID
    reader.PineClient = lambda port: memory
    reader.process_identity = lambda: (123, 456)
    reader.verify_peer = lambda port, pid: None
    player = dict(position=[1, 2, 3], angles=[0, 0], quaternion=[0, 0, 0, 1])
    reader.player_snapshot = lambda client, guardian=None: (copy.deepcopy(player), 0x77FB800A)
    sys.modules["read_moon_capture"] = reader
    sys.modules["rpcs3_sensor_catalog"].catalog = lambda client: dict(sensors=[entry])
    sys.modules["rpcs3_vitality_assist"].discover_owned_component = lambda client, entity, definition, schema: (123, component)
    spec = importlib.util.spec_from_file_location("qualify_capture_fixture", here / "qualify_moon_capture.py")
    collector = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(collector)
    with tempfile.TemporaryDirectory(prefix="d1-capture-collector-offline-") as temporary:
        output = Path(temporary) / "held"
        arguments = sys.argv
        try:
            sys.argv = ["qualify_moon_capture.py", "--output-dir", str(output)]
            with contextlib.redirect_stdout(io.StringIO()):
                collector.main()
        finally:
            sys.argv = arguments
        qualification = json.loads((output / "qualification.json").read_text())
        held = json.loads((output / "held-native.json").read_text())
        assert qualification["defense_reset_revision"] == 3 and qualification["occurrence"] == 1
        assert held["native"]["remaining_fixed"] == held["native"]["configured_fixed"] == 108000
        cases.append(dict(kind="collector_success", outputs=sorted(path.name for path in output.iterdir()),
                          occurrence=1, next_defense_reset_revision=3, configured_fixed=108000))
    result = dict(reader_sha256=hashlib.sha256(source.read_bytes()).hexdigest(),
                  preflight_sha256=hashlib.sha256(Path(__file__).read_bytes()).hexdigest(), cases=cases,
                  collector_sha256=hashlib.sha256((here / "qualify_moon_capture.py").read_bytes()).hexdigest(),
                  checks="Four complete success paths and eighteen changed-source/identity/contact/rate/time/latch refusals. Native helpers are read-only stubs; signed asset arithmetic runs against synthetic bytes.",
                  limit="Offline code sensitivity only; no current native or visual result, PID/PINE wrapper or full host batch qualification.")
    print(json.dumps(result, indent=2))


if __name__ == "__main__":
    main()
