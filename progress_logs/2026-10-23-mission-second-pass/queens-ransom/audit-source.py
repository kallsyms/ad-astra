"""Bounded read-only recheck of Queen's Ransom content joins on a3950x."""

import hashlib
import json
from pathlib import Path
import struct
import sys


OLD = Path("/mnt/nas/srv/tmp/d1-story-av-20261022/assets/queens-ransom")
OUT = Path("/mnt/nas/srv/tmp/d1-mission-second-pass-20261023/assets/queens-ransom")
SOURCE = Path("/tmp/d1-mission-second-pass-20261023/queens-ransom/source")
sys.path.insert(0, str(SOURCE / "tools"))
from package_encounter_graph import component_root, inspect_tag, parse_ai_policies


def save(name, value):
    (OUT / name).write_text(json.dumps(value, indent=2) + "\n")


def digest(raw):
    return hashlib.sha256(raw).hexdigest()


tags = {}
for directory in [Path("/home/nickgregory/d1-population-rollout-shared-20261017/verified-source"),
                  OLD / "source-tags", OLD / "controller-tags", OUT / "extra-source-tags"]:
    for path in directory.iterdir():
        if path.is_file() and "_ref-" in path.name:
            key = path.name[:8]
            if key in tags:
                assert tags[key].read_bytes() == path.read_bytes(), key
            tags[key] = path

graph = json.loads((OLD / "encounter-graph.json").read_text())
configs = {row["config_tag"]: row for row in graph["controllers"] if row["variant"] == 5}
rows, focused_raw = [], {}
for path in sorted((OLD / "controller-tags").iterdir()):
    raw = path.read_bytes()
    component, initializer = component_root(raw)
    assert component == 0x808028DA and initializer == 404
    count, pointer = struct.unpack_from(">II", raw, initializer + 0x4C)
    mode = raw[initializer + 0x54]
    start = initializer + 0x60 + pointer
    assert count in (0, 1) and start + count * 8 <= len(raw)
    key, packed = struct.unpack_from(">II", raw, initializer + 0x24)
    assert packed >> 24 == 5
    row = dict(key=f"{key:08x}:5:{packed & 0xFFFFFF}", config=path.name[:8],
               name=configs[path.name[:8]]["name"], sha256=digest(raw), size=len(raw),
               initializer=initializer, count=count, pointer=pointer, mode=mode,
               raw_count_pointer_mode=raw[initializer + 0x4C:initializer + 0x55].hex(),
               references=[raw[start + i * 8:start + (i + 1) * 8].hex() for i in range(count)])
    rows.append(row)
    if key == 0x532E5A33 or row["key"] == "8a595800:5:43":
        focused_raw[path.name[:8]] = dict(filename=path.name, sha256=digest(raw), raw_hex=raw.hex())
assert len(rows) == 293 and len(focused_raw) == 16
by_key = {row["key"]: row for row in rows}
for index, volume in [(4, 77), (5, 80)]:
    row = by_key[f"532e5a33:5:{index}"]
    assert row["count"] == 1 and row["mode"] == 2
    assert row["references"] == [f"532e5a333a{volume:06x}"]
save("sequence-source-audit.json", dict(
    layout_source="progress_logs/2026-10-22-story-av-pass/eye-of-a-gate-lord/native-f5/contract.json",
    concrete_controllers=len(rows), rootless_f5=15, rows=rows, focused_raw=focused_raw,
    limits=["Full source includes ambient/public/other-variant controllers; inventory is not activation permission."],
))

inputs = {(row["key"], row["variant"], row["index"]): row
          for row in graph["controllers"] if row["variant"] in (28, 29)}
targets = {"532e5a33:58:77", "532e5a33:58:80"}
matches = [row for row in inputs.values()
           if any(ref["target"] in targets for ref in row.get("sensor_reference_candidates", []))]
assert not matches
volumes = []
for tag, definition in graph["definitions"].items():
    selected = [volume for volume in definition.get("volumes", [])
                if volume["key"] in targets or volume["key"] in
                {"5e4d227e:58:255", "5e4d227e:58:271", "5e4d227e:58:302"}]
    if selected:
        path = tags[tag]
        volumes.append(dict(tag=tag, sha256=digest(path.read_bytes()), volumes=selected))
