"""Read authority fields directly from native ELF descriptors for offline audits.

Integer and float wire codes are retained exactly. Unsupported native types fail
explicitly. This is an inspector, not an encoder or source of server defaults.
"""
from functools import cache

from decode_bap_schema_bits import read_fields, schema_root_layout, array_wrapper_for_schema


class NativeSchemaReader:
    def __init__(self, client):
        self.client = client

    @cache
    def layout(self, handle):
        _, root = self.client.schema_root_for_handle(handle)
        fields = read_fields(self.client, root)
        array = array_wrapper_for_schema(self.client, root, schema_root_layout(self.client, root), fields)
        return fields, array

    def read(self, reader, handle, count=None, depth=0):
        if depth > 32:
            raise ValueError("schema depth exceeds32")
        fields, array = self.layout(handle)
        repetitions = 1 if array is None else array.capacity if count is None else count
        if array is not None and not 0 <= repetitions <= array.capacity:
            raise ValueError("native array count exceeds capacity")
        result = []
        for _ in range(repetitions):
            previous = None
            entry = []
            for field in fields:
                present = not field.has_presence or bool(reader.u(1))
                value = None
                if present:
                    if field.type_id == 1:
                        value = self.read(reader, field.nested_handle,
                                          previous if field.aux0 == 0x01000000 else None, depth+1)
                        previous = None
                    elif field.type_id in (23, 34, 41):
                        selector_present = bool(reader.u(1))
                        handle_value = reader.u(32) if selector_present else 0xffffffff
                        value = dict(selector_present=selector_present, handle=f"{handle_value:08x}")
                        # Type 34's native decoder (00e45604) reads the
                        # optional 80800046 selector, then the selected body.
                        # Its destination differs from type 41, not its wire
                        # representation. See notes/bap-schema-bitstream.md.
                        if field.type_id in (34, 41) and handle_value != 0xffffffff:
                            value["fields"] = self.read(reader, handle_value, depth=depth+1)
                        previous = handle_value
                    elif field.type_id == 38:
                        raise ValueError(f"unsupported dynamic type{field.type_id} at {handle:08x}+{field.object_offset:x}")
                    else:
                        width = field.bit_width
                        if field.type_id == 2:
                            width = 1
                        elif field.type_id == 11:
                            width = field.aux1 if 0 < field.aux1 < 32 else 32
                        elif field.type_id == 13 and field.bit_width == 0 and field.aux0 == 0x80:
                            width = 96
                        elif field.type_id == 35 and field.bit_width == 0:
                            width = 64
                        if not 0 < width <= 96:
                            raise ValueError(f"unsupported scalar type{field.type_id} at {handle:08x}+{field.object_offset:x}")
                        value = reader.u(width)
                        previous = value
                entry.append(dict(offset=f"{field.object_offset:x}", present=present, value=value))
            result.append(entry)
        return result if array is not None else result[0]
