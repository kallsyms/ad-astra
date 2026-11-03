#!/usr/bin/env python3
"""Join scoped PS3 1.24 controllers, geometry and native behavior definitions.

Offline research only. Explicitly decoded edges and untyped word candidates are
separate. Use registered-manifest tag extracts; this does not recover a server
script, choose population counts, or establish safe player landing positions.
"""
import argparse
import hashlib
import json
import math
from pathlib import Path
import re
import struct

import package_sensor_catalog as package
import package_expression_vm
import package_event_graph
import package_component_graph
import package_placement
from package_placement import placements
from package_collectibles import component_root
from package_trigger_volumes import parse_volumes
from public_world_catalog import squad_members
from package_squad_spatial import placement_sources


FAMILIES = {
    1: "squad", 2: "actor", 3: "ai_objective", 4: "object",
    5: "sequence", 6: "cinematic",
    12: "player", 15: "scoreboard", 16: "lifetime", 17: "timer",
    24: "holder", 28: "occupancy_monitor", 29: "player_trigger",
    30: "trigger_group", 32: "player_objective", 33: "object_filter",
    34: "hard_wipe", 37: "passenger", 40: "performance",
    41: "firing_area", 42: "firing_area_set",
    43: "squad_group", 44: "activity_point", 45: "point_set",
    55: "bubble_reference", 56: "command_path", 58: "volume",
    60: "phase", 61: "slot_reference",
}
ABSENT = 0xffffffff


def hex32(value):
    return f"{value:08x}"


def relative(blob, field):
    package.word(blob, field)
    target = field + struct.unpack_from(">i", blob, field)[0]
    if target < 4 or target >= len(blob):
        raise ValueError(f"relative target outside tag at {field:#x}")
    return target


def scalar_float(blob, field):
    package.word(blob, field)
    value = struct.unpack_from(">f", blob, field)[0]
    if not math.isfinite(value):
        raise ValueError(f"nonfinite scalar at {field:#x}")
    return value


def status_patterns(blob, root):
    """Native00c87d28 activation and00c87ea4 periodic pattern dispatch.

    The periodic interval is converted to native ticks before modulo dispatch.
    It describes this component's invocation, not a sibling event duration or
    the lifetime of entities created by its patterns.
    """
    activation = dict(name=package.name_at(blob, root + 0x30),
                      pattern=hex32(package.word(blob, root + 0x34)))
    periodic = []
    for row in package.array(blob, root + 0x38, 0x80802721, 12):
        periodic.append(dict(offset=row,
                             interval_seconds=scalar_float(blob, row),
                             name=package.name_at(blob, row + 4),
                             pattern=hex32(package.word(blob, row + 8))))
    return dict(activation=activation, periodic=periodic)


def damage_impulse(blob, root):
    """Export authored hit data separately from native restoration behaviors.

    Packaged metadata 80aac3a2 names description at +4c (80802c13, 60 bytes).
    These amounts precede native level, attribute and section-rule scaling;
    they are not damage fractions or a second server damage calculation.
    """
    description = root + 0x4c
    package.word(blob, description + 0x38)
    property_words = [package.word(blob, description + 0x10 + index * 4)
                      for index in range(8)]
    hit = dict(
        offset=description,
        base_damage=[scalar_float(blob, description), scalar_float(blob, description + 4)],
        unknown_08=hex32(package.word(blob, description + 8)),
        category=blob[description + 0x0c],
        unknown_0d=blob[description + 0x0d:description + 0x10].hex(),
        properties=[index * 32 + bit for index, word in enumerate(property_words)
                    for bit in range(32) if word & (1 << bit)],
        unknown_30=hex32(package.word(blob, description + 0x30)),
        unknown_34=hex32(package.word(blob, description + 0x34)),
        unknown_38=hex32(package.word(blob, description + 0x38)))
    behaviors = []
    for pointer in package.array(blob, root + 0x14, 0x8080276e, 4):
        target = relative(blob, pointer)
        schema = package.word(blob, target - 4)
        behavior = dict(offset=target, schema=hex32(schema), unresolved=True)
        if schema == 0x80802976:
            package.word(blob, target + 8)
            mode, flag4, flag8, unknown = blob[target:target + 4]
            if flag4 not in (0, 1) or flag8 not in (0, 1):
                raise ValueError("invalid vitality restoration result flag")
            behavior.update(
                kind="vitality_restoration", mode=mode,
                body_requires_full_shields=mode == 1,
                shield_requires_full_body=mode == 2,
                carry_unused_body_to_shield=mode == 3,
                result_flag_4=bool(flag4), result_flag_8=bool(flag8),
                unknown_03=unknown,
                body_amount=scalar_float(blob, target + 4),
                shield_amount=scalar_float(blob, target + 8),
                unresolved=mode not in (0, 1, 2, 3) or unknown != 0)
        behaviors.append(behavior)
    return dict(description=hit, behaviors=behaviors)


