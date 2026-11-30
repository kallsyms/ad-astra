#!/usr/bin/env python3
"""Compare complete authored population rosters with offline builder output.

Extraction reparses raw scenario resources, independently of serving registry
filters. Missing source, unsupported placements and unprobed effects remain
unresolved; neither source presence nor positive demand proves reachability.
"""

import argparse
from collections import Counter
import csv
import fcntl
import gzip
import hashlib
import json
import os
from pathlib import Path
import subprocess
import sys
import tempfile
import uuid


REPO = Path(__file__).resolve().parents[1]


def digest(blob):
    return hashlib.sha256(blob).hexdigest()


def write_json(path, value):
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(json.dumps(value, indent=2) + "\n")


def source_error(stage, error, **identity):
    return dict(stage=stage, reason=f"{type(error).__name__}: {error}", **identity)


def load_catalog_json(content_dir, name):
    gz_path = content_dir / f"{name}_sensor_catalog.json.gz"
    if gz_path.exists():
        with gzip.open(gz_path, "rt", encoding="utf-8") as handle:
            return json.load(handle)
    path = content_dir / f"{name}_sensor_catalog.json"
    if path.exists():
        return json.loads(path.read_text())
    return None


def requested_scenarios(args):
    result = {}
    for catalog in args.catalog or []:
        value = load_catalog_json(args.content, catalog)
        if value is None:
            raise FileNotFoundError(args.content / f"{catalog}_sensor_catalog.json.gz")
        result[catalog] = int(value["scenario"]["tag"], 16)
    for value in args.scenario or []:
        catalog, tag = value.split("=", 1)
        selected = int(tag, 16)
        if catalog in result and result[catalog] != selected:
            raise ValueError(f"conflicting scenario selector for {catalog}")
        result[catalog] = selected
    if not result:
        raise ValueError("at least one --catalog or --scenario NAME=HEX is required")
    return result


def build_placed_catalog(tags, selected):
    """Decode actual placed configurations without scanning unrelated configs.

    The base builder still validates slots, descriptors and indirect shapes.
    Only configurations reached from the selected object placements can bind a
    resource. Unplaced configurations with reused registry IDs are not inputs.
    """
    import package_sensor_catalog as package

    scoped = {}
    for tag in selected:
        scoped[tag] = tags[tag]
        obj = package.parse_object(tags[tag][1])
        for placement in obj["placements"]:
            requested = set(placement["placed_tags"])
            if placement["entity_placement_tag"] != "ffffffff":
                requested.add(placement["entity_placement_tag"])
            for value in requested:
                child = int(value, 16)
                if child not in tags:
                    continue
                scoped[child] = tags[child]
                cls, blob, _ = tags[child]
                if cls == package.INDIRECT_CLASS and len(blob) == 48 and blob != bytes(48):
                    target = package.word(blob, 12)
                    if target in tags:
                        scoped[target] = tags[target]
    return package.build_catalog(scoped, selected)


