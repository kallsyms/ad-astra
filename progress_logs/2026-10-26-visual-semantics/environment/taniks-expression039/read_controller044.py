"""Exact first-Warrens F2 controller/actor/command join, read-only.

This is the retained StartingCursor resolver with the exact Shadow registry9
binding, without its Crota Toggle/input claims. It accepts no guessed address.
The caller keeps the reader042 selected-player/process/source brackets.
"""

import argparse
import hashlib
import importlib.util
import json
import math
from pathlib import Path
import struct
import sys
import time


REGISTRY = 0xB4046FF3
SENSOR = [REGISTRY, 0x02000009, 0x808005D9, 0x80800868]
ENTITY = 0x80D54778
CODE_WORDS = {
    0x00257140: 0x33DA0180,
    0x002571E0: 0x807F00B4,
    0x002571E4: 0x907A0114,
    0x002571EC: 0x907A0118,
    0x00287D1C: 0x807F0010,
    0x00287D20: 0x90BF0008,
    0x00288330: 0x80A30008,
}


def require(value, message):
    if not value:
        raise RuntimeError(message)


def pointer(value, size=4):
    require(0x10000 <= value < 0x80000000 - size and value % 4 == 0,
            "selected controller pointer outside address space")
    return value


def resource(read, handle):
    # The original qualified moving-controller resolver permits these runtime
    # allocations in30000000..68000000. This does not widen041 component arenas.
    require(0 <= handle < 0xFFFFFFFF, "invalid controller resource handle")
    root = pointer(read.u(0x01896D50))
    tables = pointer(read.u(root), 0x100000)
    signed = handle if handle < 0x80000000 else handle - 0x100000000
    shifted = (signed >> 13) & 0xFFFFFFFF
    bank = shifted & ((shifted >> 18) | 0x3FF)
    table = tables + bank * 64
    data, size, mask = read.u(table + 0x10), read.u(table + 0x30), read.u(table + 0x34)
    require(0 < size <= 1 << 20, "invalid controller resource slot stride")
    slot = pointer(data + (handle & 0x1FFF) * size, 12)
    address = (slot - (read.u(slot + 8) & mask)) & 0xFFFFFFFF
    require(0x30000000 <= address < 0x68000000 - 0xA64 and address % 4 == 0,
            "controller runtime resource outside qualified heaps")
    return address


