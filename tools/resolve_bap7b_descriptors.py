#!/usr/bin/env python3
"""Resolve and inspect live BAP 0x7b parent/child descriptors through PINE."""

from __future__ import annotations

import argparse
from pathlib import Path
import sys


TOOLS_DIR = Path(__file__).resolve().parent
sys.path.insert(0, str(TOOLS_DIR))

from rpcs3ctl import DEFAULT_IPC_PORT, PineClient  # noqa: E402


BAP_TABLE_PTR = 0x019068C4
SCHEMA_REGISTRY_PTR = 0x0175C1F0
DEFAULT_RAW_SIZE = 0x80
DEFAULT_FIELD_SIZE = 0x100
SCHEMA_ROOT_OFFSET = 0x60
SCHEMA_LAYOUT_LEGACY = "legacy"
SCHEMA_LAYOUT_INLINE124 = "inline124"
SCHEMA_FIELD_ENTRY_OFFSET = 0x14
SCHEMA_FIELD_ENTRY_SIZE = 0x28
INLINE_SCHEMA_FIELD_ENTRY_OFFSET = 0x20
INLINE_SCHEMA_FIELD_ENTRY_SIZE = 0x28
SCHEMA_ROOT_CANDIDATE_OFFSETS = (0x60, 0x68, 0x00, 0x10, 0x20, 0x30, 0x40, 0x50, 0x70, 0x80, 0x90, 0xA0, 0xC0)
SCHEMA_ROOT_SCAN_SIZE = 0x200
MAX_SCHEMA_FIELDS = 2048
MAX_SCHEMA_STRIDE = 0x20000
MAX_SCHEMA_BIT_SPAN = 0x40000
MAX_FIELD_SAMPLE = 16
KNOWN_SCHEMA_FIELD_TYPES = {1, 2, 3, 4, 5, 6, 7, 9, 11, 0x18, 0x21}
MAX_INLINE_SCHEMA_FIELD_TYPE = 0x3F


def logical32(value: int) -> int:
    return value & 0xFFFFFFFF


def signed32(value: int) -> int:
    value &= 0xFFFFFFFF
    if value & 0x80000000:
        return value - 0x100000000
    return value


def rotl32(value: int, bits: int) -> int:
    value &= 0xFFFFFFFF
    return ((value << bits) | (value >> (32 - bits))) & 0xFFFFFFFF


def ppc_mask(mb: int, me: int) -> int:
    bit_numbers = range(mb, me + 1) if mb <= me else list(range(mb, 32)) + list(range(0, me + 1))
    mask = 0
    for bit in bit_numbers:
        mask |= 1 << (31 - bit)
    return mask


def schema_bucket_index(handle: int) -> int:
    shifted = logical32(signed32(handle) >> 13)
    selector = (rotl32(shifted, 14) & ppc_mask(18, 31)) | 0x3FF
    return shifted & selector


def resolve_schema_token(client: PineClient, handle: int) -> tuple[int, int, int, int]:
    if handle == 0 or handle == 0xFFFFFFFF:
        return 0, 0, 0, 0
    registry_owner = client.read("read32", SCHEMA_REGISTRY_PTR)
    registry = client.read("read32", registry_owner)
    bucket_index = schema_bucket_index(handle)
    bucket = logical32(registry + bucket_index * 0x40)
    base = client.read("read32", bucket + 0x10)
    stride = client.read("read32", bucket + 0x30)
    mask = client.read("read32", bucket + 0x34)
    schema = logical32(base + (handle & 0x1FFF) * stride)
    resolved = logical32(schema - (client.read("read32", schema + 0x08) & mask))
    token = client.read("read32", resolved + 0x04)
    return bucket_index, bucket, resolved, token


def parse_u32(text: str) -> int:
    return int(text, 0) & 0xFFFFFFFF


def read_bytes(client: PineClient, address: int, size: int) -> bytes:
    return bytes(client.read("read8", address + offset) for offset in range(size))


def read32_or_none(client: PineClient, address: int) -> int | None:
    try:
        return client.read("read32", address)
    except Exception:  # noqa: BLE001 - diagnostic script
        return None


