"""Decode the complete offline producer publications against the native ELF."""
import argparse
import copy
import hashlib
import json
from pathlib import Path
import struct
import sys


SCHEMAS = {
    0xA2AC2C74: 0x80801951, 0x7D473C17: 0x80801954,
    0xB5DF2907: 0x808018C7, 0xEB4B8439: 0x80801714,
    0xE274E8AF: 0x80801810, 0x30D274D2: 0x808017FD,
    0x1D7BB8F6: 0x80801921, 0x3E3ACE74: 0x808018B7,
    0x0EB6AC38: 0x80801732,
}


def sha(blob):
    return hashlib.sha256(blob).hexdigest()


def value(fields, *path):
    result = fields
    for index in path:
        field = result[index]
        assert field["present"], path
        result = field["value"]
    return result


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("input", type=Path)
    parser.add_argument("elf", type=Path)
    parser.add_argument("tools", type=Path)
    parser.add_argument("--control-tools", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    sys.path[:0] = [str(args.tools), str(args.control_tools)]
    from analyze_bap7b_capture import parse_bap7b_payload
    from decode_bap_schema_bits import ElfImageClient
    from offline_schema_record import NativeSchemaReader
    from verify_bubble_roundtrip import Bits

    image = ElfImageClient(args.elf, 0x10000)
    assert sha(image.data) == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    native = NativeSchemaReader(image)
    records = []
    detailed = []

    def decode_body(body, handle):
        bits = Bits(body)
        fields = native.read(bits, handle)
        consumed = bits.pos
        padding = len(body) * 8 - consumed
        assert 0 <= padding < 8 and bits.u(padding) == 0
        return fields, dict(schema=f"{handle:08x}", bytes=len(body), sha256=sha(body),
                            native_bits=consumed, zero_padding_bits=padding)

    def decode_list(blob, roster=False):
        if roster:
            bits = Bits(blob)
            assert bits.u(16) == 200 and bits.u(16) == 0xCE and bits.u(5) == 3
            length = bits.u(16)
            resource = bytes(bits.u(8) for _ in range(length))
            assert len(blob) * 8 - bits.pos == 3 and bits.u(3) == 0
        else:
            resource = blob
        parents = parse_bap7b_payload({}, resource)
        output = []
        for parent in parents:
            assert parent.parent_type in (0, 2, 3, 4)
            for child in parent.children:
                assert child.token in SCHEMAS, f"unknown child token {child.token:08x}"
                fields, metadata = decode_body(child.payload, SCHEMAS[child.token])
                if fields[0]["present"]:
                    assert fields[0]["value"] == child.key
                output.append(dict(parent_type=parent.parent_type, parent_key=f"{parent.parent_key:016x}",
                                   sequence=parent.sequence, flags=parent.flags,
                                   parent_children=parent.child_count, token=f"{child.token:08x}",
                                   key=f"{child.key:016x}", fields=fields, **metadata))
        return output

    for path in sorted(args.input.glob("*/witness.json")):
        witness = json.loads(path.read_text())
        stored = witness["stored"]
        key = stored["runtime_key_hex"]
        publications = {name: decode_list(bytes.fromhex(body), roster=name == "rosterHex")
                        for name, body in witness["resources"].items()}
        if "before" in witness:
            publications.update({"before-" + name: decode_list(bytes.fromhex(body), roster=name == "rosterHex")
                                 for name, body in witness["before"].items()})

        def target(publication, token):
            matches = [row for row in publications[publication]
                       if row["token"] == token and row["key"] == key]
            assert len(matches) == 1, (path.parent.name, publication, token)
            return matches[0]["fields"]

        card = target("rosterHex", "7d473c17")
        build = value(card, 4)
        roster_level = value(build, 0) - 0x80000000
        roster_float_light = struct.unpack(">f", struct.pack(">I", value(build, 3)))[0]
        stat_entries = value(build, 12)
        assert len(stat_entries) == 16
        stat0 = value(stat_entries[0], 0)
        roster_stat_light = value(stat0, 1) - 0x80000000
        assert value(stat0, 0) == 128
        assert roster_level == stored["level"]
        assert roster_float_light == roster_stat_light == stored["light"]
        expected_appearance = bytes.fromhex(witness["nativeAppearanceHex"])
        appearance_meta = None
        if expected_appearance:
            appearance = value(card, 2)
            stored_appearance_fields, appearance_meta = decode_body(expected_appearance, 0x8080181A)
            assert appearance == stored_appearance_fields
            assert value(appearance, 11) == expected_appearance[29] >> 6
            if "customization" in witness.get("providerJSON", {}).get("character", {}).get("characterBase", {}):
                assert value(appearance, 0) - 32768 == 584
                assert value(appearance, 1) - 128 == 1
                assert value(appearance, 4) - 32768 == 2349
                assert value(appearance, 7)[0][0]["value"] - 32768 == 2412
                assert all(entry[0]["value"] == 32767 for entry in value(appearance, 7)[1:])
        else:
            assert not card[2]["present"]
        selected = target("selectedHex", "eb4b8439")
        compact = target("sessionHex", "e274e8af")
        world = target("sessionHex", "30d274d2")
        assert value(selected, 17, 0) - 0x80000000 == stored["level"]
        assert value(selected, 17, 1) - 0x80000000 == stored["light"]
        assert value(compact, 3, 0) - 0x80000000 == stored["level"]
        assert value(compact, 3, 1) - 0x80000000 == stored["light"]
        scores = [value(selected, 17, 2, 1) - 0x80000000,
                  value(world, 4, 1) - 0x80000000,
                  value(compact, 3, 2, 1) - 0x80000000]
        settings = None
        if "requestHex" in witness:
            mode = witness["modeConstant"]
            request = bytes.fromhex(witness["requestHex"])
            assert request[:2] == b"\x02\xbd"
            request_fields, request_meta = decode_body(request[2:], 0x80801716)
            preferences, pref_meta = decode_body(bytes.fromhex(witness["preferencesHex"]), 0x80801716)
            assert value(request_fields, 1, 1, 8) == value(preferences, 1, 1, 8) == mode
            outbound = []
            ack = None
            for message in witness["outboundMessages"]:
                body = bytes.fromhex(message["payloadHex"])
                if message["messageID"] == 0x7B:
                    outbound.extend(decode_list(body))
                else:
                    assert message["messageID"] == 0x0B and len(body) == 9
                    assert body[:5] == bytes.fromhex("00c802bd18")
                    ack = int.from_bytes(body[5:], "big")
            assert ack is not None
            account_delta = [row for row in outbound if row["token"] == "b5df2907"]
            assert len(account_delta) == 1
            assert value(account_delta[0]["fields"], 5, 1, 1, 8) == mode
            assert ack == account_delta[0]["sequence"] << 4
            appearance_deltas = [row for row in outbound if row["token"] in ("eb4b8439", "30d274d2")]
            assert len(appearance_deltas) == 2
            assert all(value(row["fields"], 2, 11) == mode for row in appearance_deltas)
            assert value(card, 2, 11) == mode
            prior_card = copy.deepcopy(target("before-rosterHex", "7d473c17"))
            current_card = copy.deepcopy(card)
            assert value(prior_card, 2, 11) == 1
            prior_card[2]["value"][11]["value"] = None
            current_card[2]["value"][11]["value"] = None
            assert prior_card == current_card
            assert scores == [witness["actualDemoGrimoireScore"]] * 3 == [120] * 3
            settings = dict(mode=mode, request=request_meta, preferences=pref_meta,
                            generated_ack_sequence=ack, resource_children=len(outbound),
                            all_non_helmet_roster_fields_equal=True)
            publications["settingsOutbound"] = outbound
        summary = dict(case=path.parent.name, witness_sha256=sha(path.read_bytes()),
                       stored_level=stored["level"], stored_light=stored["light"], stored_power=stored["power"],
                       roster_level=roster_level, roster_Light_float=roster_float_light,
                       roster_Light_stat0=roster_stat_light, selected_compact_world_Grimoire=scores,
                       appearance_present=bool(expected_appearance),
                       stored_appearance=appearance_meta,
                       native_helmet=value(card, 2, 11) if expected_appearance else None,
                       settings=settings, publications={name: [{k: v for k, v in row.items() if k != "fields"}
                                                              for row in rows]
                                                       for name, rows in publications.items()})
        records.append(summary)
        detailed.append(dict(case=path.parent.name, publications=publications))
    assert len(records) == 7
    result = dict(status="independent complete native records, not new runtime or visual acceptance",
                  native_elf_sha256=sha(image.data), records=records,
                  limits=["Provider/auth HTTP and a cold imported client are not exercised.",
                          "Exact earlier visual endpoints must be joined separately; a compact projection does not inherit a roster name witness.",
                          "Customization has one public hair/feature channel; extra PS3 channels remain unset."])
    args.output.open("x").write(json.dumps(result, indent=2) + "\n")
    args.output.with_name(args.output.stem + "-full-records.json").open("x").write(json.dumps(detailed) + "\n")
    print(json.dumps(dict(cases=len(records), complete_decoded_children=sum(
        len(rows) for record in detailed for rows in record["publications"].values()))))


if __name__ == "__main__":
    main()
