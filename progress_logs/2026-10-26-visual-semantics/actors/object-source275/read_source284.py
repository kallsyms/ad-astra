"""Read only the two declared Crota objects and the owned player's identity.

Saved registry slots and full resource handles are re-resolved every time.
The source prop's creation may change; the glyph and player may not be replaced.
Every actual PINE read/reread is retained in order, including on refusal.
"""
import argparse
import importlib.util
import json
from pathlib import Path
import sys
import time

KEY = 0xCBF226C5
CONFIGS = {0: 0x8108E410, 1: 0x8108E411}
NULL = [0x811C9DC5, 0xFF00FFFF]
CODE = {0x214580: 0x333D0008, 0x214598: 0x309E0010, 0x2145A0: 0x4BFFCBF1,
        0x211248: 0x2C050004, 0x21124C: 0x41820114, 0x211370: 0x4BFFF6B1,
        0x211384: 0x4BF2B6E5, 0x2113CC: 0x7C4320CE, 0x2113D0: 0x7C40F9CE}


class CoherenceRead(RuntimeError):
    def __init__(self, message, partial=None):
        super().__init__(message)
        self.partial = partial


def load(name, path):
    spec = importlib.util.spec_from_file_location(name, path)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


class Journal:
    def __init__(self, client):
        self.client, self.reads = client, []
        self.value_count = 0

    def read(self, operation, address):
        if len(self.reads) >= 1000 or self.value_count >= 6000:
            raise RuntimeError("bounded native-read call budget exceeded")
        self.value_count += 1
        row = dict(operations=[[operation, address]])
        self.reads.append(row)
        try:
            value = self.client.read(operation, address)
        except BaseException as error:
            row["error"] = str(error)
            raise
        row["values"] = [value]
        return value

    def read_many(self, operations):
        if len(self.reads) >= 1000 or len(operations) > 1024 or self.value_count + len(operations) > 6000:
            raise RuntimeError("bounded native-read call budget exceeded")
        self.value_count += len(operations)
        row = dict(operations=[list(item) for item in operations])
        self.reads.append(row)
        try:
            values = self.client.read_many(operations)
        except BaseException as error:
            row["error"] = str(error)
            raise
        row["values"] = values
        if len(values) != len(operations):
            raise RuntimeError("incomplete PINE response")
        return values

    def words(self, address, count):
        return self.read_many([("read32", address + i * 4) for i in range(count)])

    def query_string(self, name):
        return self.client.query_string(name)

    def status(self):
        return self.client.status()


def registry(client):
    index = client.read("read16", 0x01A1DEC0)
    header = client.words(0x01917100, 3)
    if not 0 < index <= 1024 or not 0 < header[2] <= 4096:
        raise RuntimeError("selected registry header unsupported")
    pointer = 0x01917100 + header[0] + index * header[2] + 0x30
    if not 0x10000 <= pointer < 0x70000000 - 4:
        raise RuntimeError("selected registry pointer unsupported")
    root = client.read("read32", pointer)
    if not 0x10000 <= root < 0x70000000 - 0x80000:
        raise RuntimeError("selected registry storage unsupported")
    count = client.read("read32", root + 4)
    if not 0 < count <= 64:
        raise RuntimeError("selected registry key count unsupported")
    return dict(index=index, header=header, pointer=pointer, root=root, count=count)


def prepare_slots(client):
    selected = registry(client)
    keys = [client.words(selected["root"] + 8 + i * 20, 3) for i in range(selected["count"])]
    ordinal, = [i for i, row in enumerate(keys) if row[2] == KEY]
    key = keys[ordinal]
    if not 1 < key[0] <= 8192 or key[0] + key[1] > 16384:
        raise RuntimeError("exact Finale object registry span unsupported")
    slots = {str(index): client.words(selected["root"] + 0x510 + 28 * (key[1] + index), 3)
             for index in CONFIGS}
    return dict(registry=selected, key_ordinal=ordinal, key=key, slots=slots)


