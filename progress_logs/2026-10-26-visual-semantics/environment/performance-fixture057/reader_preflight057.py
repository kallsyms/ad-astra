"""Exercise the exact child-status reader and reject unsupported memory layouts."""

import ast
import copy
import importlib.util
from pathlib import Path
import sys

PATH = Path(__file__).with_name("read_performance057.py")
spec = importlib.util.spec_from_file_location("read_performance057", PATH)
reader = importlib.util.module_from_spec(spec)
spec.loader.exec_module(reader)


class Memory:
    def __init__(self):
        self.words = {}
        self.bytes = {}

    def read(self, operation, address):
        assert operation in ("read32", "read8"), "memory mutation attempted"
        return (self.words if operation == "read32" else self.bytes).get(address, 0)

    def read_many(self, requests):
        return [self.read(*request) for request in requests]


def check_resolution_diagnostics():
    sys.path.insert(0, str(PATH.resolve().parents[4] / "tools"))
    from rpcs3_assist_probe import resolve_component

    handle = 0x53FAC472  # Actual013's retained full child handle.
    root, tables, data, stride = 0x60001000, 0x60002000, 0x61000000, 64
    table = tables + ((handle >> 13) & 0x3ff) * 64
    slot = data + (handle & 0x1fff) * stride
    component = 0x61010000
    memory = Memory()
    memory.words.update({0x01896D50: root, root: tables, table + 0x10: data,
                         table + 0x30: stride, table + 0x34: 0xffffffff,
                         slot + 8: slot - component, component + 0x14: handle})
    assert reader.resolve_child_component(memory, handle, resolve_component) == component
    for wanted, range_ok, alignment_ok in [(component + 1, True, False),
                                          (0x5FFF0000, False, True)]:
        memory.words[slot + 8] = (slot - wanted) & 0xffffffff
        try:
            reader.resolve_child_component(memory, handle, resolve_component)
        except reader.ComponentResolutionRefusal as error:
            diagnostic = error.diagnostic
            assert str(error) == "component outside observed arena"
            assert diagnostic["computed_component"] == wanted
            assert diagnostic["within_observed_arena"] is range_ok
            assert diagnostic["aligned_16"] is alignment_ok
            assert diagnostic["slot_back_offset_address"] == slot + 8
            # A failed pointer is retained, never used for an extra header read.
            assert diagnostic["calls"][-1] == dict(
                requests=[dict(operation="read32", address=slot + 8)],
                status="completed", values=[memory.words[slot + 8]])
        else:
            raise AssertionError("invalid component pointer became an accepted observation")
    memory.words[slot + 8] = slot - component
    memory.words[component + 0x14] = handle + 1
    try:
        reader.resolve_child_component(memory, handle, resolve_component)
    except reader.ComponentResolutionRefusal as error:
        assert str(error) == "component resource generation changed"
        assert error.diagnostic["calls"][-1]["values"] == [handle + 1]
    else:
        raise AssertionError("changed resource generation became an accepted observation")


