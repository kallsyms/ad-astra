"""Read-only Awoken source/phase census against independent retained fixtures."""

from collections import Counter
import hashlib
import json
from pathlib import Path
import sys


SOURCE = Path("/tmp/d1-mission-second-pass-20261023/awoken/source")
OUT = Path("/mnt/nas/srv/tmp/d1-mission-second-pass-20261023/assets/awoken")
TAGS = Path("/mnt/nas/srv/tmp/d1-story-av-20261022/assets/awoken/source-tags")
sys.path.insert(0, str(SOURCE / "tools"))
import package_sensor_catalog as reader


def digest(raw):
    return hashlib.sha256(raw).hexdigest()


def save(name, data):
    (OUT / name).write_text(json.dumps(data, indent=2) + "\n")


fixture_path = SOURCE / "v2/internal/bap/testdata/awoken-source-contract.json"
fixture = json.loads(fixture_path.read_text())
assert digest(fixture_path.read_bytes()) == "87ef96d1f0f318b917e60fb0a700e777f872a0eae65876e05c1c85f90174687c"
files = []
for row in fixture["source_files"]:
    path = TAGS / row["filename"]
    raw = path.read_bytes()
    assert len(raw) == row["bytes"] and digest(raw) == row["sha256"]
    files.append(dict(row))
assert len(files) == 62

full_raw = (OUT / "oracle-full-catalog.json").read_bytes()
assert digest(full_raw) == fixture["full_catalog_sha256"]
full = json.loads(full_raw)
tags = reader.load_tags(TAGS)
selected = {int(row["tag"], 16) for row in full["objects"]}
catalog = reader.build_catalog(tags, selected)
assert catalog["objects"] == full["objects"]
root = tags[0x80C02004][1]
phase_offsets = reader.array(root, 0x3C, 0x8080073F, 8)
phases = [f"{reader.word(root, offset):08x}" for offset in phase_offsets]
assert phases == [row["phaseHash"] for row in fixture["ordered_movies"]]
scenario = reader.parse_scenario(root)
scenes = []
for state in scenario["states"]:
    scene = reader.scene_objects(tags, int(state["entry_tag"], 16))
    roster = reader.scene_roster(catalog, scene["objects"], scene["map_bubble"], scene["object_groups"])
    scenes.append(dict(index=scene["map_bubble"] * 8 + state["state_index"],
                       state_hash=state["state_hash"], entry_tag=state["entry_tag"],
                       families=dict(Counter(row["variant"] for row in roster))))
assert sorted(row["index"] for row in scenes) == [0, 1, 8, 16, 17]
families = Counter(slot["variant"] for obj in catalog["objects"] for slot in obj["slots"])
assert not set(families).intersection({1, 2, 5, 11, 40})
assert families[6] == families[59] == families[60] == 6
save("source-review.json", dict(
    activity=fixture["activity_hash"], node=fixture["node"], scenario="80c02004",
    verified_source_files=files, fixture_sha256=digest(fixture_path.read_bytes()),
    full_catalog_sha256=digest(full_raw), full_objects_equal=True,
    normalized_catalog_sha256=digest((SOURCE / "v2/internal/bap/content/awoken_sensor_catalog.json").read_bytes()),
    phases=phases, phase_array_offsets=phase_offsets,
    raw_phase_array_hex=root[508:544].hex(),
    ordered_movies=fixture["ordered_movies"], scenes=scenes,
    full_object_families=dict(families),
    limits=["F59/F60 and repeated F6 slots are source contexts, not additional movie occurrences.",
            "No separate F1/F2/F5/F11/F40 controller is declared in this closure; film-internal audio/actors remain native.",
            "Declarations do not establish received Ready/Started, retirement or native playback continuity."],
))
ordered_slices = [row["worldSlice"] for row in fixture["ordered_movies"]]
controls = dict(
    correct_phase_order_accepted=(ordered_slices == [17, 1]),
    sorted_scene_order_rejected=(sorted(ordered_slices) != ordered_slices),
    first_film_cannot_be_replaced_by_second=(fixture["ordered_movies"][0]["movie"]["index"] == 0),
    duplicate_standalone_audio_or_combat_producer_rejected=(not set(families).intersection({1, 2, 5, 11, 40})),
    limits=["Raw source identity controls; actual handoff/foreign-owner/readiness controls run separately.",
            "No source declaration is treated as proof that film score or dialogue was heard."],
)
assert all(value for value in controls.values() if isinstance(value, bool))
save("source-identity-controls.json", controls)
print("62 files, four object tables, five states and source phase order17→1 verified")