class ElfImageClient:
    """Small read-only memory facade for static D1 EBOOT schema inspection."""

    def __init__(self, path: Path, address_delta: int) -> None:
        self.path = path
        self.data = path.read_bytes()
        self.address_delta = address_delta

    def _offset(self, address: int, size: int) -> int:
        offset = logical32(address) - self.address_delta
        if offset < 0 or offset + size > len(self.data):
            raise ValueError(
                f"address 0x{address:08x} maps outside {self.path} "
                f"(offset 0x{offset:x}, size 0x{size:x})"
            )
        return offset

    def read(self, name: str, address: int) -> int:
        sizes = {
            "read8": 1,
            "read16": 2,
            "read32": 4,
            "read64": 8,
        }
        if name not in sizes:
            raise ValueError(f"unsupported read op {name!r}")
        size = sizes[name]
        offset = self._offset(address, size)
        return int.from_bytes(self.data[offset : offset + size], "big")

    def schema_handle_for_token(self, token: int) -> tuple[int, int]:
        """Resolve the descriptor's embedded wire schema, not its shared base."""
        pattern = logical32(token).to_bytes(4, "big")
        candidates = set()
        start = 0
        while (offset := self.data.find(pattern, start)) >= 0:
            start = offset + 1
            if offset % 4:
                continue
            # v1.24 token descriptor: token at+4, embedded codec at+0x40.
            root = offset + self.address_delta - 4 + 0x40
            try:
                handle = self.read("read32", root)
                valid, _ = validate_schema_root(self, root, expected_handle=handle)
                if valid and schema_root_layout(self, root) == SCHEMA_LAYOUT_INLINE124:
                    candidates.add((handle, root))
            except (ValueError, OverflowError):
                continue
        if len(candidates) != 1:
            raise ValueError(f"token0x{token:08x}: expected one valid embedded schema, found {sorted(candidates)}")
        return candidates.pop()

    def schema_root_candidates_for_handle(self, handle: int) -> list[tuple[str, int]]:
        pattern = logical32(handle).to_bytes(4, "big")
        candidates: list[tuple[str, int]] = []
        seen: set[int] = set()
        start = 0
        while True:
            offset = self.data.find(pattern, start)
            if offset < 0:
                break
            word_address = logical32(offset + self.address_delta)
            for label, root in (
                (f"static-inline@0x{word_address:08x}", word_address),
                (f"static-legacy@0x{word_address:08x}", logical32(word_address - 0x04)),
            ):
                if root in seen:
                    continue
                seen.add(root)
                candidates.append((label, root))
            start = offset + 1
        return candidates

    def schema_root_for_handle(self, handle: int) -> tuple[str, int]:
        valid_roots: list[tuple[str, int]] = []
        rejected: list[tuple[str, int, str]] = []
        for label, root in self.schema_root_candidates_for_handle(handle):
            ok, reason = validate_schema_root(self, root, expected_handle=handle)
            if ok:
                valid_roots.append((label, root))
                continue
            rejected.append((label, root, reason))
        if valid_roots:
            return prefer_schema_roots(self, valid_roots)[0]
        if rejected:
            first = "; ".join(f"{label} 0x{root:08x}: {reason}" for label, root, reason in rejected[:4])
            raise ValueError(f"no plausible static schema root for handle 0x{handle:08x}; {first}")
        raise ValueError(f"handle 0x{handle:08x} not found in {self.path}")


def hexdump(data: bytes, address: int, indent: str = "  ") -> None:
    for offset in range(0, len(data), 16):
        chunk = data[offset : offset + 16]
        hex_bytes = " ".join(f"{value:02x}" for value in chunk)
        ascii_text = "".join(chr(value) if 32 <= value < 127 else "." for value in chunk)
        print(f"{indent}{address + offset:08x}: {hex_bytes:<47} {ascii_text}")


def dump_words(client: PineClient, label: str, address: int, size: int) -> None:
    print(f"{label}:")
    for offset in range(0, size, 4):
        value = read32_or_none(client, address + offset)
        if value is None:
            print(f"  +0x{offset:04x}: <unreadable>")
            return
        print(f"  +0x{offset:04x}: 0x{value:08x}")


def read_legacy_schema_header(client: PineClient, root: int) -> tuple[int, int, int, int, int]:
    field_count = client.read("read32", root + 0x00)
    handle = client.read("read32", root + 0x04)
    stride = client.read("read32", root + 0x08)
    bit_span = client.read("read32", root + 0x0C)
    extra = client.read("read32", root + 0x10)
    return field_count, handle, stride, bit_span, extra


def read_inline124_schema_header(client: PineClient, root: int) -> tuple[int, int, int, int, int]:
    field_count = client.read("read32", root - 0x04)
    handle = client.read("read32", root + 0x00)
    stride = client.read("read32", root + 0x04)
    bit_span = client.read("read32", root + 0x08)
    tag_span = client.read("read32", root + 0x0C)
    return field_count, handle, stride, bit_span, tag_span


