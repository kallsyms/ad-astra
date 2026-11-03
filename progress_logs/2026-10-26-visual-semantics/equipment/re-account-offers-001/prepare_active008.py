#!/usr/bin/env python3
"""Join exact active activity selectors, shared requirements and offer failures."""

import hashlib
import json
from pathlib import Path
import sqlite3
import struct

from resolve_bap7b_descriptors import ElfImageClient


ROOT = Path(__file__).resolve().parents[4]
OWN = Path(__file__).resolve().parent
TAGS = ROOT / ".d1/encounter-research-20261007/tags"
UI = ROOT / ".d1/strike-rollout-20261008/director-gates/additional-tags"


def word(data, offset):
    return struct.unpack_from(">I", data, offset)[0]


def asset(directory, tag, expected):
    path = next(directory.glob(tag + "_*.bin"))
    data = path.read_bytes()
    assert hashlib.sha256(data).hexdigest() == expected
    return data


def expression(data, header):
    count, relative = struct.unpack_from(">II", data, header)
    if not count:
        assert relative == 0
        return []
    prefix = header + 4 + relative
    assert word(data, prefix) == count and word(data, prefix + 4) == 0x80801776
    steps = []
    for index in range(count):
        offset = prefix + 16 + index * 8
        assert data[offset + 1:offset + 4] == bytes(3)
        steps.append([data[offset], word(data, offset + 4)])
    return steps


