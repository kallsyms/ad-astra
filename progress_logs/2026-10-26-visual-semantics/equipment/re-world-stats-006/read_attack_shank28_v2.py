"""Read only the exact prepared F2:28 Shank and its scaling provider.

No input, guest calls, memory writes, treatment, target adoption or retries.
The controller/body contracts reuse the accepted actor readers. This reader
adds the exact entity export to the previously qualified provider +4c getter.
"""

import argparse
import hashlib
import json
import math
from pathlib import Path
import struct
import time

from rpcs3_assist_probe import player_snapshot, process_identity, resolve_component
from rpcs3_enemy_vitality import EnemyProbe, damage_contract
from rpcs3_sensor_catalog import catalog
from rpcs3_transition_state import UUID, verify_peer
from rpcs3_vitality_assist import discover_owned_component
from rpcs3ctl import PineClient


TAGS = Path("/run/evidence/source-tags/attack-shank")
SOURCE_ROSTER = Path(__file__).with_name("shank-controller-source-roster.json")


def provider_values(words):
    if len(words) != 12:
        raise RuntimeError("provider description extent differs")
    classification = (words[8] >> 8) & 255
    if classification != 2:
        raise RuntimeError("target is not the reviewed classification-2 scaling context")
    values = [struct.unpack(">f", struct.pack(">I", value))[0] for value in words[4:8]]
    if any(not math.isfinite(value) for value in values):
        raise RuntimeError("nonfinite target rating input")
    rating = values[1] if values[1] > 0 else values[0]
    if not 0 < rating <= 100:
        raise RuntimeError("target rating lies outside the reviewed installed scale")
    return dict(classification=classification, raw_rating_inputs=values,
                effective_target_rating=rating)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--pid", required=True, type=int)
    parser.add_argument("--guardian", required=True, type=lambda value: int(value, 0))
    parser.add_argument("--expected-owner", type=lambda value: int(value, 0))
    parser.add_argument("--require-full-body", action="store_true")
    parser.add_argument("--output", required=True, type=Path)
    args = parser.parse_args()
    if args.output.exists():
        parser.error("require an unused output")
    identity = process_identity()
    if identity[0] != args.pid:
        raise RuntimeError("tracked owned PID differs")
    client = PineClient(28012)

    def words(address, count):
        return client.read_many([("read32", address + index * 4) for index in range(count)])

    def context():
        verify_peer(28012, args.pid)
        if process_identity() != identity or client.query_string("uuid") != UUID or (
                client.status()["status"] != "running"):
            raise RuntimeError("owned emulator lifetime differs")
        outer = client.read("read32", 0x01ABC8AC)
        if client.read("read32", outer + 0x90) != 152:
            raise RuntimeError("exact native Refinery Current 152 required")
        player_snapshot(client, args.guardian)

    context()
    roster = json.loads(SOURCE_ROSTER.read_text())["controllers"]
    if set(roster) != {"28", "29", "30", "31", "33", "34", "35", "36"}:
        raise RuntimeError("source controller roster differs")
    entity = TAGS / "80cd0482_ref-80800734_type-10_subtype-00.bin"
    damage = TAGS / "80cd0489_ref-80800861_type-10_subtype-00.bin"
    for path, expected in ((entity, "d86999640e3dd77ec90d695941f2f64a90a4915d83f7c48e4adff60431e2a659"),
                           (damage, "8fb0c08108f74121ef22e46e954e96968f0825503af8621cc3e53e69b33e0c4f")):
        if hashlib.sha256(path.read_bytes()).hexdigest() != expected:
            raise RuntimeError("manifest-qualified Shank source differs")
    contract = damage_contract(entity, damage)
    entries = catalog(client)["sensors"]
    result = dict(timestamp=time.time(), pid=args.pid, starttime=identity[1],
                  guardian=args.guardian, targets={}, writes=0)
    guards = []
    try:
        for index in ("28",):
            context()
            matches = [entry for entry in entries if entry["key"] == "4c63792c"
                       and entry["variant"] == 2 and entry["index"] == int(index)]
            if len(matches) != 1:
                raise RuntimeError("exact source F2 controller is not unique")
            entry = matches[0]
            if entry["initial_pending"] or entry["activity"] != 19 or (
                    entry["sense_schema"], entry["auth_schema"]) != ("808005d9", "80800868"):
                raise RuntimeError("controller scene/schema/readiness differs")
            resource, sensor = entry["resource_address"], entry["sensor_address"]
            header = words(resource, 3)
            expected = [0x4C63792C, 0x02000000 | int(index), 0x808005D9, 0x80800868]
            if header != roster[index]["header"] or words(sensor, 4) != expected:
                raise RuntimeError("exact source controller identity differs")
            generation = client.read("read32", resource + 0x108)
            if generation != 1 or client.read("read8", resource + 0x14D) != 1:
                raise RuntimeError("fresh generation 1 has not been processed")
            handle = client.read("read32", resource + 0x174)
            actors, stride = words(0x01A1E168, 2)
            result["allocation"] = dict(index=28, resource=resource, sensor=sensor,
                                        header=header, received_generation=generation,
                                        actor_handle=handle, actor_table=actors,
                                        actor_stride=stride)
            if handle == 0xFFFFFFFF or stride != 0x28E0 or not 0x60000000 <= actors < 0x68000000:
                raise RuntimeError("source actor has no supported current allocation")
            actor = actors + (handle & 8191) * stride
            allocated, owner = words(actor + 0x2C, 2)
            if allocated != handle or owner == 0xFFFFFFFF:
                raise RuntimeError("fixed actor allocation generation differs")
            if index == "28" and args.expected_owner is not None and owner != args.expected_owner:
                raise RuntimeError("selected target owner differs; no replacement adoption")
            probe = EnemyProbe(client, 28012, args.pid, owner, contract)
            body = probe.read()
            if args.require_full_body and any(body["fractions"][offset] != 1 for offset in (
                    contract["body"], contract["pools"] + contract["body"])):
                raise RuntimeError("a prepared Shank already has Body damage")
            result["targets"][index] = dict(owner=owner, fixed_actor_handle=handle,
                                            received_generation=generation, body=body)
            guards.extend([(resource, header), (sensor, expected),
                           (resource + 0x108, [generation]), (resource + 0x174, [handle]),
                           (actor + 0x2C, [handle, owner])])
        if set(result["targets"]) != {"28"}:
            raise RuntimeError("the exact selected Shank was not qualified")
        owner = result["targets"]["28"]["owner"]
        actor, _ = player_snapshot(client, args.guardian)
        target_entity = result["targets"]["28"]["body"]["target"]["entity"]
        position_words = words(target_entity + 0x90, 3)
        position = [struct.unpack(">f", struct.pack(">I", word))[0]
                    for word in position_words]
        origin = actor["camera"]["position"]
        if any(not math.isfinite(value) or abs(value) >= 10000 for value in position):
            raise RuntimeError("selected target position is outside the guarded unit layout")
        result["selected_geometry"] = dict(camera_origin=origin, target_position=position,
                                            distance_m=math.dist(origin, position))
        pid, provider = discover_owned_component(client, owner, 0x80AABD1D, 0x80802202)
        header = words(provider, 8)
        handle = header[5]
        if pid != args.pid or (header[0], header[2], header[7]) != (
                0x80AABD1D, 0x80802202, owner) or resolve_component(client, handle) != provider:
            raise RuntimeError("target provider source/owner/generation differs")
        output = words(provider + 0x4C, 12)
        result["selected_provider"] = dict(address=provider, handle=handle, header=header,
            output_words=output, **provider_values(output))
        guards.extend([(provider, header), (provider + 0x4C, output)])
        for address, expected in guards:
            if words(address, len(expected)) != expected:
                raise RuntimeError("source allocation/provider changed during observation")
        context()
        result["status"] = "qualified_read_only"
    except Exception as error:
        result.update(status="refused_no_write_or_retry", error=str(error))
        raise
    finally:
        with args.output.open("x") as stream:
            stream.write(json.dumps(result, indent=2) + "\n")
    print(json.dumps({"output": str(args.output), "selected_owner": owner,
                      "targets": len(result["targets"]), "writes": 0}, indent=2))


if __name__ == "__main__":
    main()
