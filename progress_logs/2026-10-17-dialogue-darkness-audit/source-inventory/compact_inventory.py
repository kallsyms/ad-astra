"""Coalesce repeated scene metadata; retain exact source identity and scopes."""

import argparse
from collections import Counter
import gzip
import hashlib
import json
from pathlib import Path


parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument("--input-dir", type=Path, required=True)
parser.add_argument("--output-dir", type=Path, required=True)
args = parser.parse_args()
args.output_dir.mkdir(parents=True, exist_ok=True)


def canonical(value):
    return json.dumps(value, sort_keys=True, separators=(",", ":"))


with gzip.open(args.input_dir / "wire-candidates.json.gz", "rt") as handle:
    raw = json.load(handle)
coalesced = {}
null_references = {}
for row in raw:
    key = (row["catalog"], row["key"], row["family"], row["index"], row["name"], row["auth_schema"], row["sense_schema"])
    entry = coalesced.setdefault(key, dict(
        catalog=row["catalog"], scenario=row["scenario"], key=row["key"], family=row["family"],
        index=row["index"], name=row["name"], auth_schema=row["auth_schema"], sense_schema=row["sense_schema"],
        name_hints=row["name_hints"], scopes=[], binding_definitions={},
        confidence="qualified_source_binding; names do not recover trigger or cue semantics"))
    scope = dict(map_bubble=row["map_bubble"], state_index=row["state_index"],
                 source_scene_public=row["source_scene_public"], resource_groups=row["resource_groups"],
                 global_placement=row["global_placement"], retained_in_selected_catalog=row["retained_in_selected_catalog"],
                 binding_definition_keys=[])
    entry["scopes"].append(scope)
    for binding in row["bindings"]:
        sequence = binding.get("sequence_definition")
        if sequence is not None:
            word = sequence["resource_tag"]
            sequence["resource_word"] = word
            if word in ("00000000", "ffffffff"):
                sequence["reference_state"] = "null_sentinel"
                null_references.setdefault(word, set()).add(row["catalog"])
            elif sequence["target_in_verified_cohort"]:
                sequence["reference_state"] = "available_in_verified_cohort"
            else:
                sequence["reference_state"] = "tag_reference_outside_verified_cohort"
        binding_key = canonical(binding)
        entry["binding_definitions"][binding_key] = binding
        scope["binding_definition_keys"].append(binding_key)
for entry in coalesced.values():
    definition_indices = {key: index for index, key in enumerate(entry["binding_definitions"])}
    for scope in entry["scopes"]:
        scope["binding_definition_indices"] = [definition_indices[key] for key in scope.pop("binding_definition_keys")]
    entry["binding_definitions"] = list(entry["binding_definitions"].values())
rows = list(coalesced.values())
with gzip.open(args.output_dir / "binding-inventory.json.gz", "wt") as handle:
    json.dump(rows, handle, separators=(",", ":"))

with gzip.open(args.input_dir / "declared-candidates.json.gz", "rt") as handle:
    declared = json.load(handle)
declared_unique = {}
for row in declared:
    key = (row["catalog"], row["object_tag"], row["key"], row["family"], row["index"])
    entry = declared_unique.setdefault(key, {key: value for key, value in row.items()
                                             if key not in ("map_bubble", "state_index", "source_scene_public", "resource_groups")})
    entry.setdefault("scopes", []).append({key: row[key] for key in ("map_bubble", "state_index", "source_scene_public", "resource_groups")})
with gzip.open(args.output_dir / "declared-inventory.json.gz", "wt") as handle:
    json.dump(list(declared_unique.values()), handle, separators=(",", ":"))

activities = json.loads((args.input_dir / "activities.json").read_text())
for activity in activities:
    activity["evidence"] = ["tools/package_sensor_catalog.py", "tools/population_roster_audit.py",
                            "progress_logs/2026-10-17-population-rollout/shared/source-verification.json"]
    own = [row for row in rows if row["catalog"] == activity["catalog"]]
    names = activity.pop("package_candidates")
    activity["package_candidates"] = [row for row in names if row["family"] in (6, 16, 17, 34)
                                      or "dialogue_named_candidate" in row["name_hints"]
                                      or "respawn_darkness_named_candidate" in row["name_hints"]]
    activity["all_sequence_candidates"] = "binding-inventory.json.gz; filter exact catalog and family5; scopes retain scene/ownership/catalog retention"
    activity["lexical_candidate_counts"] = dict(Counter(hint for row in own for hint in row["name_hints"]))
    activity["missing_sequence_resource_count"] = len({binding["sequence_definition"]["resource_tag"]
        for row in own for binding in row["binding_definitions"]
        if binding.get("sequence_definition")
        and binding["sequence_definition"]["reference_state"] == "tag_reference_outside_verified_cohort"})
(args.output_dir / "activities.json").write_text(json.dumps(activities, indent=2) + "\n")
missing = json.loads((args.input_dir / "missing-sequence-dependencies.json").read_text())
missing = {tag: names for tag, names in missing.items() if tag not in ("00000000", "ffffffff")}
(args.output_dir / "missing-sequence-dependencies.json").write_text(json.dumps(missing, indent=2) + "\n")
(args.output_dir / "null-sequence-references.json").write_text(json.dumps(
    {word: sorted(names) for word, names in null_references.items()}, indent=2) + "\n")
summary = dict(
    format_version=1, catalog_count=len(activities),
    source_state_occurrence_count=sum(row["source_scene_count"] for row in activities),
    wire_scene_occurrence_count=len(raw),
    source_unique_catalog_resources=len(rows),
    wire_scene_occurrences_by_family=dict(Counter(row["family"] for row in raw)),
    wire_unique_catalog_resources_by_family=dict(Counter(row["family"] for row in rows)),
    lexical_candidates_unique_by_hint=dict(Counter(hint for row in rows for hint in row["name_hints"])),
    named_slot_catalog_resources=len(declared_unique), missing_sequence_resources=len(missing),
    null_sequence_reference_words=sorted(null_references),
    null_sequence_catalog_count=len(set().union(*null_references.values())),
    independent_cue_denominator=False,
    source_complete_scope="Existing parser's placed wire roster for selected families in 62 verified scenarios; declared55/58/60 remain nonwire candidates, not executable controllers. No sequence-resource/audio/entity/VM closure.",
    qualifications=["Counts include authored alternatives and shared/private copies, not original dialogue lines or actual server starts.",
                    "Sequence reference/duration/mode fields are existing native semantics; scheduling, audio assets, queueing and interruption remain separate.",
                    "Family34 and respawn/checkpoint-related names do not identify Darkness entry/exit predicates.",
                    "Private-scene group1 can be primary-owned; catalog retention does not prove admission."],
    raw_input_sha256={name: hashlib.sha256((args.input_dir / name).read_bytes()).hexdigest()
                      for name in ("activities.json", "wire-candidates.json.gz", "declared-candidates.json.gz")})
(args.output_dir / "source-summary.json").write_text(json.dumps(summary, indent=2) + "\n")
print(json.dumps(summary, indent=2))
