#!/usr/bin/env python3
"""Read the exact held Marshal's materialized source and base-method cache.

Private read-only canary. Uses the existing owned-player, weapon and component
probes. It sends no input, guest call or write and never changes a failed guard.
"""

import argparse
import json
import math
from pathlib import Path
import struct
import time

from read_owned_stat_source import PRIMARY, sample as sample_world
from rpcs3_ammo_pickups import checked_pointer
from rpcs3_assist_probe import resolve_component
from rpcs3_memory import actor_snapshot, discover_actor_address
from rpcs3_transition_state import UUID, verify_peer
from rpcs3_vitality_assist import discover_owned_component
from rpcs3_weapon_ammo import SELECTOR_DEFINITION, SELECTOR_SCHEMA, read_weapons
from rpcs3ctl import PineClient


def float_value(word):
    value = struct.unpack(">f", struct.pack(">I", word))[0]
    if not math.isfinite(value) or value < 0:
        raise RuntimeError("invalid nonnegative rating observation")
    return value


def read_fields(client, provider, item, state, owner, provider_handle, item_handle,
                state_handle):
    """Read only the source-qualified fields of three exact components."""
    guards = []

    def words(address, count):
        checked_pointer(address, count * 4)
        values = client.read_many([("read32", address + i * 4) for i in range(count)])
        guards.append((address, values))
        return values

    headers = {}
    for name, address, definition, definition_schema, handle in (
        ("provider", provider, 0x80AABD1D, 0x80802202, provider_handle),
        ("item", item, 0x80AA2C93, 0x808023CD, item_handle),
        ("state", state, 0x80A6A09D, 0x80AAB32B, state_handle),
    ):
        header = words(address, 8)
        if (header[0], header[2], header[5], header[7]) != (
                definition, definition_schema, handle, owner):
            raise RuntimeError("exact component definition/owner/generation differs: " + name)
        headers[name] = header

    # Header +8 is the definition-view schema, not the actual runtime class.
    # Getter 00039f40 returns item +20. Its +18 key and +318 float are below.
    item_key_words = words(item + 0x38, 2)
    item_key = (item_key_words[0] << 32) | item_key_words[1]
    if item_key != PRIMARY:
        raise RuntimeError("materialized component key differs from the held Marshal")
    item_rating = words(item + 0x338, 1)[0]
    adjustment = words(state + 0x3BC, 1)[0]
    configured_reference = words(state + 0x844, 5)
    expected_reference = [0x80802207, 100, state_handle, 0, 0x80AAB32A]
    if configured_reference != expected_reference:
        raise RuntimeError("held weapon method reference is not the qualified root method100")

    relative = words(provider + 0x80, 1)[0]
    if relative != 20:
        raise RuntimeError("unsupported provider relative configuration binding")
    configuration = provider + 0x80 + relative
    # Full 152-byte serialized region is source-qualified independently of the
    # resource-pool slot stride and native fixed descriptor size.
    config_words = words(configuration, 38)
    count = config_words[0]
    if not 1 <= count <= 2:
        raise RuntimeError("unsupported native base-method count")
    references = [config_words[1 + i * 5:6 + i * 5] for i in range(count)]
    if references.count(expected_reference) != 1:
        raise RuntimeError("base-method cache does not uniquely bind the held weapon method100")
    output_words = words(provider + 0x4C, 12)
    cache_word = words(provider + 0x7C, 1)[0]
    mode = cache_word >> 24
    if mode not in (0, 1, 2, 3):
        raise RuntimeError("unsupported provider cache state")
    result = {
        "component_headers": headers,
        "item_runtime_key": f"{item_key:016x}",
        "item_materialized_base": item + 0x20,
        "item_rating_address": item + 0x338,
        "item_rating_word": f"{item_rating:08x}",
        "item_rating": float_value(item_rating),
        "weapon_adjustment_word": f"{adjustment:08x}",
        "weapon_configured_method_reference": configured_reference,
        "provider_configuration": configuration,
        "provider_configuration_words": config_words,
        "provider_base_method_references": references,
        "provider_output_address": provider + 0x4C,
        "provider_output_words": output_words,
        "provider_rating_word": f"{output_words[7]:08x}",
        "provider_rating": float_value(output_words[7]),
        "provider_cache_state": mode,
        "provider_cache_state_word": f"{cache_word:08x}",
        "item_and_provider_rating_equal": item_rating == output_words[7],
    }
    return result, guards


