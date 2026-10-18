"""Read the existing verified source cohort; no extraction or server operations."""

import argparse
from collections import Counter
import gzip
import hashlib
import json
import math
from pathlib import Path
import struct
import sys


parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument("--tools", type=Path, required=True)
parser.add_argument("--tags", type=Path, required=True)
parser.add_argument("--content", type=Path, required=True)
parser.add_argument("--selectors", type=Path, required=True)
parser.add_argument("--output-dir", type=Path, required=True)
args = parser.parse_args()
sys.path.insert(0, str(args.tools))
import package_sensor_catalog as package
from population_roster_audit import build_placed_catalog


WIRE_FAMILIES = {5, 6, 12, 16, 17, 28, 29, 30, 32, 34, 40}
DECLARED_FAMILIES = {55, 58, 60}
NULL_SEQUENCE_REFERENCE_WORDS = {0, 0xffffffff}
tags = package.load_tags(args.tags)
selectors = json.loads(args.selectors.read_text())
args.output_dir.mkdir(parents=True, exist_ok=True)


def sha(blob):
    return hashlib.sha256(blob).hexdigest()


def name_hints(name):
    value = name.lower()
    hints = []
    if "dialog" in value or "conversation" in value or value.startswith("seq_d_"):
        hints.append("dialogue_named_candidate")
    if "music" in value or value.startswith("seq_m_"):
        hints.append("music_named_candidate")
    if "cine" in value or "bookend" in value:
        hints.append("cinematic_named_candidate")
    if any(word in value for word in ("respawn", "darkness", "hard_wipe", "checkpoint", "no_respawn")):
        hints.append("respawn_darkness_named_candidate")
    return hints


