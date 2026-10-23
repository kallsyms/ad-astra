"""Read-only Key Awaits packet/source audit using retained durable evidence."""

from collections import Counter
import gzip
import hashlib
import json
from pathlib import Path
import re
import sys


SOURCE = Path("/tmp/d1-mission-second-pass-20261023/key-awaits/source")
OUT = Path("/mnt/nas/srv/tmp/d1-mission-second-pass-20261023/assets/key-awaits")
EVIDENCE = OUT / "retained-evidence"
sys.path.insert(0, str(SOURCE / "tools"))
import package_sensor_catalog as reader


def digest(raw):
    return hashlib.sha256(raw).hexdigest()


def save(name, data):
    (OUT / name).write_text(json.dumps(data, indent=2) + "\n")


integrity = json.loads((OUT / "oracle-source-integrity.json").read_text())
receipt_raw = (EVIDENCE / integrity["durable_source_receipt"]).read_bytes()
assert digest(receipt_raw) == integrity["receipt_sha256"]
verified, tags = [], {}
for row in integrity["raw_files_verified"]:
    compressed = (EVIDENCE / row["path"]).read_bytes()
    raw = gzip.decompress(compressed)
    assert digest(compressed) == row["sha256"]
    assert len(raw) == row["raw_bytes"] and digest(raw) == row["raw_sha256"]
    verified.append(row)
    match = re.fullmatch(r"([0-9a-f]{8})_ref-([0-9a-f]{8})_type-[0-9a-f]+_subtype-[0-9a-f]+\.bin\.gz",
                         Path(row["path"]).name)
    if match:
        tags[int(match[1], 16)] = (int(match[2], 16), raw, Path(row["path"]).name[:-3])
assert len(verified) == 80
fixture_path = SOURCE / "v2/internal/bap/testdata/key-awaits-source-contract.json"
fixture_raw = fixture_path.read_bytes()
assert digest(fixture_raw) == "1f40b1d2a3f94f9383485fa80f204c799015ba35f8beb6f1aec328bd51d9b323"
fixture = json.loads(fixture_raw)
assert len(fixture["raw_spans"]) == 9
for span in fixture["raw_spans"]:
    raw = tags[int(span["tag"], 16)][1]
    assert span["offset"] == 0 and span["length"] == span["source_bytes"] == len(raw)
    assert raw.hex() == span["raw_hex"] and digest(raw) == span["source_sha256"]

full_compressed = (EVIDENCE / integrity["full_catalog_path"]).read_bytes()
assert digest(full_compressed) == integrity["full_catalog_sha256"]
full = json.loads(gzip.decompress(full_compressed))
selected = {int(obj["tag"], 16) for obj in full["objects"]}
catalog = reader.build_catalog(tags, selected)
assert {obj["tag"]: obj["slots"] for obj in catalog["objects"]} == {
    obj["tag"]: obj["slots"] for obj in full["objects"]}
root = tags[0x80C0200A][1]
phase_offsets = reader.array(root, 0x3C, 0x8080073F, 8)
phases = [f"{reader.word(root, offset):08x}" for offset in phase_offsets]
assert phases == ["daa4094e"]
scenario = reader.parse_scenario(root)
scenes = []
for state in scenario["states"]:
    scene = reader.scene_objects(tags, int(state["entry_tag"], 16))
    roster = reader.scene_roster(catalog, scene["objects"], scene["map_bubble"], scene["object_groups"])
    movies = [row for row in roster if row["variant"] == 6]
    scenes.append(dict(index=scene["map_bubble"] * 8 + state["state_index"],
                       state_hash=state["state_hash"], objects=scene["objects"],
                       families=dict(Counter(row["variant"] for row in roster)), movies=movies))
assert sorted(row["index"] for row in scenes) == [0, 1, 8, 16]
movies = [(scene["index"], movie) for scene in scenes for movie in scene["movies"]]
assert len(movies) == 1 and movies[0][0] == 1
assert (movies[0][1]["key"], movies[0][1]["index"]) == ("4af77754", 0)
families = Counter(slot["variant"] for obj in catalog["objects"] for slot in obj["slots"])
assert not set(families).intersection({1, 2, 5, 11, 40})
save("source-review.json", dict(
    node=192, activity="fcaa4806", scenario="80c0200a", phase=phases,
    verified_packet_artifacts=verified, raw_tag_files=len(tags), complete_fixture_spans=9,
    fixture_sha256=digest(fixture_raw), three_object_slot_arrays_equal=True,
    full_catalog_compressed_sha256=digest(full_compressed),
    full_catalog_raw_sha256=digest(gzip.decompress(full_compressed)),
    normalized_catalog_sha256=digest((SOURCE / "v2/internal/bap/content/key-awaits_sensor_catalog.json").read_bytes()),
    phase_offsets=phase_offsets, scenes=scenes, full_object_families=dict(families),
    limits=["80 packet artifacts include compressed logs/metadata and raw tags; they are not80 independent source films.",
            "Repeated unplaced object/F59/F60 slots are not another playback owner.",
            "No separate declared speech/music/combat producer justifies duplicating film-owned content.",
            "Source identity does not establish native playhead continuity, audible score or current readiness."],
))
controls = dict(
    correct_single_placed_film_accepted=(len(movies) == 1 and movies[0][0] == 1),
    unplaced_duplicate_not_counted=(families[6] > len(movies)),
    awoken_registry_rejected=(movies[0][1]["key"] != "4af77757"),
    duplicate_standalone_audio_combat_rejected=(not set(families).intersection({1, 2, 5, 11, 40})),
    limits=["Identity/census controls only; actual admission/foreign-retirement/write tests run independently."],
)
assert all(value for value in controls.values() if isinstance(value, bool))
save("source-identity-controls.json", controls)
print("80 packet artifacts, nine complete spans, three object arrays and one placed film verified")
