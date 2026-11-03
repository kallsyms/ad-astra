#!/usr/bin/env python3
"""Prepare or sample SABER scalar and exact owned controller profile; no guest writes.

Run inside the owned custom RPCS3 container beside the standard tools. Full
catalog/component discovery happens only during prepare, before publication.
"""

import argparse
import json
import math
import os
from pathlib import Path
import struct
import sys
import time

sys.path.insert(0, "/run/tools")

from read_selected_profile201 import (
    COMPONENT as CE_COMPONENT, DEFINITION as CE_DEFINITION,
    SelectedProfileReader, sample_with_selected_profile,
)

from read_command_buffer078 import (
    CommandBufferReader, require_dispatch_baseline,
)

from read_scalar002 import (
    ScalarReader, ActorPending, IncoherentRead, COMPONENT, DEFINITION, ENTITY, stable_actor,
)

UUID = "PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a"
SENSOR = [0xD420FC29, 0x02000038, 0x808005D9, 0x80800868]



def current_content_target(client, owner, definition):
    """Discard a failed final entity/resource coherence bracket; accept no failed guard."""
    from rpcs3_mission_target import current_target
    try:
        return current_target(client, owner, definition)
    except RuntimeError as error:
        if str(error) != "target moved during observation":
            raise
        raise IncoherentRead(str(error)) from error


def words(client, address, count):
    return client.read_many([("read32", address + 4 * i) for i in range(count)])


def resolve_resource(client, handle):
    """0020f878..c4: signed pool selection and unsigned32 subtraction."""
    if not 0 <= handle < 0xFFFFFFFF:
        raise RuntimeError("invalid native resource handle")
    root = client.read("read32", 0x01896D50)
    if not 0x10000 <= root < 0x80000000 - 4:
        raise RuntimeError("invalid native resource root")
    tables = client.read("read32", root)
    if not 0x10000 <= tables < 0x80000000 - 0x100000:
        raise RuntimeError("invalid native resource root")
    # srawi precedes srwi/or/and. High-bit definition references therefore
    # select a wider table range than positive runtime resource handles.
    signed_handle = handle if handle < 0x80000000 else handle - 0x100000000
    shifted = (signed_handle >> 13) & 0xFFFFFFFF
    table_index = shifted & ((shifted >> 18) | 0x3FF)
    table = tables + table_index * 64
    data = client.read("read32", table + 0x10)
    size, mask = words(client, table + 0x30, 2)
    if not 0x10000 <= data < 0x80000000 or not 0 < size <= 1 << 20:
        raise RuntimeError("invalid native resource table")
    slot = data + (handle & 0x1FFF) * size
    if not 0x10000 <= slot < 0x80000000 - 12:
        raise RuntimeError("native resource slot outside address space")
    value = (slot - (client.read("read32", slot + 8) & mask)) & 0xFFFFFFFF
    if not 0x10000 <= value < 0x80000000 or value % 4:
        raise RuntimeError("native resource storage is invalid")
    return value