def controller(client, saved, index, resolve):
    selected = registry(client)
    if {k: v for k, v in selected.items() if k != "root"} != {
            k: v for k, v in saved["registry"].items() if k != "root"}:
        raise RuntimeError("selected registry lifetime changed")
    key_address = selected["root"] + 8 + saved["key_ordinal"] * 20
    slot_address = selected["root"] + 0x510 + 28 * (saved["key"][1] + index)
    slot = client.words(slot_address, 3)
    if client.words(key_address, 3) != saved["key"] or slot != saved["slots"][str(index)]:
        raise RuntimeError("full declared object slot changed")
    handle, offset, _ = slot
    if not 0 <= offset < 1 << 20:
        raise RuntimeError("object view offset unsupported")
    resource = resolve(client, handle) + offset
    if not 0x60000000 <= resource < 0x68000000 - 0x334:
        raise RuntimeError("object controller outside qualified runtime arena")
    header = client.words(resource, 3)
    if header != [CONFIGS[index], 0x334, 0x808007DD]:
        raise RuntimeError("exact object controller definition/type changed")
    sensor_handle = client.read("read32", resource + 0x104)
    sensor = resolve(client, sensor_handle)
    if not 0x10000 <= sensor < 0x70000000 - 0x44:
        raise RuntimeError("object sensor outside qualified storage")
    sensor_header = [KEY, 0x04000000 | index, 0x80800387, 0x808007D9]
    if client.words(sensor, 4) != sensor_header:
        raise RuntimeError("exact object sensor identity/type changed")
    generation = client.read("read32", resource + 0x110)
    enabled = client.read("read8", resource + 0x114)
    source = client.words(resource + 0x118, 2)
    sensed = client.words(resource + 0x1F0, 5)
    entity_reference = client.words(resource + 0x2E0, 2)
    pending = client.read_many([("read8", sensor + 0x15), ("read8", sensor + 0x42)])
    activity = client.read("read32", sensor + 0x3C)
    if not 1 <= generation <= 4 or enabled != 1 or sensed[1] >> 24 not in (0, 1):
        raise RuntimeError("object authority/presence outside declared fixture")
    if source not in (NULL, [KEY, 0x04000000]) or index == 0 and source != NULL:
        raise RuntimeError("object Source outside the two declared states")
    if (resolve(client, handle) + offset != resource or resolve(client, sensor_handle) != sensor
            or client.read("read32", resource + 0x104) != sensor_handle):
        raise CoherenceRead("object resource backing changed across read")
    if client.words(resource, 3) != header or client.words(sensor, 4) != sensor_header:
        raise RuntimeError("object source/type changed across read")
    if registry(client) != selected:
        raise CoherenceRead("selected registry storage changed during controller read")
    return dict(index=index, resource_handle=handle, resource=resource,
                sensor_handle=sensor_handle, sensor=sensor, sensor_header=sensor_header,
                generation=generation, enabled=enabled, source_words=source, sensed=sensed,
                pending=pending, activity=activity, entity_reference=entity_reference,
                applied=not any(pending) and sensed[0] == generation and sensed[1] >> 24 == 1)


def target(client, state, read_target):
    entry = dict(key=f"{KEY:08x}", variant=4, index=state["index"],
                 resource_address=state["resource"], sensor_address=state["sensor"],
                 auth_schema="808007d9", sense_schema="80800387", activity=state["activity"])
    result = read_target(client, entry, CONFIGS[state["index"]])
    if int(result["entity_handle"], 16) != state["entity_reference"][1]:
        raise CoherenceRead("object weak-reference owner changed before position read")
    flags = int(result["entity_flags"], 16)
    if flags & 4:
        raise RuntimeError("bound generic entity has removal mask4")
    after_flags = client.read("read32", result["entity_address"] + 4)
    if after_flags & 4:
        raise RuntimeError("bound generic entity acquired removal mask4")
    if after_flags != flags:
        raise CoherenceRead("generic entity flags changed across position read")
    return result


def observe(client, binding, *, context, resolve, read_target):
    stages = []

    def stage(label, function):
        start = len(client.reads)
        value = function()
        stages.append(dict(label=label, begin=start, end=len(client.reads)))
        return value

    before_context = stage("player_before", context)
    before = {str(index): stage("controller_before_" + str(index),
              lambda index=index: controller(client, binding["declared"], index, resolve)) for index in CONFIGS}
    if not before["0"]["applied"]:
        raise RuntimeError("held glyph is not applied with a live binding")
    glyph = stage("glyph", lambda: target(client, before["0"], read_target))
    if "glyph_owner" in binding and glyph["entity_handle"] != binding["glyph_owner"]:
        raise RuntimeError("held source glyph full owner changed")
    chalice = (stage("chalice", lambda: target(client, before["1"], read_target))
               if before["1"]["applied"] else None)
    after = {str(index): stage("controller_after_" + str(index),
             lambda index=index: controller(client, binding["declared"], index, resolve)) for index in CONFIGS}
    if before != after:
        raise CoherenceRead("object authority/presence changed across complete observation",
                            dict(controllers_before=before, controllers_after=after))
    after_context = stage("player_after", context)
    if before_context["identity"] != after_context["identity"]:
        raise RuntimeError("owned player/character/body lifetime changed")
    if chalice and chalice["sensed_selected_placement"] != 0:
        raise RuntimeError("chalice selected an undeclared placement")
    if chalice and chalice["entity_handle"] == glyph["entity_handle"]:
        raise RuntimeError("new chalice and held glyph unexpectedly share an owner")
    return dict(qualified=True, controllers=after, glyph=glyph, chalice=chalice,
                living=after_context["living"], identity=after_context["identity"],
                read_stages=stages, memory_writes=0, inputs_sent=0)


