"""Qualify the retained legal FeatureIndex0 category17 draw; no rendering."""
import argparse
import gzip
import json
from pathlib import Path
import struct

import inspect_rrc_v6 as rrc
import qualify_hair_draw001 as vertex


def swap(word):
    return (((word << 8) & 0xFF00FF00) | ((word >> 8) & 0x00FF00FF)) & 0xFFFFFFFF


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("capture", type=Path)
    parser.add_argument("sources", type=Path)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    with gzip.open(args.capture, "rb") as stream:
        data = stream.read(rrc.MAX_BYTES + 1)
    assert len(data) <= rrc.MAX_BYTES
    parsed = rrc.parse(data)
    root = args.sources
    indices = {str(path): path.read_bytes()
               for path in (root / "buffer-payloads").glob("*_subtype-06.bin")}
    assert len(indices) == 4
    match, = rrc.inspect(data, parsed, indices)
    draw = match["command_index"]
    assert draw == 11244 and match["method"] == "1808" and match["value"] == "00000000"
    block, = match["memory_matches"]
    source, = block["matches"]
    assert Path(source["source"]).name == "809fdfe3_ref-ffffffff_type-01_subtype-06.bin"
    assert source["source_offset"] == 0 and source["bytes"] == 202
    model_path = root / "models/809fdfda_ref-80801ab5_type-10_subtype-00.bin"
    model = model_path.read_bytes()
    assert len(model) == 500
    assert struct.unpack_from(">I", model, 400)[0] == 0x80A077C1
    assert struct.unpack_from(">II", model, 408) == (0, 101) and model[430] == 6
    assert struct.unpack_from(">II", model, 80 + 0x30) == (0x809FDFDB, 0x809FDFDC)
    assert struct.unpack_from(">I", model, 80 + 0x40)[0] == 0x809FDFDD
    registers, program, constants, writes = vertex.reconstruct(parsed, draw)
    assert match["vertex_input_mask"] == "00004187"
    assert match["base_offset"] == match["base_index"] == "00000000"
    assert match["index_dma"] == "00000010"
    assert registers[0x1DAC // 4] == 1 and registers[0x1DB0 // 4] == 65535
    assert [registers[0x1740 // 4 + i] for i in (0, 1, 2, 7, 8, 14)] == [
        0xC16, 0xC44, 0x1016, 0xC47, 0x1021, 0x1041]

    def bound_block(address, location):
        states = [state for state in parsed["commands"][draw][2]
                  if parsed["blocks"][state]["offset"] == address
                  and parsed["blocks"][state]["location"] == location]
        state, = states
        offset, size = parsed["contents"][parsed["blocks"][state]["data_state"]]
        return state, data[offset:offset + size]

    streams = []
    for attribute, filename in [(0, "809fdfe1_ref-ffffffff_type-01_subtype-04.bin"),
                                (8, "809fdfe2_ref-ffffffff_type-01_subtype-04.bin")]:
        original = (root / "buffer-payloads" / filename).read_bytes()
        state, captured = bound_block(registers[0x1680 // 4 + attribute], 0)
        assert len(captured) == len(original) + 4 and captured[:len(original)] == original
        streams.append(dict(attribute=attribute, state=state, source=filename,
                            source_bytes=len(original), captured_bytes=len(captured),
                            complete_prefix_equal=True))
    start = registers[0x1EA0 // 4] * 4
    instructions = []
    for offset in range(start, len(program), 4):
        row = vertex.instruction(program[offset:offset + 4])
        instructions.append(row)
        if row["end"]:
            break
    assert len(instructions) == 43
    vertex.exact_mad(instructions[2], "output", 10, [True] * 4,
                     [(2, 8, [0, 1, 0, 1]), (3, 22, [0, 1, 0, 1]), (3, 22, [2, 3, 2, 3])])
    vertex.exact_mad(instructions[3], "temporary", 3, [True, True, True, False],
                     [(2, 0, [0, 1, 2, 0]), (3, 21, [3] * 4), (3, 21, [0, 1, 2, 0])])
    for register, offset in [(21, 96), (22, 112)]:
        words = constants[register * 4:register * 4 + 4]
        assert struct.pack(">4I", *words) == model[offset:offset + 16]
        assert all(write is not None and not write["in_begin_end"]
                   for write in writes[register * 4:register * 4 + 4])
    shader_word = registers[0x8E4 // 4]
    shader_state, shader = bound_block(shader_word & ~3, (shader_word & 3) - 1)
    assert len(shader) == 960
    palette = (root / "palette-child/80a720da_ref-80801af4_type-10_subtype-00.bin").read_bytes()
    assert palette[8] == 3
    rgba = palette[128:144]
    encoded = struct.pack("<4I", *[swap(word) for word in struct.unpack(">4I", rgba)])
    matches = [index // 16 for index in range(0, len(shader), 16)
               if shader[index:index + 16] == encoded]
    assert matches == [16]
    destination, source0, source1, _ = [swap(word) for word in struct.unpack_from("<4I", shader, 15 * 16)]
    assert destination >> 24 & 63 == 2 and destination >> 31
    assert destination >> 7 & 1 and destination >> 1 & 63 == 0 and destination >> 9 & 15 == 7
    assert source1 & 3 == 2 and source0 >> 18 & 7 == 7 and source1 >> 28 & 7 == 0
    index, count = 0, 0
    while True:
        destination, *sources = [swap(word) for word in struct.unpack_from("<4I", shader, index * 16)]
        count += 1
        index += 2 if any(word & 3 == 2 for word in sources) else 1
        if destination & 1:
            break
    assert count == 44 and index * 16 == len(shader)
    result = dict(status="source-only actual FeatureIndex0 part draw; no field acceptance",
                  draw=draw, model=str(model_path), model_sha256=rrc.sha(model),
                  part=400, material="80a077c1", category_byte=6,
                  index_binding=match, full_streams=streams,
                  vertex_instructions=43, unpack_MAD=instructions[3], UV_MAD=instructions[2],
                  constant_values={str(i): [vertex.float_word(word) for word in constants[i * 4:i * 4 + 4]]
                                   for i in (21, 22)},
                  fragment_state=shader_state, fragment_bytes=960, fragment_instructions=44,
                  fragment_sha256=rrc.sha(shader), palette_literal_index16B=16,
                  palette_RGBA_hex=rgba.hex(), palette_operation="unconditional unscaled MUL_sat RGB at15",
                  limits=["Palette vector2385 equals held HairColor0 vector2412; literal equality alone does not identify public source.",
                          "No skinning, camera/depth/coverage/composite or final pixel simulated.",
                          "Only legal FeatureIndex0 source selection; no alternate-index/causal claim."])
    args.output.open("x").write(json.dumps(result, indent=2) + "\n")
    print(json.dumps(dict(draw=draw, streams=len(streams), fragment_bytes=960, palette_literal=16)))


if __name__ == "__main__":
    main()
