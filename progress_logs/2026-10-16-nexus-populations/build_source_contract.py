#!/usr/bin/env python3
"""Compact already block-verified Nexus extracts; no server constants as input."""
import argparse
import hashlib
import json
from pathlib import Path
import sys

sys.path.insert(0, str(Path(__file__).resolve().parents[2] / "tools"))
import package_encounter_graph as encounter
import package_sensor_catalog as package
import package_placement

parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument("--tags", required=True, type=Path)
parser.add_argument("--catalog", required=True, type=Path)
parser.add_argument("--output", required=True, type=Path)
parser.add_argument("--integrity", required=True, type=Path)
parser.add_argument("--manifest-report", required=True, type=Path)
args = parser.parse_args()
integrity = json.loads(args.integrity.read_text())
if integrity["issues"]:
    raise ValueError("source compressed-block verification failed")
raw = {}
for file in args.tags.glob("*_ref-*.bin"):
    tag = file.name.split("_", 1)[0]
    blob = file.read_bytes()
    raw[tag] = (blob, hashlib.sha256(blob).hexdigest())
catalog = json.loads(args.catalog.read_text())
registries = {"97438d09", "9cf47ad5"}
contract = {
    "scenario": "80fe00bf",
    "scope": "Ordinary Nexus upper N/GEN and entrance cave only. Source identities and available routes; counts and assignments are server reconstruction.",
    "source_manifest_sha256": json.loads(args.manifest_report.read_text())["manifest_sha256"],
    "block_verification": json.loads(args.integrity.read_text()),
    "controllers": [],
    "geometry": [],
    "resources": [],
}
for obj in catalog["objects"]:
    if obj["key"] not in registries:
        continue
    if hashlib.sha256(raw[obj["tag"]][0]).hexdigest() != obj["sha256"]:
        raise ValueError("raw object differs from independent scenario catalog")
    names = {(slot["variant"], slot["index"]): slot["name"] for slot in obj["slots"]}
    for placement in obj["placements"]:
        for binding in placement["bindings"]:
            if binding["variant"] not in (1, 3):
                continue
            tag = binding["config_tag"]
            # Only squad+objective controllers are needed for this contract.
            if tag not in raw:
                continue
            blob = raw[tag][0]
            root = binding["descriptor_offset"]
            row = dict(object=obj["tag"], name=names[binding["variant"], binding["index"]], **binding)
            if binding["variant"] == 3:
                row["ai"] = encounter.parse_ai_policies(blob, root)
            else:
                definition = f"{package.word(blob, root + 0x44):08x}"
                row["definition_tag"] = definition
                row["candidate_members"] = package_placement.squad_candidates(raw[definition][0])
            contract["controllers"].append(row)
for tag in ("80fe1934", "80fe1a7b"):
    blob = raw[tag][0]
    root = encounter.component_root(blob)
    # component_root returns definition schema and offset.
    contract["geometry"].append(dict(tag=tag, **encounter.firing_area_resources(blob, root[1])))
for tag, (blob, digest) in sorted(raw.items()):
    contract["resources"].append(dict(tag=tag, sha256=digest, size=len(blob)))
args.output.write_text(json.dumps(contract, indent=2) + "\n")
