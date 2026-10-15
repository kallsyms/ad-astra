#!/usr/bin/env python3
"""Decode the recovered PS3 06010100 mixed compressed-mesh profile.

This promotes the retained Scourge native-branch reader. It preserves owning
BVH leaf domains, indexed triangle order and disjoint triangle/convex storage.
Only genuine empty arrays and unused packed-codec fields have special handling.
Collision filters, transforms, margins, walkability and landing approval are
outside this reader. The separate 06000000 triangle profile is unsupported.
"""
import argparse
import hashlib
import json
import math
from pathlib import Path
import struct

try:
    from .package_havok_convex import packfile
    from .package_havok_local_convex import decode_vertex_stream, leaf_domains
except ImportError:
    from package_havok_convex import packfile
    from package_havok_local_convex import decode_vertex_stream, leaf_domains


def require(condition, message):
    if not condition:
        raise ValueError(message)


def decode(blob, *, expected_sha256, expected_counts=None):
    """Return all primitives after validating an explicitly pinned resource.

    Optional counts are sections, proxies, sides, packed words, shared words
    and auxiliary records, in that order. Unsupported or malformed data raises
    ValueError; guards remain active under Python's optimized mode.
    """
    require(hashlib.sha256(blob).hexdigest() == expected_sha256,
            "mixed mesh SHA256 does not match the expected source")
    try:
        return _decode(blob, expected_sha256, expected_counts)
    except (KeyError, IndexError, OverflowError, struct.error) as error:
        raise ValueError(f"malformed mixed mesh: {error}") from error


