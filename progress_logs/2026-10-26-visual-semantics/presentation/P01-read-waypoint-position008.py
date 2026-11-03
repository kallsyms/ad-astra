"""Read exact opening Position through a source-valid empty family61 alias."""

import argparse
import hashlib
import importlib.util
import json
import math
from pathlib import Path
import struct
import sys
import time


UUID = "PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a"
ALIAS_SHA = '961a7e662f3d9429a37a61e1366e01b9c6a912a9e0fc5e0de8ac4853b01cba16'
HELPER_SHA = "45f5aa49af4b8e733c0c49f301bb9fd2ecc93951b94ba98badf8ec09be0f59ab"


def pointer(value):
    if not 0x10000 <= value < 0xC0000000 or value & 3:
        raise ValueError("invalid aligned guest pointer")
    return value


def row(catalog, key, family, index, schema):
    matches = [entry for entry in catalog["sensors"] if
               (entry["key"], entry["variant"], entry["index"], entry["auth_schema"])
               == (key, family, index, schema)]
    if len(matches) != 1 or matches[0]["initial_pending"]:
        raise ValueError("missing unique initialized exact sensor")
    return matches[0]


def player_binding(client, lifetime, character):
    u = lambda address: client.read("read32", address)
    mapping, players, stride = [u(address) for address in (0x01A1D714, 0x01A1D728, 0x01A1D72C)]
    pointer(mapping)
    pointer(players)
    if stride != 0x1B0:
        raise ValueError("native player row stride differs")
    handles = [u(mapping + 8 + 4 * index) for index in range(20)]
    indices = [index for index, handle in enumerate(handles) if handle == lifetime["owner"]]
    if len(indices) != 1 or indices[0] >= 16:
        raise ValueError("owned actor generation does not join exactly one native player row")
    address = players + indices[0] * stride
    key = client.read("read64", address + 0x18)
    group = client.read("read8", address + 4)
    hardware = client.read("read64", address + 8)
    if f"{key:016x}" != character or group != 0:
        raise ValueError("native owned character/solo reserved GROUP differs")
    return {"mapping": f"{mapping:08x}", "players": f"{players:08x}",
            "row": indices[0], "address": f"{address:08x}", "group": group,
            "character": f"{key:016x}",
            "hardware_sha256": hashlib.sha256(hardware.to_bytes(8, "big")).hexdigest()}


