#!/usr/bin/env python3
"""Join raid accepted-use named actions to native player incident payloads.

Requires Capstone, the installed 56578 executable, scoped extracted tags and
the existing native network-descriptor export. Does not synthesize a receipt.
"""

import argparse
import hashlib
import json
from pathlib import Path
import struct

from orbis_ownership_contract import Image
from roi_raid_aksis_input_contract import merged_tags
from roi_strike_collectible_layout import native_fields_for_schema, native_type_index
from roi_strike_contract import pointer, rows, u32, write_json


PATTERNS = (
    (0x8179EEEF, (0x06FBB745,), "foundry-station"),
    (0x8179F9CA, (0xE8B880CF, 0x52C95207), "siege-socket-a"),
    (0x8179F9CD, (0xE8B880CC, 0x52C95207), "siege-socket-b"),
    (0x8179F9CE, (0xE8B880CD, 0x52C95207), "siege-socket-c"),
    (0x8179E9A0, (0x8039F200, 0x95863F88), "aksis-back-use"),
)
EXPECTED_IDS = {0x06FBB745: 107, 0x52C95207: 1244,
                0xE8B880CC: 3574, 0xE8B880CD: 3575, 0xE8B880CF: 3576,
                0x8039F200: 1932, 0x95863F88: 2290}


