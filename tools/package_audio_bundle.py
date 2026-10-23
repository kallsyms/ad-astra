#!/usr/bin/env python3
"""Join source-qualified sequence metadata to PS3 soundbanks and streamed media.

The 8080080a payload profile is verified per bank/media magic. This exports
identity and authored structure, not native playback or mission producer policy.
Full subtitle text is opt-in and belongs in ignored research output.
"""

import argparse
from collections import Counter, defaultdict
from functools import lru_cache
import hashlib
import json
from pathlib import Path
import re
import struct

import package_sequence_graph as sequence


LIMITS = [
    "Catalogue membership and controller names do not establish mission activation predicates.",
    "Authored trigger namespaces, delays and alternative roles are preserved; no flat playback timeline is inferred.",
    "Descriptor +04/+08/+20/+24 roles are qualified by the inspected PS3 8080080a profile and payload framing.",
    "Auxiliary +1c semantics, native alternate selection and global speech priority remain unresolved.",
    "A descriptor media list is a candidate set; Wwise events, state, trims and transitions determine playback.",
    "A +24 stream can belong to the secondary event (including a release sound); primary-start association is unresolved without event reachability.",
    "Shared media retains every selected controller; an audible match need not distinguish controllers or variants.",
    "Wwise parser gaps and absent global init buses prevent treating parsed banks as a complete playback oracle.",
]


def file_sha256(path):
    stat = path.stat()
    return _file_sha256(str(path.resolve()), stat.st_size, stat.st_mtime_ns)


@lru_cache(maxsize=8192)
def _file_sha256(filename, _size, _mtime_ns):
    digest = hashlib.sha256()
    with Path(filename).open("rb") as stream:
        for block in iter(lambda: stream.read(1024 * 1024), b""):
            digest.update(block)
    return digest.hexdigest()


def tag_index(directories):
    result = {}
    for directory in directories:
        for path in sorted(directory.glob("*.bin")):
            match = re.fullmatch(r"([0-9a-f]{8})_ref-([0-9a-f]{8})_.*\.bin", path.name, re.I)
            if not match:
                continue
            tag, reference = (value.lower() for value in match.groups())
            if tag in result and file_sha256(result[tag][1]) != file_sha256(path):
                raise ValueError(f"conflicting payload for {tag}")
            result[tag] = reference, path
    return result


def payload_info(tag, tags, expected_magic=None):
    if tag not in tags:
        return dict(tag=tag, status="missing")
    reference, path = tags[tag]
    with path.open("rb") as stream:
        magic = stream.read(4)
    result = dict(tag=tag, reference=reference, filename=path.name,
                  bytes=path.stat().st_size, sha256=file_sha256(path), magic=magic.hex(),
                  status="available")
    if expected_magic and magic != expected_magic:
        result["status"] = "unexpected_payload_framing"
    if magic == b"BKHD":
        header = path.read_bytes()[:20]
        if len(header) < 20:
            raise ValueError(f"truncated BKHD: {tag}")
        result.update(bank_version=struct.unpack_from(">I", header, 8)[0],
                      bank_id=f"{struct.unpack_from('>I', header, 12)[0]:08x}",
                      language_id=struct.unpack_from(">I", header, 16)[0])
    return result


def audio_fields(event):
    if event.get("audio_descriptor"):
        yield "direct", event["audio_descriptor"], None
    for fields in event.get("audio_subtitle_fields", []):
        if fields.get("audio_descriptor"):
            yield fields["role"], fields["audio_descriptor"], fields.get("subtitle")