def read_schema_header(client: PineClient, root: int, layout: str | None = None) -> tuple[int, int, int, int, int]:
    if layout is None:
        layout = schema_root_layout(client, root)
    if layout == SCHEMA_LAYOUT_INLINE124:
        return read_inline124_schema_header(client, root)
    if layout == SCHEMA_LAYOUT_LEGACY:
        return read_legacy_schema_header(client, root)
    raise ValueError(f"unsupported schema layout {layout!r}")


def validate_legacy_schema_root(client: PineClient, root: int, expected_handle: int | None = None) -> tuple[bool, str]:
    try:
        field_count, handle, stride, bit_span, _ = read_legacy_schema_header(client, root)
    except Exception as exc:  # noqa: BLE001 - diagnostic script
        return False, f"header unreadable: {exc}"

    if expected_handle is not None and handle != expected_handle:
        return False, f"handle 0x{handle:08x} != expected 0x{expected_handle:08x}"
    if field_count > MAX_SCHEMA_FIELDS:
        return False, f"field_count {field_count} exceeds max {MAX_SCHEMA_FIELDS}"
    if field_count and stride == 0:
        return False, "non-empty schema has zero stride"
    if stride > MAX_SCHEMA_STRIDE:
        return False, f"stride 0x{stride:x} exceeds max 0x{MAX_SCHEMA_STRIDE:x}"
    if bit_span > MAX_SCHEMA_BIT_SPAN:
        return False, f"bit_span 0x{bit_span:x} exceeds max 0x{MAX_SCHEMA_BIT_SPAN:x}"

    for index in range(min(field_count, MAX_FIELD_SAMPLE)):
        entry = root + SCHEMA_FIELD_ENTRY_OFFSET + index * SCHEMA_FIELD_ENTRY_SIZE
        try:
            object_offset = client.read("read32", entry + 0x00)
            type_word = client.read("read32", entry + 0x10)
            payload = client.read("read32", entry + 0x14)
            bits = client.read("read32", entry + 0x1C)
        except Exception as exc:  # noqa: BLE001 - diagnostic script
            return False, f"field {index} unreadable: {exc}"

        type_id = (type_word >> 24) & 0xFF
        if type_id not in KNOWN_SCHEMA_FIELD_TYPES:
            return False, f"field {index} has implausible type {type_id}"
        if stride and object_offset > stride:
            return False, f"field {index} object offset 0x{object_offset:x} exceeds stride 0x{stride:x}"
        if bits > MAX_SCHEMA_BIT_SPAN:
            return False, f"field {index} bit width/span 0x{bits:x} exceeds max 0x{MAX_SCHEMA_BIT_SPAN:x}"
        if type_id == 1 and (payload & 0xFFFF0000) != 0x80800000:
            return False, f"field {index} nested handle 0x{payload:08x} is implausible"

    return True, "ok"


