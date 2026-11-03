"""Decode the retained047 own-player admission transition, using native schemas.

The whole trace and name-bearing C03 remain private. This exact route export
does not survey other sessions or infer an absent Readyfalse from authority.
"""
import argparse
import hashlib
import json
from pathlib import Path
import sys

TRACE_SHA = "cc653ab73746b4358c7153fe7cc24acc405f9cb42095274fe636575d1efdadda"
ELF_SHA = "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
CHARACTER = 0x2000000031F35EC8
PARENT = 0x400000002ABAD13F
OWN_F12 = ["40aebf90", 12, 5]


def require(value, message):
    if not value:
        raise RuntimeError(message)


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def field(rows, offset):
    matches = [row for row in rows if row["offset"] == offset]
    require(len(matches) == 1 and matches[0]["present"], "required native field absent: " + offset)
    return matches[0]["value"]


def finish(bits):
    padding = len(bits.data) * 8 - bits.pos
    require(0 <= padding < 8 and (padding == 0 or bits.u(padding) == 0),
            "whole native extent/padding differs")
    return padding


def core(rows):
    value = field(rows, "0")
    return dict(ContentOrdinal=field(value, "0") - 0x80000000,
                Ready=bool(field(value, "8")), Started=bool(field(value, "9")))


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--trace", type=Path, required=True)
    parser.add_argument("--elf", type=Path, required=True)
    parser.add_argument("--tools", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    raw = args.trace.read_bytes()
    require(sha(raw) == TRACE_SHA and sha(args.elf.read_bytes()) == ELF_SHA,
            "exact retained prefix/canonical ELF required")
    sys.path.insert(0, str(args.tools))
    from analyze_story_sensors import sensor_records
    from offline_schema_record import NativeSchemaReader
    from resolve_bap7b_descriptors import ElfImageClient
    from verify_bubble_roundtrip import Bits
    native = NativeSchemaReader(ElfImageClient(args.elf, 0x10000))
    selected = {}
    authority = []
    for line in raw.splitlines():
        row = json.loads(line)
        if row.get("kind") != "bap_frame" or row.get("conn_index") != 8 or row["id"] not in (8, 9):
            continue
        request = row["id"] == 8
        payload = bytes.fromhex(row["payload_hex"])
        header = 21 if request else 17
        require(len(payload) >= header and len(payload) == header + int.from_bytes(payload[13:17], "big"),
                "whole original wrapper framing differs")
        kind = int.from_bytes(payload[9:13], "big")
        body = payload[header:]
        meta = dict(frame=row["frame_order"], unix=row["frame_ts"], connection=8,
                    original_payload_sha256=sha(payload), body_sha256=sha(body))
        frame = row["frame_order"]
        if request and frame == 1538:
            require(kind == 3, "expected actual C03")
            bits = Bits(body)
            fields = native.read(bits, 0x80800E98)
            identity = field(fields, "10")
            require(field(identity, "10") == PARENT and field(identity, "18") == CHARACTER,
                    "actual C03 parent/character differs")
            selected["C03"] = dict(meta, parent_equal=True, character_equal=True,
                                   whole_native_padding_bits=finish(bits))
        elif request and frame == 1639:
            require(kind == 0x15, "expected actual Current C15")
            bits = Bits(body)
            require(bits.u(1) == 1, "missing Current state")
            fields = native.read(bits, 0x80800C56)
            current = field(field(fields, "b8"), "0")
            ordinal, index = field(current, "0") - 1, field(current, "8") - 0x80000000
            require((ordinal, index) == (24, 24), "actual Tower Current differs")
            selected["Current"] = dict(meta, ordinal=ordinal, index=index,
                                       whole_native_padding_bits=finish(bits))
        elif request and frame in (1650, 1654, 1680):
            require(kind == 6, "expected actual native C06")
            bits = Bits(body)
            prefix = bits.u(10)
            require(bits.u(1) == 1, "missing first feedback record")
            key = [f"{bits.u(32):08x}", bits.u(7) - 1, bits.u(16) - 32768]
            require(key == OWN_F12 and bits.u(1) == 1, "wrong actual own F12 state")
            fields = native.read(bits, 0x80802C30)
            sequence = bits.u(32)
            require(bits.u(1) == 0, "unexpected following feedback record")
            padding = finish(bits)
            selected[str(frame)] = dict(meta, prefix=prefix, key=key, sequence=sequence,
                                       Core=core(fields), whole_native_padding_bits=padding,
                                       complete_C06_body_hex=body.hex(), native_fields=fields)
        elif not request and kind == 5 and 1556 <= frame <= 1682:
            stream = sensor_records(body, True)
            for record in stream["records"]:
                if [record["key"], record["variant"], record["index"]] != OWN_F12:
                    continue
                bits = Bits(bytes.fromhex(record["payload_hex"]))
                reset = bits.u(1)
                require(bits.u(1) == 1, "missing selected F12 authority")
                fields = native.read(bits, 0x808022A5)
                if bits.u(1):
                    bits.u(1)  # opaque sensed/reset flags: extent only
                    bits.u(1)
                    if bits.u(1):
                        native.read(bits, 0x80802C30)
                    bits.u(32)
                require(bits.pos == record["bits"], "complete F12 record boundary differs")
                padding = finish(bits)
                require(field(field(fields, "3c"), "0") == CHARACTER,
                        "F12 authority character does not join actual C03")
                authority.append(dict(meta, sequence=stream["sequence"], epoch=stream["epoch"],
                                      reset=reset, key=OWN_F12, character_equal=True, Core=core(fields),
                                      complete_F12_record_hex=record["payload_hex"],
                                      record_bits=record["bits"], padding_bits=padding))
    expected = [(1650, 1, False, False), (1654, 2, True, False), (1680, 3, True, True)]
    require(set(selected) == {"C03", "Current", "1650", "1654", "1680"}, "missing exact boundary")
    for frame, sequence, ready, started in expected:
        row = selected[str(frame)]
        require(row["sequence"] == sequence and row["Core"] == dict(ContentOrdinal=3, Ready=ready, Started=started),
                "actual native Ready/Started chronology differs")
    require([row["frame"] for row in authority] == [1556, 1569, 1638, 1646, 1652, 1656, 1682],
            "exact selected authority history differs")
    require(all(not row["Core"]["Ready"] for row in authority if row["frame"] < 1654),
            "do not replace sensedfalse with authorityfalse or an earlier commandedtrue")
    require(authority[-2]["Core"] == selected["1654"]["Core"]
            and authority[-1]["Core"] == selected["1680"]["Core"], "subsequent server projection differs")
    report = dict(scope="one retained ordinary own F12 Ready0→1 then Started1; no isolated bit causality",
                  trace_sha256=TRACE_SHA, canonical_elf_sha256=ELF_SHA, selected=selected,
                  own_authority=authority, ready_false_to_true_seconds=selected["1654"]["unix"] - selected["1650"]["unix"],
                  ready_true_to_started_seconds=selected["1680"]["unix"] - selected["1654"]["unix"],
                  ownership_limit="shared scene hardware owner is the host; own F12 binding uses actual C03 character and complete native authority identity")
    with args.output.open("x") as stream:
        json.dump(report, stream, indent=2)
        stream.write("\n")
    print(json.dumps(dict(complete_C03=True, complete_Current=True, complete_C06=3,
                          complete_own_F12_authority=len(authority), exact_ready_transition=True)))


if __name__ == "__main__":
    main()