def extract_scenario(tags, conflicts, name, tag):
    import package_sensor_catalog as package
    import public_world_catalog as world

    result = dict(scenario_tag=f"{tag:08x}", source_complete=False,
                  roster_complete=False, candidates_complete=False,
                  scenes=[], fixed_actor_bindings=[], descriptors=[],
                  missing_candidate_definitions=[], source_hashes={}, unresolved=[])
    try:
        raw = tags[tag][1]
        authored = package.parse_scenario(raw)
    except (KeyError, ValueError, IndexError) as error:
        result["unresolved"].append(source_error("scenario", error))
        return result
    result.update(scenario_name=authored["name"], scenario_sha256=digest(raw))
    if f"{tag:08x}" in conflicts:
        result["unresolved"].append(dict(stage="scenario", reason="conflicting source revisions"))
        return result
    resolved_scenes, selected = [], set()
    for state in authored["states"]:
        scene = dict(**state, sensors=[], roster_complete=False)
        try:
            scene.update(package.scene_objects(tags, int(state["entry_tag"], 16)))
            selected.update(int(value, 16) for value in scene["objects"])
        except (KeyError, ValueError, IndexError) as error:
            result["unresolved"].append(source_error(
                "scene_resources", error, state_hash=state["state_hash"], entry_tag=state["entry_tag"]))
        resolved_scenes.append(scene)
    try:
        catalog = build_placed_catalog(tags, selected) if selected else None
    except (KeyError, ValueError, IndexError) as error:
        result["unresolved"].append(source_error("catalog", error))
        catalog = None
    for scene in resolved_scenes:
        if catalog is None or "objects" not in scene:
            result["scenes"].append(scene)
            continue
        try:
            used_conflicts = conflicts.intersection(catalog["sources"])
            if used_conflicts:
                raise ValueError(f"conflicting used sources {sorted(used_conflicts)}")
            missing = set()
            for obj in catalog["objects"]:
                if obj["tag"] not in scene["objects"]:
                    continue
                for placement in obj["placements"]:
                    for value in placement["placed_tags"]:
                        entry = tags.get(int(value, 16))
                        if entry is None:
                            missing.add(value)
                        elif entry[0] == package.INDIRECT_CLASS and len(entry[1]) == 48 and entry[1] != bytes(48):
                            target = package.word(entry[1], 12)
                            if target != package.ABSENT and target not in tags:
                                missing.add(f"{target:08x}")
            if missing:
                raise ValueError(f"missing placed sources {sorted(missing)}")
            scene["sensors"] = [row for row in package.scene_roster(
                catalog, scene["objects"], scene["map_bubble"], scene["object_groups"])
                if row["variant"] in (1, 2)]
            scene["roster_complete"] = True
            result["source_hashes"].update({key: row["sha256"]
                                            for key, row in catalog["sources"].items()})
            for obj in catalog["objects"]:
                if obj["tag"] not in scene["objects"]:
                    continue
                for placement in obj["placements"]:
                    if placement["map_bubble"] not in (-1, scene["map_bubble"]):
                        continue
                    for binding in placement["bindings"]:
                        if binding["variant"] not in (1, 2, 3):
                            continue
                        config = tags[int(binding["config_tag"], 16)][1]
                        offset = binding["descriptor_offset"]
                        descriptor = dict(binding, object=obj["tag"], map_bubble=scene["map_bubble"],
                                          placement_map_bubble=placement["map_bubble"],
                                          state_index=scene["state_index"],
                                          config_sha256=digest(config))
                        result["descriptors"].append(descriptor)
                        if binding["variant"] == 2:
                            result["fixed_actor_bindings"].append(dict(
                                **descriptor, squad_key=f"{package.word(config, offset + 68):08x}",
                                squad_packed=f"{package.word(config, offset + 72):08x}"))
        except (KeyError, ValueError, IndexError) as error:
            result["unresolved"].append(source_error(
                "scene_roster", error, state_hash=scene["state_hash"], entry_tag=scene["entry_tag"]))
        result["scenes"].append(scene)
    result["roster_complete"] = all(scene["roster_complete"] for scene in result["scenes"])
    try:
        candidates, missing = world.export(tags, tag, resource_groups=(0, 1, 2), catalog_builder=build_placed_catalog)
        result.update(candidates=candidates, missing_candidate_definitions=missing)
        consumed = {squad["definition_tag"]
                    for scene in candidates["scenes"] for squad in scene["squads"]}
        consumed.update(squad["ai_objective"]["config_tag"]
                        for scene in candidates["scenes"] for squad in scene["squads"]
                        if squad.get("ai_objective"))
        candidate_conflicts = sorted(conflicts.intersection(consumed))
        result["source_hashes"].update({key: digest(tags[int(key, 16)][1]) for key in consumed})
        result["candidates_complete"] = not missing and not candidate_conflicts
        if missing:
            result["unresolved"].append(dict(stage="candidates", reason="missing candidate definitions", tags=missing))
        if candidate_conflicts:
            result["unresolved"].append(dict(stage="candidates", reason="conflicting consumed candidate sources", tags=candidate_conflicts))
    except (KeyError, ValueError, IndexError) as error:
        result["unresolved"].append(source_error("candidates", error))
    result["source_complete"] = result["roster_complete"] and result["candidates_complete"]
    print(f"{name}: {sum(s['roster_complete'] for s in result['scenes'])}/{len(result['scenes'])} "
          f"complete scenes; candidates_complete={result['candidates_complete']}", file=sys.stderr)
    return result