def spawn_points(blob):
    """Native00c16740 rows;00c16b04 matches group hash at row+20.

    These are authored candidates, not guaranteed safe teleport locations.
    Ordinary player spawning retains native fitness/collision selection.
    """
    if package.word(blob, 0) != len(blob):
        raise ValueError("spawn point size mismatch")
    return [dict(offset=p, rotation=[scalar_float(blob, p + i * 4) for i in range(4)],
                 position=[scalar_float(blob, p + 0x10 + i * 4) for i in range(3)],
                 unknown_1c=scalar_float(blob, p + 0x1c),
                 name_hash=hex32(package.word(blob, p + 0x20)),
                 unknown_24=hex32(package.word(blob, p + 0x24)),
                 unknown_28=hex32(package.word(blob, p + 0x28)),
                 unknown_2c=hex32(package.word(blob, p + 0x2c)))
            for p in package.array(blob, 4, 0x80800500, 48)]


def damage_profile(blob, root):
    """Inspect c_damage_component_definition without inventing damage policy.

    80aabd40's packaged type metadata names base_vitality/damage_sections.
    Native005ab704 evaluates the four independent category/property gates;
    00450d54 uses the first matching rule, or the section's default scale.
    Property ordinals are intentionally unnamed until their writers are known.
    """
    def bits(field, words):
        return [word * 32 + bit for word in range(words) for bit in range(32)
                if package.word(blob, field + word * 4) & (1 << bit)]

    def response_actions(field):
        actions = []
        for pointer in package.array(blob, field, 0x8080270f, 4):
            target = relative(blob, pointer)
            schema = package.word(blob, target - 4)
            action = dict(offset=target, schema=hex32(schema), unresolved=True)
            # Native00442468 suppresses repeated death on an already-dead
            # owner (004319b8; bitmap set by0043b620 through0043e020).
            if schema == 0x80802375:
                flags = blob[target]
                action.update(kind="damage_death_request", request_death=bool(flags & 1),
                              suppress_if_already_dead=True,
                              unknown_flags=flags & ~1, unresolved=bool(flags & ~1))
            elif schema == 0x8080245d:
                # 00442468 subtracts percent/100 from the named section's
                # current fraction, clamps at zero, then applies00442330.
                action.update(kind="reduce_section_vitality",
                              section_hash=hex32(package.word(blob, target)),
                              percentage_points=scalar_float(blob, target + 4),
                              unresolved=False)
            elif schema == 0x80802894:
                # 0043d3c0 creates an entity at the response's owner/bone
                # transform. Preserve unresolved presentation controls.
                if blob[target + 15] not in (0, 1):
                    raise ValueError("invalid spawn response attribution")
                action.update(kind="spawn_entity", entity=hex32(package.word(blob, target + 8)),
                              entity_field_offset=8,
                              use_damage_instigator=bool(blob[target + 15]),
                              unknown_00=hex32(package.word(blob, target)),
                              unknown_04=hex32(package.word(blob, target + 4)))
            # Native0043dbfc/0043ae6c recover creation attribution and
            # 2461's retained child slot; their first word is still unknown.
            if schema in (0x80802291, 0x80802461):
                action.update(unknown_00=hex32(package.word(blob, target)),
                              entity=hex32(package.word(blob, target + 4)))
                if schema == 0x80802291:
                    if blob[target + 8] not in (0, 1):
                        raise ValueError("invalid damage response boolean")
                    action.update(kind="attach_entity",
                                  use_damage_instigator=bool(blob[target + 8]))
                else:
                    if blob[target + 12] not in (0, 1):
                        raise ValueError("invalid damage response attribution")
                    action.update(kind="replace_retained_child",
                                  child_slot=package.word(blob, target + 8),
                                  use_damage_instigator=bool(blob[target + 12]))
            actions.append(action)
        return actions

    sections = []
    for section in package.array(blob, root + 0x110, 0x808029bc, 140):
        rules = []
        for rule in package.array(blob, section + 0x84, 0x80802b6a, 84):
            ignores = blob[rule + 0x48:rule + 0x4c]
            if len(ignores) != 4 or any(flag not in (0, 1) for flag in ignores):
                raise ValueError("invalid damage filter boolean")
            rules.append(dict(
                offset=rule,
                include_categories=bits(rule, 1), exclude_categories=bits(rule + 4, 1),
                include_properties=bits(rule + 8, 8), exclude_properties=bits(rule + 0x28, 8),
                ignore_included_categories=bool(ignores[0]),
                ignore_excluded_categories=bool(ignores[1]),
                ignore_included_properties=bool(ignores[2]),
                ignore_excluded_properties=bool(ignores[3]),
                damage_scale=scalar_float(blob, rule + 0x50)))
        responses = []
        for response in package.array(blob, section + 0x44, 0x808029b6, 136):
            mode = blob[response + 12]
            responses.append(dict(
                offset=response, name_hash=hex32(package.word(blob, response)),
                unknown_04=scalar_float(blob, response + 4),
                vitality_threshold=scalar_float(blob, response + 8),
                crossing_mode=mode,
                crossing_direction={0: "decreasing", 1: "decreasing",
                                    2: "increasing", 3: "increasing"}.get(mode),
                once_per_component=(mode in (1, 3)) if mode < 4 else None,
                unknown_0d=blob[response + 13:response + 16].hex(),
                filter_unresolved=True,
                actions=response_actions(response + 0x7c),
                response_index=package.word(blob, response + 0x84)))
        sections.append(dict(offset=section, name_hash=hex32(package.word(blob, section + 12)),
                             kind=blob[section + 0x6c],
                             default_damage_scale=scalar_float(blob, section + 0x80), rules=rules,
                             responses=responses))
    behaviors = []
    for field in package.array(blob, root + 0x118, 0x8080211d, 4):
        target = relative(blob, field)
        behaviors.append(dict(offset=target, schema=hex32(package.word(blob, target - 4)), unresolved=True))
    # Native00444730/00444a00 process higher signed priority first;
    # the second u16 remains a local section index.
    shield_sections = [dict(processing_priority=struct.unpack_from(">h", blob, p)[0],
                            section_index=package.word(blob, p) & 0xffff)
                       for p in package.array(blob, root + 0x1c4, 0x80802130, 4)]
    return dict(base_vitality=scalar_float(blob, root + 0x10c), sections=sections,
                shield_sections=shield_sections, behaviors=behaviors)


