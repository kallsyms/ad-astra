#!/usr/bin/env python3
"""Dump Destiny 1 client item-definition table entries through RPCS3 PINE.

This is a read-only helper for the current item-kind resolver work. Ghidra RE
now shows the late item-card tables consume normalized selector slots, not raw
BAP 0x0eb6ac38 `root.3` values such as 0x8e0e. This tool probes suspected
loaded table/cache paths for live UI diagnostics, but a hit is only evidence
for a loaded selector/metadata row. It is not a public-hash/name resolver and
must not be used to derive raw BAP item kinds without UI or packet proof.

The game must already be running far enough that the item UI path has loaded
the item-definition manager. The character inventory/details screen is the most
useful state.
"""

from __future__ import annotations

import argparse
from dataclasses import dataclass
import json
from pathlib import Path
import sys
from typing import Any


TOOLS_DIR = Path(__file__).resolve().parent
sys.path.insert(0, str(TOOLS_DIR))

from rpcs3ctl import DEFAULT_IPC_PORT, PineClient, parse_int  # noqa: E402


ITEM_MANAGER_PTR = 0x01899968
ITEM_MANAGER_ACTIVE_TAG_SLOT = 0x01899960
ITEM_TABLE_CACHE = 0x01AB5150
# Static init stores a lazy package object slot at +0 and a constructed flag at
# +8. The eventual child rows, such as 0x80a58003, are reached through package-
# manager resolution and must not be inferred by reading +8 as a pointer.
ITEM_TABLE_SECOND_LEVEL_CACHE = ITEM_TABLE_CACHE + 0x08
ITEM_METADATA_TABLE_CACHE_A = ITEM_TABLE_CACHE + 0xB8
ITEM_METADATA_TABLE_CACHE = ITEM_TABLE_CACHE + 0xBC
METADATA_TABLE_CACHES = (
    ("metadata_a", ITEM_METADATA_TABLE_CACHE_A),
    ("metadata_b", ITEM_METADATA_TABLE_CACHE),
)

STATIC_CACHE_WARNING = (
    "DAT_01ab5150+8 is a constructed flag in the lazy package object, not the "
    "0x80a58003 child row. Late tables are indexed by normalized selectors, "
    "not raw BAP item kinds."
)

MANAGER_TAG_FIELDS = (
    ("manager_tag", 0x00),
    ("primary_definition_table_tag", 0x20),
    ("metadata_table_tag_a", 0x188),
    ("metadata_table_tag_b", 0x190),
)

DEFAULT_KINDS = (0x0E0E, 0x0E17, 0x8E0E, 0x8E17)
POINTER_MIN = 0x10000
POINTER_MAX = 0x80000000


@dataclass(frozen=True)
class KindRange:
    start: int
    end: int


def read_bytes(client: PineClient, address: int, size: int) -> bytes:
    return bytes(client.read("read8", address + offset) for offset in range(size))


def read_words(client: PineClient, address: int, count: int) -> list[int]:
    return [client.read("read32", address + offset * 4) for offset in range(count)]


def safe_read32(client: PineClient, address: int) -> int | None:
    try:
        return client.read("read32", address)
    except Exception:  # noqa: BLE001 - diagnostic script should keep context.
        return None


def fmt_addr(value: int | None) -> str:
    if value is None:
        return "-"
    return f"0x{value:08x}"


def bounded_words(client: PineClient, address: int, count: int) -> list[int]:
    if not address or count <= 0:
        return []
    try:
        return read_words(client, address, count)
    except Exception:  # noqa: BLE001 - row may point at unloaded/invalid memory.
        return []


def printable_ascii(data: bytes) -> str:
    chars = []
    for byte in data:
        if 0x20 <= byte <= 0x7E:
            chars.append(chr(byte))
        elif byte in (0x09, 0x0A, 0x0D):
            chars.append(" ")
        else:
            chars.append(".")
    return "".join(chars)