def validate_inline124_schema_root(client: PineClient, root: int, expected_handle: int | None = None) -> tuple[bool, str]:
    try:
        prefix_base = client.read("read32", root - 0x0C)
        prefix_type = client.read("read32", root - 0x08)
        field_count, handle, stride, bit_span, tag_span = read_inline124_schema_header(client, root)
    except Exception as exc:  # noqa: BLE001 - diagnostic script
        return False, f"header unreadable: {exc}"

    if (prefix_base, prefix_type) != (0x80800050, 0x8080010A):
        return False, (
            "missing inline124 prefix "
            f"(0x{prefix_base:08x}, 0x{prefix_type:08x})"
        )
    if expected_handle is not None and handle != expected_handle:
        return False, f"handle 0x{handle:08x} != expected 0x{expected_handle:08x}"
    if field_count > MAX_SCHEMA_FIELDS:
        return False, f"field_count {field_count} exceeds max {MAX_SCHEMA_FIELDS}"
    if field_count and stride == 0:
        return False, "non-empty schema has zero stride"
    if stride > MAX_SCHEMA_STRIDE:
        return False, f"stride 0x{stride:x} exceeds max 0x{MAX_SCHEMA_STRIDE:x}"
    if bit_span > MAX_SCHEMA_BIT_SPAN:
        return False, f"bit_span 0x{bit_span:x} exceeds max 0x{MAX_SCHEMA_BIT_SPAN:x}"
    if tag_span > MAX_SCHEMA_BIT_SPAN:
        return False, f"tag_span 0x{tag_span:x} exceeds max 0x{MAX_SCHEMA_BIT_SPAN:x}"

    for index in range(min(field_count, MAX_FIELD_SAMPLE)):
        entry = root + INLINE_SCHEMA_FIELD_ENTRY_OFFSET + index * INLINE_SCHEMA_FIELD_ENTRY_SIZE
        try:
            control = client.read("read32", entry + 0x00)
            type_word = client.read("read32", entry + 0x04)
            payload = client.read("read32", entry + 0x08)
            bits = client.read("read32", entry + 0x10)
            object_offset = client.read("read32", entry - 0x0C)
            bit_or_hash = client.read("read32", entry - 0x08)
        except Exception as exc:  # noqa: BLE001 - diagnostic script
            return False, f"field {index} unreadable: {exc}"

        type_id = (type_word >> 24) & 0xFF
        if (control >> 24) != 0x3F:
            return False, f"field {index} has implausible control word 0x{control:08x}"
        if type_id > MAX_INLINE_SCHEMA_FIELD_TYPE:
            return False, f"field {index} has implausible type {type_id}"
        if stride and bit_or_hash == object_offset and object_offset > stride:
            return False, f"field {index} object offset 0x{object_offset:x} exceeds stride 0x{stride:x}"
        # Inline real32 metadata stores a floating-point upper bound here;
        # +0x14 selects quantized width (1..31), or full IEEE-754 (otherwise).
        # Native decoder: 1.24 DecodeSchemaReal32Body at 0x00e44a04.
        if bits > MAX_SCHEMA_BIT_SPAN and type_id != 11:
            return False, f"field {index} bit width/span 0x{bits:x} exceeds max 0x{MAX_SCHEMA_BIT_SPAN:x}"
        if type_id == 1 and (payload & 0xFFFF0000) != 0x80800000:
            return False, f"field {index} nested handle 0x{payload:08x} is implausible"

    return True, "ok"


def schema_root_layout(client: PineClient, root: int, expected_handle: int | None = None) -> str:
    legacy_ok, _ = validate_legacy_schema_root(client, root, expected_handle=expected_handle)
    if legacy_ok:
        return SCHEMA_LAYOUT_LEGACY
    inline_ok, _ = validate_inline124_schema_root(client, root, expected_handle=expected_handle)
    if inline_ok:
        return SCHEMA_LAYOUT_INLINE124
    raise ValueError(f"no supported schema layout at 0x{root:08x}")


def validate_schema_root(client: PineClient, root: int, expected_handle: int | None = None) -> tuple[bool, str]:
    legacy_ok, legacy_reason = validate_legacy_schema_root(client, root, expected_handle=expected_handle)
    if legacy_ok:
        return True, f"{SCHEMA_LAYOUT_LEGACY}: ok"
    inline_ok, inline_reason = validate_inline124_schema_root(client, root, expected_handle=expected_handle)
    if inline_ok:
        return True, f"{SCHEMA_LAYOUT_INLINE124}: ok"
    return False, f"{SCHEMA_LAYOUT_LEGACY}: {legacy_reason}; {SCHEMA_LAYOUT_INLINE124}: {inline_reason}"


def prefer_schema_roots(client: PineClient, roots: list[tuple[str, int]]) -> list[tuple[str, int]]:
    """Rank valid roots so non-empty schema bodies beat metadata stubs."""
    scored: list[tuple[bool, int, int, int, str, int]] = []
    for order, (label, root) in enumerate(roots):
        layout = schema_root_layout(client, root)
        field_count, _, _, _, _ = read_schema_header(client, root, layout)
        layout_rank = 0 if layout == SCHEMA_LAYOUT_INLINE124 else 1
        scored.append((field_count == 0, layout_rank, -field_count, order, label, root))
    scored.sort()
    return [(label, root) for _, _, _, _, label, root in scored]


def schema_root_candidates(client: PineClient, schema: int, handle: int, *, scan: bool = False) -> list[tuple[str, int]]:
    candidates: list[tuple[str, int]] = []
    seen: set[int] = set()

    def add(label: str, root: int) -> None:
        root = logical32(root)
        if root in seen:
            return
        seen.add(root)
        candidates.append((label, root))

    for offset in SCHEMA_ROOT_CANDIDATE_OFFSETS:
        add(f"schema+0x{offset:x}", schema + offset)

    if scan:
        for offset in range(0, SCHEMA_ROOT_SCAN_SIZE + 1, 4):
            root = logical32(schema + offset)
            if root in seen:
                continue
            legacy_handle = read32_or_none(client, root + 0x04)
            inline_handle = read32_or_none(client, root + 0x00)
            if legacy_handle == handle or inline_handle == handle:
                add(f"schema+0x{offset:x} handle-match", root)

    return candidates


