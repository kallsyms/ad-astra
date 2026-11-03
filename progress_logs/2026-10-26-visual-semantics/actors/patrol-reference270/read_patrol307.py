"""One owned Steppes terminal/filter read with ordered raw address journals."""
import argparse
import json
from pathlib import Path
import time

import source_native284 as support
import linked061
import patrol_receiver299

KEYS = {"terminal": (0x639C0B08, 4, 1, 0x80800387, 0x808007D9),
        "filter": (0x0EC11855, 33, 183, 0xFFFFFFFF, 0x80800750)}
NULL = [0x811C9DC5, 0xFF00FFFF]
FILTER_REFERENCE = [0x0EC11855, 0x210000B7]
CODE = {0x5764B4: 0x93F90038, 0x5764BC: 0x9BD9003C, 0x5764C4: 0xB3B9003E}


def declare(client):
    selected = support.registry(client)
    keys = [client.words(selected["root"] + 8 + index * 20, 3) for index in range(selected["count"])]
    entries = {}
    for name, (key, family, index, sense, auth) in KEYS.items():
        ordinal, = [position for position, row in enumerate(keys) if row[2] == key]
        row = keys[ordinal]
        if not index < row[0] <= 8192 or row[0] + row[1] > 16384:
            raise RuntimeError("exact installed registry span unsupported")
        slot = client.words(selected["root"] + 0x510 + 28 * (row[1] + index), 3)
        entries[name] = dict(ordinal=ordinal, key=row, slot=slot)
    return dict(registry=selected, entries=entries)


