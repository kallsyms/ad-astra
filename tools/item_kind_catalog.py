#!/usr/bin/env python3
"""Catalog BAP runtime item compact kinds from decrypted 0x7b captures.

This began as an empirical capture catalog, but the current static resolver is
package-backed: the active investment manager resolves root row 0x80a58001,
reads tag 0x80a5f178 from root+0x144, and indexes that row by the decoded item
kind. Each 12-byte entry carries (public_hash, zero, investment_row_tag).
Schema decoding turns raw values such as 0x8e0e into decoded index 0x0e0e; for
the item-kind table the packet raw value is decoded_index | 0x8000.
"""

from __future__ import annotations

import argparse
from collections import Counter, defaultdict
from dataclasses import dataclass, field
import json
from pathlib import Path
import sys

sys.path.insert(0, str(Path(__file__).resolve().parent))

from analyze_bap7b_capture import parse_bap7b_payload


RUNTIME_ITEM_TOKEN = 0x0EB6AC38
ITEM_KIND_BIT = 217
ITEM_KIND_WIDTH = 16


@dataclass
class KnownItem:
    label: str
    public_hash: int | None = None
    investment_tag: int | None = None
    candidate_globals_tag: int | None = None
    runtime_metadata_tag: int | None = None
    runtime_metadata_child_tag: int | None = None
    kind_table_row_tag: int | None = None
    kind_table_offset: int | None = None
    evidence: str = ""


KNOWN_BY_KIND: dict[int, KnownItem] = {
    0x8E0E: KnownItem(
        label="KHVOSTOV 7G-02",
        public_hash=0x1CBA8A98,
        investment_tag=0x80A5E02F,
        candidate_globals_tag=0x80AA8E0E,
        runtime_metadata_tag=0x80A58086,
        runtime_metadata_child_tag=0x80A58527,
        kind_table_row_tag=0x80A61553,
        kind_table_offset=0x0A8C8,
        evidence="UI proof plus active 0x80a5f178 kind-table row: decoded index 0x0e0e -> public hash 0x1cba8a98 -> row 0x80a61553",
    ),
    0x8E17: KnownItem(
        label="MARSHAL-A",
        public_hash=0x6873AE9C,
        investment_tag=0x80A5DBB0,
        candidate_globals_tag=0x80AA8E17,
        runtime_metadata_tag=0x80A58088,
        runtime_metadata_child_tag=0x80A58529,
        evidence="UI proof from selected-character rewrite. Note: the active 0x80a5f178 table maps public hash 0x6873ae9c to raw 0x87e1, so this label still needs reconciliation against the table path.",
    ),
    0x8825: KnownItem(
        label="Gjallarhorn (Year 1)",
        public_hash=0x4BF4BE3F,
        investment_tag=0x80A60F62,
        kind_table_row_tag=0x80A60F62,
        kind_table_offset=0x061DC,
        evidence="Static active 0x80a5f178 kind-table proof: public hash 0x4bf4be3f at decoded index 0x0825, raw BAP kind 0x8825, row tag 0x80a60f62.",
    ),
}


@dataclass
class KnownPublicItem:
    label: str
    public_hash: int
    investment_tag: int | None = None
    compact_kind: int | None = None
    evidence: str = ""


KNOWN_PUBLIC_ITEMS: tuple[KnownPublicItem, ...] = (
    KnownPublicItem(
        label="Gjallarhorn (Year 1)",
        public_hash=0x4BF4BE3F,
        investment_tag=0x80A60F62,
        compact_kind=0x8825,
        evidence=(
            "D1 manifest references identify 0x4bf4be3f as Gjallarhorn. "
            "The active 0x80a5f178 kind table maps that public hash to decoded index "
            "0x0825/raw BAP kind 0x8825 and row tag 0x80a60f62."
        ),
    ),
)


def normalize_name(text: str) -> str:
    return "".join(ch.lower() for ch in text if ch.isalnum())


KNOWN_BY_NAME = {normalize_name(item.label): kind for kind, item in KNOWN_BY_KIND.items()}
KNOWN_PUBLIC_BY_NAME = {normalize_name(item.label): item for item in KNOWN_PUBLIC_ITEMS}
KNOWN_BY_PUBLIC_HASH = {
    item.public_hash: kind
    for kind, item in KNOWN_BY_KIND.items()
    if item.public_hash is not None
}
KNOWN_PUBLIC_BY_HASH = {item.public_hash: item for item in KNOWN_PUBLIC_ITEMS}
KNOWN_BY_INVESTMENT_TAG = {
    item.investment_tag: kind
    for kind, item in KNOWN_BY_KIND.items()
    if item.investment_tag is not None
}
KNOWN_PUBLIC_BY_INVESTMENT_TAG = {
    item.investment_tag: item
    for item in KNOWN_PUBLIC_ITEMS
    if item.investment_tag is not None
}
KNOWN_BY_CANDIDATE_GLOBALS_TAG = {
    item.candidate_globals_tag: kind
    for kind, item in KNOWN_BY_KIND.items()
    if item.candidate_globals_tag is not None
}


def lookup_known_name(text: str) -> int | None:
    key = normalize_name(text)
    if key in KNOWN_BY_NAME:
        return KNOWN_BY_NAME[key]
    matches = [
        kind
        for name_key, kind in KNOWN_BY_NAME.items()
        if key and (key in name_key or name_key in key)
    ]
    if len(matches) == 1:
        return matches[0]
    return None


def lookup_known_public_name(text: str) -> KnownPublicItem | None:
    key = normalize_name(text)
    if key in KNOWN_PUBLIC_BY_NAME:
        return KNOWN_PUBLIC_BY_NAME[key]
    matches = [
        item
        for name_key, item in KNOWN_PUBLIC_BY_NAME.items()
        if key and (key in name_key or name_key in key)
    ]
    if len(matches) == 1:
        return matches[0]
    return None


@dataclass
class KindSample:
    capture: Path
    frame_order: int | None
    context: int | None
    parent_type: int
    parent_key: int
    sequence: int
    runtime_key: int
    payload_len: int


@dataclass
class KindRow:
    compact_kind: int
    runtime_keys: Counter[int] = field(default_factory=Counter)
    captures: Counter[str] = field(default_factory=Counter)
    samples: list[KindSample] = field(default_factory=list)

    @property
    def candidate_globals_tag(self) -> int:
        return compact_kind_candidate_tag(self.compact_kind)


@dataclass
class PublicIndexHit:
    public_hash: int
    investment_tag: int
    offset: int
    tuple_index: int


@dataclass
class MetadataListHit:
    tag: int
    offset: int
    pair_index: int
    selector_slot: int


@dataclass
class KindTableHit:
    compact_kind: int
    decoded_index: int
    public_hash: int
    middle: int
    row_tag: int
    offset: int
    row_base: int


@dataclass
class StringIndexHit:
    item_index: int
    string_row_tag: int
    offset: int


@dataclass
class StringRef:
    label: str
    offset: int
    index_word: int
    string_hash: int


@dataclass
class StringRowAnalysis:
    path: Path
    row_len: int
    refs: list[StringRef]