activities = []
wire_rows = []
declared_rows = []
missing_dependencies = {}
for name in selectors["catalogs"]:
    serving_path = args.content / f"{name}_sensor_catalog.json"
    serving = json.loads(serving_path.read_text())
    scenario_tag = int(serving["scenario"]["tag"], 16)
    authored = package.parse_scenario(tags[scenario_tag][1])
    scenes = [{**state, **package.scene_objects(tags, int(state["entry_tag"], 16))}
              for state in authored["states"]]
    selected = {int(tag, 16) for scene in scenes for tag in scene["objects"]}
    catalog = build_placed_catalog(tags, selected)
    if catalog["missing_tags"]:
        raise ValueError(f"{name}: source cohort missing {catalog['missing_tags']}")
    objects = {obj["tag"]: obj for obj in catalog["objects"]}
    retained = {(scene["map_bubble"], scene["state_index"], row["key"], row["variant"], row["index"])
                for scene in serving["scenario"]["scenes"] for row in scene["sensors"]}
    before = len(wire_rows)
    declared_before = len(declared_rows)
    for scene in scenes:
        roster = package.scene_roster(catalog, scene["objects"], scene["map_bubble"], scene["object_groups"])
        for sensor in roster:
            if sensor["variant"] not in WIRE_FAMILIES:
                continue
            bindings = []
            for object_tag in scene["objects"]:
                for placement in objects[object_tag]["placements"]:
                    if placement["map_bubble"] not in (-1, scene["map_bubble"]):
                        continue
                    for binding in placement["bindings"]:
                        if (binding["key"], binding["variant"], binding["index"]) != (sensor["key"], sensor["variant"], sensor["index"]):
                            continue
                        config = tags[int(binding["config_tag"], 16)][1]
                        row = dict(object_tag=object_tag, object_sha256=objects[object_tag]["sha256"],
                                   config_tag=binding["config_tag"], config_sha256=sha(config),
                                   descriptor_offset=binding["descriptor_offset"],
                                   component_class=binding["component_class"],
                                   placed_tag=binding["placed_tag"], placement_map=placement["map_bubble"],
                                   placement_phase_hash=placement["phase_hash"], placement_phase_names=placement["phase_names"])
                        if sensor["variant"] == 5 and binding["component_class"] == "808026b9":
                            offset = binding["descriptor_offset"]
                            target = package.word(config, offset + 0x44)
                            duration = struct.unpack_from(">f", config, offset + 0x48)[0]
                            row["sequence_definition"] = dict(
                                component_base=offset, resource_field_offset=0x44,
                                resource_tag=f"{target:08x}", resource_word=f"{target:08x}",
                                reference_state=("null_sentinel" if target in NULL_SEQUENCE_REFERENCE_WORDS
                                                 else "available_in_verified_cohort" if target in tags
                                                 else "tag_reference_outside_verified_cohort"),
                                duration_field_offset=0x48,
                                duration=duration if math.isfinite(duration) else None,
                                mode_field_offset=0x54, mode=config[offset + 0x54],
                                semantics_evidence="progress_logs/2026-09-17-sequence-clock-consumer.md",
                                target_in_verified_cohort=target in tags,
                                target_class=f"{tags[target][0]:08x}" if target in tags else None,
                                target_sha256=sha(tags[target][1]) if target in tags else None,
                            )
                            if target not in tags and target not in NULL_SEQUENCE_REFERENCE_WORDS:
                                missing_dependencies.setdefault(f"{target:08x}", set()).add(name)
                        bindings.append(row)
            wire_rows.append(dict(catalog=name, scenario=f"{scenario_tag:08x}",
                                  map_bubble=scene["map_bubble"], state_index=scene["state_index"],
                                  state_hash=scene["state_hash"], source_scene_public=scene["public"],
                                  **sensor, family=sensor["variant"], name_hints=name_hints(sensor["name"]),
                                  retained_in_selected_catalog=(scene["map_bubble"], scene["state_index"], sensor["key"], sensor["variant"], sensor["index"]) in retained,
                                  bindings=bindings, trigger_semantics="unresolved_source_inventory_only"))
        for object_tag in scene["objects"]:
            for slot in objects[object_tag]["slots"]:
                if slot["variant"] not in DECLARED_FAMILIES:
                    continue
                declared_rows.append(dict(catalog=name, map_bubble=scene["map_bubble"],
                                          state_index=scene["state_index"], source_scene_public=scene["public"],
                                          object_tag=object_tag, object_sha256=objects[object_tag]["sha256"],
                                          resource_groups=[i for i, group in enumerate(scene["object_groups"]) if object_tag in group],
                                          **slot, family=slot["variant"], name_hints=name_hints(slot["name"]),
                                          confidence="declared_slot_only_not_registered_wire_sensor"))
    own = wire_rows[before:]
    unique = {(row["key"], row["family"], row["index"]): row for row in own}
    sequence_names = [dict(key=row["key"], family=row["family"], index=row["index"], name=row["name"],
                           name_hints=row["name_hints"], retained_any_scene=any(
                               candidate["retained_in_selected_catalog"] for candidate in own
                               if (candidate["key"], candidate["family"], candidate["index"]) == (row["key"], row["family"], row["index"])))
                      for row in unique.values() if row["family"] in (5, 6, 16, 17, 34)]
    activities.append(dict(kind=name, catalog=name, scenario=f"{scenario_tag:08x}",
                           scenario_sha256=sha(tags[scenario_tag][1]), source_scene_count=len(scenes),
                           source_roster_complete_for_selected_families=True,
                           source_complete_scope="Placed wire bindings for enumerated families, plus declared-only55/58/60 slots; not dialogue/script/entity/audio closure.",
                           wire_scene_occurrences_by_family=dict(Counter(row["family"] for row in own)),
                           unique_wire_resources_by_family=dict(Counter(row["family"] for row in unique.values())),
                           declared_scene_slot_occurrences=len(declared_rows) - declared_before,
                           package_candidates=sequence_names,
                           current_implementation_classification="Activity/protocol workers own command and timing review; source presence alone proves neither play nor silence.",
                           implementation_source_paths=[f"v2/internal/bap/content/{name}_sensor_catalog.json"],
                           evidence=["tools/package_sensor_catalog.py:235", "prior population shared/source-verification.json"],
                           ordered_cue_groups=[], darkness_zone_entry_exit_retry="unresolved_from_metadata_inventory",
                           focused_followup="Join exact scoped F5/F6 identity and sequence dependency to actual emitted commands and intended transcript anchors; distinguish group1/private-primary ownership.",
                           unresolved=["Names are lexical candidates, not recovered cues or Darkness predicates.",
                                       "Authored sequence duration/mode does not establish its producer or original remote schedule.",
                                       "F34 controller, F16 phase, timer and checkpoint capability are separate mechanisms."]))
    print(f"{name}: {len(own)} wire occurrences; {sum(row['family']==5 for row in unique.values())} uniqueF5", file=sys.stderr)

for filename, rows in (("wire-candidates.json.gz", wire_rows), ("declared-candidates.json.gz", declared_rows)):
    with gzip.open(args.output_dir / filename, "wt") as handle:
        json.dump(rows, handle, separators=(",", ":"))
(args.output_dir / "activities.json").write_text(json.dumps(activities, indent=2) + "\n")
(args.output_dir / "missing-sequence-dependencies.json").write_text(json.dumps(
    {tag: sorted(names) for tag, names in sorted(missing_dependencies.items())}, indent=2) + "\n")