def schema_root_for_handle(client: PineClient, handle: int, *, scan_root_candidates: bool = False) -> tuple[int, int, int, int, int]:
    if isinstance(client, ElfImageClient):
        _, root = client.schema_root_for_handle(handle)
        return 0, 0, root, 0, root

    bucket_index, bucket, schema, token = resolve_schema_token(client, handle)
    valid_roots: list[tuple[str, int]] = []
    for label, root in schema_root_candidates(client, schema, handle, scan=scan_root_candidates):
        ok, _ = validate_schema_root(client, root, expected_handle=handle)
        if ok:
            valid_roots.append((label, root))
    if valid_roots:
        _, root = prefer_schema_roots(client, valid_roots)[0]
        return bucket_index, bucket, schema, token, root
    default_root = logical32(schema + SCHEMA_ROOT_OFFSET)
    raise ValueError(f"no plausible schema root for handle 0x{handle:08x}; default root 0x{default_root:08x}")


def field_type_name(type_id: int) -> str:
    names = {
        1: "nested",
        2: "opaque",
        3: "u8-ish",
        4: "s16-ish",
        5: "u32-ish",
        6: "u64",
        7: "u8-ish",
        11: "opaque11",
        0x18: "opaque18",
        0x21: "opaque21",
    }
    return names.get(type_id, "unknown")


def scalar_text(type_id: int, bits: int, bias: int) -> str:
    parts = [f"type={type_id}/{field_type_name(type_id)}", f"bits={bits}"]
    if bias:
        parts.append(f"bias=0x{bias:08x}")
    else:
        parts.append("bias=0")
    return " ".join(parts)


def decode_schema_root(
    client: PineClient,
    root: int,
    *,
    label: str = "",
    depth: int = 0,
    max_depth: int = 2,
    seen: set[int] | None = None,
    scan_root_candidates: bool = False,
    print_field_limit: int = 0,
) -> None:
    if seen is None:
        seen = set()
    indent = "  " * depth
    ok, reason = validate_schema_root(client, root)
    if not ok:
        suffix = f" {label}" if label else ""
        print(f"{indent}root=0x{root:08x}{suffix}")
        print(f"{indent}  <invalid schema root: {reason}>")
        return
    layout = schema_root_layout(client, root)
    field_count, handle, stride, bit_span, extra = read_schema_header(client, root, layout)
    suffix = f" {label}" if label else ""
    print(
        f"{indent}root=0x{root:08x}{suffix} handle=0x{handle:08x} "
        f"layout={layout} fields={field_count} stride=0x{stride:x} "
        f"bit_span=0x{bit_span:x} extra=0x{extra:x}"
    )
    if root in seen:
        print(f"{indent}  <already decoded>")
        return
    seen.add(root)

    omitted = 0
    fields_to_print = field_count
    if print_field_limit > 0 and field_count > print_field_limit:
        fields_to_print = print_field_limit
        omitted = field_count - print_field_limit

    for index in range(fields_to_print):
        if layout == SCHEMA_LAYOUT_INLINE124:
            entry = root + INLINE_SCHEMA_FIELD_ENTRY_OFFSET + index * INLINE_SCHEMA_FIELD_ENTRY_SIZE
            control = client.read("read32", entry + 0x00)
            type_word = client.read("read32", entry + 0x04)
            type_id = (type_word >> 24) & 0xFF
            has_presence = (type_word & 0x00010000) != 0
            payload = client.read("read32", entry + 0x08)
            aux0 = client.read("read32", entry + 0x0C)
            bits = client.read("read32", entry + 0x10)
            aux1 = client.read("read32", entry + 0x14)
            aux2 = client.read("read32", entry + 0x18)
            object_offset = client.read("read32", entry - 0x0C)
            bit_or_hash = client.read("read32", entry - 0x08)
            tag = client.read("read32", entry - 0x04)
            location = f"off=0x{object_offset:04x}"
            if bit_or_hash != object_offset:
                location += f" ref=0x{bit_or_hash:08x}"
            else:
                location += f" bit=0x{bit_or_hash:x}"
            meta = (
                f"meta(tag=0x{tag:x}, control=0x{control:08x}, "
                f"typeword=0x{type_word:08x}, aux=0x{aux0:08x}/"
                f"0x{aux1:08x}/0x{aux2:08x})"
            )
            bias = aux1
        else:
            entry = root + SCHEMA_FIELD_ENTRY_OFFSET + index * SCHEMA_FIELD_ENTRY_SIZE
            object_offset = client.read("read32", entry + 0x00)
            bit_offset = client.read("read32", entry + 0x04)
            tag = client.read("read32", entry + 0x08)
            flags = client.read("read32", entry + 0x0C)
            type_word = client.read("read32", entry + 0x10)
            type_id = (type_word >> 24) & 0xFF
            has_presence = (type_word & 0x00010000) != 0
            payload = client.read("read32", entry + 0x14)
            bias = client.read("read32", entry + 0x18)
            bits = client.read("read32", entry + 0x1C)
            location = f"off=0x{object_offset:04x}"
            meta = (
                f"meta(bit=0x{bit_offset:x}, tag=0x{tag:x}, "
                f"flags=0x{flags:08x}, typeword=0x{type_word:08x})"
            )
        presence = "present" if has_presence else "no-presence"

        if type_id == 1:
            nested_handle = payload
            try:
                _, _, nested_schema, nested_token, nested_root = schema_root_for_handle(
                    client,
                    nested_handle,
                    scan_root_candidates=scan_root_candidates,
                )
                target = (
                    f"nested=0x{nested_handle:08x} schema=0x{nested_schema:08x} "
                    f"token=0x{nested_token:08x} root=0x{nested_root:08x}"
                )
            except Exception as exc:  # noqa: BLE001 - diagnostic script
                target = f"nested=0x{nested_handle:08x} resolve_error={exc}"
                nested_root = 0
            print(
                f"{indent}  field {index}: {location} "
                f"type=1/{field_type_name(type_id)} {presence} {target} {meta}"
            )
            if nested_root and depth < max_depth:
                decode_schema_root(
                    client,
                    nested_root,
                    label=f"from field {index}",
                    depth=depth + 2,
                    max_depth=max_depth,
                    seen=seen,
                    scan_root_candidates=scan_root_candidates,
                    print_field_limit=print_field_limit,
                )
            elif nested_root:
                print(f"{indent}    <max depth reached>")
        else:
            print(
                f"{indent}  field {index}: {location} "
                f"{scalar_text(type_id, bits, bias)} {presence} {meta}"
            )
    if omitted:
        print(f"{indent}  <{omitted} fields omitted; use --print-field-limit 0 to show all>")