def sensor_reference(blob, field):
    registry, packed = package.word(blob, field), package.word(blob, field + 4)
    return f"{registry:08x}:{packed >> 24}:{packed & 0xffffff}"


def parse_ai_policies(blob, root):
    selectors = [hex32(package.word(blob, p))
                 for p in package.array(blob, root + 0x44, 0x80800070, 4)]
    rows = []
    for index, p in enumerate(package.array(blob, root + 0x4c, 0x8080050b, 28)):
        selector = package.word(blob, p + 12)
        if selector >= len(selectors):
            raise ValueError("AI policy selector outside name table")
        areas = [sensor_reference(blob, a + 28)
                 for a in package.array(blob, p + 16, 0x8080057d, 36)]
        rows.append(dict(row=index, selector=selector, name_hash=selectors[selector],
                         firing_area_sets=areas))
    return dict(selectors=selectors, policies=rows)



def activity_points(blob, root):
    """Join named family44 resources to authored 808005da transforms.

    The point position is a HUD/navigation target, not a player landing. This
    layout is independently established by the captured Lair waypoint records.
    """
    bindings = {}
    for p in package.array(blob, root + 0x20, 0x808003e0, 16):
        key = sensor_reference(blob, p + 4)
        _, family, index = key.split(":")
        if int(family) != 44 or int(index) in bindings:
            raise ValueError("invalid or duplicate activity-point binding")
        bindings[int(index)] = dict(name=package.name_at(blob, p), key=key,
                                    map_bubble=struct.unpack_from(">i", blob, p + 12)[0])
    points = []
    used = set()
    for p in package.array(blob, root + 0x28, 0x808005da, 48):
        index = struct.unpack_from(">H", blob, p + 4)[0]
        if index not in bindings or index in used:
            raise ValueError("activity point has no unique scoped binding")
        binding = bindings[index]
        if hex32(package.word(blob, p)) != package.fnv1(binding["name"]):
            raise ValueError("activity point name hash disagrees with binding")
        used.add(index)
        points.append(dict(**binding, offset=p,
                           unknown_06=struct.unpack_from(">H", blob, p + 6)[0],
                           unknown_08=package.word(blob, p + 8),
                           unknown_0c=package.word(blob, p + 12),
                           quaternion=[scalar_float(blob, p + 16 + a * 4) for a in range(4)],
                           position=[scalar_float(blob, p + 32 + a * 4) for a in range(3)],
                           scale=scalar_float(blob, p + 44)))
    if len(used) != len(bindings):
        raise ValueError("activity-point binding lacks a transform")
    return points


