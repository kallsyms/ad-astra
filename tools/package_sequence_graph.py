#!/usr/bin/env python3
"""Join installed PS3 F5 sequence entities to event, audio and subtitle metadata.

Offline source research. Explicit metadata dependencies are returned for verified
extraction. This does not recover mission producers, event execution order,
alternate selection, speech priority, or audible playback. Full subtitle text is
opt-in and should remain in ignored research state.
"""

import argparse
from collections import Counter
import gzip
import hashlib
import json
from pathlib import Path
import re
import struct

from client_error_catalog import decode_bank
import package_component_graph
import package_event_graph
import package_sensor_catalog as package


NULL_REFERENCES = {0xffffffff}


def digest(blob):
    return hashlib.sha256(blob).hexdigest()


def read_json(path):
    opener = gzip.open if path.suffix == ".gz" else open
    with opener(path, "rt") as stream:
        return json.load(stream)


def parse_tag(value):
    if not isinstance(value, str) or not re.fullmatch(r"(?:0x)?[0-9a-fA-F]{8}", value):
        raise ValueError("tag IDs must be eight hexadecimal digits, optionally prefixed by0x")
    return int(value, 16)


def requested_roots(values):
    if not isinstance(values, (list, dict)):
        raise ValueError("roots JSON must be an array of tag IDs or an object keyed by tag ID")
    return {parse_tag(value) for value in values}


def merge_tags(directories):
    result = {}
    for directory in directories:
        for tag, entry in package.load_tags(directory).items():
            if tag in result and result[tag][:2] != entry[:2]:
                raise ValueError(f"conflicting source tag {tag:08x}")
            result[tag] = entry
    return result


def sequence_bindings(rows, catalogs=()):
    """Keep all scopes and definitions; same registry can occur in many scenes."""
    if not isinstance(rows, list):
        raise ValueError("binding inventory must be a JSON array")
    selected = set(catalogs)
    unknown = selected - {row["catalog"] for row in rows}
    if unknown:
        raise ValueError(f"catalogs absent from binding inventory: {', '.join(sorted(unknown))}")
    bindings = []
    for row in rows:
        if row["family"] != 5 or selected and row["catalog"] not in selected:
            continue
        for index, definition in enumerate(row["binding_definitions"]):
            if definition["component_class"] != "808026b9":
                continue
            value = definition["sequence_definition"]["resource_word"]
            target = parse_tag(value)
            if target in NULL_REFERENCES:
                continue
            scopes = [scope for scope in row["scopes"]
                      if index in scope["binding_definition_indices"]]
            bindings.append(dict(
                catalog=row["catalog"], scenario=row["scenario"],
                key=row["key"], family=5, index=row["index"], name=row["name"],
                resource=value, scopes=scopes, binding_definition=definition))
    return bindings


def controller_parameters(blob, base):
    """Preserve F5 choice tables consumed by00c8ead4/00c8d7e0.

    Authority arguments are allowed-choice bitmasks. Native eligibility and
    highest-bit selection do not establish which mask a mission should send.
    """
    if package.word(blob, base + 8) != 0x808026b9:
        raise ValueError("not a sequence controller definition")
    result = []
    for index, offset in enumerate(package.array(blob, base + 0x58, 0x808030c9, 12)):
        choices = []
        for choice, row in enumerate(package.array(blob, offset + 4, 0x80803180, 12)):
            packed = package.word(blob, row + 8)
            choices.append(dict(
                index=choice, mask_bit=1 << choice, offset=row,
                value_hash=f"{package.word(blob, row):08x}",
                predicate_reference=dict(
                    key=f"{package.word(blob, row + 4):08x}",
                    packed=f"{packed:08x}", family=packed >> 24,
                    unknown_08=(packed >> 16) & 255, index=packed & 0xffff)))
        result.append(dict(index=index, offset=offset,
                           name_hash=f"{package.word(blob, offset):08x}", choices=choices))
    return result


