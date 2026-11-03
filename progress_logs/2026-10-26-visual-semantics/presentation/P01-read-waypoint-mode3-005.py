"""Read only the exact Moon Deploy mode3 waypoint, registration and marker output."""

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


def snapshot(client, catalog, resolve, expected_map=2):
    if expected_map not in (1, 2):
        raise ValueError("Only the reviewed Map1/2 contrast is supported")
    u = lambda address: client.read("read32", address)
    b = lambda address: client.read("read8", address)
    objective = row(catalog, "25211add", 32, 0, "80802a1b")
    target = row(catalog, "25211add", 4, 41, "808007d9")
    resource = pointer(objective["resource_address"])
    for entry in (objective, target):
        if resolve(client, u(entry["resource_address"] + 0x104)) != entry["sensor_address"]:
            raise ValueError("resource-to-sensor link changed")
    header = [u(resource + offset) for offset in (0, 4, 8, 0x104)]
    if header[:3] != [0x80D5E2B8, 0x464, 0x80802993]:
        raise ValueError("F32 authored definition schema differs")
    if b(resource + 0x110) != 3:
        raise ValueError("owned public objective is not Phase3")
    waypoint = resource + 0x150
    reference = lambda address: [u(address), b(address + 4), client.read("read16", address + 6)]
    if b(waypoint) != 8 or u(waypoint + 0xC) != expected_map:
        raise ValueError("held Kind8/requested map differs")
    if reference(waypoint + 0x20) != [0x25211ADD, 4, 41]:
        raise ValueError("Moon concrete F4 target differs")
    null_reference = [0x811C9DC5, 255, 65535]
    if reference(resource + 0x114) != null_reference or reference(waypoint + 4) != null_reference:
        raise ValueError("parent/effective child source is not native-null")
    object_resource = pointer(target["resource_address"])
    object_header = [u(object_resource + offset) for offset in (0, 4, 8)]
    if object_header[0] != 0x80D5E3BC or object_header[2] != 0x808007DD:
        raise ValueError("concrete target resource header differs")
    context = pointer(u(0x01A1DC80))  # 0014b560/0014dcf4, not a guessed actor base.
    ordinal = u(context + 0x110C)
    if ordinal != 8:
        raise ValueError("native current-map context does not join exact admitted ordinal8")
    manager = pointer(u(0x01ADAB1C))
    count = u(manager)
    if not 1 <= count <= 8:
        raise ValueError("registered manager count outside allocated eight slots")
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
    if mode != 3:
        raise ValueError("Effective authored mode3 changed")
    style = pointer(u(0x01ADAB18))
    kind_flag = b(style + 8 * 10 + 0x19)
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
    if not all(math.isfinite(value) for value in position):
        raise ValueError("nonfinite waypoint position")
    return {"resource_address": f"{resource:08x}", "header": [f"{v:08x}" for v in header],
            "object_header": [f"{value:08x}" for value in object_header],
            "world_context": f"{context:08x}", "current_ordinal": ordinal,
            "current_map_projection": (ordinal >> 3) & 63, "waypoint_map": u(waypoint + 0xC),
            "waypoint": f"{waypoint:08x}", "effective_mode_raw": mode,
            "position": position, "manager": f"{manager:08x}",
            "registrations": registrations, "entry": f"{entry:08x}",
            "candidate_flag": flags[0], "map_or_source_match": flags[1],
            "kind8_candidate_flag": kind_flag, "style_pointer": f"{style:08x}",
            "candidate_rebuild_counter": u(entry + 0x420), "candidates": candidates,
            "selected_registration": [f"{u(manager + 0x2190):08x}", u(manager + 0x2194)],
            "this_registration_selected": [u(manager + 0x2190), u(manager + 0x2194)] == [handle, offset],
            "selected_candidate_hex": b"".join(u(manager + 0x21A0 + i).to_bytes(4, "big")
                                               for i in range(0, 0x80, 4)).hex(),
            "ui_array": f"{hud:08x}", "ui_records": output}


def require_marker_polarity(value, expected_present):
    if value["effective_mode_raw"] != 3:
        raise ValueError("marker polarity requires authored mode3")
    match = value["waypoint_map"] == value["current_map_projection"]
    if value["map_or_source_match"] != int(match):
        raise ValueError("native equality does not match exact current map")
    if expected_present:
        if match or len(value["candidates"]) != 1 or not value["this_registration_selected"] or not value["ui_records"]:
            raise ValueError("positive owned candidate/selected marker output is not ready")
    elif not match or value["candidates"]:
        raise ValueError("same-map mode3 candidate has not retired")