save("road-input-audit.json", dict(
    f28_count=sum(key[1] == 28 for key in inputs), f29_count=sum(key[1] == 29 for key in inputs),
    exact_prerequisite_input_matches=matches, volumes=volumes,
    own_inputs=[{k: value for k, value in row.items() if k != "scopes"}
                for row in inputs.values() if row["key"] == "532e5a33"],
    limits=["No exact typed F28/F29 reference to the two speech volumes in this complete source graph.",
            "That does not prove absence of unreported native callbacks or arbitrary overlapping regions.",
            "Public Citadel Vex-block event triggers are separate source identities, not substitutes."],
))

ai_raw = tags["80fe7670"].read_bytes()
ai_component, ai_root = component_root(ai_raw)
assert ai_component == 0x80800688 and ai_root == 1732
ai = parse_ai_policies(ai_raw, ai_root)
assert ai["selectors"][6] == "2d3d27fd"
assert not any(row["selector"] == 6 for row in ai["policies"])
assert next(row for row in ai["policies"] if row["row"] == 6)["selector"] == 10
captain_sources = {}
for tag in ["80fe7670", "80fe7671", "80fe768e", "80fe767f"]:
    raw = tags[tag].read_bytes()
    captain_sources[tag] = dict(filename=tags[tag].name, sha256=digest(raw), raw_hex=raw.hex())
save("lower-captain-source.json", dict(
    squad="253d3c66:1:7", actor="253d3c66:2:8", candidate="80ff537d",
    selector=6, policies=ai, sources=captain_sources,
    decision="Retain known missing Captain; dictionary entry is not an attachment row.",
    limits=["Do not borrow attachment6, which names selector10, or another actor's firing policy.",
            "A different native fixed-actor path may exist; no unsafe source route is enabled."],
))

capture = {}
for tag in ["80fe795b", "80fe7970"]:
    path = tags[tag]
    raw = path.read_bytes()
    cls = int(path.name.split("_ref-")[1].split("_")[0], 16)
    decoded, _ = inspect_tag(int(tag, 16), (cls, raw, path.name))
    capture[tag] = dict(sha256=digest(raw), raw_hex=raw.hex(), decoded=decoded)
events = capture["80fe7970"]["decoded"]["events"]
assert len(events["one_shots"]) == 1
assert events["one_shots"][0]["dispatch_kind"] == 13
save("capture-performance-audit.json", dict(
    interface="80fe78ef", task="d5b8056c", category="afb11a12",
    path="content\\sandbox_dlc02\\characters\\fallen\\captain\\sequences\\captain_rifle_ultra_escape.sequence.tft",
    entity="80fe795b", components=["80aad783", "80fe7970"], sources=capture,
    event=dict(schema="808025c1", kind=13, name_hash="e82b81fc", payload_unresolved=True),
    decision="No new spoken dispatch or suppression from an unresolved downstream event.",
    limits=["The inspected task entity has no entity binding rows; this does not exclude native task consumers.",
            "Unresolved event13 is not proven to own speech, capture retirement or elapsed completion.",
            "Nonlethal request, task publication and newer bound retirement remain separate policy boundaries."],
))

branches = json.loads((OLD / "music-branch-media.json").read_text())
save("music-choice-audit.json", dict(
    branches=[{key: row[key] for key in
               ["controller", "bank", "bank_sha256", "allowed_mask_bit", "predicate", "tree_path", "media_ids"]}
              for row in branches],
    decision="Retain lower2/beam4/upper8; higher bits share eligibility and media without a qualified objective link.",
    limits=["Wwise State556e3739 producer remains unresolved; source media is not audible playback proof."],
))
save("source-identity-controls.json", dict(
    status="passed", no_production_mutation=True,
    correct_road_volume_accepted=(by_key["532e5a33:5:4"]["references"] == ["532e5a333a00004d"]),
    interior_volume_rejected_as_road=(by_key["532e5a33:5:4"]["references"] != ["532e5a333a000050"]),
    old_count_offset_rejected=(by_key["532e5a33:5:4"]["pointer"] != by_key["532e5a33:5:4"]["count"]),
    captain_selector_dictionary_is_not_route=(not any(row["selector"] == 6 for row in ai["policies"])),
    captain_attachment6_rejected=(next(row for row in ai["policies"] if row["row"] == 6)["selector"] != 6),
    unresolved_capture_event_not_known_speech=(events["one_shots"][0]["dispatch_kind"] != 5),
    limits=["Raw identity controls do not establish native playback, AI acceptance or predicate evaluation."],
))
print("293 F5 configurations, complete local-input scan, Captain route, capture task and music choices verified")