def field_list_candidates(client: PineClient, root: int) -> list[tuple[str, int, int]]:
    rel = client.read("read32", root + 0x54)
    srel = signed32(rel)
    candidates = [
        ("absolute", rel),
        ("root+rel", logical32(root + srel)),
        ("root+0x54+rel", logical32(root + 0x54 + srel)),
    ]

    unique: list[tuple[str, int, int]] = []
    seen: set[int] = set()
    for label, address in candidates:
        if address in seen:
            continue
        seen.add(address)
        unique.append((label, address, rel))
    return unique


def dump_schema_root(client: PineClient, root: int, raw_size: int, field_size: int) -> None:
    print(f"schema_root=0x{root:08x}")
    ok, _ = validate_schema_root(client, root)
    layout = schema_root_layout(client, root) if ok else None
    if raw_size:
        dump_words(client, "root words", root, raw_size)
        print("root bytes:")
        hexdump(read_bytes(client, root, raw_size), root)

    if field_size:
        if layout == SCHEMA_LAYOUT_INLINE124:
            field_count, _, _, _, _ = read_schema_header(client, root, layout)
            total_size = field_count * INLINE_SCHEMA_FIELD_ENTRY_SIZE
            size = min(field_size, total_size) if total_size else field_size
            address = root + INLINE_SCHEMA_FIELD_ENTRY_OFFSET - 0x0C
            print(f"inline_field_entries: count={field_count} address=0x{address:08x}")
            hexdump(read_bytes(client, address, size), address)
            return
        for label, address, rel in field_list_candidates(client, root):
            print(f"field_list_candidate {label}: rel=0x{rel:08x} address=0x{address:08x}")
            try:
                hexdump(read_bytes(client, address, field_size), address)
            except Exception as exc:  # noqa: BLE001 - diagnostic script
                print(f"  <unreadable: {exc}>")