def dump_definition_entry(client: PineClient, kind: int, *, words: int) -> dict[str, Any]:
    compact_kind = kind & 0xFFFF
    table_info = current_definition_table_info(client)
    table = table_info["lookup_table"] or 0
    count = table_info["table_count"]
    rel_array_offset = table_info["relative_array_offset"]
    entry_info = definition_entry_pointer(
        client,
        table,
        count,
        rel_array_offset,
        compact_kind,
    )
    entry_slot = entry_info["entry_slot"]
    entry_rel = entry_info["entry_relative_offset"]
    definition_ptr = entry_info["definition_ptr"]

    row_words = bounded_words(client, definition_ptr or 0, words)
    row_bytes = b""
    if definition_ptr and words:
        try:
            row_bytes = read_bytes(client, definition_ptr, min(words * 4, 0x80))
        except Exception:  # noqa: BLE001
            row_bytes = b""

    return {
        "compact_kind": compact_kind,
        "candidate_globals_tag": 0x80AA0000 | compact_kind,
        "table_cache": ITEM_TABLE_CACHE,
        "second_level_cache_addr": ITEM_TABLE_SECOND_LEVEL_CACHE,
        "second_level": table_info["second_level"],
        "constructed_flag_word": table_info["constructed_flag_word"],
        "lookup_table": table_info["lookup_table"],
        "table_count": count,
        "relative_array_offset": rel_array_offset,
        "entry_slot": entry_slot,
        "entry_relative_offset": entry_rel,
        "definition_ptr": definition_ptr,
        "definition_words": row_words,
        "definition_ascii_preview": printable_ascii(row_bytes) if row_bytes else "",
    }


def current_definition_table_info(client: PineClient) -> dict[str, int | None]:
    constructed_flag_word = safe_read32(client, ITEM_TABLE_SECOND_LEVEL_CACHE)
    return {
        "second_level": None,
        "constructed_flag_word": constructed_flag_word,
        "lookup_table": None,
        "table_count": None,
        "relative_array_offset": None,
    }


def definition_entry_pointer(
    client: PineClient,
    table: int,
    count: int | None,
    rel_array_offset: int | None,
    compact_kind: int,
) -> dict[str, int | None]:
    entry_slot = None
    entry_rel = None
    definition_ptr = None
    if table and count is not None and rel_array_offset is not None and compact_kind < count:
        entry_slot = table + rel_array_offset + compact_kind * 4 + 0x14
        entry_rel = safe_read32(client, entry_slot)
        if entry_rel:
            definition_ptr = (entry_slot + entry_rel) & 0xFFFFFFFF
    return {
        "entry_slot": entry_slot,
        "entry_relative_offset": entry_rel,
        "definition_ptr": definition_ptr,
    }


def dump_metadata_entry(
    client: PineClient,
    kind: int,
    *,
    table_name: str,
    table_cache_addr: int,
    words: int,
) -> dict[str, Any]:
    """Best-effort dump for the 0x002a66dc sibling table.

    RE notes currently identify a related metadata path indexed by the same
    normalized selector as the main item-card table. This only reports
    plausible direct-stride rows when the cache pointer is initialized; raw BAP
    values such as 0x8e0e are intentionally not considered valid table indices.
    """

    compact_kind = kind & 0xFFFF
    table = safe_read32(client, table_cache_addr)
    entry = None
    if table:
        entry = (table + compact_kind * 0x18) & 0xFFFFFFFF

    return {
        "compact_kind": compact_kind,
        "table_name": table_name,
        "metadata_cache_addr": table_cache_addr,
        "metadata_table": table,
        "entry_guess": entry,
        "entry_words": bounded_words(client, entry or 0, min(words, 6)),
    }


def is_pointer_like(value: int | None) -> bool:
    return value is not None and POINTER_MIN <= value < POINTER_MAX and value % 4 == 0


def read_word_window(client: PineClient, base: int, count: int) -> list[dict[str, int | None]]:
    rows = []
    if not base or count <= 0:
        return rows
    for index in range(count):
        address = (base + index * 4) & 0xFFFFFFFF
        rows.append({"address": address, "value": safe_read32(client, address)})
    return rows


def dump_manager_tag_fields(client: PineClient, manager_ptr: int | None) -> list[dict[str, int | str | None]]:
    if not is_pointer_like(manager_ptr):
        return []
    rows = []
    for name, offset in MANAGER_TAG_FIELDS:
        address = (int(manager_ptr) + offset) & 0xFFFFFFFF
        rows.append(
            {
                "name": name,
                "offset": offset,
                "address": address,
                "value": safe_read32(client, address),
            }
        )
    return rows


