#!/usr/bin/env python3
"""Read the exact Lair player-reference predicate; never call or write native code."""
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
    registry = pointer(client.read("read32", 0x01AA4858), "predicate registry")
    count = client.read("read32", registry)
    if not 1 <= count <= 32:
        raise RuntimeError("unsupported predicate registry count")
    rows = [tuple(words(client, registry + 4 + index * 8, 2)) for index in range(count)]
    selected = []
    for selector, opd, code in [(0x80800952, 0x018526A0, 0x0028696C),
                                (0x808005F2, 0x018526A8, 0x00286A28)]:
        if client.read("read32", opd) != code or rows.count((selector, opd)) != 1:
            raise RuntimeError("loaded Hash/player-reference callback registration differs")
        selected.append(dict(selector=f"{selector:08x}", opd=opd, code=code))
    if client.read("read32", 0x018DEFCC) != 0x01AAD590 or client.read("read32", 0x01AAD590) != 0x80800952:
        raise RuntimeError("held Hash selector descriptor changed")
    return dict(registry=registry, count=count, selected=selected,
                limit="Exact unique registered selector/OPD/code plus active cache selector; no guessed new class-global address.")


def read_filter(client, entry, stage, observed=None, operation=None, hash_value=None):
    if (entry_key(entry) != FILTER or entry["auth_schema"] != "80800750"
            or entry["sense_schema"] is not None):
        raise RuntimeError("wrong F33 authority")
    resource, sensor = entry["resource_address"], entry["sensor_address"]
    pointer(resource, "F33 resource", heap=True)
    pointer(sensor, "F33 controller", heap=True)
    header = words(client, resource, 3)
    if not 0x2A0 <= header[1] <= 0x10000:
        raise RuntimeError("F33 resource does not bound its source-qualified cache")
    if words(client, sensor, 4) != [0x4C63792C, 0x21000043, 0xFFFFFFFF, 0x80800750]:
        raise RuntimeError("F33 key/schema header differs")
    pending_before = [client.read("read8", sensor + offset) for offset in (0x15, 0x42)]
    cache = words(client, resource + 0x110, 0x190 // 4)
    pending_after = [client.read("read8", sensor + offset) for offset in (0x15, 0x42)]
    result = observed if observed is not None else {}
    result.update(entry=entry, resource_header=header, cache_words=cache,
                  pending_before=pending_before, pending_after=pending_after,
                  pending=any(pending_before + pending_after))
    if any(value not in (0, 1) for value in pending_before + pending_after):
        raise RuntimeError("F33 dispatch flag is outside its source domain")
    if result["pending"]:
        # Host polling may retain this observation after a known write. It
        # cannot count an incomplete dispatch as application or a visual result.
        result["actual_stage"] = None
        return result
    count = cache[0]
    first = resource + 0x120
    selector = client.read("read32", first)
    first_operation = client.read("read8", first + 0x10)
    actual_hash = client.read("read32", first + 0x14)
    if hash_value is None:
        if count not in (1, 2) or (selector, first_operation, actual_hash) != (0x80800952, 0, TOKEN):
            raise RuntimeError("original first Hash predicate or count changed")
    else:
        if count != 1 or selector != 0x80800952 or first_operation != 0 or actual_hash not in (0, TOKEN):
            raise RuntimeError("Hash trial lost the singleton predicate, operation or scalar whitelist")
        if cache[9] not in (0, TOKEN):
            raise RuntimeError("bulk Hash cache is outside the scalar whitelist")
        if cache[9] != actual_hash:
            result.update(pending=True, actual_stage=None, hash=actual_hash,
                          limit="Allowed Hash application straddled the compact cache read; retry read-only.")
            return result
    actual, reference, actual_operation = ("zero" if actual_hash == 0 else "original"), None, None
    if count == 2:
        second = first + 48
        reference = (client.read("read32", second + 0x14),
                     client.read("read8", second + 0x18),
                     client.read("read16", second + 0x1A))
        actual_operation = client.read("read8", second + 0x10)
        allowed = (1,) if operation is None else (0, 1)
        if client.read("read32", second) != 0x808005F2 or actual_operation not in allowed:
            raise RuntimeError("player-reference selector or bounded operation changed")
        if reference == (0x811C9DC5, 0xFF, 0xFFFF):
            actual = "null"
        elif reference == (0x4786C0E0, 12, 5):
            actual = "owned"
        else:
            raise RuntimeError("native Player reference is outside the two whitelisted values")
    if operation is not None and count == 2 and actual != "owned":
        raise RuntimeError("Operation contrast requires the exact held owned reference")
    held = list(cache)
    if count == 2:
        held[21] = 0
        held[22] &= 0x00FF0000  # Preserve the byte of padding between family/index.
    fixed_reference = list(cache)
    if count == 2:
        fixed_reference[20] &= 0x00FFFFFF  # Mask only the signed operation byte.
    fixed_hash = list(cache)
    fixed_hash[9] = 0  # Only the uint32 Hash leaf in the singleton predicate.
    result.update(count=count, actual_stage=actual, reference=reference, operation=actual_operation, hash=actual_hash,
                  non_hash_cache_words=fixed_hash,
                  non_reference_cache_words=held, non_operation_cache_words=fixed_reference,
                  limit="Received fixed predicate/Player cache only; prompt is independent evidence.")
    return result


def read_reference_resolution(client, owner, character, candidates, entry, observed=None):
    # The registered F12 receiver and its exact unit getter are qualified
    # directly. Do not assume a caller-selected00155c50 context is stable
    # outside a native invocation, and never invoke that resolver from tooling.
    result = observed if observed is not None else {}
    if entry_key(entry) != PLAYER:
        raise RuntimeError("reference target is not the exact registered primary player")
    resource = pointer(entry["resource_address"], "referenced F12 resource", heap=True)
    header = words(client, resource, 3)
    handle = client.read("read32", resource + 0x1C)
    result.update(entry=entry, resource=resource, resource_header=header, resource_handle=handle)
    if header != [0x80CD0D12, 0x27C, 0x8080295E] or handle != entry["resource_handle"]:
        raise RuntimeError("referenced player class/full resource identity differs")
    player_handle = client.read("read32", resource + 0x130)
    result["player_handle"] = player_handle
    if player_handle == 0xFFFFFFFF or player_handle & 0x1FFF != candidates["player_index"]:
        raise RuntimeError("referenced player does not select the owned cached row")
    player_row = candidates["pool"] + (player_handle & 0x1FFF) * candidates["stride"]
    unit = client.read("read32", player_row + 0x54)
    actual_character = client.read("read64", player_row + 0x18)
    result.update(player_row=player_row, unit=unit, character=f"{actual_character:016x}")
    if unit != owner or actual_character != character:
        raise RuntimeError("referenced controller's unit is not the exact owned character")
    result["limit"] = "Registered exact F12 receiver/unit getter only; no native resolver or set-builder call. Predicate behavior requires the independent prompt contrast."
    return result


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
    parser.add_argument("--stage", required=True, choices=("original", "null", "owned", "zero"))
    parser.add_argument("--operation", choices=(0, 1), type=int, help="Separate fixed-owned-reference Operation contrast only")
    parser.add_argument("--hash-value", choices=(0, TOKEN), type=lambda x: int(x, 0), help="Separate singleton Hash scalar contrast only")
    parser.add_argument("--console", required=True, type=Path)
    parser.add_argument("--player", required=True, type=Path)
    parser.add_argument("--tools", type=Path, default=Path("/run/tools"))
    parser.add_argument("--evidence-root", required=True, type=Path)
    parser.add_argument("--output", required=True, type=Path)
    args = parser.parse_args(argv)
    if args.hash_value is not None and (args.operation is not None or args.stage != ("original" if args.hash_value == TOKEN else "zero")):
        parser.error("Hash mode requires its exact original/zero stage and no Operation treatment")
    if args.hash_value is None and args.stage == "zero":
        parser.error("zero stage belongs only to the bounded Hash mode")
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

        result["observations"] = []

        def snapshot():
            observation = {}
            result["observations"].append(observation)
            actor, owner = deps.player_snapshot(client, args.guardian)
            observation.update(player=actor, guardian=owner)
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
            candidates = read_player_candidates(client, owner, args.character)
            observation.update(reference={}, filter={})
            return dict(console=read_console(client, console, deps), player=candidates,
                        tokens=tokens, selectors=read_selectors(client),
                        reference=read_reference_resolution(client, owner, args.character, candidates, selected[PLAYER], observation["reference"]),
                        filter=read_filter(client, selected[FILTER], args.stage, observation["filter"], args.operation, args.hash_value), director=director)

        before = snapshot()
        result["before"] = before
        after = snapshot()
        result["after"] = after
        held_before = {key: value for key, value in before.items() if key != "filter"}
        held_after = {key: value for key, value in after.items() if key != "filter"}
        if held_before != held_after or deps.process_identity() != identity:
            raise RuntimeError("native ownership/source changed within the read-only observation")
        first_filter, last_filter = before["filter"], after["filter"]
        if not first_filter["pending"] and not last_filter["pending"]:
            if first_filter["count"] == last_filter["count"]:
                held_key = ("non_hash_cache_words" if args.hash_value is not None else
                            (("non_operation_cache_words" if args.operation is not None else "non_reference_cache_words") if first_filter["count"] == 2 else "cache_words"))
                if first_filter[held_key] != last_filter[held_key]:
                    raise RuntimeError("unrelated F33 cache fields changed during the observation")
            else:
                # Only disclosed original/scaffold count and second-row setup
                # may differ; both complete active lists were validated above.
                allowed = {0, *range(16, 28)}
                if any(a != b and index not in allowed for index, (a, b) in enumerate(
                        zip(first_filter["cache_words"], last_filter["cache_words"]))):
                    raise RuntimeError("unrelated F33 state changed during scaffold application")
        ready = (first_filter == last_filter and not last_filter["pending"]
                 and last_filter["actual_stage"] == args.stage
                 and (args.operation is None or args.stage == "original" or last_filter["operation"] == args.operation))
        result.update(qualified=True, ready=ready, current=152, native=after,
                      source_expected_membership=(args.hash_value == TOKEN if args.hash_value is not None else
                                                  (args.operation == 0 if args.operation is not None else args.stage != "owned")),
                      limit="Read-only named cache and exact owned-reference qualification; no native call or prompt claim.")
    except Exception as error:
        result["refusal"] = type(error).__name__ + ": " + str(error)
    # Exclusive creation is also the final path/permissions check. A refused
    # native read remains a refusal receipt, never a fabricated zero result.
    with args.output.open("x") as output:
        json.dump(result, output, indent=2)
        output.write("\n")
    print(json.dumps(dict(output=str(args.output), qualified=result["qualified"], ready=result.get("ready", False), refusal=result.get("refusal"))))
    return 0 if result["qualified"] else 1


if __name__ == "__main__":
    raise SystemExit(main())