def export(tags, roots, bindings=(), include_text=False):
    sources, missing, sequences = {}, {}, []

    def resource(tag, expected=None, relation="sequence_root"):
        if tag in NULL_REFERENCES:
            return None
        if tag not in tags:
            missing.setdefault(f"{tag:08x}", set()).add(relation)
            return None
        cls, blob, filename = tags[tag]
        if expected is not None and cls != expected:
            raise ValueError(f"{tag:08x}: expected class{expected:08x}, got{cls:08x}")
        # Effect descriptor1c40 is a fixed36-byte record without a size prefix.
        if cls == 0x80801c40:
            if len(blob) != 36:
                raise ValueError(f"{tag:08x}: invalid effect descriptor extent")
        elif package.word(blob, 0) != len(blob):
            raise ValueError(f"{tag:08x}: size mismatch")
        sources[f"{tag:08x}"] = dict(
            class_id=f"{cls:08x}", sha256=digest(blob), size=len(blob), filename=filename)
        return blob

    def audio(tag):
        blob = resource(tag, 0x8080080a, "event_audio_descriptor")
        if blob is None:
            return None
        return dict(resource=f"{tag:08x}", identifier=f"{package.word(blob, 4):08x}",
                    unknown_08=f"{package.word(blob, 8):08x}",
                    payload_reference_words_unresolved=[
                        dict(offset=field, word=f"{package.word(blob, field):08x}")
                        for field in (0x1c, 0x20)],
                    payload_array_words_unresolved=[
                        f"{package.word(blob, offset):08x}"
                        for offset in package.array(blob, 0x24, 0x80800014, 4)])

    def subtitle(bank_tag, string_hash):
        bank = resource(bank_tag, 0x8080035a, "event_string_bank")
        if bank is None:
            return None
        english_tag = package.word(bank, 12)
        english = resource(english_tag, relation="english_string_data")
        if english is None:
            return None
        text = decode_bank(bank, english).get(string_hash)
        result = dict(bank=f"{bank_tag:08x}", language="english",
                      language_resource=f"{english_tag:08x}",
                      hash=f"{string_hash:08x}", resolved=text is not None)
        if text is not None:
            result.update(text_sha256=digest(text.encode()), character_count=len(text))
            if include_text:
                result["text"] = text
        return result

    def effect(tag):
        descriptor = resource(tag, 0x80801c40, "event_visual_effect")
        if descriptor is None:
            return None
        payload = package.word(descriptor, 0)
        resource(payload, 0x80801a6a, "effect_program")
        return dict(resource=f"{tag:08x}", program=f"{payload:08x}",
                    program_semantics_unresolved=True)

    for tag in sorted(set(roots)):
        blob = resource(tag, 0x80800734)
        if blob is None:
            continue
        if package.word(blob, 8) != 0x80800906:
            raise ValueError(f"{tag:08x}: unsupported entity root")
        sequence = dict(resource=f"{tag:08x}", components=[],
                        component_bindings=package_component_graph.entity_bindings(blob))
        for index, offset in enumerate(package.array(blob, 16, 0x80800715, 12)):
            component_tag = package.word(blob, offset)
            component = dict(index=index, resource=f"{component_tag:08x}")
            sequence["components"].append(component)
            config = resource(component_tag, 0x80800861, "entity_component")
            if config is None:
                continue
            layout = package_component_graph.layout(config)
            component["layout"] = layout
            definition = layout["definition"]
            if definition is None or definition["schema"] != "80800610":
                component["payload_unresolved"] = True
                continue
            events, edges = package_event_graph.export(config, definition["offset"])
            component["events"] = events
            for target, relation, _field in edges:
                expected = {"event_audio_descriptor": 0x8080080a,
                            "event_string_bank": 0x8080035a,
                            "event_visual_effect": 0x80801c40}.get(relation)
                resource(target, expected, relation)
            for event in events["one_shots"]:
                if "audio_resource" in event:
                    event["audio_descriptor"] = audio(int(event["audio_resource"], 16))
                if "effect_resource" in event:
                    event["effect_descriptor"] = effect(int(event["effect_resource"], 16))
                for fields in event.get("audio_subtitle_fields", []):
                    fields["audio_descriptor"] = audio(int(fields["audio_resource"], 16))
                    fields["subtitle"] = subtitle(
                        int(fields["string_bank"], 16), int(fields["string_hash"], 16))
        sequences.append(sequence)
    joined_bindings = []
    for binding in bindings:
        definition = binding["binding_definition"]
        config_tag = int(definition["config_tag"], 16)
        config = resource(config_tag, 0x80800861, "sequence_controller_config")
        row = dict(binding)
        if config is not None:
            row["controller_parameters"] = controller_parameters(
                config, definition["descriptor_offset"])
        joined_bindings.append(row)
    return dict(
        format_version=1,
        scope="Exact sequence/event/English-subtitle metadata; mission producers and playback unproven.",
        includes_full_subtitle_text=include_text,
        bindings=joined_bindings, sequences=sequences, sources=sources,
        unresolved=[dict(resource=tag, relations=sorted(relations))
                    for tag, relations in sorted(missing.items())],
        limits=["Event child namespaces and authored delays are preserved, not flattened into a guessed timeline.",
                "Primary/alternate field roles describe source triples; native alternate selection remains unresolved.",
                "Audio payload words are retained without extracting bulk media or assigning codec semantics.",
                "Visual effect programs are identified, not executed; spatial/controller-source binding remains unresolved.",
                "A subtitle hash or controller name does not establish the event that starts its sequence."])


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--tags", action="append", required=True, type=Path)
    parser.add_argument("--root", action="append", default=[])
    parser.add_argument("--roots-json", type=Path)
    parser.add_argument("--bindings-inventory", type=Path)
    parser.add_argument("--catalog", action="append", default=[])
    parser.add_argument("--include-text", action="store_true")
    parser.add_argument("--output", required=True, type=Path)
    args = parser.parse_args()
    try:
        if args.catalog and not args.bindings_inventory:
            raise ValueError("--catalog requires --bindings-inventory")
        bindings = sequence_bindings(read_json(args.bindings_inventory), args.catalog) if args.bindings_inventory else []
        roots = {parse_tag(value) for value in args.root}
        if args.roots_json:
            roots.update(requested_roots(read_json(args.roots_json)))
        roots.update(parse_tag(row["resource"]) for row in bindings)
        if not roots:
            raise ValueError("supply sequence roots or a binding inventory")
        result = export(merge_tags(args.tags), roots, bindings, args.include_text)
        args.output.write_text(json.dumps(result, indent=2) + "\n")
    except (OSError, ValueError, KeyError, TypeError, struct.error) as error:
        parser.exit(2, f"error: {error}\n")
    counts = Counter(source["class_id"] for source in result["sources"].values())
    print(json.dumps(dict(sequences=len(result["sequences"]), sources=dict(counts),
                          unresolved=len(result["unresolved"]))))


if __name__ == "__main__":
    main()
