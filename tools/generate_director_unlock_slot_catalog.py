#!/usr/bin/env python3
"""Generate evidence-qualified names for selected-character unlock slots.

The active PS3 investment rows contain no display names.  This tool joins the
selected-character source map to the active Director compound-expression and
Activity-node tables, then uses a local Bungie world manifest only to label
the public hashes consumed by those rows and other manifest flag references.

The Go output is server metadata.  The Markdown output is the human-readable
catalog and records unresolved runtime IDs which belong to some other source
scope (or whose mapping has not yet been found).
"""

from __future__ import annotations

import argparse
import dataclasses
import hashlib
import json
import sqlite3
import struct
import subprocess
from collections import defaultdict
from pathlib import Path
from typing import Any, Iterable, Iterator


SOURCE_COUNT_OFFSET = 0x51C0
SOURCE_RECORDS_OFFSET = 0x51D0
SOURCE_RECORD_SIZE = 8
SOURCE_EXPECTED_COUNT = 1628
SOURCE_EXPECTED_SHA256 = (
    "c94b217f8b694a821863a0bfb18df2889437d2621bc225627d92c6470eb32a95"
)

EXPRESSION_COUNT_OFFSET = 0x1C
EXPRESSION_INDEX_OFFSET = 0x50
EXPRESSION_INDEX_SIZE = 12
EXPRESSION_EXPECTED_COUNT = 144
EXPRESSION_EXPECTED_SHA256 = (
    "cf85c5f7e09e25f6d975d7b4df2e48337c27fd60780dd771febe8fa9394952d6"
)

NODE_COUNT_OFFSET = 0x04
NODE_INDEX_OFFSET = 0x70
NODE_INDEX_SIZE = 8
NODE_EXPECTED_COUNT = 338
NODE_EXPECTED_SHA256 = (
    "9081ce0817fb51efaa5f6c8bcf2fa96bd2864e6768c704f043dc765c0c10ed48"
)

MANIFEST_EXPECTED_SHA256 = (
    "3ce3f398ff6f5b209e7690565bdfd6859f7dbb1e1ea3754dcd70984a3a4ee262"
)
MANIFEST_VERSION = "88857.20.11.05.1145-2"

GROUP_REFS_EXPECTED_COUNT = 22
GROUP_REFS_SET_SHA256 = (
    "ef5787bbcaf659a295146ae3651223542b846df1596e8168e227f678d0ca6539"
)

OPERAND_OPCODES = {1, 10, 11}
UNARY_OPCODES = {2, 21}
BINARY_OPCODES = set(range(3, 21)) - {10, 11}


@dataclasses.dataclass(frozen=True)
class SourceFlag:
    slot: int
    public_hash: int
    runtime_id: int


@dataclasses.dataclass(frozen=True, order=True)
class Usage:
    kind: str
    description: str
    evidence: str


def be16(data: bytes, offset: int) -> int:
    require_bounds(data, offset, 2)
    return struct.unpack_from(">H", data, offset)[0]


def be32(data: bytes, offset: int) -> int:
    require_bounds(data, offset, 4)
    return struct.unpack_from(">I", data, offset)[0]


def require_bounds(data: bytes, offset: int, size: int) -> None:
    if offset < 0 or offset + size > len(data):
        raise ValueError(
            f"range {offset:#x}..{offset + size:#x} exceeds {len(data):#x}-byte row"
        )


def read_verified(path: Path, expected_sha256: str, description: str) -> bytes:
    data = path.read_bytes()
    actual = hashlib.sha256(data).hexdigest()
    if actual != expected_sha256:
        raise SystemExit(
            f"{description} SHA-256 {actual} is not expected {expected_sha256}"
        )
    return data


