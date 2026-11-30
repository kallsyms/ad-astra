#!/usr/bin/env python3
"""Inspect native relic grids without confusing public UI order with node indices.

Inputs must be extracted from the registered package view. The table hash is
checked against the server talent catalog before following its grid references.
This exports evidence, not executable permission to evaluate unknown predicates.
"""
import argparse
import hashlib
import json
from pathlib import Path
import sqlite3
import struct

from package_director_groups import expression
from package_sensor_catalog import array, word


def sleeper_policy(grid, item):
    """Qualify only the five inspected Sleeper grids, not arbitrary talent logic.

    Each correct choice contributes one of passive perks827..836. Submission
    requires the corresponding contiguous flags4932..4941. The four sequences
    are independently checked against retail guides, not inferred from UI order.
    """
    kind = item["rawBAPKind"]
    if kind not in (37361, 37362, 37363, 37364, 37366):
        raise ValueError("grid is outside the qualified Sleeper relic family")
    nodes = []
    correct = [node["index"] for node in grid["nodes"] if node["passivePerks"]]
    for node in grid["nodes"]:
        record = bytes.fromhex(node["activationRecordHex"])
        action = int.from_bytes(record[40:44], "big")
        flags = []
        for requirement in node["requirements"]:
            for operation in requirement:
                if operation["opcode"] == 1:
                    flags.append(operation["runtime_flag"])
                elif operation["opcode"] != 4:
                    raise ValueError("relic requires an unqualified predicate operation")
        policy = {"index": node["index"]}
        if node["exclusiveNodes"]:
            policy["exclusiveNodes"] = node["exclusiveNodes"]
        if action != 0xffffffff:
            if action >> 16 != 0x41:
                raise ValueError("unqualified relic result operation")
            if sorted(flags) != list(range(4932, 4932 + len(correct))):
                raise ValueError("submission does not require every correct selection")
            policy["requiredNodes"] = correct
            policy["successorKind"] = (action & 0xffff) | 0x8000
        elif flags:
            if kind != 37366 or len(flags) != 1 or not 5094 <= flags[0] <= 5098:
                raise ValueError("unqualified relic input condition")
            policy["historyFlags"] = flags
        nodes.append(policy)
    return {"rawKind": kind, "gridHash": grid["gridHash"],
            "sourceTag": grid["tag"], "sourceSHA256": grid["sha256"], "nodes": nodes}


