#!/usr/bin/env python3
"""Export installed Orbis campaign member alternatives and AI routing rows.

This consumes the independently exported placed-sensor source catalog. It does
not choose population counts, activation order, difficulty or player landings.
"""

import argparse
import gzip
import hashlib
import json
import math
from pathlib import Path
import struct
import sys

from activity_index import array


def read_json(path):
    data = path.read_bytes()
    if path.suffix == ".gz":
        data = gzip.decompress(data)
    return json.loads(data)


def write_json(path, value):
    data = (json.dumps(value, indent=2) + "\n").encode()
    if path.suffix == ".gz":
        data = gzip.compress(data, mtime=0)
    path.write_bytes(data)


def u32(blob, offset):
    return struct.unpack_from("<I", blob, offset)[0]


def rows(blob, offset, kind, stride):
    if struct.unpack_from("<Qq", blob, offset) == (0, 0):
        return ()
    return array(blob, offset, kind, stride)


def raw_tag(directory, tag):
    paths = list(directory.glob(f"{tag:08x}_*.bin"))
    if len(paths) != 1:
        raise ValueError(f"extract one registered tag {tag:08x}")
    blob = paths[0].read_bytes()
    if struct.unpack_from("<Q", blob)[0] != len(blob):
        raise ValueError(f"native size mismatch {tag:08x}")
    return paths[0], blob


def squad_members(blob):
    members = []
    for member in rows(blob, 0x20, 0x808014D6, 56):
        alternatives = []
        for field in (member + 8, member + 24, member + 40):
            tier = []
            for candidate in rows(blob, field, 0x80801348, 16):
                placement = candidate + struct.unpack_from("<q", blob, candidate)[0]
                if u32(blob, placement - 4) != 0x80800406 or u32(blob, placement + 16) != 0x80800906:
                    raise ValueError("unsupported native squad placement")
                tier.append(f"{u32(blob, placement):08x}")
            alternatives.append(tier)
        members.append(dict(name_hash=f"{u32(blob, member):08x}", alternatives=alternatives))
    if not 0 < len(members) <= 8:
        raise ValueError("native member categories exceed authority vector")
    return members


def spatial_layouts(native_image, legacy_elf):
    """Join complete layouts before adapting the existing PS3 point decoder."""
    sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
    from package_native_types import load
    from roi_strike_collectible_layout import legacy_fields, native_fields_for_schema, native_type_index

    image = native_image.read_bytes()
    native_types, legacy_types = native_type_index(image), load(legacy_elf)
    layouts = {}
    for tag in (0x808012D9, 0x8080132B, 0x80801465):
        old_type, native_type = legacy_types[f"{tag:08x}"], native_types[tag]
        old_descriptor, old = legacy_fields(legacy_elf, int(old_type["descriptor_address"], 16), int(old_type["guid"], 16))
        descriptor, table, fields = native_fields_for_schema(image, tag, native_types)
        if [(v["kind"], v["extra"]) for v in old] != [(v["kind"], v["extra"]) for v in fields]:
            raise ValueError(f"complete squad spatial layout changed: {tag:08x}")
        layouts[f"{tag:08x}"] = dict(legacy=old, native=fields, legacy_descriptor=old_descriptor,
            native_descriptor=descriptor, native_field_table=table, legacy_size=old_type["size"],
            native_size=native_type["size"], native_guid=native_type["guid"], same_complete_typed_order=True)
    for tag, size in (("8080132b", 48), ("80801465", 144)):
        row = layouts[tag]
        if row["legacy"] != row["native"] or row["legacy_size"] != size or row["native_size"] != size:
            raise ValueError("squad point/region scalar block boundaries changed")
    root = layouts["808012d9"]
    headers = {}
    for label, old_offset in (("points", 40), ("regions", 48)):
        matched = [field["index"] for field in root["legacy"] if field["offset"] == old_offset and field["kind"] == 3]
        if len(matched) != 1:
            raise ValueError("squad array has no unique complete typed join")
        headers[label] = root["native"][matched[0]]["offset"] - 8
    return dict(layouts=layouts, array_headers=headers, native_image_sha256=hashlib.sha256(image).hexdigest(),
                legacy_image_sha256=hashlib.sha256(legacy_elf.read_bytes()).hexdigest())