class SelectedController:
    """Keep exact handles/slot identities; resolve fresh storage per bracket."""

    def __init__(self, client, sensor=None, expected=None):
        self.client = client
        index = client.read("read16", 0x01A1DEC0)
        header = words(client, 0x01917100, 3)
        offset, _, stride = header
        if not 0 < index <= 1024 or not 0 < stride <= 4096:
            raise RuntimeError("invalid selected registry")
        pointer = 0x01917100 + offset + index * stride + 0x30
        registry = client.read("read32", pointer)
        if not 0x10000 <= registry < 0x80000000 - 0x80000:
            raise RuntimeError("invalid selected registry storage")
        count = client.read("read32", registry + 4)
        if not 0 < count <= 64:
            raise RuntimeError("invalid selected key count")
        if expected is None:
            matches = [(i, words(client, registry + 8 + i * 20, 3)) for i in range(count)]
            matches = [(i, row) for i, row in matches if row[2] == 0xD420FC29]
            if len(matches) != 1 or sensor is None:
                raise RuntimeError("exact SABER registry is missing or ambiguous")
            key_index, key = matches[0]
            size, start, _ = key
            if not 56 < size <= 8192 or start + size > 16384:
                raise RuntimeError("invalid SABER controller span")
            slot = words(client, registry + 0x510 + 28 * (start + 56), 3)
            if slot[0] != sensor["resource_handle"]:
                raise RuntimeError("catalog and selected controller slot differ")
            expected = dict(index=index, header=header, count=count, key_index=key_index,
                            key=key, slot=slot)
        key, slot = expected["key"], expected["slot"]
        if (expected["index"] != index or expected["header"] != header or expected["count"] != count
                or not 0 <= expected["key_index"] < count or len(key) != 3 or len(slot) != 3
                or key[2] != 0xD420FC29 or not 56 < key[0] <= 8192 or key[1] + key[0] > 16384
                or not 0 <= slot[1] < 1 << 20):
            raise RuntimeError("binding does not match the current bounded registry")
        self.expected = expected

    def read(self):
        client, saved = self.client, self.expected
        index = client.read("read16", 0x01A1DEC0)
        header = words(client, 0x01917100, 3)
        if index != saved["index"] or header != saved["header"]:
            raise RuntimeError("activity registry identity changed")
        pointer = 0x01917100 + header[0] + index * header[2] + 0x30
        registry = client.read("read32", pointer)
        if not 0x10000 <= registry < 0x80000000 - 0x80000:
            raise RuntimeError("invalid selected registry storage")
        key_address = registry + 8 + saved["key_index"] * 20
        if client.read("read32", registry + 4) != saved["count"] or words(client, key_address, 3) != saved["key"]:
            raise RuntimeError("selected controller key changed")
        slot_address = registry + 0x510 + 28 * (saved["key"][1] + 56)
        if words(client, slot_address, 3) != saved["slot"]:
            raise RuntimeError("selected controller resource handle changed")
        handle, offset, _ = saved["slot"]
        resource = resolve_resource(client, handle) + offset
        if not 0x30000000 <= resource < 0x68000000 - 0x178:
            raise RuntimeError("controller storage outside qualified heaps")
        sensor_handle = client.read("read32", resource + 0x104)
        sensor = resolve_resource(client, sensor_handle)
        if not 0x10000 <= sensor < 0x80000000 - 0x44:
            raise RuntimeError("sensor storage outside address space")
        prefix = words(client, resource, 3)
        if prefix[0] != 0x80CC2001 or prefix[2] != 0x80800904 or words(client, sensor, 4) != SENSOR:
            raise RuntimeError("SABER controller source identity changed")
        generation = client.read("read32", resource + 0x108)
        actor_handle = client.read("read32", resource + 0x174)
        retired = client.read("read8", resource + 0x14C)
        initial = bool(client.read("read8", sensor + 0x15))
        dirty = bool(client.read("read8", sensor + 0x42))
        actors, stride = words(client, 0x01A1E168, 2)
        if (actor_handle in (0, 0xFFFFFFFF) or generation <= 0 or retired
                or stride != 0x28E0 or not 0x60000000 <= actors < 0x68000000):
            raise RuntimeError("actor allocation table changed")
        actor = actors + (actor_handle & 8191) * stride
        if not 0x60000000 <= actor < 0x68000000 - 0x34:
            raise RuntimeError("actor allocation outside qualified heap")
        actual, owner = words(client, actor + 0x2C, 2)
        if actual != actor_handle:
            raise RuntimeError("actor allocation generation changed")
        target = current_content_target(client, owner, ENTITY)
        body_word = client.read("read32", resource + 0x144)
        body = struct.unpack(">f", struct.pack(">I", body_word))[0]
        if not math.isfinite(body) or body <= 0:
            raise RuntimeError("bound actor no longer has a positive body operand")
        if (client.read("read32", pointer) != registry or words(client, slot_address, 3) != saved["slot"]
                or resolve_resource(client, handle) + offset != resource
                or client.read("read32", resource + 0x104) != sensor_handle
                or resolve_resource(client, sensor_handle) != sensor
                or words(client, resource, 3) != prefix or words(client, sensor, 4) != SENSOR
                or client.read("read32", resource + 0x108) != generation
                or client.read("read32", resource + 0x174) != actor_handle
                or words(client, actor + 0x2C, 2) != [actor_handle, owner]):
            raise RuntimeError("fixed actor changed during observation")
        return dict(owner=owner, unit_handle=target["unit_handle"], definition=ENTITY,
                    actor_handle=actor_handle, generation=generation, retired=retired,
                    initial_pending=initial, update_pending=dirty,
                    resource_handle=handle, sensor_handle=sensor_handle,
                    resource_address=resource, sensor_address=sensor,
                    resource_prefix=prefix, body_word=body_word)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("action", choices=("prepare", "sample"))
    parser.add_argument("--pid", type=int, required=True)
    parser.add_argument("--start-ticks", type=int, required=True)
    parser.add_argument("--guardian", type=lambda s: int(s, 0), required=True)
    parser.add_argument("--binding", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    parser.add_argument("--seconds", type=float, default=45)
    args = parser.parse_args()
    if args.output.exists() or not 0 < args.seconds <= 90:
        raise RuntimeError("fresh output and bounded read duration required")
    from rpcs3ctl import PineClient
    from rpcs3_assist_probe import process_identity, player_snapshot, resolve_component
    from rpcs3_transition_state import verify_peer
    client = PineClient(28012)

    def context():
        verify_peer(28012, args.pid)
        if (process_identity() != (args.pid, args.start_ticks) or client.status()["status"] != "running"
                or client.query_string("uuid") != UUID or client.query_string("id") != "NPUB31202"
                or client.query_string("game-version") != "01.24"):
            raise RuntimeError("owned process/executable changed")
        outer = client.read("read32", 0x01ABC8AC)
        if client.read("read32", outer + 0x90) != 40:
            raise RuntimeError("native Current40 is required")
        player, owner = player_snapshot(client, args.guardian)
        if client.read("read32", 0x01ABC8AC) != outer:
            raise RuntimeError("world changed during player observation")
        return dict(pid=args.pid, start_ticks=args.start_ticks, guardian=owner, current=40, player=player)

    first = context()
    if args.action == "prepare":
        if args.binding.exists():
            raise RuntimeError("fresh binding output required")
        from rpcs3_sensor_catalog import catalog
        rows = [row for row in catalog(client)["sensors"]
                if row["key"] == "d420fc29" and row["variant"] == 2 and row["index"] == 56]
        if len(rows) != 1:
            raise RuntimeError("one exact initialized fixed controller required")
        controller = SelectedController(client, sensor=rows[0])
        actor = controller.read()
        stable_actor(actor)
        from rpcs3_vitality_assist import discover_owned_component
        found_pid, component = discover_owned_component(client, actor["owner"], COMPONENT, DEFINITION)
        if found_pid != args.pid:
            raise RuntimeError("emulator changed during scalar discovery")
        handle = client.read("read32", component + 0x14)
        binding = dict(context={k: first[k] for k in ("pid", "start_ticks", "guardian", "current")},
                       registry=controller.expected, actor=actor, scalar_handle=handle)
    else:
        binding = json.loads(args.binding.read_text())
        if binding["context"] != {k: first[k] for k in ("pid", "start_ticks", "guardian", "current")}:
            raise RuntimeError("binding belongs to another process/player/world")
        controller = SelectedController(client, expected=binding["registry"])

    last_actor = {}

    def guarded_actor():
        context()
        actor = controller.read()
        keys = ("owner", "unit_handle", "definition", "actor_handle", "generation")
        if (any(actor[key] != binding["actor"][key] for key in keys)
                or actor["resource_prefix"] != binding["actor"]["resource_prefix"]
                or actor["sensor_handle"] != binding["actor"]["sensor_handle"]):
            raise RuntimeError("bound fixed actor lifetime changed")
        last_actor.clear()
        last_actor.update(actor)
        return actor

    reader = ScalarReader(client, resolve_component, guarded_actor,
                          binding["scalar_handle"], binding["actor"]["owner"])
    dispatch = CommandBufferReader(client, resolve_resource, guarded_actor,
                                   binding["registry"], binding.get("dispatch"))
    if args.action == "prepare":
        try:
            found_pid, ce = discover_owned_component(client, binding["actor"]["owner"],
                                                      CE_COMPONENT, CE_DEFINITION)
            if found_pid != args.pid:
                raise RuntimeError("emulator changed during exact CE discovery")
            binding["selected_profile_handle"] = client.read("read32", ce + 0x14)
        except Exception as error:
            args.output.write_text(json.dumps(dict(status="refused_before_field",
                stage="exact_owned_CE_discovery", context=first, actor=binding["actor"],
                error=str(error)), indent=2) + chr(10))
            raise
    profile = SelectedProfileReader(client, resolve_resource, guarded_actor, current_content_target,
                                    binding["selected_profile_handle"],
                                    binding.get("selected_profile_binding"))
    if args.action == "prepare":
        try:
            sample = sample_with_selected_profile(reader, dispatch, profile)
            require_dispatch_baseline(sample)
        except Exception as error:
            args.output.write_text(json.dumps(dict(status="refused_before_field",
                context=first, error=str(error), dispatch_diagnostic=dispatch.diagnostic,
                profile_diagnostic=profile.diagnostic), indent=2) + "\n")
            raise
        binding["dispatch"] = dispatch.expected
        binding["selected_profile_binding"] = profile.expected
        if sample["value"] != 0:
            raise RuntimeError("new fixture scalar is not its authored zero baseline")
        args.binding.write_text(json.dumps(binding, indent=2) + "\n")
        args.output.write_text(json.dumps(dict(context=first, sample=sample), indent=2) + "\n")
        return
    end = time.monotonic() + args.seconds
    process_fields = Path("/proc/self/stat").read_text().rsplit(")", 1)[1].split()
    process_record = dict(pid=os.getpid(), start_ticks=int(process_fields[19]),
                          output=str(args.output), script=Path(__file__).name)
    (args.output.parent / "sampler-process.json").write_text(json.dumps(process_record) + "\n")
    consecutive_misses = 0
    with args.output.open("x") as output:
        while time.monotonic() < end and not args.output.with_suffix(".stop").exists():
            try:
                sample = dict(status="sample", **sample_with_selected_profile(reader, dispatch, profile))
                sample["controller"] = dict(last_actor)
                sample["player_context"] = context()
                consecutive_misses = 0
            except (ActorPending, IncoherentRead) as error:
                # Discard only this read. No field command is issued/retried.
                consecutive_misses += 1
                sample = dict(status="unqualified_read", time=time.time(), reason=str(error),
                              dispatch_diagnostic=dispatch.diagnostic,
                              dispatch_brackets=getattr(error, "dispatch_brackets", None),
                              profile_diagnostic=profile.diagnostic)
            output.write(json.dumps(sample) + "\n")
            output.flush()
            if consecutive_misses >= 8:
                raise RuntimeError("eight consecutive incoherent/pending reads; sampler stopped")
            time.sleep(.05)


if __name__ == "__main__":
    main()
