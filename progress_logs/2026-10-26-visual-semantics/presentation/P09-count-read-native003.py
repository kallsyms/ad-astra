#!/usr/bin/env python3
"""Read-only Moon F32 Count plus existing native clock/render telemetry."""
import argparse
import hashlib
import json
from pathlib import Path
import time

from rpcs3ctl import PineClient
from rpcs3_assist_probe import process_identity
from rpcs3_memory import relocation_lifetime, actor_snapshot
from rpcs3_sensor_catalog import catalog
from rpcs3_transition_state import verify_peer


def resolve(client, handle):
    if handle == 0xffffffff:
        raise RuntimeError("absent resource handle")
    table = client.read("read32", client.read("read32", 0x01896d50))
    row = table + ((handle >> 13) & 0x3ff) * 64
    data, size, mask = client.read_many([("read32", row + offset) for offset in (0x10, 0x30, 0x34)])
    if not 0x60000000 <= data < 0x68000000 or not 0 < size <= 1 << 20:
        raise RuntimeError("invalid resource handle pool")
    slot = data + (handle & 0x1fff) * size
    return slot - (client.read("read32", slot + 8) & mask)


def sensor_guard(client, entry):
    resource, sensor = entry["resource_address"], entry["sensor_address"]
    header = client.read_many([("read32", resource + offset) for offset in (0, 4, 8, 0x104)])
    native = client.read_many([("read32", sensor + offset) for offset in (0, 4, 12)])
    # Component +8 holds the authored definition schema, not the runtime tag.
    if (header[:3] != [0x80d5e2b8, 1124, 0x80802993] or native[0] != 0x25211add
            or native[1] >> 24 != 32 or native[1] & 0xffff != 0 or native[2] != 0x80802a1b):
        raise RuntimeError("Moon F32 resource/schema identity changed")
    if resolve(client, header[3]) != sensor or client.read("read8", sensor + 0x15):
        raise RuntimeError("Moon F32 resource link changed or still awaits initial authority")
    return header, native, resolve(client, entry["resource_handle"])


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--pid", required=True, type=int)
    parser.add_argument("--character", required=True)
    parser.add_argument("--hardware-sha256", required=True)
    parser.add_argument("--group", required=True, type=int)
    parser.add_argument("--entry", type=Path, help="Reuse a prior same-process guarded sample's cached sensor entry")
    parser.add_argument("--output", required=True, type=Path)
    args = parser.parse_args()
    if args.output.exists():
        raise RuntimeError("preserve previous evidence; output must be new")
    started = time.time()
    verify_peer(28012, args.pid)
    client = PineClient(28012)
    lifetime, address = relocation_lifetime(client)
    if lifetime["process"][0] != args.pid or lifetime["uuid"] != "PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a":
        raise RuntimeError("owned process/executable differs")
    pose = actor_snapshot(client, address)
    roots = client.read_many([("read32", value) for value in (0x01a1d714, 0x01a1d728, 0x01a1d72c)])
    mapping, players, stride = roots
    if stride != 0x1b0 or not 0x60000000 <= players < 0x68000000 or not 0x30000000 <= mapping < 0x70000000 or mapping % 4:
        raise RuntimeError("native player mapping/stride differs")
    handles = client.read_many([("read32", mapping + 8 + index * 4) for index in range(20)])
    matches = [index for index, handle in enumerate(handles) if handle == lifetime["owner"]]
    if len(matches) != 1 or matches[0] >= 16:
        raise RuntimeError("owned generation does not join exactly one supported native player row")
    pool_index = matches[0]
    player = players + pool_index * stride
    identity = client.read_many([("read8", player + 4), ("read64", player + 8), ("read64", player + 0x18), ("read32", player + 0x4c)])
    group = identity[0] - 256 if identity[0] >= 128 else identity[0]
    hardware_sha = hashlib.sha256(identity[1].to_bytes(8, "big")).hexdigest()
    if group != args.group or not 0 <= group < 19 or f"{identity[2]:016x}" != args.character or hardware_sha != args.hardware_sha256:
        raise RuntimeError("owned native player does not match fresh C03/reserved GROUP identity")
    if args.entry:
        cached = json.loads(args.entry.read_text())
        if cached["lifetime"] != lifetime:
            # JSON encodes the process tuple as an array.
            if cached["lifetime"] != dict(lifetime, process=list(lifetime["process"])):
                raise RuntimeError("cached entry belongs to another process/player lifetime")
        entry = cached["entry"]
        registry = cached["activity_registry"]
    else:
        loaded = catalog(client)
        entries = [entry for entry in loaded["sensors"] if entry["key"] == "25211add" and entry["variant"] == 32 and entry["index"] == 0]
        if len(entries) != 1:
            raise RuntimeError("need exactly one loaded Moon Warsat F32")
        entry, registry = entries[0], loaded["activity_registry"]
    header = sensor_guard(client, entry)
    resource = entry["resource_address"]
    clock_pointer = client.read("read32", 0x01ab6710)
    if clock_pointer % 4 or not 0x10000 <= clock_pointer < 0xbfffff00:
        raise RuntimeError("owned native gameplay clock pointer is unsupported")
    def timing():
        ticks, label = client.read_many([("read32", clock_pointer + 12), ("read32", 0x0189b33c)])
        return dict(clock_pointer=clock_pointer, ticks=ticks, present_label=label,
                    completed_buffer_sequence=label >> 16)
    timing_before = timing()
    requests = [("read8", resource + 0x110), ("read8", resource + 0x13c),
                ("read32", resource + 0x3d0), ("read32", resource + 0x400),
                ("read8", resource + 0x404), ("read32", resource + 0x3d4)]
    full_requests = [("read32", resource + offset) for offset in range(0, 1124, 4)]
    raw_before = client.read_many(full_requests)
    values = client.read_many(requests)
    timing_after = timing()
    raw_after = client.read_many(full_requests)
    if values != client.read_many(requests):
        raise RuntimeError("native F32 changed across bounded read")
    if (header != sensor_guard(client, entry) or roots != client.read_many([("read32", value) for value in (0x01a1d714, 0x01a1d728, 0x01a1d72c)])
            or handles[pool_index] != client.read("read32", mapping + 8 + pool_index * 4)
            or identity != client.read_many([("read8", player + 4), ("read64", player + 8), ("read64", player + 0x18), ("read32", player + 0x4c)])
            or client.read("read16", 0x01a1dec0) != registry):
        raise RuntimeError("native identity/resource lifetime changed during observation")
    if clock_pointer != client.read("read32", 0x01ab6710):
        raise RuntimeError("native clock root changed across bounded read")
    relocation_lifetime(client, expected=lifetime)
    verify_peer(28012, args.pid)
    result = dict(start_unix=started, end_unix=time.time(), mode="read-only", atomic_guest_snapshot=False,
                  lifetime=lifetime, pose=pose, entry=entry, activity_registry=registry,
                  timing_before=timing_before, timing_after=timing_after,
                  identity_join=dict(group=group, pool_index=pool_index, character_key_hex=f"{identity[2]:016x}",
                                     hardware_sha256=hardware_sha, native_plus4c_hex=f"{identity[3]:08x}", local_test_shift=identity[3] & 63),
                  resource_raw_before_hex=b"".join(value.to_bytes(4, "big") for value in raw_before).hex(),
                  resource_raw_after_hex=b"".join(value.to_bytes(4, "big") for value in raw_after).hex(),
                  raw_scope="Complete source-qualified1124-byte resource, non-atomic; ordinary timer/runtime words may advance.",
                  native_f32=dict(phase=values[0], show_timer=values[1], group_mask_hex=f"{values[2]:08x}",
                                  player_pool_mask_hex=f"{values[3]:08x}", local_eligible=values[4],
                                  objective_count_raw=values[5],
                                  objective_count_signed=values[5] if values[5] < 0x80000000 else values[5] - 0x100000000),
                  note="Authored category1 is source-qualified; sensor/resource addresses remain separate. No memory writes, inputs or inferred completion. Timing reuses rpcs3_timing_trial.py: clock+12 ticks and present-label upper16 completed-buffer sequence; not optical unique frames or proof every UI widget polled Phase1. Widget+184 is not sampled.")
    with args.output.open("x") as stream:
        json.dump(result, stream, indent=2)
        stream.write("\n")


if __name__ == "__main__":
    main()
