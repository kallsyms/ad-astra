"""Typed component roots, interface views and authored AI interface bindings."""
import math
import struct

import package_sensor_catalog as package
import package_native_types


def entity_interface_exports(blob, guid):
    """Resolve every native interface export in an entity definition.

    This GUID hash table is separate from the component's serialized views
    and superclass chain. Native 00284e28 resolves its bucket; 002049e0 selects
    the first 28-byte export, and enumeration continues over the encoded count.
    Several components can export the same interface, including default no-op
    implementations. An export alone does not establish a sensed property.
    """
    if package.word(blob, 0) != len(blob) or package.word(blob, 8) != 0x80800906:
        raise ValueError("unsupported entity interface root")
    if not isinstance(guid, int) or not 0 <= guid <= 0xffffffff:
        raise ValueError("interface GUID must be a 32-bit integer")
    descriptor = 0x28
    seed, capacity, hash_relative, _, exports_relative, export_count = struct.unpack_from(
        ">6I", blob, descriptor)
    if not capacity or capacity & (capacity - 1) or capacity > 65536:
        raise ValueError("invalid entity interface hash capacity")
    hash_start = descriptor + hash_relative + 0x18
    export_start = descriptor + exports_relative + 0x20
    if (hash_start < descriptor or hash_start + capacity * 8 > len(blob)
            or export_start < descriptor or export_start + export_count * 28 > len(blob)):
        raise ValueError("entity interface table outside resource")
    value = ((guid ^ seed) + (guid << 4)) & 0xffffffff
    value ^= value >> 10
    value = (value + (value << 7)) & 0xffffffff
    value ^= value >> 13
    bucket = value & (capacity - 1)
    for _ in range(capacity):
        found, packed = struct.unpack_from(">2I", blob, hash_start + bucket * 8)
        if found == guid:
            first, count = packed >> 16, packed & 0x7fff
            if first >= 0x8000 or not count or first + count > export_count:
                raise ValueError("entity interface export range outside table")
            result = []
            for index in range(first, first + count):
                offset = export_start + index * 28
                values = struct.unpack_from(">7I", blob, offset)
                result.append(dict(
                    guid=f"{guid:08x}", hash_bucket=bucket, export_index=index,
                    offset=offset, unknown_00=values[0], runtime_offset=values[1],
                    unknown_08=values[2], native_class_reference=f"{values[3]:08x}",
                    component_resource=f"{values[4]:08x}", definition_view_offset=values[5],
                    interface_metadata=f"{values[6]:08x}"))
            return result
        if not packed & 0x8000:
            return []
        bucket = (bucket + 1) & (capacity - 1)
    raise ValueError("entity interface hash probe did not terminate")


def entity_bindings(blob):
    """Preserve typed input/output views in entity root80800906.

    Rows8080054e connect an input descriptor (for example event80800927 or
    expression80800668) to an output interface and optional channel ordinal.
    The descriptor resource can differ from the component occupying its slot:
    derived components retain inherited interface views. Do not rewrite those
    references to the enclosing component or flatten them to a name hash.
    """
    if package.word(blob, 0) != len(blob) or package.word(blob, 8) != 0x80800906:
        raise ValueError("unsupported entity binding root")
    components = [package.word(blob, row)
                  for row in package.array(blob, 16, 0x80800715, 12)]

    def endpoint(offset):
        scope, resource, view, schema, packed = struct.unpack_from(">5I", blob, offset)
        index = packed >> 16
        if resource != 0xffffffff and index >= len(components):
            raise ValueError("entity binding component index outside component table")
        if resource == 0xffffffff and (schema != 0xffffffff or index != 0xffff):
            raise ValueError("inconsistent absent entity binding")
        return dict(scope_hash=f"{scope:08x}", resource=f"{resource:08x}",
                    view_offset=view, schema=f"{schema:08x}",
                    component_index=index,
                    component_resource=None if index == 0xffff else f"{components[index]:08x}",
                    unknown_12=packed & 0xffff)

    return [dict(offset=row, input=endpoint(row), output=endpoint(row + 20),
                 output_index=struct.unpack_from(">i", blob, row + 40)[0])
            for row in package.array(blob, 24, 0x8080054e, 44)]


def pointer(blob, field):
    delta = struct.unpack_from(">i", blob, field)[0]
    if not delta:
        return None
    target = field + delta
    if not 4 <= target < len(blob):
        raise ValueError("component relative pointer outside resource")
    return target


