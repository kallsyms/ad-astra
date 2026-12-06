#!/usr/bin/env python3
"""Decode BAP 0x7b child schema bitstreams with static ELF schema metadata."""

from __future__ import annotations

import argparse
import contextlib
import io
import json
import struct
from dataclasses import dataclass
from itertools import groupby
from pathlib import Path
from typing import Iterable

from analyze_bap7b_capture import parse_bap7b_payload
from static_bap_schema import (
    INLINE_SCHEMA_FIELD_ENTRY_OFFSET,
    INLINE_SCHEMA_FIELD_ENTRY_SIZE,
    SCHEMA_FIELD_ENTRY_OFFSET,
    SCHEMA_FIELD_ENTRY_SIZE,
    SCHEMA_LAYOUT_LEGACY,
    SCHEMA_LAYOUT_INLINE124,
    ElfImageClient,
    logical32,
    read_schema_header,
    schema_root_layout,
)


# Type-2 fields are single-bit booleans, including width-zero fields with a
# hashed metadata reference. The former 9b01d2bb -> 80800e33 override mistook
# adjacent runtime metadata for a nested codec: mission completion root.0.6.5
# consumes one bit (June 16 frame 51408), not a nested schema.


@dataclass(frozen=True)
class Field:
    index: int
    type_id: int
    has_presence: bool
    nested_handle: int
    aux0: int
    bit_width: int
    aux1: int
    aux2: int
    object_offset: int
    bit_or_hash: int
    tag: int


@dataclass(frozen=True)
class ArrayWrapper:
    capacity: int
    child_handle: int | None
    child_stride: int
    child_field_count: int
    scalar_field: Field | None = None