def dump_schema_handle(
    client: PineClient,
    handle: int,
    raw_size: int,
    field_size: int,
    max_depth: int,
    *,
    scan_root_candidates: bool = False,
    print_field_limit: int = 0,
) -> None:
    if isinstance(client, ElfImageClient):
        valid_roots: list[tuple[str, int]] = []
        invalid_roots: list[tuple[str, int, str]] = []
        for label, candidate_root in client.schema_root_candidates_for_handle(handle):
            ok, reason = validate_schema_root(client, candidate_root, expected_handle=handle)
            if ok:
                valid_roots.append((label, candidate_root))
            else:
                invalid_roots.append((label, candidate_root, reason))

        if not valid_roots:
            print(f"handle=0x{handle:08x} source={client.path} no plausible static schema root")
            for label, candidate_root, reason in invalid_roots[:8]:
                print(f"  {label} 0x{candidate_root:08x}: {reason}")
            return

        valid_roots = prefer_schema_roots(client, valid_roots)
        root_label, root = valid_roots[0]
        print(
            f"handle=0x{handle:08x} source={client.path} "
            f"root=0x{root:08x} ({root_label})"
        )
        if len(valid_roots) > 1:
            for label, candidate_root in valid_roots[1:]:
                print(f"alternate_valid_root {label}: 0x{candidate_root:08x}")
        decode_schema_root(
            client,
            root,
            label=f"handle 0x{handle:08x}",
            max_depth=max_depth,
            scan_root_candidates=scan_root_candidates,
            print_field_limit=print_field_limit,
        )
        dump_schema_root(client, root, raw_size, field_size)
        return

    bucket_index, bucket, schema, token = resolve_schema_token(client, handle)
    valid_roots: list[tuple[str, int]] = []
    invalid_roots: list[tuple[str, int, str]] = []
    for label, candidate_root in schema_root_candidates(client, schema, handle, scan=scan_root_candidates):
        ok, reason = validate_schema_root(client, candidate_root, expected_handle=handle)
        if ok:
            valid_roots.append((label, candidate_root))
        else:
            invalid_roots.append((label, candidate_root, reason))

    if valid_roots:
        valid_roots = prefer_schema_roots(client, valid_roots)
    root = valid_roots[0][1] if valid_roots else logical32(schema + SCHEMA_ROOT_OFFSET)
    root_label = valid_roots[0][0] if valid_roots else "unvalidated schema+0x60"
    print(
        f"handle=0x{handle:08x} bucket={bucket_index} bucket_addr=0x{bucket:08x} "
        f"schema=0x{schema:08x} token=0x{token:08x} root=0x{root:08x} ({root_label})"
    )
    if len(valid_roots) > 1:
        for label, candidate_root in valid_roots[1:]:
            print(f"alternate_valid_root {label}: 0x{candidate_root:08x}")
    if not valid_roots:
        print("no plausible schema root candidates; first rejected candidates:")
        for label, candidate_root, reason in invalid_roots[:8]:
            print(f"  {label} 0x{candidate_root:08x}: {reason}")
        return
    decode_schema_root(
        client,
        root,
        label=f"handle 0x{handle:08x}",
        max_depth=max_depth,
        scan_root_candidates=scan_root_candidates,
        print_field_limit=print_field_limit,
    )
    dump_schema_root(client, root, raw_size, field_size)


def resolve_schema_token_text(client: PineClient, handle: int) -> str:
    if handle == 0 or handle == 0xFFFFFFFF:
        return "schema=0x00000000 token=0x00000000"
    registry_owner = client.read("read32", SCHEMA_REGISTRY_PTR)
    registry = client.read("read32", registry_owner)
    bucket_index = schema_bucket_index(handle)
    bucket = logical32(registry + bucket_index * 0x40)
    try:
        base = client.read("read32", bucket + 0x10)
        stride = client.read("read32", bucket + 0x30)
        mask = client.read("read32", bucket + 0x34)
    except Exception as exc:  # noqa: BLE001 - diagnostic script
        return (
            f"bucket={bucket_index} bucket_addr=0x{bucket:08x} "
            f"bucket_read_error={exc}"
        )
    schema = logical32(base + (handle & 0x1FFF) * stride)
    try:
        schema_word_08 = client.read("read32", schema + 0x08)
        resolved = logical32(schema - (schema_word_08 & mask))
        token = client.read("read32", resolved + 0x04)
    except Exception as exc:  # noqa: BLE001 - diagnostic script
        return (
            f"bucket={bucket_index} bucket_addr=0x{bucket:08x} "
            f"base=0x{base:08x} stride=0x{stride:08x} mask=0x{mask:08x} "
            f"schema_candidate=0x{schema:08x} schema_read_error={exc}"
        )
    return (
        f"bucket={bucket_index} bucket_addr=0x{bucket:08x} "
        f"base=0x{base:08x} stride=0x{stride:08x} mask=0x{mask:08x} "
        f"schema=0x{resolved:08x} token=0x{token:08x}"
    )