def parse_kind_range(text: str) -> KindRange:
    if ":" in text:
        left, right = text.split(":", 1)
    elif "-" in text:
        left, right = text.split("-", 1)
    else:
        value = parse_int(text) & 0xFFFF
        return KindRange(value, value + 1)
    start = parse_int(left) & 0xFFFF
    end = parse_int(right) & 0xFFFF
    if end <= start:
        raise argparse.ArgumentTypeError(
            f"range end must be greater than start: {text!r}"
        )
    return KindRange(start, end)


def parse_hex_bytes(text: str) -> bytes:
    normalized = text.strip().lower().replace("0x", "").replace(" ", "").replace("_", "")
    if len(normalized) % 2:
        raise argparse.ArgumentTypeError(f"hex byte pattern has odd length: {text!r}")
    try:
        return bytes.fromhex(normalized)
    except ValueError as exc:
        raise argparse.ArgumentTypeError(f"invalid hex byte pattern: {text!r}") from exc


def build_search_patterns(args: argparse.Namespace) -> list[dict[str, Any]]:
    patterns: list[dict[str, Any]] = []
    for word in args.search_word:
        value = word & 0xFFFFFFFF
        patterns.append(
            {
                "label": f"word_be_0x{value:08x}",
                "bytes": value.to_bytes(4, "big"),
            }
        )
        patterns.append(
            {
                "label": f"word_le_0x{value:08x}",
                "bytes": value.to_bytes(4, "little"),
            }
        )
    for raw in args.search_bytes:
        patterns.append({"label": f"bytes_{raw.hex()}", "bytes": raw})
    return patterns


def find_pattern_offsets(data: bytes, pattern: bytes) -> list[int]:
    hits = []
    start = 0
    while pattern:
        offset = data.find(pattern, start)
        if offset < 0:
            break
        hits.append(offset)
        start = offset + 1
    return hits


def dump_table_candidate(
    client: PineClient,
    source: str,
    source_addr: int,
    table: int,
    kinds: list[int],
    *,
    words: int,
) -> dict[str, Any] | None:
    count = safe_read32(client, table)
    rel_array_offset = safe_read32(client, table + 4)
    max_kind = max(kinds) if kinds else 0
    if count is None or rel_array_offset is None:
        return None
    if count <= max_kind or count > 0x20000:
        return None
    if rel_array_offset < 0x08 or rel_array_offset > 0x200000:
        return None

    entries = []
    plausible = False
    for kind in kinds:
        entry_slot = (table + rel_array_offset + (kind & 0xFFFF) * 4 + 0x14) & 0xFFFFFFFF
        entry_rel = safe_read32(client, entry_slot)
        definition_ptr = None
        row_words: list[int] = []
        if entry_rel is not None and entry_rel != 0:
            definition_ptr = (entry_slot + entry_rel) & 0xFFFFFFFF
            row_words = bounded_words(client, definition_ptr, words)
            if row_words:
                plausible = True
        entries.append(
            {
                "compact_kind": kind & 0xFFFF,
                "entry_slot": entry_slot,
                "entry_relative_offset": entry_rel,
                "definition_ptr": definition_ptr,
                "definition_words": row_words,
            }
        )
    if not plausible:
        return None

    return {
        "source": source,
        "source_addr": source_addr,
        "table": table,
        "table_count": count,
        "relative_array_offset": rel_array_offset,
        "entries": entries,
    }


def scan_definition_tables(client: PineClient, kinds: list[int], *, words: int) -> list[dict[str, Any]]:
    manager_ptr = safe_read32(client, ITEM_MANAGER_PTR)
    cache_root = safe_read32(client, ITEM_TABLE_CACHE)
    scan_roots = [
        ("static_cache", ITEM_TABLE_CACHE, 0x80),
    ]
    if is_pointer_like(manager_ptr):
        scan_roots.append(("manager", manager_ptr or 0, 0x100))
    if is_pointer_like(cache_root):
        scan_roots.append(("cache_root", cache_root or 0, 0x100))

    candidates = []
    seen_tables: set[int] = set()
    for source, base, count in scan_roots:
        for row in read_word_window(client, base, count):
            value = row["value"]
            if not is_pointer_like(value):
                continue
            for table in (value, (value + 4) & 0xFFFFFFFF):
                if table in seen_tables:
                    continue
                seen_tables.add(table)
                candidate = dump_table_candidate(
                    client,
                    source,
                    int(row["address"]),
                    int(table),
                    kinds,
                    words=words,
                )
                if candidate is not None:
                    candidates.append(candidate)
    return candidates