def dependencies(binding):
    """Load the frozen helpers once; each sample still performs all live guards."""
    sys.path.insert(0, str(Path(binding["tools"]).resolve(strict=True)))
    import rpcs3ctl
    from rpcs3_assist_probe import process_identity, player_snapshot, cache_snapshot
    from rpcs3_interaction_target import read_target
    from rpcs3_transition_state import verify_peer
    if rpcs3ctl.read_pid() != binding["process"][0] or process_identity() != tuple(binding["process"]):
        raise RuntimeError("existing standard controller PID/lifetime differs")
    verify_peer(28012, binding["process"][0])
    living = load("source_living010", Path(__file__).with_name("living010.py"))
    resource = load("source_resource008", Path(__file__).with_name("resource008.py"))
    living.CHARACTER = int(binding["character"], 16)
    return dict(rpcs3ctl=rpcs3ctl, process_identity=process_identity, verify_peer=verify_peer,
                living=living, resolve=resource.resolve_resource, uuid=resource.UUID,
                player_snapshot=player_snapshot, cache_snapshot=cache_snapshot, read_target=read_target)


def sample(native, binding, deps):
    client = Journal(native)
    started = time.time()
    clock = time.monotonic()

    def context():
        if (deps["process_identity"]() != tuple(binding["process"])
                or deps["rpcs3ctl"].read_pid() != binding["process"][0]):
            raise RuntimeError("owned process or standard controller lifetime changed")
        deps["verify_peer"](28012, binding["process"][0])
        if native.query_string("uuid") != deps["uuid"] or native.status()["status"] != "running":
            raise RuntimeError("native UUID/status differs")
        outer = client.read("read32", 0x01ABC8AC)
        if not 0x10000 <= outer < 0x70000000 - 0x94 or client.read("read32", outer + 0x90) != 32:
            raise RuntimeError("owned Finale Current32 required")
        who = deps["living"].living(client, binding["guardian"], player_snapshot=deps["player_snapshot"],
                                   cache_snapshot=deps["cache_snapshot"])
        identity = {key: who[key] for key in deps["living"].PLAYER_KEYS}
        if "player_identity" in binding and identity != binding["player_identity"]:
            raise RuntimeError("owned native character/body changed")
        return dict(identity=identity, living=who)

    try:
        if "declared" not in binding:
            binding["declared"] = prepare_slots(client)
        if client.read_many([("read32", address) for address in CODE]) != list(CODE.values()):
            raise RuntimeError("exact Source creation branch differs")
        result = observe(client, binding, context=context, resolve=deps["resolve"], read_target=deps["read_target"])
        if time.monotonic() - clock > 5:
            raise RuntimeError("bounded five-second read exceeded")
        return dict(status="sample", **result, start_unix=started, end_unix=time.time(), reads=client.reads)
    except BaseException as error:
        error.observation = dict(status="discarded_coherence_bracket" if isinstance(error, CoherenceRead) else "refused",
                                 error=str(error), partial=getattr(error, "partial", None),
                                 start_unix=started, end_unix=time.time(), reads=client.reads)
        raise


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("action", choices=("prepare", "sample"))
    parser.add_argument("--tools", type=Path, required=True)
    parser.add_argument("--pid", type=int, required=True)
    parser.add_argument("--start", type=int, required=True)
    parser.add_argument("--guardian", type=lambda value: int(value, 0), required=True)
    parser.add_argument("--character", required=True)
    parser.add_argument("--binding", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    character = int(args.character, 16)
    if args.output.exists() or not args.pid > 0 or not args.start > 0 or not 0 < character < 1 << 64:
        raise RuntimeError("fresh output and exact positive process/character required")
    expected = dict(process=[args.pid, args.start], guardian=args.guardian,
                    character=f"{character:016x}", tools=str(args.tools.resolve(strict=True)))
    binding = expected.copy() if args.action == "prepare" else json.loads(args.binding.read_text())
    if any(binding[key] != value for key, value in expected.items()):
        raise RuntimeError("prepared binding differs from requested process/Guardian/character/tools")
    if args.action == "prepare" and args.binding.exists():
        raise RuntimeError("fresh binding required")
    deps = dependencies(binding)
    native = deps["rpcs3ctl"].PineClient(28012)
    try:
        result = sample(native, binding, deps)
        if args.action == "prepare":
            state = result["controllers"]["1"]
            if (state["generation"] != 1 or state["source_words"] != NULL
                    or not state["applied"] or result["chalice"] is None):
                raise RuntimeError("prepared baseline requires the applied generation1 SourceNULL chalice")
            binding["player_identity"] = result["identity"]
            binding["glyph_owner"] = result["glyph"]["entity_handle"]
            binding["chalice_owner"] = result["chalice"]["entity_handle"]
            args.binding.write_text(json.dumps(binding, indent=2) + "\n")
    except BaseException as error:
        args.output.write_text(json.dumps(getattr(error, "observation", dict(status="refused", error=str(error))), indent=2) + "\n")
        raise
    args.output.write_text(json.dumps(result, indent=2) + "\n")


if __name__ == "__main__":
    main()
