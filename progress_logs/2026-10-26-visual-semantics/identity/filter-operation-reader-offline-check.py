#!/usr/bin/env python3
"""Exercise the private reader's closed branches and real owned filesystem paths."""
import argparse
import contextlib
import copy
import hashlib
import importlib.util
import io
import json
import os
from pathlib import Path
import time
from types import SimpleNamespace


HERE = Path(__file__).resolve().parent
spec = importlib.util.spec_from_file_location("filter_operation_reader", HERE / "filter-operation-readonly.py")
reader = importlib.util.module_from_spec(spec)
spec.loader.exec_module(reader)
OWNER, CHARACTER = 0x200F8008, 0x200000000EF35EC8


class Memory:
    def __init__(self):
        self.data, self.reads = {}, 0
        self.uuid = "offline-qualified-uuid"

    def put(self, address, value, width=4):
        for index, byte in enumerate(value.to_bytes(width, "big")):
            self.data[address + index] = byte

    def read(self, operation, address):
        self.reads += 1
        width = {"read8": 1, "read16": 2, "read32": 4, "read64": 8}[operation]
        return int.from_bytes(bytes(self.data.get(address + index, 0) for index in range(width)), "big")

    def read_many(self, requests):
        return [self.read(operation, address) for operation, address in requests]

    def query_string(self, key):
        return {"uuid": self.uuid, "id": "NPUB31202", "game-version": "01.24"}[key]


