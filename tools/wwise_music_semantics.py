#!/usr/bin/env python3
"""Verify version-89 Wwise music trees against raw banks and export bounded joins.

The XML supplies field locations and names from wwiser. The tree reader uses the
bank's byte order, explicit child indices, and declared depth; it does not use
wwiser's heuristic for distinguishing an audio ID from two child halfwords.
This is a metadata verifier, not a Wwise player or a server trigger oracle.
"""

from __future__ import annotations

import argparse
import gzip
import hashlib
import json
import struct
import xml.etree.ElementTree as ET
from pathlib import Path

from package_audio_bundle import audio_fields


def hex_id(value: int) -> str:
    return f"{value & 0xffffffff:08x}"


def fields(element: ET.Element, recursive: bool = False) -> list[dict]:
    return [dict(field.attrib) for field in element.findall(".//field" if recursive else "field")]


def field(element: ET.Element, name: str) -> ET.Element:
    result = element.find(f".//field[@name='{name}']")
    if result is None:
        raise ValueError(f"missing XML field {name}")
    return result


def bank_objects(data: bytes) -> tuple[str, int, dict[int, dict]]:
    if data[:4] != b"BKHD" or len(data) < 16:
        raise ValueError("expected a BKHD soundbank")
    candidates = [order for order in (">", "<") if struct.unpack_from(order + "I", data, 8)[0] == 89]
    if len(candidates) != 1:
        raise ValueError("only unambiguous version-89 banks are supported")
    order = candidates[0]
    objects = {}
    offset = 0
    while offset < len(data):
        if offset + 8 > len(data):
            raise ValueError("truncated bank chunk")
        size = struct.unpack_from(order + "I", data, offset + 4)[0]
        end = offset + 8 + size
        if end > len(data):
            raise ValueError("bank chunk exceeds file")
        if data[offset:offset + 4] == b"HIRC":
            count = struct.unpack_from(order + "I", data, offset + 8)[0]
            current = offset + 12
            for _ in range(count):
                if current + 9 > end:
                    raise ValueError("truncated HIRC object")
                object_size, object_id = struct.unpack_from(order + "II", data, current + 1)
                object_end = current + 5 + object_size
                if object_size < 4 or object_end > end or object_id in objects:
                    raise ValueError("invalid HIRC object range or duplicate ID")
                objects[object_id] = {"type": data[current], "offset": current, "end": object_end}
                current = object_end
            if current != end:
                raise ValueError("unconsumed HIRC bytes")
        offset = end
    return order, 89, objects


def read_tree(data: bytes, order: str, offset: int, size: int, depth: int) -> dict:
    """Read the index-addressed tree independently of XML node classification."""
    if size < 12 or size % 12 or offset < 0 or offset + size > len(data) or depth < 0:
        raise ValueError("invalid version-89 decision-tree range")
    count = size // 12
    nodes = {}
    paths = []

    def visit(index: int, level: int, keys: list[str]) -> None:
        if index < 0 or index >= count or index in nodes:
            raise ValueError("tree child index is out of range, cyclic, or multiply owned")
        position = offset + index * 12
        key, payload, weight, probability = struct.unpack_from(order + "IIHH", data, position)
        node = {"index": index, "offset": position, "key": hex_id(key),
                "weight": weight, "probability": probability}
        nodes[index] = node
        if level == depth:
            node["audio_node_id"] = hex_id(payload)
            paths.append({"keys": keys, "audio_node_id": hex_id(payload), "leaf_index": index})
            return
        child_index, child_count = struct.unpack_from(order + "HH", data, position + 4)
        if not child_count or child_index + child_count > count:
            raise ValueError("invalid child span before declared maximum depth")
        node.update(child_index=child_index, child_count=child_count)
        for child in range(child_index, child_index + child_count):
            child_key = struct.unpack_from(order + "I", data, offset + child * 12)[0]
            visit(child, level + 1, keys + [hex_id(child_key)])

    visit(0, 0, [])
    if len(nodes) != count:
        raise ValueError("tree contains unreachable records")
    return {"offset": offset, "size": size, "depth": depth,
            "nodes": [nodes[index] for index in sorted(nodes)], "paths": paths}


