#!/usr/bin/env python3
"""Supplement the Go AST roster with auditable script/schema source coverage.

This collector does not infer enum membership or gameplay semantics. JavaScript
is tokenized exhaustively (including dynamic-property expressions) rather than
claiming that a lexical match proves a declaration. Python uses the native AST.
"""
from __future__ import annotations

import argparse
import ast
import collections
import hashlib
import json
from pathlib import Path
import re


JS_TOKEN = re.compile(
    r"(?P<space>\s+)|(?P<comment>//[^\n]*|/\*[\s\S]*?\*/)"
    r"|(?P<string>\"(?:\\.|[^\"\\])*\"|'(?:\\.|[^'\\])*')"
    r"|(?P<template>`(?:\\.|[^`\\])*`)"
    r"|(?P<identifier>[$A-Za-z_][$\w]*)"
    r"|(?P<number>0[xX][0-9a-fA-F]+|(?:\d+(?:\.\d*)?|\.\d+)(?:[eE][+-]?\d+)?)"
    r"|(?P<punct>.)",
    re.DOTALL,
)


def identifier(language, path, kind, owner, name, line, column):
    parts = [language, path, kind, owner, name, str(line), str(column)]
    return "sym_" + hashlib.sha256("|".join(parts).encode()).hexdigest()[:24]


def base_row(language, path, kind, name, line, column, owner=""):
    return {
        "id": identifier(language, path, kind, owner, name, line, column),
        "language": language,
        "kind": kind,
        "location": {"file": path, "line": line, "column": column},
        "owner": owner,
        "name": name,
        "status": "unreviewed",
    }


def python_rows(path, text):
    tree = ast.parse(text, filename=path)
    source_lines = text.splitlines(keepends=True)

    def source_segment(node):
        start, end = node.lineno - 1, node.end_lineno - 1
        if start == end:
            return source_lines[start][node.col_offset:node.end_col_offset]
        return (source_lines[start][node.col_offset:]
                + "".join(source_lines[start + 1:end])
                + source_lines[end][:node.end_col_offset])
    parents = {}
    for parent in ast.walk(tree):
        for child in ast.iter_child_nodes(parent):
            parents[child] = parent
    for node in ast.walk(tree):
        owner_parts = []
        parent = parents.get(node)
        while parent is not None:
            if isinstance(parent, (ast.FunctionDef, ast.AsyncFunctionDef, ast.ClassDef)):
                owner_parts.append(parent.name)
            parent = parents.get(parent)
        owner = ".".join(reversed(owner_parts))
        kind, name, value = None, None, None
        if isinstance(node, ast.Attribute):
            kind, name = "attribute_reference", node.attr
        elif isinstance(node, ast.Name) and isinstance(node.ctx, ast.Store):
            kind, name = "binding", node.id
        elif isinstance(node, ast.Constant) and isinstance(node.value, str):
            kind, name = "string_literal", node.value
            parent = parents.get(node)
            if isinstance(parent, ast.Dict) and node in parent.keys:
                kind = "dictionary_key"
            elif isinstance(parent, ast.Subscript) and parent.slice is node:
                kind = "property_reference"
        elif isinstance(node, ast.Constant) and isinstance(node.value, (int, float, bool)):
            kind, name, value = "scalar_literal", repr(node.value), node.value
        if kind is not None:
            row = base_row("python", path, kind, name, node.lineno, node.col_offset + 1, owner)
            row["expression"] = source_segment(node)
            if value is not None:
                row["value"] = value
            yield row


def javascript_rows(path, text):
    # Every noncomment character belongs to a token. String/template bodies and
    # regex bodies are retained verbatim; computed names remain unresolved.
    line, column = 1, 1
    for match in JS_TOKEN.finditer(text):
        token = match.group()
        kind = match.lastgroup
        if kind not in {"space", "comment", "punct"}:
            row = base_row("javascript", path, kind + "_token", token, line, column)
            row["extraction"] = "lexical_exhaustive_requires_semantic_review"
            row["context"] = text[max(0, match.start() - 55): min(len(text), match.end() + 55)]
            yield row
        count = token.count("\n")
        if count:
            line += count
            column = len(token.rsplit("\n", 1)[1]) + 1
        else:
            column += len(token)