@dataclass
class InvestmentRowAnalysis:
    path: Path
    row_len: int
    public_hash_at_0x20: int | None
    expected_public_hash: int | None
    public_hash_matches: bool | None
    public_list_word: int | None
    public_list_index: int | None
    public_list_flags: int | None
    public_list_base_offset: int | None
    public_list_hash_offset: int | None
    public_list_hash_at_offset: int | None
    public_list_hash_matches: bool | None
    subtype_pair_a: int | None
    subtype_pair_b: int | None
    stat_pairs: list[tuple[int, int]] = field(default_factory=list)
    compact_kind_be_hits: list[int] = field(default_factory=list)
    compact_kind_le_hits: list[int] = field(default_factory=list)
    compact_tag_be_hits: list[int] = field(default_factory=list)
    compact_tag_le_hits: list[int] = field(default_factory=list)


def read_bits(data: bytes, start: int, width: int) -> int:
    value = 0
    for bit in range(start, start + width):
        value = (value << 1) | ((data[bit // 8] >> (7 - bit % 8)) & 1)
    return value


def iter_capture_paths(paths: list[Path]) -> list[Path]:
    out: list[Path] = []
    for path in paths:
        if path.is_dir():
            out.extend(sorted(path.glob("**/decrypted_bap.jsonl")))
        else:
            out.append(path)
    return out


def scan_capture(path: Path, rows: dict[int, KindRow]) -> None:
    with path.open("r", encoding="utf-8") as infile:
        for line_no, line in enumerate(infile, 1):
            line = line.strip()
            if not line:
                continue
            doc = json.loads(line)
            if doc.get("kind") != "bap_frame" or int(doc.get("id", -1)) != 0x7B:
                continue
            payload_hex = doc.get("payload_hex")
            if not isinstance(payload_hex, str):
                continue
            try:
                parents = parse_bap7b_payload(doc, bytes.fromhex(payload_hex))
            except ValueError as exc:
                raise ValueError(f"{path}:{line_no}: {exc}") from exc
            for parent in parents:
                for child in parent.children:
                    if child.token != RUNTIME_ITEM_TOKEN or not child.payload:
                        continue
                    if len(child.payload) * 8 < ITEM_KIND_BIT + ITEM_KIND_WIDTH:
                        continue
                    compact_kind = read_bits(child.payload, ITEM_KIND_BIT, ITEM_KIND_WIDTH)
                    row = rows.setdefault(compact_kind, KindRow(compact_kind=compact_kind))
                    row.runtime_keys[child.key] += 1
                    row.captures[str(path)] += 1
                    if len(row.samples) < 4:
                        row.samples.append(
                            KindSample(
                                capture=path,
                                frame_order=child.frame_order,
                                context=child.context,
                                parent_type=child.parent_type,
                                parent_key=child.parent_key,
                                sequence=child.sequence,
                                runtime_key=child.key,
                                payload_len=len(child.payload),
                            )
                        )


def fmt_hex(value: int | None, width: int = 8) -> str:
    if value is None:
        return "-"
    return f"0x{value:0{width}x}"


def compact_kind_entry_index(compact_kind: int) -> int:
    """Return the package-entry index selected by a raw compact kind.

    D1 TagHash values keep a 13-bit entry index. Observed BAP item kinds such
    as raw 0x8e0e therefore correspond to entry 0x0e0e in the candidate
    0x80aa.... globals package row.
    """

    return compact_kind & 0x1FFF


def compact_kind_decoded_value(compact_kind: int) -> int:
    """Return the current schema-decoded item kind value from raw wire bits.

    The `0x0eb6ac38.root.3` schema decoder reports Khvostov as decoded value
    0x0e0e/3598 from raw wire bits 0x8e0e. The high bit is part of the compact
    biased/optional integer encoding, not the package-entry index.
    """

    return compact_kind & 0x7FFF


def compact_kind_candidate_tag(compact_kind: int) -> int:
    return 0x80AA0000 | (compact_kind & 0xFFFF)


def scan_public_index_row(path: Path, public_hash: int) -> list[PublicIndexHit]:
    """Find public-hash index tuples in an extracted 0x80a58051 row.

    The base TTK row is an array of 12-byte tuples:

        u32 public_hash, u32 zero, u32 investment_tag

    This resolves the public/Bungie hash side only. It does not resolve the
    BAP compact kind unless the hash is also in KNOWN_BY_PUBLIC_HASH.
    """

    data = path.read_bytes()
    hits: list[PublicIndexHit] = []
    for offset in range(0x20, max(0x20, len(data) - 11), 4):
        if int.from_bytes(data[offset : offset + 4], "big") != public_hash:
            continue
        middle = int.from_bytes(data[offset + 4 : offset + 8], "big")
        investment_tag = int.from_bytes(data[offset + 8 : offset + 12], "big")
        if middle != 0 or investment_tag >> 24 != 0x80:
            continue
        hits.append(
            PublicIndexHit(
                public_hash=public_hash,
                investment_tag=investment_tag,
                offset=offset,
                tuple_index=(offset - 0x20) // 12,
            )
        )
    return hits


def scan_public_index_row_by_investment_tag(
    path: Path,
    investment_tag: int,
) -> list[PublicIndexHit]:
    """Find base public-index tuples by investment item row tag."""

    data = path.read_bytes()
    hits: list[PublicIndexHit] = []
    for offset in range(0x20, max(0x20, len(data) - 11), 4):
        public_hash = int.from_bytes(data[offset : offset + 4], "big")
        middle = int.from_bytes(data[offset + 4 : offset + 8], "big")
        entry_investment_tag = int.from_bytes(data[offset + 8 : offset + 12], "big")
        if middle != 0 or entry_investment_tag != (investment_tag & 0xFFFFFFFF):
            continue
        hits.append(
            PublicIndexHit(
                public_hash=public_hash,
                investment_tag=entry_investment_tag,
                offset=offset,
                tuple_index=(offset - 0x20) // 12,
            )
        )
    return hits


def scan_metadata_list_row(path: Path, tag: int) -> list[MetadataListHit]:
    """Find runtime metadata tags in extracted 0x80a58003 list rows.

    The observed base TTK row is a count plus alternating zero/tag words:

        u32 zero, u32 metadata_tag

    The four-byte selector slot is useful diagnostic evidence from the client
    metadata path, but it is not the BAP compact item kind and not a public
    hash resolver.
    """

    data = path.read_bytes()
    hits: list[MetadataListHit] = []
    for offset in range(0x20, max(0x20, len(data) - 7), 8):
        left = int.from_bytes(data[offset : offset + 4], "big")
        right = int.from_bytes(data[offset + 4 : offset + 8], "big")
        if left == 0 and right == tag:
            hits.append(
                MetadataListHit(
                    tag=tag,
                    offset=offset + 4,
                    pair_index=(offset - 0x20) // 8,
                    selector_slot=(offset + 4 - 0x20) // 4,
                )
            )
    return hits


def detect_kind_table_row(data: bytes) -> tuple[int, int, int]:
    """Return (row_base, count, entries_start) for an extracted 0x80a5f178 row.

    `tag_meta --extract-dir` outputs a four-byte file prefix before the row
    payload, while other extractors may return the payload directly. Accept
    either shape and choose the first header whose count/relative offset keeps
    all 12-byte entries inside the file.
    """

    for row_base in (4, 0):
        if len(data) < row_base + 8:
            continue
        count = int.from_bytes(data[row_base : row_base + 4], "big")
        rel = int.from_bytes(data[row_base + 4 : row_base + 8], "big", signed=True)
        entries_start = row_base + rel + 0x14
        if count <= 0:
            continue
        if entries_start < 0 or entries_start + count * 12 > len(data):
            continue
        return row_base, count, entries_start
    raise ValueError("not a recognized 0x80a5f178 item kind table row")


def scan_kind_table_row(
    path: Path,
    *,
    public_hash: int | None = None,
    compact_kind: int | None = None,
    row_tag: int | None = None,
) -> list[KindTableHit]:
    """Scan the active item-kind table row resolved by the client.

    Static RE pins this table to active investment root 0x80a58001 offset
    +0x144, tag 0x80a5f178. Entry `idx` corresponds to raw packet kind
    `idx | 0x8000`.
    """

    data = path.read_bytes()
    row_base, count, entries_start = detect_kind_table_row(data)
    hits: list[KindTableHit] = []
    compact_index = None if compact_kind is None else compact_kind_decoded_value(compact_kind)
    for decoded_index in range(count):
        offset = entries_start + decoded_index * 12
        entry_public_hash = int.from_bytes(data[offset : offset + 4], "big")
        middle = int.from_bytes(data[offset + 4 : offset + 8], "big")
        entry_row_tag = int.from_bytes(data[offset + 8 : offset + 12], "big")
        if public_hash is not None and entry_public_hash != (public_hash & 0xFFFFFFFF):
            continue
        if compact_index is not None and decoded_index != compact_index:
            continue
        if row_tag is not None and entry_row_tag != (row_tag & 0xFFFFFFFF):
            continue
        hits.append(
            KindTableHit(
                compact_kind=decoded_index | 0x8000,
                decoded_index=decoded_index,
                public_hash=entry_public_hash,
                middle=middle,
                row_tag=entry_row_tag,
                offset=offset,
                row_base=row_base,
            )
        )
    return hits


def scan_string_index_row(
    path: Path,
    *,
    item_index: int | None = None,
    string_row_tag: int | None = None,
) -> list[StringIndexHit]:
    """Scan the 0x80a5801a item-index -> item string row table.

    The extracted D1 TTK row uses 8-byte slots beginning at file offset 0x20:

        u32 zero
        u32 string_row_tag
    """

    data = path.read_bytes()
    hits: list[StringIndexHit] = []
    if item_index is not None:
        offset = 0x20 + item_index * 8
        if offset + 8 <= len(data):
            left = int.from_bytes(data[offset : offset + 4], "big")
            tag = int.from_bytes(data[offset + 4 : offset + 8], "big")
            if left == 0 and (string_row_tag is None or tag == (string_row_tag & 0xFFFFFFFF)):
                hits.append(StringIndexHit(item_index=item_index, string_row_tag=tag, offset=offset))
        return hits

    for offset in range(0x20, max(0x20, len(data) - 7), 8):
        left = int.from_bytes(data[offset : offset + 4], "big")
        tag = int.from_bytes(data[offset + 4 : offset + 8], "big")
        if left != 0:
            continue
        index = (offset - 0x20) // 8
        if string_row_tag is not None and tag != (string_row_tag & 0xFFFFFFFF):
            continue
        hits.append(StringIndexHit(item_index=index, string_row_tag=tag, offset=offset))
    return hits


STRING_REF_OFFSETS = (
    ("name", 0x24),
    ("type", 0x2C),
    ("description", 0x34),
    ("display_source_or_misc", 0x58),
    ("flavor_or_misc", 0x8C),
)


def analyze_string_row(path: Path) -> StringRowAnalysis:
    """Dump the stable StringIndexReference-like pairs from a S9F548080 row.

    This intentionally stops at string hash/container references. Rendering the
    English text requires resolving the localized string banks, which the
    Charm/QuickTag tooling already handles.
    """

    data = path.read_bytes()
    refs: list[StringRef] = []
    for label, offset in STRING_REF_OFFSETS:
        if offset + 8 > len(data):
            continue
        index_word = int.from_bytes(data[offset : offset + 4], "big")
        string_hash = int.from_bytes(data[offset + 4 : offset + 8], "big")
        if index_word in (0xFFFFFFFF, 0xFFFF0000) and string_hash in (0, 0xFFFFFFFF):
            continue
        refs.append(
            StringRef(
                label=label,
                offset=offset,
                index_word=index_word,
                string_hash=string_hash,
            )
        )
    return StringRowAnalysis(path=path, row_len=len(data), refs=refs)


def find_all(data: bytes, pattern: bytes) -> list[int]:
    hits: list[int] = []
    start = 0
    while pattern:
        offset = data.find(pattern, start)
        if offset < 0:
            break
        hits.append(offset)
        start = offset + 1
    return hits


def parse_investment_stat_pairs(data: bytes) -> list[tuple[int, int]]:
    """Parse the small key/value stat block observed in weapon investment rows.

    Known weapon rows carry item-ish values from offset 0x150 onward, e.g.
    Khvostov has key/value pairs for attack, impact/range/stability-like stats,
    and Gjallarhorn has the expected higher heavy-weapon values. These are
    public/investment-side descriptors, not BAP compact-kind IDs.
    """

    pairs: list[tuple[int, int]] = []
    for offset in range(0x150, max(0x150, len(data) - 7), 8):
        key_word = int.from_bytes(data[offset : offset + 4], "big")
        value = int.from_bytes(data[offset + 4 : offset + 8], "big")
        if key_word == 0 and value == 0:
            continue
        key = key_word >> 24
        flags = key_word & 0x00FF_FFFF
        if key == 0 or flags != 0 or key > 0x1F:
            break
        pairs.append((key, value))
    return pairs


def analyze_investment_row(
    path: Path,
    *,
    expected_public_hash: int | None,
    compact_kind: int | None,
    public_list_row: Path | None,
) -> InvestmentRowAnalysis:
    """Inspect a 0x80801806 investment item row for resolver clues.

    Known weapon investment rows carry the public/API item hash at offset 0x20.
    Offset 0x9c is a packed pointer into the public-hash list row 0x80a58060:
    the high halfword selects a 4-byte word offset. The direct item hash is
    observed 0x20 bytes after that base for Khvostov and Gjallarhorn, but not
    Marshal-A, so this is package-side presentation/list evidence rather than
    a reliable item identity resolver. It is not the BAP compact kind.
    """

    data = path.read_bytes()
    public_hash_at_0x20 = None
    public_hash_matches = None
    if len(data) >= 0x24:
        public_hash_at_0x20 = int.from_bytes(data[0x20:0x24], "big")
        if expected_public_hash is not None:
            public_hash_matches = public_hash_at_0x20 == expected_public_hash

    public_list_word = None
    public_list_index = None
    public_list_flags = None
    public_list_base_offset = None
    public_list_hash_offset = None
    public_list_hash_at_offset = None
    public_list_hash_matches = None
    if len(data) >= 0xA0:
        public_list_word = int.from_bytes(data[0x9C:0xA0], "big")
        public_list_index = public_list_word >> 16
        public_list_flags = public_list_word & 0xFFFF
        public_list_base_offset = public_list_index * 4
        public_list_hash_offset = public_list_base_offset + 0x20
        if public_list_row is not None:
            list_data = public_list_row.read_bytes()
            if public_list_hash_offset + 4 <= len(list_data):
                public_list_hash_at_offset = int.from_bytes(
                    list_data[public_list_hash_offset : public_list_hash_offset + 4],
                    "big",
                )
                if expected_public_hash is not None:
                    public_list_hash_matches = public_list_hash_at_offset == expected_public_hash

    subtype_pair_a = None
    subtype_pair_b = None
    if len(data) >= 0x108:
        subtype_pair_a = int.from_bytes(data[0x100:0x104], "big")
        subtype_pair_b = int.from_bytes(data[0x104:0x108], "big")
    stat_pairs = parse_investment_stat_pairs(data)

    compact_kind_be_hits: list[int] = []
    compact_kind_le_hits: list[int] = []
    compact_tag_be_hits: list[int] = []
    compact_tag_le_hits: list[int] = []
    if compact_kind is not None:
        raw_kind = compact_kind & 0xFFFF
        compact_kind_be_hits = find_all(data, raw_kind.to_bytes(2, "big"))
        compact_kind_le_hits = find_all(data, raw_kind.to_bytes(2, "little"))
        compact_tag = compact_kind_candidate_tag(raw_kind)
        compact_tag_be_hits = find_all(data, compact_tag.to_bytes(4, "big"))
        compact_tag_le_hits = find_all(data, compact_tag.to_bytes(4, "little"))

    return InvestmentRowAnalysis(
        path=path,
        row_len=len(data),
        public_hash_at_0x20=public_hash_at_0x20,
        expected_public_hash=expected_public_hash,
        public_hash_matches=public_hash_matches,
        public_list_word=public_list_word,
        public_list_index=public_list_index,
        public_list_flags=public_list_flags,
        public_list_base_offset=public_list_base_offset,
        public_list_hash_offset=public_list_hash_offset,
        public_list_hash_at_offset=public_list_hash_at_offset,
        public_list_hash_matches=public_list_hash_matches,
        subtype_pair_a=subtype_pair_a,
        subtype_pair_b=subtype_pair_b,
        stat_pairs=stat_pairs,
        compact_kind_be_hits=compact_kind_be_hits,
        compact_kind_le_hits=compact_kind_le_hits,
        compact_tag_be_hits=compact_tag_be_hits,
        compact_tag_le_hits=compact_tag_le_hits,
    )


def emit_public_index_hits(hits: list[PublicIndexHit]) -> None:
    if not hits:
        print("package_public_index_hits=0")
        return
    print(f"package_public_index_hits={len(hits)}")
    for hit in hits:
        print(
            "  "
            f"row_offset=0x{hit.offset:x} "
            f"tuple_index={hit.tuple_index} "
            f"public_hash=0x{hit.public_hash:08x} "
            f"investment_tag=0x{hit.investment_tag:08x}"
        )
    print("package_index_rule=0x80a58051 maps public/API item hash to investment tag only")


def emit_metadata_list_hits(hits: list[MetadataListHit]) -> None:
    if not hits:
        print("runtime_metadata_list_hits=0")
        return
    print(f"runtime_metadata_list_hits={len(hits)}")
    for hit in hits:
        print(
            "  "
            f"row_offset=0x{hit.offset:x} "
            f"pair_index={hit.pair_index} "
            f"selector_slot=0x{hit.selector_slot:x} "
            f"metadata_tag=0x{hit.tag:08x}"
        )
    print("metadata_list_rule=0x80a58003 maps normalized selector slots to metadata tags only")


def emit_kind_table_hits(hits: list[KindTableHit]) -> None:
    if not hits:
        print("kind_table_hits=0")
        return
    print(f"kind_table_hits={len(hits)}")
    for hit in hits:
        print(
            "  "
            f"row_offset=0x{hit.offset:x} "
            f"row_base=0x{hit.row_base:x} "
            f"decoded_index=0x{hit.decoded_index:04x} "
            f"compact_kind_raw=0x{hit.compact_kind:04x} "
            f"public_hash=0x{hit.public_hash:08x} "
            f"middle=0x{hit.middle:08x} "
            f"row_tag=0x{hit.row_tag:08x}"
        )
    print("kind_table_rule=active root 0x80a58001 +0x144 -> 0x80a5f178; entry idx maps to raw packet kind idx|0x8000")


def emit_string_index_hits(hits: list[StringIndexHit]) -> None:
    if not hits:
        print("item_string_index_hits=0")
        return
    print(f"item_string_index_hits={len(hits)}")
    for hit in hits:
        print(
            "  "
            f"row_offset=0x{hit.offset:x} "
            f"item_index={hit.item_index} "
            f"string_row_tag=0x{hit.string_row_tag:08x}"
        )
    print("item_string_index_rule=0x80a5801a maps public-index tuple/item_index to per-item string row tag")


def emit_string_row_analysis(analysis: StringRowAnalysis) -> None:
    print(f"item_string_row={analysis.path}")
    print(f"item_string_row_len=0x{analysis.row_len:x}")
    if not analysis.refs:
        print("item_string_refs=0")
        return
    print(f"item_string_refs={len(analysis.refs)}")
    for ref in analysis.refs:
        print(
            "  "
            f"{ref.label}=offset:0x{ref.offset:x},"
            f"index_word:0x{ref.index_word:08x},"
            f"string_hash:0x{ref.string_hash:08x}"
        )
    print("item_string_rule=StringIndexReference pairs require localized string bank resolution; use Charm/QuickTag for rendered English text")


def emit_offsets(name: str, offsets: list[int]) -> None:
    if not offsets:
        print(f"{name}=0")
        return
    rendered = ",".join(f"0x{offset:x}" for offset in offsets[:16])
    suffix = "" if len(offsets) <= 16 else f",...(+{len(offsets) - 16})"
    print(f"{name}={len(offsets)} [{rendered}{suffix}]")


def emit_investment_row_analysis(analysis: InvestmentRowAnalysis) -> None:
    print(f"investment_row={analysis.path}")
    print(f"investment_row_len=0x{analysis.row_len:x}")
    print(f"investment_row_public_hash_at_0x20={fmt_hex(analysis.public_hash_at_0x20)}")
    if analysis.expected_public_hash is not None:
        print(f"investment_row_expected_public_hash={fmt_hex(analysis.expected_public_hash)}")
        print(f"investment_row_public_hash_match={analysis.public_hash_matches}")
    if analysis.public_list_word is not None:
        print(f"investment_row_public_list_word=0x{analysis.public_list_word:08x}")
        print(f"investment_row_public_list_index=0x{analysis.public_list_index:04x}")
        print(f"investment_row_public_list_flags=0x{analysis.public_list_flags:04x}")
        print(f"investment_row_public_list_base_offset=0x{analysis.public_list_base_offset:x}")
        print(f"investment_row_public_list_hash_offset=0x{analysis.public_list_hash_offset:x}")
        print(
            "investment_row_public_list_hash_at_offset="
            f"{fmt_hex(analysis.public_list_hash_at_offset)}"
        )
        if analysis.public_list_hash_matches is not None:
            print(f"investment_row_public_list_hash_match={analysis.public_list_hash_matches}")
        print("investment_row_public_list_rule=offset 0x9c points into 0x80a58060 public-hash/list data; it is not a reliable identity resolver and not the BAP compact kind")
    print(f"investment_row_subtype_pair_a={fmt_hex(analysis.subtype_pair_a)}")
    print(f"investment_row_subtype_pair_b={fmt_hex(analysis.subtype_pair_b)}")
    if analysis.stat_pairs:
        rendered_pairs = " ".join(
            f"0x{key:02x}=0x{value:x}" for key, value in analysis.stat_pairs
        )
        print(f"investment_row_stat_pairs={rendered_pairs}")
    else:
        print("investment_row_stat_pairs=-")
    print("investment_row_descriptor_rule=offsets 0x100/0x104 and the 0x150 tail are public/investment-side item descriptors; control co-occurrence scans did not link them to compact kind tags")
    emit_offsets("investment_row_compact_kind_be_hits", analysis.compact_kind_be_hits)
    emit_offsets("investment_row_compact_kind_le_hits", analysis.compact_kind_le_hits)
    emit_offsets("investment_row_compact_tag_be_hits", analysis.compact_tag_be_hits)
    emit_offsets("investment_row_compact_tag_le_hits", analysis.compact_tag_le_hits)


def emit_markdown(rows: dict[int, KindRow], *, samples: bool) -> None:
    print("| wire raw kind | decoded/package-entry value | candidate globals tag | known label | public hash | investment tag | runtime keys | hits | captures |")
    print("| --- | --- | --- | --- | --- | --- | ---: | ---: | ---: |")
    for compact_kind, row in sorted(rows.items()):
        known = KNOWN_BY_KIND.get(compact_kind)
        label = known.label if known else ""
        public_hash = fmt_hex(known.public_hash) if known else "-"
        investment_tag = fmt_hex(known.investment_tag) if known else "-"
        hits = sum(row.runtime_keys.values())
        print(
            f"| `0x{compact_kind:04x}` | `0x{compact_kind_decoded_value(compact_kind):04x}` | "
            f"`0x{row.candidate_globals_tag:08x}` | {label} | `{public_hash}` | "
            f"`{investment_tag}` | {len(row.runtime_keys)} | {hits} | {len(row.captures)} |"
        )
        if samples:
            for sample in row.samples:
                print(
                    f"| | | sample | `{sample.capture}` | "
                    f"`ctx={sample.context} seq=0x{sample.sequence:x} key=0x{sample.runtime_key:016x}` | | | | |"
                )


def emit_json(rows: dict[int, KindRow]) -> None:
    out = []
    for compact_kind, row in sorted(rows.items()):
        known = KNOWN_BY_KIND.get(compact_kind)
        out.append(
            {
                "compact_kind": compact_kind,
                "compact_kind_raw": compact_kind,
                "schema_decoded_package_entry_value": compact_kind_decoded_value(compact_kind),
                "normalized_selector": None,
                "candidate_globals_tag": row.candidate_globals_tag,
                "candidate_globals_package": 0x0154,
                "candidate_globals_entry_index": compact_kind_entry_index(compact_kind),
                "known_label": known.label if known else None,
                "public_hash": known.public_hash if known else None,
                "investment_tag": known.investment_tag if known else None,
                "evidence": known.evidence if known else None,
                "runtime_keys": [
                    {"key": key, "hits": hits}
                    for key, hits in row.runtime_keys.most_common()
                ],
                "captures": dict(row.captures),
                "samples": [
                    {
                        "capture": str(sample.capture),
                        "frame_order": sample.frame_order,
                        "context": sample.context,
                        "parent_type": sample.parent_type,
                        "parent_key": sample.parent_key,
                        "sequence": sample.sequence,
                        "runtime_key": sample.runtime_key,
                        "payload_len": sample.payload_len,
                    }
                    for sample in row.samples
                ],
            }
        )
    json.dump(out, sys.stdout, indent=2, sort_keys=True)
    print()


def parse_int(text: str) -> int:
    return int(text, 0)


def print_lookup(
    compact_kind: int,
    rows: dict[int, KindRow],
    *,
    public_index_hits: list[PublicIndexHit] | None = None,
    metadata_list_hits: list[MetadataListHit] | None = None,
    kind_table_hits: list[KindTableHit] | None = None,
    string_index_hits: list[StringIndexHit] | None = None,
    string_row_analysis: StringRowAnalysis | None = None,
    investment_row_analysis: InvestmentRowAnalysis | None = None,
    resource_tag_lookup: bool = False,
) -> int:
    known = KNOWN_BY_KIND.get(compact_kind)
    row = rows.get(compact_kind)
    candidate_globals_tag = compact_kind_candidate_tag(compact_kind)
    print(f"compact_kind=0x{compact_kind:04x}")
    print(f"compact_kind_raw=0x{compact_kind:04x}")
    print(f"schema_decoded_package_entry_value=0x{compact_kind_decoded_value(compact_kind):04x}")
    print("normalized_selector=-")
    print(f"candidate_globals_tag=0x{candidate_globals_tag:08x}")
    print("candidate_globals_package=0x0154")
    print(f"candidate_globals_entry_index=0x{compact_kind_entry_index(compact_kind):04x}")
    if known:
        if known.runtime_metadata_tag is not None:
            print("resolver_status=known_bap_kind_with_metadata_selector")
        else:
            print("resolver_status=known_bap_kind_static_table")
        print(f"known_label={known.label}")
        print(f"public_hash={fmt_hex(known.public_hash)}")
        print(f"investment_tag={fmt_hex(known.investment_tag)}")
        print(f"runtime_metadata_tag={fmt_hex(known.runtime_metadata_tag)}")
        print(f"runtime_metadata_child_tag={fmt_hex(known.runtime_metadata_child_tag)}")
        print(f"kind_table_row_tag={fmt_hex(known.kind_table_row_tag)}")
        print(f"kind_table_offset={fmt_hex(known.kind_table_offset)}")
        print(f"evidence={known.evidence}")
        print("lookup_path=public_hash/name -> active 0x80a5f178 kind table -> raw BAP kind; late UI selector is a separate normalized value")
    else:
        if row:
            print("resolver_status=observed_capture_kind_only")
        elif resource_tag_lookup:
            print("resolver_status=resource_tag_wire_conversion_only")
        else:
            print("resolver_status=unknown")
        print("known_label=-")
        print("public_hash=-")
        print("investment_tag=-")
        print("runtime_metadata_tag=-")
        print("runtime_metadata_child_tag=-")
        print("kind_table_row_tag=-")
        print("kind_table_offset=-")
    if public_index_hits is not None:
        emit_public_index_hits(public_index_hits)
    if metadata_list_hits is not None:
        emit_metadata_list_hits(metadata_list_hits)
    if kind_table_hits is not None:
        emit_kind_table_hits(kind_table_hits)
    if string_index_hits is not None:
        emit_string_index_hits(string_index_hits)
    if string_row_analysis is not None:
        emit_string_row_analysis(string_row_analysis)
    if investment_row_analysis is not None:
        emit_investment_row_analysis(investment_row_analysis)
    if row:
        print(f"observed_runtime_keys={len(row.runtime_keys)}")
        for key, hits in row.runtime_keys.most_common(8):
            print(f"  runtime_key=0x{key:016x} hits={hits}")
        print(f"captures={len(row.captures)}")
    else:
        print("observed_runtime_keys=0")
        print("captures=0")
    print("resource_entity_rule=legacy correlation only: some ps3_globals_0154 0x80aaNNNN rows match observed raw kinds, but active item resolution uses 0x80a5f178")
    print("packet_rule=write compact_kind_raw to 0x0eb6ac38.root.3 at bit 217")
    print("coherency_rule=also rewrite selected-character/container references where the same compact kind appears 17 bits before the target runtime item key")
    print("client_rule=coherent raw-wire writes swap item identity, not plug/socket state; late item-card tables use normalized selector slots")
    print("resolver_caveat=use the active 0x80a5f178 kind table for public-hash/name to raw-kind resolution when available")
    return 0 if known or row or resource_tag_lookup or kind_table_hits else 1


def print_public_hash_partial(
    public_hash: int,
    hits: list[PublicIndexHit],
    *,
    known_public: KnownPublicItem | None = None,
    kind_table_hits: list[KindTableHit] | None = None,
    string_index_hits: list[StringIndexHit] | None = None,
    string_row_analysis: StringRowAnalysis | None = None,
    investment_row_analysis: InvestmentRowAnalysis | None = None,
) -> int:
    print(f"public_hash=0x{public_hash:08x}")
    if known_public is not None:
        print("resolver_status=known_public_hash_compact_kind_unresolved")
        print(f"known_label={known_public.label}")
        print(f"investment_tag={fmt_hex(known_public.investment_tag)}")
        print(f"evidence={known_public.evidence}")
    elif hits:
        print("resolver_status=public_hash_resolved_to_investment_tag_only")
        print("known_label=-")
        print(f"investment_tag={fmt_hex(hits[0].investment_tag)}")
    else:
        print("resolver_status=unknown")
        print("known_label=-")
        print("investment_tag=-")
    emit_public_index_hits(hits)
    if kind_table_hits is not None:
        emit_kind_table_hits(kind_table_hits)
    if string_index_hits is not None:
        emit_string_index_hits(string_index_hits)
    if string_row_analysis is not None:
        emit_string_row_analysis(string_row_analysis)
    if investment_row_analysis is not None:
        emit_investment_row_analysis(investment_row_analysis)
    print("compact_kind=-")
    print("schema_decoded_package_entry_value=-")
    print("normalized_selector=-")
    print("candidate_globals_tag=-")
    print("packet_rule=unresolved unless kind_table_hits identifies a raw compact kind")
    print("resolver_caveat=the active 0x80a5f178 kind table is the static resolver; older public-index rows only resolve investment metadata")
    return 0 if hits or kind_table_hits else 1


def metadata_hits_for_kind(args: argparse.Namespace, compact_kind: int) -> list[MetadataListHit] | None:
    known = KNOWN_BY_KIND.get(compact_kind)
    if args.metadata_list_row is None or known is None or known.runtime_metadata_tag is None:
        return None
    return scan_metadata_list_row(args.metadata_list_row, known.runtime_metadata_tag)


def kind_table_hits_for_kind(args: argparse.Namespace, compact_kind: int) -> list[KindTableHit] | None:
    if args.kind_table_row is None:
        return None
    return scan_kind_table_row(args.kind_table_row, compact_kind=compact_kind)


def kind_table_hits_for_public_hash(
    args: argparse.Namespace,
    public_hash: int,
) -> list[KindTableHit] | None:
    if args.kind_table_row is None:
        return None
    return scan_kind_table_row(args.kind_table_row, public_hash=public_hash)


def kind_table_hits_for_row_tag(args: argparse.Namespace, row_tag: int) -> list[KindTableHit] | None:
    if args.kind_table_row is None:
        return None
    return scan_kind_table_row(args.kind_table_row, row_tag=row_tag)


def public_index_hits_for_investment_tag(
    args: argparse.Namespace,
    investment_tag: int,
) -> list[PublicIndexHit] | None:
    if args.public_index_row is None:
        return None
    return scan_public_index_row_by_investment_tag(args.public_index_row, investment_tag)


def string_index_hits_for_public_hits(
    args: argparse.Namespace,
    public_index_hits: list[PublicIndexHit] | None,
) -> list[StringIndexHit] | None:
    if args.item_string_index_row is None or public_index_hits is None:
        return None
    hits: list[StringIndexHit] = []
    for public_hit in public_index_hits:
        hits.extend(scan_string_index_row(args.item_string_index_row, item_index=public_hit.tuple_index))
    return hits


def string_index_hits_for_tag(args: argparse.Namespace, string_row_tag: int) -> list[StringIndexHit] | None:
    if args.item_string_index_row is None:
        return None
    return scan_string_index_row(args.item_string_index_row, string_row_tag=string_row_tag)


def find_string_row_path(args: argparse.Namespace, string_row_tag: int) -> Path | None:
    if args.item_string_row is not None:
        return args.item_string_row
    if args.item_string_row_dir is None:
        return None
    prefix = f"{string_row_tag:08x}".lower()
    matches = sorted(
        path
        for path in args.item_string_row_dir.glob("*.bin")
        if path.name.lower().startswith(prefix)
    )
    return matches[0] if matches else None


def string_row_analysis_for_hits(
    args: argparse.Namespace,
    string_index_hits: list[StringIndexHit] | None,
) -> StringRowAnalysis | None:
    if args.item_string_row is not None:
        return analyze_string_row(args.item_string_row)
    if not string_index_hits:
        return None
    path = find_string_row_path(args, string_index_hits[0].string_row_tag)
    if path is None:
        return None
    return analyze_string_row(path)


def investment_analysis_for_known(
    args: argparse.Namespace,
    known: KnownItem | None,
    compact_kind: int | None,
) -> InvestmentRowAnalysis | None:
    if args.investment_row is None:
        return None
    expected_public_hash = known.public_hash if known is not None else None
    return analyze_investment_row(
        args.investment_row,
        expected_public_hash=expected_public_hash,
        compact_kind=compact_kind,
        public_list_row=args.public_list_row,
    )


def investment_analysis_for_public(
    args: argparse.Namespace,
    public_hash: int,
    compact_kind: int | None,
) -> InvestmentRowAnalysis | None:
    if args.investment_row is None:
        return None
    return analyze_investment_row(
        args.investment_row,
        expected_public_hash=public_hash,
        compact_kind=compact_kind,
        public_list_row=args.public_list_row,
    )


def parse_args() -> argparse.Namespace:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument(
        "paths",
        nargs="*",
        type=Path,
        default=[Path("captures/ps3/traffic")],
        help="decrypted_bap.jsonl files or directories to scan",
    )
    parser.add_argument("--json", action="store_true", help="emit JSON instead of markdown")
    parser.add_argument("--samples", action="store_true", help="include example rows in markdown output")
    parser.add_argument("--lookup-name", help="look up a known empirical item label, e.g. Khvostov")
    parser.add_argument("--lookup-public-hash", type=parse_int, help="look up a known public/API item hash")
    parser.add_argument("--lookup-investment-tag", type=parse_int, help="look up a known investment item tag")
    parser.add_argument("--lookup-kind-row-tag", type=parse_int, help="look up an active 0x80a5f178 item row tag, e.g. 0x80a60f62")
    parser.add_argument("--lookup-string-row-tag", type=parse_int, help="look up an item string row tag in --item-string-index-row, e.g. 0x80a5ceac")
    parser.add_argument("--lookup-compact-kind", type=parse_int, help="look up a compact kind directly")
    parser.add_argument("--lookup-compact-tag", type=parse_int, help="look up a candidate 0x80aa.... globals tag correlated with a compact kind, e.g. 0x80aa8e0e")
    parser.add_argument("--lookup-resource-tag", type=parse_int, help="alias for --lookup-compact-tag; package resource entity 0x80aaNNNN maps directly to wire kind 0xNNNN")
    parser.add_argument(
        "--public-index-row",
        type=Path,
        help="optional extracted base 0x80a58051 row; reports public_hash -> investment_tag tuples but not compact kinds",
    )
    parser.add_argument(
        "--metadata-list-row",
        type=Path,
        help="optional extracted base 0x80a58003 row; reports known runtime metadata tag selector slots but not compact kinds",
    )
    parser.add_argument(
        "--kind-table-row",
        type=Path,
        help="optional extracted active 0x80a5f178 row; resolves public hashes to decoded indices/raw compact kinds",
    )
    parser.add_argument(
        "--investment-row",
        type=Path,
        help="optional extracted 0x80801806 investment item row; reports public-list pointer and compact-kind byte hits",
    )
    parser.add_argument(
        "--public-list-row",
        type=Path,
        help="optional extracted base 0x80a58060 public-hash list row used with --investment-row",
    )
    parser.add_argument(
        "--item-string-index-row",
        type=Path,
        help="optional extracted 0x80a5801a item-index -> item string row table",
    )
    parser.add_argument(
        "--item-string-row",
        type=Path,
        help="optional extracted 0x80803484 per-item string row; prints string bank/hash references",
    )
    parser.add_argument(
        "--item-string-row-dir",
        type=Path,
        help="optional directory of extracted item string rows; auto-loads <tag>_*.bin for the first string-index hit",
    )
    return parser.parse_args()


def main() -> int:
    args = parse_args()
    rows: dict[int, KindRow] = {}
    for path in iter_capture_paths(args.paths):
        scan_capture(path, rows)
    if args.lookup_name:
        compact_kind = lookup_known_name(args.lookup_name)
        if compact_kind is None:
            public_item = lookup_known_public_name(args.lookup_name)
            if public_item is not None:
                public_index_hits = []
                if args.public_index_row is not None:
                    public_index_hits = scan_public_index_row(args.public_index_row, public_item.public_hash)
                string_index_hits = string_index_hits_for_public_hits(args, public_index_hits)
                kind_table_hits = kind_table_hits_for_public_hash(args, public_item.public_hash)
                if public_item.compact_kind is not None:
                    return print_lookup(
                        public_item.compact_kind,
                        rows,
                        public_index_hits=public_index_hits,
                        kind_table_hits=kind_table_hits,
                        string_index_hits=string_index_hits,
                        string_row_analysis=string_row_analysis_for_hits(args, string_index_hits),
                        investment_row_analysis=investment_analysis_for_public(
                            args,
                            public_item.public_hash,
                            public_item.compact_kind,
                        ),
                    )
                return print_public_hash_partial(
                    public_item.public_hash,
                    public_index_hits,
                    known_public=public_item,
                    kind_table_hits=kind_table_hits,
                    string_index_hits=string_index_hits,
                    string_row_analysis=string_row_analysis_for_hits(args, string_index_hits),
                    investment_row_analysis=investment_analysis_for_public(
                        args,
                        public_item.public_hash,
                        public_item.compact_kind,
                    ),
                )
            print(f"unknown known-label lookup: {args.lookup_name}", file=sys.stderr)
            return 1
        known = KNOWN_BY_KIND.get(compact_kind)
        public_index_hits = None
        if args.public_index_row is not None and known is not None and known.public_hash is not None:
            public_index_hits = scan_public_index_row(args.public_index_row, known.public_hash)
        string_index_hits = string_index_hits_for_public_hits(args, public_index_hits)
        return print_lookup(
            compact_kind,
            rows,
            public_index_hits=public_index_hits,
            metadata_list_hits=metadata_hits_for_kind(args, compact_kind),
            kind_table_hits=kind_table_hits_for_kind(args, compact_kind),
            string_index_hits=string_index_hits,
            string_row_analysis=string_row_analysis_for_hits(args, string_index_hits),
            investment_row_analysis=investment_analysis_for_known(args, known, compact_kind),
        )
    if args.lookup_public_hash is not None:
        public_hash = args.lookup_public_hash & 0xFFFFFFFF
        public_index_hits = None
        if args.public_index_row is not None:
            public_index_hits = scan_public_index_row(args.public_index_row, public_hash)
        string_index_hits = string_index_hits_for_public_hits(args, public_index_hits)
        kind_table_hits = kind_table_hits_for_public_hash(args, public_hash)
        if kind_table_hits:
            compact_kind = kind_table_hits[0].compact_kind
            known = KNOWN_BY_KIND.get(compact_kind)
            return print_lookup(
                compact_kind,
                rows,
                public_index_hits=public_index_hits,
                metadata_list_hits=metadata_hits_for_kind(args, compact_kind),
                kind_table_hits=kind_table_hits,
                string_index_hits=string_index_hits,
                string_row_analysis=string_row_analysis_for_hits(args, string_index_hits),
                investment_row_analysis=investment_analysis_for_known(args, known, compact_kind)
                if known is not None
                else investment_analysis_for_public(args, public_hash, compact_kind),
            )
        if public_hash not in KNOWN_BY_PUBLIC_HASH:
            return print_public_hash_partial(
                public_hash,
                public_index_hits or [],
                known_public=KNOWN_PUBLIC_BY_HASH.get(public_hash),
                kind_table_hits=kind_table_hits,
                string_index_hits=string_index_hits,
                string_row_analysis=string_row_analysis_for_hits(args, string_index_hits),
                investment_row_analysis=investment_analysis_for_public(
                    args,
                    public_hash,
                    KNOWN_PUBLIC_BY_HASH.get(public_hash).compact_kind
                    if KNOWN_PUBLIC_BY_HASH.get(public_hash) is not None
                    else None,
                ),
            )
        compact_kind = KNOWN_BY_PUBLIC_HASH[public_hash]
        known = KNOWN_BY_KIND.get(compact_kind)
        return print_lookup(
            compact_kind,
            rows,
            public_index_hits=public_index_hits,
            metadata_list_hits=metadata_hits_for_kind(args, compact_kind),
            kind_table_hits=kind_table_hits_for_kind(args, compact_kind),
            string_index_hits=string_index_hits,
            string_row_analysis=string_row_analysis_for_hits(args, string_index_hits),
            investment_row_analysis=investment_analysis_for_known(args, known, compact_kind),
        )
    if args.lookup_investment_tag is not None:
        investment_tag = args.lookup_investment_tag & 0xFFFFFFFF
        public_index_hits = public_index_hits_for_investment_tag(args, investment_tag)
        string_index_hits = string_index_hits_for_public_hits(args, public_index_hits)
        kind_table_hits = kind_table_hits_for_row_tag(args, investment_tag)
        if not kind_table_hits and public_index_hits:
            kind_table_hits = kind_table_hits_for_public_hash(args, public_index_hits[0].public_hash)
        if kind_table_hits:
            compact_kind = kind_table_hits[0].compact_kind
            known = KNOWN_BY_KIND.get(compact_kind)
            public_hash = kind_table_hits[0].public_hash
            if not public_index_hits and args.public_index_row is not None:
                public_index_hits = scan_public_index_row(args.public_index_row, public_hash)
                string_index_hits = string_index_hits_for_public_hits(args, public_index_hits)
            return print_lookup(
                compact_kind,
                rows,
                public_index_hits=public_index_hits,
                metadata_list_hits=metadata_hits_for_kind(args, compact_kind),
                kind_table_hits=kind_table_hits,
                string_index_hits=string_index_hits,
                string_row_analysis=string_row_analysis_for_hits(args, string_index_hits),
                investment_row_analysis=investment_analysis_for_known(args, known, compact_kind)
                if known is not None
                else investment_analysis_for_public(args, public_hash, compact_kind),
            )
        if investment_tag not in KNOWN_BY_INVESTMENT_TAG:
            public_item = KNOWN_PUBLIC_BY_INVESTMENT_TAG.get(investment_tag)
            if public_item is not None:
                public_index_hits = []
                if args.public_index_row is not None:
                    public_index_hits = scan_public_index_row(args.public_index_row, public_item.public_hash)
                string_index_hits = string_index_hits_for_public_hits(args, public_index_hits)
                return print_public_hash_partial(
                    public_item.public_hash,
                    public_index_hits,
                    known_public=public_item,
                    kind_table_hits=kind_table_hits_for_public_hash(args, public_item.public_hash),
                    string_index_hits=string_index_hits,
                    string_row_analysis=string_row_analysis_for_hits(args, string_index_hits),
                    investment_row_analysis=investment_analysis_for_public(
                        args,
                        public_item.public_hash,
                        public_item.compact_kind,
                    ),
                )
            print(f"unknown investment-tag lookup: 0x{investment_tag:08x}", file=sys.stderr)
            return 1
        compact_kind = KNOWN_BY_INVESTMENT_TAG[investment_tag]
        known = KNOWN_BY_KIND.get(compact_kind)
        public_index_hits = None
        if args.public_index_row is not None and known is not None and known.public_hash is not None:
            public_index_hits = scan_public_index_row(args.public_index_row, known.public_hash)
        string_index_hits = string_index_hits_for_public_hits(args, public_index_hits)
        return print_lookup(
            compact_kind,
            rows,
            public_index_hits=public_index_hits,
            metadata_list_hits=metadata_hits_for_kind(args, compact_kind),
            kind_table_hits=kind_table_hits_for_kind(args, compact_kind),
            string_index_hits=string_index_hits,
            string_row_analysis=string_row_analysis_for_hits(args, string_index_hits),
            investment_row_analysis=investment_analysis_for_known(
                args,
                known,
                compact_kind,
            ),
        )
    if args.lookup_kind_row_tag is not None:
        row_tag = args.lookup_kind_row_tag & 0xFFFFFFFF
        kind_table_hits = kind_table_hits_for_row_tag(args, row_tag)
        if not kind_table_hits:
            print(f"kind row tag not found in active table: 0x{row_tag:08x}", file=sys.stderr)
            return 1
        compact_kind = kind_table_hits[0].compact_kind
        public_hash = kind_table_hits[0].public_hash
        public_index_hits = None
        if args.public_index_row is not None:
            public_index_hits = scan_public_index_row(args.public_index_row, public_hash)
        string_index_hits = string_index_hits_for_public_hits(args, public_index_hits)
        known = KNOWN_BY_KIND.get(compact_kind)
        return print_lookup(
            compact_kind,
            rows,
            public_index_hits=public_index_hits,
            metadata_list_hits=metadata_hits_for_kind(args, compact_kind),
            kind_table_hits=kind_table_hits,
            string_index_hits=string_index_hits,
            string_row_analysis=string_row_analysis_for_hits(args, string_index_hits),
            investment_row_analysis=investment_analysis_for_known(args, known, compact_kind)
            if known is not None
            else investment_analysis_for_public(args, public_hash, compact_kind),
        )
    if args.lookup_string_row_tag is not None:
        string_row_tag = args.lookup_string_row_tag & 0xFFFFFFFF
        string_index_hits = string_index_hits_for_tag(args, string_row_tag)
        if string_index_hits is None:
            print("--lookup-string-row-tag requires --item-string-index-row", file=sys.stderr)
            return 1
        if not string_index_hits:
            print(f"string row tag not found in item string index row: 0x{string_row_tag:08x}", file=sys.stderr)
            return 1
        emit_string_index_hits(string_index_hits)
        analysis = string_row_analysis_for_hits(args, string_index_hits)
        if analysis is not None:
            emit_string_row_analysis(analysis)
        return 0
    if args.lookup_compact_kind is not None:
        compact_kind = args.lookup_compact_kind & 0xFFFF
        kind_table_hits = kind_table_hits_for_kind(args, compact_kind)
        public_index_hits = None
        if kind_table_hits and args.public_index_row is not None:
            public_index_hits = scan_public_index_row(args.public_index_row, kind_table_hits[0].public_hash)
        string_index_hits = string_index_hits_for_public_hits(args, public_index_hits)
        return print_lookup(
            compact_kind,
            rows,
            public_index_hits=public_index_hits,
            metadata_list_hits=metadata_hits_for_kind(args, compact_kind),
            kind_table_hits=kind_table_hits,
            string_index_hits=string_index_hits,
            string_row_analysis=string_row_analysis_for_hits(args, string_index_hits),
            investment_row_analysis=investment_analysis_for_known(
                args,
                KNOWN_BY_KIND.get(compact_kind),
                compact_kind,
            ),
        )
    lookup_compact_tag = args.lookup_compact_tag
    resource_tag_lookup = False
    if args.lookup_resource_tag is not None:
        if lookup_compact_tag is not None and (lookup_compact_tag & 0xFFFFFFFF) != (args.lookup_resource_tag & 0xFFFFFFFF):
            print("--lookup-compact-tag and --lookup-resource-tag disagree", file=sys.stderr)
            return 1
        lookup_compact_tag = args.lookup_resource_tag
        resource_tag_lookup = True
    if lookup_compact_tag is not None:
        compact_tag = lookup_compact_tag & 0xFFFFFFFF
        if resource_tag_lookup and compact_tag & 0xFFFF0000 != 0x80AA0000:
            print(f"resource tag must be in the 0x80aaNNNN family: 0x{compact_tag:08x}", file=sys.stderr)
            return 1
        if compact_tag in KNOWN_BY_CANDIDATE_GLOBALS_TAG:
            compact_kind = KNOWN_BY_CANDIDATE_GLOBALS_TAG[compact_tag]
            kind_table_hits = kind_table_hits_for_kind(args, compact_kind)
            public_index_hits = None
            if kind_table_hits and args.public_index_row is not None:
                public_index_hits = scan_public_index_row(args.public_index_row, kind_table_hits[0].public_hash)
            string_index_hits = string_index_hits_for_public_hits(args, public_index_hits)
            return print_lookup(
                compact_kind,
                rows,
                public_index_hits=public_index_hits,
                metadata_list_hits=metadata_hits_for_kind(args, compact_kind),
                kind_table_hits=kind_table_hits,
                string_index_hits=string_index_hits,
                string_row_analysis=string_row_analysis_for_hits(args, string_index_hits),
                investment_row_analysis=investment_analysis_for_known(
                    args,
                    KNOWN_BY_KIND.get(compact_kind),
                    compact_kind,
                ),
                resource_tag_lookup=resource_tag_lookup,
            )
        if compact_tag & 0xFFFF0000 == 0x80AA0000:
            compact_kind = compact_tag & 0xFFFF
            kind_table_hits = kind_table_hits_for_kind(args, compact_kind)
            public_index_hits = None
            if kind_table_hits and args.public_index_row is not None:
                public_index_hits = scan_public_index_row(args.public_index_row, kind_table_hits[0].public_hash)
            string_index_hits = string_index_hits_for_public_hits(args, public_index_hits)
            return print_lookup(
                compact_kind,
                rows,
                public_index_hits=public_index_hits,
                metadata_list_hits=metadata_hits_for_kind(args, compact_kind),
                kind_table_hits=kind_table_hits,
                string_index_hits=string_index_hits,
                string_row_analysis=string_row_analysis_for_hits(args, string_index_hits),
                investment_row_analysis=investment_analysis_for_known(
                    args,
                    KNOWN_BY_KIND.get(compact_kind),
                    compact_kind,
                ),
                resource_tag_lookup=resource_tag_lookup,
            )
        print(f"unknown compact-tag lookup: 0x{compact_tag:08x}", file=sys.stderr)
        return 1
    if args.json:
        emit_json(rows)
    else:
        emit_markdown(rows, samples=args.samples)
    return 0


if __name__ == "__main__":
    sys.exit(main())