class BitReader:
    def __init__(self, data: bytes) -> None:
        self.data = data
        self.nbit = 0

    def remaining(self) -> int:
        return len(self.data) * 8 - self.nbit

    def read_bit(self) -> int:
        if self.remaining() <= 0:
            raise EOFError(f"bitstream exhausted at bit 0x{self.nbit:x}")
        value = (self.data[self.nbit // 8] >> (7 - self.nbit % 8)) & 1
        self.nbit += 1
        return value

    def read_uint(self, width: int) -> int:
        if width < 0 or width > 64:
            raise ValueError(f"unsupported scalar width {width}")
        value = 0
        for _ in range(width):
            value = (value << 1) | self.read_bit()
        return value


def parse_int(text: str) -> int:
    return int(text, 0)


def scalar_type_name(type_id: int) -> str:
    return {
        1: "nested",
        2: "bool",
        3: "u8-ish",
        4: "s16-ish",
        5: "u32-ish",
        6: "u64",
        7: "u8-ish",
        9: "u32-ish",
        11: "real32",
        23: "optional-schema-handle",
        24: "dispatched-scalar",
        41: "dynamic-schema",
    }.get(type_id, f"type{type_id}")


def read_optional_schema_handle(reader: BitReader) -> tuple[int, int]:
    present = reader.read_bit()
    if not present:
        return present, 0xFFFFFFFF
    return present, reader.read_uint(32)


def decode_single_scalar_schema(
    client: ElfImageClient,
    reader: BitReader,
    handle: int,
) -> str | None:
    start_bit = reader.nbit

    def unsupported() -> None:
        reader.nbit = start_bit
        return None

    try:
        _label, root = client.schema_root_for_handle(handle)
        fields = read_fields(client, root)
    except Exception:
        return unsupported()
    if len(fields) != 1 or array_wrapper_for_schema(
        client, root, schema_root_layout(client, root), fields
    ):
        return unsupported()
    field = fields[0]
    present = True
    if field.has_presence:
        present = reader.read_bit() != 0
    if not present:
        return "absent"
    if field.type_id == 2:
        return f"bool:{reader.read_bit()}"
    if field.type_id == 23:
        selector_present, selected_handle = read_optional_schema_handle(reader)
        return f"schema-handle:0x{selected_handle:08x}/present:{selector_present}"
    if field.type_id == 11:
        width = field.aux1 if 0 < field.aux1 < 32 else 32
        raw = reader.read_uint(width)
        if width != 32:
            return f"real32/quantized-code:{raw}/width:{width}"
        value = struct.unpack(">f", raw.to_bytes(4, "big"))[0]
        return f"real32:0x{raw:08x}/value:{value:g}"
    if field.type_id == 1:
        try:
            _label, child_root = client.schema_root_for_handle(field.nested_handle)
            child_fields = read_fields(client, child_root)
            wrapper = array_wrapper_for_schema(
                client,
                child_root,
                schema_root_layout(client, child_root),
                child_fields,
            )
        except Exception:
            return unsupported()
        if wrapper is None or wrapper.scalar_field is None:
            return unsupported()
        if wrapper.scalar_field.has_presence:
            return unsupported()
        values: list[int] = []
        for _ in range(wrapper.capacity):
            element_present, value = read_scalar_array_element(reader, wrapper.scalar_field)
            if not element_present or value is None:
                return unsupported()
            values.append(value)
        bias = wrapper.scalar_field.aux0
        decoded = [value - bias for value in values]
        runs = ",".join(
            f"{value}x{sum(1 for _ in run)}" for value, run in groupby(decoded)
        )
        return (
            f"{scalar_type_name(wrapper.scalar_field.type_id)}[{wrapper.capacity}]"
            f"/decoded-runs:{runs}"
        )
    if field.bit_width > 0 and field.type_id != 1:
        value = reader.read_uint(field.bit_width)
        decoded = value - field.aux0
        return f"{scalar_type_name(field.type_id)}:0x{value:x}/decoded:{decoded}"
    return unsupported()


def read_fields(client: ElfImageClient, root: int) -> list[Field]:
    layout = schema_root_layout(client, root)
    field_count, _handle, _stride, _bit_span, _extra = read_schema_header(client, root, layout)
    out: list[Field] = []
    for index in range(field_count):
        if layout == SCHEMA_LAYOUT_INLINE124:
            entry = root + INLINE_SCHEMA_FIELD_ENTRY_OFFSET + index * INLINE_SCHEMA_FIELD_ENTRY_SIZE
            type_word = client.read("read32", entry + 0x04)
            out.append(
                Field(
                    index=index,
                    type_id=(type_word >> 24) & 0xFF,
                    has_presence=(type_word & 0x00010000) != 0,
                    nested_handle=client.read("read32", entry + 0x08),
                    aux0=client.read("read32", entry + 0x0C),
                    bit_width=client.read("read32", entry + 0x10),
                    aux1=client.read("read32", entry + 0x14),
                    aux2=client.read("read32", entry + 0x18),
                    # Inline entry points at its control word. Location/tag
                    # precede it; +0x1c begins the NEXT field's metadata.
                    object_offset=client.read("read32", entry - 0x0C),
                    bit_or_hash=client.read("read32", entry - 0x08),
                    tag=client.read("read32", entry - 0x04),
                )
            )
            continue
        if layout == SCHEMA_LAYOUT_LEGACY:
            entry = root + SCHEMA_FIELD_ENTRY_OFFSET + index * SCHEMA_FIELD_ENTRY_SIZE
            type_word = client.read("read32", entry + 0x10)
            out.append(
                Field(
                    index=index,
                    type_id=(type_word >> 24) & 0xFF,
                    has_presence=(type_word & 0x00010000) != 0,
                    nested_handle=client.read("read32", entry + 0x14),
                    aux0=client.read("read32", entry + 0x18),
                    bit_width=client.read("read32", entry + 0x1C),
                    aux1=client.read("read32", entry + 0x20),
                    aux2=client.read("read32", entry + 0x24),
                    object_offset=client.read("read32", entry + 0x00),
                    bit_or_hash=client.read("read32", entry + 0x04),
                    tag=client.read("read32", entry + 0x08),
                )
            )
            continue
        raise ValueError(f"unsupported schema layout {layout}")
    return out


def signed_bias_note(value: int, field: Field) -> str:
    bias = field.aux0
    if bias != 0:
        return f" decoded={value - bias}"
    return ""


def array_wrapper_for_schema(client: ElfImageClient, root: int, layout: str, fields: list[Field]) -> ArrayWrapper | None:
    if layout != SCHEMA_LAYOUT_INLINE124 or len(fields) != 1:
        return None
    field = fields[0]

    try:
        _field_count, _handle, stride, _bit_span, _extra = read_schema_header(client, root, layout)
        capacity = client.read("read32", root + 0x10)
        child_stride_a = client.read("read32", root + 0x14)
        child_stride_b = client.read("read32", root + 0x18)
        child_field_count = client.read("read32", root + 0x1C)
    except Exception:
        return None

    if not (0 < capacity <= 4096):
        return None
    if child_stride_a == 0:
        return None
    if capacity * child_stride_a != stride:
        return None

    if field.type_id != 1:
        if child_field_count != 0 or field.has_presence:
            # These roster/loadout arrays encode a presence bit per s16.
            # Treating each wrapper as one scalar shifted all later cached
            # stat fields. Both have a one-field, two-byte element layout.
            roster_s16 = (
                _handle in (0x808045C4, 0x8080599A)
                and child_field_count == 1 and child_stride_a == child_stride_b == 2
                and field.type_id == 4 and field.bit_width == 16 and field.has_presence
            )
            sensor_state_array = (
                _handle in (0x808040B9, 0x8080411B) and capacity == 24
                and child_field_count == 1 and child_stride_a == child_stride_b == 1
                and field.type_id == 3 and field.has_presence
                and field.bit_width == (7 if _handle == 0x808040B9 else 6)
            )
            selected_scalar_array = (
                _handle in (0x80801082, 0x80801086, 0x808016D2, 0x8080471B, 0x8080472B, 0x80804625, 0x808047D8, 0x80804B0C, 0x80804C98)
                and field.has_presence and child_stride_a == child_stride_b
                and field.type_id in (3, 5, 6, 9, 11)
            )
            selected_state_array = (
                _handle == 0x80804C21 and capacity == 2048
                and child_field_count == 1 and child_stride_a == child_stride_b == 1
                and field.type_id == 3 and field.has_presence
                and field.bit_width == 2 and field.aux0 == 1
            )
            activity_stat_array = (
                (_handle, capacity) in ((0x80804635, 64), (0x8080440C, 24), (0x8080439F, 24), (0x8080411E, 12))
                and child_field_count == 1 and child_stride_a == child_stride_b == 4
                and field.type_id == 11 and field.has_presence
            )
            account_u64 = (
                (_handle, capacity) in ((0x808019C6, 2), (0x808047C9, 128))
                and child_field_count == 2 and child_stride_a == child_stride_b == 8
                and field.type_id == 6 and field.bit_width == 64 and field.has_presence
            )
            # Native optional-u31 arrays use one four-byte element descriptor.
            # 808047ac (actor sensed +1c.+00) has four entries, not one scalar.
            # Capacity*stride was checked above; do not key this layout by tag.
            optional_u31_array = (
                capacity > 1 and child_field_count == 1
                and child_stride_a == child_stride_b == 4
                and field.type_id == 5 and field.bit_width == 31 and field.has_presence
            )
            if not (roster_s16 or sensor_state_array or selected_scalar_array or selected_state_array or activity_stat_array or account_u64 or optional_u31_array):
                return None
        return ArrayWrapper(
            capacity=capacity,
            child_handle=None,
            child_stride=child_stride_a,
            child_field_count=0,
            scalar_field=field,
        )

    try:
        _label, child_root = client.schema_root_for_handle(field.nested_handle)
        child_layout = schema_root_layout(client, child_root)
        actual_field_count, _handle, actual_stride, _bit_span, actual_extra = read_schema_header(
            client,
            child_root,
            child_layout,
        )
    except Exception:
        return None
    if child_stride_a != actual_stride:
        return None
    # Complex generated array wrappers do not duplicate the child stride and
    # field count in +0x18/+0x1c.  Membership's 20x0x250 wrapper, for example,
    # records 0x248 and the child's schema-extra value 0x19 there.  Keep the
    # stronger capacity*stride and resolved-child-stride checks above, then
    # accept either the simple-wrapper metadata or this complex form.
    if not (0 < child_stride_b <= actual_stride):
        return None
    if child_field_count not in (0, actual_field_count, actual_extra) and not (
        field.nested_handle == 0x80802762 and capacity == 32
        and field.has_presence and child_field_count == 1
    ):
        return None
    return ArrayWrapper(
        capacity=capacity,
        child_handle=field.nested_handle,
        child_stride=actual_stride,
        child_field_count=actual_field_count,
    )


def read_scalar_array_element(reader: BitReader, field: Field) -> tuple[bool, int | None]:
    if field.has_presence and reader.read_bit() == 0:
        return False, None
    if field.type_id == 2:
        return True, reader.read_bit()
    if field.type_id == 11:
        return True, reader.read_uint(field.aux1 if 0 < field.aux1 < 32 else 32)
    if field.type_id == 23:
        _selector_present, selected_handle = read_optional_schema_handle(reader)
        return True, selected_handle
    if field.type_id == 35 and field.bit_width == 0:
        return True, reader.read_uint(64)
    if field.bit_width > 0:
        return True, reader.read_uint(field.bit_width)
    raise ValueError(f"unsupported scalar-array type {field.type_id} with width {field.bit_width}")


def decode_array_entry(
    client: ElfImageClient,
    reader: BitReader,
    handle: int,
    *,
    path: str,
    seen: set[tuple[int, str]],
) -> tuple[bool, list[str]]:
    label, root = client.schema_root_for_handle(handle)
    layout = schema_root_layout(client, root)
    field_count, resolved_handle, stride, bit_span, extra = read_schema_header(client, root, layout)
    # An array element can itself be a fixed array. For example performance
    # arguments are up to four 808003a1 pairs, each containing two hashes.
    # Walking that child's single descriptor once consumes only half a pair.
    if array_wrapper_for_schema(client, root, layout, read_fields(client, root)) is not None:
        output = io.StringIO()
        with contextlib.redirect_stdout(output):
            decode_schema(
                client, reader, handle, depth=0, max_depth=8, path=path,
                seen=seen, decode_arrays=True, array_show_empty=False,
                array_entry_limit=0,
            )
        return True, output.getvalue().splitlines()
    lines = [
        (
            f"{path}: handle=0x{resolved_handle:08x} root=0x{root:08x} "
            f"{label} fields={field_count} stride=0x{stride:x} "
            f"bit_span=0x{bit_span:x} extra=0x{extra:x}"
        )
    ]
    key = (root, path)
    if key in seen:
        lines.append(f"{path}: <recursive schema path suppressed>")
        return False, lines
    seen.add(key)

    any_present = False
    last_scalar_value: int | None = None
    for field in read_fields(client, root):
        field_path = f"{path}.{field.index}"
        start_bit = reader.nbit
        present = True
        presence_bit = None
        try:
            if field.has_presence:
                presence_bit = reader.read_bit()
                present = presence_bit != 0
        except EOFError as exc:
            lines.append(f"{field_path}: EOF reading presence ({exc})")
            return any_present, lines
        if not present:
            continue

        any_present = True
        type_name = scalar_type_name(field.type_id)
        loc = f"off=0x{field.object_offset:x}"
        if field.bit_or_hash != field.object_offset:
            loc += f" ref=0x{field.bit_or_hash:08x}"
        else:
            loc += f" bit=0x{field.bit_or_hash:x}"
        presence_text = f" presence={presence_bit}" if field.has_presence else ""

        try:
            if field.type_id == 1:
                lines.append(
                    f"{field_path}: nested handle=0x{field.nested_handle:08x} "
                    f"{loc} tag=0x{field.tag:x} bit=0x{start_bit:x}{presence_text}"
                )
                decode_schema(
                    client,
                    reader,
                    field.nested_handle,
                    depth=0,
                    max_depth=-1,
                    path=field_path,
                    seen=seen,
                    decode_arrays=True,
                    array_show_empty=False,
                    array_entry_limit=0,
                    array_count_override=(
                        last_scalar_value if field.aux0 == 0x01000000 else None
                    ),
                )
                last_scalar_value = None
            elif field.type_id == 23:
                selector_present, selected_handle = read_optional_schema_handle(reader)
                last_scalar_value = selected_handle
                lines.append(
                    f"{field_path}: optional-schema-handle value=0x{selected_handle:08x} "
                    f"selector_presence={selector_present} {loc} tag=0x{field.tag:x} "
                    f"bit=0x{start_bit:x}{presence_text}"
                )
            elif field.type_id == 41:
                selector_present, selected_handle = read_optional_schema_handle(reader)
                selected_value = None
                if selected_handle != 0xFFFFFFFF:
                    selected_value = decode_single_scalar_schema(client, reader, selected_handle)
                value_text = f" value={selected_value}" if selected_value is not None else ""
                last_scalar_value = selected_handle
                lines.append(
                    f"{field_path}: dynamic-schema handle=0x{selected_handle:08x} "
                    f"selector_presence={selector_present} {loc} tag=0x{field.tag:x} "
                    f"bit=0x{start_bit:x}{presence_text}{value_text}"
                )
                if selected_handle != 0xFFFFFFFF and selected_value is None:
                    decode_schema(
                        client,
                        reader,
                        selected_handle,
                        depth=0,
                        max_depth=-1,
                        path=f"{field_path}.value",
                        seen=seen,
                        decode_arrays=True,
                        array_show_empty=False,
                        array_entry_limit=0,
                    )
            elif field.type_id == 11:
                width = field.aux1 if 0 < field.aux1 < 32 else 32
                value = reader.read_uint(width)
                decoded = struct.unpack(">f", value.to_bytes(4, "big"))[0] if width == 32 else f"quantized-code:{value}"
                last_scalar_value = value
                lines.append(
                    f"{field_path}: real32 width={width} value=0x{value:08x} "
                    f"decoded={decoded} {loc} tag=0x{field.tag:x} "
                    f"bit=0x{start_bit:x}{presence_text}"
                )
            elif field.type_id == 2:
                value = reader.read_bit()
                last_scalar_value = value
                lines.append(
                    f"{field_path}: bool width=1 value={value} "
                    f"{loc} tag=0x{field.tag:x} bit=0x{start_bit:x}{presence_text}"
                )
            elif field.type_id == 13 and field.bit_width == 0 and field.aux0 == 0x80:
                raw = [reader.read_uint(32) for _ in range(3)]
                decoded = [struct.unpack(">f", v.to_bytes(4, "big"))[0] for v in raw]
                last_scalar_value = None
                lines.append(f"{field_path}: vector3 width=96 decoded={decoded} {loc} bit=0x{start_bit:x}{presence_text}")
            elif field.type_id == 35 and field.bit_width == 0:
                value = reader.read_uint(64)
                last_scalar_value = value
                lines.append(f"{field_path}: opaque64 width=64 value=0x{value:016x} {loc} bit=0x{start_bit:x}{presence_text}")
            elif field.bit_width == 0:
                lines.append(
                    f"{field_path}: {type_name} width=0 undecoded "
                    f"{loc} tag=0x{field.tag:x} bit=0x{start_bit:x}{presence_text} "
                    f"aux=0x{field.aux0:x}/0x{field.aux1:x}/0x{field.aux2:x}"
                )
            else:
                value = reader.read_uint(field.bit_width)
                last_scalar_value = value
                lines.append(
                    f"{field_path}: {type_name} width={field.bit_width} "
                    f"value=0x{value:x}{signed_bias_note(value, field)} "
                    f"{loc} tag=0x{field.tag:x} bit=0x{start_bit:x}{presence_text}"
                )
        except EOFError as exc:
            lines.append(f"{field_path}: EOF reading {type_name} ({exc})")
            return any_present, lines

    return any_present, lines


def decode_schema(
    client: ElfImageClient,
    reader: BitReader,
    handle: int,
    *,
    depth: int,
    max_depth: int,
    path: str,
    seen: set[tuple[int, str]],
    decode_arrays: bool,
    array_show_empty: bool,
    array_entry_limit: int,
    array_count_override: int | None = None,
) -> None:
    label, root = client.schema_root_for_handle(handle)
    layout = schema_root_layout(client, root)
    field_count, resolved_handle, stride, bit_span, extra = read_schema_header(client, root, layout)
    indent = "  " * depth
    visible = depth <= max_depth
    if visible:
        print(
            f"{indent}{path}: handle=0x{resolved_handle:08x} root=0x{root:08x} "
            f"{label} fields={field_count} stride=0x{stride:x} "
            f"bit_span=0x{bit_span:x} extra=0x{extra:x} start_bit=0x{reader.nbit:x}"
        )
    key = (root, path)
    if key in seen:
        if visible:
            print(f"{indent}  <recursive schema path suppressed>")
        return
    seen.add(key)

    fields = read_fields(client, root)
    wrapper = array_wrapper_for_schema(client, root, layout, fields) if decode_arrays else None
    if wrapper is not None:
        entry_count = wrapper.capacity
        if array_count_override is not None:
            entry_count = max(0, min(wrapper.capacity, array_count_override))
        if visible:
            child_label = (
                f"scalar={scalar_type_name(wrapper.scalar_field.type_id)}"
                if wrapper.scalar_field is not None
                else f"child=0x{wrapper.child_handle:08x}"
            )
            print(
                f"{indent}  {path}: array-wrapper capacity={wrapper.capacity} "
                f"{child_label} child_stride=0x{wrapper.child_stride:x} "
                f"child_fields={wrapper.child_field_count} count={entry_count} "
                f"start_bit=0x{reader.nbit:x}"
            )
        if wrapper.scalar_field is not None:
            if wrapper.scalar_field.type_id == 34:
                for index in range(entry_count):
                    if wrapper.scalar_field.has_presence and not reader.read_bit():
                        continue
                    present, selected_handle = read_optional_schema_handle(reader)
                    if visible:
                        print(f"{indent}  {path}[{index}]: dynamic-schema handle=0x{selected_handle:08x} selector_presence={present}")
                    if present:
                        decode_schema(client, reader, selected_handle, depth=depth + 1,
                                      max_depth=max_depth, path=f"{path}[{index}].value",
                                      seen=seen, decode_arrays=decode_arrays,
                                      array_show_empty=array_show_empty,
                                      array_entry_limit=array_entry_limit)
                return
            values: list[str] = []
            raw_values: list[int] = []
            for index in range(entry_count):
                element_bit = reader.nbit
                present, value = read_scalar_array_element(reader, wrapper.scalar_field)
                if present:
                    assert value is not None
                    raw_values.append(value)
                    values.append(f"{index}:0x{value:x}@0x{element_bit:x}")
                elif array_show_empty:
                    values.append(f"{index}:absent@0x{element_bit:x}")
            if visible:
                if array_entry_limit > 0 and len(values) > array_entry_limit:
                    shown = values[:array_entry_limit]
                    shown.append(f"... {len(values) - array_entry_limit} more")
                else:
                    shown = values
                semantic = ""
                if len(raw_values) == entry_count:
                    semantic = scalar_array_semantic_summary(raw_values, wrapper.scalar_field)
                print(f"{indent}  {path}: values=" + ", ".join(shown) + semantic)
            return

        assert wrapper.child_handle is not None
        printed = 0
        for index in range(entry_count):
            entry_start = reader.nbit
            entry_seen = set(seen)
            any_present, lines = decode_array_entry(
                client,
                reader,
                wrapper.child_handle,
                path=f"{path}[{index}]",
                seen=entry_seen,
            )
            should_print = visible and (array_show_empty or any_present)
            if should_print and (array_entry_limit <= 0 or printed < array_entry_limit):
                print(f"{indent}  {path}[{index}]: bit=0x{entry_start:x}..0x{reader.nbit:x}")
                if any_present:
                    for line in lines[1:]:
                        print(f"{indent}    {line}")
                else:
                    print(f"{indent}    <empty>")
                printed += 1
        if visible and array_entry_limit > 0 and printed >= array_entry_limit:
            print(f"{indent}  <array output limited to {array_entry_limit} entries>")
        return

    last_scalar_value: int | None = None
    for field in fields:
        field_path = f"{path}.{field.index}"
        present = True
        presence_bit = None
        start_bit = reader.nbit
        try:
            if field.has_presence:
                presence_bit = reader.read_bit()
                present = presence_bit != 0
        except EOFError as exc:
            if visible:
                print(f"{indent}  {field_path}: EOF reading presence ({exc})")
            return

        presence_text = ""
        if field.has_presence:
            presence_text = f" presence={presence_bit}"
        if not present:
            if visible:
                print(
                    f"{indent}  {field_path}: absent off=0x{field.object_offset:x} "
                    f"tag=0x{field.tag:x} bit=0x{start_bit:x}{presence_text}"
                )
            continue

        type_name = scalar_type_name(field.type_id)
        loc = f"off=0x{field.object_offset:x}"
        if field.bit_or_hash != field.object_offset:
            loc += f" ref=0x{field.bit_or_hash:08x}"
        else:
            loc += f" bit=0x{field.bit_or_hash:x}"

        try:
            if field.type_id == 1:
                if visible:
                    print(
                        f"{indent}  {field_path}: nested handle=0x{field.nested_handle:08x} "
                        f"{loc} tag=0x{field.tag:x} bit=0x{start_bit:x}{presence_text}"
                    )
                decode_schema(
                    client,
                    reader,
                    field.nested_handle,
                    depth=depth + 1,
                    max_depth=max_depth,
                    path=field_path,
                    seen=seen,
                    decode_arrays=decode_arrays,
                    array_show_empty=array_show_empty,
                    array_entry_limit=array_entry_limit,
                    array_count_override=(
                        last_scalar_value if field.aux0 == 0x01000000 else None
                    ),
                )
                last_scalar_value = None
            elif field.type_id == 2:
                value = reader.read_bit()
                last_scalar_value = value
                if visible:
                    print(
                        f"{indent}  {field_path}: bool width=1 value={value} "
                        f"{loc} tag=0x{field.tag:x} bit=0x{start_bit:x}{presence_text}"
                    )
            elif field.type_id == 23:
                selector_present, selected_handle = read_optional_schema_handle(reader)
                last_scalar_value = selected_handle
                if visible:
                    print(
                        f"{indent}  {field_path}: optional-schema-handle "
                        f"value=0x{selected_handle:08x} selector_presence={selector_present} "
                        f"{loc} tag=0x{field.tag:x} bit=0x{start_bit:x}{presence_text}"
                    )
            elif field.type_id == 41:
                selector_present, selected_handle = read_optional_schema_handle(reader)
                selected_value = None
                if selected_handle != 0xFFFFFFFF:
                    selected_value = decode_single_scalar_schema(client, reader, selected_handle)
                value_text = f" value={selected_value}" if selected_value is not None else ""
                last_scalar_value = selected_handle
                if visible:
                    print(
                        f"{indent}  {field_path}: dynamic-schema handle=0x{selected_handle:08x} "
                        f"selector_presence={selector_present} {loc} tag=0x{field.tag:x} "
                        f"bit=0x{start_bit:x}{presence_text}{value_text}"
                    )
                if selected_handle != 0xFFFFFFFF and selected_value is None:
                    decode_schema(
                        client,
                        reader,
                        selected_handle,
                        depth=depth + 1,
                        max_depth=max_depth,
                        path=f"{field_path}.value",
                        seen=seen,
                        decode_arrays=decode_arrays,
                        array_show_empty=array_show_empty,
                        array_entry_limit=array_entry_limit,
                    )
            elif field.type_id == 11:
                width = field.aux1 if 0 < field.aux1 < 32 else 32
                value = reader.read_uint(width)
                decoded = struct.unpack(">f", value.to_bytes(4, "big"))[0] if width == 32 else f"quantized-code:{value}"
                last_scalar_value = value
                if visible:
                    print(
                        f"{indent}  {field_path}: real32 width={width} "
                        f"value=0x{value:08x} decoded={decoded} "
                        f"{loc} tag=0x{field.tag:x} bit=0x{start_bit:x}{presence_text}"
                    )
            elif field.type_id == 13 and field.bit_width == 0 and field.aux0 == 0x80:
                raw = [reader.read_uint(32) for _ in range(3)]
                decoded = [struct.unpack(">f", v.to_bytes(4, "big"))[0] for v in raw]
                last_scalar_value = None
                if visible:
                    print(f"{indent}  {field_path}: vector3 width=96 decoded={decoded} {loc} bit=0x{start_bit:x}{presence_text}")
            elif field.type_id == 35 and field.bit_width == 0:
                value = reader.read_uint(64)
                last_scalar_value = value
                if visible:
                    print(f"{indent}  {field_path}: opaque64 width=64 value=0x{value:016x} {loc} bit=0x{start_bit:x}{presence_text}")
            elif field.bit_width == 0:
                if visible:
                    print(
                        f"{indent}  {field_path}: {type_name} width=0 undecoded "
                        f"{loc} tag=0x{field.tag:x} bit=0x{start_bit:x}{presence_text} "
                        f"aux=0x{field.aux0:x}/0x{field.aux1:x}/0x{field.aux2:x}"
                    )
            else:
                value = reader.read_uint(field.bit_width)
                last_scalar_value = value
                if visible:
                    print(
                        f"{indent}  {field_path}: {type_name} width={field.bit_width} "
                        f"value=0x{value:x}{signed_bias_note(value, field)} "
                        f"{loc} tag=0x{field.tag:x} bit=0x{start_bit:x}{presence_text}"
                    )
        except EOFError as exc:
            if visible:
                print(f"{indent}  {field_path}: EOF reading {type_name} ({exc})")
            return


def parse_payload_hex(text: str) -> bytes:
    cleaned = "".join(ch for ch in text if ch not in " \n\r\t:_-")
    if len(cleaned) % 2:
        raise ValueError("hex payload has odd length")
    return bytes.fromhex(cleaned)


def body_preview(body: bytes, *, full: bool) -> str:
    hex_body = body.hex()
    if full or len(hex_body) <= 128:
        return hex_body
    return f"{hex_body[:128]}...{hex_body[-32:]}({len(body)} bytes)"


def scalar_array_semantic_summary(values: list[int], field: Field) -> str:
    if not values or field.aux0 not in (0x80, 0x8000, 0x80000000):
        return ""
    decoded = [value - field.aux0 for value in values]
    runs = ",".join(
        f"{value}x{sum(1 for _ in run)}" for value, run in groupby(decoded)
    )
    text = ""
    if field.aux0 == 0x80 and all(0 <= value <= 0x7F for value in decoded):
        decoded_bytes = bytes(decoded)
        prefix = decoded_bytes.split(b"\0", 1)[0]
        if prefix and all(0x20 <= value < 0x7F for value in prefix):
            text = f" decoded_text={prefix.decode('ascii')!r}"
    return f" decoded_runs={runs}{text}"


def iter_capture_payloads(
    path: Path,
    contexts: set[int] | None,
    child_tokens: set[int] | None,
    child_keys: set[int] | None,
) -> Iterable[tuple[int, int, int, str, bytes]]:
    with path.open("r", encoding="utf-8") as fh:
        for line in fh:
            if not line.strip():
                continue
            doc = json.loads(line)
            if doc.get("kind") != "bap_frame":
                continue
            if int(doc.get("id", -1)) != 0x7B:
                continue
            context = int(doc.get("context", -1))
            if contexts is not None and context not in contexts:
                continue
            payload_hex = doc.get("payload_hex")
            if not isinstance(payload_hex, str):
                continue
            parents = parse_bap7b_payload(doc, bytes.fromhex(payload_hex))
            for parent in parents:
                for child in parent.children:
                    if child_tokens is not None and child.token not in child_tokens:
                        continue
                    if child_keys is not None and child.key not in child_keys:
                        continue
                    yield (
                        context,
                        parent.parent_type,
                        parent.sequence,
                        f"0x{child.token:08x}/0x{child.key:016x}",
                        child.payload,
                    )


def iter_selected_account_payloads(
    path: Path,
    contexts: set[int] | None,
    selected_account_kind: int,
) -> Iterable[tuple[str, bytes]]:
    # Import lazily so the original 0x7b-only path keeps its small dependency
    # surface and existing command lines behave exactly as before.
    from diff_bap_capture import load_frames, selected_account_envelope

    for frame in load_frames(path):
        if contexts is not None and frame.context not in contexts:
            continue
        envelope = selected_account_envelope(frame)
        if envelope is None or envelope.kind != selected_account_kind:
            continue
        yield (
            (
                f"conn={frame.conn_index} dir={frame.direction} frame={frame.frame_index} "
                f"order={frame.frame_order} ctx={frame.context} "
                f"selected_account_kind=0x{envelope.kind:02x} "
                f"declared=0x{envelope.declared_len:x}"
            ),
            envelope.body,
        )


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--elf-image", required=True, help="descriptor source for the historical wire schema baseline")
    parser.add_argument("--elf-address-delta", type=parse_int, default=0x10000)
    schema = parser.add_mutually_exclusive_group(required=True)
    schema.add_argument("--handle", type=parse_int)
    schema.add_argument("--token", type=parse_int, help="resolve the resource token through its static v1.24 descriptor")
    parser.add_argument(
        "--start-bit",
        type=parse_int,
        default=0,
        help="start decoding at this MSB-first bit offset within each child body",
    )
    parser.add_argument("--payload-hex")
    parser.add_argument("--jsonl", type=Path)
    parser.add_argument("--context", action="append", type=parse_int)
    parser.add_argument("--child-token", action="append", type=parse_int)
    parser.add_argument("--child-key", action="append", type=parse_int)
    parser.add_argument(
        "--selected-account-kind",
        type=parse_int,
        help="decode matching 0x08/0x09 selected-account bodies instead of 0x7b children",
    )
    parser.add_argument(
        "--unique-payloads",
        action="store_true",
        help="decode only the first occurrence of each distinct payload body",
    )
    parser.add_argument(
        "--body-length",
        action="append",
        type=parse_int,
        help="decode only bodies of this byte length; may be repeated",
    )
    parser.add_argument(
        "--max-payloads",
        type=int,
        default=0,
        help="maximum matching payloads to decode; 0 decodes all",
    )
    parser.add_argument("--max-depth", type=int, default=3)
    parser.add_argument("--full-body", action="store_true", help="print full child-body hex in labels")
    parser.add_argument(
        "--no-decode-arrays",
        action="store_true",
        help="disable inline array-wrapper decoding and use the older fixed-field walk",
    )
    parser.add_argument(
        "--array-show-empty",
        action="store_true",
        help="print empty array slots; by default only slots with present fields are shown",
    )
    parser.add_argument(
        "--array-entry-limit",
        type=int,
        default=0,
        help="maximum number of array slots to print per wrapper; decoding still consumes all slots",
    )
    args = parser.parse_args()

    if not args.payload_hex and not args.jsonl:
        parser.error("pass --payload-hex or --jsonl")

    client = ElfImageClient(Path(args.elf_image), args.elf_address_delta)
    if args.token is not None:
        args.handle, root = client.schema_handle_for_token(args.token)
        print(f"token=0x{args.token:08x} handle=0x{args.handle:08x} root=0x{root:08x}")
    payloads: list[tuple[str, bytes]] = []
    if args.payload_hex:
        payloads.append(("payload", parse_payload_hex(args.payload_hex)))
    if args.jsonl:
        contexts = set(args.context) if args.context else None
        if args.selected_account_kind is not None:
            payloads.extend(
                iter_selected_account_payloads(
                    args.jsonl,
                    contexts,
                    args.selected_account_kind,
                )
            )
        else:
            child_tokens = set(args.child_token) if args.child_token else None
            child_keys = set(args.child_key) if args.child_key else None
            for context, parent_type, sequence, child, body in iter_capture_payloads(
                args.jsonl, contexts, child_tokens, child_keys
            ):
                payloads.append(
                    (
                        f"ctx={context} parent_type={parent_type} "
                        f"seq=0x{sequence:x} child={child}",
                        body,
                    )
                )

    if args.unique_payloads:
        seen_payloads: set[bytes] = set()
        unique_payloads: list[tuple[str, bytes]] = []
        for label, body in payloads:
            if body in seen_payloads:
                continue
            seen_payloads.add(body)
            unique_payloads.append((label, body))
        payloads = unique_payloads
    if args.body_length:
        body_lengths = set(args.body_length)
        payloads = [(label, body) for label, body in payloads if len(body) in body_lengths]
    if args.max_payloads > 0:
        payloads = payloads[: args.max_payloads]

    for label, body in payloads:
        print(f"\n== {label} len=0x{len(body):x} body={body_preview(body, full=args.full_body)} ==")
        reader = BitReader(body)
        if args.start_bit < 0 or args.start_bit > len(body) * 8:
            parser.error(f"--start-bit {args.start_bit:#x} exceeds body size {len(body) * 8:#x} bits")
        reader.nbit = args.start_bit
        decode_schema(
            client,
            reader,
            logical32(args.handle),
            depth=0,
            max_depth=args.max_depth,
            path="root",
            seen=set(),
            decode_arrays=not args.no_decode_arrays,
            array_show_empty=args.array_show_empty,
            array_entry_limit=args.array_entry_limit,
        )
        print(f"end_bit=0x{reader.nbit:x} remaining_bits=0x{reader.remaining():x}")


if __name__ == "__main__":
    main()
