#!/usr/bin/env python3
"""Read the previously qualified shore-hatch binding; never write guest state."""
import argparse
import json
import math
from pathlib import Path
import struct
import sys
import time

sys.path.insert(0, "/run/tools")
from rpcs3_assist_probe import player_snapshot, process_identity
from rpcs3_echo_wall_probe import Reader
from rpcs3_sensor_catalog import catalog
from rpcs3_transition_state import verify_peer
from rpcs3ctl import PineClient

UUID = "PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a"


def real(word):
    value = struct.unpack(">f", word.to_bytes(4, "big"))[0]
    if not math.isfinite(value) or not 0 <= value <= 1:
        raise RuntimeError("normalized hatch value outside supported range")
    return value


class HatchReader:
    def __init__(self, pid, guardian):
        self.client = PineClient(28012)
        self.reader = Reader(self.client)
        self.pid, self.guardian = pid, guardian
        self.identity = process_identity()
        if self.identity[0] != pid:
            raise RuntimeError("wrong owned emulator")
        self.context()

    def context(self):
        client, reader = self.client, self.reader
        verify_peer(28012, self.pid)
        if (process_identity() != self.identity or client.query_string("uuid") != UUID
                or client.status()["status"] != "running"):
            raise RuntimeError("emulator lifetime changed")
        outer = reader.word(0x01ABC8AC)
        if reader.word(outer + 0x90) != 120:
            raise RuntimeError("actual Current120 required")
        actor, owner = player_snapshot(client, self.guardian)
        return outer, actor["address"], owner

    def sample(self):
        started = time.time()
        before = self.context()
        client, reader = self.client, self.reader
        matches = [e for e in catalog(client)["sensors"]
                   if (e["key"], e["variant"], e["index"]) == ("3e36929d", 22, 84)]
        if len(matches) != 1:
            raise RuntimeError("one initialized hatch controller required")
        entry = matches[0]
        if (entry["activity"] != 15 or entry["auth_schema"] != "80803217"
                or entry["sense_schema"] != "80803167"):
            raise RuntimeError("hatch schema or activity differs")
        if entry["initial_pending"] or entry["update_pending"]:
            raise RuntimeError("hatch logical update pending")
        resource, sensor = entry["resource_address"], entry["sensor_address"]
        header = [0x80CC252B, 0x1C0, 0x8080297B]
        sensor_header = [0x3E36929D, 0x16000054, 0x80803167, 0x80803217]
        if reader.words(resource, 3) != header or reader.words(sensor, 4) != sensor_header:
            raise RuntimeError("source-pinned logical controller differs")
        sensor_handle = reader.word(resource + 0x104)
        authority = []
        for offset in (0x140, 0x148, 0x150):
            revision = client.read("read16", resource + offset + 4)
            revision = revision if revision < 32768 else revision - 65536
            immediate = client.read("read8", resource + offset + 6)
            if revision < 0 or immediate not in (0, 1):
                raise RuntimeError("invalid native authority")
            authority.append(dict(target=real(reader.word(resource + offset)),
                                  revision=revision, immediate=bool(immediate)))
        logical = reader.words(resource + 0x158, 8)
        binding = reader.binding(logical[6:], 0x809A4093)
        if binding is None:
            raise RuntimeError("hatch physical binding is absent")
        physical = reader.physical_state(binding)
        applied_revision = reader.word(binding["component"] + 0x3F0)
        if not 0 <= applied_revision <= 32767:
            raise RuntimeError("applied hatch revision outside supported range")
        owner = physical["owner"]
        table, stride = reader.words(0x01A1D9E8, 2)
        if not 0x60000000 <= table <= 0x68000000 - 8192 * 0xC0:
            raise RuntimeError("entity table outside supported arena")
        entity = table + (owner & 8191) * stride
        if stride != 0xC0 or owner in (self.guardian, 0xFFFFFFFF) or reader.word(entity + 12) != owner:
            raise RuntimeError("hatch physical owner differs")
        wrapper = reader.words(binding["component"] + 0x3FC, 7)
        if wrapper[3] != owner or wrapper[4] == 0xFFFFFFFF or wrapper[5:] != [0x809A40A6, 0]:
            raise RuntimeError("source-qualified named clip binding is absent")
        pool = reader.words(0x01A21CB0, 10)
        data, actor_stride, capacity, mask = pool[2], pool[3], pool[4], pool[9]
        if actor_stride != 0x18 or capacity != 8192:
            raise RuntimeError("animation source pool layout differs")
        if not 0x60000000 <= data <= 0x68000000 - actor_stride * capacity:
            raise RuntimeError("animation source pool outside supported arena")
        slot = data + (wrapper[4] & 8191) * actor_stride
        slot_words = reader.words(slot, 3)
        actor = (slot - (slot_words[2] & mask)) & 0xFFFFFFFF
        if not 0x60000000 <= actor <= 0x68000000 - 32:
            raise RuntimeError("animation source outside supported arena")
        actor_header = reader.words(actor, 8)
        if actor_header[:3] != [0x809A4806, 0x5D4, 0x808029D2] or actor_header[5] != wrapper[4] or actor_header[7] != owner:
            raise RuntimeError("animation source handle/owner differs")
        if (reader.word(entity + 12) != owner or reader.words(resource, 3) != header
                or reader.words(sensor, 4) != sensor_header
                or reader.word(resource + 0x104) != sensor_handle
                or reader.words(resource + 0x158 + 24, 2) != logical[6:]
                or reader.binding(logical[6:], 0x809A4093) != binding
                or reader.words(0x01A21CB0, 10) != pool or reader.words(slot, 3) != slot_words
                or reader.words(actor, 8) != actor_header or self.context() != before):
            raise RuntimeError("hatch allocation lifetime changed during read")
        return dict(started=started, finished=time.time(), pid=self.pid, guardian=self.guardian,
                    current=120, entry=entry, authority=authority, binding=binding,
                    physical=physical, clip_cursor=real(wrapper[0]), clip_words=wrapper,
                    motion_applied_revision=applied_revision,
                    group_handle_raw=reader.word(binding["component"] + 0x60),
                    animation_source_header=actor_header, writes=0, inputs_sent=0)


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--pid", type=int, required=True)
    parser.add_argument("--guardian", type=lambda s: int(s, 0), required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    with args.output.open("x") as stream:
        result = HatchReader(args.pid, args.guardian).sample()
        json.dump(result, stream, indent=2)
        stream.write("\n")
    print(json.dumps(result, indent=2))
