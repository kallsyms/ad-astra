#!/usr/bin/env python3
"""Read the source-bound Lair F33 scaffold; never call or write native code."""
import argparse
import json
import os
from pathlib import Path
import stat
import sys
import time
from types import SimpleNamespace


TOKEN = 0x1C450A3D
FILTER = ("4c63792c", 33, 67)
PLAYER = ("4786c0e0", 12, 5)
CONSOLE = ("4c63792c", 4, 66)


def words(client, address, count):
    return client.read_many([("read32", address + 4 * index) for index in range(count)])


def pointer(address, label, heap=False):
    allowed = 0x60000000 <= address < 0x68000000 - 0x400
    if not heap:
        allowed |= 0x01000000 <= address < 0x02000000 - 0x400
        allowed |= 0x30000000 <= address < 0x60000000 - 0x400
    if address % 4 or not allowed:
        raise RuntimeError("unsupported " + label + " pointer")
    return address


def entry_key(entry):
    return entry["key"], entry["variant"], entry["index"]


def read_player_candidates(client, owner, character):
    # The owner mapping is actor177's independently qualified path. The
    # predicate iterator is a separate path, compared explicitly below.
    mapping, cached_pool, cached_stride = words(client, 0x01A1D714, 1) + words(client, 0x01A1D728, 2)
    pointer(mapping, "owner mapping")
    pointer(cached_pool, "cached player pool", heap=True)
    if cached_stride != 0x1B0:
        raise RuntimeError("unsupported cached player stride")
    handles = words(client, mapping + 8, 20)
    matching = [index for index, handle in enumerate(handles) if handle == owner]
    if len(matching) != 1:
        raise RuntimeError("owned guardian has no unique player mapping")
    index, = matching
    row = cached_pool + index * cached_stride
    if client.read("read64", row + 0x18) != character or client.read("read32", row + 0x54) != owner:
        raise RuntimeError("owner mapping has another player row")

    descriptor = pointer(client.read("read32", 0x01A1D720), "Player iterator descriptor")
    capacity = client.read("read32", 0x01A1D730)
    pool, bitmap_descriptor = client.read("read32", descriptor), client.read("read32", descriptor + 8)
    stride = client.read("read32", descriptor + 0x10)
    if capacity != 20 or pool != cached_pool or stride != cached_stride:
        raise RuntimeError("iterator and direct owned-player pool do not agree")
    pointer(bitmap_descriptor, "Player iterator bitmap descriptor")
    bitmap = pointer(client.read("read32", bitmap_descriptor + 8), "Player iterator bitmap")
    active = client.read("read32", bitmap)
    if not active & (1 << index):
        raise RuntimeError("owned player is absent from native iterator bitmap")
    candidates = []
    for candidate in range(capacity):
        if active & (1 << candidate):
            unit = client.read("read32", pool + candidate * stride + 0x54)
            if unit != 0xFFFFFFFF:
                candidates.append(unit)
    if candidates != [owner]:
        raise RuntimeError("Player predicate is outside the qualified solo candidate set")
    return dict(mapping=mapping, cached_pool=cached_pool, cached_stride=cached_stride,
                descriptor=descriptor, pool=pool, stride=stride, capacity=capacity,
                bitmap_descriptor=bitmap_descriptor, bitmap=bitmap, active_bits=active,
                player_index=index, player_row=row, guardian=owner, candidates=candidates,
                limit="Independent iterator/owner joins; no native set-builder call.")


def read_selectors(client):
    # Both pristine and boot ELF words018defc8 point to descriptor01aad580.
    # The old01aad58c expectation was descriptor+0x0c, not its schema word.
    # Keep the loaded first-word/registry/OPD checks; no callback is invoked.
    expected = [(0x018DEFC8, 0x01AAD580, 0x808008F2, 0x01852698, 0x002868D8),
                (0x018DEFCC, 0x01AAD590, 0x80800952, 0x018526A0, 0x0028696C)]
    registry = pointer(client.read("read32", 0x01AA4858), "predicate registry")
    count = client.read("read32", registry)
    if not 1 <= count <= 32:
        raise RuntimeError("unsupported predicate registry count")
    rows = [tuple(words(client, registry + 4 + index * 8, 2)) for index in range(count)]
    result = []
    for slot_pointer, slot, selector, opd, code in expected:
        if (client.read("read32", slot_pointer) != slot or client.read("read32", slot) != selector
                or client.read("read32", opd) != code or rows.count((selector, opd)) != 1):
            raise RuntimeError("loaded Player/Hash selector or callback registration differs")
        result.append(dict(selector=f"{selector:08x}", slot=slot, opd=opd, code=code))
    return dict(registry=registry, count=count, selected=result)


