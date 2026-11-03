"""Read owned F1 placement inputs, registered regions and first member position.

Region instances, installed definitions and actors are separate namespaces.
No guest calls, input, memory writes, safe-floor or universal-alive inference.
"""

import argparse
from collections import Counter
import importlib.util
import json
from pathlib import Path
import struct
import time


HERE = Path(__file__).resolve().parent
KEY = "cbf226c5"
ABSENT = 0xFFFFFFFF
CONFIGS = {31: 0x8108E426}
DEFINITIONS = {31: "8108e366"}


def load(name, path):
    spec = importlib.util.spec_from_file_location(name, path)
    result = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(result)
    return result


COMMON = load("placement_common006", HERE.parent / "ai-objective-reference003/read_reference005.py")
INSTALLED = load("placement_installed192", HERE.parent.parent / "presentation/P12-direct-wrapper-read192.py")


from candidate_content244 import ContentIdentityError, CoherenceRace, current_content, require_same_content


def regions(client, resource, source, read):
    """245210/163fd8/1640c4: owned list, full handle and installed record."""
    head = client.read("read32", resource + 0x338)
    handle, seen, result = head, set(), []
    expected = source["regions"]
    while handle != ABSENT:
        COMMON.require(handle not in seen and len(seen) < len(expected),
                       "region list cycle or declared bound exceeded")
        seen.add(handle)
        body = COMMON.resolve_handle(client, handle)
        pair = read.words(body + 4, 2)
        identity = read.words(body + 0x24, 2)
        COMMON.require(identity[0] == handle, "registered region full generation changed")
        allocation = INSTALLED.resource(read, pair[0])
        definition = INSTALLED.pointer((allocation["resolved"] + pair[1]) & ABSENT, 144)
        raw = b"".join(word.to_bytes(4, "big") for word in read.words(definition, 36))
        matches = [row for row in expected if raw.hex() == row["raw_hex"]]
        COMMON.require(matches, "installed region differs from exact authored donor")
        row = matches[0]
        mask = client.read("read32", body + 0x90)
        result.append(dict(handle=handle, address=body, source_pair=pair, raw_hex=raw.hex(),
                           definition=definition, source_offsets=[m["offset"] for m in matches],
                           position=row["position"], radius=row["radius"], extent=row["extent"],
                           flags_hex=row["flags_hex"], match_hash=row["match_hash"], cache_mask=mask,
                           cache_slot0_words=client.read_many([
                               ("read32", body + 0x0C), ("read32", body + 0x10)])))
        handle = identity[1]
    COMMON.require(len(result) == len(expected), "registered region count differs from source")
    COMMON.require(Counter(row["raw_hex"] for row in result)
                   == Counter(row["raw_hex"] for row in expected), "registered region multiset differs")
    # The list and every full-generation link must still refer to these same
    # region instances. Mutable cache bits are returned, never a type/owner guard.
    COMMON.require(client.read("read32", resource + 0x338) == head,
                   "registered region list changed during observation")
    for index, row in enumerate(result):
        following = result[index + 1]["handle"] if index + 1 < len(result) else ABSENT
        COMMON.require(client.read_many([("read32", row["address"] + 0x24),
                                         ("read32", row["address"] + 0x28)])
                       == [row["handle"], following], "registered region generation/link changed")
    return result


def require_member_links(before, after):
    diagnostic = dict(members_before=before, members_after=after)
    identity_keys = ("member", "member_token", "actor_handle", "owner")
    identities = lambda value: [tuple(member[key] for key in identity_keys) for member in value["targets"]]
    if (identities(before) != identities(after) or before["member_count"] != after["member_count"]
            or before["unresolved"] != after["unresolved"]):
        error = ContentIdentityError("full squad/member identity changed across complete content read")
        error.diagnostic = diagnostic
        raise error
    link_keys = ("actor_address", "entity_address", "entity_flags")
    links = lambda value: [tuple(member[key] for key in link_keys) for member in value["targets"]]
    if links(before) != links(after):
        error = CoherenceRace("member backing/flags changed across complete content read")
        error.diagnostic = diagnostic
        raise error


def require_member_content(member, target):
    if target["entity_flags"] != int(member["entity_flags"], 16):
        error = CoherenceRace("member entity flags changed before content bracket")
        error.diagnostic = dict(member_before=member, content_after=target)
        raise error