def export(image_path, directories, network_path):
    image = Image(image_path)
    types = native_type_index(image.blob)
    tags = merged_tags(directories)

    def resource(tag, schema):
        blob = tags.get(tag, schema)
        if blob is None:
            raise ValueError(f"missing named-incident source {tag:08x}")
        return blob

    root = resource(0x80B1A000, 0x810620E2)
    if u32(root, 60) != 0x81656598:
        raise ValueError("installed incident root binding changed")
    registry = resource(0x81656598, 0x80800659)
    records = list(rows(registry, 32, 0x808003D3, 32))
    if len(records) != 3902:
        raise ValueError("installed incident catalogue size changed")
    hashes = [u32(registry, at) for at in records]
    if hashes != sorted(set(hashes)):
        raise ValueError("installed incident catalogue is not unique/sorted")
    incidents = {}
    for name, native in EXPECTED_IDS.items():
        at = records[native]
        words = struct.unpack_from("<8I", registry, at)
        expected_selector = 0 if native == 2290 else 3
        if words[0] != name or words[6] != expected_selector:
            raise ValueError("raid named action identity or payload selector changed")
        incidents[f"{name:08x}"] = dict(native_event=native, registry_offset=at,
                                       selector=words[6], words=list(words))

    patterns = {}
    for tag, expected, label in PATTERNS:
        blob = resource(tag, 0x80800576)
        actions, schemas = [], []
        for at in rows(blob, 8, 0x808007D2, 16):
            action = pointer(blob, at + 8)
            schema = u32(blob, action - 4)
            allowed = (0x80802906, 0x80802761)
            if tag == 0x8179E9A0:
                allowed = (0x80802761, 0x8080286A, 0x80802065)
            if schema not in allowed:
                raise ValueError("accepted-use action tree changed")
            schemas.append(f"{schema:08x}")
            if schema == 0x80802761:
                actions.append(dict(offset=action, identifier=f"{u32(blob, action):08x}"))
        if tuple(int(row["identifier"], 16) for row in actions) != expected:
            raise ValueError("accepted-use named action sequence changed")
        if tag == 0x8179E9A0 and schemas != ["80802761", "80802761", "8080286a", "80802065"]:
            raise ValueError("Aksis named actions no longer precede context rebinding")
        patterns[f"{tag:08x}"] = dict(role=label, actions=actions, direct_action_schemas=schemas)

    back = resource(0x8179E78E, 0x80800861)
    back_root = pointer(back, 24)
    if u32(back, back_root - 4) != 0x80802B43 or u32(back, back_root + 0x2D0) != 0x8179E9A0:
        raise ValueError("actual Aksis back component lost its accepted-use pattern")
    back_criteria = []
    for entry in rows(back, back_root + 0x140, 0x808003AE, 16):
        criterion = pointer(back, entry + 8)
        if u32(back, criterion - 4) != 0x8080233A or u32(back, entry) != 0:
            raise ValueError("Aksis back eligibility criterion changed")
        back_criteria.append(f"{u32(back, criterion):08x}")
    if back[back_root + 0x138] != 1 or back_criteria != ["124ad08d", "1470a6cb"]:
        raise ValueError("Aksis back source attached-ID alternatives changed")

    # This native registration and constructor, rather than an inherited GUID,
    # identify the action factory and its executor.
    guid = int(types[0x80802761]["guid"], 16)
    for slot, target in ((0x19D06C0, 0x28F7900), (0x19B2CB0, 0x28F7900),
                         (0x19366B8, 0x103FC60), (0x190B678, 0x1015560),
                         (0x191AFF0, 0x26AB140), (0x1938A80, 0x534B20)):
        if image.relative.get(slot) != target:
            raise ValueError("native named-action registration changed")
    if u32(image.read(0x19D06C8, 4), 0) != guid:
        raise ValueError("native named-action GUID registration changed")
    # Active manager's selector3 override is null; the ordinary payload table
    # therefore supplies the player schema, just as the fallback reader shows.
    if image.relative.get(0x1939018, 0) != 0 or image.read(0x1939018, 8) != bytes(8):
        raise ValueError("active manager now overrides selector3")
    if image.relative.get(0x190AB08) != 0x2651D20:
        raise ValueError("default selector3 object changed")

    functions = {f"{address:08x}": image.function(address) for address in (
        0x3E13D0, 0x103FC60, 0x3E0790, 0x24EEF0, 0x24F5E0, 0x1015560,
        0x5416D0, 0x5398D0, 0x24BC80, 0x258DA0, 0x534AC0, 0x258FB0,
        0x533860, 0x533C30, 0x2556F0)}
    required = ((0x103FC60, "jmp", "0x3e0790"),
                (0x3E0790, "call", "0x24eef0"),
                (0x3E0790, "call", "0x24bc80"),
                (0x24BC80, "call", "0x258da0"),
                (0x5416D0, "call", "0x24ba10"))
    for address, operation, operands in required:
        if not any(row["operation"] == operation and row["operands"] == operands
                   for row in functions[f"{address:08x}"]["instructions"]):
            raise ValueError("native named-action dispatch call changed")

    network_bytes = network_path.read_bytes()
    network = {row["tag"]: row for row in json.loads(network_bytes)}
    schemas = {f"{schema:08x}": network[schema] for schema in
               (0x80800854, 0x8080056F, 0x808009B8, 0x80800D28)}
    payload = schemas["80800854"]
    if payload["struct_size"] != 64 or [
            (row["offset"], row["kind"], row["child_tag"]) for row in payload["fields"]] != [
            (0, 1, 0x8080056F), (24, 1, 0x80800D28)]:
        raise ValueError("native named player payload changed")
    expected_fields = {
        "8080056f": ((0, 9, 32, 0), (8, 1, 0, 0)),
        "808009b8": ((0, 3, 3, 1), (8, 6, 64, 0)),
        "80800d28": ((0, 35, 0, 0), (8, 3, 6, 3), (16, 10, 64, 0),
                     (24, 10, 64, 0), (32, 2, 0, 0), (33, 3, 3, 1), (34, 3, 2, 1)),
    }
    for schema, expected in expected_fields.items():
        actual = tuple((row["offset"], row["kind"], row["raw_bits_or_count_offset"],
                        row["raw_parameter0"]) for row in schemas[schema]["fields"])
        if actual != expected:
            raise ValueError("native named player child wire changed")
    descriptor, table, fields = native_fields_for_schema(image.blob, 0x80802761, types)
    return dict(version=2, build=56578, image_sha256=image.sha256,
        sources=tags.sources, catalogue=dict(root="80b1a000", registry="81656598", records=len(records)),
        incidents=incidents, patterns=patterns,
        aksis_back=dict(component="8179e78e", definition="80802b43", accepted_pattern="8179e9a0",
            player_event=1932, companion_event=2290, criterion_identifiers=back_criteria,
            criterion_group_mode=1,
            limits="Neither attached-ID alternative is the guardian_boost identifier d22e9530. When the normal-mode alternative is supplied remains a separate native projection boundary."),
        factory=dict(schema="80802761", type=types[0x80802761], descriptor=descriptor,
                     field_table=table, fields=fields, registration="019d06c0",
                     constructor="003e13d0", vtable="019366b0", executor="003e0790"),
        wire=dict(schema="80800854", selector=3, bits=303, bytes=38, padding_bits=1,
                  descriptor_export_sha256=hashlib.sha256(network_bytes).hexdigest(), schemas=schemas),
        native_functions=functions,
        established=("The native2761 action resolves each retained context target to a player, constructs "
                     "the selector3 player payload and dispatches it through the active incident manager. "
                     "The accepted-use source patterns provide the exact named incident identities."),
        limits=("This is a source contract, not an observed station/socket/back-use C12. Aksis1932 has "
                "selector3/player; companion2290 has selector0 and is not accepted as a player payload. "
                "The two Aksis named actions precede the source context rebind. Payload854 has no station, "
                "socket, map or position. Encounter admission, exact current player life, source cohort, "
                "held-part provenance or current personal station occupancy must be established separately. "
                "Native network forwarding remains subject to the ordinary incident routing predicates; "
                "no source-only record grants gameplay or rewards."))


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--native-image", type=Path, required=True)
    parser.add_argument("--tags", type=Path, action="append", required=True)
    parser.add_argument("--network-fields", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    result = export(args.native_image, args.tags, args.network_fields)
    write_json(args.output, result)
    print(f"{len(result['incidents'])} named incidents, {len(result['patterns'])} accepted-use patterns")


if __name__ == "__main__":
    main()
