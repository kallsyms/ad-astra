"""Typed native event scheduling edges in PS3 1.24 component80800610.

001efa50/001ef5e8 and00e28d28 distinguish trigger, sustained and one-shot
indices. Export their separate namespaces: flattening them changes execution.
"""
import struct

import package_component_graph
import package_sensor_catalog as package


GROUPS = (("triggers", 0xb0), ("sustained", 0xb8), ("one_shots", 0xc0))


def target(blob, field):
    package.word(blob, field)
    offset = field + struct.unpack_from(">i", blob, field)[0]
    if offset < 4 or offset + 0x20 > len(blob):
        raise ValueError("event pointer outside component")
    return offset


def export(blob, root):
    result, edges = {}, []
    for group, field in GROUPS:
        entries = []
        for index, pointer in enumerate(package.array(blob, root + field, 0x80800629, 4)):
            offset = target(blob, pointer)
            schema = package.word(blob, offset - 4)
            delay_min, delay_max, duration_min, duration_max = struct.unpack_from(
                ">4f", blob, offset + 0x0c)
            entry = dict(index=index, offset=offset, schema=f"{schema:08x}",
                         name_hash=f"{package.word(blob, offset):08x}",
                         dispatch_kind=blob[offset + 0x1c],
                         delay_seconds=[delay_min, delay_max],
                         duration_seconds=[duration_min, duration_max],
                         unknown_04=f"{package.word(blob, offset + 4):08x}",
                         flags_08=f"{package.word(blob, offset + 8):08x}",
                         unknown_1d=blob[offset + 0x1d:offset + 0x20].hex())
            if group == "triggers":
                children = []
                for child in package.array(blob, offset + 0x20, 0x8080052c, 4):
                    namespace = blob[child]
                    ordinal = struct.unpack_from(">H", blob, child + 2)[0]
                    if namespace >= len(GROUPS):
                        raise ValueError("unsupported event child namespace")
                    children.append(dict(group=GROUPS[namespace][0], index=ordinal,
                                         unknown_01=blob[child + 1]))
                entry["children"] = children
                if schema == 0x80800757:
                    entry["range"] = list(struct.unpack_from(">2f", blob, offset + 0x30))
                    entry["unknown_28"] = f"{package.word(blob, offset + 0x28):08x}"
                    # 001efbb0 indexes the runtime input binding;001efc78/90
                    # test lower <= value.x <= upper. Runtime+11 latches entry
                    # and is cleared on exit, so staying inside does not fire
                    # the child sequence every update.
                    entry["input_index"] = package.word(blob, offset + 0x38)
                    entry["range_inclusive"] = [True, True]
                    entry["fires_on"] = "enter_range"
            elif group == "one_shots" and schema == 0x8080037a:
                # Kind0 resolves this direct effect, or the context's indexed
                # replacement at+24, before00669a9c creates/reuses its instance.
                # Spatial binding and the final flag bytes remain unresolved.
                if entry["dispatch_kind"] != 0:
                    raise ValueError("effect event schema and dispatch kind disagree")
                effect = package.word(blob, offset + 0x20)
                entry["effect_resource"] = f"{effect:08x}"
                entry["context_resource_index"] = struct.unpack_from(">i", blob, offset + 0x24)[0]
                entry["unknown_28"] = blob[offset + 0x28:offset + 0x2c].hex()
                entry["spatial_binding_unresolved"] = True
                if effect != package.ABSENT:
                    edges.append((effect, "event_visual_effect", offset + 0x20))
            elif group == "one_shots" and schema == 0x808007aa:
                # Installed sequences join these two triples to an audio
                # descriptor8080080a and a localized string bank8080035a.
                # Preserve the preceding identifier: its speaker/actor role
                # and alternate-selection policy still need native proof.
                if entry["dispatch_kind"] != 5:
                    raise ValueError("subtitle event schema and dispatch kind disagree")
                package.word(blob, offset + 0x38)
                entry["unknown_20"] = f"{package.word(blob, offset + 0x20):08x}"
                entry["audio_subtitle_fields"] = []
                for role, field in (("primary", 0x24), ("alternate", 0x30)):
                    audio, bank, text = struct.unpack_from(">3I", blob, offset + field)
                    entry["audio_subtitle_fields"].append(dict(
                        role=role, offset=offset + field,
                        audio_resource=f"{audio:08x}",
                        string_bank=f"{bank:08x}", string_hash=f"{text:08x}"))
                    if audio != package.ABSENT:
                        edges.append((audio, "event_audio_descriptor", offset + field))
                    if bank != package.ABSENT:
                        edges.append((bank, "event_string_bank", offset + field + 4))
                entry["selection_policy_unresolved"] = True
            elif group == "one_shots" and schema == 0x80801f00:
                if entry["dispatch_kind"] != 2:
                    raise ValueError("audio event schema and dispatch kind disagree")
                resource = package.word(blob, offset + 0x20)
                entry["audio_resource"] = f"{resource:08x}"
                entry["unknown_24"] = f"{package.word(blob, offset + 0x24):08x}"
                entry["unknown_28"] = f"{package.word(blob, offset + 0x28):08x}"
                entry["expression_index_count"] = package.word(blob, offset + 0x24)
                entry["parameter_name_hashes_unresolved"] = [
                    f"{package.word(blob, field):08x}"
                    for field in package.array(blob, offset + 0x2c, 0x80800070, 4)]
                entry["payload_unresolved"] = True
                if resource != package.ABSENT:
                    edges.append((resource, "event_audio_descriptor", offset + 0x20))
            elif group == "one_shots" and schema in (0x80800445, 0x80802402):
                expected_kind = 42 if schema == 0x80800445 else 24
                if entry["dispatch_kind"] != expected_kind:
                    raise ValueError("event schema and dispatch kind disagree")
                ref = package.word(blob, offset + 0x24)
                relation = "event_pattern" if schema == 0x80800445 else "event_impulse"
                entry.update(resource=f"{ref:08x}", relation=relation,
                             unknown_20=f"{package.word(blob, offset + 0x20):08x}")
                if schema == 0x80802402:
                    # Native 00451260 targets the event owner's entity, or its
                    # parent at entity+2c when this flag is set. The impulse's
                    # native routing/exemption rules still apply afterward.
                    package.word(blob, offset + 0x78)
                    use_parent = blob[offset + 0x78]
                    if use_parent not in (0, 1):
                        raise ValueError("invalid impulse parent-target flag")
                    entry["target_parent_entity"] = bool(use_parent)
                edges.append((ref, relation, offset + 0x24))
            else:
                entry["payload_unresolved"] = True
            entries.append(entry)
        result[group] = entries
    for trigger in result["triggers"]:
        for child in trigger["children"]:
            if child["index"] >= len(result[child["group"]]):
                raise ValueError("event child index outside its namespace")
    result["inputs"] = package_component_graph.value_inputs(blob, root + 0xd0)
    for trigger in result["triggers"]:
        if "input_index" in trigger and trigger["input_index"] >= len(result["inputs"]):
            raise ValueError("range trigger input outside binding array")
    return result, edges