def cached_lifetime(value):
    # process_identity returns (PID, starttime). JSON preserves the integers but
    # decodes the pair as a list; restore that representation before comparison.
    process = value["process"]
    if (not isinstance(process, list) or len(process) != 2 or
            any(type(number) is not int or number <= 0 for number in process)):
        raise ValueError("cached process identity is not a positive PID/starttime pair")
    result = dict(value)
    result["process"] = tuple(process)
    return result


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--admission", type=Path, required=True)
    parser.add_argument("--definition-helper", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    parser.add_argument("--expected-map", type=int, choices=(1, 2), default=2)
    parser.add_argument("--cached", type=Path)
    args = parser.parse_args()
    if args.output.exists():
        raise ValueError("preserve prior evidence")
    if hashlib.sha256(args.definition_helper.read_bytes()).hexdigest() != HELPER_SHA:
        raise ValueError("qualified resource resolver helper changed")
    spec = importlib.util.spec_from_file_location("qualified_resolver", args.definition_helper)
    helper = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(helper)
    gate = json.loads(args.admission.read_text())
    if (not gate["checks_passed"] or gate["current"]["Index"] != 8 or gate["epoch"] != 0
            or gate["join"]["character_key_hex"] != "2000000021f35ec8"):
        raise ValueError("fresh exact owned admission differs")
    sys.path.insert(0, "/run/tools")
    from rpcs3ctl import PineClient
    from rpcs3_memory import relocation_lifetime, actor_snapshot
    from rpcs3_sensor_catalog import catalog
    from rpcs3_interaction_target import read_target
    from rpcs3_transition_state import verify_peer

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
    if binding["hardware_sha256"] != gate["scope"]["expect"]["hardware_sha256"]:
        raise ValueError("native player hardware does not join exact C03 membership")
    if args.cached:
        previous = json.loads(args.cached.read_text())
        if previous["admission_sha256"] != hashlib.sha256(args.admission.read_bytes()).hexdigest():
            raise ValueError("cached entry belongs to another admission")
        relocation_lifetime(client, expected=cached_lifetime(previous["lifetime"]))
        if binding != previous["player_binding"]:
            raise ValueError("cached entry belongs to another player binding")
        loaded = previous["qualified_catalog"]
    else:
        loaded = catalog(client)
    qualified_catalog = {"activity_registry": loaded["activity_registry"], "sensors": [
        row(loaded, "25211add", 32, 0, "80802a1b"),
        row(loaded, "25211add", 4, 41, "808007d9")]}
    if client.read("read16", 0x01A1DEC0) != qualified_catalog["activity_registry"]:
        raise ValueError("loaded activity registry changed")
    target_before = read_target(client, qualified_catalog["sensors"][1], 0x80D5E3BC)
    if (not target_before["sensed_has_live_entity"] or
            target_before["sensed_generation"] != gate["scope"]["expect"]["object_generation"]):
        raise ValueError("actual concrete target does not match admitted live generation")
    first = snapshot(client, loaded, helper.resolve, args.expected_map)
    second = snapshot(client, loaded, helper.resolve, args.expected_map)
    stable = ["resource_address", "header", "world_context", "current_ordinal", "waypoint",
              "effective_mode_raw", "waypoint_map", "position", "manager", "registrations", "entry",
              "kind8_candidate_flag", "style_pointer", "ui_array"]
    if any(first[key] != second[key] for key in stable):
        raise ValueError("native lifetime/registration changed during read")
    after = actor_snapshot(client, address)
    target_after = read_target(client, qualified_catalog["sensors"][1], 0x80D5E3BC)
    if target_before != target_after:
        raise ValueError("concrete target changed during read")
    if after["camera"]["camera_mode"] != 4:
        raise ValueError("camera changed during read")
    if binding != player_binding(client, lifetime, gate["join"]["character_key_hex"]):
        raise ValueError("owned player/character binding changed during read")
    if client.read("read16", 0x01A1DEC0) != qualified_catalog["activity_registry"]:
        raise ValueError("loaded activity registry changed during read")
    relocation_lifetime(client, expected=lifetime)
    verify_peer(28012, lifetime["process"][0])
    result = {"started_unix": started, "finished_unix": time.time(), "mode": "read-only",
              "admission_sha256": hashlib.sha256(args.admission.read_bytes()).hexdigest(),
              "lifetime": lifetime, "actor_before": before, "actor_after": after,
              "player_binding": binding,
              "activity_registry": loaded["activity_registry"], "before": first, "after": second,
              "qualified_catalog": qualified_catalog,
              "target_before": target_before, "target_after": target_after,
              "limit": "Two sequential bounded snapshots; originals and actual S05 are separate evidence."}
    with args.output.open("x") as stream:
        json.dump(result, stream, indent=2)
        stream.write("\n")
    print(json.dumps(result))


if __name__ == "__main__":
    main()
