#!/usr/bin/env python3
"""Query flattened Bungie generated-type dumps under resources/types.

The dumps contain three useful kinds of evidence:

* enum/type names paired with 32-bit FNV1 name hashes;
* enum values paired with 32-bit FNV1 value hashes;
* methods or persisted structures flattened into typed leaf paths.

This tool deliberately calls the files "related-build" data.  A matching
name hash is useful cross-title evidence, but complex class handles and layouts
must not be assumed to be identical to Destiny 1 without independent proof.
"""

from __future__ import annotations

import argparse
import json
import re
from collections import OrderedDict
from dataclasses import dataclass
from pathlib import Path
from typing import Iterable


DEFAULT_TYPES_DIR = Path("resources/types")


def parse_hash(text: str) -> int | None:
    cleaned = text.strip().lower()
    if cleaned.startswith("0x"):
        cleaned = cleaned[2:]
    if not re.fullmatch(r"[0-9a-f]{1,8}", cleaned):
        return None
    return int(cleaned, 16)


def fnv1(text: str) -> int:
    value = 0x811C9DC5
    for byte in text.encode("utf-8"):
        value = ((value * 0x01000193) & 0xFFFFFFFF) ^ byte
    return value


def normalize_path(path: str) -> str:
    return re.sub(r"\[\d+\]", "[*]", path)


@dataclass(frozen=True)
class SourceDocument:
    path: Path
    data: dict


def load_documents(types_dir: Path) -> list[SourceDocument]:
    paths = sorted(types_dir.glob("*.json"))
    if not paths:
        raise SystemExit(f"no JSON type dumps found under {types_dir}")
    return [SourceDocument(path, json.loads(path.read_text())) for path in paths]


def iter_explicit_names(doc: SourceDocument) -> Iterable[tuple[int, str, str]]:
    for enum in doc.data.get("Enums", []):
        yield int(enum["NameHash"], 16), enum["Name"], "enum/type"
        for value in enum.get("Values", []):
            yield int(value["Hash"]) & 0xFFFFFFFF, value["Name"], enum["Name"]
    for method in doc.data.get("Methods", []):
        yield int(method["MethodHash"], 16), method["Name"], "method/type"


def command_summary(docs: list[SourceDocument]) -> None:
    all_pairs: set[tuple[int, str]] = set()
    for doc in docs:
        enums = doc.data.get("Enums", [])
        methods = doc.data.get("Methods", [])
        leaves = sum(
            len(method.get("RequestParams", []))
            + len(method.get("ResponseParams", []))
            for method in methods
        )
        values = sum(len(enum.get("Values", [])) for enum in enums)
        print(
            f"{doc.path}: enums={len(enums)} enum_values={values} "
            f"methods_or_types={len(methods)} flattened_leaves={leaves}"
        )
        all_pairs.update((hash_value, name) for hash_value, name, _ in iter_explicit_names(doc))
    print(f"unique explicit hash/name pairs={len(all_pairs)}")


