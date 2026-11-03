"""Join one retained native Core+4 report to its installed Team definition.

No names or C03 bodies are exported. This is an offline reader for the exact
closed Team013 prefix, not a new runtime or an incoming Core consumer claim.
"""
import argparse
import hashlib
import json
from pathlib import Path
import struct
import sys


TRACE_SHA = "6a0fb7a9e86244a6607d02f67c90e8afb78cdf5e9bce82f4b3b25795444fbba7"
ELF_SHA = "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
SAMPLE_SHA = "584d2bf8cb7ec93bcf6b9700d9a22f567b77f4f210ac8104244759d184fb3041"
OWN_KEY = ["c2dacaf7", 12, 7]
CHARACTER = 0x2000000021F35EC8
PARENT = 0x400000001ABAD13F
TEAM = 16
PRESENTATION_KEY = 0x38C48C28


def require(condition, message):
    if not condition:
        raise ValueError(message)


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def field(rows, offset):
    found = [row for row in rows if row["offset"] == offset]
    require(len(found) == 1 and found[0]["present"], "missing field " + offset)
    return found[0]["value"]


def finish(bits):
    padding = len(bits.data) * 8 - bits.pos
    require(0 <= padding < 8, "unconsumed whole native body")
    require(not padding or bits.u(padding) == 0, "nonzero native padding")
    return padding


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--trace", type=Path, required=True)
    parser.add_argument("--elf", type=Path, required=True)
    parser.add_argument("--sample", type=Path, required=True)
    parser.add_argument("--tools", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    trace = args.trace.read_bytes()
    sample_raw = args.sample.read_bytes()
    require(sha(trace) == TRACE_SHA and sha(args.elf.read_bytes()) == ELF_SHA
            and sha(sample_raw) == SAMPLE_SHA, "exact retained originals required")
    sys.path.insert(0, str(args.tools))
    from analyze_story_sensors import sensor_records
    from offline_schema_record import NativeSchemaReader
    from resolve_bap7b_descriptors import ElfImageClient
    from verify_bubble_roundtrip import Bits

    native = NativeSchemaReader(ElfImageClient(args.elf, 0x10000))
    team_field = next(row for row in native.layout(0x80800646)[0]
                      if row.object_offset == 9)
    require((team_field.type_id, team_field.aux0, team_field.bit_width) == (3, 3, 6),
            "native Team bias/width differs")
    core_field = next(row for row in native.layout(0x80800540)[0]
                      if row.object_offset == 4)
    require((core_field.type_id, core_field.bit_width, core_field.aux0) == (9, 32, 0),
            "Core+4 is not the expected unbiased 32-bit code")
    admission = []
    authority = []
    sensed = []
    for line in trace.splitlines():
        row = json.loads(line)
        if (row.get("kind") != "bap_frame" or row.get("conn_index") != 1
                or row.get("id") not in (8, 9)):
            continue
        request = row["id"] == 8
        require(row["direction"] == ("client_to_server" if request else "server_to_client"),
                "original wrapper direction differs")
        payload = bytes.fromhex(row["payload_hex"])
        header = 21 if request else 17
        require(len(payload) >= header and
                int.from_bytes(payload[13:17], "big") == len(payload) - header,
                "whole original wrapper length differs")
        kind = int.from_bytes(payload[9:13], "big")
        body = payload[header:]
        meta = dict(frame=row["frame_order"], unix=row["frame_ts"],
                    original_payload_sha256=sha(payload))
        if request and kind == 3:
            bits = Bits(body)
            fields = native.read(bits, 0x80800E98)
            identity = field(fields, "10")
            require((field(identity, "10"), field(identity, "18")) == (PARENT, CHARACTER),
                    "actual C03 character/parent differs")
            admission.append(dict(meta, parent_equal=True, character_equal=True,
                                  padding_bits=finish(bits)))
        elif not request and kind == 5:
            stream = sensor_records(body, True)
            for record in stream["records"]:
                if [record["key"], record["variant"], record["index"]] != OWN_KEY:
                    continue
                bits = Bits(bytes.fromhex(record["payload_hex"]))
                reset = bits.u(1)
                require(bits.u(1), "selected own authority absent")
                fields = native.read(bits, 0x808022A5)
                if bits.u(1):
                    bits.u(1)
                    bits.u(1)
                    if bits.u(1):
                        native.read(bits, 0x80802C30)
                    bits.u(32)
                require(bits.pos == record["bits"], "whole own F12 extent differs")
                padding = finish(bits)
                identity = field(fields, "3c")
                require(field(identity, "0") == CHARACTER and
                        field(identity, "9") - team_field.aux0 == TEAM,
                        "own F12 character/Team differs")
                authority.append(dict(meta, key=OWN_KEY, epoch=stream["epoch"], reset=reset,
                                      character_equal=True, Team=TEAM,
                                      Core4=f"{field(field(fields, '0'), '4'):08x}",
                                      record_bits=record["bits"], padding_bits=padding,
                                      whole_F12_record_hex=record["payload_hex"]))
        elif request and kind == 6:
            bits = Bits(body)
            prefix = bits.u(10)
            if not bits.u(1):
                continue
            key = [f"{bits.u(32):08x}", bits.u(7) - 1, bits.u(16) - 32768]
            if key != OWN_KEY:
                continue
            require(bits.u(1), "selected own feedback state absent")
            fields = native.read(bits, 0x80802C30)
            sequence = bits.u(32)
            require(bits.u(1) == 0, "unexpected following feedback record")
            core = field(fields, "0")
            require(field(core, "4") == PRESENTATION_KEY, "nonempty sensed key differs")
            sensed.append(dict(meta, key=key, prefix=prefix, sequence=sequence,
                               ContentOrdinal=field(core, "0") - 0x80000000,
                               Core4=f"{field(core, '4'):08x}", Ready=bool(field(core, "8")),
                               Started=bool(field(core, "9")), padding_bits=finish(bits),
                               complete_C06_body_hex=body.hex()))
    require([row["frame"] for row in admission] == [202], "actual admission boundary differs")
    require([row["frame"] for row in authority] == [212, 252, 255], "own authority history differs")
    require(all(row["Core4"] == "811c9dc5" for row in authority),
            "independent default authority comparison differs")
    require([(row["frame"], row["sequence"]) for row in sensed] ==
            [(259, 1), (268, 2), (269, 3), (281, 4)], "native report history differs")
    sample = json.loads(sample_raw)
    player = sample["primary_player"]
    require([player["key"], player["variant"], player["index"]] == OWN_KEY and
            sample["character_key"] == f"{CHARACTER:016x}" and sample["memory_writes"] == 0,
            "retained native sample identity differs")
    cache = bytes.fromhex(sample["F12_native_hex"])
    require(struct.unpack_from(">Q", cache, 0x3c)[0] == CHARACTER and cache[0x45] == TEAM,
            "retained authority cache does not join the same character/Team")
    rows = sample["registered_Team_definitions"]["rows"]
    found = [row for row in rows if row["Team"] == TEAM]
    require(len(rows) == 6 and len(found) == 1, "ambiguous installed Team definition")
    team = found[0]
    definition = bytes.fromhex(team["definition_header_hex"])
    require(team["definition_handle"] == "80d8e0ad" and team["definition_offset"] == 352
            and struct.unpack_from(">I", definition, 0x48)[0] == PRESENTATION_KEY,
            "actual registered Team definition+48 differs")
    result = dict(id="player-core-team581-actual-whole-decode", trace_sha256=TRACE_SHA,
                  canonical_elf_sha256=ELF_SHA, native_sample_sha256=SAMPLE_SHA,
                  C03=admission, own_authority=authority, native_C06=sensed,
                  installed_Team16=team,
                  native_sample_bracket=[sample["started_unix"], sample["finished_unix"]],
                  limits=["Retained compatible synthetic UI fixture; no ordinary PvP admission or earned match.",
                          "Reports precede the retained native sample; source and stable installed binding join them, not an atomic read.",
                          "No incoming Core+4 consumer, isolated hash contrast, visible effect, actor-definition meaning or Team grade inheritance."])
    with args.output.open("x") as stream:
        json.dump(result, stream, indent=2)
        stream.write("\n")
    print(json.dumps(dict(C03=1, own_F12_authority=3, complete_native_C06=4,
                          Core4="38c48c28", actual_Team=16, output=str(args.output))))


if __name__ == "__main__":
    main()
