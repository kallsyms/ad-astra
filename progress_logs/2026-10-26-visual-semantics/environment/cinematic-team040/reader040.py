"""Bounded read-only203 receiver qualification; no guest calls or writes."""

import argparse
import contextlib
import json
from pathlib import Path
import sys
import time

sys.path.insert(0, "/run/tools")
from rpcs3_assist_probe import process_identity
from rpcs3_sensor_catalog import catalog
from rpcs3ctl import PineClient
from rpcs3_ammo_pickups import checked_pointer


UUID = "PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a"
FILM_MANAGER = 0x01ACD25C
CURRENT_MANAGER = 0x01A1DC80
POOL = 0x01896D50
CODE = {
    0x00580AE4: 0x8B9F011C,
    0x00580BF0: 0x4BBB4499,
    0x00580BF8: 0x7C1C1800,
    0x001350B0: 0x8BC30009,
    0x00158118: 0x80C60050,
    0x002FBA24: 0x48437BF5,
    0x00733634: 0x80C600CC,
    0x0073347C: 0x808300CC,
    0x00109524: 0x80630008,
    0x00580AC8: 0x887F0110,
    0x0042C530: 0x80C30028,
    0x0042DEF8: 0x80A30028,
    0x0042AE5C: 0x809F0028,
    0x00204764: 0x80C30018,
    0x002596D8: 0x30630020,
}
PAIRS = {0x48: 0x01857C20, 0x98: 0x01857C58, 0x1B8: 0x01857CE0}


def pointer(value, size=4):
    # Shared guest-pointer domain only. Actual assets require their exact
    # source-declared size/type/self-reference below; readability is not type.
    if not isinstance(value, int) or not isinstance(size, int) or size < 0:
        raise RuntimeError("invalid pointer/extent type")
    return checked_pointer(value, size)


def bucket(handle):
    # Exact srawi/srwi/ori/and sequence used by the selected native readers.
    # Signed asset references use the extended bucket namespace; they are not
    # treated as missing or sent through a cached-handle-only mask.
    signed = handle if handle < 0x80000000 else handle - 0x100000000
    shifted = signed >> 13
    mask = ((shifted & 0xFFFFFFFF) >> 18) | 0x3FF
    return shifted & mask


class Resources:
    def __init__(self, client, evidence):
        self.client = client
        self.links = []
        self.extents = []
        self.roots = {}
        evidence["resource_links"] = self.links
        evidence["asset_bounds"] = self.extents
        evidence["resource_roots_raw"] = self.roots
        self.roots["root"] = client.read("read32", POOL)
        self.root = pointer(self.roots["root"])
        self.roots["tables"] = client.read("read32", self.root)
        self.tables = pointer(self.roots["tables"])

    def resolve(self, handle):
        if handle == 0xFFFFFFFF:
            raise RuntimeError("selected native reference is null")
        index = bucket(handle)
        if not 0 <= index <= 0x3FFF:
            raise RuntimeError("native reference bucket outside qualified bounds")
        link = {"handle": handle, "bank": index, "stage": "descriptor"}
        self.links.append(link)
        link["table"] = self.tables + index * 64
        table = pointer(link["table"], 64)
        data, stride, mask = self.client.read_many([
            ("read32", table + 0x10), ("read32", table + 0x30), ("read32", table + 0x34),
        ])
        link.update(data=data, stride=stride, mask=mask, stage="slot")
        if not 0 < stride <= 1 << 20:
            raise RuntimeError("selected native resource has invalid stride")
        link["slot"] = data + (handle & 0x1FFF) * stride
        slot = pointer(link["slot"], 12)
        indirect = self.client.read("read32", slot + 8)
        link.update(indirect=indirect, resolved=(slot - (indirect & mask)) & 0xFFFFFFFF,
                    stage="resolved")
        resolved = pointer(link["resolved"])
        link["stage"] = "complete"
        return resolved

    def asset(self, handle, size, class_offset, expected_class, tag_offset=None, expected_tag=None):
        root = self.resolve(handle)
        # Validate the complete known source span BEFORE reading its headers.
        pointer(root, size)
        if not 0 <= class_offset <= size - 4 or (tag_offset is not None and not 0 <= tag_offset <= size - 4):
            raise RuntimeError("selected asset header offset exceeds its declared source extent")
        addresses = [root, root + class_offset]
        expected = [size, expected_class]
        if tag_offset is not None:
            addresses.append(root + tag_offset)
            expected.append(expected_tag)
        observed = self.client.read_many([("read32", address) for address in addresses])
        bound = {"handle": handle, "root": root, "bytes": size, "addresses": addresses,
                 "expected": expected, "observed": observed}
        self.extents.append(bound)
        if observed != expected:
            raise RuntimeError("selected asset size/type/self-reference differs from exact source")
        pointer(root, size)
        return root

    def verify(self):
        if self.client.read_many([("read32", POOL), ("read32", self.root)]) != [self.root, self.tables]:
            raise RuntimeError("resource roots changed during qualification")
        for link in self.links:
            actual = self.client.read_many([
                ("read32", link["table"] + 0x10), ("read32", link["table"] + 0x30),
                ("read32", link["table"] + 0x34), ("read32", link["slot"] + 8),
            ])
            if actual != [link[key] for key in ("data", "stride", "mask", "indirect")]:
                raise RuntimeError("selected native resource indirection changed")
        for asset in self.extents:
            if self.client.read_many([("read32", address) for address in asset["addresses"]]) != asset["observed"]:
                raise RuntimeError("selected asset header/type/source changed")