def json_rows(path, text, content_sink=None, domain_sink=None):
    value = json.loads(text)
    fields = {}

    def walk(item, pointer, exact_pointer):
        if isinstance(item, dict):
            for key, child in item.items():
                content_key = bool(re.fullmatch(r"(?:0x)?[0-9a-fA-F]{6,}|-?\d+", key))
                normalized = "{content_id}" if content_key else key
                child_pointer = pointer + "/" + normalized.replace("~", "~0").replace("/", "~1")
                exact_child = exact_pointer + "/" + key.replace("~", "~0").replace("/", "~1")
                if content_key and content_sink is not None:
                    content = base_row("json", path, "content_identity", key, 0, 0, exact_pointer)
                    content["json_pointer"] = exact_child
                    content["field_pointer_pattern"] = child_pointer
                    content["location"].update(line=None, column=None, qualification="Exact JSON pointer; content identity, not a semantic field")
                    content_sink(content)
                row = fields.setdefault(child_pointer, {
                    **base_row("json", path, "content_identity_key" if content_key else "object_key", normalized, 0, 0, pointer),
                    "json_pointer_pattern": child_pointer,
                    "occurrences": 0,
                    "value_types": set(),
                    "scalar_values": set(),
                })
                row["occurrences"] += 1
                row["value_types"].add(type(child).__name__)
                if child is None or isinstance(child, (str, int, float, bool)):
                    row["scalar_values"].add(json.dumps(child, sort_keys=True))
                walk(child, child_pointer, exact_child)
        elif isinstance(item, list):
            for index, child in enumerate(item):
                walk(child, pointer + "/[*]", exact_pointer + "/" + str(index))

    walk(value, "", "")
    for row in fields.values():
        values = sorted(row["scalar_values"])
        if domain_sink is not None:
            domain_sink({"source_id": row["id"], "language": "json", "file": path,
                         "json_pointer_pattern": row["json_pointer_pattern"], "occurrences": row["occurrences"],
                         "scalar_value_count": len(values), "scalar_values": [json.loads(v) for v in values],
                         "qualification": "Complete observed scalar domain in this exact source file; values may be content identities, thresholds or data rather than semantic enums."})
        row["scalar_value_count"] = len(values)
        row["scalar_values"] = [json.loads(v) for v in values[:64]]
        row["scalar_values_truncated"] = len(values) > 64
        row["value_types"] = sorted(row["value_types"])
        row["location"]["line"] = None
        row["location"]["column"] = None
        row["location"]["qualification"] = "JSON pointer pattern; arrays collapsed; repeat count retained"
        yield row


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--source-root", type=Path, required=True)
    parser.add_argument("--manifest", type=Path, required=True)
    parser.add_argument("--output-dir", type=Path, required=True)
    parser.add_argument("--json-domains-only", action="store_true", help="Process JSON files only; preserve full scalar domains and exact content-key occurrences alongside key patterns")
    args = parser.parse_args()
    manifest = json.loads(args.manifest.read_text())
    args.output_dir.mkdir(parents=True, exist_ok=True)
    coverage, totals = [], collections.Counter()
    production = (args.output_dir / "script-schema-symbols.jsonl").open("w")
    tests = (args.output_dir / "script-schema-test-symbols.jsonl").open("w")
    content = (args.output_dir / "script-schema-content-identities.jsonl").open("w")
    domains = (args.output_dir / "script-schema-scalar-domains.jsonl").open("w")
    collectors = {".py": python_rows, ".js": javascript_rows, ".json": json_rows}
    for file in manifest["files"]:
        path = file["path"]
        suffix = Path(path).suffix
        if suffix not in collectors:
            continue
        if args.json_domains_only and suffix != ".json":
            continue
        test = "/testdata/" in path or "/tests/" in path or Path(path).name.startswith("test_")
        report = {"path": path, "sha256": file["sha256"], "bytes": file["bytes"], "test": test, "symbols": 0}
        report["role"] = "gameplay_candidate" if path.startswith(("internal/", "v2/")) else "tooling_review_required"
        try:
            text = (args.source_root / path).read_text()
            if suffix == ".json":
                def emit_content(row):
                    row["test"] = test
                    content.write(json.dumps(row, ensure_ascii=False) + "\n")

                def emit_domain(row):
                    row["test"] = test
                    domains.write(json.dumps(row, ensure_ascii=False) + "\n")

                rows = json_rows(path, text, emit_content, emit_domain)
            else:
                rows = collectors[suffix](path, text)
            for row in rows:
                row["test"] = test
                (tests if test else production).write(json.dumps(row, ensure_ascii=False) + "\n")
                report["symbols"] += 1
                totals[row["kind"]] += 1
            report["extraction"] = "native_ast" if suffix == ".py" else "json_tree" if suffix == ".json" else "lexical_exhaustive"
        except (SyntaxError, ValueError, UnicodeError) as error:
            report["parse_error"] = str(error)
        coverage.append(report)
    production.close()
    tests.close()
    content.close()
    domains.close()
    (args.output_dir / "script-schema-file-coverage.json").write_text(json.dumps(coverage, indent=2) + "\n")
    summary = {"files": len(coverage), "rows": sum(totals.values()), "kinds": dict(totals), "errors": [r for r in coverage if "parse_error" in r], "limits": ["JavaScript tokens include every identifier/literal; semantic properties, enums, regex/template interpretation and dynamic names require lane review", "Python attribute/binding/key/literal ASTs are overinclusive tooling candidates, not claims of gameplay relevance", "JSON scalar value samples are capped at64; counts and source hashes permit exhaustive enum follow-up", "Numeric/hex JSON keys are separately identified as content identity candidates", "JSON duplicate keys follow JSON decoder last-key semantics; malformed files retain errors"]}
    (args.output_dir / "script-schema-summary.json").write_text(json.dumps(summary, indent=2) + "\n")
    print(json.dumps({"files": len(coverage), "rows": sum(totals.values()), "parse_errors": len(summary["errors"])}))


if __name__ == "__main__":
    main()