def sample(client, binding, *, process_identity, verify_peer, living_reader,
           player_snapshot, cache_snapshot, read_squad, source):
    started = time.time()
    process = tuple(binding["process"])

    def context():
        COMMON.require(process_identity() == process, "owned native process changed")
        verify_peer(28012, process[0])
        COMMON.require(client.query_string("uuid") == COMMON.UUID
                       and client.status()["status"] == "running", "native build/status changed")
        outer = client.read("read32", 0x01ABC8AC)
        COMMON.require(0x10000 <= outer < 0x70000000 - 0x94 and outer % 4 == 0,
                       "Current root unsupported")
        COMMON.require(client.read("read32", outer + 0x90) == 32, "Finale Current32 required")
        player = living_reader.living(client, binding["guardian"],
                                      player_snapshot=player_snapshot, cache_snapshot=cache_snapshot)
        COMMON.require({key: player[key] for key in living_reader.PLAYER_KEYS}
                       == binding["player_identity"], "player/body/selected character changed")
        return outer, player

    outer, player = context()
    read = INSTALLED.Read(client)
    for span in source["native_spans"]:
        raw = b"".join(word.to_bytes(4, "big") for word in read.words(int(span["start_va"], 16), span["bytes"] // 4))
        COMMON.require(raw.hex() == span["hex"], "native placement source changed")
    guards, entries = [], {}

    def guarded(address, count):
        values = client.read_many([("read32", address + 4 * i) for i in range(count)])
        COMMON.require(len(values) == count, "incomplete native metadata")
        guards.append((address, values))
        return values

    for index in CONFIGS:
        entry = dict(binding["entries"][str(index)])
        COMMON.require((entry["key"], entry["variant"], entry["index"], entry["auth_schema"], entry["sense_schema"])
                       == (KEY, 1, index, "8080071e", "80800357"), "foreign donor sensor")
        root = COMMON.resolve_handle(client, entry["resource_handle"])
        resource = COMMON.arena(root + entry["component_offset"], 0x3E4)
        COMMON.require(guarded(resource, 3) == [CONFIGS[index], 0x3E4, 0x808005A7],
                       "F1 source/header changed")
        compact = guarded(resource + 0x10, 1)[0]
        data, stride = guarded(0x01A1D588, 2)
        COMMON.require(0 < stride <= 1 << 20, "component metadata stride unsupported")
        metadata = COMMON.arena(data + (compact & 0x1FFF) * stride, 0x18)
        COMMON.require(guarded(metadata + 0x14, 1) == [entry["resource_handle"]],
                       "F1 full generation changed")
        sensor_handle = guarded(resource + 0x104, 1)[0]
        COMMON.require(sensor_handle == entry["sensor_handle"], "sensor full generation changed")
        sensor = COMMON.resolve_handle(client, sensor_handle)
        COMMON.require(guarded(sensor, 4) == [int(KEY, 16), 0x01000000 | index, 0x80800357, 0x8080071E]
                       and guarded(sensor + 0x3C, 1) == [entry["activity"]]
                       and entry["activity"] == binding["entries"]["31"]["activity"],
                       "F1 sensor identity/activity changed")
        COMMON.require(not client.read("read8", sensor + 0x15), "initial authority pending")
        entry.update(resource_address=resource, sensor_address=sensor)
        entries[index] = entry
    entry = entries[31]
    sensor, resource = entry["sensor_address"], entry["resource_address"]
    bank_root = guarded(0x01917100, 3)
    offset = guarded(sensor + 0x28, 1)[0]
    bank = client.read("read16", sensor + 0x2C)
    COMMON.require(bank <= 1024 and 0 < bank_root[2] <= 4096, "authority bank/stride unsupported")
    bank_address = INSTALLED.pointer((0x01917100 + bank_root[0] + bank * bank_root[2]) & ABSENT, 0x34)
    authority_address = COMMON.arena((guarded(bank_address + 0x30, 1)[0] + offset) & ABSENT, 0x7C)
    authority_words = client.read_many([("read32", authority_address + 4 * i) for i in range(31)])
    COMMON.require(len(authority_words) == 31, "incomplete F1 authority")
    blob = b"".join(word.to_bytes(4, "big") for word in authority_words)
    authority = COMMON.authority(blob)
    lists = {str(index): regions(client, entries[index]["resource_address"],
                                source["definitions"][DEFINITIONS[index]], read)
             for index in CONFIGS}
    members = read_squad(client, entry)
    # current_target resolves the entity's content-resource root, not an
    # engine cUnit. Check the exact selected immutable template for each bound
    # member; owner bits are never reused as another pool's index.
    selection = authority["MemberSelection"][0]
    COMMON.require(selection in (0, 1), "only declared candidate arrays0/1 required")
    expected_template = 0x810964DF if selection == 0 else 0x81096219
    content = []
    for member in members["targets"]:
        target = current_content(client, member["owner"], (0x810964DF, 0x81096219),
                                 member["entity_address"])
        actual_template = target["definition"]
        require_member_content(member, target)
        COMMON.require(target["entity"] == member["entity_address"],
                       "selected member content belongs to another entity")
        content.append(dict(member_token=member["member_token"], owner=member["owner"],
                            expected_template=f"{expected_template:08x}",
                            actual_template=f"{actual_template:08x}",
                            selected_template_matches=actual_template == expected_template, target=target))
    cached_generation = client.read("read32", resource + 0x108)
    clock = guarded(0x01AB6710, 1)[0]
    INSTALLED.pointer(clock, 0x20)
    tick = client.read("read32", clock + 12)
    label = client.read("read32", 0x0189B33C)
    after_outer, after_player = context()
    COMMON.require(after_outer == outer, "Current root changed")
    for address, expected in guards:
        COMMON.require(client.read_many([("read32", address + 4 * i) for i in range(len(expected))]) == expected,
                       "source/owner/generation metadata changed")
    COMMON.require(client.read("read16", sensor + 0x2C) == bank, "authority bank changed")
    for item in content:
        final_target = current_content(client, item["owner"], int(item["actual_template"], 16),
                                       item["target"]["entity"])
        require_same_content(item["target"], final_target)
    final_members = read_squad(client, entry)
    require_member_links(members, final_members)
    read.recheck()  # Installed definition/table observations are source guards.
    if client.read_many([("read32", authority_address + 4 * i) for i in range(31)]) != authority_words:
        raise CoherenceRace("F1 authority changed during observation")
    return dict(start_unix=started, end_unix=time.time(), process=list(process), guardian=binding["guardian"],
                living=player, living_after=after_player, entries=entries, authority=authority,
                authority_raw_hex=blob.hex(), authority_address=authority_address,
                cached_generation=cached_generation, generation_applied=cached_generation == authority["Generation"],
                region_lists=lists, member_positions=members, selected_member_content=content, tick=tick, completed_buffer_sequence=label >> 16,
                raw_installed_reads=read.retained, writes=0, guest_calls=0,
                limit="Registered-region/cache and full-owned member positions only; no navpoint/vector decoder or safe-floor/alive assertion.")


def dependencies(character):
    from rpcs3_assist_probe import player_snapshot, process_identity
    from rpcs3_squad_targets import read_squad
    from rpcs3_transition_state import verify_peer
    from rpcs3_vitals import snapshot as cache_snapshot
    living = load("placement_living010", HERE.parent / "ai-objective-reference003/object-timer-reader010.py")
    living.CHARACTER = int(character, 16)
    return dict(process_identity=process_identity, verify_peer=verify_peer, living_reader=living,
                player_snapshot=player_snapshot, cache_snapshot=cache_snapshot, read_squad=read_squad,
                source=json.loads((HERE / "source004.json").read_text()))


def main():
    from rpcs3ctl import PineClient
    from rpcs3_sensor_catalog import catalog
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--pid", type=int, required=True)
    parser.add_argument("--character", required=True)
    parser.add_argument("--binding", type=Path)
    parser.add_argument("--output", type=Path, required=True)
    parser.add_argument("--prepare", type=Path)
    args = parser.parse_args()
    deps = dependencies(args.character)
    client = PineClient(28012)
    if args.binding:
        binding = json.loads(args.binding.read_text())
    else:
        process = deps["process_identity"]()
        COMMON.require(process[0] == args.pid, "selected owned PID differs")
        _, guardian = deps["player_snapshot"](client)
        living = deps["living_reader"].living(client, guardian,
                                            player_snapshot=deps["player_snapshot"],
                                            cache_snapshot=deps["cache_snapshot"])
        loaded = catalog(client)
        entries = {}
        for index in CONFIGS:
            candidates = [dict(row) for row in loaded["sensors"]
                          if (row["key"], row["variant"], row["index"]) == (KEY, 1, index)]
            COMMON.require(len(candidates) == 1, "one exact source F1 binding required")
            entry = candidates[0]
            base = COMMON.resolve_handle(client, entry["resource_handle"])
            entry["component_offset"] = entry["resource_address"] - base
            COMMON.require(0 <= entry["component_offset"] <= 0x10000, "component offset unsupported")
            entry["sensor_handle"] = client.read("read32", entry["resource_address"] + 0x104)
            entries[str(index)] = entry
        binding = dict(pid=args.pid, process=list(process), guardian=guardian, character=args.character,
                       entries=entries,
                       player_identity={key: living[key] for key in deps["living_reader"].PLAYER_KEYS})
    COMMON.require(binding["pid"] == args.pid and binding["character"] == args.character,
                   "selected process/character binding differs")
    try:
        result = sample(client, binding, **deps)
    except Exception as error:
        with args.output.open("x") as output:
            json.dump(dict(qualified=False, error=str(error), diagnostic=getattr(error, "diagnostic", None),
                           writes=0, guest_calls=0), output, indent=2)
            output.write("\n")
        raise
    with args.output.open("x") as output:
        json.dump(dict(qualified=True, **result), output, indent=2)
        output.write("\n")
    if args.prepare:
        state = result["authority"]
        COMMON.require(result["generation_applied"] and state["Generation"] == 1
                       and state["DesiredMemberCounts"] == [1] and state["MemberSelection"][0] == 0
                       and state["AIObjective"] == dict(Registry=int(KEY, 16), Family=3, Index=4)
                       and state["Unknown68"] == 8 and state["ObjectiveAttachment"] == 5,
                       "normal applied generation1 selection0 follow-up configuration required")
        binding["captured_authority"] = state
        with args.prepare.open("x") as output:
            json.dump(binding, output, indent=2)
            output.write("\n")


if __name__ == "__main__":
    main()
