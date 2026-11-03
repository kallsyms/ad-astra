#!/usr/bin/env python3
"""Establish one ordinary deployment source/clock before real Ghost input."""
import argparse
import json
from pathlib import Path
import time

import read_moon_capture as reader
import moon_capture_filter_context as filter_context
import read_crota_volume_source as resources
import player_filter_source_reader as players
from rpcs3_sensor_catalog import catalog
from rpcs3_vitality_assist import discover_owned_component


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--output-dir", type=Path, required=True)
    parser.add_argument("--character", type=lambda value: int(value, 0), required=True)
    args = parser.parse_args()
    args.output_dir.mkdir(exist_ok=False)
    process = reader.process_identity()
    reader.verify_peer(28012, process[0])
    client = reader.PineClient(28012)
    if client.query_string("uuid") != reader.UUID:
        raise RuntimeError("wrong owned game executable")
    def retain(stage, **values):
        with (args.output_dir / "setup-observations.jsonl").open("a") as out:
            out.write(json.dumps(dict(stage=stage, time=time.time(), **values)) + "\n")

    player, guardian = reader.player_snapshot(client)
    director = client.read("read32", 0x01ABC8AC)
    if client.read("read32", director + 0x90) != 8:
        raise RuntimeError("not actual Moon Current 8")
    sensors = catalog(client)
    entry, = [entry for entry in sensors["sensors"]
              if (entry["key"], entry["variant"], entry["index"]) == ("25211add", 4, 41)]
    filter_bindings = filter_context.qualify_with_journal(
        client, sensors["sensors"], resources.resource, retain)
    candidate = players.read_player_candidates(client, guardian, args.character)
    selectors = players.read_selectors(client)
    with (args.output_dir / "filter-context.json").open("x") as out:
        json.dump(filter_bindings, out, indent=2)
        out.write("\n")
    retain("filter-allocations-qualified", context=filter_bindings, candidates=candidate, selectors=selectors)
    target = reader.read_target(client, entry, 0x80D5E3BC)
    owner = int(target["entity_handle"], 16)
    retain("before-discovery", player=player, guardian=guardian, process=process)
    began = time.monotonic()
    try:
        pid, component = discover_owned_component(client, owner, 0x80AA856A, 0x808028FB)
    except BaseException as error:
        retain("discovery-rejected", duration=time.monotonic() - began, error=repr(error))
        raise
    discovery_seconds = time.monotonic() - began
    retain("discovery-complete", duration=discovery_seconds, pid=pid, component=component)
    try:
        after_discovery, after_owner = reader.player_snapshot(client)
    except BaseException as error:
        retain("after-discovery-player-rejected", duration=discovery_seconds, error=repr(error))
        raise
    retain("after-discovery", player=after_discovery, guardian=after_owner,
           before=player, duration=discovery_seconds)
    if pid != process[0] or after_owner != guardian or reader.process_identity() != process:
        raise RuntimeError("discovery changed process or owned player")
    handle = client.read("read32", component + 0x14)

    # This is ordinary interaction setup, not the measured pose freeze.
    # Require a coherent owner/contact read with matching short-interval pose
    # after discovery. Never compare poses across the expensive discovery or
    # call an arrival observation with nonzero velocity stationary.
    deadline = time.monotonic() + 2
    while True:
        before, before_owner = reader.player_snapshot(client)
        current = client.read("read32", director + 0x90)
        retain("before-readiness", player=before, guardian=before_owner, current=current)
        if before_owner != guardian or reader.process_identity() != process or current != 8:
            raise RuntimeError("post-discovery owner/scene changed")
        try:
            observed = reader.read_capture(client, entry, handle, owner, target["sensed_generation"],
                                           108000, expected_held=True)
        except reader.CaptureObservationUnready as error:
            retain("readiness-unready", player=before, guardian=before_owner, native=error.sample)
            if time.monotonic() >= deadline:
                raise RuntimeError("post-discovery source readiness deadline expired")
            time.sleep(0.05)
            continue
        except BaseException as error:
            retain("readiness-rejected", player=before, guardian=before_owner,
                   native=getattr(error, "sample", None), error=repr(error))
            raise
        after, after_guardian = reader.player_snapshot(client)
        after_current = client.read("read32", director + 0x90)
        retain("after-readiness", before=before, after=after, guardian_before=before_owner,
               guardian_after=after_guardian, native=observed, current=after_current)
        if (reader.process_identity() != process or after_guardian != guardian or after_current != 8):
            raise RuntimeError("post-discovery owner/scene changed during qualification")
        if any(before[key] != after[key] for key in ("position", "angles", "quaternion")):
            if time.monotonic() >= deadline:
                raise RuntimeError("post-discovery pose readiness deadline expired")
            time.sleep(0.05)
            continue
        break
    observed.update(process=list(process), guardian=guardian, player=after, player_before=before,
                    player_after=after, qualified=True, qualification_time=time.time(),
                    discovery_seconds=discovery_seconds, player_before_discovery=player,
                    player_after_discovery=after_discovery,
                    discovery="Read-only discovery precedes the eligible post-discovery source observation.",
                    pose_limit="Setup motion is retained; measured pose guards begin after real Ghost acknowledgement.")
    qualification = dict(process=list(process), guardian=guardian, player=after, character_key=args.character,
                         occurrence=observed["native"]["revision"],
                         defense_reset_revision=observed["native"]["reset_revision"] + 1,
                         current=8, source_key="25211add:4:41")
    for name, value in [("held-native.json", observed), ("binding.json", dict(entry=entry)),
                        ("qualification.json", qualification)]:
        with (args.output_dir / name).open("x") as out:
            json.dump(value, out, indent=2)
            out.write("\n")
    print(json.dumps(dict(output_dir=str(args.output_dir), component_handle=handle,
                         configured_fixed=observed["native"]["configured_fixed"],
                         occurrence=qualification["occurrence"], qualified=True)))


if __name__ == "__main__":
    main()