def sample(client, binding, linked, server_generation, expected_revision, diagnostic=None):
    from rpcs3_mission_target import current_target

    read = linked.Reader(client)
    if diagnostic is not None:
        diagnostic.update(stage="selected_F2_controller", reads=read.reads)
    for address, word in CODE_WORDS.items():
        require(read.u(address) == word, "native command iterator source changed")
    player = read.player(binding["player"])
    from player_body043 import owned_body
    owned_body(read, player, binding["player_owner"])
    world = pointer(read.u(0x01A1DC80), 0x1110)
    require(binding["current_index"] == 64 and read.u(world + 0x110C) == 64,
            "first-Warrens Current64 required")
    index = read.read("read16", 0x01A1DEC0)
    header = read.words(0x01917100, 3)
    require(0 < index <= 1024 and 0 < header[2] <= 4096,
            "selected activity registry header changed")
    registry = pointer(read.u(0x01917100 + header[0] + index * header[2] + 0x30), 0x80000)
    count = read.u(registry + 4)
    require(0 < count <= 64, "selected registry key count changed")
    keys = [(i, read.words(registry + 8 + i * 20, 3)) for i in range(count)]
    keys = [(i, row) for i, row in keys if row[2] == REGISTRY]
    require(len(keys) == 1, "first-Warrens registry missing or ambiguous")
    key_index, key = keys[0]
    require(9 < key[0] <= 8192 and key[1] + key[0] <= 16384,
            "first-Warrens selected controller span changed")
    slot = read.words(registry + 0x510 + 28 * (key[1] + 9), 3)
    require(0 <= slot[1] < 1 << 20, "controller relative offset outside bound")
    controller = resource(read, slot[0]) + slot[1]
    require(0x30000000 <= controller < 0x68000000 - 0xA64,
            "selected controller storage outside qualified heaps")
    prefix = read.words(controller, 3)
    require(prefix[1:] == [0xA64, 0x80800904] and 0x80000000 <= prefix[0] < 0xFFFFFFFF,
            "selected controller native type differs")
    sensor_handle = read.u(controller + 0x104)
    sensor = resource(read, sensor_handle)
    require(read.words(sensor, 4) == SENSOR, "exact first-Warrens F2 sensor differs")
    generation, actor_handle = read.u(controller + 0x108), read.u(controller + 0x174)
    require(generation == server_generation and generation > 0,
            "server/native actor generation differs")
    require(read.read("read8", controller + 0x14C) == 0 and read.read("read8", sensor + 0x15) == 0
            and read.read("read8", sensor + 0x42) == 0, "actor retired or authority pending")
    actors, stride = read.words(0x01A1E168, 2)
    require(actor_handle not in (0, 0xFFFFFFFF) and stride == 0x28E0
            and 0x60000000 <= actors < 0x68000000, "native actor allocation table changed")
    actor = actors + (actor_handle & 8191) * stride
    require(actor < 0x68000000 - 0x34, "actor allocation outside qualified heap")
    require(read.words(actor + 0x2C, 2) == [actor_handle, binding["target_owner"]],
            "F2 actor does not own the expression/UI target")
    body_word = read.u(controller + 0x144)
    body = struct.unpack(">f", struct.pack(">I", body_word))[0]
    require(math.isfinite(body) and body > 0, "bound actor body operand is no longer positive")
    cursor, revision, position, active_count = [read.u(controller + offset)
        for offset in (0x114, 0x118, 0x188, 0x190)]
    require(active_count <= 32, "native active command count outside capacity")
    if expected_revision == 0:
        # Zero active commands means no authored command can be overwritten.
        # Default cursor/position words are observations, not an invented gate.
        require(active_count == 0, "initial actor has an active authored command vector")
    else:
        require(expected_revision in (1, 2) and revision == expected_revision
                and active_count == 1 and position == 1 and cursor == 1,
                "sole private typed command has not completed")
    target = current_target(client, binding["target_owner"], ENTITY)
    read.recheck()
    require(current_target(client, binding["target_owner"], ENTITY) == target,
            "target changed during final controller reread")
    return dict(qualified=True, read_only=True, writes=0, guest_calls=0,
                player=player, registry=dict(index=index, header=header, key_index=key_index,
                    key=key, slot=slot), resource_prefix=prefix, controller_address=controller,
                resource_handle=slot[0], sensor_handle=sensor_handle, actor_handle=actor_handle,
                actor_address=actor, generation=generation, target=target, body_word=body_word,
                command=dict(acknowledged_cursor=cursor, applied_revision=revision,
                    iterator_position=position, active_count=active_count, has_current=False),
                read_count=len(read.reads))


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--binding", type=Path, required=True)
    parser.add_argument("--linked-reader", type=Path, required=True)
    parser.add_argument("--tools", type=Path, required=True)
    parser.add_argument("--generation", type=int, required=True)
    parser.add_argument("--revision", type=int, choices=(0, 1, 2), required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    require(not args.output.exists(), "preserve prior controller evidence")
    require(hashlib.sha256(args.linked_reader.read_bytes()).hexdigest() ==
            "a29bb3d05f59e157d5a20007ed33f59da84233bd866cb5cae290770bbc405af3",
            "frozen runtime resolver changed")
    for name, digest in {
        "rpcs3_mission_target.py": "9b32011f26c2efdbe788cc03db51afb8120bb9087919e82af9712995f776c364",
        "rpcs3_memory.py": "c2cb193f0688a49ec8a44d1f0d3eff271504aadc71b38ae37de464fca4fec849",
    }.items():
        require(hashlib.sha256((args.tools / name).read_bytes()).hexdigest() == digest,
                "qualified native helper changed: " + name)
    sys.path.insert(0, str(args.tools))
    spec = importlib.util.spec_from_file_location("linked061", args.linked_reader)
    linked = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(linked)
    from rpcs3_assist_probe import process_identity
    from rpcs3_memory import relocation_lifetime
    from rpcs3_transition_state import verify_peer
    from rpcs3ctl import PineClient

    binding = json.loads(args.binding.read_text())
    identity = tuple(binding["process"])
    diagnostic = {"stage": "owned_process"}
    started = time.time()
    try:
        require(process_identity() == identity, "owned process changed before controller read")
        verify_peer(28012, identity[0])
        client = PineClient(28012)
        lifetime, _ = relocation_lifetime(client)
        require(lifetime["process"] == identity and lifetime["owner"] == binding["player_owner"]
                and lifetime["uuid"] == "PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a",
                "owned player lifetime differs")
        result = sample(client, binding, linked, args.generation, args.revision, diagnostic)
        relocation_lifetime(client, expected=lifetime)
        verify_peer(28012, identity[0])
        require(process_identity() == identity, "owned process changed after controller read")
    except (RuntimeError, ValueError, KeyError, OSError) as error:
        result = dict(qualified=False, refusal=str(error), diagnostic=diagnostic,
                      writes=0, guest_calls=0)
    result.update(started_unix=started, completed_unix=time.time(),
                  binding_sha256=hashlib.sha256(args.binding.read_bytes()).hexdigest(),
                  expected_revision=args.revision)
    with args.output.open("x") as output:
        json.dump(result, output, indent=2)
        output.write("\n")
    if not result["qualified"]:
        raise SystemExit(2)


if __name__ == "__main__":
    main()