def read_filter(client, entry, stage):
    if (entry_key(entry) != FILTER or entry["auth_schema"] != "80800750"
            or entry["sense_schema"] is not None or entry["initial_pending"] or entry["update_pending"]):
        raise RuntimeError("wrong or pending F33 authority")
    resource, sensor = entry["resource_address"], entry["sensor_address"]
    pointer(resource, "F33 resource", heap=True)
    pointer(sensor, "F33 controller", heap=True)
    header = words(client, resource, 3)
    if not 0x2A0 <= header[1] <= 0x10000:
        raise RuntimeError("F33 resource does not bound its source-qualified cache")
    if words(client, sensor, 4) != [0x4C63792C, 0x21000043, 0xFFFFFFFF, 0x80800750]:
        raise RuntimeError("F33 key/schema header differs")
    if client.read("read8", sensor + 0x15) or client.read("read8", sensor + 0x42):
        raise RuntimeError("F33 authority is pending")
    cache = words(client, resource + 0x110, 0x190 // 4)
    count = cache[0]
    expected_count = 1 if stage == "original" else 2
    if count != expected_count:
        raise RuntimeError("native F33 predicate count differs from the requested stage")
    first = resource + 0x120
    if (client.read("read32", first), client.read("read8", first + 0x10), client.read("read32", first + 0x14)) != (0x80800952, 0, TOKEN):
        raise RuntimeError("original first Hash predicate changed")
    operation = None
    if count == 2:
        second = first + 48
        operation = client.read("read8", second + 0x10)
        expected_operation = 0 if stage == "include" else 1
        if client.read("read32", second) != 0x808008F2 or operation != expected_operation:
            raise RuntimeError("appended Player selector/operation differs")
    return dict(entry=entry, resource_header=header, cache_words=cache,
                count=count, operation=operation,
                limit="Exact authored controller and cached named fields; final prompt is independent evidence.")


def read_console(client, receipt, deps):
    entry = receipt["entry"]
    if entry_key(entry) != CONSOLE or entry["activity"] != 19:
        raise RuntimeError("console binding is not the qualified map slice")
    component, handle = receipt["component"], receipt["component_handle"]
    owner = int(receipt["target"]["entity_handle"], 16)
    if deps.resolve_component(client, handle) != component:
        raise RuntimeError("console component lifetime changed")
    header = [client.read("read32", component + offset) for offset in (0, 4, 8, 0x14, 0x1C)]
    if header != [0x80AAD784, 0x234, 0x8080298A, handle, owner]:
        raise RuntimeError("console class/full handle/owner differs")
    reference = dict(required=client.read("read8", component + 0x1B8),
                     key=f"{client.read('read32', component + 0x1BC):08x}",
                     family=client.read("read8", component + 0x1C0),
                     index=client.read("read16", component + 0x1C2))
    if reference != dict(required=1, key="4c63792c", family=33, index=67):
        raise RuntimeError("held F4 external requirement/reference changed")
    resource = entry["resource_address"]
    if words(client, resource, 3) != [0x80CB9304, 0x334, 0x808007DD]:
        raise RuntimeError("source console resource changed")
    generation = client.read("read32", resource + 0x110)
    enabled = client.read("read8", resource + 0x114)
    if generation != receipt["controller"]["generation"] or enabled != 1:
        raise RuntimeError("held console generation/enabled changed")
    return dict(header=header, reference=reference, generation=generation, enabled=enabled)


def safe_path(root, path, existing=False):
    if root.is_symlink():
        raise RuntimeError("symlinked evidence root")
    root = root.resolve(strict=True)
    if not root.is_dir() or not path.is_absolute():
        raise RuntimeError("explicit existing evidence root and absolute path required")
    resolved = path.resolve(strict=existing)
    if root not in resolved.parents or path.is_symlink():
        raise RuntimeError("evidence path leaves its owned root or is a symlink")
    current = path.parent
    while current != root:
        if current.is_symlink():
            raise RuntimeError("symlinked evidence directory")
        current = current.parent
    if not existing and (not path.parent.is_dir() or not stat.S_IMODE(path.parent.stat().st_mode) & 0o222):
        raise RuntimeError("output parent is absent or has no writable mode")
    return path


def load_receipt(root, path, expected, now):
    safe_path(root, path, existing=True)
    info = path.stat()
    if not stat.S_ISREG(info.st_mode) or info.st_size > 65536:
        raise RuntimeError("unsupported receipt extent")
    with path.open() as stream:
        receipt = json.load(stream)
    if not receipt.get("qualified") or not 0 <= now - receipt["time"] <= 30:
        raise RuntimeError("native prerequisite receipt is stale or unqualified")
    if tuple(receipt[key] for key in ("pid", "start_ticks", "guardian")) != expected or receipt["current"] != 152:
        raise RuntimeError("prerequisite receipt has another owned lifetime/current")
    return receipt


def dependencies(tools):
    sys.path.insert(0, str(tools))
    from rpcs3_assist_probe import player_snapshot, process_identity, resolve_component
    from rpcs3_interaction_target import UUID
    from rpcs3_sensor_catalog import catalog
    from rpcs3_transition_state import verify_peer
    from rpcs3ctl import PineClient
    from read_lair_player_tokens import read_tokens
    return SimpleNamespace(player_snapshot=player_snapshot, process_identity=process_identity,
                           resolve_component=resolve_component, UUID=UUID, catalog=catalog,
                           verify_peer=verify_peer, PineClient=PineClient, read_tokens=read_tokens)


def main(argv=None, dependency_factory=dependencies):
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--pid", required=True, type=int)
    parser.add_argument("--start-ticks", required=True, type=int)
    parser.add_argument("--guardian", required=True, type=lambda x: int(x, 0))
    parser.add_argument("--character", required=True, type=lambda x: int(x, 0))
    parser.add_argument("--stage", required=True, choices=("original", "include", "exclude"))
    parser.add_argument("--console", required=True, type=Path)
    parser.add_argument("--player", required=True, type=Path)
    parser.add_argument("--tools", type=Path, default=Path("/run/tools"))
    parser.add_argument("--evidence-root", required=True, type=Path)
    parser.add_argument("--output", required=True, type=Path)
    args = parser.parse_args(argv)
    safe_path(args.evidence_root, args.output)
    if args.output.exists() or args.output.is_symlink():
        raise FileExistsError("output already exists; no native read attempted")
    result = dict(time=time.time(), pid=args.pid, start_ticks=args.start_ticks,
                  guardian=args.guardian, stage=args.stage, qualified=False)
    try:
        expected = (args.pid, args.start_ticks, args.guardian)
        console = load_receipt(args.evidence_root, args.console, expected, time.time())
        player = load_receipt(args.evidence_root, args.player, expected, time.time())
        deps = dependency_factory(args.tools)
        identity = (args.pid, args.start_ticks)
        if deps.process_identity() != identity:
            raise RuntimeError("owned process lifetime differs")
        deps.verify_peer(28012, args.pid)
        client = deps.PineClient(28012)
        if client.query_string("uuid") != deps.UUID or client.query_string("id") != "NPUB31202" or client.query_string("game-version") != "01.24":
            raise RuntimeError("unqualified game executable")

        def snapshot():
            actor, owner = deps.player_snapshot(client, args.guardian)
            if owner != args.guardian:
                raise RuntimeError("owned guardian changed")
            director = client.read("read32", 0x01ABC8AC)
            if client.read("read32", director + 0x90) != 152:
                raise RuntimeError("not qualified Refinery Current152")
            entries = deps.catalog(client)["sensors"]
            selected = {}
            for key in (CONSOLE, FILTER, PLAYER):
                match, = [entry for entry in entries if entry_key(entry) == key]
                selected[key] = match
            if selected[CONSOLE] != console["entry"] or selected[PLAYER] != player["entry"]:
                raise RuntimeError("fresh catalog no longer matches prerequisite bindings")
            tokens = deps.read_tokens(client, actor, owner, selected[PLAYER], args.character, [TOKEN])
            if tokens != player["native"]:
                raise RuntimeError("held F12 provider or other native cache fields changed")
            return dict(console=read_console(client, console, deps),
                        player=read_player_candidates(client, owner, args.character),
                        tokens=tokens, selectors=read_selectors(client),
                        filter=read_filter(client, selected[FILTER], args.stage), director=director)

        before, after = snapshot(), snapshot()
        if before != after or deps.process_identity() != identity:
            raise RuntimeError("native binding changed within the read-only observation")
        result.update(qualified=True, current=152, native=before,
                      source_expected_membership=args.stage != "exclude",
                      limit="Read-only named cache/candidate qualification; no native set call or visible prompt claim.")
    except Exception as error:
        result["refusal"] = type(error).__name__ + ": " + str(error)
    # Exclusive creation is also the final path/permissions check. A refused
    # native read remains a refusal receipt, never a fabricated zero result.
    with args.output.open("x") as output:
        json.dump(result, output, indent=2)
        output.write("\n")
    print(json.dumps(dict(output=str(args.output), qualified=result["qualified"], refusal=result.get("refusal"))))
    return 0 if result["qualified"] else 1


if __name__ == "__main__":
    raise SystemExit(main())