def load_source_flags(path: Path) -> tuple[list[SourceFlag], dict[int, SourceFlag], dict[int, SourceFlag]]:
    data = read_verified(path, SOURCE_EXPECTED_SHA256, "source-map row")
    count = be32(data, SOURCE_COUNT_OFFSET)
    if count != SOURCE_EXPECTED_COUNT:
        raise SystemExit(f"source-map count {count}, expected {SOURCE_EXPECTED_COUNT}")
    flags: list[SourceFlag] = []
    by_hash: dict[int, SourceFlag] = {}
    by_runtime: dict[int, SourceFlag] = {}
    for slot in range(count):
        offset = SOURCE_RECORDS_OFFSET + slot * SOURCE_RECORD_SIZE
        public_hash, runtime_id, reserved = struct.unpack_from(">IHH", data, offset)
        if reserved != 0:
            raise SystemExit(f"source slot {slot} reserved field is {reserved:#x}")
        flag = SourceFlag(slot, public_hash, runtime_id)
        if public_hash in by_hash:
            raise SystemExit(f"duplicate source public hash {public_hash:#010x}")
        if runtime_id in by_runtime:
            raise SystemExit(f"duplicate source runtime ID {runtime_id:#06x}")
        flags.append(flag)
        by_hash[public_hash] = flag
        by_runtime[runtime_id] = flag
    return flags, by_hash, by_runtime


def parse_compound_expressions(
    path: Path,
) -> tuple[list[tuple[int, int, list[tuple[int, int]]]], str]:
    data = read_verified(path, EXPRESSION_EXPECTED_SHA256, "compound-expression row")
    count = be32(data, EXPRESSION_COUNT_OFFSET)
    if count != EXPRESSION_EXPECTED_COUNT:
        raise SystemExit(f"expression count {count}, expected {EXPRESSION_EXPECTED_COUNT}")
    expressions: list[tuple[int, int, list[tuple[int, int]]]] = []
    for index in range(count):
        record = EXPRESSION_INDEX_OFFSET + index * EXPRESSION_INDEX_SIZE
        step_count = be32(data, record)
        expression = record + 4 + be32(data, record + 4)
        expression_hash = be32(data, record + 8)
        if be32(data, expression) != step_count:
            raise SystemExit(
                f"expression {index} index count {step_count} disagrees with inline count "
                f"{be32(data, expression)}"
            )
        steps: list[tuple[int, int]] = []
        depth = 0
        for step_index in range(step_count):
            offset = expression + 0x10 + step_index * 8
            require_bounds(data, offset, 8)
            opcode = data[offset]
            reserved = data[offset + 1 : offset + 4]
            operand = be32(data, offset + 4)
            if reserved != b"\x00\x00\x00":
                raise SystemExit(
                    f"expression {index} step {step_index} has reserved bytes {reserved.hex()}"
                )
            if opcode in OPERAND_OPCODES:
                depth += 1
            elif opcode in UNARY_OPCODES:
                if depth < 1:
                    raise SystemExit(f"expression {index} underflows at unary step {step_index}")
            elif opcode in BINARY_OPCODES:
                if depth < 2:
                    raise SystemExit(f"expression {index} underflows at binary step {step_index}")
                depth -= 1
            else:
                raise SystemExit(f"expression {index} has unknown opcode {opcode}")
            steps.append((opcode, operand))
        if step_count and depth != 1:
            raise SystemExit(f"expression {index} ends at stack depth {depth}, expected 1")
        expressions.append((index, expression_hash, steps))
    return expressions, hashlib.sha256(data).hexdigest()