def verify_guards(client, guards):
    for address, expected in guards:
        actual = client.read_many([("read32", address + i * 4)
                                   for i in range(len(expected))])
        if actual != expected:
            raise RuntimeError("bound component value or generation changed during observation")


def source_fields(result):
    return {key: value for key, value in result.items() if key != "timestamp"}


def current_player(client, expected_owner=None):
    # The existing read-only actor probe supports Tower's following camera.
    # Its social reference, nearby camera and generation guards stay intact.
    actor = actor_snapshot(client, discover_actor_address(client))
    owner = client.read("read32", actor["address"] - 0x90 + 0xC)
    if owner == 0xFFFFFFFF or (expected_owner is not None and owner != expected_owner):
        raise RuntimeError("current player owner changed")
    return actor, owner


def sample(client, expected_pid):
    before = sample_world(client)
    actor, player_owner = current_player(client)
    selector_pid, selector = discover_owned_component(
        client, player_owner, SELECTOR_DEFINITION, SELECTOR_SCHEMA)
    if selector_pid != expected_pid:
        raise RuntimeError("selector differs from the current owned player")
    selector_handle = client.read("read32", selector + 0x14)
    weapons = read_weapons(client, player_owner, selector_handle)
    primary = next(row for row in weapons["weapons"] if row["slot"] == 0)
    if not primary["equipped"] or primary["definition"] != "80a6a09d":
        raise RuntimeError("equipped Primary is not the source-qualified Marshal state")
    owner, state_handle = primary["weapon_owner"], primary["state_handle"]
    state = resolve_component(client, state_handle)
    provider_pid, provider = discover_owned_component(
        client, owner, 0x80AABD1D, 0x80802202)
    item_pid, item = discover_owned_component(client, owner, 0x80AA2C93, 0x808023CD)
    if {provider_pid, item_pid} != {expected_pid}:
        raise RuntimeError("component discoveries differ from the owned emulator")
    provider_handle = client.read("read32", provider + 0x14)
    item_handle = client.read("read32", item + 0x14)
    result, guards = read_fields(client, provider, item, state, owner,
                                 provider_handle, item_handle, state_handle)
    for handle, address in ((provider_handle, provider), (item_handle, item),
                            (state_handle, state)):
        if resolve_component(client, handle) != address:
            raise RuntimeError("component compacted during observation")
    verify_guards(client, guards)
    current_player(client, player_owner)
    after = sample_world(client)
    if source_fields(before) != source_fields(after):
        raise RuntimeError("World, owned vector or materialized player source changed")
    return {
        "timestamp": time.time(), "world_source": before,
        "player_owner": player_owner, "weapon_owner": owner,
        "actor": actor, "weapon_snapshot": weapons,
        "provider_address": provider, "provider_handle": provider_handle,
        "item_address": item, "item_handle": item_handle,
        "state_address": state, "state_handle": state_handle,
        **result,
        "player_and_item_rating_equal": (
            before["materialized_attack_rating_word"] == result["item_rating_word"]),
        "all_component_and_source_readbacks_held": True,
        "scope": "Unchanged equipped Primary source/method-cache observation only. Active slot is recorded; no firing, active-weapon or visible damage result.",
    }


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--pid", required=True, type=int)
    parser.add_argument("--port", type=int, default=28012)
    parser.add_argument("--output", required=True, type=Path)
    args = parser.parse_args()
    if args.pid <= 0 or args.output.exists():
        parser.error("require a positive owned PID and a new output path")
    verify_peer(args.port, args.pid)
    client = PineClient(port=args.port)
    if client.query_string("uuid") != UUID or client.status()["status"] != "running":
        raise RuntimeError("require the exact supported running executable")
    result = sample(client, args.pid)
    if client.query_string("uuid") != UUID or client.status()["status"] != "running":
        raise RuntimeError("game lifecycle changed during observation")
    verify_peer(args.port, args.pid)
    with args.output.open("x") as stream:
        stream.write(json.dumps({"pid": args.pid, "uuid": UUID, **result}, indent=2) + "\n")
    print(json.dumps(result, indent=2))


if __name__ == "__main__":
    main()