def build_bundle(graph, inventory, catalogs, registries=(), tags=None, wav_dir=None,
                 include_text=False, parameter_joins=None, bank_summaries=()):
    tags = tags or {}
    bindings = sequence.sequence_bindings(inventory, catalogs)
    if registries:
        bindings = [row for row in bindings if row["key"] in set(registries)]
    if not bindings:
        raise ValueError("selected scope contains no F5 sequence bindings")
    sequences = {row["resource"]: row for row in graph["sequences"]}
    parameters = defaultdict(list)
    for row in (parameter_joins or {}).get("controllers", []):
        parameters[row["catalog"], row["key"], row["index"], row["resource"]].append(row)
    parsed_banks = {row["bank"]["filename"]: row for row in bank_summaries}
    grouped_bindings = defaultdict(list)
    for binding in bindings:
        grouped_bindings[binding["catalog"], binding["key"], binding["index"], binding["resource"]].append(binding)
    controllers, descriptors, reference_users = [], {}, defaultdict(list)
    unresolved = []
    for definitions in grouped_bindings.values():
        binding = definitions[0]
        root = binding["resource"]
        scopes = []
        for source in definitions:
            for scope in source["scopes"]:
                if scope not in scopes:
                    scopes.append(scope)
        controller = dict(
            key=f"{binding['key']}:5:{binding['index']}", registry=binding["key"],
            index=binding["index"], name=binding["name"], catalog=binding["catalog"],
            scenario=binding["scenario"], sequence_resource=root,
            scopes=scopes, source_definitions=[row["binding_definition"] for row in definitions],
            parameter_tables=parameters[binding["catalog"], binding["key"], binding["index"], root],
            components=[])
        controllers.append(controller)
        if root not in sequences:
            unresolved.append(dict(resource=root, relation="sequence_root", controller=controller["key"]))
            continue
        for component in sequences[root]["components"]:
            # Copy so subtitle redaction does not mutate the input graph.
            exported = json.loads(json.dumps(component))
            controller["components"].append(exported)
            events = exported.get("events", {})
            for event in events.get("one_shots", []):
                for role, descriptor, subtitle in audio_fields(event):
                    if subtitle and not include_text:
                        subtitle.pop("text", None)
                    descriptor_tag = descriptor["resource"]
                    payload_words = {row["offset"]: row["word"]
                                     for row in descriptor["payload_reference_words_unresolved"]}
                    bank, auxiliary = payload_words[0x20], payload_words[0x1c]
                    media_tags = descriptor["payload_array_words_unresolved"]
                    candidate = dict(
                        resource=descriptor_tag, layout_profile="8080080a_ps3_observed_payload_v1",
                        event_id=descriptor["identifier"], secondary_event_id=descriptor["unknown_08"],
                        auxiliary_resource=auxiliary, bank_tag=bank, media_tags=media_tags,
                        bank=payload_info(bank, tags, b"BKHD"),
                        auxiliary=payload_info(auxiliary, tags),
                        media=[payload_info(tag, tags, b"RIFX") for tag in media_tags])
                    parsed = parsed_banks.get(bank + ".bnk")
                    if parsed:
                        objects = {int(row["id"]): row for row in parsed["objects"] if row["id"] is not None}
                        source_ids = {int(field["value"]) for node in parsed["objects"] for field in node["fields"]
                                      if field["name"] in ("sourceID", "uFileID")}
                        primary = objects.get(int(candidate["event_id"], 16))
                        secondary = objects.get(int(candidate["secondary_event_id"], 16))
                        candidate["bank_join"] = dict(
                            primary_event_type=primary["type"] if primary else None,
                            secondary_event_type=secondary["type"] if secondary else None,
                            parser_anomalies=parsed["parser_anomalies"],
                            object_count=len(objects), source_ids=[f"{value:08x}" for value in sorted(source_ids)],
                            media_membership=[dict(media_tag=media["tag"], media_id=media.get("reference"),
                                present_as_source_id=int(media["reference"], 16) in source_ids
                                if media.get("reference") else None) for media in candidate["media"]])
                    if descriptor_tag in descriptors and candidate != descriptors[descriptor_tag]:
                        raise ValueError(f"conflicting audio descriptor {descriptor_tag}")
                    descriptors[descriptor_tag] = candidate
                    user = dict(
                        key=controller["key"], registry=controller["registry"], index=controller["index"],
                        name=controller["name"], catalog=controller["catalog"],
                        sequence_resource=root, component=component["resource"],
                        action_index=event["index"], action_role=role,
                        action_delay_seconds=event["delay_seconds"],
                        action_duration_seconds=event["duration_seconds"],
                        descriptor=descriptor_tag, event_id=descriptor["identifier"],
                        secondary_event_id=descriptor["unknown_08"],
                        media_event_role_unresolved=True,
                        subtitle=subtitle, scopes=controller["scopes"])
                    for media in candidate["media"]:
                        reference_users[media["tag"]].append(dict(user, media_tag=media["tag"]))
    references = []
    for media_tag, users in sorted(reference_users.items()):
        media = payload_info(media_tag, tags, b"RIFX")
        media_id = media.get("reference")
        basename = f"{int(media_id, 16)}.wav" if media_id else None
        wav = wav_dir / basename if wav_dir and basename else None
        references.append(dict(
            reference=basename, sha256=file_sha256(wav) if wav and wav.exists() else None,
            media_id=media_id, media_tag=media_tag, media_tags=[media_tag], payload=media, payloads=[media],
            decode_status="decoded" if wav and wav.exists() else "not_decoded",
            descriptors=sorted({row["descriptor"] for row in users}),
            event_ids=sorted({row["event_id"] for row in users}), controllers=users,
            secondary_event_ids=sorted({row["secondary_event_id"] for row in users}),
            media_event_role_unresolved=True,
            provenance=[dict(relation="descriptor_stream_array", descriptor=row["descriptor"],
                             media_tag=media_tag) for row in users],
            limits=[LIMITS[4], LIMITS[5], LIMITS[6]]))
    decoded_stream_tags = sum(row["decode_status"] == "decoded" for row in references)
    references = merge_verified_aliases(references)
    requested = sorted({value for row in descriptors.values()
                        for value in [row["bank_tag"], row["auxiliary_resource"], *row["media_tags"]]
                        if value != "ffffffff"})
    for tag in requested:
        if tag not in tags:
            unresolved.append(dict(resource=tag, relation="audio_payload"))
    used_sources = set()

    def collect_sources(value):
        if isinstance(value, str) and value in graph["sources"]:
            used_sources.add(value)
        elif isinstance(value, dict):
            for child in value.values():
                collect_sources(child)
        elif isinstance(value, list):
            for child in value:
                collect_sources(child)

    collect_sources(controllers)
    return dict(
        format_version=1, scope=dict(catalogs=list(catalogs), registries=list(registries)),
        includes_full_subtitle_text=include_text, controllers=controllers,
        descriptors=sorted(descriptors.values(), key=lambda row: row["resource"]),
        references=references, requested_payload_tags=requested, unresolved=unresolved,
        source_metadata={tag: graph["sources"][tag] for tag in sorted(used_sources)},
        coverage=dict(controller_definitions=len(bindings), controller_variants=len(controllers),
                      unique_controllers=len({(row["catalog"], row["key"]) for row in controllers}),
                      sequences=len({row["sequence_resource"] for row in controllers}),
                      descriptors=len(descriptors), media=len(references), stream_tags=len(reference_users),
                      banks=len({row["bank_tag"] for row in descriptors.values()}),
                      decoded=sum(row["decode_status"] == "decoded" for row in references),
                      decoded_stream_tags=decoded_stream_tags,
                      payload_statuses=dict(Counter(row["payload"]["status"] for row in references))),
        limits=LIMITS)


