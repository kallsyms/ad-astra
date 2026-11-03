"""Qualify the single retained Human Hair1 mesh0 draw; no replay or rendering.

Uses the separately reviewed RRCv6 container reader. The only interpreted GPU
instructions are the captured MADs for position unpacking and UV scale/offset.
All other vertex instructions remain raw words; this is not a shader emulator.
"""
import argparse
import gzip
import json
from pathlib import Path
import struct

import inspect_rrc_v6 as rrc


def require(condition, reason):
    if not condition:
        raise ValueError(reason)


def float_word(word):
    return struct.unpack(">f", struct.pack(">I", word))[0]


def packets(commands):
    require(commands[0] == (0x40, 0, []), "requires the source-qualified initial capture NOP")
    index = 1
    while index < len(commands):
        header = commands[index][0]
        require(header != 0, "orphan FIFO continuation")
        method = (header & 0xFFFC) // 4
        count = (header >> 18) & 0x7FF
        require(count > 0 and index + count <= len(commands), "incomplete counted packet")
        require(all(commands[index + k][0] == 0 for k in range(1, count)),
                "new header replaces incomplete counted packet")
        yield index, method, bool(header & 0x40000000), [commands[index + k][1] for k in range(count)]
        index += count


def reconstruct(parsed, target):
    registers = parsed["registers"].copy()
    program = parsed["transform"].copy()
    constants = [None] * (468 * 4)
    last_writes = [None] * len(constants)
    active = False
    for index, method, same_method, values in packets(parsed["commands"]):
        count = len(values)
        if 0xB80 // 4 <= method < 0xC00 // 4:
            relative = method - 0xB80 // 4
            require(not same_method and count <= 32 - relative, "unsupported program packet")
            position = registers[0x1E9C // 4] * 4 + relative % 4
            require(position + count <= len(program), "program extent overflow")
            program[position:position + count] = values
            registers[0x1E9C // 4] += (count + relative % 4) // 4
        elif 0x1F00 // 4 <= method < 0x1F80 // 4:
            relative = method - 0x1F00 // 4
            require(not same_method and count <= 32 - relative, "unsupported constant packet")
            position = registers[0x1EFC // 4] * 4 + relative
            require(position + count <= len(constants), "constant extent overflow")
            constants[position:position + count] = values
            last_writes[position:position + count] = [dict(command=index, in_begin_end=active)] * count
        else:
            for k, value in enumerate(values):
                register = method if same_method else method + k
                registers[register] = value
                if register == 0x1808 // 4:
                    active = bool(value)
        if index <= target < index + count:
            require(index + count - 1 == target, "target is not a completed packet")
            return registers, program, constants, last_writes
    raise ValueError("target command not reached")


def source_operand(bits, input_index, constant_index):
    kind = bits & 3
    index = {1: (bits >> 2) & 63, 2: input_index, 3: constant_index}.get(kind)
    return dict(kind=kind, index=index,
                swizzle=[(bits >> shift) & 3 for shift in (14, 12, 10, 8)], negative=bool(bits >> 16))


def instruction(words):
    d0, d1, d2, d3 = words
    input_index, constant_index = (d1 >> 8) & 15, (d1 >> 12) & 1023
    sources = [((d1 & 255) << 9) | (d2 >> 23), (d2 >> 6) & 0x1FFFF,
               ((d2 & 63) << 11) | (d3 >> 21)]
    return dict(words=[f"{w:08x}" for w in words], vector_opcode=(d1 >> 22) & 31,
                scalar_opcode=d1 >> 27, destination_kind="output" if d0 & (1 << 30) else "temporary",
                destination=((d3 >> 2) & 31) if d0 & (1 << 30) else (d0 >> 15) & 63,
                mask=[bool(d3 & (1 << shift)) for shift in (16, 15, 14, 13)],
                sources=[source_operand(s, input_index, constant_index) for s in sources],
                condition=(d0 >> 10) & 7, condition_test=bool(d0 & (1 << 13)),
                absolute_mask=(d0 >> 21) & 7, saturate=bool(d0 & (1 << 26)),
                indexed_input=bool(d0 & (1 << 27)), indexed_constant=bool(d3 & 2), end=bool(d3 & 1))


def exact_mad(instruction_row, destination_kind, destination, mask, inputs):
    row = instruction_row
    require(row["vector_opcode"] == 4 and row["scalar_opcode"] == 0 and
            row["destination_kind"] == destination_kind and row["destination"] == destination and
            row["mask"] == mask and row["condition"] == 7 and not row["condition_test"] and
            not row["absolute_mask"] and not row["saturate"] and not row["indexed_input"] and
            not row["indexed_constant"], "captured MAD flags/destination differ from qualified expression")
    require(row["sources"] == [dict(kind=k, index=i, swizzle=s, negative=False) for k, i, s in inputs],
            "captured MAD operands differ from qualified expression")


def qualify(capture, source_root, model_path):
    with gzip.open(capture, "rb") as source:
        data = source.read(rrc.MAX_BYTES + 1)
    require(len(data) <= rrc.MAX_BYTES, "decompression limit")
    parsed = rrc.parse(data)
    index_path = source_root / "809f9f23_ref-ffffffff_type-01_subtype-06.bin"
    stream_paths = [source_root / "809f9522_ref-ffffffff_type-01_subtype-04.bin",
                    source_root / "809f9523_ref-ffffffff_type-01_subtype-04.bin"]
    index_source = index_path.read_bytes()
    streams = [p.read_bytes() for p in stream_paths]
    model = model_path.read_bytes()
    matches = rrc.inspect(data, parsed, {str(index_path): index_source})
    require(len(matches) == 1, "requires one exact source-index matched command")
    draw = matches[0]
    require(draw["method"] == "1808" and draw["value"] == "00000000", "expected draw-end command")
    match = draw["memory_matches"][0]
    require(len(draw["memory_matches"]) == 1 and len(match["matches"]) == 1 and
            match["matches"][0]["source_offset"] == 190 and match["matches"][0]["bytes"] == 1016,
            "requires exact authored part724 index95/count508")
    require(struct.unpack_from(">I", model, 724)[0] == 0x80A07A2A and
            struct.unpack_from(">II", model, 732) == (95, 508) and model[754] == 6,
            "authored part material/index/category differs")
    registers, program, constants, writes = reconstruct(parsed, draw["command_index"])
    require(draw["vertex_input_mask"] == "00004187" and draw["base_offset"] == "00000000" and
            draw["base_index"] == "00000000" and draw["index_dma"] == "00000010", "draw input guard")
    require([registers[0x1740 // 4 + i] for i in (0, 1, 2, 7, 8, 14)] ==
            [0xC16, 0xC44, 0x1016, 0xC47, 0x1021, 0x1041], "captured vertex formats differ")
    linked = parsed["commands"][draw["command_index"]][2]
    stream_matches = []
    for stream_index, attribute in enumerate((0, 8)):
        address = registers[0x1680 // 4 + attribute]
        candidates = [state for state in linked if parsed["blocks"][state]["offset"] == address and
                      parsed["blocks"][state]["location"] == 0]
        require(len(candidates) == 1, "ambiguous captured stream block")
        state = candidates[0]
        start, size = parsed["contents"][parsed["blocks"][state]["data_state"]]
        original = streams[stream_index]
        require(size == len(original) + 4 and data[start:start + len(original)] == original,
                "declared stream extent not identical to captured prefix plus one source-explained attribute")
        stream_matches.append(dict(memory_state=state, offset=address, source=str(stream_paths[stream_index]),
                                   declared_bytes=len(original), sha256=rrc.sha(original), captured_bytes=size,
                                   excluded_capture_extra_hex=data[start + len(original):start + size].hex()))
    start = registers[0x1EA0 // 4] * 4
    instructions = []
    for pos in range(start, len(program), 4):
        row = instruction(program[pos:pos + 4])
        instructions.append(row)
        if row["end"]:
            break
    require(len(instructions) == 43 and instructions[-1]["end"], "captured program extent differs")
    exact_mad(instructions[2], "output", 10, [True] * 4,
              [(2, 8, [0, 1, 0, 1]), (3, 22, [0, 1, 0, 1]), (3, 22, [2, 3, 2, 3])])
    exact_mad(instructions[3], "temporary", 3, [True, True, True, False],
              [(2, 0, [0, 1, 2, 0]), (3, 21, [3] * 4), (3, 21, [0, 1, 2, 0])])
    for register, model_offset in ((21, 96), (22, 112)):
        words = constants[register * 4:register * 4 + 4]
        require(all(w is not None for w in words), "required constants absent from captured FIFO")
        require(struct.pack(">4I", *words) == model[model_offset:model_offset + 16], "model/constant mismatch")
        require(all(w is not None and not w["in_begin_end"] for w in writes[register * 4:register * 4 + 4]),
                "required constant was deferred mid-draw")
    return dict(capture=str(capture), uncompressed_bytes=len(data), parser_sha256=rrc.sha(Path(rrc.__file__).read_bytes()),
                counts=dict(memory_states=len(parsed["blocks"]), commands=len(parsed["commands"])), draw=draw,
                source_model=dict(path=str(model_path), bytes=len(model), sha256=rrc.sha(model), mesh_offset=80,
                                  part_offset=724, material="80a07a2a", palette_category=3),
                index_source=dict(path=str(index_path), sha256=rrc.sha(index_source)), streams=stream_matches,
                constant_words={str(i): [f"{w:08x}" for w in constants[i * 4:i * 4 + 4]] for i in (21, 22)},
                constant_values={str(i): [float_word(w) for w in constants[i * 4:i * 4 + 4]] for i in (21, 22)},
                constant_last_writes={str(i): writes[i * 4:i * 4 + 4] for i in (21, 22)},
                vertex_program_start=start // 4, instructions=instructions,
                expressions=dict(uv="o10.xyzw = v8.xyxy * c22.xyxy + c22.zwzw",
                                 unpacked_position="r3.xyz = v0.xyz * c21.wwww + c21.xyz"),
                limits=["Exact registered source/index/stream/program/constant association only; no field or visible-region acceptance.",
                        "PS3-native big endian fetch is source-qualified by Core/RSXDrawCommands.cpp and RSXVertexFetch.glsl.",
                        "The remaining 41 vertex instructions, fragment sampling, skinning, visibility and pixels are not emulated.",
                        "Captured extra attribute bytes are excluded from source-extent equality; no palette treatment occurred."])


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("capture", type=Path)
    parser.add_argument("source_root", type=Path)
    parser.add_argument("model", type=Path)
    parser.add_argument("output", type=Path)
    args = parser.parse_args()
    result = qualify(args.capture, args.source_root, args.model)
    args.output.open("x").write(json.dumps(result, indent=2) + "\n")
    print(json.dumps(dict(command=result["draw"]["command_index"], instructions=len(result["instructions"]),
                          streams=[v["declared_bytes"] for v in result["streams"]])))


if __name__ == "__main__":
    main()