def extract(args):
    import package_sensor_catalog as package

    tags, conflicts = {}, set()
    for directory in args.tags:
        incoming = package.load_tags(directory)
        for tag, entry in incoming.items():
            if tag in tags and tags[tag][:2] != entry[:2]:
                conflicts.add(f"{tag:08x}")
            else:
                tags[tag] = entry
    result, cache = {}, {}
    for name, tag in requested_scenarios(args).items():
        if tag not in cache:
            cache[tag] = extract_scenario(tags, conflicts, name, tag)
        result[name] = cache[tag]
    write_json(args.output, result)
    if args.summary:
        write_json(args.summary, {name: {
            key: value[key] for key in ("scenario_tag", "source_complete", "roster_complete",
                                        "candidates_complete", "missing_candidate_definitions", "unresolved")}
            | {"scene_count": len(value["scenes"]),
               "complete_scene_count": sum(s["roster_complete"] for s in value["scenes"])}
            for name, value in result.items()})
    return 0


def sensor_identity(row):
    return row.get("key", row.get("registry")), row.get("variant", row.get("family")), row["index"]


def command_scope(command, scene):
    """Only a qualified scene request proves that scene's builder capability.

    Older exports have no scene information. Retain their positive command as
    unscoped evidence rather than propagating it across every repeated registry.
    """
    index = scene["map_bubble"] * 8 + scene["state_index"]
    if command.get("scene_index") is not None:
        return "exact" if command["scene_index"] == index else "other"
    indices = command.get("scene_indices", [])
    if len(indices) == 1:
        return "exact" if indices[0] == index else "other"
    if indices and index not in indices:
        return "other"
    return "unresolved"


