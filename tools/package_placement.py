"""Authored entity placements and per-component initialization arguments.

001f7724 selects arguments by component ordinal;001f8560 inserts the relative
linked list at placement+78. These are typed initializers, not byte patches to
the immutable entity definition. Unknown argument subclasses stay opaque.
"""
import math
import struct

import package_sensor_catalog as package
from package_component_graph import layout, pointer
from package_native_types import ancestry


def placement(blob, offset):
    package.word(blob, offset + 124)
    if package.word(blob, offset + 8) != 0x80800906:
        raise ValueError("unsupported placement entity reference")
    rotation = list(struct.unpack_from(">4f", blob, offset + 16))
    position = list(struct.unpack_from(">3f", blob, offset + 32))
    if not all(math.isfinite(value) for value in rotation + position):
        raise ValueError("nonfinite placement transform")
    arguments, seen = [], set()
    field = offset + 0x78
    while (node := pointer(blob, field)) is not None:
        if node in seen:
            raise ValueError("cyclic placement arguments")
        seen.add(node)
        schema = package.word(blob, node - 4)
        ordinal = package.word(blob, node + 4)
        if arguments and ordinal <= arguments[-1]["component_index"]:
            raise ValueError("placement arguments must have distinct ordered component indices")
        argument = dict(offset=node, schema=f"{schema:08x}", component_index=ordinal,
                        unresolved=True)
        if schema == 0x80801333:
            # 0021f284 reads+c..+1c;10/14 fall back to the base AI identity
            # on811c9dc5, then18/1c successively inherit their predecessor.
            argument.update(kind="ai_identity_initialization",
                            auxiliary_pointer=pointer(blob, node + 8),
                            identity_hashes=[f"{package.word(blob, node + p):08x}"
                                             for p in (12, 16, 20, 24, 28)],
                            native_consumer="0021f284")
        elif schema == 0x808003de:
            argument.update(kind="player_spawn_table", resource=f"{package.word(blob, node + 8):08x}",
                            native_consumer="00c15e40", unresolved=False)
        elif schema == 0x808028fa:
            # The placed device wrapper resolves a named map device group;
            # +8 is a relative string, not a numerical device identifier.
            argument.update(kind="device_group_binding",
                            device_group=package.name_at(blob, node + 8),
                            unresolved=False)
        elif schema == 0x80802b15:
            # 004a742c matches each key against definition+60's named slots,
            # validates the selected value against that slot's choices, and
            # falls back to its default. Exact presentation roles stay unnamed.
            argument.update(kind="named_choice_initialization",
                            selections=[dict(slot_hash=f"{package.word(blob, row):08x}",
                                             choice_hash=f"{package.word(blob, row + 4):08x}")
                                        for row in package.array(blob, node + 8, 0x80802a4e, 8)],
                            selector_hash=f"{package.word(blob, node + 16):08x}",
                            native_consumer="004a742c")
        arguments.append(argument)
        field = node
    return dict(offset=offset, template=f"{package.word(blob, offset):08x}",
                template_offset=package.word(blob, offset + 4),
                rotation=rotation, position=position, arguments=arguments)


def placements(blob, field):
    return [placement(blob, offset)
            for offset in package.array(blob, field, 0x80800406, 128)]


def squad_candidates(blob):
    members = []
    for row in package.array(blob, 0x1c, 0x808014d6, 28):
        tiers = []
        for field in (row + 4, row + 12, row + 20):
            candidates = []
            for entry in package.array(blob, field, 0x80801348, 12):
                target = pointer(blob, entry)
                if target is None or package.word(blob, target - 4) != 0x80800406:
                    raise ValueError("unsupported squad placement")
                candidates.append(dict(placement=placement(blob, target),
                                       name_hash=f"{package.word(blob, entry + 4):08x}",
                                       unknown_08=package.word(blob, entry + 8)))
            tiers.append(candidates)
        members.append(dict(name_hash=f"{package.word(blob, row):08x}", tiers=tiers))
    return members


def bind_arguments(value, tags, native_types=None):
    """Resolve component ordinals without treating schema+8 as inheritance."""
    entity = tags.get(int(value["template"], 16))
    if entity is None:
        return
    if entity[0] != 0x80800734:
        raise ValueError("placement target is not an entity")
    components = list(package.array(entity[1], 16, 0x80800715, 12))
    for argument in value["arguments"]:
        ordinal = argument["component_index"]
        if ordinal >= len(components):
            raise ValueError("placement argument component outside entity")
        component = package.word(entity[1], components[ordinal])
        argument["component"] = f"{component:08x}"
        if component not in tags:
            continue
        initial = layout(tags[component][1], native_types)["initial_state"]
        argument["base_initialization"] = initial
        if initial and native_types is not None and argument["schema"] in native_types:
            parents = [row["schema"] for row in ancestry(native_types, argument["schema"])]
            argument["inheritance"] = parents
            argument["compatible_initializer"] = initial["schema"] in parents
            if not argument["compatible_initializer"]:
                raise ValueError("placement argument does not inherit component initializer")