def controller(client, binding, name, resolve):
    before = support.registry(client)
    saved = binding["declared"]
    if {key: value for key, value in before.items() if key != "root"} != {
            key: value for key, value in saved["registry"].items() if key != "root"}:
        raise RuntimeError("selected registry lifetime changed")
    entry = saved["entries"][name]
    key, family, index, sense, auth = KEYS[name]
    key_address = before["root"] + 8 + entry["ordinal"] * 20
    slot_address = before["root"] + 0x510 + 28 * (entry["key"][1] + index)
    slot = client.words(slot_address, 3)
    if client.words(key_address, 3) != entry["key"] or slot != entry["slot"]:
        raise RuntimeError("full terminal/filter resource slot changed")
    handle, offset, _ = slot
    if not 0 <= offset < 1 << 20:
        raise RuntimeError("resource view offset unsupported")
    address = resolve(client, handle) + offset
    patrol_receiver299.runtime(address, 0x2A0 if name == "filter" else 0x334)
    header = client.words(address, 3)
    if name == "terminal" and header != [0x80CC2FBD, 0x334, 0x808007DD]:
        raise RuntimeError("exact terminal controller definition changed")
    if name == "filter" and (header[2] != 0x8080069E or not 0x2A0 <= header[1] <= 0x10000):
        raise RuntimeError("F33 definition/layout differs from the qualified native consumer")
    if name == "filter" and "filter_definition" in binding and header != binding["filter_definition"]:
        raise RuntimeError("prepared filter full source definition changed")
    sensor_handle = client.read("read32", address + 0x104)
    sensor = resolve(client, sensor_handle)
    expected = [key, family << 24 | index, sense, auth]
    if client.words(sensor, 4) != expected:
        raise RuntimeError("exact terminal/filter full sensor identity changed")
    pending = client.read_many([("read8", sensor + offset) for offset in (0x15, 0x42)])
    if any(value not in (0, 1) for value in pending):
        raise RuntimeError("native dispatch flag outside Boolean domain")
    if any(pending):
        raise support.CoherenceRead("terminal/filter authority dispatch is pending")
    result = dict(resource=address, handle=handle, sensor=sensor, sensor_handle=sensor_handle,
                  header=header, sensor_header=expected, activity=client.read("read32", sensor + 0x3C))
    if name == "filter":
        cache = client.words(address + 0x110, 0x190 // 4)
        if cache[0] != 0:
            raise RuntimeError("same-scene filter is not the required actual empty cached program")
        result["cache_words"] = cache
    else:
        generation = client.read("read32", address + 0x110)
        enabled = client.read("read8", address + 0x114)
        source = client.words(address + 0x118, 2)
        sensed = client.words(address + 0x1F0, 5)
        reference = client.words(address + 0x2E0, 2)
        count = client.read("read32", address + 0x120)
        if (not 1 <= generation <= 32 or enabled != 1 or source != NULL or count != 3
                or sensed[0] != generation or sensed[1] >> 24 != 1):
            raise RuntimeError("applied live fixed-generation terminal baseline required")
        if "generation" in binding and generation != binding["generation"]:
            raise RuntimeError("held terminal generation changed")
        # 576408/576414 compares the CURRENT type object's first word; its
        # BSS contents are not a static ELF constant or the serialized GUID.
        type_object = client.read("read32", 0x018F1E20)
        if type_object != 0x01BD3D28:
            raise RuntimeError("source-qualified Patrol argument type cell changed")
        type_id = client.read("read32", type_object)
        if type_id in (0, 0xFFFFFFFF):
            raise RuntimeError("Patrol argument materialized type ID is uninitialized")
        arguments = client.words(address + 0x130, 3 * 0x40 // 4)
        argument, = [arguments[index * 16:(index + 1) * 16] for index in range(3)
                     if arguments[index * 16] == type_id]
        if argument[4] >> 24 != 1 or argument[5:7] not in (NULL, FILTER_REFERENCE):
            raise RuntimeError("native Patrol argument must remain available with an allowed Reference")
        result.update(generation=generation, enabled=enabled, source=source, sensed=sensed,
                      entity_reference=reference, arguments=arguments, reference_words=argument[5:7],
                      argument_type_object=type_object, argument_type_id=type_id)
        if (client.read("read32", 0x018F1E20) != type_object
                or client.read("read32", type_object) != type_id):
            raise RuntimeError("full Patrol argument type identity changed")
    if (resolve(client, handle) + offset != address or resolve(client, sensor_handle) != sensor
            or client.read("read32", address + 0x104) != sensor_handle):
        raise support.CoherenceRead("terminal/filter backing moved across read")
    if client.words(address, 3) != header or client.words(sensor, 4) != expected:
        raise RuntimeError("full terminal/filter source identity changed")
    if support.registry(client) != before:
        raise support.CoherenceRead("registry storage moved across read")
    return result


def sample(native, binding, deps):
    client = support.Journal(native)
    started, clock = time.time(), time.monotonic()
    stages = []

    def stage(label, function):
        begin = len(client.reads)
        value = function()
        stages.append(dict(label=label, begin=begin, end=len(client.reads)))
        return value

    def context():
        if (deps["rpcs3ctl"].read_pid() != binding["process"][0]
                or deps["process_identity"]() != tuple(binding["process"])):
            raise RuntimeError("owned standard process/lifetime changed")
        deps["verify_peer"](28012, binding["process"][0])
        if native.query_string("uuid") != deps["uuid"] or native.status()["status"] != "running":
            raise RuntimeError("native executable/status changed")
        director = client.read("read32", 0x01ABC8AC)
        if not 0x10000 <= director < 0x70000000 - 0x94 or client.read("read32", director + 0x90) != 56:
            raise RuntimeError("owned Steppes Current56 required")
        living = deps["living"].living(client, binding["guardian"], player_snapshot=deps["player_snapshot"],
                                       cache_snapshot=deps["cache_snapshot"])
        identity = {key: living[key] for key in deps["living"].PLAYER_KEYS}
        if "player_identity" in binding and identity != binding["player_identity"]:
            raise RuntimeError("owned character/body lifetime changed")
        return dict(identity=identity, living=living)

    try:
        if "declared" not in binding:
            binding["declared"] = declare(client)
        if client.read_many([("read32", address) for address in CODE]) != list(CODE.values()):
            raise RuntimeError("exact native Patrol argument consumer changed")
        before_player = stage("player_before", context)
        before = {name: stage(name + "_before", lambda name=name: controller(client, binding, name, deps["resolve"])) for name in KEYS}
        terminal = before["terminal"]
        entry = dict(key="639c0b08", variant=4, index=1, auth_schema="808007d9", sense_schema="80800387",
                     resource_address=terminal["resource"], sensor_address=terminal["sensor"], activity=terminal["activity"])
        target = stage("terminal_entity", lambda: deps["read_target"](client, entry, 0x80CC2FBD))
        if (int(target["entity_handle"], 16) != terminal["entity_reference"][1]
                or "terminal_owner" in binding and target["entity_handle"] != binding["terminal_owner"]
                or int(target["entity_flags"], 16) & 4):
            raise RuntimeError("full terminal entity owner changed or removal mask4 set")
        linked = linked061.Reader(client)
        receiver = stage("patrol_receiver", lambda: patrol_receiver299.receiver(linked, target["entity_address"], int(target["entity_handle"], 16)))
        if int(target["entity_flags"], 16) != receiver["entity_flags"]:
            raise support.CoherenceRead("terminal flags changed across entity/interface reads", dict(target=target, receiver=receiver))
        if not receiver["available"] or receiver["source_words"] != terminal["reference_words"]:
            raise support.CoherenceRead("Patrol receiver/cache not coherently applied", dict(terminal=terminal, receiver=receiver))
        after = {name: stage(name + "_after", lambda name=name: controller(client, binding, name, deps["resolve"])) for name in KEYS}
        after_player = stage("player_after", context)
        if before != after:
            raise support.CoherenceRead("terminal/filter cache changed across whole read", dict(before=before, after=after))
        if before_player["identity"] != after_player["identity"]:
            raise RuntimeError("full owned player lifetime changed across read")
        if time.monotonic() - clock > 5:
            raise RuntimeError("bounded five-second read exceeded")
        return dict(status="sample", qualified=True, controllers=after, target=target, receiver=receiver,
                    identity=after_player["identity"], living=after_player["living"], read_stages=stages,
                    reads=client.reads, start_unix=started, end_unix=time.time(), memory_writes=0, inputs_sent=0)
    except BaseException as error:
        error.observation = dict(status="discarded_coherence_bracket" if isinstance(error, (support.CoherenceRead, patrol_receiver299.CoherenceRead)) else "refused",
                                 error=str(error), partial=getattr(error, "partial", None), reads=client.reads,
                                 read_stages=stages, start_unix=started, end_unix=time.time())
        raise


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("action", choices=("prepare", "sample"))
    parser.add_argument("--tools", type=Path, required=True)
    for name in ("pid", "start", "guardian"):
        parser.add_argument("--" + name, type=lambda value: int(value, 0), required=True)
    parser.add_argument("--character", required=True)
    parser.add_argument("--binding", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    expected = dict(process=[args.pid, args.start], guardian=args.guardian,
                    character=f"{int(args.character, 16):016x}", tools=str(args.tools.resolve(strict=True)))
    if args.output.exists() or args.action == "prepare" and args.binding.exists():
        raise RuntimeError("fresh output/preparation paths required")
    binding = expected.copy() if args.action == "prepare" else json.loads(args.binding.read_text())
    if any(binding[key] != value for key, value in expected.items()):
        raise RuntimeError("prepared process/character/tools identity differs")
    deps = support.dependencies(binding)
    try:
        result = sample(deps["rpcs3ctl"].PineClient(28012), binding, deps)
        if args.action == "prepare":
            if result["receiver"]["source_words"] != NULL:
                raise RuntimeError("prepared baseline requires actual ReferenceNULL")
            binding.update(player_identity=result["identity"], terminal_owner=result["target"]["entity_handle"],
                           generation=result["controllers"]["terminal"]["generation"],
                           filter_definition=result["controllers"]["filter"]["header"])
            args.binding.write_text(json.dumps(binding, indent=2) + "\n")
    except BaseException as error:
        args.output.write_text(json.dumps(getattr(error, "observation", dict(status="refused", error=str(error))), indent=2) + "\n")
        raise
    args.output.write_text(json.dumps(result, indent=2) + "\n")


if __name__ == "__main__":
    main()