def proximity_device(blob, root):
    """Local unit-proximity device requests, definition80802324/runtime80802635.

    Native query/update00cc2a74/00cc2c98 and independent Winter source spans
    establish these fields. Hold uses a native clock conversion; do not label
    its authored value seconds. Position records still require provider binding
    and owning placement composition before they become world query centers.
    """
    if package.word(blob, root - 4) != 0x80802324:
        raise ValueError("unexpected proximity device definition")
    enabled = blob[root + 0x78]
    hold, radius = struct.unpack_from(">2f", blob, root + 0x7c)
    if enabled not in (0, 1) or not all(math.isfinite(v) for v in (hold, radius)):
        raise ValueError("invalid proximity device settings")
    if radius < 0:
        raise ValueError("negative proximity query radius")
    positions = []
    for offset in package.array(blob, root + 0xc0, 0x80800608, 64):
        transform = struct.unpack_from(">8f", blob, offset + 0x10)
        if not all(math.isfinite(value) for value in transform):
            raise ValueError("nonfinite proximity position source")
        positions.append(dict(
            offset=offset,
            rotation_like=list(transform[:4]), offset_like=list(transform[4:]),
            unknown_words={f"unknown_{i:02x}": f"{package.word(blob, offset + i):08x}"
                           for i in (*range(0, 0x10, 4), *range(0x30, 0x40, 4))}))
    return dict(enabled=bool(enabled), authored_hold_value=hold, query_radius=radius,
                optional_query_volume_offset=pointer(blob, root + 0x84),
                position_records=positions,
                native_query="00cc2a74", native_update="00cc2c98",
                limits="Local requests to a bound device, subject to native guards; "
                       "not a squad activation predicate, observed door polarity, "
                       "host-time delay or measured world query center.")


def layout(blob, native_types=None):
    if package.word(blob, 0) != len(blob):
        raise ValueError("component size mismatch")
    result = {}
    for field, role in ((4, "initial_state"), (8, "runtime"), (12, "definition")):
        offset = pointer(blob, field)
        if offset is None:
            result[role] = None
            continue
        schema = f"{package.word(blob, offset - 4):08x}"
        row = dict(offset=offset, schema=schema)
        if native_types is not None and schema in native_types:
            row["inheritance"] = [entry["schema"] for entry in
                                   package_native_types.ancestry(native_types, schema)]
            row["native_size"] = native_types[schema]["size"]
            if offset + row["native_size"] > len(blob):
                raise ValueError("component native extent outside resource")
        result[role] = row
    result["interfaces"] = [dict(offset=pointer(blob, row),
                                  schema=f"{package.word(blob, row + 4):08x}",
                                  unknown_08=package.word(blob, row + 8))
                             for row in package.array(blob, 24, 0x80800930, 12)]
    # Separate the serialized runtime views from the descriptor inheritance.
    # In particular, definition+8 names a runtime schema, not its parent class.
    return result


def ai_interface(blob):
    if package.word(blob, 0) != len(blob):
        raise ValueError("AI interface size mismatch")
    inputs = []
    for ordinal, row in enumerate(package.array(blob, 0x14, 0x80801341, 12)):
        nodes = [struct.unpack_from(">H", blob, p)[0]
                 for p in package.array(blob, row + 4, 0x80800006, 2)]
        inputs.append(dict(index=ordinal, name_hash=f"{package.word(blob, row):08x}", graphs=nodes))
    sequences = []
    for ordinal, row in enumerate(package.array(blob, 0x1c, 0x80801485, 16)):
        sequences.append(dict(index=ordinal, name_hash=f"{package.word(blob, row):08x}",
                              unknown_04=f"{package.word(blob, row + 4):08x}",
                              path=package.name_at(blob, row + 8),
                              resource=f"{package.word(blob, row + 12):08x}"))
    categories = []
    for ordinal, row in enumerate(package.array(blob, 0x24, 0x8080144a, 20)):
        categories.append(dict(index=ordinal, unknown_00=package.word(blob, row),
                               unknown_04=package.word(blob, row + 4),
                               category_hash=f"{package.word(blob, row + 8):08x}",
                               action_hashes=[f"{package.word(blob, p):08x}"
                                   for p in package.array(blob, row + 12, 0x80800070, 4)]))
    # 00233b98 admits the interface's +10 graph when no admitted named-input
    # graph has the replacement flag. A named input's graph is not the default.
    return dict(compiled_ai=f"{package.word(blob, 0x40):08x}",
                fallback_graph=struct.unpack_from(">h", blob, 0x10)[0],
                named_inputs=inputs, sequences=sequences, performance_categories=categories)


def value_inputs(blob, field):
    """Preserve named 80800927 getters shared by event and AI components.

    These ordinals belong to the consuming component. Entity8080054e bindings
    select the producer and its output ordinal, which can differ. For example,
    Malok's AI input5 reads expression output1, both named boss_phase.
    """
    return [dict(index=index, offset=row,
                 getter_resource=f"{package.word(blob, row):08x}",
                 getter_offset=package.word(blob, row + 4),
                 getter_schema=f"{package.word(blob, row + 8):08x}",
                 unknown_0c=f"{package.word(blob, row + 0x0c):08x}",
                 unknown_10=f"{package.word(blob, row + 0x10):08x}",
                 name_hash=f"{package.word(blob, row + 0x14):08x}",
                 unknown_18=f"{package.word(blob, row + 0x18):08x}")
            for index, row in enumerate(package.array(blob, field, 0x80800927, 28))]


def ai_definition(blob, root):
    return dict(interface=f"{package.word(blob, root + 0x190):08x}",
                compiled_ai=f"{package.word(blob, root + 0x194):08x}",
                value_inputs=value_inputs(blob, root + 0x1a0))
