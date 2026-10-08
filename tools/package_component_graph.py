"""Typed component roots, interface views and authored AI interface bindings."""
import struct

import package_sensor_catalog as package
import package_native_types


def pointer(blob, field):
    delta = struct.unpack_from(">i", blob, field)[0]
    if not delta:
        return None
    target = field + delta
    if not 4 <= target < len(blob):
        raise ValueError("component relative pointer outside resource")
    return target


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
    categories = []
    for ordinal, row in enumerate(package.array(blob, 0x24, 0x8080144a, 20)):
        categories.append(dict(index=ordinal, unknown_00=package.word(blob, row),
                               unknown_04=package.word(blob, row + 4),
                               category_hash=f"{package.word(blob, row + 8):08x}",
                               action_hashes=[f"{package.word(blob, p):08x}"
                                   for p in package.array(blob, row + 12, 0x80800070, 4)]))
    return dict(compiled_ai=f"{package.word(blob, 0x40):08x}",
                named_inputs=inputs, performance_categories=categories)