def merge_verified_aliases(references):
    """Merge same-name decoded aliases only with equal non-null identity hashes."""
    result, by_name = [], {}
    for row in references:
        name = row["reference"]
        if name is None or name not in by_name:
            result.append(row)
            if name is not None:
                by_name[name] = row
            continue
        previous = by_name[name]
        if (not previous["sha256"] or not row["sha256"]
                or previous["sha256"] != row["sha256"]
                or not previous["media_id"] or previous["media_id"] != row["media_id"]):
            raise ValueError(f"unverified or conflicting waveform aliases for {name}; scope variants separately")
        for field in ("media_tags", "descriptors", "event_ids", "secondary_event_ids"):
            previous[field] = sorted(set(previous[field]) | set(row[field]))
        for field in ("payloads", "controllers", "provenance"):
            for value in row[field]:
                if value not in previous[field]:
                    previous[field].append(value)
    return result


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--sequence-graph", type=Path, required=True)
    parser.add_argument("--bindings-inventory", type=Path, required=True)
    parser.add_argument("--catalog", action="append", required=True)
    parser.add_argument("--registry", action="append", default=[])
    parser.add_argument("--tags", action="append", type=Path, default=[])
    parser.add_argument("--wav-dir", type=Path)
    parser.add_argument("--parameter-joins", type=Path)
    parser.add_argument("--bank-summary", type=Path)
    parser.add_argument("--include-text", action="store_true")
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    try:
        result = build_bundle(
            sequence.read_json(args.sequence_graph), sequence.read_json(args.bindings_inventory),
            args.catalog, args.registry, tag_index(args.tags), args.wav_dir, args.include_text,
            sequence.read_json(args.parameter_joins) if args.parameter_joins else None,
            sequence.read_json(args.bank_summary) if args.bank_summary else ())
        result["input_sha256"] = {str(path): file_sha256(path) for path in
                                  [args.sequence_graph, args.bindings_inventory]}
        args.output.parent.mkdir(parents=True, exist_ok=True)
        args.output.write_text(json.dumps(result, indent=2) + "\n")
        print(json.dumps(result["coverage"]))
    except (OSError, ValueError, KeyError, TypeError, struct.error) as error:
        parser.exit(2, f"error: {error}\n")


if __name__ == "__main__":
    main()
