#!/usr/bin/env python3
"""Read one owned F12 token provider through its native entity chain."""
import argparse
import json
from pathlib import Path
import sys
import time


sys.path.insert(0, "/run/tools")
from rpcs3_assist_probe import player_snapshot, process_identity
from rpcs3_interaction_target import UUID
from rpcs3_sensor_catalog import catalog
from rpcs3_transition_state import verify_peer
from rpcs3ctl import PineClient


def read_tokens(client, actor, owner, entry, character, expected_tokens):
    """Follow 00158110 and require the exact primary controller/provider join."""
    if (entry["key"], entry["variant"], entry["index"], entry["sense_schema"], entry["auth_schema"]) != (
            "4786c0e0", 12, 5, "80802c30", "808022a5"):
        raise RuntimeError("wrong player sensor namespace")
    if entry["initial_pending"] or entry["update_pending"]:
        raise RuntimeError("player controller authority is pending")

    def words(address, count):
        return client.read_many([("read32", address + index * 4) for index in range(count)])

    def u(address):
        return client.read("read32", address)

    if u(0x018DEFCC) != 0x01AAD590 or u(0x01AAD590) != 0x80800952:
        raise RuntimeError("loaded Hash callback selector differs from qualified source")
    # 00158110 receives a player row. The transform row is a different class;
    # its +50 is a real asset handle and is not this getter's receiver.
    roots = client.read_many([("read32", address) for address in (0x01A1D714, 0x01A1D728, 0x01A1D72C)])
    mapping, players, stride = roots
    if (stride != 0x1B0 or not 0x60000000 <= players < 0x68000000
            or mapping % 4 or not 0x30000000 <= mapping < 0x68000000 - 0x58):
        raise RuntimeError("unsupported player mapping namespace")
    handles = words(mapping + 8, 20)
    matches = [index for index, handle in enumerate(handles) if handle == owner]
    if len(matches) != 1:
        raise RuntimeError("owned unit has no unique native player row")
    index, = matches
    row = players + index * stride
    if client.read("read64", row + 0x18) != character or u(row + 0x54) != owner:
        raise RuntimeError("native player row has another character or full unit owner")
    player_resource_handle = u(row + 0x50)

    def resolve_player_resource(handle):
        # This qualified F12 runtime resource is positive. Keep asset-bank
        # arithmetic and generic component header assumptions out of this path.
        if not 0 <= handle < 0x80000000 or handle != entry["resource_handle"]:
            raise RuntimeError("player identifier source is not the exact F12 resource")
        manager = u(0x01896D50)
        table = u(manager) + ((handle >> 13) & 0x3FF) * 64
        data, size, mask = [u(table + offset) for offset in (0x10, 0x30, 0x34)]
        if not 0x60000000 <= data < 0x68000000 or not 0 < size <= 1 << 20:
            raise RuntimeError("unsupported exact player resource pool")
        slot = data + (handle & 0x1FFF) * size
        if not 0x60000000 <= slot < 0x68000000 - 12:
            raise RuntimeError("player resource slot outside qualified arena")
        resource = (slot - (u(slot + 8) & mask)) & 0xFFFFFFFF
        if not 0x60000000 <= resource < 0x68000000 - 0x1B8 or resource % 16:
            raise RuntimeError("player resource root outside qualified arena")
        if words(resource, 3) != [0x80CD0D12, 0x27C, 0x8080295E] or u(resource + 0x14) != 0x80802236 or u(resource + 0x1C) != handle:
            raise RuntimeError("source-pinned player class or full resource handle changed")
        return resource

    player_resource = resolve_player_resource(player_resource_handle)
    provider_handle, provider_offset = words(player_resource + 0x13C, 2)
    provider_resource = resolve_player_resource(provider_handle)
    if provider_handle != entry["resource_handle"] or provider_offset > 0x10000:
        raise RuntimeError("identifier provider is not the exact primary F12 resource")
    provider = provider_resource + provider_offset
    resource, sensor = entry["resource_address"], entry["sensor_address"]
    if provider != resource + 0x180:
        raise RuntimeError("native provider does not join the F12 authority cache")
    sensor_handle = u(resource + 0x104)
    sensor_header = words(sensor, 4)
    if sensor_header != [0x4786C0E0, 0x0C000005, 0x80802C30, 0x808022A5]:
        raise RuntimeError("primary controller header changed")
    if client.read("read8", sensor + 0x15) or client.read("read8", sensor + 0x42):
        raise RuntimeError("primary controller dispatch is pending")
    cache = words(resource + 0x144, 0x74 // 4)
    cache_character = (cache[15] << 32) | cache[16]
    count = cache[18]
    if count > 8 or cache_character != character:
        raise RuntimeError("provider count or full character binding differs")
    values = cache[19:19 + count]
    if values != expected_tokens or client.read("read64", provider) != character or u(provider + 0x0C) != count:
        raise RuntimeError("native counted tokens differ from actual player authority")
    if (words(resource + 0x144, 0x74 // 4) != cache or words(sensor, 4) != sensor_header
            or u(resource + 0x104) != sensor_handle or u(row + 0x54) != owner
            or client.read("read64", row + 0x18) != character or words(mapping + 8, 20) != handles
            or roots != client.read_many([("read32", address) for address in (0x01A1D714, 0x01A1D728, 0x01A1D72C)])
            or u(row + 0x50) != player_resource_handle
            or words(player_resource + 0x13C, 2) != [provider_handle, provider_offset]
            or resolve_player_resource(player_resource_handle) != player_resource
            or resolve_player_resource(provider_handle) != provider_resource):
        raise RuntimeError("owned token chain changed within the observation")
    return dict(player_row=row, player_index=index, player_resource=player_resource,
                player_resource_handle=player_resource_handle, provider_resource=provider_resource,
                provider_handle=provider_handle, provider_offset=provider_offset, provider=provider,
                character_key=f"{cache_character:016x}", token_count=count, tokens=values,
                authority_cache_words=cache,
                non_token_authority_words=cache[:18] + cache[27:],
                sensor_handle=sensor_handle, sensor_header=sensor_header,
                selector_slot=0x01AAD590, selector=0x80800952)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--pid", required=True, type=int)
    parser.add_argument("--start-ticks", required=True, type=int)
    parser.add_argument("--guardian", required=True, type=lambda value: int(value, 0))
    parser.add_argument("--character", required=True, type=lambda value: int(value, 0))
    parser.add_argument("--tokens", required=True, help="JSON array from the actual F12 authority receipt")
    parser.add_argument("--binding", type=Path)
    parser.add_argument("--output", required=True, type=Path)
    args = parser.parse_args()
    expected = json.loads(args.tokens)
    if (not isinstance(expected, list) or len(expected) > 8
            or any(type(token) is not int or not 0 <= token <= 0xFFFFFFFF for token in expected)):
        raise RuntimeError("explicit bounded u32 token list required")
    identity = process_identity()
    if identity != (args.pid, args.start_ticks):
        raise RuntimeError("owned emulator process changed")
    verify_peer(28012, args.pid)
    client = PineClient(28012)
    if client.query_string("uuid") != UUID:
        raise RuntimeError("wrong game executable")
    actor, owner = player_snapshot(client, args.guardian)
    director = client.read("read32", 0x01ABC8AC)
    if client.read("read32", director + 0x90) != 152:
        raise RuntimeError("not the qualified Refinery Current")
    if args.binding:
        entry = json.loads(args.binding.read_text())["entry"]
    else:
        entry, = [item for item in catalog(client)["sensors"]
                  if (item["key"], item["variant"], item["index"]) == ("4786c0e0", 12, 5)]
    native = read_tokens(client, actor, owner, entry, args.character, expected)
    after_actor, after_owner = player_snapshot(client, args.guardian)
    after_native = read_tokens(client, after_actor, after_owner, entry, args.character, expected)
    if (process_identity() != identity or owner != after_owner or native != after_native
            or client.read("read32", 0x01ABC8AC) != director
            or client.read("read32", director + 0x90) != 152):
        raise RuntimeError("owned token binding changed across observation")
    result = dict(time=time.time(), pid=args.pid, start_ticks=args.start_ticks, guardian=owner,
                  current=152, player=actor, player_after=after_actor, entry=entry, native=native,
                  qualified=True, limits="Read-only exact owned token-cache join; prompt behavior requires independent original images and original S05.")
    with args.output.open("x") as output:
        json.dump(result, output, indent=2)
        output.write("\n")
    print(json.dumps(dict(output=str(args.output), qualified=True, tokens=native["tokens"])))


if __name__ == "__main__":
    main()