def parse_node_requirements(
    path: Path,
) -> tuple[list[tuple[int, int, int, int, int]], str]:
    data = read_verified(path, NODE_EXPECTED_SHA256, "Activity-node row")
    count = be32(data, NODE_COUNT_OFFSET)
    if count != NODE_EXPECTED_COUNT:
        raise SystemExit(f"node count {count}, expected {NODE_EXPECTED_COUNT}")
    requirements: list[tuple[int, int, int, int, int]] = []
    for short_id in range(count):
        record = NODE_INDEX_OFFSET + short_id * NODE_INDEX_SIZE
        public_node_hash = be32(data, record)
        node = record + 4 + be32(data, record + 4)
        if be32(data, node) != public_node_hash:
            raise SystemExit(
                f"node {short_id:#06x} resolves to hash {be32(data, node):#010x}, "
                f"expected {public_node_hash:#010x}"
            )
        list_relative = be32(data, node + 0x28)
        if list_relative == 0:
            continue
        requirement_list = node + list_relative
        requirement_count = be32(data, requirement_list + 0x28)
        records_relative = be32(data, requirement_list + 0x2C)
        records = requirement_list + 0x28 + records_relative + 0x14
        for requirement_index in range(requirement_count):
            offset = records + requirement_index * 8
            require_bounds(data, offset, 8)
            selector, runtime_a, runtime_b = struct.unpack_from(">IHH", data, offset)
            requirements.append(
                (short_id, public_node_hash, selector, runtime_a, runtime_b)
            )
    return requirements, hashlib.sha256(data).hexdigest()


def parse_director_group_expressions(
    directory: Path,
) -> list[tuple[int, int, int, list[tuple[int, int]]]]:
    files = sorted(directory.glob("*.bin"))
    digest = hashlib.sha256()
    for path in files:
        digest.update(path.name.encode())
        digest.update(b"\0")
        digest.update(hashlib.sha256(path.read_bytes()).digest())
    if len(files) != GROUP_REFS_EXPECTED_COUNT or digest.hexdigest() != GROUP_REFS_SET_SHA256:
        raise SystemExit(
            f"Director group-ref set has {len(files)} rows and digest {digest.hexdigest()}, "
            f"expected {GROUP_REFS_EXPECTED_COUNT} rows and {GROUP_REFS_SET_SHA256}"
        )
    expressions: list[tuple[int, int, int, list[tuple[int, int]]]] = []
    for path in files:
        try:
            row_tag = int(path.name[:8], 16)
        except ValueError as error:
            raise SystemExit(f"cannot read tag from group-ref filename {path.name}") from error
        data = path.read_bytes()
        if be32(data, 0) != len(data):
            raise SystemExit(
                f"group-ref {path.name} declares {be32(data, 0)} bytes, has {len(data)}"
            )
        child_count = be32(data, 4)
        if be32(data, 0x10) != child_count:
            raise SystemExit(f"group-ref {path.name} has inconsistent child counts")
        for child_index in range(child_count):
            record = 0x20 + child_index * 12
            step_count = be32(data, record)
            relative = be32(data, record + 4)
            target_tag = be32(data, record + 8)
            if step_count == 0:
                if relative != 0:
                    raise SystemExit(
                        f"group-ref {path.name} child {child_index} has no steps but pointer {relative:#x}"
                    )
                continue
            expression = record + 4 + relative
            if be32(data, expression) != step_count:
                raise SystemExit(
                    f"group-ref {path.name} child {child_index} count mismatch"
                )
            if be32(data, expression + 4) != 0x80801776:
                raise SystemExit(
                    f"group-ref {path.name} child {child_index} has unexpected step type "
                    f"{be32(data, expression + 4):#010x}"
                )
            steps: list[tuple[int, int]] = []
            depth = 0
            for step_index in range(step_count):
                offset = expression + 0x10 + step_index * 8
                require_bounds(data, offset, 8)
                opcode = data[offset]
                reserved = data[offset + 1 : offset + 4]
                operand = be32(data, offset + 4)
                if reserved != b"\x00\x00\x00":
                    raise SystemExit(
                        f"group-ref {path.name} child {child_index} step {step_index} "
                        f"has reserved bytes {reserved.hex()}"
                    )
                if opcode in OPERAND_OPCODES:
                    depth += 1
                elif opcode in UNARY_OPCODES:
                    if depth < 1:
                        raise SystemExit(
                            f"group-ref {path.name} child {child_index} unary underflow"
                        )
                elif opcode in BINARY_OPCODES:
                    if depth < 2:
                        raise SystemExit(
                            f"group-ref {path.name} child {child_index} binary underflow"
                        )
                    depth -= 1
                else:
                    raise SystemExit(
                        f"group-ref {path.name} child {child_index} unknown opcode {opcode}"
                    )
                steps.append((opcode, operand))
            if depth != 1:
                raise SystemExit(
                    f"group-ref {path.name} child {child_index} ends at depth {depth}"
                )
            expressions.append((row_tag, child_index, target_tag, steps))
    return expressions


