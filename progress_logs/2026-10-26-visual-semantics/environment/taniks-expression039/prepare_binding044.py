"""Read the exact selected F2 binding before the frozen UI/controller samples."""

import argparse
import hashlib
import importlib.util
import json
from pathlib import Path
import sys
import time


def require(value, message):
    if not value:
        raise RuntimeError(message)


def load(name, path, digest):
    require(hashlib.sha256(path.read_bytes()).hexdigest() == digest, "frozen helper differs: " + name)
    spec = importlib.util.spec_from_file_location(name, path)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


def prepare(client, character, process, player_owner, generation, linked, controller):
    read = linked.Reader(client)
    table, stride = read.u(0x01A1D728), read.u(0x01A1D72C)
    require(stride == 0x1B0 and 0x60000000 <= table < 0x68000000 - 16 * stride,
            "logical player table differs")
    rows = [table + index * stride for index in range(16)
            if f'{read.read("read64", table + index * stride + 0x18):016x}' == character]
    require(len(rows) == 1, "selected character must match one logical player")
    hardware = read.read("read64", rows[0] + 8)
    identity = dict(character_key_hex=character,
                    hardware_sha256=hashlib.sha256(hardware.to_bytes(8, "big")).hexdigest())
    player = read.player(identity)
    from player_body043 import owned_body
    owned_body(read, player, player_owner)
    index = read.read("read16", 0x01A1DEC0)
    header = read.words(0x01917100, 3)
    require(0 < index <= 1024 and 0 < header[2] <= 4096, "selected registry metadata differs")
    registry = controller.pointer(read.u(0x01917100 + header[0] + index * header[2] + 0x30), 0x80000)
    count = read.u(registry + 4)
    require(0 < count <= 64, "selected registry count differs")
    keys = [read.words(registry + 8 + i * 20, 3) for i in range(count)]
    keys = [key for key in keys if key[2] == controller.REGISTRY]
    require(len(keys) == 1 and 9 < keys[0][0] <= 8192 and keys[0][1] + keys[0][0] <= 16384,
            "first-Warrens controller span differs")
    slot = read.words(registry + 0x510 + 28 * (keys[0][1] + 9), 3)
    require(0 <= slot[1] < 1 << 20, "selected controller offset exceeds bound")
    resource = controller.resource(read, slot[0]) + slot[1]
    require(0x30000000 <= resource < 0x68000000 - 0xA64, "selected controller storage differs")
    actor_handle = read.u(resource + 0x174)
    actors, stride = read.words(0x01A1E168, 2)
    require(actor_handle not in (0, 0xFFFFFFFF) and stride == 0x28E0
            and 0x60000000 <= actors < 0x68000000, "native actor table differs")
    actor = actors + (actor_handle & 8191) * stride
    require(actor < 0x68000000 - 0x34, "selected actor allocation exceeds bound")
    actual, owner = read.words(actor + 0x2C, 2)
    require(actual == actor_handle and 0 < owner < 0xFFFFFFFF, "full actor allocation changed")
    binding = dict(process=list(process), player=identity, player_owner=player_owner,
                   target_owner=owner, current_index=64)
    # Discovery does not waive any later type, source, owner or generation check:
    # the frozen resolver now checks the complete tuple against published Gen.
    result = controller.sample(client, binding, linked, generation, 0)
    read.recheck()
    final = controller.sample(client, binding, linked, generation, 0)
    require(result["target"] == final["target"] and result["actor_handle"] == final["actor_handle"],
            "selected F2 target changed during binding discovery")
    return dict(binding=binding, controller=final, native_read_count=len(read.reads),
                hardware_role="Observed current hardware token held by subsequent full character/datum/body checks; no account semantic inferred.")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--config", type=Path, required=True)
    parser.add_argument("--inspection", type=Path, required=True)
    parser.add_argument("--package", type=Path, required=True)
    parser.add_argument("--tools", type=Path, required=True)
    parser.add_argument("--linked-reader", type=Path, required=True)
    parser.add_argument("--controller-reader", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    require(not args.output.exists(), "preserve prior binding evidence")
    require(hashlib.sha256(args.package.read_bytes()).hexdigest() ==
            "b9221de92b299298194c7c76f7c659bd96dbc0cb517a760c73f10e1d3862276d", "frozen package differs")
    package = json.loads(args.package.read_text())
    pins = {Path(row["path"]).name: row["sha256"] for row in package["pins"]}
    linked = load("linked061", args.linked_reader,
                  "a29bb3d05f59e157d5a20007ed33f59da84233bd866cb5cae290770bbc405af3")
    controller = load("controller042", args.controller_reader, "559074ecfa5da5cc7fe45b4685628056e116cacdf14e746c2dee93bf171d7e69")
    sys.path.insert(0, str(args.tools))
    from rpcs3_assist_probe import process_identity
    from rpcs3_memory import relocation_lifetime
    from rpcs3_transition_state import verify_peer
    from rpcs3ctl import PineClient
    from request042 import context

    config, inspection = json.loads(args.config.read_text()), json.loads(args.inspection.read_text())
    require(inspection["status"] == "observed" and inspection["source_digest"] == config["source_digest"]
            and inspection["binary_sha256"] == config["binary_sha256"], "actual serving inspection required")
    generation = context(inspection["result"], config)["actor"]["Generation"]
    process = tuple(config["process"])
    started = time.time()
    try:
        require(process_identity() == process, "owned process changed")
        verify_peer(28012, process[0])
        client = PineClient(28012)
        lifetime, _ = relocation_lifetime(client)
        require(lifetime["process"] == process and lifetime["uuid"] ==
                "PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a", "owned source/lifetime differs")
        result = prepare(client, config["character_key_hex"], process, lifetime["owner"], generation, linked, controller)
        relocation_lifetime(client, expected=lifetime)
        verify_peer(28012, process[0])
        require(process_identity() == process, "owned process changed after discovery")
        result["qualified"] = True
    except (RuntimeError, ValueError, KeyError, OSError) as error:
        result = dict(qualified=False, refusal=str(error))
    result.update(started_unix=started, completed_unix=time.time(), writes=0, guest_calls=0)
    with args.output.open("x") as output:
        json.dump(result, output, indent=2)
        output.write("\n")
    if not result["qualified"]:
        raise SystemExit(2)


if __name__ == "__main__":
    main()