def compare(args):
    raw = json.loads(args.rosters.read_text())
    runtime = json.loads(args.runtime.read_text())
    commands = runtime.get("positive_commands", [])
    rows, summaries = [], []
    for name in args.catalog or sorted(raw):
        source = raw[name]
        content = getattr(args, "content", REPO / "v2/internal/bap/content")
        catalog = load_catalog_json(content, name)
        retained = None
        if catalog is not None:
            if catalog["scenario"]["tag"] != source["scenario_tag"]:
                raise ValueError(f"{name}: serving catalog selects another scenario")
            retained = {(s["map_bubble"], s["state_index"], sensor_identity(r))
                        for s in catalog["scenario"]["scenes"] for r in s["sensors"]}
        observed_nodes = {row["node"] for row in commands if row["catalog"] == name and row.get("node") is not None}
        observed_nodes.update(row["node"] for row in runtime.get("requests", [])
                              if row.get("catalog") == name and row.get("node") is not None)
        if args.node is None and len(observed_nodes) > 1:
            raise ValueError(f"{name}: multiple observed nodes {sorted(observed_nodes)}; select --node explicitly")
        node = args.node if args.node is not None else next(iter(observed_nodes), None)
        candidates = {(s["map_bubble"], s["state_index"], r["key"], r["index"]): r
                      for s in source.get("candidates", {}).get("scenes", []) for r in s["squads"]}
        positive = {}
        for command in commands:
            if command["catalog"] == name and (node is None or command.get("node") == node):
                positive.setdefault(sensor_identity(command), []).append(command)
        fixed_parents = {}
        for binding in source.get("fixed_actor_bindings", []):
            actor = binding["key"], 2, binding["index"]
            packed = int(binding["squad_packed"], 16)
            if actor in positive and packed >> 24 == 1:
                parent = binding["squad_key"], 1, packed & 0xffff
                parent_scope = binding["map_bubble"], binding.get("state_index"), parent
                fixed_parents.setdefault(parent_scope, []).extend(positive[actor])
        for scene in source["scenes"]:
            for sensor in scene["sensors"]:
                if sensor["variant"] not in (1, 2):
                    continue
                key = sensor_identity(sensor)
                direct = positive.get(key, [])
                parents = fixed_parents.get((scene["map_bubble"], scene["state_index"], key), [])
                parents += fixed_parents.get((scene["map_bubble"], None, key), [])
                dynamic = [r for r in direct if command_scope(r, scene) == "exact"]
                fixed = [r for r in parents if command_scope(r, scene) == "exact"]
                unscoped = [r for r in direct + parents if command_scope(r, scene) == "unresolved"]
                candidate = candidates.get((scene["map_bubble"], scene["state_index"], sensor["key"], sensor["index"]))
                activation = "unobserved"
                if dynamic:
                    activation = "squad_demand" if sensor["variant"] == 1 else "enabled_actor"
                elif fixed:
                    activation = "fixed_actor"
                elif unscoped:
                    activation = "unscoped_positive"
                parent_bindings = [
                    {"registry": binding["squad_key"], "packed": binding["squad_packed"],
                     "config_tag": binding.get("config_tag"), "descriptor_offset": binding.get("descriptor_offset")}
                    for binding in source.get("fixed_actor_bindings", [])
                    if sensor["variant"] == 2 and binding["key"] == sensor["key"] and binding["index"] == sensor["index"]
                    and binding["map_bubble"] == scene["map_bubble"] and binding.get("state_index", scene["state_index"]) == scene["state_index"]
                ]
                rows.append(dict(activity=name, catalog=name, scenario=source["scenario_tag"],
                    node=node,
                    map_bubble=scene["map_bubble"], state_index=scene["state_index"], state_hash=scene["state_hash"],
                    **sensor, family=sensor["variant"], resource_group=sensor["resource_groups"],
                    source_scene_public=scene.get("public"),
                    retained_in_runtime_catalog=(scene["map_bubble"], scene["state_index"], key) in retained if retained is not None else None,
                    serving_admission="unprobed; catalog retention alone does not establish scene/service ownership",
                    existing_activation=activation,
                    activation_observations=dynamic + fixed + unscoped,
                    classification="activated" if dynamic or fixed else "unknown",
                    prerequisites=[], evidence=[], decision="unreviewed",
                    candidate_definition=candidate if sensor["variant"] == 1 else None,
                    fixed_actor_parent_bindings=parent_bindings,
                    source_complete=source.get("source_complete", False)))
        own = [row for row in rows if row["catalog"] == name]
        summaries.append(dict(activity=name, catalog=name, scenario=source["scenario_tag"],
            node=node,
            source_complete=source.get("source_complete", False),
            roster_counts=dict(Counter(row["existing_activation"] for row in own)) if source.get("roster_complete", False) else None,
            roster_by_family=dict(Counter(row["family"] for row in own)) if source.get("roster_complete", False) else None,
            observed_source_rows=len(own), checks=[], native_needed=[], changes=[],
            unresolved=source.get("unresolved", []) + runtime.get("unresolved", []),
            limitations=["Positive builder capability is not script reachability, native allocation, timing or retail completeness.",
                         "Unobserved activation includes unrequested effects and unsupported custom adapters; it is not a missing-population conclusion."]))
    write_json(args.output_dir / "groups.json", rows)
    write_json(args.output_dir / "summary.json", summaries)
    with (args.output_dir / "groups.csv").open("w", newline="") as handle:
        fields = ["activity", "catalog", "scenario", "map_bubble", "state_index", "key", "family", "index", "name", "resource_group", "existing_activation", "classification", "source_complete"]
        writer = csv.DictWriter(handle, fieldnames=fields, extrasaction="ignore")
        writer.writeheader()
        writer.writerows(rows)
    return 0