def load_manifest(path: Path) -> tuple[
    sqlite3.Connection,
    list[dict[str, Any]],
    dict[int, dict[str, Any]],
    dict[int, dict[str, Any]],
    dict[int, list[str]],
]:
    actual = hashlib.sha256(path.read_bytes()).hexdigest()
    if actual != MANIFEST_EXPECTED_SHA256:
        raise SystemExit(f"manifest SHA-256 {actual} is not expected {MANIFEST_EXPECTED_SHA256}")
    connection = sqlite3.connect(f"file:{path}?mode=ro", uri=True)
    books = load_json_table(connection, "DestinyDirectorBookDefinition")
    bundles = {
        int(row.get("bundleHash", row.get("hash"))): row
        for row in load_json_table(connection, "DestinyActivityBundleDefinition")
        if row.get("bundleHash", row.get("hash")) is not None
    }
    activities = {
        int(row.get("activityHash", row.get("hash"))): row
        for row in load_json_table(connection, "DestinyActivityDefinition")
        if row.get("activityHash", row.get("hash")) is not None
    }
    bundle_contexts: dict[int, list[str]] = defaultdict(list)
    for book in books:
        book_name = clean_text(book.get("bookName")) or "Director overview"
        for node in book.get("nodes", []):
            override = clean_text(node.get("overrideDisplayName"))
            for bundle_hash in node.get("activityBundleHashes", []):
                bundle = bundles.get(int(bundle_hash), {})
                activity_name = override or clean_text(bundle.get("activityName"))
                context = book_name
                if activity_name and activity_name != book_name:
                    context += f" / {activity_name}"
                if context not in bundle_contexts[int(bundle_hash)]:
                    bundle_contexts[int(bundle_hash)].append(context)
    for bundle_hash, bundle in bundles.items():
        activity_name = clean_text(bundle.get("activityName"))
        if activity_name and not bundle_contexts[bundle_hash]:
            bundle_contexts[bundle_hash].append(activity_name)
    for activity_hash, activity in activities.items():
        activity_name = clean_text(activity.get("activityName"))
        if activity_name and not bundle_contexts[activity_hash]:
            bundle_contexts[activity_hash].append(activity_name)
    return connection, books, bundles, activities, bundle_contexts


def load_json_table(connection: sqlite3.Connection, table: str) -> list[dict[str, Any]]:
    quoted = '"' + table.replace('"', '""') + '"'
    rows: list[dict[str, Any]] = []
    for (raw,) in connection.execute(f"SELECT json FROM {quoted}"):
        if raw is None:
            continue
        value = json.loads(raw)
        if isinstance(value, dict):
            rows.append(value)
    return rows


def clean_text(value: Any) -> str:
    if not isinstance(value, str):
        return ""
    return " ".join(value.split()).strip()


def manifest_definition_name(table: str, definition: dict[str, Any]) -> str:
    preferred = (
        "bookName",
        "activityName",
        "destinationName",
        "placeName",
        "itemName",
        "questlineName",
        "vendorName",
        "objectiveDescription",
        "progressDescription",
        "statName",
        "displayName",
        "name",
    )
    for key in preferred:
        text = clean_text(definition.get(key))
        if text:
            return text
    display_properties = definition.get("displayProperties")
    if isinstance(display_properties, dict):
        text = clean_text(display_properties.get("name"))
        if text:
            return text
    definition_hash = definition.get("hash")
    short_table = table.removeprefix("Destiny").removesuffix("Definition")
    if isinstance(definition_hash, int):
        return f"unnamed {short_table} {definition_hash & 0xFFFFFFFF:#010x}"
    return f"unnamed {short_table}"