def firing_area_resources(blob, root):
    """Decode scoped area geometry and set membership from 80800633.

    Bounds and polygon points are authored AI geometry, not player collision.
    Set members retain the component ordinal separately from the area ordinal;
    only ordinal zero can be resolved within this resource component.
    """
    bindings = {}
    for p in package.array(blob, root + 0x20, 0x808003e0, 16):
        ref = sensor_reference(blob, p + 4)
        _, family, index = ref.split(":")
        bindings[(int(family), int(index))] = ref
    areas = []
    for ordinal, p in enumerate(package.array(blob, root + 0x28, 0x8080148c, 96)):
        index = struct.unpack_from(">H", blob, p + 4)[0]
        key = bindings.get((41, index))
        if key is None:
            raise ValueError("firing area has no matching scoped resource binding")
        points = [[scalar_float(blob, v + axis * 4) for axis in range(3)]
                  for v in package.array(blob, p + 0x30, 0x80800094, 16)]
        triangles = [list(blob[v:v + 3])
                     for v in package.array(blob, p + 0x38, 0x80800903, 3)]
        if any(i >= len(points) for face in triangles for i in face):
            raise ValueError("firing-area triangle outside vertex array")
        low = [scalar_float(blob, p + 0x10 + axis * 4) for axis in range(3)]
        high = [scalar_float(blob, p + 0x20 + axis * 4) for axis in range(3)]
        if any(a > b for a, b in zip(low, high)):
            raise ValueError("inverted firing-area bounds")
        areas.append(dict(key=key, ordinal=ordinal, minimum=low, maximum=high,
                          vertices=points, triangles=triangles))
    sets = []
    for p in package.array(blob, root + 0x30, 0x80801330, 16):
        index = struct.unpack_from(">H", blob, p + 4)[0]
        key = bindings.get((42, index))
        if key is None:
            raise ValueError("firing-area set has no matching scoped resource binding")
        members = []
        for v in package.array(blob, p + 8, 0x8080138c, 8):
            component, ordinal = package.word(blob, v), package.word(blob, v + 4)
            member = dict(component_ordinal=component, area_ordinal=ordinal)
            if component == 0:
                if ordinal >= len(areas):
                    raise ValueError("local firing-area ordinal outside resource array")
                member["area"] = areas[ordinal]["key"]
            else:
                member["unresolved"] = "external_resource_component"
            members.append(member)
        sets.append(dict(key=key, members=members))
    return dict(areas=areas, sets=sets)