def probe_source_hashes():
    sources = []
    for directory in ("v2/internal/bap", "v2/internal/game"):
        sources.extend(path for path in (REPO / directory).rglob("*")
                       if path.is_file() and path.suffix in (".go", ".js", ".json")
                       and not path.name.endswith("_test.go"))
    sources.append(REPO / "tools/population_generator_probe.go.txt")
    return {str(path.relative_to(REPO)): digest(path.read_bytes()) for path in sorted(sources)}


def probe(args):
    target = REPO / "v2/internal/bap" / f"zz_population_audit_{uuid.uuid4().hex}_test.go"
    lock_name = "d1-population-probe-" + digest(str(REPO).encode())[:16] + ".lock"
    with (Path(tempfile.gettempdir()) / lock_name).open("a") as lock:
        fcntl.flock(lock, fcntl.LOCK_EX)
        args.output.parent.mkdir(parents=True, exist_ok=True)
        env = dict(os.environ, D1_POPULATION_REQUESTS=str(args.requests.resolve(strict=True)),
                   D1_POPULATION_OUTPUT=str(args.output.resolve()))
        before = probe_source_hashes()
        template = (REPO / "tools/population_generator_probe.go.txt").read_bytes()
        if digest(template) != before["tools/population_generator_probe.go.txt"]:
            raise RuntimeError("population probe template changed during setup")
        created = False
        try:
            with target.open("xb") as handle:
                created = True
                handle.write(template)
            result = subprocess.run(["go", "test", "./v2/internal/bap", "-run", "^TestOfflinePopulationGeneratorProbe$",
                                     "-count=1", "-timeout", args.timeout], cwd=REPO, env=env)
        finally:
            if created:
                target.unlink(missing_ok=True)
        if result.returncode == 0:
            output = json.loads(args.output.read_text())
            output.pop("source_files_sha256", None)
            try:
                after = probe_source_hashes()
            except OSError as error:
                output["source_verification"] = {"status": "unreadable_after_probe", "reason": str(error)}
                write_json(args.output, output)
                print("Population probe source could not be verified after execution; output is unqualified.", file=sys.stderr)
                return 1
            if before != after:
                changed = sorted(path for path in before.keys() | after.keys() if before.get(path) != after.get(path))
                output["source_verification"] = {"status": "changed", "changed_paths": changed}
                write_json(args.output, output)
                print("Population probe source changed during execution; output is unqualified.", file=sys.stderr)
                return 1
            output["source_files_sha256"] = before
            output["source_verification"] = {"status": "matched_before_and_after", "file_count": len(before)}
            write_json(args.output, output)
        return result.returncode


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    subs = parser.add_subparsers(dest="action", required=True)
    p = subs.add_parser("extract")
    p.add_argument("--catalog", action="append")
    p.add_argument("--scenario", action="append", help="NAME=HEX; repeatable")
    p.add_argument("--content", type=Path, default=REPO / "v2/internal/bap/content")
    p.add_argument("--tags", type=Path, action="append", required=True)
    p.add_argument("--output", type=Path, required=True)
    p.add_argument("--summary", type=Path)
    p.set_defaults(run=extract)
    p = subs.add_parser("compare")
    p.add_argument("--rosters", type=Path, required=True)
    p.add_argument("--runtime", type=Path, required=True)
    p.add_argument("--catalog", action="append")
    p.add_argument("--node", type=int, help="Exact installed node; required when one catalog has multiple observed aliases.")
    p.add_argument("--content", type=Path, default=REPO / "v2/internal/bap/content")
    p.add_argument("--output-dir", type=Path, required=True)
    p.set_defaults(run=compare)
    p = subs.add_parser("probe")
    p.add_argument("--requests", type=Path, required=True)
    p.add_argument("--output", type=Path, required=True)
    p.add_argument("--timeout", default="10m")
    p.set_defaults(run=probe)
    args = parser.parse_args()
    return args.run(args)


if __name__ == "__main__":
    raise SystemExit(main())