def check_process(client, expected):
    if list(process_identity()) != list(expected) or client.query_string("uuid") != UUID or client.status()["status"] != "running":
        raise RuntimeError("owned process/image lifetime changed")
    if client.read_many([("read32", address) for address in CODE]) != list(CODE.values()):
        raise RuntimeError("selected203 instruction words differ from pristine source")


def qualify_player_team(client, loaded, resources, evidence):
    """Read the exact received child used by native00135088/00158110."""
    matches = [x for x in loaded["sensors"] if (x["key"], x["variant"], x["index"]) == ("4786c0e0", 12, 5)]
    if len(matches) != 1:
        raise RuntimeError("no unique primary common F12")
    entry = matches[0]
    if entry["auth_schema"] != "808022a5" or entry["sense_schema"] != "80802c30" or entry["initial_pending"] or entry["update_pending"]:
        raise RuntimeError("primary F12 schema or pending state differs")
    root = resources.resolve(entry["resource_handle"])
    header = client.read_many([("read32", root + x) for x in (0, 4, 8, 0x14, 0x1C)])
    if header != [0x80CD0D12, 0x27C, 0x8080295E, 0x80802236, entry["resource_handle"]] or root != entry["resource_address"]:
        raise RuntimeError("F12 received-provider class/source differs from qualified common player")
    sensor_handle = client.read("read32", root + 0x104)
    sensor = resources.resolve(sensor_handle)
    sensor_words = client.read_many([("read32", sensor + x) for x in (0, 4, 8, 12)])
    if sensor != entry["sensor_address"] or sensor_words != [0x4786C0E0, 0x0C000005, 0x80802C30, 0x808022A5]:
        raise RuntimeError("F12 controller metadata differs")
    provider_ref = client.read_many([("read32", root + 0x13C), ("read32", root + 0x140)])
    if provider_ref != [entry["resource_handle"], 0x180]:
        raise RuntimeError("F12 child is not the exact qualified received authority provider")
    provider = resources.resolve(provider_ref[0]) + provider_ref[1]
    character = client.read("read64", provider)
    team = client.read("read8", provider + 9)
    if character != 0x2000000011F35EC8 or team != 0:
        raise RuntimeError("F12 received character/Team is not the owned Team0 baseline")
    singleton, inputs = client.read_many([("read32", 0x01897C44), ("read32", 0x01B294F0)])
    if singleton != 0x01AB9D7C or client.read("read32", singleton) != 0x013E7CF0 or client.read("read32", 0x013E7CF0 + 0x98) != 0x01853EC8 or client.read("read32", 0x01853EC8) != 0x002FBA10:
        raise RuntimeError("local-player selector implementation differs")
    pointer(inputs, 0xD0)
    selected = client.read("read32", inputs + 0xCC)
    if selected == 0xFFFFFFFF or selected & 0xFFFF:
        raise RuntimeError("native local-player selector is not active slot0")
    manager, players, stride, capacity = client.read_many([("read32", a) for a in (0x01A1D720,0x01A1D728,0x01A1D72C,0x01A1D730)])
    if not 1 <= capacity <= 20:
        raise RuntimeError("native player capacity outside qualified bound")
    pointer(players, capacity * 0x1B0)
    pointer(manager, 12)
    bitmap_owner = pointer(client.read("read32", manager + 8), 12)
    bitmap = pointer(client.read("read32", bitmap_owner + 8))
    if not client.read("read32", bitmap) & 1:
        raise RuntimeError("native selected player slot0 is inactive")
    if stride != 0x1B0:
        raise RuntimeError("native player row namespace differs")
    keys = client.read_many([("read64", players + i * stride + 0x18) for i in range(capacity)])
    matching = [i for i, key in enumerate(keys) if key == character]
    if matching != [0]:
        raise RuntimeError("single local primary character is not uniquely native player slot0")
    row = players
    row_words = client.read_many([("read32", row + x) for x in (0x50, 0x54)])
    if row_words[0] != entry["resource_handle"]:
        raise RuntimeError("local native player getter points to another F12 source")
    cache = client.read_many([("read32", root + 0x144 + i * 4) for i in range(0x74 // 4)])
    # This received buffer supplies Team, not sensed readiness. Actual sensed
    # content2/Ready/Started remains an independent queued-server guard.
    value = dict(resource=root, handle=entry["resource_handle"], header=header, sensor=sensor,
                 sensor_handle=sensor_handle, sensor_words=sensor_words, provider_ref=provider_ref,
                 provider=provider, character=character, Team=team, players=players, stride=stride,
                 player_row=row, row_words=row_words, cache=cache,
                 local_selection=dict(singleton=singleton,inputs=inputs,selected=selected,manager=manager,
                                      capacity=capacity,bitmap_owner=bitmap_owner,bitmap=bitmap))
    evidence["owned_F12"] = value
    recheck_player_team(client, value)
    return value


def recheck_player_team(client, value):
    root, row = value["resource"], value["player_row"]
    local = value["local_selection"]
    roots = client.read_many([("read32", a) for a in (0x01897C44,0x01B294F0,0x01A1D720,0x01A1D730)])
    if roots != [local["singleton"],local["inputs"],local["manager"],local["capacity"]] or client.read("read32",local["inputs"]+0xCC) != local["selected"] or client.read("read32",local["manager"]+8) != local["bitmap_owner"] or client.read("read32",local["bitmap_owner"]+8) != local["bitmap"] or not client.read("read32",local["bitmap"]) & 1:
        raise RuntimeError("native local-player selection/liveness changed")
    actual = client.read_many([("read32", 0x01A1D728), ("read32", 0x01A1D72C),
                              ("read64", row + 0x18), ("read32", row + 0x50), ("read32", row + 0x54),
                              ("read32", root + 0x13C), ("read32", root + 0x140),
                              ("read64", value["provider"]), ("read8", value["provider"] + 9)])
    expected = [value["players"], value["stride"], value["character"], *value["row_words"],
                *value["provider_ref"], value["character"], 0]
    cache = client.read_many([("read32", root + 0x144 + i * 4) for i in range(0x74 // 4)])
    header = client.read_many([("read32", root + x) for x in (0, 4, 8, 0x14, 0x1C)])
    sensor_words = client.read_many([("read32", value["sensor"] + x) for x in (0, 4, 8, 12)])
    if actual != expected or cache != value["cache"] or header != value["header"] or sensor_words != value["sensor_words"] or client.read("read32", root + 0x104) != value["sensor_handle"]:
        raise RuntimeError("owned F12 player/provider/Team changed during qualification")


def qualify(client, expected_process, activation, evidence=None, *, phase=2, team=-1, active=True):
    evidence = {} if evidence is None else evidence
    started = time.time()
    evidence["started"] = started
    evidence["expected_process"] = list(expected_process)
    check_process(client, expected_process)
    current = pointer(client.read("read32", CURRENT_MANAGER), 0x1110)
    if client.read("read32", current + 0x110C) != 17:
        raise RuntimeError("native current is not full slice17")
    loaded = catalog(client)
    evidence["loaded_catalog"] = loaded
    matches = [entry for entry in loaded["sensors"] if
               (entry["key"], entry["variant"], entry["index"]) == ("5c6751f4", 6, 0)]
    if len(matches) != 1 or matches[0]["auth_schema"] != "8080254d" or matches[0]["initial_pending"]:
        raise RuntimeError("exact initialized203 F6 resource is not unique")
    entry = matches[0]
    evidence["sensor"] = entry
    f6 = pointer(entry["resource_address"], 0x1E0)
    resources = Resources(client, evidence)
    resource_base = resources.resolve(entry["resource_handle"])
    if not 0 <= f6 - resource_base < 1 << 20:
        raise RuntimeError("F6 catalog resource offset is outside qualified bounds")
    sensor_handle = client.read("read32", f6 + 0x104)
    sensor = pointer(resources.resolve(sensor_handle), 0x44)
    sensor_words = client.read_many([("read32", sensor + offset) for offset in (0, 4, 12)])
    if sensor != entry["sensor_address"] or sensor_words != [0x5C6751F4, 6 << 24, 0x8080254D] or client.read("read8", sensor + 0x15):
        raise RuntimeError("F6 catalog/resource/sensor binding changed")
    definition_handle, definition_offset = client.read_many([("read32", f6), ("read32", f6 + 4)])
    if definition_offset != 0x220:
        raise RuntimeError("F6 definition offset differs from the placed source")
    definition_root = resources.asset(definition_handle, 749, 0x228, 0x80802286,
                                      0x220, 0x80C3E01B)
    definition = pointer(definition_root + definition_offset, 0x48)
    evidence["F6_definition"] = definition
    if client.read("read32", definition + 0x44) != 0x99E41606:
        raise RuntimeError("F6 does not name the selected authored film")
    manager = pointer(client.read("read32", FILM_MANAGER), 0x1354 + 32 * 32)
    count = client.read("read32", manager + 0x1350)
    evidence["film_manager"] = manager
    evidence["film_count"] = count
    provider_class, table, methods = client.read_many([
        ("read32", 0x018C0090), ("read32", 0x018C0094), ("read32", 0x018C0098),
    ])
    evidence["provider_registry"] = [provider_class, table, methods]
    if not 0 < count <= 32 or not provider_class or table != 0x01366890 or methods != 38:
        raise RuntimeError("film manager/provider registry is not initialized as qualified")
    candidates = []
    evidence["bounded_entries"] = []
    for index in range(count):
        address = manager + 0x1354 + index * 32
        values = client.read_many([("read32", address + offset) for offset in range(8, 32, 4)])
        observed = {"entry": address, "raw_words": values}
        evidence["bounded_entries"].append(observed)
        component, view_offset, metadata_handle, datum, runtime_offset, native_class = values
        if view_offset != 25440 or native_class != provider_class:
            continue
        metadata = resources.asset(metadata_handle, 512, 8, 0x80800957)
        size, relative = client.read_many([("read32", metadata + 0xC), ("read32", metadata + 0x10)])
        observed["metadata"] = metadata
        observed["metadata_count_relative"] = [size, relative]
        if size != 29 or relative != 0x10:
            continue
        pairs = {offset: client.read_many([("read32", metadata + relative + offset), ("read32", metadata + relative + offset + 4)])
                 for offset in PAIRS}
        observed["pairs"] = pairs
        if pairs != {offset: [opd, 0] for offset, opd in PAIRS.items()}:
            continue
        # Native004257b0/00425c00 resolve entry+14, then ADD entry+18.
        # The serialized export adjustment is distinct from this live offset.
        datum_base = resources.resolve(datum)
        receiver = pointer(datum_base + runtime_offset, 208)
        observed["receiver_datum_base"] = datum_base
        observed["receiver_runtime_offset"] = runtime_offset
        source_handle, source_offset = client.read_many([("read32", receiver), ("read32", receiver + 4)])
        observed["receiver"] = receiver
        observed["receiver_definition_ref"] = [source_handle, source_offset]
        source = resources.asset(source_handle, 39932, 25364 + 8, 0x80802B63,
                                 25364, 0x80C3E02E)
        if source_offset != 25364 or source != resources.resolve(component):
            continue
        provider_definition = pointer(source + source_offset, 0x40)
        if client.read("read32", provider_definition + 0x30) != 0x99E41606:
            continue
        candidates.append({"entry": address, "entry_words": values, "metadata": metadata,
                           "receiver": receiver, "definition": provider_definition, "pairs": pairs,
                           "receiver_definition_ref": [source_handle, source_offset]})
    if len(candidates) != 1:
        raise RuntimeError(f"bounded film-manager entries yield {len(candidates)} exact receivers")
    selected = candidates[0]
    receiver, provider_definition = selected["receiver"], selected["definition"]
    player = qualify_player_team(client, loaded, resources, evidence)
    raw = client.read_many([
        ("read32", f6 + 0x108), ("read32", f6 + 0x10C), ("read8", f6 + 0x110), ("read8", f6 + 0x111),
        ("read8", f6 + 0x1DC), ("read32", receiver + 0x28), ("read8", receiver + 0x21),
        ("read8", receiver + 0x22), ("read8", receiver + 0x20), ("read8", provider_definition + 0x34),
    ])
    evidence["selected"] = selected
    evidence["raw_F6_and_provider_words"] = raw
    full_authority = client.read_many([("read32", f6 + 0x108 + i*4) for i in range(0xD4//4)])
    source_words = client.read_many([("read32", f6+0x114),("read8",f6+0x118),("read16",f6+0x11A)])
    participants = client.read_many([("read32",f6+0x120),("read64",f6+0x124),("read32",f6+0x1A4),("read32",f6+0x1D8)])
    if source_words != [0x811C9DC5,255,65535] or participants != [1,0x2000000011F35EC8,0,0]:
        raise RuntimeError("F6 null Source/owned participant setup differs")
    evidence["full_F6_authority_words"] = full_authority
    native_team = client.read("read8", f6 + 0x11C)
    native_team = native_team if native_team < 128 else native_team - 256
    if raw[:5] != [activation, phase, 1, 0, int(active)] or native_team != team:
        raise RuntimeError("F6 phase/team/local playback differs from the exact stage")
    provider_active, status, pending, mode, flag = raw[5:]
    signed_status = status if status < 128 else status - 256
    busy = provider_active != 0xFFFFFFFF or signed_status in (0, 1) or pending != 0
    if busy != bool(active) or flag != 0 or mode != 0:
        raise RuntimeError("authored provider activity/mode differs from the exact stage")
    roots = client.read_many([("read32", CURRENT_MANAGER), ("read32", current + 0x110C), ("read32", FILM_MANAGER), ("read32", manager + 0x1350)])
    if roots != [current, 17, manager, count]:
        raise RuntimeError("current/film-manager roots changed during qualification")
    # A stable pool alone does not establish that the selected manager row or
    # F6 activation still names this playback. Re-read the exact identity words.
    identity_requests = [("read32", selected["entry"] + offset) for offset in range(8, 32, 4)]
    identity_requests += [("read32", f6), ("read32", f6 + 4)]
    identity_requests += [("read32", receiver), ("read32", receiver + 4)]
    identity_requests += [("read32", selected["metadata"] + 0xC), ("read32", selected["metadata"] + 0x10)]
    for offset in PAIRS:
        identity_requests += [("read32", selected["metadata"] + 0x10 + offset),
                              ("read32", selected["metadata"] + 0x10 + offset + 4)]
    identity_expected = selected["entry_words"] + [definition_handle, definition_offset]
    identity_expected += selected["receiver_definition_ref"] + [29, 0x10]
    for opd in PAIRS.values():
        identity_expected += [opd, 0]
    identity_actual = client.read_many(identity_requests)
    playback_requests = [("read32", f6 + 0x108), ("read32", f6 + 0x10C),
                         ("read8", f6 + 0x110), ("read8", f6 + 0x111), ("read8", f6 + 0x1DC)]
    playback_actual = client.read_many(playback_requests)
    evidence["final_identity_words"] = identity_actual
    evidence["final_F6_playback_words"] = playback_actual
    if identity_actual != identity_expected or playback_actual != raw[:5]:
        raise RuntimeError("selected manager/receiver/metadata or F6 playback identity changed")
    if client.read_many([("read32",f6+0x108+i*4) for i in range(0xD4//4)]) != full_authority:
        raise RuntimeError("F6 authority changed during the full bracket")
    if client.read("read8", f6 + 0x11C) != (team & 255):
        raise RuntimeError("F6 Team changed at the final bracket")
    recheck_player_team(client, player)
    resources.verify()
    if client.read("read32", f6 + 0x104) != sensor_handle or client.read_many([("read32", sensor + offset) for offset in (0, 4, 12)]) != sensor_words:
        raise RuntimeError("exact F6 sensor binding changed after the bounded read")
    check_process(client, expected_process)
    return {"status": "qualified-readonly", "started": started, "finished": time.time(),
            "process": list(expected_process), "uuid": UUID, "current_manager": current, "full_slice": 17,
            "sensor": entry, "F6_definition": definition, "F6_Team": native_team, "owned_F12": player, "film_manager": manager, "film_count": count,
            "selected": selected, "raw_F6_and_provider_words": raw,
            "predicate_busy": busy, "predicted_branch": "configured-transition" if mode == 0 else "direct-request",
            "resource_roots": {"root": resources.root, "tables": resources.tables}, "resource_links": resources.links, "asset_bounds": resources.extents,
            "limits": ["Source-predicted branch from bounded reads,not execution tracing.",
                       "PINE batches are not atomic; whole source/owner/Started and original visual gates remain separate.",
                       "No guest call/write/controller action; no stop/drain/audio or visual effect inferred."]}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--pid", type=int, required=True)
    parser.add_argument("--start", type=int, required=True)
    parser.add_argument("--activation", type=int, required=True)
    parser.add_argument("--stage", choices=("mismatch","control","match","cleanup"), required=True)
    parser.add_argument("--memory-fixture", type=Path, help="Offline sparse memory fixture; never opens PINE")
    parser.add_argument("--ipc-port", type=int, default=28012)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    if args.output.exists() or not 0 <= args.activation <= 0x7FFFFFFF:
        raise RuntimeError("fresh output and exact signed activation required")
    evidence = {}
    try:
        expected = {"mismatch":(2,1,False),"control":(3,1,False),"match":(2,0,True),"cleanup":(2,-1,True)}[args.stage]
        with contextlib.ExitStack() as stack:
            if args.memory_fixture:
                from unittest.mock import patch
                fixture = json.loads(args.memory_fixture.read_text())
                if fixture.get("offline_only") is not True or fixture["process"] != [args.pid,args.start]:
                    raise RuntimeError("invalid offline fixture process binding")
                class MemorySnapshot:
                    def read(self, kind, address):
                        size = {"read8":1,"read16":2,"read32":4,"read64":8}[kind]
                        return int.from_bytes(bytes(fixture["bytes"].get(str(address+i),0) for i in range(size)),"big")
                    def read_many(self, requests):
                        return [self.read(kind,address) for kind,address in requests]
                    def status(self):
                        return {"status":"running"}
                    def query_string(self, name):
                        return {"uuid":UUID,"id":"NPUB31202","game-version":"01.24"}[name]
                client = MemorySnapshot()
                stack.enter_context(patch.object(sys.modules[__name__],"process_identity",return_value=tuple(fixture["process"])))
                stack.enter_context(patch.object(sys.modules[__name__],"catalog",return_value={"sensors":fixture["sensors"]}))
            else:
                client = PineClient(args.ipc_port)
            result = qualify(client, (args.pid,args.start), args.activation, evidence,
                             phase=expected[0],team=expected[1],active=expected[2])
            result["stage"] = args.stage
            result["offline_memory_fixture"] = bool(args.memory_fixture)
    except Exception as error:
        result = {"status": "refused-readonly", "error_type": type(error).__name__, "error": str(error),
                  "finished": time.time(), "bounded_context": evidence}
        with args.output.open("x") as stream:
            json.dump(result, stream, indent=2)
            stream.write("\n")
        raise SystemExit(2) from error
    with args.output.open("x") as stream:
        json.dump(result, stream, indent=2)
        stream.write("\n")


if __name__ == "__main__":
    main()
