#!/usr/bin/env python3
"""Decode BAP 0x7b child schema bitstreams with static ELF schema metadata."""

from __future__ import annotations

import argparse
import json
from dataclasses import dataclass
from pathlib import Path
from typing import Iterable

from analyze_bap7b_capture import parse_bap7b_payload
from resolve_bap7b_descriptors import (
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
        11: "opaque11",
        23: "optional-schema-handle",
        24: "dispatched-scalar",
        41: "dynamic-schema",
    }.get(type_id, f"type{type_id}")


def read_optional_schema_handle(reader: BitReader) -> tuple[int, int]:
    present = reader.read_bit()
    if not present:
        return present, 0xFFFFFFFF
    return present, reader.read_uint(32)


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
                    object_offset=client.read("read32", entry + 0x1C),
                    bit_or_hash=client.read("read32", entry + 0x20),
                    tag=client.read("read32", entry + 0x24),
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
    if bias in (0x80, 0x8000, 0x80000000):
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
    if child_stride_a == 0 or child_stride_a != child_stride_b:
        return None
    if capacity * child_stride_a != stride:
        return None

    if field.type_id != 1:
        if child_field_count != 0 or field.has_presence:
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
        actual_field_count, _handle, actual_stride, _bit_span, _extra = read_schema_header(
            client,
            child_root,
            child_layout,
        )
    except Exception:
        return None
    if child_stride_a != actual_stride:
        return None
    if child_field_count not in (0, actual_field_count):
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
    if field.type_id == 23:
        _selector_present, selected_handle = read_optional_schema_handle(reader)
        return True, selected_handle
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
                )
            elif field.type_id == 2:
                value = reader.read_bit()
                lines.append(
                    f"{field_path}: bool width=1 value={value} "
                    f"{loc} tag=0x{field.tag:x} bit=0x{start_bit:x}{presence_text}"
                )
            elif field.type_id == 23:
                selector_present, selected_handle = read_optional_schema_handle(reader)
                lines.append(
                    f"{field_path}: optional-schema-handle value=0x{selected_handle:08x} "
                    f"selector_presence={selector_present} {loc} tag=0x{field.tag:x} "
                    f"bit=0x{start_bit:x}{presence_text}"
                )
            elif field.type_id == 41:
                selector_present, selected_handle = read_optional_schema_handle(reader)
                lines.append(
                    f"{field_path}: dynamic-schema handle=0x{selected_handle:08x} "
                    f"selector_presence={selector_present} {loc} tag=0x{field.tag:x} "
                    f"bit=0x{start_bit:x}{presence_text}"
                )
                if selected_handle != 0xFFFFFFFF:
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
            elif field.bit_width == 0:
                lines.append(
                    f"{field_path}: {type_name} width=0 undecoded "
                    f"{loc} tag=0x{field.tag:x} bit=0x{start_bit:x}{presence_text} "
                    f"aux=0x{field.aux0:x}/0x{field.aux1:x}/0x{field.aux2:x}"
                )
            else:
                value = reader.read_uint(field.bit_width)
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
        if visible:
            child_label = (
                f"scalar={scalar_type_name(wrapper.scalar_field.type_id)}"
                if wrapper.scalar_field is not None
                else f"child=0x{wrapper.child_handle:08x}"
            )
            print(
                f"{indent}  {path}: array-wrapper capacity={wrapper.capacity} "
                f"{child_label} child_stride=0x{wrapper.child_stride:x} "
                f"child_fields={wrapper.child_field_count} start_bit=0x{reader.nbit:x}"
            )
        if wrapper.scalar_field is not None:
            values: list[str] = []
            for index in range(wrapper.capacity):
                element_bit = reader.nbit
                present, value = read_scalar_array_element(reader, wrapper.scalar_field)
                if present:
                    values.append(f"{index}:0x{value:x}@0x{element_bit:x}")
                elif array_show_empty:
                    values.append(f"{index}:absent@0x{element_bit:x}")
            if visible:
                if array_entry_limit > 0 and len(values) > array_entry_limit:
                    shown = values[:array_entry_limit]
                    shown.append(f"... {len(values) - array_entry_limit} more")
                else:
                    shown = values
                print(f"{indent}  {path}: values=" + ", ".join(shown))
            return

        assert wrapper.child_handle is not None
        printed = 0
        for index in range(wrapper.capacity):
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
                )
            elif field.type_id == 2:
                value = reader.read_bit()
                if visible:
                    print(
                        f"{indent}  {field_path}: bool width=1 value={value} "
                        f"{loc} tag=0x{field.tag:x} bit=0x{start_bit:x}{presence_text}"
                    )
            elif field.type_id == 23:
                selector_present, selected_handle = read_optional_schema_handle(reader)
                if visible:
                    print(
                        f"{indent}  {field_path}: optional-schema-handle "
                        f"value=0x{selected_handle:08x} selector_presence={selector_present} "
                        f"{loc} tag=0x{field.tag:x} bit=0x{start_bit:x}{presence_text}"
                    )
            elif field.type_id == 41:
                selector_present, selected_handle = read_optional_schema_handle(reader)
                if visible:
                    print(
                        f"{indent}  {field_path}: dynamic-schema handle=0x{selected_handle:08x} "
                        f"selector_presence={selector_present} {loc} tag=0x{field.tag:x} "
                        f"bit=0x{start_bit:x}{presence_text}"
                    )
                if selected_handle != 0xFFFFFFFF:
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
            elif field.bit_width == 0:
                if visible:
                    print(
                        f"{indent}  {field_path}: {type_name} width=0 undecoded "
                        f"{loc} tag=0x{field.tag:x} bit=0x{start_bit:x}{presence_text} "
                        f"aux=0x{field.aux0:x}/0x{field.aux1:x}/0x{field.aux2:x}"
                    )
            else:
                value = reader.read_uint(field.bit_width)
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


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--elf-image", default=".d1/ps3-capture/EBOOT.1.24.elf")
    parser.add_argument("--elf-address-delta", type=parse_int, default=0x10000)
    parser.add_argument("--handle", type=parse_int, required=True)
    parser.add_argument("--payload-hex")
    parser.add_argument("--jsonl", type=Path)
    parser.add_argument("--context", action="append", type=parse_int)
    parser.add_argument("--child-token", action="append", type=parse_int)
    parser.add_argument("--child-key", action="append", type=parse_int)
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
    payloads: list[tuple[str, bytes]] = []
    if args.payload_hex:
        payloads.append(("payload", parse_payload_hex(args.payload_hex)))
    if args.jsonl:
        contexts = set(args.context) if args.context else None
        child_tokens = set(args.child_token) if args.child_token else None
        child_keys = set(args.child_key) if args.child_key else None
        for context, parent_type, sequence, child, body in iter_capture_payloads(args.jsonl, contexts, child_tokens, child_keys):
            payloads.append(
                (
                    f"ctx={context} parent_type={parent_type} seq=0x{sequence:x} child={child}",
                    body,
                )
            )

    for label, body in payloads:
        print(f"\n== {label} len=0x{len(body):x} body={body_preview(body, full=args.full_body)} ==")
        reader = BitReader(body)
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