def main():
    check_resolution_diagnostics()
    component, relative = 0x61000000, 0x100
    memory = Memory()
    memory.words[component + 0x24] = 24
    memory.words[component + 0x28] = relative
    task = component + relative + 18 * 40
    memory.words.update({task + 0x38 + 4 * i: value for i, value in enumerate(reader.TASK18_HEADER)})
    memory.words[task + 0x48] = 2
    memory.words[task + 0x4C] = 0x9A5F60C9
    memory.words[task + 0x50] = 0x12345678
    assert not reader.child_status(memory, component, 0x9A5F60C9)["would_match_concrete_child"]
    memory.bytes[task + 0x5C] = 1
    matched = reader.child_status(memory, component, 0x9A5F60C9)
    assert matched["would_match_concrete_child"] and matched["active_entries"] == [18]
    assert not reader.child_status(memory, component, 0x811C9DC5)["would_match_concrete_child"]
    memory.bytes[task + 0x5C] = 0
    memory.words[task + 0x48] = 0
    memory.bytes[component + relative + 0x5C] = 1
    idle = reader.child_status(memory, component, 0x9A5F60C9)
    assert idle["active_entries"] == [0] and reader.target_idle(idle)
    without_background = copy.deepcopy(idle)
    without_background["active_entries"] = []
    assert reader.same_target_status(idle, without_background)
    assert reader.same_target_status(without_background, idle)
    for key, value in [("selected_active", True), ("status_hashes", ["9a5f60c9"]),
                       ("task_hash", "b7db0863"), ("task_ordinal", 0),
                       ("definition_row_header", [0x816e2479, 0x4F0, 0x80802315]),
                       ("would_match_concrete_child", True)]:
        changed = copy.deepcopy(idle)
        changed[key] = value
        assert not reader.same_target_status(idle, changed)
    memory.bytes[task + 0x5C] = 1
    assert not reader.target_idle(reader.child_status(memory, component, 0x9A5F60C9))
    memory.bytes[task + 0x5C] = 0
    memory.words[task + 0x48] = 1
    assert not reader.target_idle(reader.child_status(memory, component, 0x9A5F60C9))
    memory.words[task + 0x48] = 0
    memory.words[task + 0x3C] = 0x4F0
    try:
        reader.child_status(memory, component, 0x9A5F60C9)
    except RuntimeError:
        pass
    else:
        raise AssertionError("wrong authored task membership passed")
    memory.words[task + 0x3C] = 0x6A0
    for address, value in [(component + 0x24, 25), (component + 0x28, 0), (task + 0x48, 5)]:
        previous = memory.words[address]
        memory.words[address] = value
        try:
            reader.child_status(memory, component, 0x9A5F60C9)
        except RuntimeError:
            pass
        else:
            raise AssertionError("unsupported child layout passed")
        memory.words[address] = previous
    table, resource, child, command = 0x61010000, 0x61100000, 0x61200000, 0x61300000
    actor_handle, owner, child_handle = 0x00100003, 0x12300005, 0x45600007
    actor = table + (actor_handle & 8191) * 0x28E0
    expected = dict(actor_resource=resource, actor_address=actor, actor_handle=actor_handle,
                    owner=owner, generation=1, child=child, child_handle=child_handle)
    memory.words.update({0x01A1E168: table, 0x01A1E16C: 0x28E0,
                         resource + 0x108: 1, resource + 0x174: actor_handle,
                         actor + 0x2C: actor_handle, actor + 0x30: owner,
                         child + 0x14: child_handle, child + 0x1C: owner})
    for address, header in [(resource, reader.F2_HEADER), (child, reader.CHILD_HEADER)]:
        memory.words.update({address + 4 * index: value for index, value in enumerate(header)})
    memory.words.update({command + 0x108 + 4 * index: value for index, value in
                         enumerate([0xD5B8056C, 0x9A5F60C9, 2] + [0] * 9)})
    stable_command = reader.words(memory, command + 0x108, 12)
    stable_status = reader.child_status(memory, component, 0x9A5F60C9)
    resolver = lambda handle: child
    first = reader.allocation_fence(memory, expected, resolver)
    for kind, address, value in [("word", resource + 0x108, 2), ("word", resource + 0x174, actor_handle + 1),
                                 ("byte", resource + 0x14C, 1), ("word", actor + 0x30, owner + 1),
                                 ("word", child + 0x14, child_handle + 1), ("word", child + 0x1C, owner + 1)]:
        storage = memory.words if kind == "word" else memory.bytes
        previous = storage.get(address, 0)
        storage[address] = value
        assert reader.words(memory, command + 0x108, 12) == stable_command
        assert reader.child_status(memory, component, 0x9A5F60C9) == stable_status
        try:
            reader.allocation_fence(memory, expected, resolver)
        except RuntimeError:
            pass
        else:
            raise AssertionError("mid-observation actor/child mutation escaped the final fence")
        storage[address] = previous
        assert reader.allocation_fence(memory, expected, resolver) == first
    try:
        reader.allocation_fence(memory, expected, lambda handle: child + 16)
    except RuntimeError:
        pass
    else:
        raise AssertionError("child resource replacement escaped the final fence")
    tree = ast.parse(PATH.read_text())
    calls = [node for node in ast.walk(tree) if isinstance(node, ast.Call)]
    assert not any(isinstance(node.func, ast.Attribute) and node.func.attr in ("write", "write_memory", "call_guest") and
                   isinstance(node.func.value, ast.Name) and node.func.value.id == "client" for node in calls)
    assert "write32" not in PATH.read_text() and "write8" not in PATH.read_text()
    print("PASS: exact failed-lookup diagnostics without extra reads; target membership/layout, both background transitions, six target drift negatives, seven mid-read allocation mutations, and read-only client surface")


if __name__ == "__main__":
    main()