def iter_scan_kinds(ranges: list[KindRange]) -> list[int]:
    kinds: list[int] = []
    seen: set[int] = set()
    for kind_range in ranges:
        for kind in range(kind_range.start, kind_range.end):
            compact_kind = kind & 0xFFFF
            if compact_kind in seen:
                continue
            seen.add(compact_kind)
            kinds.append(compact_kind)
    return kinds


def scan_definition_rows(
    client: PineClient,
    ranges: list[KindRange],
    patterns: list[dict[str, Any]],
    *,
    row_bytes: int,
    max_hits: int,
) -> dict[str, Any]:
    table_info = current_definition_table_info(client)
    table = table_info["lookup_table"] or 0
    count = table_info["table_count"]
    rel_array_offset = table_info["relative_array_offset"]
    hits: list[dict[str, Any]] = []
    scanned = 0
    resolved = 0

    if not table or count is None or rel_array_offset is None:
        return {
            "table": table_info,
            "requested_kinds": len(iter_scan_kinds(ranges)),
            "scanned": scanned,
            "resolved": resolved,
            "hits": hits,
            "error": "definition table cache is not initialized",
        }

    for compact_kind in iter_scan_kinds(ranges):
        if compact_kind >= count:
            continue
        scanned += 1
        entry_info = definition_entry_pointer(
            client,
            table,
            count,
            rel_array_offset,
            compact_kind,
        )
        definition_ptr = entry_info["definition_ptr"]
        if not definition_ptr:
            continue
        data = b""
        try:
            data = read_bytes(client, definition_ptr, row_bytes)
        except Exception:  # noqa: BLE001 - row may point near an unmapped boundary.
            continue
        resolved += 1
        pattern_hits = []
        for pattern in patterns:
            offsets = find_pattern_offsets(data, pattern["bytes"])
            if offsets:
                pattern_hits.append({"label": pattern["label"], "offsets": offsets})
        if not pattern_hits:
            continue
        hits.append(
            {
                "compact_kind": compact_kind,
                "candidate_globals_tag": 0x80AA0000 | compact_kind,
                **entry_info,
                "pattern_hits": pattern_hits,
            }
        )
        if max_hits and len(hits) >= max_hits:
            break

    return {
        "table": table_info,
        "requested_kinds": len(iter_scan_kinds(ranges)),
        "scanned": scanned,
        "resolved": resolved,
        "row_bytes": row_bytes,
        "hits": hits,
    }