def squad_spatial(blob, layout):
    def finite(at, count):
        result = list(struct.unpack_from(f"<{count}f", blob, at))
        if not all(math.isfinite(v) for v in result):
            raise ValueError("nonfinite native squad placement geometry")
        return result

    points = [dict(offset=at, position=finite(at, 3), rotation=finite(at + 16, 4))
              for at in rows(blob, layout["array_headers"]["points"], 0x8080132B, 48)]
    regions = []
    for at in rows(blob, layout["array_headers"]["regions"], 0x80801465, 144):
        position_radius, axis_extent = finite(at, 4), finite(at + 16, 4)
        if position_radius[3] < 0 or axis_extent[3] < 0:
            raise ValueError("negative native squad placement region dimensions")
        regions.append(dict(offset=at, position=position_radius[:3], radius=position_radius[3],
                            axis=axis_extent[:3], extent=axis_extent[3]))
    return dict(points=points, regions=regions)


def actor_identities(directory, templates, native_image, legacy_elf):
    """Join the entity's AI interface identity without using its placement name."""
    sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
    from package_native_types import load
    from roi_strike_collectible_layout import legacy_fields, native_fields_for_schema, native_type_index

    image = native_image.read_bytes()
    native_types, old_types = native_type_index(image), load(legacy_elf)
    old_type = old_types["80801308"]
    old_descriptor, old = legacy_fields(legacy_elf, int(old_type["descriptor_address"], 16), int(old_type["guid"], 16))
    descriptor, table, native = native_fields_for_schema(image, 0x80801308, native_types)
    if [(v["kind"], v["extra"]) for v in old] != [(v["kind"], v["extra"]) for v in native]:
        raise ValueError("complete AI definition typed order changed")
    # Existing PS3 ai_definition decoder independently identifies its interface
    # at +0x190. Join that typed field, rather than reusing the old byte offset.
    fields = [v["index"] for v in old if v["offset"] == 0x190 and v["kind"] == 4]
    if len(fields) != 1:
        raise ValueError("AI interface reference has no unique typed field")
    reference = native[fields[0]]
    interface_descriptor, interface_table, interface_fields = native_fields_for_schema(image, 0x808013F3, native_types)
    name = interface_fields[0]
    if name["kind"] != 12 or name["extra"] != [0x80800128, 0]:
        raise ValueError("AI interface identity is not a typed name hash")
    joined = {}
    for tag in (0x80801333, 0x808013F3):
        old_type = old_types[f"{tag:08x}"]
        old_meta, old_fields = legacy_fields(legacy_elf, int(old_type["descriptor_address"], 16), int(old_type["guid"], 16))
        new_meta, new_table, new_fields = native_fields_for_schema(image, tag, native_types)
        if [(v["kind"], v["extra"]) for v in old_fields] != [(v["kind"], v["extra"]) for v in new_fields]:
            raise ValueError("complete AI identity layout changed")
        joined[f"{tag:08x}"] = dict(legacy=old_fields, native=new_fields,
            legacy_descriptor=old_meta, native_descriptor=new_meta, native_field_table=new_table,
            complete_typed_order_equal=True)
    initializer = joined["80801333"]
    selected = [v["index"] for v in initializer["legacy"] if v["offset"] == 0x10 and v["kind"] == 12]
    if len(selected) != 1 or initializer["native"][selected[0]]["offset"] != 28:
        raise ValueError("resolved combatant override field changed")
    interface = joined["808013f3"]
    if interface["legacy"][0]["offset"] != 4 or interface["native"][0]["offset"] != name["offset"]:
        raise ValueError("base combatant identity field changed")
    identities = []
    for template in templates:
        path, entity = raw_tag(directory, template)
        if "_ref-80800734_" not in path.name:
            raise ValueError("actor template is not an entity")
        found = []
        for ordinal, at in enumerate(rows(entity, 32, 0x80800715, 12)):
            component = u32(entity, at)
            component_path, data = raw_tag(directory, component)
            if "_ref-80800861_" not in component_path.name:
                continue
            root = 24 + struct.unpack_from("<q", data, 24)[0]
            if root < 4 or root + 4 > len(data):
                raise ValueError("component definition pointer is invalid")
            if u32(data, root - 4) != 0x80801308:
                continue
            if root + native_types[0x80801308]["size"] > len(data):
                raise ValueError("AI definition extent is invalid")
            target = u32(data, root + reference["offset"])
            interface_path, interface = raw_tag(directory, target)
            if "_ref-808013f3_" not in interface_path.name:
                raise ValueError("AI reference is not an interface")
            found.append(dict(component_ordinal=ordinal, component_tag=f"{component:08x}",
                component_sha256=hashlib.sha256(data).hexdigest(), definition_root=root,
                interface_tag=f"{target:08x}", interface_sha256=hashlib.sha256(interface).hexdigest(),
                interface_name_hash=f"{u32(interface, name['offset']):08x}"))
        if len(found) != 1:
            raise ValueError("entity has no unique AI interface identity")
        identities.append(dict(template=f"{template:08x}", template_sha256=hashlib.sha256(entity).hexdigest(), **found[0]))
    return dict(version=1, native_image_sha256=hashlib.sha256(image).hexdigest(),
        legacy_elf_sha256=hashlib.sha256(legacy_elf.read_bytes()).hexdigest(),
        ai_definition=dict(schema="80801308", native_descriptor=descriptor, native_field_table=table,
            legacy_descriptor=old_descriptor, complete_typed_order_equal=True, interface_reference=reference,
            legacy_interface_reference=old[fields[0]]),
        identity_layouts=joined,
        ai_interface=dict(schema="808013f3", native_descriptor=interface_descriptor,
            native_field_table=interface_table, identity_field=name), entities=identities,
        limits="AI interface name hashes are source identities; association with a terminal combatant requires independent native runtime evidence. Placement names are separate.")