def parse_pattern(blob):
    """Decode supported action trees; leave unknown actions explicitly opaque.

    808007d2 is a name hash plus a signed relative pointer to a typed action.
    Conditional consumer005dd100 and predicates00c0d92c/00c0d82c were recovered
    in the Crota bridge study. Preserve branch structure and predicate inversion.
    """
    active = set()

    def actions(field, depth=0):
        if depth > 32:
            raise ValueError("pattern nesting exceeds bound")
        result = []
        for row in package.array(blob, field, 0x808007d2, 8):
            target = relative(blob, row + 4)
            if target in active:
                raise ValueError("cyclic pattern action")
            active.add(target)
            cls = package.word(blob, target - 4)
            item = dict(name_hash=hex32(package.word(blob, row)),
                        schema=hex32(cls), offset=target)
            if cls == 0x80802a17:
                # 005dd100 passes definition+4 to 00c0d92c, which reads a
                # signed byte at list+4. Neighboring bytes+9..+b have no
                # established meaning; they are not part of the operator.
                mode = struct.unpack_from(">b", blob, target + 8)[0]
                predicates = []
                for p in package.array(blob, target + 12, 0x808003ae, 8):
                    value = relative(blob, p + 4)
                    schema = package.word(blob, value - 4)
                    predicate = dict(schema=hex32(schema), invert=bool(blob[p]),
                                     offset=value)
                    if schema in (0x8080209e, 0x8080233a):
                        predicate.update(kind="player" if schema == 0x8080209e else "attached_effect",
                                         identifier=hex32(package.word(blob, value)))
                    elif schema == 0x808023fc:
                        # 005de10c first requires an entity lookup, then
                        # compares up to three native properties. Empty-name
                        # hash811c9dc5 skips a comparison; property meanings
                        # still need tracing through0021a154/00212b00/00212aa8.
                        predicate.update(kind="entity_property_match",
                                         unknown_00=hex32(package.word(blob, value)),
                                         unknown_04=hex32(package.word(blob, value + 4)),
                                         unknown_08=hex32(package.word(blob, value + 8)))
                    elif schema == 0x8080292c:
                        # 005de240 evaluates two contextual float4 expressions;
                        # 00c0be88 binds named inputs before invoking00266470.
                        predicate.update(
                            kind="expression_comparison",
                            diagnostic_text=package.name_at(blob, value),
                            left=package_expression_vm.contextual_expression(blob, value + 4),
                            right=package_expression_vm.contextual_expression(blob, value + 0x2c),
                            comparison_code=blob[value + 0x54])
                        comparison = {0: "approximately_equal", 1: "not_approximately_equal",
                                      2: "less_or_equal", 3: "greater_or_equal",
                                      4: "less", 5: "greater"}.get(blob[value + 0x54])
                        if comparison is None:
                            predicate["unresolved"] = True
                        else:
                            predicate.update(comparison=comparison, compared_lane=0)
                            if blob[value + 0x54] in (0, 1):
                                predicate["absolute_tolerance"] = 0.0010000000474974513
                    else:
                        predicate["unresolved"] = True
                    predicates.append(predicate)
                item.update(kind="conditional", operator={0: "all", 1: "any"}.get(mode, mode),
                            predicates=predicates, on_true=actions(target + 24, depth + 1),
                            on_false=actions(target + 40, depth + 1))
            elif cls == 0x80802afd:
                # 005dd204 builds a new target list, then dispatches its child
                # pattern. Iterator category1 is distinct from the explicitly
                # enumerated player slots; do not relabel it as all players.
                item.update(kind="select_entities", include_players=bool(blob[target]),
                            include_iterator_1=bool(blob[target + 1]),
                            actions=actions(target + 8, depth + 1))
            elif cls in (0x8080286a, 0x80802157, 0x808024cf):
                # The native GUID index now establishes the handlers, rather
                # than merely matching layouts. Retain unresolved selectors.
                fields = {0x8080286a: (8,), 0x80802157: (12,),
                          0x808024cf: (20, 32, 44)}[cls]
                item.update(kind="action_container", unresolved=True,
                            unknown_00=hex32(package.word(blob, target)),
                            action_groups=[dict(field_offset=field,
                                                actions=actions(target + field, depth + 1))
                                           for field in fields])
                if cls == 0x8080286a:
                    contexts = {0: "context_actor_08", 1: "input_targets", 2: "context_actor_0c"}
                    item.update(kind="rebind_context", native_handler="0057d288",
                                target_source=contexts.get(blob[target], blob[target]),
                                context_source=contexts.get(blob[target + 1], blob[target + 1]),
                                empty_context_runs_once=True)
                    item["unresolved"] = blob[target] > 2 or blob[target + 1] > 2
                elif cls == 0x80802157:
                    item.update(kind="spatial_target_query", native_handler="0057dbc8",
                                aggregate_targets=bool(blob[target + 5]),
                                run_with_empty_targets=bool(blob[target + 0x14]),
                                query_category=package.word(blob, target + 0x18))
                    query = relative(blob, target)
                    schema = package.word(blob, query - 4)
                    item["query"] = dict(schema=hex32(schema), offset=query)
                    if schema == 0x808028b1:
                        item["query"].update(radius=scalar_float(blob, query),
                                             center_offset=[scalar_float(blob, query + 0x10 + i * 4)
                                                            for i in range(3)])
                    # Query category filtering and the unused control bytes
                    # still require their spatial iterator's type registry.
                else:
                    item.update(kind="partition_target_quota", native_handler="0057dea8",
                                fraction=scalar_float(blob, target + 4),
                                minimum=package.word(blob, target + 8),
                                maximum=package.word(blob, target + 12))
                    for group, role in zip(item["action_groups"], ("selected", "remaining", "insufficient")):
                        group["role"] = role
                    item["ranking_unresolved"] = bool(package.word(blob, target))
            elif cls == 0x8080287b:
                package.word(blob, target + 0x30)
                item.update(kind="timer_command", identifier=hex32(package.word(blob, target)),
                            set_duration=bool(blob[target + 0x30]),
                            set_rate=bool(blob[target + 0x31]), rate=blob[target + 0x32])
                if item["set_duration"]:
                    item["duration_expression"] = package_expression_vm.contextual_expression(
                        blob, target + 8)
            elif cls == 0x8080247d:
                item.update(kind="assign_variable", identifier=hex32(package.word(blob, target)),
                            diagnostic_text=package.name_at(blob, target + 4),
                            value=package_expression_vm.contextual_expression(blob, target + 8))
            elif cls == 0x80802388:
                item.update(kind="attach_entity", unknown_00=hex32(package.word(blob, target)),
                            entity=hex32(package.word(blob, target + 4)))
            elif cls == 0x80802906:
                item.update(kind="identifier_action", identifier=hex32(package.word(blob, target)),
                            unknown_04=hex32(package.word(blob, target + 4)),
                            unknown_08=hex32(package.word(blob, target + 8)))
            elif cls == 0x80802495:
                item.update(kind="remove_entity", argument=blob[target])
            else:
                item["unresolved"] = True
            active.remove(target)
            result.append(item)
        return result

    if package.word(blob, 0) != len(blob):
        raise ValueError("pattern size mismatch")
    return actions(4)


