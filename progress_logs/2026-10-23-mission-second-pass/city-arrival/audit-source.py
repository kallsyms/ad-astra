"""City catalogue/provenance census and immutable hardware-oracle comparison.

The bounded raw-tag extractor attempt failed. This audit explicitly reuses the
accepted installed-source provenance rather than claiming new raw-tag equality.
"""

from collections import Counter
import gzip
import hashlib
import json
from pathlib import Path


SOURCE = Path("/tmp/d1-mission-second-pass-20261023/city-arrival/source")
OUT = Path("/mnt/nas/srv/tmp/d1-mission-second-pass-20261023/assets/city-arrival")
OLD = Path("/mnt/nas/srv/tmp/d1-story-av-20261022/assets/city-arrival")


def digest(raw):
    return hashlib.sha256(raw).hexdigest()


def save(name, value):
    (OUT / name).write_text(json.dumps(value, indent=2) + "\n")


prior = json.loads((OUT / "oracle-source-inventory.json").read_text())
catalogues = {}
for name, scene_count, sensor_count in [("city", 6, 23), ("city_world", 4, 21)]:
    path = SOURCE / f"v2/internal/bap/content/{name}_sensor_catalog.json"
    raw = path.read_bytes()
    data = json.loads(raw)
    scenes = data["scenario"]["scenes"]
    assert len(scenes) == scene_count
    sensors = {(row["key"], row["variant"], row["index"]): row
               for scene in scenes for row in scene["sensors"]}
    families = dict(Counter(key[1] for key in sensors))
    assert len(sensors) == sensor_count
    expected = prior["census"][name]
    assert {str(key): value for key, value in families.items()} == expected["families"]
    assert data["provenance"]["source_hashes"] == expected["source_hashes"]
    assert data["provenance"]["scenario_sha256"] == expected["scenario_sha256"]
    assert not set(families).intersection({1, 2, 5, 11, 40})
    catalogues[name] = dict(
        path=str(path.relative_to(SOURCE)), sha256=digest(raw),
        scenario=data["scenario"]["tag"], scene_count=scene_count,
        unique_controllers=sensor_count, families=families,
        source_provenance=data["provenance"],
        scenes=[dict(map_bubble=scene["map_bubble"], state_index=scene["state_index"],
                     state_hash=scene["state_hash"], entry_tag=scene["entry_tag"],
                     movies=[row for row in scene["sensors"] if row["variant"] == 6])
                for scene in scenes],
    )
city = catalogues["city"]
movies = [(scene["map_bubble"] * 8 + scene["state_index"], movie)
          for scene in city["scenes"] for movie in scene["movies"]]
assert [(scene, movie["key"], movie["index"]) for scene, movie in movies] == [
    (25, "2fe7dbe6", 0), (26, "2fe7dbe6", 1)]
extract = json.loads((OUT / "source-extract-receipt.json").read_text())
assert extract["returncode"] != 0 and not extract["files"]
save("source-review.json", dict(
    node=162, activity="6eaf0959", catalogues=catalogues,
    reused_installed_provenance_equal=True, fresh_raw_tag_verification=False,
    failed_extract_receipt="source-extract-receipt.json",
    limits=["Fresh four-tag extraction aborted in tag_meta before writing any bytes; root cause unqualified.",
            "Complete existing source provenance/census is reused, not newly re-extracted raw evidence.",
            "No F1/F2/F5/F11/F40 declaration does not establish silence or independent acoustic playback.",
            "Film retirement and client-owned Tower selection are independently checked by actual hardware/writer tests."],
))
save("source-identity-controls.json", dict(
    city_world_does_not_create_movie=(catalogues["city_world"]["families"].get(6, 0) == 0),
    exact_two_city_film_owners=(len(movies) == 2),
    own_scene_order_preserved=([scene for scene, _ in movies] == [25, 26]),
    duplicate_standalone_av_combat_rejected=(not set(city["families"]).intersection({1, 2, 5, 11, 40})),
    limits=["Catalogue/provenance controls; raw extraction failure remains explicit."],
))

def events(path):
    return [json.loads(line) for line in path.read_text().splitlines() if line.startswith("{")]


current = events(OUT / "focused.log")
frozen = events(OLD / "final-tests.jsonl")
passes = [row["Test"] for row in current if row.get("Action") == "pass" and "Test" in row]
old_passes = [row["Test"] for row in frozen if row.get("Action") == "pass" and "Test" in row]
assert sorted(passes) == sorted(old_passes)
needles = ["result row", "complete selected retirement/phase window",
           "complete final-retirement selected window", "unload diagnostic generated",
           "complete selected S05 stages"]


def diagnostics(rows):
    result = []
    for row in rows:
        text = row.get("Output", "")
        for needle in needles:
            if needle in text:
                result.append(dict(test=row.get("Test"), output=text[text.index(needle):].strip()))
                break
    return result


fresh_diagnostics = diagnostics(current)
old_diagnostics = diagnostics(frozen)
assert fresh_diagnostics == old_diagnostics
assert len([row for row in fresh_diagnostics if row["output"].startswith("result row")
            and row["output"].endswith("exacttrue")]) == 5
capture = SOURCE / "captures/ps3/analysis/guardian-intro/reassembled-city-arrival.jsonl"
save("oracle-comparison.json", dict(
    top_level_passes=sum("/" not in name for name in passes), total_passes=len(passes),
    identical_frozen_test_invariants=True, identical_fixed_oracle_diagnostics=True,
    diagnostics=fresh_diagnostics,
    original_hardware=dict(path=str(capture.relative_to(SOURCE)), size=capture.stat().st_size,
                           sha256=digest(capture.read_bytes())),
    frozen_log=dict(path=str(OLD / "final-tests.jsonl"), sha256=digest((OLD / "final-tests.jsonl").read_bytes())),
    limits=["Five-row applied-load result oracle is exact without supplied dispatch.",
            "Other supplied-dispatch windows do not recover retail scheduler timing; immediate-clock gaps remain.",
            "Original hardware oracle is separate from qualified2017/2020 video clocks and historical server-native acceptance.",
            "No full retail/native playhead continuity or new audiovisual acceptance is claimed."],
))
print("City/city_world census and unchanged original hardware-oracle diagnostics verified")