def verify_xml_tree(tree: dict, element: ET.Element) -> None:
    parsed = {int(field(node, "key").get("offset")): node
              for node in element.findall(".//object[@name='Node']")}
    if len(parsed) != len(tree["nodes"]):
        raise ValueError("XML tree node count differs from raw index-addressed tree")
    for node in tree["nodes"]:
        xml_node = parsed.get(node["offset"])
        if xml_node is None:
            raise ValueError("XML tree is missing a raw node")
        expected = {"key": int(node["key"], 16), "uWeight": node["weight"],
                    "uProbability": node["probability"]}
        if "audio_node_id" in node:
            expected["audioNodeId"] = int(node["audio_node_id"], 16)
        else:
            expected.update({"children.uIdx": node["child_index"], "children.uCount": node["child_count"]})
        for name, value in expected.items():
            if int(field(xml_node, name).get("value")) != value:
                raise ValueError(f"XML/raw mismatch for {name} at {node['offset']}")


def music_detail(element: ET.Element) -> dict:
    name = element.get("name")
    result = {"type": name, "fields": fields(element, recursive=True)}
    if name == "CAkMusicRanSeqCntr":
        result["playlist_items"] = [fields(item) for item in element.findall(
            ".//object[@name='AkMusicRanSeqPlaylistItem']")]
    return result


def xml_bank_roots(xml: Path) -> list[ET.Element]:
    # Pinned wwiser concatenates <root> documents for multi-bank dumps without
    # an outer document element. Wrap that format before using ElementTree.
    root = ET.fromstring("<wwiser_banks>" + xml.read_text() + "</wwiser_banks>")
    return root.findall(".//root")


def controller_bank_evidence(source: dict, controller: dict, bank_sha256: str) -> dict:
    """Qualify a direct descriptor reference, not global Switch influence.

    Switch names are shared by independent banks. Only a descriptor reached
    from this controller and a matching payload hash establish a direct bank
    reference. Even that does not prove its event reaches a particular tree.
    """
    descriptors = {row["resource"]: row for row in source.get("descriptors", [])}
    references = set()
    for component in controller.get("components", []):
        for event in component.get("events", {}).get("one_shots", []):
            for _, descriptor, _ in audio_fields(event):
                references.add(descriptor["resource"])
    matching = []
    other = []
    unresolved = []
    for resource in sorted(references):
        descriptor = descriptors.get(resource)
        if descriptor is None or not descriptor.get("bank", {}).get("sha256"):
            unresolved.append(resource)
            continue
        row = {"descriptor": resource, "bank_tag": descriptor["bank_tag"],
               "bank_sha256": descriptor["bank"]["sha256"]}
        (matching if row["bank_sha256"] == bank_sha256 else other).append(row)
    return {"status": "direct_descriptor_bank" if matching else "unqualified_shared_sync",
            "matching_descriptors": matching, "other_direct_banks": other,
            "unresolved_descriptors": unresolved}


def controller_choice_joins(source: dict, trees: list[dict], bank_sha256: str) -> tuple[list, list]:
    qualified, unscoped = [], []
    for controller in source["controllers"]:
        evidence = controller_bank_evidence(source, controller, bank_sha256)
        destination = qualified if evidence["matching_descriptors"] else unscoped
        for table in controller.get("parameter_tables", []):
            for parameter in table["parameters"]:
                for tree in trees:
                    for sync_index, sync in enumerate(tree["game_syncs"]):
                        if sync["group"] != parameter["name_hash"]:
                            continue
                        for choice in parameter["choices"]:
                            paths = [path for path in tree["paths"]
                                     if path["keys"][sync_index] == choice["value_hash"]]
                            destination.append({"controller": controller["key"], "name": controller["name"],
                                                "argument_index": parameter["index"],
                                                "allowed_mask_bit": choice["mask_bit"],
                                                "game_sync": sync, "value_hash": choice["value_hash"],
                                                "predicate_reference": choice["predicate_reference"],
                                                "tree_object_id": tree["object_id"], "paths": paths,
                                                "source_bank_evidence": evidence})
    return qualified, unscoped


