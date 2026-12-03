#!/usr/bin/env python3
"""Join the native station volumes, singleton player filter and F27 getter.

This exports a query contract, never an observed deposit or Voltage stack.
Requires the exact private build56578 executable, source closure and Capstone.
"""

import argparse
import hashlib
from pathlib import Path
import struct

from orbis_ownership_contract import Image
from roi_raid_aksis_input_contract import merged_tags
from roi_strike_contract import pointer, read_json, u32, write_json


REGISTRY = 0x9248431D


def export(args, mutations=None):
    image = Image(args.native_image)
    tags = merged_tags(args.tags)
    sources = {}
    mutations = mutations or {}

    def get(tag):
        blob = tags.get(tag, 0x80800861)
        if blob is None:
            raise ValueError("station controller source is absent")
        sources[f"{tag:08x}"] = dict(size=len(blob), sha256=hashlib.sha256(blob).hexdigest())
        return mutations.get(tag, blob)

    controllers = read_json(args.encounter_source)["controllers"]
    configs = sorted({int(row["config_tag"], 16) for row in controllers if row["key"] == f"{REGISTRY:08x}"})
    if len(configs) != 97:
        raise ValueError("Foundry managed controller closure changed")
    references = {index: [] for index in range(92, 95)}
    for tag in configs:
        blob = get(tag)
        for index, hits in references.items():
            needle = struct.pack("<II", REGISTRY, index << 16 | 33)
            start = 0
            while (offset := blob.find(needle, start)) >= 0:
                hits.append(dict(config=f"{tag:08x}", offset=offset))
                start = offset + 1
    if references != {index: [dict(config=f"{0x8179EE5B + index - 92:08x}", offset=1016)]
                       for index in range(92, 95)}:
        raise ValueError("station filter gained another explicit managed source consumer")

    stations = []
    for station in range(3):
        filter_tag, monitor_tag = 0x8179EE5B + station, 0x8179EE79 + station
        for tag, schema, runtime, family, index, bubble, sense, authority in (
                (filter_tag, 0x8080069E, 0x8080071C, 33, 92 + station, -1, 0xFFFFFFFF, 0x80800750),
                (monitor_tag, 0x80800733, 0x808007CC, 27, 89 + station, 21, 0x8080077E, 0x80800671)):
            blob = get(tag)
            root = pointer(blob, 24)
            if root is None or u32(blob, root - 4) != schema or u32(blob, root + 16) != runtime or (
                    *struct.unpack_from("<IIi", blob, root + 64), u32(blob, root + 84), u32(blob, root + 88)) != (
                    REGISTRY, index << 16 | family, bubble, sense, authority):
                raise ValueError("station native controller definition changed")
            if family == 27 and struct.unpack_from("<II", blob, root + 104) != (REGISTRY, (124 + station) << 16 | 58):
                raise ValueError("station monitor lost its fixed source volume")
        stations.append(dict(station=station, filter=f"9248431d:33:{92+station}",
            monitor=f"9248431d:27:{89+station}", volume=f"9248431d:58:{124+station}",
            filter_config=f"{filter_tag:08x}", monitor_config=f"{monitor_tag:08x}"))

    monitor = read_json(args.monitor_proof)
    player = read_json(args.player_proof)
    code = {}
    for address, prior in {**monitor["functions"], "00125e10": player["code"]["00125e10"]}.items():
        blob = image.read(int(address, 16), prior["length"])
        if hashlib.sha256(blob).hexdigest() != prior["sha256"]:
            raise ValueError("qualified native monitor/player-reference instructions changed")
        code[address] = prior
    for address in (0x126A20, 0x127170):
        body = image.function(address)
        if int(body["start"], 16) != address:
            raise ValueError("native filter set helper boundary changed")
        code[f"{address:08x}"] = body
    selected = {
        0x127E56: ("call", "0x127170"), 0x127E78: ("cmp", "eax, 0x3a"),
        0x1280BD: ("call", "0x115aa0"), 0x1280C7: ("call", "0x126a20"),
        0x1280D0: ("inc", "dword ptr [r12 + 0x1b8]"),
        0x126A38: ("cmp", "dword ptr [rdi + rdx*4 + 4], esi"),
        0x127181: ("mov", "dword ptr [r14], 0"), 0x1271A6: ("call", "0x126a50"),
    }
    actual = {int(row["rva"], 16): (row["operation"], row["operands"])
              for function in code.values() for row in function["instructions"]}
    if any(actual.get(address) != instruction for address, instruction in selected.items()):
        raise ValueError("native station filtered-volume membership producer changed")
    return dict(version=1, build="56578.17.04.12.1251.evil", native_image_sha256=image.sha256,
        stations=stations, source_hashes=sources, explicit_filter_references=references,
        player_reference_filter=player["player_reference_filter"], code=code,
        native_query=dict(authority="80800671", report="8080077e", count_field=0, echo_field=1,
            semantics="F33 resolves its exact F12 unit. F27 enumerates its fixed F58 occupancy and increments only for an entity in the F33 result set. The echoed identifier is a query challenge."),
        policy=dict(trigger="genuine named player incident107", receipt_window_ms=1200,
            require="one simulator owns all six domains; whole query write; newer latest reports for all three; unique singleton count1; original target still current; whole Eater restoration",
            original_emitter="sourceAdmission/sourceJoin", query_simulator="querySourceAdmission/querySourceJoin"),
        limits=["No native station attribution has been observed by this exporter.",
                "No position is present in native incident107; this is a subsequent bounded occupancy query.",
                "Attribution grants no generator charge, Voltage stack, reward or completion.",
                "The ordinary interaction UI criterion bypass flag0x10 caller remains unqualified."])


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--native-image", type=Path, required=True)
    parser.add_argument("--tags", type=Path, action="append", required=True)
    parser.add_argument("--encounter-source", type=Path, required=True)
    parser.add_argument("--monitor-proof", type=Path, required=True)
    parser.add_argument("--player-proof", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    parser.add_argument("--validate", action="store_true")
    args = parser.parse_args()
    result = export(args)
    if args.validate:
        tags = merged_tags(args.tags)
        controls = []
        for name, tag, relative, value in (
                ("filter-index", 0x8179EE5B, 68, 93 << 16 | 33),
                ("filter-domain", 0x8179EE5B, 72, 21),
                ("monitor-index", 0x8179EE79, 68, 90 << 16 | 27),
                ("monitor-domain", 0x8179EE79, 72, 22),
                ("monitor-volume", 0x8179EE79, 108, 125 << 16 | 58)):
            blob = bytearray(tags.get(tag, 0x80800861))
            struct.pack_into("<I", blob, pointer(blob, 24) + relative, value)
            try:
                export(args, {tag: bytes(blob)})
            except ValueError:
                controls.append(dict(name=name, rejected=True))
            else:
                raise ValueError(f"source mutation survived: {name}")
        result = dict(version=1, contract_native_sha256=result["native_image_sha256"], controls=controls)
    write_json(args.output, result)


if __name__ == "__main__":
    main()