def snapshot(client, catalog, resolve, expected_target="alias", expected_position=(-83.91325378417969, -651.8060913085938, 8.775662422180176)):
    if expected_target not in ("original", "alias"):
        raise ValueError("Only captured original or exact authored61:46 is supported")
    expected_map = 7
    u = lambda address: client.read("read32", address)
    b = lambda address: client.read("read8", address)
    objective = row(catalog, "1200a031", 32, 1, "80802a1b")
    life = row(catalog, "4786c0e0", 16, 3, "808008a3")
    resource = pointer(objective["resource_address"])
    for entry in (objective, life):
        if resolve(client, u(entry["resource_address"] + 0x104)) != entry["sensor_address"]:
            raise ValueError("resource-to-sensor link changed")
    header = [u(resource + offset) for offset in (0, 4, 8, 0x104)]
    if header[:3] != [0x80CC3A29, 0x464, 0x80802993]:
        raise ValueError("F32 authored definition schema differs")
    if b(resource + 0x110) != 3 or b(life["resource_address"] + 0x108) != 3:
        raise ValueError("opening objective/lifetime is not Playing3")
    waypoint = resource + 0x150
    reference = lambda address: [u(address), b(address + 4), client.read("read16", address + 6)]
    if b(waypoint) != 9 or u(waypoint + 0xC) != expected_map:
        raise ValueError("held Kind9/requested map differs")
    target = [0x1200A031, 44, 42] if expected_target == "original" else [0x1200A031, 61, 46]
    if reference(waypoint + 0x20) != target:
        raise ValueError("exact captured/source-valid target differs")
    null_reference = [0x811C9DC5, 255, 65535]
    if reference(resource + 0x114) != null_reference or reference(waypoint + 4) != null_reference:
        raise ValueError("parent/effective child source is not native-null")
    context = pointer(u(0x01A1DC80))  # 0014b560/0014dcf4, not a guessed actor base.
    ordinal = u(context + 0x110C)
    if ordinal != 56:
        raise ValueError("native current-map context does not join exact admitted ordinal56")
    manager = pointer(u(0x01ADAB1C))
    count = u(manager)
    if count != 1:
        raise ValueError("Position requires the exact sole opening registration")
    matches, registrations = [], []
    for index in range(count):
        entry = manager + 0x10 + index * 0x430
        handle, offset = u(entry + 4), u(entry + 8)
        if offset > 1 << 20:
            raise ValueError("registered component-relative offset outside bound")
        resolved = pointer(resolve(client, handle) + offset)
        registrations.append([f"{handle:08x}", offset, f"{resolved:08x}"])
        if resolved == waypoint:
            matches.append((entry, handle, offset))
    if len(matches) != 1:
        raise ValueError("registered entries do not join exactly this F32 waypoint")
    entry, handle, offset = matches[0]
    candidate_count = u(entry + 0x10)
    if not 0 <= candidate_count <= 8:
        raise ValueError("candidate count outside fixed eight slots")
    candidates = []
    for index in range(candidate_count):
        candidate = entry + 0x20 + index * 0x80
        candidates.append({"address": f"{candidate:08x}",
                           "raw_hex": b"".join(u(candidate + i).to_bytes(4, "big")
                                               for i in range(0, 0x80, 4)).hex()})
    flags = [b(entry + 0x424), b(entry + 0x425)]
    if flags[1] not in (0, 1):
        raise ValueError("map/source equality outside computed Boolean representation")
    mode = b(waypoint + 1)
    if mode != 0:
        raise ValueError("Effective authored mode0 changed")
    style = pointer(u(0x01ADAB18))
    kind_flag = b(style + 9 * 10 + 0x19)
    hud = pointer(u(0x01ACBDF4)) + 0x900  # Exact 0039318c getter.
    hud_count = u(hud)
    if not 0 <= hud_count <= 8:
        raise ValueError("marker UI array exceeds fixed eight records")
    output = [{"address": f"{hud + 4 + i * 0x3C:08x}",
               "raw_hex": b"".join(u(hud + 4 + i * 0x3C + j).to_bytes(4, "big")
                                   for j in range(0, 0x3C, 4)).hex()}
              for i in range(hud_count)]
    position = [struct.unpack(">f", u(waypoint + 0x10 + i * 4).to_bytes(4, "big"))[0]
                for i in range(3)]
    if not all(math.isfinite(value) for value in position) or position != list(expected_position):
        raise ValueError("waypoint does not match exact expected Position")
    if candidate_count != 1 or [u(manager + 0x2190), u(manager + 0x2194)] != [handle, offset] or len(output) != 1:
        raise ValueError("exact owned singleton selected marker is not positive")
    candidate_raw = bytes.fromhex(candidates[0]["raw_hex"])
    candidate_position = list(struct.unpack_from(">3f", candidate_raw, 0x20))
    if candidate_position != position:
        raise ValueError("candidate position differs from supplied vector")
    if expected_target == "alias" and (int.from_bytes(candidate_raw[4:8], "big") != 1 or int.from_bytes(candidate_raw[0x10:0x14], "big") != 2):
        raise ValueError("candidate lacks the exact no-entity constructor signature")
    return {"resource_address": f"{resource:08x}", "header": [f"{v:08x}" for v in header],
            "world_context": f"{context:08x}", "current_ordinal": ordinal,
            "current_map_projection": (ordinal >> 3) & 63, "waypoint_map": u(waypoint + 0xC),
            "waypoint": f"{waypoint:08x}", "effective_mode_raw": mode,
            "position": position, "candidate_position": candidate_position, "target": target, "manager": f"{manager:08x}",
            "registrations": registrations, "entry": f"{entry:08x}",
            "candidate_flag": flags[0], "map_or_source_match": flags[1],
            "kind9_candidate_flag": kind_flag, "style_pointer": f"{style:08x}",
            "candidate_rebuild_counter": u(entry + 0x420), "candidates": candidates,
            "selected_registration": [f"{u(manager + 0x2190):08x}", u(manager + 0x2194)],
            "this_registration_selected": [u(manager + 0x2190), u(manager + 0x2194)] == [handle, offset],
            "selected_candidate_hex": b"".join(u(manager + 0x21A0 + i).to_bytes(4, "big")
                                               for i in range(0, 0x80, 4)).hex(),
            "ui_array": f"{hud:08x}", "ui_records": output}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--admission", type=Path, required=True)
    parser.add_argument("--definition-helper", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    parser.add_argument("--expected-target", choices=("original", "alias"), required=True)
    parser.add_argument("--position", choices=("A", "B"), default="A")
    parser.add_argument("--alias-helper", type=Path, required=True)
    args = parser.parse_args()
    if args.output.exists():
        raise ValueError("preserve prior evidence")
    if hashlib.sha256(args.definition_helper.read_bytes()).hexdigest() != HELPER_SHA:
        raise ValueError("qualified resource resolver helper changed")
    spec = importlib.util.spec_from_file_location("qualified_resolver", args.definition_helper)
    helper = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(helper)
    gate = json.loads(args.admission.read_text())
    if (not gate["checks_passed"] or gate["current"]["Index"] != 56 or gate["epoch"] != 0
            or gate["join"]["character_key_hex"] != "2000000011f35ec8"):
        raise ValueError("fresh exact owned admission differs")
    sys.path.insert(0, "/run/tools")
    from rpcs3ctl import PineClient
    from rpcs3_memory import relocation_lifetime, actor_snapshot
    from rpcs3_sensor_catalog import catalog
    from rpcs3_transition_state import verify_peer

    if hashlib.sha256(args.alias_helper.read_bytes()).hexdigest() != ALIAS_SHA:
        raise ValueError("exact alias reader changed")
    alias_spec = importlib.util.spec_from_file_location("exact_alias_reader", args.alias_helper)
    alias_helper = importlib.util.module_from_spec(alias_spec)
    alias_spec.loader.exec_module(alias_helper)
    expected_position = (-83.91325378417969, -651.8060913085938, 8.775662422180176)
    if args.position == "B":
        expected_position = (expected_position[0] + 8.0, *expected_position[1:])
    started = time.time()
    client = PineClient(28012)
    lifetime, address = relocation_lifetime(client)
    if lifetime["uuid"] != UUID:
        raise ValueError("current process/executable differs")
    verify_peer(28012, lifetime["process"][0])
    before = actor_snapshot(client, address)
    if before["camera"]["camera_mode"] != 4:
        raise ValueError("expected ordinary first-person camera")
    binding = player_binding(client, lifetime, gate["join"]["character_key_hex"])
    loaded = catalog(client)
    if client.read('read16', 0x01A1DEC0) != loaded['activity_registry']:
        raise ValueError('loaded activity registry changed')
    alias_before = alias_helper.empty_alias(client)
    first = snapshot(client, loaded, helper.resolve, args.expected_target, expected_position)
    second = snapshot(client, loaded, helper.resolve, args.expected_target, expected_position)
    alias_after = alias_helper.empty_alias(client)
    if alias_before != alias_after:
        raise ValueError("source-valid empty alias changed during read")
    stable = ["resource_address", "header", "world_context", "current_ordinal", "waypoint",
              "effective_mode_raw", "waypoint_map", "position", "manager", "registrations", "entry",
              "kind9_candidate_flag", "style_pointer", "ui_array"]
    if any(first[key] != second[key] for key in stable):
        raise ValueError("native lifetime/registration changed during read")
    after = actor_snapshot(client, address)
    if after["camera"]["camera_mode"] != 4:
        raise ValueError("camera changed during read")
    if (binding["hardware_sha256"] != gate["hardware_sha256"] or
            binding != player_binding(client, lifetime, gate["join"]["character_key_hex"])):
        raise ValueError("owned player/character binding changed during read")
    if client.read('read16', 0x01A1DEC0) != loaded['activity_registry']:
        raise ValueError('loaded activity registry changed during read')
    relocation_lifetime(client, expected=lifetime)
    verify_peer(28012, lifetime["process"][0])
    result = {"started_unix": started, "finished_unix": time.time(), "mode": "read-only",
              "admission_sha256": hashlib.sha256(args.admission.read_bytes()).hexdigest(),
              "lifetime": lifetime, "actor_before": before, "actor_after": after,
              "player_binding": binding, "alias_before": alias_before, "alias_after": alias_after,
              "activity_registry": loaded["activity_registry"], "before": first, "after": second,
              "limit": "Two sequential bounded snapshots; originals and actual S05 are separate evidence."}
    with args.output.open("x") as stream:
        json.dump(result, stream, indent=2)
        stream.write("\n")
    print(json.dumps(result))


if __name__ == "__main__":
    main()
