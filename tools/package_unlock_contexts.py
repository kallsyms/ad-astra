#!/usr/bin/env python3
"""Trace native unlock operands through typed expressions to their consumers.

This is an offline research exporter, not an unlock policy or state editor.
It keeps reads, unresolved action operands, scalar IDs, and persistent source scopes
separate. Public manifest names label installed identities, not runtime rules.
"""

import argparse
from collections import Counter, defaultdict
import gzip
import hashlib
import json
from pathlib import Path
import sqlite3

from generate_director_unlock_slot_catalog import (
    EXPRESSION_EXPECTED_SHA256,
    MANIFEST_EXPECTED_SHA256,
    NODE_EXPECTED_SHA256,
    SOURCE_EXPECTED_SHA256,
    load_json_table,
    parse_compound_expressions,
    read_verified,
)
from package_director_groups import expression, groups, objective_unlocks, source_flags
from package_sensor_catalog import array, word
from package_vendor_quest_rules import vendor_rows


SCALAR_EXPECTED_SHA256 = "44be30485054a1dc13979df903bf774014444dc4d5b3830e0100e3834e050332"


def scalar_sources(path, items):
    blob = read_verified(path, SCALAR_EXPECTED_SHA256, "scalar source table")
    names = {item["itemHash"]: item["itemName"] for item in items["items"]}
    result = {}
    for field, scope in ((4, "account_values"), (12, "character_values")):
        for slot, offset in enumerate(array(blob, field, 0x80801a25, 8)):
            runtime = int.from_bytes(blob[offset + 4:offset + 6], "big")
            if blob[offset + 6:offset + 8] != bytes(2) or runtime in result:
                raise ValueError("invalid scalar source mapping")
            public_hash = word(blob, offset)
            result[runtime] = dict(scope=scope, slot=slot, public_hash=f"{public_hash:08x}")
            if public_hash in names:
                result[runtime]["item_identity_match"] = names[public_hash]
    return result


OPERATORS = {
    2: ("not", 1), 3: ("or", 2), 4: ("and", 2), 5: ("nor", 2),
    6: ("not_equal_opcode6", 2), 7: ("nand", 2), 8: ("equal", 2),
    9: ("not_equal_opcode9", 2), 12: ("greater", 2),
    13: ("greater_or_equal", 2), 14: ("less", 2),
    15: ("less_or_equal", 2), 16: ("add", 2), 17: ("subtract", 2),
    18: ("multiply", 2), 19: ("divide", 2), 20: ("remainder", 2),
    21: ("negate", 1),
}


def expression_tree(steps):
    """Preserve Boolean polarity, grouping, and the scalar/flag distinction.

    Do not simplify signed arithmetic, imply evaluation of unresolved inputs,
    or merge opcode6/9 merely because the current decompile looks equivalent.
    Empty expressions remain explicit; their interpretation belongs to callers.
    """
    stack = []
    for step in steps:
        opcode = step["opcode"]
        operand = int(step["operand"], 16)
        if opcode in (1, 10, 11):
            kind = {1: "flag", 10: "scalar", 11: "constant_u32"}[opcode]
            stack.append([kind, operand if opcode == 11 else operand & 0xffff])
        elif opcode in OPERATORS:
            name, arity = OPERATORS[opcode]
            if len(stack) < arity:
                raise ValueError("unlock expression stack underflow")
            arguments = stack[-arity:]
            del stack[-arity:]
            stack.append([name, *arguments])
        else:
            raise ValueError(f"unknown unlock opcode {opcode}")
        if len(stack) > 64:
            raise ValueError("unlock expression exceeds native stack capacity")
    if not steps:
        return ["empty"]
    if len(stack) != 1:
        raise ValueError("unlock expression has multiple results")
    return stack[0]


