"""Check retained source identity, scene accounting, and dependency-gap accounting."""

from collections import Counter
import gzip
import hashlib
import json
from pathlib import Path


root = Path(__file__).resolve().parent
activities = json.loads((root / "activities.json").read_text())
summary = json.loads((root / "source-summary.json").read_text())
with gzip.open(root / "binding-inventory.json.gz", "rt") as handle:
    bindings = json.load(handle)
with gzip.open(root / "declared-inventory.json.gz", "rt") as handle:
    declared = json.load(handle)
missing = json.loads((root / "missing-sequence-dependencies.json").read_text())
null_references = json.loads((root / "null-sequence-references.json").read_text())

catalogs = {row["catalog"] for row in activities}
assert len(catalogs) == len(activities) == summary["catalog_count"] == 62
assert {row["catalog"] for row in bindings} == catalogs
assert len(bindings) == summary["source_unique_catalog_resources"]
assert len(declared) == summary["named_slot_catalog_resources"]
assert sum(row["source_scene_count"] for row in activities) == summary["source_state_occurrence_count"]

occurrences = Counter()
unique = Counter()
missing_observed = {}
null_observed = {}
schema_pairs = set()
for row in bindings:
    assert row["binding_definitions"]
    assert row["scopes"]
    unique[row["family"]] += 1
    occurrences[row["family"]] += len(row["scopes"])
    schema_pairs.add((row["family"], row["auth_schema"], row["sense_schema"]))
    for scope in row["scopes"]:
        assert isinstance(scope["source_scene_public"], bool)
        assert isinstance(scope["retained_in_selected_catalog"], bool)
        assert scope["map_bubble"] >= 0 and scope["state_index"] >= 0
        assert scope["binding_definition_indices"]
        for index in scope["binding_definition_indices"]:
            assert 0 <= index < len(row["binding_definitions"])
            assert row["binding_definitions"][index]["placement_map"] in (-1, scope["map_bubble"])
    for definition in row["binding_definitions"]:
        for field in ("object_sha256", "config_sha256"):
            assert len(definition[field]) == 64
            int(definition[field], 16)
        sequence = definition.get("sequence_definition")
        if sequence is not None:
            assert row["family"] == 5
            assert definition["component_class"] == "808026b9"
            assert sequence["component_base"] == definition["descriptor_offset"]
            assert (sequence["resource_field_offset"], sequence["duration_field_offset"], sequence["mode_field_offset"]) == (68, 72, 84)
            assert sequence["resource_word"] == sequence["resource_tag"]
            if sequence["reference_state"] == "null_sentinel":
                assert sequence["resource_word"] in ("00000000", "ffffffff")
                null_observed.setdefault(sequence["resource_word"], set()).add(row["catalog"])
            elif not sequence["target_in_verified_cohort"]:
                assert sequence["reference_state"] == "tag_reference_outside_verified_cohort"
                assert sequence["resource_word"] not in ("00000000", "ffffffff")
                missing_observed.setdefault(sequence["resource_tag"], set()).add(row["catalog"])

assert {str(key): value for key, value in unique.items()} == summary["wire_unique_catalog_resources_by_family"]
assert {str(key): value for key, value in occurrences.items()} == summary["wire_scene_occurrences_by_family"]
assert sum(occurrences.values()) == summary["wire_scene_occurrence_count"]
assert {tag: sorted(names) for tag, names in missing_observed.items()} == missing
assert len(missing) == summary["missing_sequence_resources"]
assert {word: sorted(names) for word, names in null_observed.items()} == null_references
assert sorted(null_references) == summary["null_sequence_reference_words"]
assert len(set().union(*null_observed.values())) == summary["null_sequence_catalog_count"]
assert summary["independent_cue_denominator"] is False

for activity in activities:
    own = [row for row in bindings if row["catalog"] == activity["catalog"]]
    scoped_counts = Counter()
    for row in own:
        scoped_counts[row["family"]] += len(row["scopes"])
    assert {str(key): value for key, value in scoped_counts.items()} == activity["wire_scene_occurrences_by_family"]
    for candidate in activity["package_candidates"]:
        matched = [row for row in own if (row["key"], row["family"], row["index"]) ==
                   (candidate["key"], candidate["family"], candidate["index"])]
        assert matched
        retained = any(scope["retained_in_selected_catalog"] for row in matched for scope in row["scopes"])
        assert retained == candidate["retained_any_scene"]

output_names = ("activities.json", "binding-inventory.json.gz", "declared-inventory.json.gz",
                "missing-sequence-dependencies.json", "null-sequence-references.json", "source-summary.json")
receipt = {
    "result": "pass",
    "checks": ["62 catalog identities", "nonempty qualified source bindings", "source SHA256 syntax",
               "scene/family occurrence accounting", "scope-specific binding membership", "per-activity accounting", "catalog retention join",
               "confirmed F5 component offsets", "null reference separation", "exact unresolved dependency catalog sets"],
    "schema_pairs": sorted(schema_pairs),
    "artifact_sha256": {name: hashlib.sha256((root / name).read_bytes()).hexdigest() for name in output_names},
    "compressed_json_sha256": {name: hashlib.sha256(gzip.decompress((root / name).read_bytes())).hexdigest()
                              for name in output_names if name.endswith(".gz")},
    "limits": "Static metadata/accounting checks; no audio, scheduling, Darkness predicate, native playback, or emitted-command validation.",
}
(root / "validation.json").write_text(json.dumps(receipt, indent=2) + "\n")
print(json.dumps(receipt, indent=2))