def inspect_grid(blob, public, index, tag, expected, catalog_grid):
    digest = hashlib.sha256(blob).hexdigest()
    if digest != expected:
        raise ValueError(f"grid {tag:08x} differs from the server catalog source")
    if word(blob, 0) != len(blob) or word(blob, 4) != public["gridHash"]:
        raise ValueError("native/public grid identity differs")
    native_nodes = array(blob, 8, 0x80801728, 36)
    if len(native_nodes) != len(public["nodes"]):
        raise ValueError("native/public grid node counts differ")
    if catalog_grid["index"] != index or len(catalog_grid["nodes"]) != len(native_nodes):
        raise ValueError("server grid identity differs")
    nodes = []
    for node_index, offset in enumerate(native_nodes):
        ui = public["nodes"][node_index]
        if ui["nodeIndex"] != node_index:
            raise ValueError("public grid node order differs")
        # The property header precedes the activation record by eight bytes.
        # Native c54a24 reads prerequisites, level, predicates and unlock flags
        # here. Retain the rest without assigning unsupported semantics.
        if word(blob, offset + 12) != 1:
            raise ValueError("relic node does not have a single native step")
        activation = offset + word(blob, offset + 16) + 40
        exclusive_set = word(blob, offset + 28)
        exclusive = [] if exclusive_set == 0x811c9dc5 else [
            other for other, address in enumerate(native_nodes)
            if other != node_index and word(blob, address + 28) == exclusive_set]
        if sorted(exclusive) != sorted(ui["exlusiveWithNodes"]):
            raise ValueError("native/public node exclusions differ")
        requirements = [expression(blob, field, {}, {})
                        for field in array(blob, activation, 0x808016e4, 8)]
        nodes.append({
            "index": node_index, "nativeHash": word(blob, offset),
            "publicHash": ui["nodeHash"], "row": ui["row"], "column": ui["column"],
            "name": ui["steps"][0]["nodeStepName"],
            "offset": offset, "activationOffset": activation,
            "exclusiveSetHash": word(blob, offset + 28),
            "exclusiveNodes": exclusive,
            "requiredNodeSetHash": word(blob, activation + 16),
            "passivePerks": catalog_grid["nodes"][node_index]["steps"][0]["passivePerks"],
            "requirements": requirements,
            "activationRecordHex": blob[activation:activation + 56].hex(),
        })
    return {"gridHash": public["gridHash"], "index": index,
            "tag": f"{tag:08x}", "sha256": digest, "nodes": nodes}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--table", type=Path, required=True)
    parser.add_argument("--grids", type=Path, required=True)
    parser.add_argument("--manifest", type=Path, required=True)
    parser.add_argument("--catalog", type=Path,
                        default=Path("v2/internal/investment/talent_grids.json"))
    parser.add_argument("--grid-hash", type=lambda value: int(value, 0),
                        action="append", required=True)
    parser.add_argument("--output", type=Path, required=True)
    parser.add_argument("--sleeper-policy-output", type=Path)
    parser.add_argument("--items", type=Path,
                        default=Path("v2/internal/investment/api_items.json.gz"))
    args = parser.parse_args()
    catalog = json.loads(args.catalog.read_text())
    table = args.table.read_bytes()
    digest = hashlib.sha256(table).hexdigest()
    if digest != catalog["sources"].get(args.table.name):
        raise ValueError("talent table differs from the server catalog source")
    with sqlite3.connect(args.manifest.resolve().as_uri() + "?mode=ro", uri=True) as db:
        public = {grid["gridHash"]: grid for (raw,) in db.execute(
            "SELECT json FROM DestinyTalentGridDefinition") for grid in [json.loads(raw)]}
    requested = set(args.grid_hash)
    catalog_grids = {grid["hash"]: grid for grid in catalog["grids"]}
    result = []
    for index, offset in enumerate(array(table, 4, 0x808017cb, 12)):
        grid_hash, _, tag = struct.unpack_from(">III", table, offset)
        if grid_hash not in requested:
            continue
        paths = list(args.grids.glob(f"{tag:08x}_ref-80801963_*.bin"))
        if len(paths) != 1:
            raise ValueError(f"expected exactly one current grid for {tag:08x}")
        result.append(inspect_grid(paths[0].read_bytes(), public[grid_hash], index,
                                   tag, catalog["sources"].get(paths[0].name),
                                   catalog_grids[grid_hash]))
        requested.remove(grid_hash)
    if requested:
        raise ValueError(f"requested grids absent from current table: {requested}")
    args.output.parent.mkdir(parents=True, exist_ok=True)
    args.output.write_text(json.dumps({"formatVersion": 1, "tableSHA256": digest,
                                      "grids": result}, indent=2) + "\n")
    if args.sleeper_policy_output:
        items_path = args.items
        if not items_path.exists() and items_path.suffix != ".gz":
            gz_path = items_path.with_suffix(items_path.suffix + ".gz")
            if gz_path.exists():
                items_path = gz_path
        if items_path.suffix == ".gz":
            import gzip
            with gzip.open(items_path, "rt", encoding="utf-8") as handle:
                items = json.load(handle)["items"]
        else:
            items = json.loads(items_path.read_text())["items"]
        policies = []
        for grid in result:
            matches = [item for item in items if item["talentGridHash"] == grid["gridHash"]]
            if len(matches) != 1:
                raise ValueError("relic grid does not identify a unique installed item")
            policies.append(sleeper_policy(grid, matches[0]))
        args.sleeper_policy_output.write_text(json.dumps(
            {"version": 1, "policies": policies}, indent=2) + "\n")


if __name__ == "__main__":
    main()