def command_lookup(docs: list[SourceDocument], query: str) -> None:
    query_hash = parse_hash(query)
    pattern = None if query_hash is not None else re.compile(query, re.IGNORECASE)
    found = False

    for doc in docs:
        for hash_value, name, owner in iter_explicit_names(doc):
            if query_hash is not None:
                matches = hash_value == query_hash
            else:
                assert pattern is not None
                matches = pattern.search(name) is not None
            if matches:
                found = True
                print(f"{doc.path.name}: 0x{hash_value:08x} {name} [{owner}]")

        for method in doc.data.get("Methods", []):
            method_matches = False
            if query_hash is not None:
                handles = (
                    method.get("RequestHash"),
                    method.get("ResponseHash"),
                )
                method_matches = any(
                    handle is not None and int(handle, 16) == query_hash
                    for handle in handles
                )
            else:
                assert pattern is not None
                method_matches = pattern.search(method["Name"]) is not None

            for side in ("RequestParams", "ResponseParams"):
                for leaf in method.get(side, []):
                    if query_hash is not None:
                        leaf_matches = int(leaf["ClassHash"], 16) == query_hash
                    else:
                        assert pattern is not None
                        leaf_matches = (
                            pattern.search(leaf["FieldPath"]) is not None
                            or pattern.search(leaf["FieldPathSecondary"]) is not None
                        )
                    if leaf_matches:
                        found = True
                        print(
                            f"{doc.path.name}: {method['Name']} {side} "
                            f"{leaf['FieldPath']} secondary={leaf['FieldPathSecondary']} "
                            f"class={leaf['ClassHash']} bytes={leaf['ByteLength']} "
                            f"bit={leaf['BitflagIndex']}"
                        )
            if method_matches and query_hash is not None:
                found = True
                print(
                    f"{doc.path.name}: {method['Name']} request={method.get('RequestHash')} "
                    f"response={method.get('ResponseHash')}"
                )

    if query_hash is None:
        calculated = fnv1(query)
        print(f"FNV1({query!r}) = 0x{calculated:08x}")
    if not found:
        raise SystemExit("no matching explicit name, handle, method, or field path")


def find_methods(docs: list[SourceDocument], query: str) -> list[tuple[SourceDocument, dict]]:
    query_hash = parse_hash(query)
    matches: list[tuple[SourceDocument, dict]] = []
    for doc in docs:
        for method in doc.data.get("Methods", []):
            if query_hash is not None:
                matched = int(method["MethodHash"], 16) == query_hash
            else:
                matched = query.lower() in method["Name"].lower()
            if matched:
                matches.append((doc, method))
    return matches


def print_method_side(method: dict, side: str, *, use_secondary: bool) -> None:
    leaves = method.get(side, [])
    print(f"  {side}: leaves={len(leaves)}")
    grouped: OrderedDict[tuple[str, str, int, int], int] = OrderedDict()
    path_key = "FieldPathSecondary" if use_secondary else "FieldPath"
    for leaf in leaves:
        key = (
            normalize_path(leaf[path_key]),
            leaf["ClassHash"],
            int(leaf["ByteLength"]),
            int(leaf["BitflagIndex"]),
        )
        grouped[key] = grouped.get(key, 0) + 1
    for (path, class_hash, byte_length, bit_index), count in grouped.items():
        repeated = f" x{count}" if count > 1 else ""
        print(
            f"    {path} class={class_hash} bytes={byte_length} "
            f"bit={bit_index}{repeated}"
        )


def command_method(docs: list[SourceDocument], query: str, *, use_secondary: bool) -> None:
    matches = find_methods(docs, query)
    if not matches:
        raise SystemExit("no matching method/type layout")
    for doc, method in matches:
        print(
            f"{doc.path.name}: {method['Name']} method_hash={method['MethodHash']} "
            f"ws_index={method.get('WSIndex')} request={method.get('RequestHash')} "
            f"response={method.get('ResponseHash')}"
        )
        print_method_side(method, "RequestParams", use_secondary=use_secondary)
        print_method_side(method, "ResponseParams", use_secondary=use_secondary)


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--types-dir", type=Path, default=DEFAULT_TYPES_DIR)
    subparsers = parser.add_subparsers(dest="command", required=True)

    subparsers.add_parser("summary")

    lookup = subparsers.add_parser("lookup")
    lookup.add_argument("query", help="hex hash/handle or case-insensitive regex")

    method = subparsers.add_parser("method")
    method.add_argument("query", help="method/type name substring or FNV1 hash")
    method.add_argument(
        "--secondary",
        action="store_true",
        help="show semantic secondary paths instead of numeric array indices",
    )

    args = parser.parse_args()
    documents = load_documents(args.types_dir)
    if args.command == "summary":
        command_summary(documents)
    elif args.command == "lookup":
        command_lookup(documents, args.query)
    elif args.command == "method":
        command_method(documents, args.query, use_secondary=args.secondary)


if __name__ == "__main__":
    main()
