"""Plot the exact retained draw's unpacked source mesh, before skinning.

This is a model-space inspection plot, not a game renderer or pixel prediction.
The FIFO and source-buffer bindings must match before geometry is plotted.
"""
import argparse
import gzip
import json
from pathlib import Path
import struct

import inspect_rrc_v6 as rrc
import qualify_hair_draw001 as qualifier


def signed16(value):
    return value if value < 32768 else value - 65536


def position(blob, vertex, unpack):
    packed, = struct.unpack_from(">I", blob, vertex * 12)
    components = [(packed & 2047) << 5, ((packed >> 11) & 2047) << 5,
                  ((packed >> 22) & 1023) << 6]
    return [signed16(value) / 32767 * unpack[3] + unpack[axis]
            for axis, value in enumerate(components)]


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("capture", type=Path)
    parser.add_argument("model", type=Path)
    parser.add_argument("hair1", type=Path)
    parser.add_argument("hair2", type=Path)
    parser.add_argument("output", type=Path)
    args = parser.parse_args()
    data = gzip.decompress(args.capture.read_bytes())
    assert len(data) <= rrc.MAX_BYTES
    parsed = rrc.parse(data)
    model = args.model.read_bytes()
    assert rrc.sha(model) == "76db6a816c2ccb84c1dad03ab962a8b10044d57c87c90c5ea2bac180c346b47f"
    args.output.mkdir(exist_ok=True)
    results = []
    geometry = []
    for name, draw, mesh, part, first, count, root, index_name, stream_name in [
        ("HairColor1 material draw", 7094, 512, 984, 359, 721, args.hair1,
         "80a03e57_ref-ffffffff_type-01_subtype-06.bin",
         "809f9527_ref-ffffffff_type-01_subtype-04.bin"),
        ("HairColor2 material draw", 10284, 80, 724, 95, 508, args.hair2,
         "809f9f23_ref-ffffffff_type-01_subtype-06.bin",
         "809f9522_ref-ffffffff_type-01_subtype-04.bin"),
    ]:
        index_path, stream_path = root / index_name, root / stream_name
        index_blob, stream_blob = index_path.read_bytes(), stream_path.read_bytes()
        matches = rrc.inspect(data, parsed, {str(index_path): index_blob})
        matches = [row for row in matches if row["command_index"] == draw]
        assert len(matches) == 1
        found, = matches[0]["memory_matches"]
        binding, = found["matches"]
        assert binding["source_offset"] == first * 2 and binding["bytes"] == count * 2
        assert struct.unpack_from(">II", model, part + 8) == (first, count)
        registers, program, constants, writes = qualifier.reconstruct(parsed, draw)
        assert registers[0x1740 // 4] == 0xC16
        assert registers[0x1DAC // 4] == 1 and registers[0x1DB0 // 4] == 65535
        address = registers[0x1680 // 4]
        linked = parsed["commands"][draw][2]
        states = [state for state in linked if parsed["blocks"][state]["offset"] == address
                  and parsed["blocks"][state]["location"] == 0]
        assert len(states) == 1
        block = parsed["blocks"][states[0]]
        offset, size = parsed["contents"][block["data_state"]]
        assert size == len(stream_blob) + 4
        assert data[offset:offset + len(stream_blob)] == stream_blob
        start = registers[0x1EA0 // 4] * 4
        instructions = []
        for index in range(start, len(program), 4):
            row = qualifier.instruction(program[index:index + 4])
            instructions.append(row)
            if row["end"]:
                break
        unpack_instruction = instructions[2 if draw == 7094 else 3]
        qualifier.exact_mad(unpack_instruction, "temporary", 3, [True, True, True, False],
                            [(2, 0, [0, 1, 2, 0]), (3, 21, [3] * 4),
                             (3, 21, [0, 1, 2, 0])])
        words = constants[21 * 4:22 * 4]
        assert struct.pack(">4I", *words) == model[mesh + 16:mesh + 32]
        assert all(not row["in_begin_end"] for row in writes[21 * 4:22 * 4])
        unpack = [qualifier.float_word(word) for word in words]
        begin = None
        for index, method, same, values in qualifier.packets(parsed["commands"]):
            if index > draw:
                break
            for step, value in enumerate(values):
                register = method if same else method + step
                if register == 0x1808 // 4 and value:
                    begin = value
        assert begin == 6  # Source enum CELL_GCM_PRIMITIVE_TRIANGLE_STRIP.
        indices = struct.unpack_from(">" + "H" * count, index_blob, first * 2)
        strips, current = [], []
        for vertex in indices:
            if vertex == 65535:
                strips.append(current)
                current = []
            else:
                assert vertex * 12 + 12 <= len(stream_blob)
                current.append(vertex)
        strips.append(current)
        used = sorted(set(indices) - {65535})
        points = {vertex: position(stream_blob, vertex, unpack) for vertex in used}
        minimum_components = []
        for vertex in used:
            packed, = struct.unpack_from(">I", stream_blob, vertex * 12)
            components = [(packed & 2047) << 5, ((packed >> 11) & 2047) << 5,
                          ((packed >> 22) & 1023) << 6]
            minimum_components.extend(dict(vertex=vertex, component="XYZ"[axis])
                                      for axis, value in enumerate(components) if value == 32768)
        edges = set()
        triangles = 0
        for strip in strips:
            for index in range(len(strip) - 2):
                triangle = strip[index:index + 3]
                if len(set(triangle)) < 3:
                    continue
                triangles += 1
                for a, b in zip(triangle, triangle[1:] + triangle[:1]):
                    edges.add(tuple(sorted((a, b))))
        bounds = [[min(point[axis] for point in points.values()),
                   max(point[axis] for point in points.values())] for axis in range(3)]
        results.append(dict(name=name, draw=draw, part=part,
                            source_stream=str(stream_path), source_index=str(index_path),
                            input_format="big-endian CMP11/11/10, inspected RPCS3 sign extension/32767",
                            unpack=unpack, pre_skin_position_instruction=unpack_instruction,
                            used_vertices=len(used), restart_markers=indices.count(65535),
                            triangle_count=triangles, model_space_bounds_xyz=bounds,
                            CMP_minimum_components=minimum_components,
                            maximum_endpoint_clamp_coordinate_delta=(unpack[3] / 32767
                                                                      if minimum_components else 0)))
        geometry.append((points, edges))
    import matplotlib
    matplotlib.use("Agg")
    import matplotlib.pyplot as plt
    from matplotlib.collections import LineCollection
    figure, axes = plt.subplots(2, 3, figsize=(12, 8), constrained_layout=True)
    for row, ((points, edges), result) in enumerate(zip(geometry, results)):
        for column, (a, b) in enumerate([(0, 1), (0, 2), (1, 2)]):
            axis = axes[row, column]
            lines = [[(points[v][a], points[v][b]) for v in edge] for edge in edges]
            axis.add_collection(LineCollection(lines, colors=["#2665b5", "#b85a1b"][row],
                                               linewidths=.6, alpha=.7))
            axis.autoscale()
            axis.set_aspect("equal")
            axis.set_xlabel("XYZ"[a])
            axis.set_ylabel("XYZ"[b])
            axis.set_title(result["name"] + " — " + "XYZ"[a] + "XYZ"[b])
            axis.grid(alpha=.2)
    figure.suptitle("Exact source index/position geometry before skinning; no visibility or pixel prediction")
    figure.savefig(args.output / "model-space-silhouette001.png", dpi=160)
    result = dict(status="source-only pre-skin model-space geometry inspection", draws=results,
                  limits=["No skinning, camera projection, clipping, depth, texture alpha or final pixels modeled.",
                          "Physical PS3 normalized-CMP endpoint clamping is not independently checked; minimum components and the possible coordinate delta are retained.",
                          "Multiple material passes share the source index slice; plot labels name the selected palette-bound program only.",
                          "No field name or global hair/scalp region accepted from this plot."])
    (args.output / "model-space-silhouette001.json").write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps({"draws": [{k: row[k] for k in ["draw", "used_vertices", "triangle_count",
                                                       "model_space_bounds_xyz"]} for row in results]}))


if __name__ == "__main__":
    main()