def fixed_actor_candidates(source, directory, identities, selected):
    from roi_strike_contract import squad_candidates

    actors = {row["template"]: row for row in identities["entities"]}
    names = {f"{slot['key']}:{slot['variant']}:{slot['index']}": slot["name"]
             for obj in source["objects"] for slot in obj["slots"]}
    found = {}
    for descriptor in source["descriptors"]:
        key = f"{descriptor['key']}:1:{descriptor['index']}"
        if descriptor["component_class"] != "808007bc" or key not in selected:
            continue
        _, config = raw_tag(directory, int(descriptor["config_tag"], 16))
        tag = u32(config, descriptor["descriptor_offset"] + 104)
        _, definition = raw_tag(directory, tag)
        members = squad_candidates(definition)
        for member in members:
            for tier in member["tiers"]:
                for candidate in tier:
                    placement = candidate["placement"]
                    actor = actors.get(placement["template"])
                    if actor is None:
                        raise ValueError("fixed candidate template is outside the scoped identity export")
                    arguments = [value for value in placement["arguments"]
                                 if value["component_index"] == actor["component_ordinal"]]
                    if len(arguments) != 1 or arguments[0]["schema"] != "80801333":
                        raise ValueError("fixed candidate lacks its unique typed AI initializer")
                    # The preserved native producer in fixed-actor-combat-identity.md
                    # selects initializer +0x10 (native +28), then AI interface +4
                    # (native +8) on the empty-name sentinel. Choice name is separate.
                    override = arguments[0]["identity_hashes"][1]
                    candidate["resolved_combatant_hash"] = actor["interface_name_hash"] if override == "811c9dc5" else override
        row = dict(key=key, name=names[key], definition_tag=f"{tag:08x}",
                   definition_sha256=hashlib.sha256(definition).hexdigest(), members=members)
        if key in found and found[key] != row:
            raise ValueError("fixed actor source changes across scene placements")
        found[key] = row
    if set(found) != selected:
        raise ValueError("missing scoped fixed squads")
    return [found[key] for key in sorted(found)]


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("source", type=Path)
    parser.add_argument("--tags", type=Path, required=True)
    parser.add_argument("--missing", action="store_true")
    parser.add_argument("--candidates", type=Path)
    parser.add_argument("--routing", type=Path)
    parser.add_argument("--spatial-output", type=Path)
    parser.add_argument("--spatial-squad", action="append", default=[], help="exact registry:1:index; requires both metadata images")
    parser.add_argument("--actor-output", type=Path)
    parser.add_argument("--actor-squad", action="append", default=[], help="exact registry:1:index; export resolved candidate combatants")
    parser.add_argument("--actor-template", action="append", default=[], help="exact installed entity tag; requires both metadata images")
    parser.add_argument("--native-image", type=Path)
    parser.add_argument("--legacy-elf", type=Path)
    args = parser.parse_args()
    if args.spatial_output and not (args.spatial_squad and args.native_image and args.legacy_elf):
        parser.error("spatial output requires scoped squads, --native-image and --legacy-elf")
    if args.actor_output and not (args.actor_template and args.native_image and args.legacy_elf):
        parser.error("actor output requires scoped templates, --native-image and --legacy-elf")
    if args.actor_squad and not args.actor_output:
        parser.error("scoped actor squads require --actor-output")
    requested = set(args.spatial_squad)
    spatial = {}
    layout = spatial_layouts(args.native_image, args.legacy_elf) if args.spatial_output else None
    source = read_json(args.source)
    descriptors = source["descriptors"]
    definitions = {}
    missing = set()
    routes = []
    for descriptor in descriptors:
        if descriptor["component_class"] not in ("808007bc", "80800560"):
            continue
        _, blob = raw_tag(args.tags, int(descriptor["config_tag"], 16))
        root = descriptor["descriptor_offset"]
        identity = descriptor["key"], descriptor["index"]
        if descriptor["component_class"] == "808007bc":
            tag = u32(blob, root + 104)
            if not list(args.tags.glob(f"{tag:08x}_*.bin")):
                missing.add(f"{tag:08x}")
                continue
            path, definition = raw_tag(args.tags, tag)
            if "_ref-808012d9_" not in path.name:
                raise ValueError("native squad definition class mismatch")
            row = dict(definition_tag=f"{tag:08x}", definition_sha256=hashlib.sha256(definition).hexdigest(),
                       members=squad_members(definition))
            if identity in definitions and definitions[identity] != row:
                raise ValueError("conflicting native squad definition")
            definitions[identity] = row
            key = f"{identity[0]}:1:{identity[1]}"
            if layout and key in requested:
                spatial[key] = dict(key=key, definition_tag=row["definition_tag"],
                    definition_sha256=row["definition_sha256"], map_bubble=descriptor["map_bubble"],
                    **squad_spatial(definition, layout))
        else:
            selectors = [f"{u32(blob, offset):08x}" for offset in rows(blob, root + 104, 0x80800070, 4)]
            policies = []
            for index, offset in enumerate(rows(blob, root + 120, 0x8080050B, 40)):
                selector = u32(blob, offset + 12)
                if selector >= len(selectors):
                    raise ValueError("native AI selector out of bounds")
                policies.append(dict(row=index, selector=selector, name_hash=selectors[selector]))
            routes.append(dict(**descriptor, selectors=selectors, policies=policies))
    if args.missing:
        print("\n".join(sorted(missing)))
        return
    if missing or not args.candidates or not args.routing:
        raise ValueError("extract missing definitions and specify both output files")
    scenes = []
    for scene in source["scenario"]["scenes"]:
        squads = []
        for sensor in scene["sensors"]:
            if sensor["variant"] != 1 or not set(sensor["resource_groups"]).intersection((0, 2)):
                continue
            definition = definitions.get((sensor["key"], sensor["index"]))
            if definition:
                squads.append(dict(key=sensor["key"], index=sensor["index"], name=sensor["name"], **definition))
        scenes.append(dict(map_bubble=scene["map_bubble"], state_index=scene["state_index"],
                           state_hash=scene["state_hash"], squads=squads))
    write_json(args.candidates, dict(format_version=1, scenario_tag=source["scenario"]["tag"], scenes=scenes))
    write_json(args.routing, dict(format_version=1, scope="Authored policy pairs; scheduling and quantities remain server reconstruction.",
                                  source_sha256=hashlib.sha256(args.source.read_bytes()).hexdigest(), objectives=routes))
    if args.actor_output:
        identities = actor_identities(args.tags, [int(tag, 16) for tag in args.actor_template], args.native_image, args.legacy_elf)
        identities["source_sha256"] = hashlib.sha256(args.source.read_bytes()).hexdigest()
        if args.actor_squad:
            identities["squads"] = fixed_actor_candidates(source, args.tags, identities, set(args.actor_squad))
            identities["identity_resolution_provenance"] = "notes/fixed-actor-combat-identity.md; complete typed AI initializer and interface joins, plus actual native King stealth terminal corroboration"
        write_json(args.actor_output, identities)
    if layout:
        if set(spatial) != requested:
            raise ValueError("requested native spatial squads are absent: " + ", ".join(sorted(requested - spatial.keys())))
        names = {f"{slot['key']}:{slot['variant']}:{slot['index']}": slot["name"]
                 for obj in source["objects"] for slot in obj["slots"]}
        write_json(args.spatial_output, dict(version=1, source_sha256=hashlib.sha256(args.source.read_bytes()).hexdigest(),
            **layout, squads=[dict(name=names[key], **spatial[key]) for key in sorted(spatial)],
            limits="Authored actor candidates only. External overrides, allocation, scheduling, supported player floor and safe paths are not established."))


if __name__ == "__main__":
    main()
