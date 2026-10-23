#!/usr/bin/env python3
"""Read-only Hero source/capture audit; no ELF, game or server is invoked.

Run from the repository root. Output is a compact verification result. Full
schema interpretations remain credited to the pinned October 14 review.
"""

from collections import Counter
import gzip
import hashlib
import json
from pathlib import Path
import sys

sys.dont_write_bytecode = True
sys.path.insert(0, "tools")
from analyze_collection_trial import incident
from analyze_story_sensors import sensor_records


def sha(data):
    return hashlib.sha256(data).hexdigest()


def pin(path):
    data = path.read_bytes()
    return {"path": str(path), "bytes": len(data), "sha256": sha(data)}


root = Path("captures/ps3/analysis/20261014-black-garden-native-completion/ending203")
receipt_path = root / "receipt.json"
receipt = json.loads(receipt_path.read_text())
verified = []
for item in receipt["artifacts"] + receipt["accepted_references"]:
    path = Path(item["path"]) if item["path"].startswith("captures/") else root / item["path"]
    actual = pin(path)
    assert (actual["bytes"], actual["sha256"]) == (item["bytes"], item["sha256"]), str(path)
    verified.append(actual)

review_path = root / "independent-ending-native-review.json"
review = json.loads(review_path.read_text())
assert review["owner_receipt_sha256"] == sha(receipt_path.read_bytes())
safe_path = root / "ending203-complete-safe-inners.jsonl.gz"
assert review["safe_source_sha256"] == sha(safe_path.read_bytes())
freeze = json.loads((root / "ending-orbit-freeze.json").read_text())
raw = gzip.decompress(safe_path.read_bytes())
assert sha(raw) == freeze["decoded_jsonl_sha256"]
rows = [json.loads(line) for line in raw.splitlines()]
assert len(rows) == freeze["safe_records"]
assert dict(Counter(str(row["inner_kind"]) for row in rows)) == freeze["safe_kind_counts"]
frames = {row["frame_order"]: row for row in rows}

# Decode every retained incident envelope and every S05 record boundary with
# the current tools. Typed authority/incident fields are reused from the pinned
# independent native-schema review, rather than inferred from these headers.
envelopes = []
s05_count = 0
for row in rows:
    body = bytes.fromhex(row["inner_hex"])
    if row["inner_kind"] == 18:
        decoded = incident(body)
        assert decoded["arguments"] == []
        envelopes.append({"frame": row["frame_order"], "events": decoded["events"],
                          "payload_sha256": sha(bytes.fromhex(decoded["payload_hex"]))})
    elif row["inner_kind"] == 5:
        s05_count += len(sensor_records(body, True)["records"])
assert s05_count == review["s05_records"]
for item in review["movie_incidents"]:
    row = frames[item["frame_order"]]
    assert (row["inner_kind"], row["conn_index"], row["frame_ts"]) == (18, item["conn_index"], item["frame_ts"])
    assert incident(bytes.fromhex(row["inner_hex"]))["events"] == [item["event"]]

catalog_path = Path("v2/internal/bap/content/heroes-return_sensor_catalog.json")
fixture_path = Path("v2/internal/bap/testdata/heroes-return-source-contract.json")
catalog = json.loads(catalog_path.read_text())
fixture = json.loads(fixture_path.read_text())
assert sha(catalog_path.read_bytes()) == fixture["catalog_sha256"]
for span in fixture["raw_spans"]:
    data = bytes.fromhex(span["raw_hex"])
    assert span["offset"] == 0 and len(data) == span["length"] == span["source_bytes"]
    assert sha(data) == span["source_sha256"]
assert len(fixture["raw_spans"]) == fixture["source_complete_raw_count"] == 57

requirements = {item["index"]: item for item in fixture["source_scene_requirements"]}
scenes = []
unique = {}
for scene in catalog["scenario"]["scenes"]:
    index = scene["map_bubble"] * 8 + scene["state_index"]
    identities = {(item["key"], item["variant"], item["index"]) for item in scene["sensors"]}
    expected = requirements[index]
    assert identities == {tuple(item) for item in expected["identities"]}
    assert len(identities) == expected["count"]
    for item in scene["sensors"]:
        identity = (item["key"], item["variant"], item["index"])
        unique[identity] = item
    scenes.append({"index": index, "state_hash": scene["state_hash"],
                   "entry_tag": scene["entry_tag"], "sensor_count": len(identities),
                   "families": dict(sorted(Counter(str(item["variant"]) for item in scene["sensors"]).items()))})
families = dict(sorted(Counter(str(item["variant"]) for item in unique.values()).items()))
movies = [item for item in unique.values() if item["variant"] == 6]
assert len(movies) == 1
assert (movies[0]["key"], movies[0]["index"]) == ("5c6751f4", 0)
assert not {1, 2, 5, 11, 40}.intersection(item["variant"] for item in unique.values())

out = {
    "format_version": 1, "status": "pass", "native_actions": 0,
    "scope": "Current source census and retained prior-native evidence verification; not a new native run or full schema re-decode",
    "input_receipt": pin(receipt_path), "verified_receipt_entries": verified,
    "independent_native_review": pin(review_path),
    "safe_records": len(rows), "s05_records_fully_framed": s05_count,
    "c12_envelopes": envelopes,
    "prior_review_schema_scope": {"whole_c06": review["whole_c06"], "c06_records": review["c06_records"],
                                 "movie_started_to_retired_seconds": review["movie_started_to_retired_seconds"],
                                 "movie_incidents": review["movie_incidents"],
                                 "terminal_lifetime": [item for item in review["lifetimes"] if item["enum_phase"] == 8]},
    "source": {"catalog": pin(catalog_path), "fixture": pin(fixture_path),
               "raw_resource_count": 57, "scenes": scenes, "unique_runtime_families": families,
               "placed_movies": movies,
               "excluded_parallel_producers": "No F1/F2 population, F5 sequence, F11 music or F40 performance in complete five-slice runtime catalogue"},
    "tool_inputs": [pin(Path(p)) for p in ("tools/analyze_collection_trial.py", "tools/analyze_story_sensors.py", "tools/verify_bubble_roundtrip.py")],
}
print(json.dumps(out, indent=2))
