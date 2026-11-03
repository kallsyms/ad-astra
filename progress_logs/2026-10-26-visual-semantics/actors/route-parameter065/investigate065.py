#!/usr/bin/env python3
"""Resolve one Exclusion Zone pilot and its two installed CPS parameter tables."""
import argparse
import hashlib
import json
import math
from pathlib import Path
import struct
import sys

sys.path.insert(0, str(Path(__file__).resolve().parents[4] / "tools"))
import package_component_graph as components
import package_encounter_graph as encounters
import package_sensor_catalog as package


def sha(data):
    return hashlib.sha256(data).hexdigest()


def elf_span(data, address, size):
    if data[:6] != b"\x7fELF\x02\x02":
        raise ValueError("big-endian ELF64 required")
    first = struct.unpack_from(">Q", data, 32)[0]
    stride, count = struct.unpack_from(">HH", data, 54)
    for number in range(count):
        row = first + number * stride
        kind = struct.unpack_from(">I", data, row)[0]
        offset, virtual, _, length = struct.unpack_from(">4Q", data, row + 8)
        if kind == 1 and virtual <= address and address + size <= virtual + length:
            start = offset + address - virtual
            return data[start:start + size], start
    raise ValueError("requested bytes are not file-backed PT_LOAD data")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--tag-dir", type=Path, required=True)
    parser.add_argument("--extra-tag-dir", type=Path, required=True)
    parser.add_argument("--elf", type=Path, required=True)
    parser.add_argument("--original-elf", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    sources = {}

    def tag(handle):
        found = [p for directory in (args.tag_dir, args.extra_tag_dir)
                 for p in directory.glob(f"{handle:08x}_*.bin")]
        path, = found
        data = path.read_bytes()
        sources[f"{handle:08x}"] = dict(path=str(path), bytes=len(data), sha256=sha(data))
        return data

    entry = package.parse_scene_entry(tag(0x80D00261))
    groups = package.parse_resource_list(tag(int(entry["resource_list"], 16)))
    if entry["map_bubble"] != 18 or "80d00260" not in groups[2]:
        raise ValueError("wrong selected map18 mission object")
    obj = package.parse_object(tag(0x80D00260))
    if obj["key"] != "420903e4":
        raise ValueError("wrong mission registry")
    wanted = {(56, 66), (56, 67), (2, 6), (1, 5)}
    slots = [s for s in obj["slots"] if (s["variant"], s["index"]) in wanted]
    declared = {(s["key"], s["variant"], s["index"]) for s in obj["slots"]}
    bindings = []
    # Resolve only four already identified placed wrappers. Their presence in
    # this exact object's selected global/map18 placements is checked first.
    placed = {h for p in obj["placements"] if p["map_bubble"] in (-1, 18)
              for h in p["placed_tags"]}
    for wrapper in (0x80D00348, 0x80D00349, 0x80D00355, 0x80D00354):
        if f"{wrapper:08x}" not in placed:
            raise ValueError("bound wrapper not placed in the selected mission object")
        blob = tag(wrapper)
        if len(blob) != 48 or package.word(blob, 0) != 48:
            raise ValueError("unsupported placed wrapper")
        handle = package.word(blob, 12)
        rows = package.descriptors(tag(handle), handle, declared)
        bindings.extend(dict(placed_tag=f"{wrapper:08x}", **row) for row in rows
                        if (row["variant"], row["index"]) in wanted
                        and row["component_class"] is not None)
    unique = {(r["variant"], r["index"]): r for r in bindings}
    if len(unique) != 4 or len(bindings) != 4:
        raise ValueError("exact pilot/squad/two CPS bindings were not resolved")

    routes = []
    for index in (66, 67):
        row = unique[56, index]
        blob = tag(int(row["config_tag"], 16))
        layout = components.layout(blob)
        if (row["component_class"], layout["definition"]["schema"]) != ("80800869", "80800748"):
            raise ValueError("wrong CPS runtime/definition")
        tail = layout["definition"]["offset"] + 0x44
        positions = [list(struct.unpack_from(">4f", blob, offset))
                     for offset in package.array(blob, tail + 0x0c, 0x80800090, 16)]
        rotations = [list(struct.unpack_from(">4f", blob, offset))
                     for offset in package.array(blob, tail + 0x18, 0x80800090, 16)]
        parameters = [struct.unpack_from(">f", blob, offset)[0]
                      for offset in package.array(blob, tail + 0x20, 0x8080000f, 4)]
        if not all(math.isfinite(v) for a in positions + rotations + [parameters] for v in a):
            raise ValueError("nonfinite authored CPS data")
        routes.append(dict(binding=row, definition=layout["definition"], resolved_tail_offset=tail,
                           name_hash=f"{package.word(blob, tail):08x}",
                           position_parameter_max=struct.unpack_from(">f", blob, tail + 8)[0],
                           positions=positions, rotations=rotations, parameters=parameters,
                           legal_table_indices=list(range(len(parameters)))))

    pilot = unique[2, 6]
    pilot_blob = tag(int(pilot["config_tag"], 16))
    pilot_root = pilot["descriptor_offset"]
    member_hash = f"{package.word(pilot_blob, pilot_root + 0x34):08x}"
    parent = package.word(pilot_blob, pilot_root + 0x44)
    parent_packed = package.word(pilot_blob, pilot_root + 0x48)
    if (parent, parent_packed) != (0x420903E4, 0x01000005):
        raise ValueError("pilot parent does not select the same bound squad")
    squad = unique[1, 5]
    squad_blob = tag(int(squad["config_tag"], 16))
    squad_handle = package.word(squad_blob, squad["descriptor_offset"] + 0x44)
    squad_data = tag(squad_handle)
    members = encounters.squad_members(squad_data)
    member, = [r for r in members if r["name_hash"] == member_hash]
    if member["alternatives"] != [["80d0bf36"]] * 3:
        raise ValueError("pilot member does not have the expected single template per tier")
    entity_blob = tag(0x80D0BF36)
    entity_components = [f"{package.word(entity_blob, offset):08x}"
                         for offset in package.array(entity_blob, 16, 0x80800715, 12)]
    components.entity_bindings(entity_blob)  # Validate this actual entity root/typed table.

    canonical, original = args.elf.read_bytes(), args.original_elf.read_bytes()
    if sha(canonical) != "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8":
        raise ValueError("unqualified canonical ELF")
    if sha(original) != "e7f100b38bbaf6c23f71b390fdb103d31b427187c38dcfbd47e09c94c4a44206":
        raise ValueError("unqualified original/Ghidra ELF")
    spans = []
    for role, start, end in (
        ("family56 double resolution and definition+44 tail", 0x212440, 0x21251c),
        ("parameter getter, reused source001", 0x241814, 0x241830),
        ("position curve evaluator", 0x2412b0, 0x241480),
        ("position cubic basis constants", 0x240900, 0x240940),
        ("position coefficient builder", 0x240940, 0x240a88),
        ("position result accessor", 0x241864, 0x2418a8),
        ("transform output position composition", 0x256584, 0x2565dc),
        ("actor to engine-root transform, reused source001", 0x2565fc, 0x25668c),
        ("actor handle to entity reference", 0x21b200, 0x21b238),
        ("top-level entity parent resolution", 0x147574, 0x1475bc),
        ("engine root transform write", 0x147838, 0x1478e4),
    ):
        data, offset = elf_span(canonical, start, end - start)
        original_data, original_offset = elf_span(original, start, end - start)
        if data != original_data:
            raise ValueError("queried source differs from canonical ELF")
        spans.append(dict(role=role, first=f"{start:08x}", end_exclusive=f"{end:08x}",
                          file_offset=offset, original_file_offset=original_offset,
                          sha256=sha(data), raw_hex=data.hex(), canonical_original_equal=True))
    basis = [list(struct.unpack(">4f", elf_span(canonical, 0x240900 + i * 16, 16)[0]))
             for i in range(4)]

    def position(route, parameter):
        points = route["positions"]
        maximum = route["position_parameter_max"]
        if maximum <= 0:
            return points[0][:3]
        value = min(max(parameter, 0), maximum)
        segment = min(max(int(value), 0), len(points) - 4)
        local = min(max(value - segment, 0), 1)
        weights = [sum(basis[i][j] * local ** (3 - i) for i in range(4)) for j in range(4)]
        return [sum(weights[j] * points[segment + j][axis] for j in range(4)) for axis in range(3)]

    exit_route = routes[1]
    if exit_route["parameters"] != [0.0, 4.0] or len(exit_route["positions"]) != 7:
        raise ValueError("unexpected exact exit route tables")
    predictions = [dict(index=i, parameter=v, analytic_position=position(exit_route, v))
                   for i, v in enumerate(exit_route["parameters"])]
    distance = math.dist(*(p["analytic_position"] for p in predictions))
    result = dict(status="installed source/table/body binding only; no live route or visual grade",
                  entry=entry, object_groups=groups, selected_slots=slots, bindings=bindings,
                  routes=routes, pilot=dict(binding=pilot, parent_squad="420903e4:1:5",
                                           member_hash=member_hash, squad_definition=f"{squad_handle:08x}",
                                           matching_member=member, entity_template="80d0bf36",
                                           entity_components=entity_components),
                  native_spans=spans, cubic_basis_rows=basis, exit_index_predictions=predictions,
                  predicted_exit_position_separation=distance,
                  limits=["Predictions analytically reproduce endpoint selection of the native cubic formula; they are not bit-exact live VMX output samples.",
                          "Parameter values0/4 are curve inputs, not asserted seconds, waypoints, speed or retail action labels.",
                          "Entry66 has one float0; no in-bounds index1 claim. Current approach producer is not itself an installed-domain proof.",
                          "Actor→root traversal can select a parent root. A future trial must requalify full actor/entity/root handles, template, generation, current scene and actual visible ship.",
                          "No renderer/draw, safe player landing or arbitrary route/reference proof; template and engine transform are the grounded prospective recipient."],
                  source_pins=sources)
    with args.output.open("x") as output:
        json.dump(result, output, indent=2)
        output.write("\n")
    print(json.dumps(dict(routes=len(routes), exit_parameters=exit_route["parameters"],
                          endpoint_predictions=predictions, separation=distance)))


if __name__ == "__main__":
    main()