def fixture(directory, stage):
    directory.mkdir()
    memory = Memory()
    mapping, descriptor, pool, bitmap_descriptor, bitmap = 0x61000000, 0x61001000, 0x62000000, 0x61002000, 0x61003000
    for address, value in [(0x01A1D714, mapping), (0x01A1D720, descriptor), (0x01A1D728, pool),
                           (0x01A1D72C, 0x1B0), (0x01A1D730, 20), (descriptor, pool),
                           (descriptor + 8, bitmap_descriptor), (descriptor + 0x10, 0x1B0),
                           (bitmap_descriptor + 8, bitmap), (bitmap, 1 << 2)]:
        memory.put(address, value)
    for index in range(20):
        memory.put(mapping + 8 + 4 * index, OWNER if index == 2 else 0xFFFFFFFF)
    row = pool + 2 * 0x1B0
    memory.put(row + 0x18, CHARACTER, 8)
    memory.put(row + 0x54, OWNER)

    registry = 0x64000000
    memory.put(0x01AA4858, registry)
    memory.put(registry, 2)
    for index, values in enumerate([(0x018DEFC8, 0x01AAD580, 0x808008F2, 0x01852698, 0x002868D8),
                                    (0x018DEFCC, 0x01AAD590, 0x80800952, 0x018526A0, 0x0028696C)]):
        slot_pointer, slot, selector, opd, code = values
        for address, value in [(slot_pointer, slot), (slot, selector), (opd, code),
                               (registry + 4 + index * 8, selector), (registry + 8 + index * 8, opd)]:
            memory.put(address, value)
    entries = []
    for key, resource, sensor, auth, sense, handle in [
            (reader.CONSOLE, 0x63300000, 0x63600000, "808007d9", "80800387", 0x40000011),
            (reader.FILTER, 0x63000000, 0x63100000, "80800750", None, 0x40000022),
            (reader.PLAYER, 0x63400000, 0x63500000, "808022a5", "80802c30", 0x40000033)]:
        entries.append(dict(key=key[0], variant=key[1], index=key[2], resource_address=resource,
                            sensor_address=sensor, resource_handle=handle, auth_schema=auth,
                            sense_schema=sense, activity=19, initial_pending=False, update_pending=False))
    for index, value in enumerate([0x80CB9330, 0x2A0, 0x80802750]):
        memory.put(0x63000000 + index * 4, value)
    for index, value in enumerate([0x4C63792C, 0x21000043, 0xFFFFFFFF, 0x80800750]):
        memory.put(0x63100000 + index * 4, value)
    memory.put(0x63000110, 1 if stage == "original" else 2)
    memory.put(0x63000120, 0x80800952)
    memory.put(0x63000134, reader.TOKEN)
    if stage != "original":
        memory.put(0x63000150, 0x808008F2)
        memory.put(0x63000160, 0 if stage == "include" else 1, 1)
    component, component_handle, console_owner = 0x63200000, 0x40000044, 0x20008001
    for offset, value in [(0, 0x80AAD784), (4, 0x234), (8, 0x8080298A), (0x14, component_handle), (0x1C, console_owner)]:
        memory.put(component + offset, value)
    for offset, value, width in [(0x1B8, 1, 1), (0x1BC, 0x4C63792C, 4), (0x1C0, 33, 1), (0x1C2, 67, 2)]:
        memory.put(component + offset, value, width)
    for index, value in enumerate([0x80CB9304, 0x334, 0x808007DD]):
        memory.put(0x63300000 + index * 4, value)
    memory.put(0x63300110, 3)
    memory.put(0x63300114, 1, 1)
    memory.put(0x01ABC8AC, 0x65000000)
    memory.put(0x65000090, 152)
    common = dict(time=time.time(), pid=77, start_ticks=99, guardian=OWNER, current=152, qualified=True)
    native_tokens = dict(character_key=f"{CHARACTER:016x}", tokens=[reader.TOKEN], authority_cache_words=[7, 8, 9])
    console = dict(common, entry=entries[0], component=component, component_handle=component_handle,
                   target={"entity_handle": f"{console_owner:08x}"}, controller={"generation": 3})
    player = dict(common, entry=entries[2], native=native_tokens)
    for name, item in [("console.json", console), ("player.json", player)]:
        (directory / name).write_text(json.dumps(item))
    deps = SimpleNamespace(process_identity=lambda: (77, 99), verify_peer=lambda port, pid: None,
                           UUID=memory.uuid, PineClient=lambda port: memory,
                           player_snapshot=lambda client, guardian: ({"source": "offline"}, guardian),
                           catalog=lambda client: {"sensors": copy.deepcopy(entries)},
                           resolve_component=lambda client, handle: component if handle == component_handle else 0,
                           read_tokens=lambda *args: copy.deepcopy(native_tokens))
    return memory, deps


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--root", required=True, type=Path)
    parser.add_argument("--tools", required=True, type=Path)
    parser.add_argument("--real-import-check", action="store_true")
    parser.add_argument("--actual-process-refusal", action="store_true")
    args = parser.parse_args()
    args.root.mkdir(exist_ok=False)
    imports = None
    if args.real_import_check:
        deps = reader.dependencies(args.tools)
        imports = dict(tools=str(args.tools), PineClient_module=deps.PineClient.__module__,
                       token_reader_module=deps.read_tokens.__module__)
    outcomes = []

    def run(name, stage="include", edit=None, expected=False):
        directory = args.root / name
        memory, deps = fixture(directory, stage)
        if edit:
            edit(directory, memory, deps)
        output = directory / "observation.json"
        argv = ["--pid", "77", "--start-ticks", "99", "--guardian", hex(OWNER), "--character", hex(CHARACTER),
                "--stage", stage, "--console", str(directory / "console.json"), "--player", str(directory / "player.json"),
                "--tools", str(args.tools), "--evidence-root", str(args.root), "--output", str(output)]
        with contextlib.redirect_stdout(io.StringIO()):
            status = reader.main(argv, dependency_factory=lambda tools: deps)
        result = json.loads(output.read_text())
        assert result["qualified"] == expected and status == (0 if expected else 1), (name, result)
        outcomes.append(dict(case=name, expected_qualified=expected, actual_qualified=result["qualified"],
                             refusal=result.get("refusal"), reads=memory.reads))

    for stage in ("original", "include", "exclude"):
        run("success-" + stage, stage, expected=True)
    cases = [
        ("wrong-process", lambda p, m, d: setattr(d, "process_identity", lambda: (78, 99))),
        ("wrong-uuid", lambda p, m, d: setattr(m, "uuid", "other")),
        ("wrong-current", lambda p, m, d: m.put(0x65000090, 153)),
        ("different-pool", lambda p, m, d: m.put(0x61001000, 0x62010000)),
        ("different-capacity", lambda p, m, d: m.put(0x01A1D730, 21)),
        ("owned-inactive", lambda p, m, d: m.put(0x61003000, 0)),
        ("wrong-character", lambda p, m, d: m.put(0x62000378, CHARACTER + 1, 8)),
        ("extra-candidate", lambda p, m, d: (m.put(0x61003000, (1 << 2) | (1 << 3)), m.put(0x62000564, OWNER + 1))),
        ("wrong-selector", lambda p, m, d: m.put(0x01AAD580, 0x80800952)),
        ("old-wrong-descriptor-offset", lambda p, m, d: m.put(0x018DEFC8, 0x01AAD58C)),
        ("wrong-registry-callback", lambda p, m, d: m.put(0x64000008, 0x018526A0)),
        ("wrong-f4-reference", lambda p, m, d: m.put(0x632001C0, 32, 1)),
        ("wrong-console-generation", lambda p, m, d: m.put(0x63300110, 4)),
        ("wrong-predicate-count", lambda p, m, d: m.put(0x63000110, 3)),
        ("wrong-first-hash", lambda p, m, d: m.put(0x63000134, reader.TOKEN + 1)),
        ("wrong-player-operation", lambda p, m, d: m.put(0x63000160, 1, 1)),
        ("pending-filter", lambda p, m, d: m.put(0x63100042, 1, 1)),
        ("changed-f12", lambda p, m, d: setattr(d, "read_tokens", lambda *args: {"tokens": []})),
    ]
    for name, edit in cases:
        run(name, edit=edit)

    def stale(directory, memory, deps):
        path = directory / "console.json"
        item = json.loads(path.read_text())
        item["time"] -= 31
        path.write_text(json.dumps(item))
    run("stale-prerequisite", edit=stale)

    def between(directory, memory, deps):
        original, calls = deps.catalog, [0]
        def changed(client):
            calls[0] += 1
            if calls[0] == 2:
                memory.put(0x63000128, 9)
            return original(client)
        deps.catalog = changed
    run("between-snapshot-drift", edit=between)

    # Real filesystem refusal branches run before any emulated transport read.
    path_root = args.root / "path-checks"
    memory, deps = fixture(path_root, "include")
    common = ["--pid", "77", "--start-ticks", "99", "--guardian", hex(OWNER), "--character", hex(CHARACTER),
              "--stage", "include", "--console", str(path_root / "console.json"), "--player", str(path_root / "player.json"),
              "--tools", str(args.tools), "--evidence-root", str(args.root)]
    (path_root / "existing.json").write_text("preimage")
    readonly = path_root / "readonly"
    readonly.mkdir()
    readonly.chmod(0o555)
    alias = path_root / "alias"
    alias.symlink_to(path_root, target_is_directory=True)
    for name, output in [("existing", path_root / "existing.json"), ("readonly", readonly / "output.json"),
                         ("symlink-parent", alias / "output.json"), ("outside-root", args.root.parent / "outside.json")]:
        before = memory.reads
        try:
            with contextlib.redirect_stdout(io.StringIO()):
                reader.main(common + ["--output", str(output)], dependency_factory=lambda tools: deps)
        except (RuntimeError, FileExistsError, PermissionError):
            pass
        else:
            raise AssertionError("unsafe path accepted: " + name)
        assert memory.reads == before
        outcomes.append(dict(case="path-" + name, refused=True, no_native_read=True))
    assert (path_root / "existing.json").read_text() == "preimage"
    readonly.chmod(0o755)

    if args.actual_process_refusal:
        directory = args.root / "actual-process-refusal"
        fixture(directory, "include")
        output = directory / "observation.json"
        with contextlib.redirect_stdout(io.StringIO()):
            status = reader.main(["--pid", "77", "--start-ticks", "99", "--guardian", hex(OWNER),
                                  "--character", hex(CHARACTER), "--stage", "include",
                                  "--console", str(directory / "console.json"), "--player", str(directory / "player.json"),
                                  "--tools", str(args.tools), "--evidence-root", str(args.root), "--output", str(output)])
        result = json.loads(output.read_text())
        assert status == 1 and not result["qualified"] and "refusal" in result
        outcomes.append(dict(case="actual-import-process-refusal", qualified=False, refusal=result["refusal"]))
    result = dict(uid=os.getuid(), gid=os.getgid(), root=str(args.root), tools=str(args.tools), imports=imports,
                  source_sha256=hashlib.sha256((HERE / "filter-operation-readonly.py").read_bytes()).hexdigest(),
                  harness_sha256=hashlib.sha256(Path(__file__).read_bytes()).hexdigest(), outcomes=outcomes,
                  limit="Offline source/memory fixtures and actual filesystem/import/refusal execution; no live native result.")
    (args.root / "summary.json").write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps(dict(cases=len(outcomes), root=str(args.root), actual_imports=imports)))


if __name__ == "__main__":
    main()