def scan_metadata_rows(
    client: PineClient,
    ranges: list[KindRange],
    patterns: list[dict[str, Any]],
    *,
    table_name: str,
    table_cache_addr: int,
    row_bytes: int,
    max_hits: int,
) -> dict[str, Any]:
    table = safe_read32(client, table_cache_addr)
    hits: list[dict[str, Any]] = []
    scanned = 0
    resolved = 0
    if not table:
        return {
            "table_name": table_name,
            "table_cache_addr": table_cache_addr,
            "table": table,
            "requested_kinds": len(iter_scan_kinds(ranges)),
            "scanned": scanned,
            "resolved": resolved,
            "hits": hits,
            "error": "metadata table cache is not initialized",
        }
    for compact_kind in iter_scan_kinds(ranges):
        scanned += 1
        entry = (table + compact_kind * 0x18) & 0xFFFFFFFF
        try:
            if entry % 4 == 0 and row_bytes % 4 == 0:
                data = b"".join(
                    word.to_bytes(4, "big")
                    for word in read_words(client, entry, row_bytes // 4)
                )
            else:
                data = read_bytes(client, entry, row_bytes)
        except Exception:  # noqa: BLE001
            continue
        resolved += 1
        pattern_hits = []
        for pattern in patterns:
            offsets = find_pattern_offsets(data, pattern["bytes"])
            if offsets:
                pattern_hits.append({"label": pattern["label"], "offsets": offsets})
        if not pattern_hits:
            continue
        hits.append(
            {
                "compact_kind": compact_kind,
                "candidate_globals_tag": 0x80AA0000 | compact_kind,
                "entry": entry,
                "pattern_hits": pattern_hits,
            }
        )
        if max_hits and len(hits) >= max_hits:
            break
    return {
        "table_name": table_name,
        "table_cache_addr": table_cache_addr,
        "table": table,
        "requested_kinds": len(iter_scan_kinds(ranges)),
        "scanned": scanned,
        "resolved": resolved,
        "row_bytes": row_bytes,
        "hits": hits,
    }


def dump_metadata_rows(
    client: PineClient,
    ranges: list[KindRange],
    *,
    words: int,
) -> list[dict[str, Any]]:
    rows: list[dict[str, Any]] = []
    for table_name, table_cache_addr in METADATA_TABLE_CACHES:
        table = safe_read32(client, table_cache_addr)
        table_rows = []
        if table:
            for compact_kind in iter_scan_kinds(ranges):
                entry = (table + compact_kind * 0x18) & 0xFFFFFFFF
                table_rows.append(
                    {
                        "compact_kind": compact_kind,
                        "candidate_globals_tag": 0x80AA0000 | compact_kind,
                        "entry": entry,
                        "words": bounded_words(client, entry, min(words, 6)),
                    }
                )
        rows.append(
            {
                "table_name": table_name,
                "table_cache_addr": table_cache_addr,
                "table": table,
                "rows": table_rows,
            }
        )
    return rows


def build_report(args: argparse.Namespace) -> dict[str, Any]:
    client = PineClient(args.port, timeout=args.timeout)
    status = client.status()
    kinds = [kind & 0xFFFF for kind in args.kind]
    manager_ptr = safe_read32(client, ITEM_MANAGER_PTR)
    report = {
        "pine": status,
        "manager": {
            "manager_ptr_addr": ITEM_MANAGER_PTR,
            "manager_ptr": manager_ptr,
            "active_tag_slot": ITEM_MANAGER_ACTIVE_TAG_SLOT,
            "active_tag": safe_read32(client, ITEM_MANAGER_ACTIVE_TAG_SLOT),
            "table_cache": ITEM_TABLE_CACHE,
            "cache_root": safe_read32(client, ITEM_TABLE_CACHE),
            "constructed_flag_word": safe_read32(client, ITEM_TABLE_SECOND_LEVEL_CACHE),
            "metadata_table_a": safe_read32(client, ITEM_METADATA_TABLE_CACHE_A),
            "metadata_table_b": safe_read32(client, ITEM_METADATA_TABLE_CACHE),
            "static_cache_warning": STATIC_CACHE_WARNING,
            "manager_tag_fields": dump_manager_tag_fields(client, manager_ptr),
        },
        "definition_entries": [
            dump_definition_entry(client, kind, words=args.words) for kind in kinds
        ],
        "metadata_entries": [
            dump_metadata_entry(
                client,
                kind,
                table_name=table_name,
                table_cache_addr=table_cache_addr,
                words=args.words,
            )
            for table_name, table_cache_addr in METADATA_TABLE_CACHES
            for kind in kinds
        ],
    }
    if args.scan_tables:
        report["table_candidates"] = scan_definition_tables(client, kinds, words=args.words)
    patterns = build_search_patterns(args)
    if args.scan_kind_range:
        if not patterns:
            raise ValueError("--scan-kind-range requires --search-word or --search-bytes")
        report["definition_scan"] = scan_definition_rows(
            client,
            args.scan_kind_range,
            patterns,
            row_bytes=args.scan_row_bytes,
            max_hits=args.scan_max_hits,
        )
        if args.scan_metadata:
            report["metadata_scan"] = [
                scan_metadata_rows(
                    client,
                    args.scan_kind_range,
                    patterns,
                    table_name=table_name,
                    table_cache_addr=table_cache_addr,
                    row_bytes=args.scan_metadata_row_bytes,
                    max_hits=args.scan_max_hits,
                )
                for table_name, table_cache_addr in METADATA_TABLE_CACHES
            ]
    if args.dump_metadata_range:
        report["metadata_range_dump"] = dump_metadata_rows(
            client,
            args.dump_metadata_range,
            words=args.words,
        )
    return report


def emit_text(report: dict[str, Any]) -> None:
    manager = report["manager"]
    print(f"pine={report['pine']['status']}")
    print(f"warning={manager['static_cache_warning']}")
    print(
        "manager "
        f"ptr={fmt_addr(manager['manager_ptr'])} "
        f"active_tag={fmt_addr(manager['active_tag'])} "
        f"cache_root={fmt_addr(manager['cache_root'])} "
        f"constructed_flag_word={fmt_addr(manager['constructed_flag_word'])} "
        f"metadata_table_a={fmt_addr(manager['metadata_table_a'])} "
        f"metadata_table_b={fmt_addr(manager['metadata_table_b'])}"
    )
    for field in manager["manager_tag_fields"]:
        print(
            f"manager_field {field['name']} "
            f"offset=0x{field['offset']:x} "
            f"address={fmt_addr(field['address'])} "
            f"value={fmt_addr(field['value'])}"
        )
    for entry in report["definition_entries"]:
        print(
            f"kind=0x{entry['compact_kind']:04x} "
            f"candidate_tag=0x{entry['candidate_globals_tag']:08x} "
            f"table={fmt_addr(entry['lookup_table'])} "
            f"count={entry['table_count']} "
            f"slot={fmt_addr(entry['entry_slot'])} "
            f"rel={fmt_addr(entry['entry_relative_offset'])} "
            f"definition={fmt_addr(entry['definition_ptr'])}"
        )
        if entry["definition_words"]:
            words = " ".join(f"{word:08x}" for word in entry["definition_words"])
            print(f"  words={words}")
        if entry["definition_ascii_preview"]:
            print(f"  ascii={entry['definition_ascii_preview']}")
    for entry in report["metadata_entries"]:
        print(
            f"metadata kind=0x{entry['compact_kind']:04x} "
            f"name={entry['table_name']} "
            f"table={fmt_addr(entry['metadata_table'])} "
            f"entry_guess={fmt_addr(entry['entry_guess'])}"
        )
        if entry["entry_words"]:
            words = " ".join(f"{word:08x}" for word in entry["entry_words"])
            print(f"  words={words}")
    for candidate in report.get("table_candidates", []):
        print(
            f"candidate source={candidate['source']} "
            f"source_addr={fmt_addr(candidate['source_addr'])} "
            f"table={fmt_addr(candidate['table'])} "
            f"count={candidate['table_count']} "
            f"rel_array=0x{candidate['relative_array_offset']:x}"
        )
        for entry in candidate["entries"]:
            print(
                f"  kind=0x{entry['compact_kind']:04x} "
                f"slot={fmt_addr(entry['entry_slot'])} "
                f"rel={fmt_addr(entry['entry_relative_offset'])} "
                f"definition={fmt_addr(entry['definition_ptr'])}"
            )
            if entry["definition_words"]:
                words = " ".join(f"{word:08x}" for word in entry["definition_words"])
                print(f"    words={words}")
    if "definition_scan" in report:
        scan = report["definition_scan"]
        error = f" error={scan['error']}" if "error" in scan else ""
        print(
            "definition_scan "
            f"requested={scan['requested_kinds']} "
            f"scanned={scan['scanned']} "
            f"resolved={scan['resolved']} "
            f"hits={len(scan['hits'])}{error}"
        )
        for hit in scan["hits"]:
            print(
                f"  kind=0x{hit['compact_kind']:04x} "
                f"candidate_tag=0x{hit['candidate_globals_tag']:08x} "
                f"definition={fmt_addr(hit['definition_ptr'])} "
                f"slot={fmt_addr(hit['entry_slot'])}"
            )
            for pattern_hit in hit["pattern_hits"]:
                offsets = ",".join(f"0x{offset:x}" for offset in pattern_hit["offsets"])
                print(f"    {pattern_hit['label']} offsets={offsets}")
    if "metadata_scan" in report:
        scans = report["metadata_scan"]
        if isinstance(scans, dict):
            scans = [scans]
        for scan in scans:
            error = f" error={scan['error']}" if "error" in scan else ""
            print(
                "metadata_scan "
                f"name={scan['table_name']} "
                f"requested={scan['requested_kinds']} "
                f"scanned={scan['scanned']} "
                f"resolved={scan['resolved']} "
                f"hits={len(scan['hits'])}{error}"
            )
            for hit in scan["hits"]:
                print(
                    f"  kind=0x{hit['compact_kind']:04x} "
                    f"candidate_tag=0x{hit['candidate_globals_tag']:08x} "
                    f"entry={fmt_addr(hit['entry'])}"
                )
                for pattern_hit in hit["pattern_hits"]:
                    offsets = ",".join(f"0x{offset:x}" for offset in pattern_hit["offsets"])
                    print(f"    {pattern_hit['label']} offsets={offsets}")
    if "metadata_range_dump" in report:
        for table_dump in report["metadata_range_dump"]:
            print(
                "metadata_range "
                f"name={table_dump['table_name']} "
                f"table={fmt_addr(table_dump['table'])} "
                f"rows={len(table_dump['rows'])}"
            )
            for row in table_dump["rows"]:
                words = " ".join(f"{word:08x}" for word in row["words"])
                print(
                    f"  kind=0x{row['compact_kind']:04x} "
                    f"candidate_tag=0x{row['candidate_globals_tag']:08x} "
                    f"entry={fmt_addr(row['entry'])} "
                    f"words={words}"
                )


def parse_args() -> argparse.Namespace:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument(
        "--kind",
        type=parse_int,
        action="append",
        default=[],
        help=(
            "selector/raw-kind candidate to probe; raw BAP values such as "
            "0x8e0e are diagnostic only and are not direct table indices"
        ),
    )
    parser.add_argument("--port", type=int, default=DEFAULT_IPC_PORT, help="PINE IPC port")
    parser.add_argument("--timeout", type=float, default=1.0, help="PINE socket timeout")
    parser.add_argument("--words", type=int, default=16, help="32-bit words to dump per row")
    parser.add_argument(
        "--scan-tables",
        action="store_true",
        help="scan manager/cache pointer blocks for plausible selector relative-offset tables",
    )
    parser.add_argument(
        "--scan-kind-range",
        action="append",
        type=parse_kind_range,
        default=[],
        metavar="START:END",
        help="scan definition rows for selector candidates in [START, END), e.g. 0x0000:0x0200",
    )
    parser.add_argument(
        "--scan-row-bytes",
        type=parse_int,
        default=0x200,
        help="bytes to read from each resolved definition row during --scan-kind-range",
    )
    parser.add_argument(
        "--scan-metadata",
        action="store_true",
        help="also scan the 0x002a66dc metadata table for the same kind range",
    )
    parser.add_argument(
        "--scan-metadata-row-bytes",
        type=parse_int,
        default=0x18,
        help="bytes to read from each metadata row during --scan-metadata",
    )
    parser.add_argument(
        "--dump-metadata-range",
        action="append",
        type=parse_kind_range,
        default=[],
        metavar="START:END",
        help="dump direct 0x18-stride metadata rows from both metadata caches",
    )
    parser.add_argument(
        "--scan-max-hits",
        type=int,
        default=64,
        help="stop each scan after this many matching kinds; use 0 for no limit",
    )
    parser.add_argument(
        "--search-word",
        type=parse_int,
        action="append",
        default=[],
        help="32-bit word to search for in both endian forms during --scan-kind-range",
    )
    parser.add_argument(
        "--search-bytes",
        type=parse_hex_bytes,
        action="append",
        default=[],
        help="raw byte pattern to search for during --scan-kind-range",
    )
    parser.add_argument("--json", action="store_true", help="emit JSON")
    args = parser.parse_args()
    if not args.kind:
        args.kind = list(DEFAULT_KINDS)
    return args


def main() -> int:
    args = parse_args()
    try:
        report = build_report(args)
    except FileNotFoundError as exc:
        print(f"PINE socket not found: {exc}", file=sys.stderr)
        return 2
    except ConnectionRefusedError as exc:
        print(f"PINE connection refused: {exc}", file=sys.stderr)
        return 2
    except Exception as exc:  # noqa: BLE001 - diagnostic command
        print(f"failed to read item definition tables: {exc}", file=sys.stderr)
        return 1
    if args.json:
        print(json.dumps(report, indent=2, sort_keys=True))
    else:
        emit_text(report)
    return 0


if __name__ == "__main__":
    sys.exit(main())