def iter_flag_values(value: Any, path: tuple[str, ...] = ()) -> Iterator[tuple[str, int]]:
    if isinstance(value, dict):
        for key, child in value.items():
            yield from iter_flag_values(child, path + (str(key),))
        return
    if isinstance(value, list):
        for index, child in enumerate(value):
            yield from iter_flag_values(child, path + (f"[{index}]",))
        return
    if isinstance(value, bool) or not isinstance(value, int):
        return
    named_path = [part for part in path if not part.startswith("[")]
    if any("flag" in part.lower() for part in named_path):
        yield format_json_path(path), value & 0xFFFFFFFF


def format_json_path(path: Iterable[str]) -> str:
    out = ""
    for part in path:
        if part.startswith("["):
            out += part
        else:
            out += ("." if out else "") + part
    return out


def collect_manifest_flag_usages(
    connection: sqlite3.Connection,
    by_hash: dict[int, SourceFlag],
    usages: dict[int, set[Usage]],
) -> tuple[int, int]:
    tables = [
        row[0]
        for row in connection.execute(
            "SELECT name FROM sqlite_master "
            "WHERE type='table' AND name LIKE 'Destiny%Definition' ORDER BY name"
        )
    ]
    scanned_rows = 0
    matched_references = 0
    excluded = {"DestinyDirectorBookDefinition", "DestinyUnlockFlagDefinition"}
    for table in tables:
        if table in excluded:
            continue
        columns = {
            row[1] for row in connection.execute(f'PRAGMA table_info("{table}")')
        }
        if "json" not in columns:
            continue
        short_table = table.removeprefix("Destiny").removesuffix("Definition")
        for definition in load_json_table(connection, table):
            scanned_rows += 1
            name = manifest_definition_name(table, definition)
            definition_hash = definition.get("hash")
            hash_text = (
                f"0x{definition_hash & 0xFFFFFFFF:08x}"
                if isinstance(definition_hash, int)
                else "no hash"
            )
            for json_path, public_hash in iter_flag_values(definition):
                flag = by_hash.get(public_hash)
                if flag is None:
                    continue
                matched_references += 1
                usages[flag.slot].add(
                    Usage(
                        "public_manifest_flag_reference",
                        f'{short_table} "{name}" ({json_path.rsplit(".", 1)[-1]})',
                        f"Bungie manifest {table} {hash_text} at {json_path}",
                    )
                )
    return scanned_rows, matched_references


def add_director_book_usages(
    books: list[dict[str, Any]],
    by_hash: dict[int, SourceFlag],
    usages: dict[int, set[Usage]],
) -> None:
    for book in books:
        book_name = clean_text(book.get("bookName")) or "Director overview"
        book_hash = int(book.get("bookHash", book.get("hash", 0))) & 0xFFFFFFFF
        expression = book.get("isVisibleExpression", {})
        for step_index, step in enumerate(expression.get("steps", [])):
            if not isinstance(step, dict) or step.get("stepOperator") != 1:
                continue
            public_hash = step.get("flagHash")
            if not isinstance(public_hash, int):
                continue
            flag = by_hash.get(public_hash & 0xFFFFFFFF)
            if flag is None:
                continue
            usages[flag.slot].add(
                Usage(
                    "public_director_book_visibility",
                    f"{book_name} book visibility",
                    f"Bungie DestinyDirectorBookDefinition 0x{book_hash:08x} "
                    f"isVisibleExpression step {step_index}, value {step.get('value')}",
                )
            )


def add_compound_usages(
    expressions: list[tuple[int, int, list[tuple[int, int]]]],
    by_runtime: dict[int, SourceFlag],
    usages: dict[int, set[Usage]],
    unresolved: dict[int, set[str]],
) -> None:
    for index, expression_hash, steps in expressions:
        for step_index, (opcode, operand) in enumerate(steps):
            if opcode != 1:
                continue
            runtime_id = operand & 0xFFFF
            description = f"Director compound expression {index} (0x{expression_hash:08x})"
            evidence = (
                f"active 0x80a5f219 expression {index} step {step_index}, "
                f"runtime flag 0x{runtime_id:04x}"
            )
            flag = by_runtime.get(runtime_id)
            if flag is None:
                unresolved[runtime_id].add(f"{description}, step {step_index}")
                continue
            usages[flag.slot].add(
                Usage("active_director_compound_expression", description, evidence)
            )