def fingerprint(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def load_labels(manifest):
    read_verified(manifest, MANIFEST_EXPECTED_SHA256, "public manifest")
    connection = sqlite3.connect(f"file:{manifest}?mode=ro", uri=True)
    try:
        vendors = {}
        for row in load_json_table(connection, "DestinyVendorDefinition"):
            summary = row.get("summary", {})
            name = summary.get("vendorName", "").strip()
            if name:
                vendors[row["hash"]] = name
        activities = {}
        for table in ("DestinyActivityDefinition", "DestinyActivityBundleDefinition"):
            for row in load_json_table(connection, table):
                name = row.get("activityName", "").strip()
                if name:
                    activities[row["hash"]] = name
        return vendors, activities
    finally:
        connection.close()


def node_identities(path, names):
    blob = read_verified(path, NODE_EXPECTED_SHA256, "Activity-node table")
    result = {}
    for index in range(word(blob, 4)):
        record = 0x70 + index * 8
        public_hash = word(blob, record)
        target = record + 4 + word(blob, record + 4)
        if word(blob, target) != public_hash:
            raise ValueError("Activity-node index identity mismatch")
        result[index] = dict(node_index=index, public_hash=f"{public_hash:08x}",
                             name=names.get(public_hash))
    return result


class ContextGraph:
    def __init__(self, sources, objectives):
        self.sources = sources
        self.objectives = objectives
        self.contexts = []
        self.expressions = {}
        self.reads = defaultdict(set)
        self.scalar_reads = defaultdict(set)
        self.ids = set()

    def add(self, context, steps):
        ident = context["id"]
        if ident in self.ids:
            raise ValueError(f"duplicate context {ident}")
        self.ids.add(ident)
        # Hash the complete bytecode, including ignored operands, so provenance
        # never depends on a lossy simplifier or a guessed public expression.
        code = [[s["opcode"], int(s["operand"], 16)] for s in steps]
        encoded = json.dumps(code, separators=(",", ":")).encode()
        key = hashlib.sha256(encoded).hexdigest()
        self.expressions.setdefault(key, dict(steps=code, tree=expression_tree(steps)))
        flags = sorted({value & 0xffff for op, value in code if op == 1})
        scalars = sorted({value & 0xffff for op, value in code if op == 10})
        context.update(expression=key, read_flags=flags, read_scalars=scalars)
        for runtime in flags:
            self.reads[runtime].add(ident)
        for runtime in scalars:
            self.scalar_reads[runtime].add(ident)
        self.contexts.append(context)

    def export_flags(self):
        flags = []
        for runtime in sorted(set(self.sources) | set(self.reads)):
            row = dict(runtime_id=runtime, source=self.sources.get(runtime),
                       reads=sorted(self.reads[runtime]))
            if runtime in self.objectives:
                row["incomplete_objective_producers"] = self.objectives[runtime]
            flags.append(row)
        return flags


def add_director_contexts(graph, directory, nodes, inputs):
    paths = sorted(directory.glob("*_ref-808017ae_*.bin"))
    if not paths:
        raise ValueError("no Director group rows")
    for path in paths:
        tag = path.name[:8]
        inputs.append(dict(role="director_groups", tag=tag, sha256=fingerprint(path)))
        for group in groups(path.read_bytes(), graph.sources, graph.objectives):
            members = [nodes[m["node_index"]] for m in group["activities"]]
            for ordinal, member in enumerate(group["activities"]):
                node = nodes[member["node_index"]]
                graph.add(dict(id=f"director:{tag}:{group['hash']}:member:{ordinal}",
                    kind="director_member_condition", tag=tag, group=group["hash"],
                    offset=member["offset"], activity=node,
                    expression_field_offset=member["offset"] + 8,
                    label=f"Director member: {node['name'] or node['public_hash']}"),
                    member["expression"])
            for ordinal, state in enumerate(group["states"]):
                # The state predicate belongs to the group. Do not claim it
                # belongs exclusively to one member or establishes admission.
                names = sorted({m["name"] or m["public_hash"] for m in members})
                graph.add(dict(id=f"director:{tag}:{group['hash']}:state:{ordinal}",
                    kind="director_group_state", tag=tag, group=group["hash"],
                    offset=state["offset"], state=state["state"], activities=members,
                    expression_field_offset=state["offset"] + 4,
                    label=f"Director state {state['state']}: {' / '.join(names)}"),
                    state["expression"])


def add_vendor_contexts(graph, rows, directory, names, inputs):
    for vendor in rows:
        tag = f"{vendor['packageTag']:08x}"
        name = names.get(vendor["vendorHash"], f"vendor {vendor['vendorHash']:08x}")
        inputs.append(dict(role="vendor", tag=tag, sha256=vendor["packageSHA256"]))
        paths = list(directory.glob(f"{tag}_ref-8080171c_*.bin"))
        if len(paths) != 1 or fingerprint(paths[0]) != vendor["packageSHA256"]:
            raise ValueError("vendor input changed during export")
        blob = paths[0].read_bytes()
        base = dict(tag=tag, vendor_index=vendor["vendorIndex"],
                    vendor_hash=f"{vendor['vendorHash']:08x}", vendor_name=name)
        for sale in vendor["sales"]:
            item = sale["itemName"] or f"item {sale['rawKind']:04x}"
            offsets = [offset for field in (0, 68)
                       for offset in array(blob, sale["offset"] + field, 0x808016e4, 8)]
            predicates = zip(sale["prerequisites"], offsets, strict=True)
            for ordinal, (predicate, expression_offset) in enumerate(predicates):
                graph.add(dict(base, id=f"vendor:{tag}:sale:{sale['saleIndex']}:predicate:{ordinal}",
                    kind="vendor_sale_condition", sale_index=sale["saleIndex"],
                    offset=sale["offset"], predicate_field=predicate["field"],
                    expression_field_offset=expression_offset,
                    item_kind=sale["rawKind"], item_hash=sale["itemHash"], item_name=item,
                    label=f"{name}: {item} sale predicate +0x{predicate['field']:02x}"),
                    predicate["condition"])
        for event in vendor["events"]:
            sales = [dict(index=s["saleIndex"], item_kind=s["rawKind"],
                          item_hash=s["itemHash"], name=s["itemName"])
                     for s in vendor["sales"] if s["saleIndex"] in event["saleIndices"]]
            # Category association is retained, but is not a claim that each
            # action belongs to every sale in that category.
            graph.add(dict(base, id=f"vendor:{tag}:event:{event['eventIndex']}",
                kind="vendor_event_condition", event_index=event["eventIndex"],
                offset=event["offset"], category=event["category"], associated_sales=sales,
                expression_field_offset=event["offset"],
                label=f"{name}: event {event['eventIndex']} category {event['category']}"),
                event["condition"])
            for index, offset in enumerate(array(blob, event["offset"] + 8, 0x808019c1, 12)):
                # +0 is an expression consumed by native 007d75b8. The older
                # exporter calls +10 a completionFlag, but its namespace has
                # not been proven. Never join that number to runtime flag IDs.
                graph.add(dict(base,
                    id=f"vendor:{tag}:event:{event['eventIndex']}:action:{index}",
                    kind="vendor_action_condition", event_index=event["eventIndex"],
                    action_index=index, offset=offset, category=event["category"],
                    expression_field_offset=offset,
                    associated_sales=sales, unknown_08=blob[offset + 8],
                    unknown_09=blob[offset + 9],
                    unknown_0a=int.from_bytes(blob[offset + 10:offset + 12], "big"),
                    label=f"{name}: event {event['eventIndex']} action {index}"),
                    expression(blob, offset, graph.sources, graph.objectives))



def add_compound_contexts(graph, path, vendors, names):
    expressions, _ = parse_compound_expressions(path)
    vendor_hashes = {v["vendorHash"] for v in vendors}
    for index, owner_hash, steps in expressions:
        context = dict(id=f"compound:{index}", kind="compound_keyed_condition",
                       tag="80a5f219", offset=0x50 + index * 12,
                       expression_field_offset=0x50 + index * 12,
                       owner_hash=f"{owner_hash:08x}",
                       label=f"Keyed expression {index}: {owner_hash:08x}")
        if owner_hash in vendor_hashes:
            context["vendor_identity_match"] = dict(hash=f"{owner_hash:08x}",
                                                     name=names.get(owner_hash))
            context["label"] += f" (vendor {names.get(owner_hash, 'name unresolved')})"
        # Identity equality alone is deliberately not called an exclusive
        # vendor admission gate or an executed vendor action.
        graph.add(context, [dict(opcode=op, operand=f"{value:08x}") for op, value in steps])


def previous_slots(path):
    # The generated Markdown catalog is an explicit optional comparison input,
    # never a source of new native relationships.
    import re
    return {int(m[1]) for m in re.finditer(r"^\| (\d+) \|", path.read_text(), re.M)}


def coverage(graph, old):
    reads = set()
    by_kind = defaultdict(set)
    for runtime, source in graph.sources.items():
        if source["scope"] != "character_history":
            continue
        if graph.reads[runtime]:
            reads.add(source["slot"])
    for context in graph.contexts:
        for runtime in context["read_flags"]:
            source = graph.sources.get(runtime)
            if source and source["scope"] == "character_history":
                by_kind[context["kind"]].add(source["slot"])
    contextual = reads
    return dict(mapped_character_slots=sum(s["scope"] == "character_history"
                                          for s in graph.sources.values()),
                contextual_slots=len(contextual), read_slots=len(reads),
                previous_catalog_slots=len(old), added_slots=len(contextual - old),
                combined_slots=len(contextual | old),
                previous_only_slots=sorted(old - contextual),
                new_slots=sorted(contextual - old),
                slots_by_context_kind={k: len(v) for k, v in sorted(by_kind.items())},
                contexts_by_kind=dict(sorted(Counter(c["kind"] for c in graph.contexts).items())))


def write_report(path, graph, summary):
    contexts = {c["id"]: c for c in graph.contexts}
    lines = ["# Unlock expression context inventory", "",
             "Generated from typed installed package rows. Context means a concrete expression read relationship, not a fully recovered flag meaning.", "",
             f"{summary['contextual_slots']} character-history slots occur in this trace; combined with the explicitly supplied older catalog, {summary['combined_slots']} of {summary['mapped_character_slots']} slots have a reference. {summary['added_slots']} are additional to that catalog.", "",
             "## Context families", "", "| Kind | Contexts | Character slots read |", "| --- | ---: | ---: |"]
    for kind, count in summary["contexts_by_kind"].items():
        lines.append(f"| {kind} | {count} | {summary['slots_by_context_kind'].get(kind, 0)} |")
    lines += ["", "Counts overlap. Full bytecode, grouping, offsets, source hashes, sale associations and read edges are in the companion JSON. Action +0x0a operands have an unresolved namespace and are excluded from flag coverage.", "",
              "## Character-history references", "",
              "| Slot | Runtime | Reads | Example context |", "| ---: | --- | ---: | --- |"]
    for runtime, source in sorted(graph.sources.items(), key=lambda item: (item[1]["scope"], item[1]["slot"])):
        if source["scope"] != "character_history":
            continue
        reads = sorted(graph.reads[runtime])
        if not reads:
            continue
        candidates = [contexts[key] for key in reads]
        priorities = {"vendor_sale_condition": 0, "director_group_state": 1,
                      "director_member_condition": 2, "vendor_event_condition": 3}
        candidates.sort(key=lambda c: (priorities.get(c["kind"], 4), c["id"]))
        label = candidates[0]["label"].replace("|", "\\|").replace("\n", " ")
        lines.append(f"| {source['slot']} | `0x{runtime:04x}` | {len(reads)} | {label} |")
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text("\n".join(lines) + "\n")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--unlock-sources", type=Path, required=True)
    parser.add_argument("--scalar-sources", type=Path, required=True)
    parser.add_argument("--objectives", type=Path, required=True)
    parser.add_argument("--compound-expressions", type=Path, required=True)
    parser.add_argument("--activity-nodes", type=Path, required=True)
    parser.add_argument("--director-groups", type=Path, required=True)
    parser.add_argument("--vendor-table", type=Path, required=True)
    parser.add_argument("--vendor-rows", type=Path, required=True)
    parser.add_argument("--items", type=Path, required=True)
    parser.add_argument("--manifest", type=Path, required=True)
    parser.add_argument("--previous-catalog", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True, help="JSON or deterministic JSON.gz")
    parser.add_argument("--report", type=Path, required=True)
    args = parser.parse_args()
    source = read_verified(args.unlock_sources, SOURCE_EXPECTED_SHA256, "unlock source table")
    read_verified(args.compound_expressions, EXPRESSION_EXPECTED_SHA256, "compound table")
    sources = source_flags(source)
    objectives = objective_unlocks(args.objectives.read_bytes())
    vendor_names, activity_names = load_labels(args.manifest)
    nodes = node_identities(args.activity_nodes, activity_names)
    items = json.loads(args.items.read_text())
    scalars = scalar_sources(args.scalar_sources, items)
    vendors = vendor_rows(args.vendor_table.read_bytes(), args.vendor_rows, sources,
                          objectives, items)
    inputs = [dict(role=key, sha256=fingerprint(getattr(args, key))) for key in (
        "unlock_sources", "scalar_sources", "objectives", "compound_expressions", "activity_nodes",
        "vendor_table", "items", "manifest", "previous_catalog")]
    graph = ContextGraph(sources, objectives)
    add_director_contexts(graph, args.director_groups, nodes, inputs)
    add_vendor_contexts(graph, vendors, args.vendor_rows, vendor_names, inputs)
    add_compound_contexts(graph, args.compound_expressions, vendors, vendor_names)
    summary = coverage(graph, previous_slots(args.previous_catalog))
    result = dict(format_version=1, inputs=inputs, coverage=summary,
        limits=["No state mutation or gameplay verification.",
                "Consumer names are associations, not exclusive flag definitions.",
                "Empty predicates and ordered group states retain caller-specific meaning.",
                "Action +0x0a operands have an unresolved namespace; they are not flag writes.",
                "Public manifest labels do not replace installed predicates.",
                "Unmapped runtime flags remain unresolved unless an objective producer is explicitly annotated."],
        flags=graph.export_flags(),
        scalars=[dict(runtime_id=runtime, source=scalars.get(runtime),
                      reads=sorted(graph.scalar_reads[runtime]))
                 for runtime in sorted(set(scalars) | set(graph.scalar_reads))],
        expressions=graph.expressions, contexts=graph.contexts)
    encoded = (json.dumps(result, indent=2) + "\n").encode()
    args.output.parent.mkdir(parents=True, exist_ok=True)
    args.output.write_bytes(gzip.compress(encoded, mtime=0) if args.output.suffix == ".gz" else encoded)
    write_report(args.report, graph, summary)
    print(json.dumps(summary, indent=2))


if __name__ == "__main__":
    main()