def main():
    root_sha = "340be30a996eb64cab73cbc9ff4f44fd4e14b4a54597d0ecc53011d25743195d"
    native_root_sha = "ceedf8ac2e084ab103791cf37fcfd617c534c48aa706f99fafc9dc82a5be91df"
    node_sha = "9081ce0817fb51efaa5f6c8bcf2fa96bd2864e6768c704f043dc765c0c10ed48"
    meta_sha = "019dfd90d79308357d47b542f4bbd33d90cc8d4ba4b49bda070864b9d85a63c1"
    type_sha = "1aa5dec583831e762882e237d5cdacc4f55dac777ac98eb384aa03c0b7f85c84"
    native_sha = "084f7a9ba5a308d3b6396036b0f23802b028cd4685beb8a074754bf66d71241a"
    global_sha = "cf85c5f7e09e25f6d975d7b4df2e48337c27fd60780dd771febe8fa9394952d6"
    root = asset(TAGS, "80a58000", root_sha)
    native_root = asset(TAGS, "80a58001", native_root_sha)
    nodes = asset(TAGS, "80a60d9f", node_sha)
    metadata = asset(UI, "80a5f21a", meta_sha)
    types = asset(UI, "80a5f21c", type_sha)
    native = asset(ROOT / ".d1/visual-audit-working/account-offers008", "80a60d9e", native_sha)
    global_row = asset(TAGS, "80a5f219", global_sha)
    assert [word(root, x) for x in (8, 0x18, 0x20, 0x30)] == [0x80A58001, 0x80A5F219, 0x80A5F21A, 0x80A5F21C]
    assert [word(native_root, x) for x in (0x14, 0x24)] == [0x80A60D9E, 0x80A60D9F]
    assert word(nodes, 4) == word(metadata, 4) == 338 and word(types, 4) == 56
    assert word(native, 0x1C) == word(global_row, 0x24) == 25

    manifest = ROOT / ".d1/recovered-public-manifest-20261014/world_sql_content_39adcbfdc2021172e8ccf4720ca76023.content"
    with manifest.open("rb") as stream:
        manifest_sha = hashlib.file_digest(stream, "sha256").hexdigest()
    assert manifest_sha == "3ce3f398ff6f5b209e7690565bdfd6859f7dbb1e1ea3754dcd70984a3a4ee262"
    connection = sqlite3.connect(f"file:{manifest}?mode=ro&immutable=1", uri=True)
    matched, different, missing, samples = 0, [], [], []
    metadata_start = 4 + 20 + word(metadata, 8)
    type_start = 4 + 20 + word(types, 8)
    for index in range(338):
        node_entry = 0x70 + index * 8
        node = node_entry + 4 + word(nodes, node_entry + 4)
        public_hash = word(nodes, node)
        assert word(nodes, node_entry) == public_hash
        metadata_entry = metadata_start + index * 4
        meta = metadata_entry + word(metadata, metadata_entry)
        assert 0 <= meta < len(metadata)
        type_index = nodes[node + 0x5A]
        assert type_index < 56
        ui_type_hash = word(types, type_start + type_index * 116)
        found = connection.execute("SELECT json FROM DestinyActivityDefinition WHERE id IN (?,?)",
                                   (public_hash, public_hash - 2**32)).fetchone()
        row = dict(index=index, activity_hash=f"{public_hash:08x}", node_offset=f"{node:x}",
                   metadata_offset=f"{meta:x}", type_index=type_index,
                   native_node_field5c=f"{word(nodes, node + 0x5C):08x}",
                   ui_type_row_hash=f"{ui_type_hash:08x}")
        if found is None:
            missing.append(row)
        else:
            public = json.loads(found[0])
            row.update(public_name=public.get("activityName"), public_activity_type=public.get("activityTypeHash"))
            if public.get("activityTypeHash") == ui_type_hash:
                matched += 1
            else:
                different.append(row)
        if index in (0, 57, 61, 93, 260, 272):
            samples.append(row)
    connection.close()
    assert matched == 334 and len(different) == 3 and len(missing) == 1

    index = 260
    node_entry = 0x70 + index * 8
    node = node_entry + 4 + word(nodes, node_entry + 4)
    assert word(nodes, node) == 0x3BF1DAC0
    refs = node + 4 + 20 + word(nodes, node + 8)
    keys = [word(nodes, refs + i * 4) for i in range(word(nodes, node + 4))]
    assert keys == [0x03FDBBF4, 0x1CD8F778]
    native_start = 0x1C + 20 + word(native, 0x20)
    ui_start = 0x24 + 20 + word(global_row, 0x28)
    common = []
    for key in keys:
        matches = [i for i in range(25) if word(native, native_start + i * 20 + 16) == key]
        assert len(matches) == 1
        ordinal = matches[0]
        banks = []
        for bank in range(2):
            header = native_start + ordinal * 20 + bank * 8
            count = word(native, header)
            data = header + 20 + word(native, header + 4)
            expressions = [expression(native, data + i * 8) for i in range(count)]
            ui_header = ui_start + ordinal * 16 + bank * 8
            assert word(global_row, ui_header) == count
            ui_data = ui_header + 20 + word(global_row, ui_header + 4)
            companions = [f"{word(global_row, ui_data + i * 20 + 16):08x}" for i in range(count)]
            banks.append(dict(bank=bank, count=count, expressions=expressions,
                              failure_companions=companions,
                              native_headers_raw=native[data:data + count * 8].hex(),
                              ui_entries_raw=global_row[ui_data:ui_data + count * 20].hex()))
        common.append(dict(key=f"{key:08x}", ordinal=ordinal, banks=banks))
    assert [row["ordinal"] for row in common] == [0, 3]
    for bank in common[1]["banks"]:
        assert bank["expressions"] == [[[1, 0x1B3]], [[1, 0xA6E]], [[1, 0x138B]]]
        assert bank["failure_companions"] == ["80a5f256"] * 3

    elf = ROOT / ".d1/ps3-capture/EBOOT.1.24.ca.elf"
    client = ElfImageClient(elf, 0x10000)
    spans = []
    for name, address, size in [
        ("service_getter", 0x001CED38, 12),
        ("service_construction_and_vtable", 0x001CDEC4, 0x78),
        ("native_root_getter", 0x001CEDCC, 0x74),
        ("native_common_getter", 0x001CEF4C, 0xAC),
        ("native_activity_table_getter", 0x001CF0AC, 0xB0),
        ("native_activity_index_lookup", 0x001CBB68, 0x84),
        ("paired_activity_lookup", 0x002A2FC8, 0xA8),
        ("common_requirement_key_selection", 0x00E5B48C, 0x124),
        ("common_requirement_iteration", 0x00E5B5B0, 0x104),
        ("activity_action_context", 0x0079C2CC, 0x64),
        ("promotion_queue_getter", 0x00753948, 0x24),
        ("service_vtable_common", 0x013E648C, 4),
        ("service_vtable_activity_table", 0x013E6494, 4),
        ("service_vtable_activity_index", 0x013E6600, 4),
    ]:
        raw = b"".join(client.read("read32", a).to_bytes(4, "big")
                       for a in range(address, address + size, 4))
        spans.append(dict(name=name, start=f"{address:08x}", bytes=size,
                          sha256=hashlib.sha256(raw).hexdigest(), hex=raw.hex()))
    assert client.read("read32", 0x013E6600) == 0x0184EBE8
    assert client.read("read32", 0x0184EBE8) == 0x001CBB68
    result = {
        "date": "2026-10-31",
        "status": "Active Activity-node namespace and exact First Firewall prerequisite/promotion path qualified statically; no runtime yet.",
        "prior_history": "005 used Director labels before a typed join.007 withdrew them using the older item-table note.008 independently resolves active roots/service getters and exact activity/prerequisite data; no visual acceptance is added.",
        "root_bindings": {"80a58000": {"sha256": root_sha, "fields": {"8": "80a58001", "18": "80a5f219", "20": "80a5f21a", "30": "80a5f21c"}},
                          "80a58001": {"sha256": native_root_sha, "fields": {"14": "80a60d9e", "24": "80a60d9f"}}},
        "active_assets": {"80a60d9f": node_sha, "80a5f21a": meta_sha, "80a5f21c": type_sha,
                          "80a60d9e": native_sha, "80a5f219": global_sha},
        "public_manifest_sha256": manifest_sha,
        "independent_activity_type_check": {"compared": 338, "matching": matched, "different": different, "missing": missing, "samples": samples},
        "namespace_precision": "The native node field+5c and the UI type-row leading hash are distinct. They are not forced equal. UI type hashes match the independently labelled public activity types for334nodes; historical exceptions remain explicit.",
        "typed_native_path": [
            "001ced38 returns service[01897cf0]. Constructor001cdf0c..14 installs vtable013e6478.",
            "Service+188→OPD0184ebe8/code001cbb68 indexes the native Activity-node table through service+1c/code001cf0ac, which loads nativeRoot+24→80a60d9f and returns table+4.",
            "002a2fc8 uses that native result and independently indexes UI table managerRoot+20→80a5f21a using the SAME signed-short selector. It returns both pointers. The current338-entry table is not a raw-item-kind mapping.",
            "Service+14→001cef4c loads nativeRoot+14→80a60d9e and returns resource+4.0046a434 adds18, reaching its25-entry common table at file+1c.",
            "0046a434 stores80a5f219+24 as the matching UI25-pair array.00e5b48c matches the node's requirement keys against native common-row+10. Derived wrappers select first or second list.",
            "For actual Activity-node260, both requirement banks reach common ordinal3 tests01b3/0a6e/138b. Failure at any of these chooses80a5f256; if221passes and248fails, it selects descriptor80a5e24e.",
            "0079c2cc obtains unlock context4 via002a8080, sign-extends selected activity at widget+ae, then0079c3c0→0046d7dc selects a prerequisite failure descriptor;0079c458 queues it through00753430.",
        ],
        "candidate": {"index": 260, "activity_hash": "3bf1dac0", "public_name": "The First Firewall",
                      "native_node_offset": f"{node:x}", "native_node_prefix_raw": nodes[node:node + 0x60].hex(),
                      "requirement_refs_raw": nodes[refs:refs + 8].hex(), "common_requirements": common,
                      "visible_prior_anchor": "identity/effective-rank-case-receipt.json; original source field1077, cached offer248=3 and First Firewall hover are disclosed fixture prerequisites, not earned progression."},
        "runtime_plan": [
            "Coordinate released7950/234row3 ownership. No boot until source/fixture/profile/name preflight is complete; preserve identity252 and its optional preview read.",
            "Use a disclosed isolated level40/Light300 First Firewall fixture with prior accepted history1077 and cached offer248=3. Check actual own C17/account match, complete native self pages and exact target260/hash/type; reject missing/grey/wrong target.",
            "Qualify baseline common0 negated0131/0d3b plus common3 positive01b3/0a6e/138b and actual normal First Firewall card. Hold other account/history/item/identity state; never infer01b3from a similar name or force it true.",
            "Change only accountOffers248 wire3→2, retaining221wire3 and all255other entries. Publish through the existing typed account projection, or use matched fresh main lifetimes with the same preserved client if no reviewed one-lifetime publisher is available. Disclose the lifetime boundary.",
            "Use ordinary selection on the same qualified First Firewall target; capture the native slot248/account cache and the selected promotion descriptor/visible popup. Restore248=3 and repeat the normal card control. No mission launch or world run is required.",
        ],
        "limits": ["Source-only; no active runtime or UI claim.", "Existing cached-offer137 contract and visual status stay held pending root review.", "Earlier item/Director annotations are history, not independent evidence. This active path is typed through the source service/table joins.", "334public type agreements do not erase3known differences or1missing definition.", "No purchase authority, earned progression, unrelated History or license bypass claim."],
        "raw_native_spans": spans,
        "extraction_receipt": "extraction008.json; native-root-extraction008.json",
    }
    output = OWN / "active-recipient008.json"
    with output.open("x") as stream:
        stream.write(json.dumps(result, indent=2) + "\n")
    print(json.dumps(dict(output=str(output.relative_to(ROOT)), sha256=hashlib.sha256(output.read_bytes()).hexdigest(),
                          native_bytes=sum(x["bytes"] for x in spans), common_ordinals=[x["ordinal"] for x in common])))


if __name__ == "__main__":
    main()