def add_director_group_usages(
    expressions: list[tuple[int, int, int, list[tuple[int, int]]]],
    by_runtime: dict[int, SourceFlag],
    usages: dict[int, set[Usage]],
    unresolved: dict[int, set[str]],
) -> None:
    for row_tag, child_index, target_tag, steps in expressions:
        for step_index, (opcode, operand) in enumerate(steps):
            if opcode != 1:
                continue
            runtime_id = operand & 0xFFFF
            description = (
                f"Director group 0x{row_tag:08x} child 0x{target_tag:08x} expression"
            )
            evidence = (
                f"active 0x80801e7b row 0x{row_tag:08x}, child {child_index}, "
                f"step {step_index}, runtime flag 0x{runtime_id:04x}"
            )
            flag = by_runtime.get(runtime_id)
            if flag is None:
                unresolved[runtime_id].add(description + f", step {step_index}")
                continue
            usages[flag.slot].add(
                Usage("active_director_group_expression", description, evidence)
            )


def add_node_usages(
    requirements: list[tuple[int, int, int, int, int]],
    by_runtime: dict[int, SourceFlag],
    bundle_contexts: dict[int, list[str]],
    bundles: dict[int, dict[str, Any]],
    activities: dict[int, dict[str, Any]],
    usages: dict[int, set[Usage]],
    unresolved: dict[int, set[str]],
) -> None:
    for short_id, public_hash, selector, runtime_a, runtime_b in requirements:
        contexts = bundle_contexts.get(public_hash, [])
        if not contexts:
            bundle = bundles.get(public_hash, {})
            activity = activities.get(public_hash, {})
            activity_name = clean_text(bundle.get("activityName")) or clean_text(
                activity.get("activityName")
            )
            contexts = [activity_name] if activity_name else [f"public node 0x{public_hash:08x}"]
        context = " | ".join(contexts)
        description = f"Director node 0x{short_id:04x}: {context}"
        for operand_name, runtime_id in (("A", runtime_a), ("B", runtime_b)):
            if runtime_id == 0xFFFF:
                continue
            evidence = (
                f"active 0x80a60d9f node 0x{short_id:04x} / public hash "
                f"0x{public_hash:08x}, selector 0x{selector:08x}, operand {operand_name}, "
                f"runtime flag 0x{runtime_id:04x}"
            )
            flag = by_runtime.get(runtime_id)
            if flag is None:
                unresolved[runtime_id].add(description + f", operand {operand_name}")
                continue
            usages[flag.slot].add(
                Usage("active_director_node_requirement", description, evidence)
            )


def derived_name(slot_usages: Iterable[Usage]) -> str:
    priority = {
        "public_director_book_visibility": 0,
        "active_director_node_requirement": 1,
        "public_manifest_flag_reference": 2,
        "active_director_group_expression": 3,
        "active_director_compound_expression": 4,
    }
    ordered = sorted(
        slot_usages,
        key=lambda usage: (priority.get(usage.kind, 99), usage.description, usage.evidence),
    )
    descriptions: list[str] = []
    for usage in ordered:
        if usage.description not in descriptions:
            descriptions.append(usage.description)
    selected = descriptions[:3]
    if len(descriptions) > len(selected):
        selected.append(f"+{len(descriptions) - len(selected)} more consumers")
    return "; ".join(selected)


def go_string(value: str) -> str:
    return json.dumps(value, ensure_ascii=True)


