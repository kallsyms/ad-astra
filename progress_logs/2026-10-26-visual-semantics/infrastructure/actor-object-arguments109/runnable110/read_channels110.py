#!/usr/bin/env python3
"""Observe only the source-qualified Cayde car-b top door in Current8.

Prepare may use the existing bounded component discovery once. Sampling follows
the saved full handles and selected registry slot, resolving storage afresh.
There are no writes, guest calls, controller actions, or heap scans in sampling.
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

UUID = "PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a"
KEY, INDEX = 0x9D6D5F70, 46
CONFIG, PHYSICAL = 0x80CC0EEE, 0x80CC0F04
SENSOR = [KEY, 0x0400002E, 0x80800387, 0x808007D9]
PREFIX = [PHYSICAL, 0x4B4, 0x808025E3]
CHANNELS = ((0x78, 0x80, 0x3E0, 0x3E4),
            (0x2D8, 0x2E0, 0x3E8, 0x3EC),
            (0x190, 0x198, 0x3F0, 0x3F4))
LEGACY_CODE = {0x005BBECC: 0x80D9001C, 0x005BBED0: 0x54C7EDBA,
        0x005BBED4: 0x54C606FE, 0x005BBEDC: 0x7C63382E,
        0x005BC010: 0x807903F4, 0x005BC020: 0x939903F4,
        0x005BC030: 0x7C1D1800, 0x005BC048: 0x4BFFE3C1}


# Exact source109 canonical/boot-equal per-channel register and branch anchors.
CODE = {6012656: 950009856, 6012668: 1622671360, 6012744: 1662713856, 6012748: 2080708608, 6012752: 1098973212, 6012780: 996147201, 6012784: 2428044260, 6012792: 2080643072, 6012796: 1082196024, 6012812: 1667563520, 6012848: 996147201, 6012856: 1662648320, 6012860: 2082347008, 6012864: 1082195984, 6012872: 2480473068, 6012876: 1668939776, 6012884: 2082412544, 6012888: 1082196024, 6012904: 1665466368, 6012952: 1082195984, 6012964: 1668808704, 6012972: 748355584, 6012996: 1661272064, 6013036: 1099300888, 6008384: 2158166236, 6008500: 2289959104, 6008668: 2158166276, 6008784: 2289959104}


class CoherenceRead(RuntimeError):
    """Discard a torn read; never return it as a qualified observation."""


def words(client, address, count):
    return client.read_many([("read32", address + 4 * i) for i in range(count)])


def resolve_resource(client, handle):
    """Exact 0020f878 signed-bank arithmetic; definitions use their own domain."""
    if not isinstance(handle, int) or not 0 <= handle < 0xFFFFFFFF:
        raise RuntimeError("invalid resource handle")
    root = client.read("read32", 0x01896D50)
    if not 0x10000 <= root < 0x80000000 - 4:
        raise RuntimeError("invalid resource root")
    tables = client.read("read32", root)
    if not 0x10000 <= tables < 0x80000000 - 0x100000:
        raise RuntimeError("invalid resource table")
    signed = handle if handle < 0x80000000 else handle - 0x100000000
    shifted = (signed >> 13) & 0xFFFFFFFF
    table = tables + (shifted & ((shifted >> 18) | 0x3FF)) * 64
    data = client.read("read32", table + 0x10)
    size, mask = words(client, table + 0x30, 2)
    if not 0x10000 <= data < 0x80000000 or not 0 < size <= 1 << 20:
        raise RuntimeError("invalid resource pool")
    slot = data + (handle & 0x1FFF) * size
    if not 0x10000 <= slot < 0x80000000 - 12:
        raise RuntimeError("invalid resource slot")
    value = (slot - (client.read("read32", slot + 8) & mask)) & 0xFFFFFFFF
    if not 0x10000 <= value < 0x80000000 or value % 4:
        raise RuntimeError("invalid resource storage")
    return value


class DoorSlot:
    def __init__(self, client, saved=None):
        self.client = client
        index = client.read("read16", 0x01A1DEC0)
        header = words(client, 0x01917100, 3)
        if not 0 < index <= 1024 or not 0 < header[2] <= 4096:
            raise RuntimeError("invalid current registry")
        registry = self.registry(index, header)
        count = client.read("read32", registry + 4)
        if not 0 < count <= 64:
            raise RuntimeError("invalid registry key count")
        if saved is None:
            matches = [(i, words(client, registry + 8 + i * 20, 3)) for i in range(count)]
            matches = [(i, key) for i, key in matches if key[2] == KEY]
            if len(matches) != 1:
                raise RuntimeError("exact Spire registry missing or ambiguous")
            key_index, key = matches[0]
            if not INDEX < key[0] <= 8192 or key[0] + key[1] > 16384:
                raise RuntimeError("invalid source sensor span")
            slot = words(client, registry + 0x510 + 28 * (key[1] + INDEX), 3)
            saved = dict(index=index, header=header, count=count,
                         key_index=key_index, key=key, slot=slot)
        self.saved = saved
        self.read()

    def registry(self, index, header):
        address = 0x01917100 + header[0] + index * header[2] + 0x30
        if not 0x10000 <= address < 0x80000000 - 4:
            raise RuntimeError("registry descriptor outside address space")
        registry = self.client.read("read32", address)
        if not 0x10000 <= registry < 0x80000000 - 0x80000:
            raise RuntimeError("registry outside address space")
        return registry

    def read(self):
        client, saved = self.client, self.saved
        index = client.read("read16", 0x01A1DEC0)
        header = words(client, 0x01917100, 3)
        if (index != saved["index"] or header != saved["header"]
                or not 0 <= saved["key_index"] < saved["count"]
                or saved["key"][2] != KEY or not INDEX < saved["key"][0] <= 8192
                or saved["key"][0] + saved["key"][1] > 16384):
            raise RuntimeError("selected registry identity changed")
        registry = self.registry(index, header)
        key_address = registry + 8 + saved["key_index"] * 20
        slot_address = registry + 0x510 + 28 * (saved["key"][1] + INDEX)
        if (client.read("read32", registry + 4) != saved["count"]
                or words(client, key_address, 3) != saved["key"]
                or words(client, slot_address, 3) != saved["slot"]):
            raise RuntimeError("selected controller slot changed")
        handle, offset, _ = saved["slot"]
        if not 0 <= offset < 1 << 20:
            raise RuntimeError("invalid controller offset")
        resource = resolve_resource(client, handle) + offset
        if not 0x60000000 <= resource < 0x68000000 - 0x334:
            raise RuntimeError("controller outside runtime arena")
        sensor_handle = client.read("read32", resource + 0x104)
        sensor = resolve_resource(client, sensor_handle)
        if not 0x10000 <= sensor < 0x80000000 - 0x44:
            raise RuntimeError("invalid sensor storage")
        if words(client, resource, 3) != [CONFIG, 0x334, 0x808007DD] or words(client, sensor, 4) != SENSOR:
            raise RuntimeError("door controller source/type changed")
        result = dict(resource_address=resource, sensor_address=sensor,
                      resource_handle=handle, sensor_handle=sensor_handle,
                      auth_generation=client.read("read32", resource + 0x110),
                      enabled=client.read("read8", resource + 0x114),
                      sensed=words(client, resource + 0x1F0, 5),
                      entity_reference=words(client, resource + 0x2E0, 2),
                      activity=client.read("read32", sensor + 0x3C),
                      initial_pending=client.read("read8", sensor + 0x15),
                      update_pending=client.read("read8", sensor + 0x42))
        if (not 0 < result["auth_generation"] <= 0x7FFFFFFF or result["enabled"] != 1
                or result["sensed"][0] != result["auth_generation"]
                or result["sensed"][1] >> 24 != 1 or result["activity"] != 1
                or result["initial_pending"]):
            raise RuntimeError("door allocation/presence/readiness changed")
        if (self.registry(index, header) != registry
                or words(client, slot_address, 3) != saved["slot"]
                or resolve_resource(client, handle) + offset != resource
                or client.read("read32", resource + 0x104) != sensor_handle
                or resolve_resource(client, sensor_handle) != sensor
                or words(client, resource, 3) != [CONFIG, 0x334, 0x808007DD]
                or words(client, sensor, 4) != SENSOR):
            raise CoherenceRead("controller resource coherence bracket changed")
        return result


def fixed_controller(state):
    return {key: state[key] for key in ("resource_handle", "sensor_handle", "auth_generation",
                                      "enabled", "sensed", "entity_reference", "activity")}


def physical(client, handle, owner, resolve):
    address = resolve(client, handle)
    if not 0x60000000 <= address <= 0x68000000 - 0x460 or address % 16:
        raise RuntimeError("physical device outside component arena")
    header = words(client, address, 8)
    if header[:3] != PREFIX or header[5] != handle or header[7] != owner:
        raise RuntimeError("physical source/full generation/owner changed")
    raw = [client.read_many([("read32", address + offset) for offset in row]) for row in CHANNELS]
    channels = []
    for row in raw:
        current, target = struct.unpack(">2f", struct.pack(">2I", *row[:2]))
        if not all(math.isfinite(value) and 0 <= value <= 1 for value in (current, target)):
            raise RuntimeError("invalid physical current/target")
        channels.append(dict(current=current, target=target,
                             revision=row[2], immediate_revision=row[3], raw=row))
    bit_address = 0x01A21138 + ((owner >> 3) & 0x3FC)
    mask = 1 << (owner & 31)
    before_bit = client.read("read32", bit_address)
    callback_offsets = (0x144, 0x148, 0x16C, 0x170, 0x3A4, 0x3A8, 0x3CC, 0x3D0)
    callback_values = client.read_many([("read32", address + offset) for offset in callback_offsets])
    result = dict(address=address, handle=handle, owner=owner, prefix=header,
                  channels=channels, callbacks=callback_values,
                  external_device_handle=client.read("read32", address + 0x60), authority_address=bit_address,
                  authority_word=before_bit, authority_mask=mask,
                  applicable=bool(before_bit & mask),
                  motion_wrapper_raw=words(client, address + 0x3FC, 8))
    if callback_values != client.read_many([("read32", address + offset) for offset in callback_offsets]):
        raise CoherenceRead("threshold callback bracket changed")
    after = words(client, address, 8)
    if any(header[i] != after[i] for i in (0, 1, 2, 5, 7)):
        raise RuntimeError("physical source/full generation/owner changed after read")
    if resolve(client, handle) != address:
        raise CoherenceRead("physical resource coherence bracket changed")
    if bool(client.read("read32", bit_address) & mask) != result["applicable"]:
        raise CoherenceRead("physical applicability bracket changed")
    if not result["applicable"]:
        raise RuntimeError("source-qualified native device authority bit is false")
    # Current may evolve during this read. The two raw current values bracket
    # that interval; only target/counter changes make the channel input torn.
    after_raw = [client.read_many([("read32", address + offset) for offset in row]) for row in CHANNELS]
    if any(before[1:] != after[1:] for before, after in zip(raw, after_raw)):
        raise CoherenceRead("physical channel input/counter changed during read")
    for row in after_raw:
        current = struct.unpack(">f", struct.pack(">I", row[0]))[0]
        if not math.isfinite(current) or not 0 <= current <= 1:
            raise RuntimeError("invalid physical current after read")
    final_header = words(client, address, 8)
    if any(header[i] != final_header[i] for i in (0, 1, 2, 5, 7)):
        raise RuntimeError("physical source/full generation/owner changed at final bracket")
    if resolve(client, handle) != address:
        raise CoherenceRead("physical resource moved at final bracket")
    result["channel_after_raw"] = after_raw
    return result


def observe(client, slot, binding, context, read_target, resolve):
    start = time.time()
    before_context = context()
    before = slot.read()
    if fixed_controller(before) != binding["controller"]:
        raise RuntimeError("bound door allocation changed")
    entry = dict(key=f"{KEY:08x}", variant=4, index=INDEX,
                 auth_schema="808007d9", sense_schema="80800387",
                 resource_address=before["resource_address"],
                 sensor_address=before["sensor_address"], activity=1)
    target = read_target(client, entry, CONFIG)
    if int(target["entity_handle"], 16) != binding["owner"]:
        raise RuntimeError("bound door entity generation changed")
    clock = client.read("read32", 0x01AB6710)
    if not 0x10000 <= clock < 0x70000000 - 16 or clock % 4:
        raise RuntimeError("invalid native clock")
    tick_before = client.read("read32", clock + 12)
    state = physical(client, binding["physical_handle"], binding["owner"], resolve)
    tick_after = client.read("read32", clock + 12)
    after = slot.read()
    if fixed_controller(after) != binding["controller"]:
        raise RuntimeError("bound door allocation changed after sample")
    if before["update_pending"] or after["update_pending"]:
        raise CoherenceRead("door authority dispatch is pending")
    if client.read("read32", 0x01AB6710) != clock:
        raise CoherenceRead("native clock changed during sample")
    after_context = context()
    if before_context["identity"] != after_context["identity"]:
        raise RuntimeError("owned player context changed")
    return dict(status="sample", qualified=True, read_start_unix=start,
                read_end_unix=time.time(), native_ticks=[tick_before, tick_after],
                controller=after, physical=state, target=target,
                player=after_context, memory_writes=0, inputs_sent=0)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("action", choices=("prepare", "once", "sample"))
    parser.add_argument("--pid", type=int, required=True)
    parser.add_argument("--start-ticks", type=int, required=True)
    parser.add_argument("--guardian", type=lambda text: int(text, 0), required=True)
    parser.add_argument("--binding", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    parser.add_argument("--seconds", type=float, default=75)
    args = parser.parse_args()
    if (args.output.exists() or not 0 < args.seconds <= 90 or args.pid <= 0
            or args.start_ticks <= 0 or not 0 < args.guardian < 0xFFFFFFFF):
        raise RuntimeError("fresh output and exact positive lifetime/bounded duration required")
    from rpcs3ctl import PineClient
    from rpcs3_assist_probe import process_identity, player_snapshot, resolve_component
    from rpcs3_transition_state import verify_peer
    from rpcs3_interaction_target import read_target
    if process_identity() != (args.pid, args.start_ticks):
        raise RuntimeError("owned process lifetime differs before PINE")
    client = PineClient(28012)

    def context():
        verify_peer(28012, args.pid)
        if (process_identity() != (args.pid, args.start_ticks)
                or client.status()["status"] != "running"
                or client.query_string("uuid") != UUID
                or client.query_string("id") != "NPUB31202"
                or client.query_string("game-version") != "01.24"):
            raise RuntimeError("process/executable lifetime changed")
        if client.read_many([("read32", address) for address in CODE]) != list(CODE.values()):
            raise RuntimeError("source109 code changed")
        outer = client.read("read32", 0x01ABC8AC)
        if not 0x10000 <= outer < 0x70000000 - 0x94 or client.read("read32", outer + 0x90) != 8:
            raise RuntimeError("actual owned Current8 required")
        player, owner = player_snapshot(client, args.guardian)
        if client.read("read32", 0x01ABC8AC) != outer:
            raise RuntimeError("world changed during player read")
        return dict(identity=[args.pid, args.start_ticks, owner, 8], player=player)

    context()
    actual_code = client.read_many([("read32", address) for address in CODE])
    if actual_code != list(CODE.values()):
        raise RuntimeError("qualified native device reader instructions changed")
    if args.action == "prepare":
        if args.binding.exists():
            raise RuntimeError("fresh binding required")
        slot = DoorSlot(client)
        controller = slot.read()
        owner = controller["entity_reference"][1]
        if owner in (0, 0xFFFFFFFF):
            raise RuntimeError("door entity absent")
        from rpcs3_vitality_assist import discover_owned_component
        found_pid, address = discover_owned_component(client, owner, PHYSICAL, PREFIX[2])
        if found_pid != args.pid:
            raise RuntimeError("discovery process changed")
        binding = dict(identity=[args.pid, args.start_ticks, args.guardian, 8],
                       slot=slot.saved, controller=fixed_controller(controller),
                       owner=owner, physical_handle=client.read("read32", address + 0x14))
    else:
        binding = json.loads(args.binding.read_text())
        if binding["identity"] != [args.pid, args.start_ticks, args.guardian, 8]:
            raise RuntimeError("binding belongs to another lifetime")
        slot = DoorSlot(client, binding["slot"])
    if args.action in ("prepare", "once"):
        result = observe(client, slot, binding, context, read_target, resolve_component)
        if args.action == "prepare":
            with args.binding.open("x") as stream:
                json.dump(binding, stream, indent=2)
                stream.write("\n")
        with args.output.open("x") as stream:
            json.dump(result, stream, indent=2)
            stream.write("\n")
        return
    deadline, misses = time.monotonic() + args.seconds, 0
    process_fields = Path("/proc/self/stat").read_text().rsplit(")", 1)[1].split()
    metadata = dict(pid=os.getpid(), start_ticks=int(process_fields[19]),
                    output=str(args.output), script=Path(__file__).name)
    (args.output.parent / "sampler-process.json").write_text(json.dumps(metadata) + "\n")
    with args.output.open("x") as output:
        while time.monotonic() < deadline and not args.output.with_suffix(".stop").exists():
            try:
                result = observe(client, slot, binding, context, read_target, resolve_component)
                misses = 0
            except CoherenceRead as error:
                misses += 1
                if misses >= 8:
                    raise RuntimeError("eight consecutive failed coherence brackets") from error
                result = dict(status="unqualified_read", time=time.time(), error=str(error))
            output.write(json.dumps(result) + "\n")
            output.flush()
            time.sleep(.025)


if __name__ == "__main__":
    main()