def inspect_tag(tag, entry, native_types=None):
    cls, blob, filename = entry
    result = dict(tag=hex32(tag), class_id=hex32(cls), filename=filename,
                  sha256=hashlib.sha256(blob).hexdigest(), size=len(blob))
    edges = []
    if cls == 0x80800701:
        result["spawn_points"] = spawn_points(blob)
    elif cls == 0x808013f3:
        result["ai_interface"] = package_component_graph.ai_interface(blob)
        edges.append((int(result["ai_interface"]["compiled_ai"], 16), "compiled_ai", 0x40))
    elif cls == 0x80800734:
        result["components"] = []
        for p in package.array(blob, 16, 0x80800715, 12):
            component = package.word(blob, p)
            result["components"].append(hex32(component))
            edges.append((component, "component", p))
        result["component_bindings"] = package_component_graph.entity_bindings(blob)
    elif cls == 0x808012d9:
        result["members"] = squad_members(blob)
        result["candidate_placements"] = package_placement.squad_candidates(blob)
        result["placement_sources"] = placement_sources(blob)
        for member in result["members"]:
            for alternatives in member["alternatives"]:
                edges.extend((int(entity, 16), "squad_candidate", None) for entity in alternatives)
    elif cls == 0x80800576:
        result["actions"] = parse_pattern(blob)
        def walk(actions):
            for action in actions:
                if action.get("entity") and action["entity"] != "ffffffff":
                    edges.append((int(action["entity"], 16), "action_entity", action["offset"]))
                walk(action.get("on_true", []))
                walk(action.get("on_false", []))
                walk(action.get("actions", []))
                for group in action.get("action_groups", []):
                    walk(group["actions"])
        walk(result["actions"])
    elif cls == package.CONFIG_CLASS:
        component, root = component_root(blob)
        result.update(component_class=hex32(component), root_offset=root)
        result["component_layout"] = package_component_graph.layout(blob, native_types)
        if component == 0x80801308:
            result["ai_definition"] = package_component_graph.ai_definition(blob, root)
            edges.extend((int(value, 16), relation, root + offset)
                         for relation, value, offset in (
                             ("ai_interface", result["ai_definition"]["interface"], 0x190),
                             ("compiled_ai", result["ai_definition"]["compiled_ai"], 0x194)))
        elif component == 0x80802324:
            result["proximity_device"] = package_component_graph.proximity_device(blob, root)
        elif component == 0x808008f6:
            result["expressions"] = package_expression_vm.component(blob, root)
        elif component == 0x80800610:
            result["events"], event_edges = package_event_graph.export(blob, root)
            edges.extend(event_edges)
        elif component == 0x80800633:
            result["firing_area_resources"] = firing_area_resources(blob, root)
        elif component == 0x808008b0:
            result["activity_points"] = activity_points(blob, root)
        elif component == 0x80800688:
            result["ai"] = parse_ai_policies(blob, root)
        elif component == 0x80800740:
            # Holder definitions supply an entity to each object admitted by
            # their runtime filter. The preceding +40 word is not the entity;
            # keep the resource edge anchored to the actual +44 tag field.
            entity = package.word(blob, root + 0x44)
            result["holder"] = dict(entity=hex32(entity), entity_field_offset=0x44)
            if entity != 0xffffffff:
                edges.append((entity, "holder_entity", root + 0x44))
        elif component == 0x808028b6:
            result["status_patterns"] = status_patterns(blob, root)
            activation = result["status_patterns"]["activation"]
            if activation["pattern"] != "ffffffff":
                edges.append((int(activation["pattern"], 16),
                              "status_activation_pattern", root + 0x34))
            for periodic in result["status_patterns"]["periodic"]:
                if periodic["pattern"] != "ffffffff":
                    edges.append((int(periodic["pattern"], 16),
                                  "status_periodic_pattern", periodic["offset"] + 8))
        elif component == 0x80aabd40:
            result["damage"] = damage_profile(blob, root)
            for section in result["damage"]["sections"]:
                for response in section["responses"]:
                    for action in response["actions"]:
                        if "entity" in action:
                            edges.append((int(action["entity"], 16),
                                          "damage_response_entity",
                                          action["offset"] + action.get("entity_field_offset", 4)))
        elif component == 0x80aac3a2:
            result["damage_impulse"] = damage_impulse(blob, root)
        elif component == 0x80802c02:
            result["timer"] = dict(identifier=hex32(package.word(blob, root + 0x30)),
                                   duration=scalar_float(blob, root + 0x34),
                                   rate=blob[root + 0x38],
                                   expiry_pattern=hex32(package.word(blob, root + 0x40)))
            edges.append((package.word(blob, root + 0x40), "timer_expiry", root + 0x40))
        elif component == 0x80802b8f:
            # The relic's two identifiers address a typed pattern binding.
            # Which identifier is the event/channel is not yet established.
            target = relative(blob, root + 0x38)
            schema = package.word(blob, target - 4)
            binding = dict(unknown_30=hex32(package.word(blob, root + 0x30)),
                           unknown_34=hex32(package.word(blob, root + 0x34)),
                           schema=hex32(schema), offset=target)
            if schema == 0x808026da:
                pattern = package.word(blob, target + 4)
                binding.update(unknown_00=hex32(package.word(blob, target)),
                               pattern=hex32(pattern))
                edges.append((pattern, "bound_pattern", target + 4))
            else:
                binding["unresolved"] = True
            result["pattern_binding"] = binding
        if len(blob) >= 0x40 and package.word(blob, 0x38) == 0x80800937:
            result["volumes"] = parse_volumes(blob)
    result["strings"] = [s.decode("ascii") for s in re.findall(rb"[ -~]{8,}", blob)]
    return result, edges