def dump_descriptor_table(client: PineClient) -> None:
    table = client.read("read32", BAP_TABLE_PTR)
    registry_owner = client.read("read32", SCHEMA_REGISTRY_PTR)
    registry = client.read("read32", registry_owner)
    print(f"table=0x{table:08x}")
    print(f"schema_registry_owner=0x{registry_owner:08x}")
    print(f"schema_registry=0x{registry:08x}")
    for parent in range(16):
        slot = table + parent * 0x40 + 0x40
        parent_type = client.read("read32", slot + 0x00)
        parent_key = client.read("read32", slot + 0x18)
        parent_state = client.read("read8", slot + 0x34)
        parent_seq = client.read("read32", slot + 0x38)
        printed_parent = False
        for child_class in range(4):
            desc = table + parent * 0x40 + child_class * 0x10 + 0x2A3C0
            offset = client.read("read32", desc + 0x00)
            stride = client.read("read32", desc + 0x04)
            handle = client.read("read32", desc + 0x0C)
            if handle == 0:
                continue
            if not printed_parent:
                print(
                    f"parent={parent:02d} slot=0x{slot:08x} "
                    f"type={parent_type} key={parent_key} "
                    f"state={parent_state} seq=0x{parent_seq:08x}"
                )
                printed_parent = True
            resolution = resolve_schema_token_text(client, handle)
            print(
                f"  class={child_class} desc=0x{desc:08x} "
                f"off=0x{offset:08x} stride=0x{stride:08x} "
                f"handle=0x{handle:08x} {resolution}"
            )


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument(
        "--dump-handle",
        type=parse_u32,
        action="append",
        default=[],
        help="Resolve a schema handle and dump its root plus candidate field lists.",
    )
    parser.add_argument(
        "--dump-root",
        type=parse_u32,
        action="append",
        default=[],
        help="Dump a schema root address plus candidate field lists.",
    )
    parser.add_argument(
        "--raw-size",
        type=parse_u32,
        default=DEFAULT_RAW_SIZE,
        help=f"Root byte/word dump size, default 0x{DEFAULT_RAW_SIZE:x}.",
    )
    parser.add_argument(
        "--field-size",
        type=parse_u32,
        default=DEFAULT_FIELD_SIZE,
        help=f"Candidate field-list dump size, default 0x{DEFAULT_FIELD_SIZE:x}.",
    )
    parser.add_argument(
        "--max-depth",
        type=int,
        default=1,
        help="Nested schema decode depth for --dump-handle, default 1.",
    )
    parser.add_argument(
        "--scan-root-candidates",
        action="store_true",
        help=(
            "Opt into a broader schema-root scan. This performs many extra PINE "
            "reads and should be used only for single-handle diagnostics."
        ),
    )
    parser.add_argument(
        "--print-field-limit",
        type=int,
        default=0,
        help="Limit printed fields per schema root; 0 prints every field.",
    )
    parser.add_argument(
        "--elf-image",
        type=Path,
        help=(
            "Read schema memory from a static EBOOT ELF image instead of live "
            "PINE. This is intended for --dump-handle/--dump-root diagnostics."
        ),
    )
    parser.add_argument(
        "--elf-address-delta",
        type=parse_u32,
        default=0x10000,
        help=(
            "Virtual-address to file-offset delta for --elf-image, default "
            "0x10000 for this D1 EBOOT."
        ),
    )
    args = parser.parse_args()
    if hasattr(sys.stdout, "reconfigure"):
        sys.stdout.reconfigure(line_buffering=True)

    if args.elf_image is not None:
        if not args.dump_handle and not args.dump_root:
            parser.error("--elf-image requires --dump-handle or --dump-root")
        client = ElfImageClient(args.elf_image, args.elf_address_delta)
    else:
        client = PineClient(DEFAULT_IPC_PORT)
    if not args.dump_handle and not args.dump_root:
        dump_descriptor_table(client)
        return 0

    for handle in args.dump_handle:
        dump_schema_handle(
            client,
            handle,
            args.raw_size,
            args.field_size,
            args.max_depth,
            scan_root_candidates=args.scan_root_candidates,
            print_field_limit=args.print_field_limit,
        )
    for root in args.dump_root:
        dump_schema_root(client, root, args.raw_size, args.field_size)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
