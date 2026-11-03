#!/usr/bin/env python3
"""Read the fixed Crota Inside cache, source and owned solo candidate only."""
import argparse
import json
from pathlib import Path
import sys
import time

import read_crota_volume_source as volume
import read_crota_volume_membership as membership
from read_lair_player_reference import read_player_candidates

FILTER = ("f72adf7f", 33, 94)
HOLDER = ("f72adf7f", 24, 54)
PLAYER = ("24c67333", 12, 4)


def key(entry):
    return entry["key"], entry["variant"], entry["index"]


def read_filter(client, entry):
    if key(entry) != FILTER or entry["auth_schema"] != "80800750" or entry["sense_schema"] is not None:
        raise RuntimeError("wrong exact F33 controller")
    resource, sensor = entry["resource_address"], entry["sensor_address"]
    header = volume.words(client, resource, 3)
    if not 0x2A0 <= header[1] <= 0x10000:
        raise RuntimeError("F33 extent does not bound the known authority cache")
    if volume.words(client, sensor, 4) != [0xF72ADF7F, 0x2100005E, 0xFFFFFFFF, 0x80800750]:
        raise RuntimeError("F33 controller header changed")
    linked = volume.resource(client, client.read("read32", resource + 0x104))
    if linked["address"] != sensor:
        raise RuntimeError("F33 resource/controller link changed")
    pending_before = [client.read("read8", sensor + offset) for offset in (0x15, 0x42)]
    cache = volume.words(client, resource + 0x110, 0x190 // 4)
    first, second = resource + 0x120, resource + 0x150
    predicates = dict(count=cache[0], first_selector=client.read("read32", first),
                      first_operation=client.read("read8", first + 0x10),
                      second_selector=client.read("read32", second),
                      second_operation=client.read("read8", second + 0x10),
                      inside=client.read("read8", second + 0x11),
                      reference=[client.read("read32", second + 0x14),
                                 client.read("read8", second + 0x18),
                                 client.read("read16", second + 0x1A)])
    pending_after = [client.read("read8", sensor + offset) for offset in (0x15, 0x42)]
    if any(value not in (0, 1) for value in pending_before + pending_after):
        raise RuntimeError("F33 pending flags outside Boolean domain")
    held = list(cache)
    held[20] &= 0xFF00FFFF  # Only the second predicate's Inside byte.
    result = dict(entry=entry, header=header, sensor_link=linked, cache_words=cache,
                  non_inside_cache_words=held, predicates=predicates,
                  pending=any(pending_before + pending_after),
                  pending_before=pending_before, pending_after=pending_after)
    if result["pending"]:
        return result
    if (predicates["count"], predicates["first_selector"], predicates["first_operation"],
            predicates["second_selector"], predicates["second_operation"], predicates["reference"]) != (
            2, 0x808008F2, 0, 0x8080046E, 1, [0x446CBBEE, 58, 7]):
        raise RuntimeError("held Player/Volume vector or reference changed")
    if predicates["inside"] not in (0, 1):
        raise RuntimeError("Inside outside its Boolean domain")
    if (cache[20] >> 16) & 255 != predicates["inside"]:
        result["pending"] = True
        result["unready_reason"] = "Inside application straddled the compact cache read"
    return result


def read_callbacks(client):
    registry = volume.pointer(client.read("read32", 0x01AA4858), "predicate callback registry")
    count = client.read("read32", registry)
    if not 1 <= count <= 32:
        raise RuntimeError("predicate callback count outside retained domain")
    rows = [volume.words(client, registry + 4 + index * 8, 2) for index in range(count)]
    found = []
    for selector, expected in [(0x808008F2, 0x002868D8), (0x8080046E, 0x00286D48)]:
        match, = [row for row in rows if row[0] == selector]
        opd = volume.pointer(match[1], "predicate callback OPD")
        if client.read("read32", opd) != expected:
            raise RuntimeError("predicate callback differs from exact native source")
        found.append(dict(selector=selector, opd=opd, code=expected))
    return dict(registry=registry, count=count, selected=found)


def read_player_cache(client, entry, candidates, character):
    resource = volume.pointer(entry["resource_address"], "owned primary F12 resource")
    header = volume.words(client, resource, 3)
    if header[2] != 0x8080295E or not 0x1B8 <= header[1] <= 0x10000:
        raise RuntimeError("owned F12 class/extent differs from the known authority setter")
    handle = client.read("read32", candidates["player_row"] + 0x50)
    if handle != entry["resource_handle"] or volume.resource(client, handle)["address"] != resource:
        raise RuntimeError("owned player row does not join exact primary F12 resource")
    cache = volume.words(client, resource + 0x144, 0x74 // 4)
    if (cache[15] << 32) | cache[16] != character or cache[18] > 8:
        raise RuntimeError("F12 full character or counted token extent changed")
    return dict(entry={name: value for name, value in entry.items() if name not in ("initial_pending", "update_pending")},
                header=header, handle=handle, authority_cache_words=cache)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    for name in ("pid", "start-ticks", "guardian", "character"):
        parser.add_argument("--" + name, required=True, type=lambda value: int(value, 0))
    parser.add_argument("--inside", required=True, choices=(0, 1), type=int)
    parser.add_argument("--output", required=True, type=Path)
    args = parser.parse_args()
    if args.output.exists() or not args.output.parent.is_dir() or args.output.is_symlink():
        raise RuntimeError("exclusive output in an existing owned evidence directory required")
    sys.path.insert(0, "/run/tools")
    from rpcs3_assist_probe import player_snapshot, process_identity
    from rpcs3_interaction_target import UUID
    from rpcs3_memory import pose_snapshot
    from rpcs3_sensor_catalog import catalog
    from rpcs3_transition_state import verify_peer
    from rpcs3ctl import PineClient
    result = dict(time=time.time(), pid=args.pid, start_ticks=args.start_ticks,
                  guardian=args.guardian, character=f"{args.character:016x}",
                  expected_inside=bool(args.inside), qualified=False, observations=[])
    try:
        identity = (args.pid, args.start_ticks)
        if process_identity() != identity:
            raise RuntimeError("owned emulator lifetime changed")
        verify_peer(28012, args.pid)
        client = PineClient(28012)
        if (client.query_string("uuid"), client.query_string("id"), client.query_string("game-version")) != (UUID, "NPUB31202", "01.24"):
            raise RuntimeError("wrong game executable")

        def snapshot():
            observation = {}
            result["observations"].append(observation)
            actor, owner = player_snapshot(client, args.guardian)
            observation.update(player=actor, guardian=owner, camera=pose_snapshot(client))
            director = volume.pointer(client.read("read32", 0x01ABC8AC), "director")
            current = client.read("read32", director + 0x90)
            observation.update(director=director, current=current)
            if owner != args.guardian or current != 0:
                raise RuntimeError("owned Guardian or Crota Current 0 changed")
            survey = catalog(client)
            selected = {}
            for target, auth, sense in [(FILTER, "80800750", None), (HOLDER, "8080065c", "8080048a"), (PLAYER, "808022a5", "80802c30")]:
                entry, = [item for item in survey["sensors"] if key(item) == target]
                if entry["auth_schema"] != auth or entry["sense_schema"] != sense:
                    raise RuntimeError("held Crota source/schema changed")
                selected[str(target)] = entry
            observation["entries"] = {name: {field: value for field, value in entry.items()
                                                if field not in ("initial_pending", "update_pending")}
                                      for name, entry in selected.items()}
            observation["other_authority_pending"] = any(entry["initial_pending"] or entry["update_pending"]
                                                          for name, entry in selected.items() if name != str(FILTER))
            observation["candidates"] = read_player_candidates(client, owner, args.character)

            def member_context():
                if process_identity() != identity:
                    raise RuntimeError("owned process changed during membership conversion")
                _, now_owner = player_snapshot(client, args.guardian)
                now_director = client.read("read32", 0x01ABC8AC)
                if now_owner != owner or now_director != director or client.read("read32", now_director + 0x90) != 0:
                    raise RuntimeError("owned Guardian/map changed during membership conversion")
                candidates = read_player_candidates(client, owner, args.character)
                if candidates != observation["candidates"]:
                    raise RuntimeError("owned solo candidate changed during membership conversion")
                return dict(process=list(identity), guardian=now_owner, director=now_director, current=0, candidates=candidates)

            def member_read(c, source_snapshot, output):
                membership.inspect(c, owner, source_snapshot, member_context, output)

            contact_identity = None
            for attempt in range(3):
                try:
                    observed_volume = volume.observe(client, survey, member_read)
                    if contact_identity is not None:
                        current_identity = {name: observed_volume["before"][name] for name in contact_identity}
                        if current_identity != contact_identity:
                            raise RuntimeError("source/physical identity changed after contact read race")
                    observation["volume"] = observed_volume
                    break
                except volume.ContactReadUnready as error:
                    result.setdefault("contact_unready_reads", []).append(error.observation)
                    fixed = {name: error.observation[name] for name in
                             ("regular", "volume", "physical_handle", "physical", "contacts_pointer")}
                    if contact_identity is not None and fixed != contact_identity:
                        raise RuntimeError("source/physical identity changed during contact read retries")
                    contact_identity = fixed
                    if (process_identity() != identity or player_snapshot(client, args.guardian)[1] != owner
                            or client.read("read32", director + 0x90) != 0):
                        raise RuntimeError("ownership/current changed during contact read race")
                    if attempt == 2:
                        raise
                    time.sleep(.02)
            observation["player_authority"] = read_player_cache(client, selected[str(PLAYER)], observation["candidates"], args.character)
            observation["callbacks"] = read_callbacks(client)
            observation["filter"] = read_filter(client, selected[str(FILTER)])
            return observation

        before, after = snapshot(), snapshot()
        def held(value):
            held = json.loads(json.dumps({name: item for name, item in value.items()
                                         if name not in ("filter", "player", "camera", "other_authority_pending")}))
            held["volume"] = volume.stable_observation(held["volume"])
            held["volume"]["membership_stable"] = None
            for state in (held["volume"]["before"], held["volume"]["after"]):
                state["membership"] = dict(state["membership"])
                state["membership"]["member"] = None
            return held
        if held(before) != held(after) or process_identity() != identity:
            raise RuntimeError("owned source, volume, contact metadata or solo candidate changed within observation")
        f, g = before["filter"], after["filter"]
        if f["non_inside_cache_words"] != g["non_inside_cache_words"]:
            raise RuntimeError("non-Inside F33 cache changed within observation")
        member_ready = all(value["volume"]["membership_stable"]
                           and all(value["volume"][side]["membership"]["qualified"]
                                   and value["volume"][side]["membership"]["member"]
                                   for side in ("before", "after")) for value in (before, after))
        ready = (member_ready and not before["other_authority_pending"] and not after["other_authority_pending"]
                 and not f["pending"] and not g["pending"] and f == g
                 and g["predicates"]["inside"] == args.inside)
        result.update(qualified=True, ready=ready, before=before, after=after, current=0,
                      limit="Read-only source/cache qualification. Native comparison-key membership is independently derived; no visible Shielded or Guardian-ID equivalence claim.")
    except Exception as error:
        result["refusal"] = type(error).__name__ + ": " + str(error)
        if isinstance(error, volume.VolumeSourceUnready):
            result["volume_unready"] = error.observation
    with args.output.open("x") as stream:
        json.dump(result, stream, indent=2)
        stream.write("\n")
    print(json.dumps(dict(output=str(args.output), qualified=result["qualified"], ready=result.get("ready", False), refusal=result.get("refusal"))))
    return 0 if result["qualified"] else 1


if __name__ == "__main__":
    raise SystemExit(main())