def write_go(path: Path, usages: dict[int, set[Usage]]) -> None:
    lines = [
        "// Code generated by tools/generate_director_unlock_slot_catalog.py; DO NOT EDIT.",
        "",
        "package investment",
        "",
        "var unlockFlagUsageCatalog = map[int]unlockFlagCatalogEntry{",
    ]
    for slot in sorted(usages):
        slot_usages = sorted(usages[slot])
        lines.append(f"\t{slot}: {{")
        lines.append(f"\t\tName: {go_string(derived_name(slot_usages))},")
        lines.append("\t\tUsages: []UnlockFlagUsage{")
        for usage in slot_usages:
            lines.extend(
                [
                    "\t\t\t{",
                    f"\t\t\t\tKind: {go_string(usage.kind)},",
                    f"\t\t\t\tDescription: {go_string(usage.description)},",
                    f"\t\t\t\tEvidence: {go_string(usage.evidence)},",
                    "\t\t\t},",
                ]
            )
        lines.extend(["\t\t},", "\t},"])
    lines.extend(["}", ""])
    path.write_text("\n".join(lines))
    subprocess.run(["gofmt", "-w", str(path)], check=True)


def escape_markdown(value: str) -> str:
    return value.replace("|", "\\|").replace("\n", " ")


def usage_kind_counts(slot_usages: Iterable[Usage]) -> str:
    labels = {
        "public_director_book_visibility": "book visibility",
        "active_director_node_requirement": "node requirement",
        "public_manifest_flag_reference": "manifest reference",
        "active_director_group_expression": "group expression",
        "active_director_compound_expression": "compound expression",
    }
    counts: dict[str, int] = defaultdict(int)
    for usage in slot_usages:
        counts[labels.get(usage.kind, usage.kind)] += 1
    return ", ".join(f"{kind} x{count}" for kind, count in sorted(counts.items()))


def write_markdown(
    path: Path,
    flags: list[SourceFlag],
    usages: dict[int, set[Usage]],
    unresolved: dict[int, set[str]],
    expression_count: int,
    group_expression_count: int,
    requirement_count: int,
    scanned_manifest_rows: int,
    matched_manifest_references: int,
) -> None:
    by_slot = {flag.slot: flag for flag in flags}
    lines = [
        "# Director And Unlock-Flag Slot Catalog",
        "",
        "This is a generated, evidence-qualified naming catalog for the active Destiny 1.24 PS3 selected-character unlock source. The package source rows contain no canonical names. Each derived name below means only **used by this known consumer**; it is not yet a claim that the slot exclusively controls that feature.",
        "",
        f"The catalog labels **{len(usages)} of {len(flags)}** selected-character source slots: every mapped runtime flag referenced by the {expression_count} active Director compound expressions and {group_expression_count} inline Director group expressions, every mapped runtime flag in the {requirement_count} active Activity-node simple-requirement records, and every selected-character public flag referenced through a flag-named field in the checked public manifest.",
        "",
        "## Inputs And Coverage",
        "",
        f"- Active source map: `0x80a5f249`, SHA-256 `{SOURCE_EXPECTED_SHA256}`.",
        f"- Active compound-expression row: `0x80a5f219`, SHA-256 `{EXPRESSION_EXPECTED_SHA256}`.",
        f"- Active Director group-ref rows: {GROUP_REFS_EXPECTED_COUNT} `0x80801e7b` rows, normalized set SHA-256 `{GROUP_REFS_SET_SHA256}`.",
        f"- Active Activity-node row: `0x80a60d9f`, SHA-256 `{NODE_EXPECTED_SHA256}`.",
        f"- Bungie world manifest version `{MANIFEST_VERSION}`, SHA-256 `{MANIFEST_EXPECTED_SHA256}`; scanned {scanned_manifest_rows} definition rows and found {matched_manifest_references} matching flag references outside the bare unlock-definition table.",
        "- Public manifest names are labels for hashes used by the active PS3 rows, not proof that the public expression is byte-identical to the active package expression.",
        "",
        "Regenerate this file and the server-side catalog with `tools/generate_director_unlock_slot_catalog.py`; the exact command is documented in `tools/README.md`.",
        "",
        "## Named Source Slots",
        "",
        "| Source slot | Public hash | Runtime ID | Derived name / used by | Evidence classes |",
        "| ---: | ---: | ---: | --- | --- |",
    ]
    for slot in sorted(usages):
        flag = by_slot[slot]
        slot_usages = usages[slot]
        lines.append(
            f"| {slot} | `0x{flag.public_hash:08x}` | `0x{flag.runtime_id:04x}` | "
            f"{escape_markdown(derived_name(slot_usages))} | "
            f"{escape_markdown(usage_kind_counts(slot_usages))} |"
        )
    lines.extend(
        [
            "",
            "The authenticated Sandbox API returns the complete per-slot `usages` list, including exact expression indices/hashes, node short IDs/public hashes, manifest definition hashes, and JSON field paths. Use `GET /Sandbox/unlock_flags?used_only=true` for only the rows in this table, or `q=<text>` to search the derived names and usage evidence.",
            "",
            "## Runtime IDs Without A Selected-Character Slot Join",
            "",
            "These runtime IDs are used by the active Director rows but do not occur in the selected-character source mapping. They likely come from an account/profile/other merged source, or their source bridge has not been identified. They are listed so the expression audit does not silently drop them.",
            "",
        ]
    )
    if unresolved:
        lines.extend(
            [
                "| Runtime ID | Used by |",
                "| ---: | --- |",
            ]
        )
        for runtime_id in sorted(unresolved):
            contexts = "; ".join(sorted(unresolved[runtime_id]))
            lines.append(f"| `0x{runtime_id:04x}` | {escape_markdown(contexts)} |")
    else:
        lines.append("None in the checked rows.")
    lines.append("")
    path.write_text("\n".join(lines))