def _decode(blob, expected_sha256, expected_counts):
    data, fixups, classes = packfile(blob)
    require(classes == [{"offset": 0, "name": "hkpBvCompressedMeshShape"}],
            "unsupported mixed mesh container")
    base = data["start"]
    require(blob[base + 28:base + 32] == bytes.fromhex("06010100"),
            "unsupported mixed mesh profile")

    def word(offset):
        require(0 <= offset <= data["local"] - 4,
                "mixed mesh field outside serialized data")
        return struct.unpack_from(">I", blob, base + offset)[0]

    def array(offset, stride):
        count = word(offset + 4)
        target = fixups.get(offset)
        if count == 0 and target is None:
            # hkArray's high capacity bits are flags, not element capacity.
            require(word(offset) == 0 and word(offset + 8) & 0x3FFFFFFF == 0,
                    "malformed empty mixed mesh array")
            return 0, 0
        require(target is not None, "mixed mesh array is missing its fixup")
        require(0 <= target and target + count * stride <= data["local"],
                "mixed mesh array outside serialized data")
        return target, count

    sections, section_count = array(0x8C, 96)
    proxies, proxy_count = array(0x98, 4)
    sides, side_count = array(0xA4, 2)
    packed, packed_count = array(0xB0, 4)
    shared, shared_count = array(0xBC, 8)
    _, auxiliary_count = array(0xC8, 8)
    counts = (section_count, proxy_count, side_count, packed_count,
              shared_count, auxiliary_count)
    if expected_counts is not None:
        require(counts == tuple(expected_counts), "mixed mesh array counts differ")
    require(section_count > 0 and proxy_count > 0, "empty mixed mesh geometry")
    minimum, maximum = [list(struct.unpack_from(">3f", blob, base + offset))
                        for offset in (0x60, 0x70)]
    require(all(math.isfinite(v) for v in minimum + maximum),
            "nonfinite mixed mesh authored bounds")
    require(all(minimum[a] < maximum[a] for a in range(3)),
            "unordered mixed mesh authored bounds")

    global_vertices = []
    for index in range(shared_count):
        raw = struct.unpack_from(">Q", blob, base + shared + index * 8)[0]
        codes = [raw & 0x1FFFFF, (raw >> 21) & 0x1FFFFF, raw >> 42]
        global_vertices.append([
            minimum[a] + codes[a] / ((1 << (21 if a < 2 else 22)) - 1)
            * (maximum[a] - minimum[a]) for a in range(3)
        ])

    result, proof = [], []
    consumed = [0, 0, 0]
    used_global, convex_words = set(), set()
    for section_index in range(section_count):
        offset = sections + section_index * 96
        first_packed, side_word, primitive_word, _ = struct.unpack_from(
            ">4I", blob, base + offset + 72)
        npacked, nsides = blob[base + offset + 88:base + offset + 90]
        first_side = side_word >> 8
        first_primitive, count = primitive_word >> 8, primitive_word & 255
        require((first_packed, first_side, first_primitive) == tuple(consumed),
                "mixed mesh sections do not partition their streams")
        require(side_word & 255 == npacked and npacked + nsides < 256,
                "unsupported mixed mesh section index range")
        require(first_packed + npacked <= packed_count
                and first_side + nsides <= side_count
                and first_primitive + count <= proxy_count,
                "mixed mesh section outside its array")
        require(blob[base + offset + 92] == 0,
                "unsupported mixed mesh convex vertex page")
        domain = [list(struct.unpack_from(">3f", blob, base + offset + field))
                  for field in (16, 32)]
        codec_offset, codec_scale = [
            list(struct.unpack_from(">3f", blob, base + offset + field))
            for field in (48, 60)
        ]
        require(all(math.isfinite(x) for point in domain for x in point),
                "nonfinite mixed mesh section domain")
        if npacked:
            require(all(math.isfinite(x) for point in (codec_offset, codec_scale)
                        for x in point), "nonfinite used packed vertex codec")
        require(all(domain[0][a] <= domain[1][a]
                    and minimum[a] - 1e-4 <= domain[0][a]
                    and domain[1][a] <= maximum[a] + 1e-4 for a in range(3)),
                "mixed mesh section domain outside authored bounds")
        node_start, node_count = array(offset, 4)
        nodes = [blob[base + node_start + i * 4:base + node_start + (i + 1) * 4]
                 for i in range(node_count)]
        leaves = leaf_domains(nodes, domain, count)
        used_sides, section_rows = {}, []
        for primitive_index in range(count):
            index = first_primitive + primitive_index
            proxy_offset = base + proxies + index * 4
            ids = list(blob[proxy_offset:proxy_offset + 4])
            if ids[1] == ids[2] == ids[3]:
                kind = 3
            elif ids[2] == ids[3]:
                kind = 1
            elif ids == [0xDE, 0xAD, 0xDE, 0xAD]:
                kind = 0
            else:
                kind = 2
            leaf = leaves[primitive_index]
            if kind == 0:
                result.append(dict(section=section_index, index=index, kind=0,
                                   proxy_hex=bytes(ids).hex(), vertices=[], leaf=leaf,
                                   native_branch="00020324 returns no child"))
                continue
            if kind == 3:
                record_index = first_side + ids[0] - npacked
                require(first_side <= record_index
                        and record_index + 2 <= first_side + nsides,
                        "mixed mesh convex record outside its section")
                require(ids[1] == leaf["index"],
                        "mixed mesh convex proxy does not identify owning leaf")
                info, first_word = struct.unpack_from(
                    ">2H", blob, base + sides + record_index * 2)
                vertex_count, compression = info >> 8, info & 255
                require(compression == 0x11 and 3 <= vertex_count <= 128,
                        "unsupported mixed mesh convex vertex record")
                storage_words = (vertex_count + 1) // 2
                require(first_word + storage_words <= shared_count,
                        "mixed mesh convex vertices outside shared storage")
                for side_index in (record_index, record_index + 1):
                    require(side_index not in used_sides,
                            "mixed mesh side storage has multiple owners")
                    used_sides[side_index] = "convex"
                raw_offset = base + shared + first_word * 8
                raw = blob[raw_offset:raw_offset + vertex_count * 4]
                padding = blob[raw_offset + vertex_count * 4:
                               raw_offset + storage_words * 8]
                require(padding in (b"", bytes(4)),
                        "nonzero mixed mesh convex vertex padding")
                points = decode_vertex_stream(raw, *leaf["domain"])
                words = set(range(first_word, first_word + storage_words))
                require(not words & convex_words,
                        "mixed mesh convex storage has multiple owners")
                convex_words.update(words)
                extra = dict(record_index=record_index,
                             source_record_hex=blob[base + sides + record_index * 2:
                                                    base + sides + record_index * 2 + 4].hex(),
                             first_word=first_word, stored_words=storage_words)
            else:
                indices = ids[:3] if kind == 1 else ids
                points, bindings = [], []
                for vertex_index in indices:
                    if vertex_index < npacked:
                        raw_offset = base + packed + (first_packed + vertex_index) * 4
                        raw = struct.unpack_from(">I", blob, raw_offset)[0]
                        codes = [raw & 0x7FF, (raw >> 11) & 0x7FF, raw >> 22]
                        point = [codec_offset[a] + codes[a] * codec_scale[a]
                                 for a in range(3)]
                        bindings.append(dict(source_offset=raw_offset, packed=raw))
                    else:
                        side_index = first_side + vertex_index - npacked
                        require(first_side <= side_index < first_side + nsides,
                                "mixed mesh triangle side index outside section")
                        require(used_sides.get(side_index, "triangle") == "triangle",
                                "mixed mesh triangle aliases convex side storage")
                        used_sides[side_index] = "triangle"
                        global_index = struct.unpack_from(
                            ">H", blob, base + sides + side_index * 2)[0]
                        require(global_index < shared_count,
                                "mixed mesh triangle global index outside storage")
                        used_global.add(global_index)
                        point = global_vertices[global_index]
                        bindings.append(dict(side_index=side_index,
                                             global_index=global_index))
                    require(all(math.isfinite(v) for v in point),
                            "nonfinite decoded mixed mesh vertex")
                    require(all(domain[0][a] - 1e-4 <= point[a]
                                <= domain[1][a] + 1e-4 for a in range(3)),
                            "mixed mesh vertex outside owning section domain")
                    points.append(point)
                extra = dict(bindings=bindings,
                             repeated_vertex_indices=len(set(indices)) != len(indices))
            require(all(math.isfinite(v) for point in points for v in point),
                    "nonfinite decoded mixed mesh vertex")
            row = dict(section=section_index, index=index, kind=kind,
                       proxy_hex=bytes(ids).hex(), vertices=points, leaf=leaf, **extra)
            result.append(row)
            section_rows.append(row)
        require(set(used_sides) == set(range(first_side, first_side + nsides)),
                "mixed mesh section has unconsumed side entries")
        proof.append(dict(section=section_index,
                          raw_hex=blob[base + offset:base + offset + 96].hex(),
                          domain=domain,
                          kinds={str(k): sum(r["kind"] == k for r in section_rows)
                                 for k in (1, 2, 3)}))
        consumed = [first_packed + npacked, first_side + nsides,
                    first_primitive + count]
    require(consumed == [packed_count, side_count, proxy_count],
            "mixed mesh sections do not consume complete streams")
    require(not used_global & convex_words, "mixed mesh triangle and convex storage alias")
    require(used_global | convex_words == set(range(shared_count)),
            "incomplete mixed mesh shared/convex stream")
    points = [point for row in result for point in row["vertices"]]
    require(bool(points), "mixed mesh has no decoded vertices")
    actual = [[min(p[a] for p in points) for a in range(3)],
              [max(p[a] for p in points) for a in range(3)]]
    errors = [abs(x - y) for x, y in zip(actual[0] + actual[1], minimum + maximum)]
    require(max(errors) < 1e-4, "mixed mesh vertices disagree with authored endpoints")
    return dict(sha256=expected_sha256, bytes=len(blob),
                authored_bounds=[minimum, maximum], decoded_bounds=actual,
                endpoint_errors=errors, sections=proof, primitives=result)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("resource", type=Path)
    parser.add_argument("--sha256", required=True, help="independently verified resource SHA256")
    parser.add_argument("--expected-counts", type=int, nargs=6)
    parser.add_argument("--output", required=True, type=Path)
    args = parser.parse_args()
    result = decode(args.resource.read_bytes(), expected_sha256=args.sha256,
                    expected_counts=args.expected_counts)
    args.output.write_text(json.dumps(result, indent=2, allow_nan=False) + "\n")


if __name__ == "__main__":
    main()