def export(catalog, tags, roots=(), max_depth=2, placement_tables=(), native_types=None):
    if "scenario" not in catalog:
        raise ValueError("encounter export requires a scenario-scoped full catalog")
    controllers, placements_out, definitions, edges, unresolved = [], [], {}, [], []
    required = set(roots)
    for table in placement_tables:
        if table not in tags or tags[table][0] != 0x808009a2:
            raise ValueError(f"missing or invalid destination placement table {table:08x}")
        required.add(table)
        for value in placements(tags[table][1], 4):
            # Explicit supplemental map tables are not automatically in the
            # selected mission's scene roster. Preserve that unresolved scope.
            placements_out.append(dict(source=hex32(table), scopes=[],
                                       scope_unresolved=True, **value))
            required.add(int(value["template"], 16))
    known_slots = {f"{s['key']}:{s['variant']}:{s['index']}"
                   for obj in catalog["objects"] for s in obj["slots"]}
    names_by_registry = {}
    for obj in catalog["objects"]:
        for slot in obj["slots"]:
            registry = names_by_registry.setdefault(slot["key"], {})
            for name in {slot["name"], slot["name"].rsplit(".", 1)[-1]}:
                registry.setdefault(package.fnv1(name), set()).add(name)
    for obj in catalog["objects"]:
        scopes = [dict(state_hash=s["state_hash"], map_bubble=s["map_bubble"],
                       state_index=s["state_index"])
                  for s in catalog["scenario"]["scenes"] if obj["tag"] in s["objects"]]
        names = {(s["variant"], s["index"]): s["name"] for s in obj["slots"]}
        for placement in obj["placements"]:
            scope = [s for s in scopes if placement["map_bubble"] in (-1, s["map_bubble"])]
            if not scope:
                continue
            # Geometry and firing-area resources have no authority/sense
            # schema, so they are absent from the sensor-only bindings.
            for value in placement["placed_tags"]:
                placed = int(value, 16)
                if placed not in tags:
                    required.add(placed)
                    continue
                cls, blob, _ = tags[placed]
                if cls == package.CONFIG_CLASS:
                    required.add(placed)
                elif cls == package.INDIRECT_CLASS and blob != bytes(48):
                    if len(blob) != 48 or package.word(blob, 0) != 48:
                        unresolved.append(dict(tag=value, reason="unsupported_indirect_placement"))
                    else:
                        required.add(package.word(blob, 12))
            table = int(placement["entity_placement_tag"], 16)
            if table != ABSENT:
                required.add(table)
                if table in tags:
                    if tags[table][0] != 0x808009a2:
                        raise ValueError("unsupported static placement table")
                    for value in placements(tags[table][1], 4):
                        placements_out.append(dict(object=obj["tag"], scopes=scope,
                                                   source=hex32(table), **value))
                        required.add(int(value["template"], 16))
            for binding in placement["bindings"]:
                tag = int(binding["config_tag"], 16)
                required.add(tag)
                row = dict(object=obj["tag"], scopes=scope, phase_hash=placement["phase_hash"],
                           name=names[binding["variant"], binding["index"]], **binding)
                row["family_name"] = FAMILIES.get(row["variant"], "unknown")
                if tag not in tags:
                    # A scoped catalog can outlive a partial tag extraction.
                    # Preserve its declared binding, but do not invent the
                    # resource-specific relationships we cannot inspect.
                    row["unresolved"] = "missing_controller_definition"
                    controllers.append(row)
                    continue
                blob = tags[tag][1]
                root = binding["descriptor_offset"]
                component = binding["component_class"]
                if component == "8080092e":
                    row["placements"] = placements(blob, root + 0x44)
                    required.update(int(v["template"], 16) for v in row["placements"])
                elif component == "808007bc":
                    row["squad_definition"] = hex32(package.word(blob, root + 0x44))
                    required.add(int(row["squad_definition"], 16))
                elif component == "80800510":
                    row["attached_entity"] = hex32(package.word(blob, root + 0x44))
                    required.add(int(row["attached_entity"], 16))
                elif component == "80800560":
                    row["ai"] = parse_ai_policies(blob, root)
                    for policy in row["ai"]["policies"]:
                        policy["name_candidates"] = sorted(names_by_registry.get(row["key"], {}).get(
                            policy["name_hash"], ()))
                elif component == "808006d5":
                    row["source_resource"] = sensor_reference(blob, root + 0x44)
                elif component == "808003c0":
                    # A declared resource reference, distinct from the
                    # performance's task/state hashes and argument pairs.
                    row["bound_resource"] = sensor_reference(blob, root + 0x44)
                elif component == "808007e8":
                    row["source_resources"] = [sensor_reference(blob, p)
                        for p in package.array(blob, root + 0x44, 0x808004b1, 8)]
                # These pairs locate research candidates without pretending
                # that every matching word has a recovered field meaning.
                row["sensor_reference_candidates"] = [dict(offset=p, target=sensor_reference(blob, p))
                    for p in range(0, len(blob) - 7, 4)
                    if sensor_reference(blob, p) in known_slots]
                controllers.append(row)
    required.discard(ABSENT)
    pending = required
    for depth in range(max_depth + 1):
        following = set()
        for tag in sorted(pending):
            if hex32(tag) in definitions:
                continue
            if tag not in tags:
                unresolved.append(dict(tag=hex32(tag), reason="missing_explicit_reference"))
                continue
            result, links = inspect_tag(tag, tags[tag], native_types)
            definitions[hex32(tag)] = result
            for child, relation, offset in links:
                if child == ABSENT:
                    continue
                edges.append(dict(source=hex32(tag), target=hex32(child), relation=relation,
                                  source_offset=offset, evidence="decoded_field"))
                following.add(child)
            # Candidate tag links are searchable hints only. Do not traverse
            # them automatically: integers/name hashes can equal valid tags.
            blob = tags[tag][1]
            result["tag_reference_candidates"] = [dict(offset=p, target=hex32(package.word(blob, p)))
                for p in range(0, len(blob) - 3, 4)
                if package.word(blob, p) != tag and package.word(blob, p) in tags]
        pending = following - {int(key, 16) for key in definitions}
        if not pending:
            break
    unresolved.extend(dict(tag=hex32(tag), reason="depth_limit") for tag in sorted(pending)
                      if hex32(tag) not in definitions and tag in tags)
    authored_placements = list(placements_out)
    for controller in controllers:
        authored_placements.extend(controller.get("placements", []))
    for definition in definitions.values():
        for member in definition.get("candidate_placements", []):
            for tier in member["tiers"]:
                authored_placements.extend(candidate["placement"] for candidate in tier)
    for value in authored_placements:
        package_placement.bind_arguments(value, tags, native_types)
    return dict(format_version=1, game=catalog["game"], scenario=catalog["scenario"]["tag"],
                scope="Authored relationships; activation, server policy and physical acceptance remain separate.",
                controllers=controllers, static_placements=placements_out, definitions=definitions,
                edges=edges, unresolved=unresolved)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--tags", type=Path, action="append", required=True)
    parser.add_argument("--catalog", type=Path, required=True)
    parser.add_argument("--root", type=lambda value: int(value, 16), action="append", default=[])
    parser.add_argument("--depth", type=int, default=2)
    parser.add_argument("--placement-table", type=lambda value: int(value, 16), action="append", default=[],
                        help="Explicit supplemental destination entity table; does not infer scene membership")
    parser.add_argument("--output", type=Path, required=True)
    parser.add_argument("--native-types", type=Path,
                        help="Optional package_native_types.py JSON for verified inheritance")
    args = parser.parse_args()
    if not 0 <= args.depth <= 16:
        parser.error("depth must be between0 and16")
    tags = {}
    for path in args.tags:
        for tag, value in package.load_tags(path).items():
            if tag in tags and tags[tag][:2] != value[:2]:
                raise ValueError(f"conflicting tag revision {tag:08x}")
            tags[tag] = value
    native_types = json.loads(args.native_types.read_text())["types"] if args.native_types else None
    result = export(json.loads(args.catalog.read_text()), tags, args.root, args.depth,
                    args.placement_table, native_types)
    args.output.parent.mkdir(parents=True, exist_ok=True)
    args.output.write_text(json.dumps(result, indent=2) + "\n")
    print(f"{len(result['controllers'])} controllers; {len(result['definitions'])} definitions; "
          f"{len(result['unresolved'])} unresolved references")


if __name__ == "__main__":
    main()