def main() -> None:
    parser = argparse.ArgumentParser()
    parser.add_argument("source_map", type=Path, help="active extracted 0x80a5f249 row")
    parser.add_argument("compound_expressions", type=Path, help="active extracted 0x80a5f219 row")
    parser.add_argument("director_group_refs", type=Path, help="directory of active 0x80801e7b rows")
    parser.add_argument("activity_nodes", type=Path, help="active extracted 0x80a60d9f row")
    parser.add_argument("manifest", type=Path, help="local Bungie world manifest SQLite DB")
    parser.add_argument("go_output", type=Path, help="generated Go catalog")
    parser.add_argument("markdown_output", type=Path, help="generated Markdown catalog")
    args = parser.parse_args()

    flags, by_hash, by_runtime = load_source_flags(args.source_map)
    expressions, _ = parse_compound_expressions(args.compound_expressions)
    group_expressions = parse_director_group_expressions(args.director_group_refs)
    requirements, _ = parse_node_requirements(args.activity_nodes)
    connection, books, bundles, activities, bundle_contexts = load_manifest(args.manifest)
    usages: dict[int, set[Usage]] = defaultdict(set)
    unresolved: dict[int, set[str]] = defaultdict(set)
    try:
        add_director_book_usages(books, by_hash, usages)
        add_compound_usages(expressions, by_runtime, usages, unresolved)
        add_director_group_usages(
            group_expressions, by_runtime, usages, unresolved
        )
        add_node_usages(
            requirements,
            by_runtime,
            bundle_contexts,
            bundles,
            activities,
            usages,
            unresolved,
        )
        scanned_rows, matched_references = collect_manifest_flag_usages(
            connection, by_hash, usages
        )
    finally:
        connection.close()

    args.go_output.parent.mkdir(parents=True, exist_ok=True)
    args.markdown_output.parent.mkdir(parents=True, exist_ok=True)
    write_go(args.go_output, usages)
    write_markdown(
        args.markdown_output,
        flags,
        usages,
        unresolved,
        len(expressions),
        len(group_expressions),
        len(requirements),
        scanned_rows,
        matched_references,
    )
    print(
        f"wrote {len(usages)} named source slots, {sum(map(len, usages.values()))} usages, "
        f"and {len(unresolved)} unresolved runtime IDs"
    )


if __name__ == "__main__":
    main()
