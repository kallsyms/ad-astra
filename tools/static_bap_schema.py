"""Inspect the read-only descriptor source for the shared BAP wire schema baseline."""
from __future__ import annotations

from pathlib import Path


SCHEMA_LAYOUT_LEGACY = "legacy"
SCHEMA_LAYOUT_INLINE124 = "inline124"
SCHEMA_FIELD_ENTRY_OFFSET = 0x14
SCHEMA_FIELD_ENTRY_SIZE = 0x28
INLINE_SCHEMA_FIELD_ENTRY_OFFSET = 0x20
INLINE_SCHEMA_FIELD_ENTRY_SIZE = 0x28
MAX_SCHEMA_FIELDS = 2048
MAX_SCHEMA_STRIDE = 0x20000
MAX_SCHEMA_BIT_SPAN = 0x40000
MAX_FIELD_SAMPLE = 16
KNOWN_SCHEMA_FIELD_TYPES = {1, 2, 3, 4, 5, 6, 7, 9, 11, 0x18, 0x21}
MAX_INLINE_SCHEMA_FIELD_TYPE = 0x3F


def logical32(value: int) -> int:
    return value & 0xFFFFFFFF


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


def read_legacy_schema_header(client: ElfImageClient, root: int) -> tuple[int, int, int, int, int]:
    field_count = client.read("read32", root + 0x00)
    handle = client.read("read32", root + 0x04)
    stride = client.read("read32", root + 0x08)
    bit_span = client.read("read32", root + 0x0C)
    extra = client.read("read32", root + 0x10)
    return field_count, handle, stride, bit_span, extra


def read_inline124_schema_header(client: ElfImageClient, root: int) -> tuple[int, int, int, int, int]:
    field_count = client.read("read32", root - 0x04)
    handle = client.read("read32", root + 0x00)
    stride = client.read("read32", root + 0x04)
    bit_span = client.read("read32", root + 0x08)
    tag_span = client.read("read32", root + 0x0C)
    return field_count, handle, stride, bit_span, tag_span


def read_schema_header(client: ElfImageClient, root: int, layout: str | None = None) -> tuple[int, int, int, int, int]:
    if layout is None:
        layout = schema_root_layout(client, root)
    if layout == SCHEMA_LAYOUT_INLINE124:
        return read_inline124_schema_header(client, root)
    if layout == SCHEMA_LAYOUT_LEGACY:
        return read_legacy_schema_header(client, root)
    raise ValueError(f"unsupported schema layout {layout!r}")


def validate_legacy_schema_root(client: ElfImageClient, root: int, expected_handle: int | None = None) -> tuple[bool, str]:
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


def validate_inline124_schema_root(client: ElfImageClient, root: int, expected_handle: int | None = None) -> tuple[bool, str]:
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


def schema_root_layout(client: ElfImageClient, root: int, expected_handle: int | None = None) -> str:
    legacy_ok, _ = validate_legacy_schema_root(client, root, expected_handle=expected_handle)
    if legacy_ok:
        return SCHEMA_LAYOUT_LEGACY
    inline_ok, _ = validate_inline124_schema_root(client, root, expected_handle=expected_handle)
    if inline_ok:
        return SCHEMA_LAYOUT_INLINE124
    raise ValueError(f"no supported schema layout at 0x{root:08x}")


def validate_schema_root(client: ElfImageClient, root: int, expected_handle: int | None = None) -> tuple[bool, str]:
    legacy_ok, legacy_reason = validate_legacy_schema_root(client, root, expected_handle=expected_handle)
    if legacy_ok:
        return True, f"{SCHEMA_LAYOUT_LEGACY}: ok"
    inline_ok, inline_reason = validate_inline124_schema_root(client, root, expected_handle=expected_handle)
    if inline_ok:
        return True, f"{SCHEMA_LAYOUT_INLINE124}: ok"
    return False, f"{SCHEMA_LAYOUT_LEGACY}: {legacy_reason}; {SCHEMA_LAYOUT_INLINE124}: {inline_reason}"


def prefer_schema_roots(client: ElfImageClient, roots: list[tuple[str, int]]) -> list[tuple[str, int]]:
    """Rank valid roots so non-empty schema bodies beat metadata stubs."""
    scored: list[tuple[bool, int, int, int, str, int]] = []
    for order, (label, root) in enumerate(roots):
        layout = schema_root_layout(client, root)
        field_count, _, _, _, _ = read_schema_header(client, root, layout)
        layout_rank = 0 if layout == SCHEMA_LAYOUT_INLINE124 else 1
        scored.append((field_count == 0, layout_rank, -field_count, order, label, root))
    scored.sort()
    return [(label, root) for _, _, _, _, label, root in scored]