def build_report(bank: Path, xml: Path, bundle: Path | None = None) -> dict:
    data = bank.read_bytes()
    order, version, raw_objects = bank_objects(data)
    roots = xml_bank_roots(xml)
    matching = [item for item in roots if item.get("filename") == bank.name]
    if len(matching) != 1:
        raise ValueError("XML must contain exactly one root matching the bank filename")
    root = matching[0]
    if list(root.iter("skip")) or list(root.iter("error")):
        raise ValueError("XML contains skipped bytes or parse errors")
    objects = {}
    for element in root.findall(".//object"):
        identity = element.find("field[@name='ulID']")
        if identity is not None:
            object_id = int(identity.get("value"))
            raw = raw_objects.get(object_id)
            if raw is None or int(identity.get("offset")) != raw["offset"] + 5:
                raise ValueError("XML object identity/offset differs from raw HIRC")
            objects[object_id] = element

    trees = []
    for object_id, element in objects.items():
        if element.get("name") != "CAkMusicSwitchCntr":
            continue
        tree_element = element.find(".//object[@name='AkDecisionTree']")
        offset = int(field(tree_element, "key").get("offset"))
        size = int(field(element, "uTreeDataSize").get("value"))
        depth = int(field(element, "uTreeDepth").get("value"))
        tree = read_tree(data, order, offset, size, depth)
        verify_xml_tree(tree, tree_element)
        tree["object_id"] = hex_id(object_id)
        tree["game_syncs"] = [{"group": hex_id(int(field(sync, "ulGroup").get("value"))),
                               "type": int(field(sync, "eGroupType").get("value"))}
                              for sync in element.findall(".//object[@name='AkGameSync']")]
        tree["unresolved_audio_ids"] = sorted({path["audio_node_id"] for path in tree["paths"]
                                                if int(path["audio_node_id"], 16) not in objects})
        tree["transition_rules"] = [fields(rule, recursive=True) for rule in element.findall(
            ".//object[@name='AkMusicTransitionRule']")]
        trees.append(tree)

    report = {"format_version": 2, "bank_sha256": hashlib.sha256(data).hexdigest(),
              "bank_version": version, "byte_order": "big" if order == ">" else "little",
              "xml_sha256": hashlib.sha256(xml.read_bytes()).hexdigest(),
              "hirc_object_count": len(raw_objects), "trees": trees,
              "music_objects": {hex_id(identity): music_detail(element)
                                for identity, element in objects.items()
                                if element.get("name").startswith("CAkMusic")},
              "events_and_actions": {hex_id(identity): music_detail(element)
                                     for identity, element in objects.items()
                                     if element.get("name").startswith(("CAkEvent", "CAkAction"))},
              "limits": ["Version 89 only; trees must reach their declared depth and own every record.",
                         "XML field naming is inherited from wwiser; raw tree topology is independently checked.",
                         "Tree reachability does not establish server activation, audible playback, or a fixed delay."]}
    if bundle:
        bundle_bytes = bundle.read_bytes()
        source = json.loads(gzip.decompress(bundle_bytes) if bundle_bytes[:2] == b"\x1f\x8b" else bundle_bytes)
        joins, unscoped = controller_choice_joins(source, trees, report["bank_sha256"])
        report["controller_choice_joins"] = joins
        report["unscoped_controller_choice_candidates"] = unscoped
        report["limits"].extend([
            "Controller joins require a direct source descriptor referencing this bank's payload hash; event-to-tree reachability remains separate.",
            "Unscoped same-Switch candidates are retained as possible global relationships, not direct playback ownership or proof of absence."])
        report["controller_bundle_sha256"] = hashlib.sha256(bundle.read_bytes()).hexdigest()
    return report


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--bank", type=Path, required=True)
    parser.add_argument("--xml", type=Path, required=True)
    parser.add_argument("--controller-bundle", type=Path)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    try:
        report = build_report(args.bank, args.xml, args.controller_bundle)
    except (ValueError, OSError, ET.ParseError, KeyError, struct.error) as error:
        parser.error(str(error))
    args.output.parent.mkdir(parents=True, exist_ok=True)
    args.output.write_text(json.dumps(report, indent=2) + "\n")


if __name__ == "__main__":
    main()
